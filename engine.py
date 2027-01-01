"""Local PDF operations for PDF Blacksmith. The Windows front end uses JSON on stdin/stdout."""

from contextlib import contextmanager, nullcontext
from hashlib import sha256
from io import BytesIO
import json
import logging
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
from threading import Thread
import unicodedata

import pikepdf
from bookmarks import BookmarkError, apply_bookmarks, describe_bookmarks
from print_profiles import ProfileError, attach_intent, attach_srgb, clear_pdfx_claim, get_profile, source_cmyk, source_icc
from export_settings import export_preset, export_settings, pdfwrite_settings
from color_conversion import (ColorConversionError, resolve_gray_icc, convert_rich_black,
                              gray_to_explicit_k, attach_gray_output_intent, preserve_solid_black_for_gray,
                              convert_spot_vectors, convert_device_n_images, use_k_page_blending, use_k_form_blending)
from pdfx import PDFXError, check_profile, finish_pdfx, pdfx_prefix
from page_transfer import convert_inserted_artwork, transfer_color_plan
from proof import ProofError, box_options, describe, describe_changed_geometry, page_box, page_proof, scan_plates, screen_page
from reader_render import ScreenReader, render_screen


class UserError(Exception):
    pass


class SignedPDF(UserError):
    pass


class MergeEncryption(UserError):
    pass


class PlateError(UserError):
    def __init__(self, hits):
        self.hits = hits
        self.pages = sorted(hits)
        details = "; ".join(f"{page}: {', '.join(sorted(hits[page]))}" for page in self.pages[:12])
        more = f"; dalších stran {len(self.pages) - 12}" if len(self.pages) > 12 else ""
        super().__init__("V kontrolních separacích zůstala barva mimo desku K. "
                         f"Strany a nalezené desky: {details}{more}.")


def open_pdf(path, password):
    try:
        return pikepdf.Pdf.open(path, password=password)
    except pikepdf.PasswordError as exc:
        if not password:
            raise UserError("Toto PDF vyžaduje heslo k otevření. Bez něj nelze šifrovaný obsah přečíst. "
                            "Omezení tisku a úprav lze odstranit bez hesla vlastníka, když se PDF otevře bez hesla.") from exc
        raise UserError("Zadejte platné stávající heslo k PDF.") from exc


def same_destination(dst, src):
    return dst.resolve() == src.resolve() or (dst.exists() and dst.samefile(src))


@contextmanager
def output_file(src, request, *, protected=()):
    dst = Path(request["output"])
    if dst.suffix.lower() != ".pdf":
        raise UserError("Výstupní soubor musí mít příponu .pdf.")
    original = None
    if request.get("replace_source"):
        destination = Path(request.get("replace_document") or src).resolve(strict=True)
        if dst.resolve() != destination or request["action"] != "save_document" or not request.get("overwrite"):
            raise UserError("Původní PDF nelze přepsat touto operací.")
        dst = destination
        original = dst.stat()
        if ((original.st_size, original.st_mtime_ns)
                != (request.get("source_size"), request.get("source_mtime_ns"))):
            raise UserError("Původní PDF se mezitím změnilo. Otevřete je znovu.")
    elif same_destination(dst, src):
        raise UserError("Pro výstup vyberte jiný soubor než vstupní PDF.")
    if any(same_destination(dst, path) for path in protected):
        raise UserError("Jako výstup vyberte jiný soubor než vstupní PDF.")
    with tempfile.TemporaryDirectory(prefix="pdftisk-", dir=dst.parent) as folder:
        pending = Path(folder) / "vystup.pdf"
        yield pending
        if any(same_destination(dst, path) for path in protected):
            raise UserError("Jako výstup vyberte jiný soubor než vstupní PDF.")
        if original is not None:
            if not same_file_state(original, dst.stat()):
                raise UserError("Původní PDF se mezitím změnilo. Otevřete je znovu.")
        if request.get("overwrite"):
            os.replace(pending, dst)
        else:
            publish_new_file(pending, dst)


def publish_new_file(pending, destination):
    if os.name == "nt":
        os.rename(pending, destination)  # Windows rename fails if the destination exists.
    else:
        os.link(pending, destination)


def signature_fields(pdf):
    acroform = pdf.Root.get("/AcroForm")
    visited = set()

    def walk(fields, parent_type=None):
        for field in fields:
            if not isinstance(field, pikepdf.Dictionary):
                continue
            if field.is_indirect:
                if field.objgen in visited:
                    continue
                visited.add(field.objgen)
            field_type = field.get("/FT", parent_type)
            if field_type == pikepdf.Name.Sig and isinstance(field.get("/V"), pikepdf.Dictionary):
                yield field
            yield from walk(field.get("/Kids", []), field_type)

    if isinstance(acroform, pikepdf.Dictionary):
        yield from walk(acroform.get("/Fields", []))


def clear_signatures(pdf, signed_fields):
    for field in signed_fields:
        if "/V" in field:
            del field["/V"]
        for widget in (field, *field.get("/Kids", [])):
            for key in ("/AP", "/AS"):
                if key in widget:
                    del widget[key]
    perms = pdf.Root.get("/Perms")
    if isinstance(perms, pikepdf.Dictionary):
        for key in ("/DocMDP", "/UR", "/UR3"):
            if key in perms:
                del perms[key]


def prepare_edit(pdf, request):
    signed = list(signature_fields(pdf))
    perms = pdf.Root.get("/Perms")
    has_permissions_signature = isinstance(perms, pikepdf.Dictionary) and any(
        key in perms for key in ("/DocMDP", "/UR", "/UR3")
    )
    if not (signed or has_permissions_signature):
        return False
    if not request.get("clear_signatures"):
        raise SignedPDF("PDF obsahuje digitální podpis. Úprava vytvoří kopii bez stávajících podpisů.")
    clear_signatures(pdf, signed)
    return True


def ghostscript_path(request):
    bundled = Path(__file__).resolve().parent / "ghostscript" / "bin" / "gswin64c.exe"
    exe = request.get("ghostscript") or str(bundled)
    if not (Path(exe).is_absolute() and Path(exe).is_file()):
        raise UserError("V aplikaci chybí součást Ghostscript. Použijte úplné sestavení PDF Blacksmith.")
    return exe


def stage_for_render(pdf, src, destination):
    if pdf.is_encrypted:
        pdf.save(destination, encryption=False, fix_metadata_version=False)
    else:
        shutil.copyfile(src, destination)


def stage_flatten_source(pdf, destination):
    # Render the entire sheet, including marks outside the display crop.
    crops = [(page, page.obj.get("/CropBox")) for page in pdf.pages]
    try:
        for page, _ in crops:
            page.obj.CropBox = page.mediabox
        pdf.save(destination, encryption=False, fix_metadata_version=False)
    finally:
        for page, crop in crops:
            if crop is None:
                if "/CropBox" in page.obj:
                    del page.obj["/CropBox"]
            else:
                page.obj.CropBox = crop


def _ghostscript_output(process, page_started):
    if page_started is None:
        return process.communicate(timeout=900)[0]

    lines, errors = [], []

    def read_output():
        try:
            for line in process.stdout:
                lines.append(line)
                if line.startswith(b"Page ") and (number := line[5:].strip()).isdigit():
                    page_started(int(number))
        except Exception as exc:
            # Propagate cancellation from a progress callback to the transaction.
            errors.append(exc)
            process.kill()

    reader = Thread(target=read_output)
    reader.start()
    try:
        process.wait(timeout=900)
    except subprocess.TimeoutExpired:
        process.kill()
        raise
    finally:
        reader.join()
    if errors:
        raise errors[0]
    return b"".join(lines)


def run_ghostscript(exe, folder, args, *, extra_env=None, page_started=None):
    env = os.environ.copy()
    # Ghostscript otherwise loads additional options and resources from these variables.
    for name in list(env):
        if name.upper() in {"GS_OPTIONS", "GS_LIB", "GS_FONTPATH", "GS_DEVICE"}:
            env.pop(name)
    if extra_env:
        env.update(extra_env)
    try:
        with subprocess.Popen(
            [exe, "-P-", "-dSAFER", "-dBATCH", "-dNOPAUSE", "-dPDFSTOPONERROR", *args],
            cwd=folder,
            env=env,
            stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
            creationflags=getattr(subprocess, "CREATE_NO_WINDOW", 0),
        ) as process:
            try:
                output = _ghostscript_output(process, page_started)
            except subprocess.TimeoutExpired:
                if process.poll() is None:
                    process.kill()
                raise
    except subprocess.TimeoutExpired as exc:
        raise UserError("Zpracování v Ghostscriptu překročilo časový limit 15 minut.") from exc
    log = output.decode("utf-8", errors="replace")
    if process.returncode:
        raise UserError(f"Ghostscript skončil s chybou {process.returncode}.\n{log.strip()[-2200:]}")
    return log


def srgb_conversion(pdf, folder):
    from PIL import ImageCms

    srgb = ImageCms.ImageCmsProfile(ImageCms.createProfile("sRGB")).tobytes()
    (folder / "srgb.icc").write_bytes(srgb)
    permitted = ["srgb.icc"]
    rgb_input = "srgb.icc"
    args = ["-dUsePDFX3Profile=false", "-sOutputICCProfile=srgb.icc"]
    if data := source_icc(pdf, b"RGB "):
        rgb_input = "zdroj-rgb.icc"
        (folder / rgb_input).write_bytes(data)
        permitted.append(rgb_input)
    if data := source_cmyk(pdf):
        (folder / "zdroj-cmyk.icc").write_bytes(data)
        permitted.append("zdroj-cmyk.icc")
        args.append("-sDefaultCMYKProfile=zdroj-cmyk.icc")
    return srgb, [*args, f"-sDefaultRGBProfile={rgb_input}", "--permit-file-read=" + os.pathsep.join(permitted)]


def restore_raster_geometry(source, rendered, dpi):
    for number, (page, raster) in enumerate(zip(source.pages, rendered.pages), 1):
        left, bottom, right, top = page_box(page, "mediabox")
        width, height = right-left, top-bottom
        _, _, raster_width, raster_height = map(float, raster.mediabox)
        unit = float(page.obj.get("/UserUnit", 1))
        angle = int(page.obj.get("/Rotate", 0)) % 360
        wanted = (height*unit, width*unit) if angle % 180 else (width*unit, height*unit)
        if (angle % 90 or min(width, height, raster_width, raster_height, unit) <= 0
                or any(abs(a-b) > 72/dpi + 0.01 for a, b in zip(wanted, (raster_width, raster_height)))):
            raise UserError(f"Zploštění by změnilo velikost nebo orientaci strany {number}.")
        # Ghostscript bakes page rotation into the image. Map its coordinates
        # back to the original sheet before restoring the page dictionaries.
        a, b, c, d, x, y = (
            (width, 0, 0, height, left, bottom),
            (0, height, -width, 0, right, bottom),
            (-width, 0, 0, -height, right, top),
            (0, -height, width, 0, left, top),
        )[angle // 90]
        matrix = (a/raster_width, b/raster_width, c/raster_height, d/raster_height, x, y)
        transform = " ".join(f"{value:.10f}" for value in matrix)
        raster.contents_add(f"q {transform} cm\n".encode("ascii"), prepend=True)
        raster.contents_add(b"\nQ\n")
        for key in ("/MediaBox", "/CropBox", "/TrimBox", "/BleedBox", "/ArtBox"):
            if key in page.obj:
                raster.obj[key] = pikepdf.Array(page.obj[key])
        for key in ("/Rotate", "/UserUnit"):
            if key in page.obj:
                raster.obj[key] = page.obj[key]


def verify_plates(exe, folder, pages, dpi=150, *, selection=None, on_batch=None):
    from PIL import Image

    page_numbers = range(1, pages + 1) if selection is None else selection
    plate_names = {"Cyan", "Magenta", "Yellow", "Black"}
    hits = {}
    # Render in bounded groups so large jobs do not accumulate plate TIFFs.
    batch = 4 if dpi > 150 else 10
    if on_batch:
        on_batch(0, len(page_numbers))
    for start in range(0, len(page_numbers), batch):
        numbers = page_numbers[start:start + batch]
        limits = ([f"-dFirstPage={numbers[0]}", f"-dLastPage={numbers[-1]}"] if selection is None
                  else ["-sPageList=" + ",".join(map(str, numbers))])
        run_ghostscript(exe, folder, [
            "-q", "-sDEVICE=tiffsep", f"-r{dpi}", "-sCompression=lzw", "-dDeviceGrayToK=true",
            *limits, "-sOutputFile=separace-%d.tif", "-f", "hotovo.pdf",
        ])
        plates = {}
        painted = {}
        for path in folder.glob("separace-*.tif"):
            number, sep, rest = path.stem.removeprefix("separace-").partition("(")
            if sep:
                plate = rest.removesuffix(")")
                number = int(number)
                plates.setdefault(number, set()).add(plate)
                if plate != "Black":
                    with Image.open(path) as image:
                        if image.mode != "L":
                            raise UserError(f"Ghostscript vytvořil nečekaný formát desky {plate}.")
                        if image.getextrema()[0] < 255:
                            painted.setdefault(number, set()).add(plate)
            path.unlink()
        if len(plates) != len(numbers) or any(not plate_names.issubset(names) for names in plates.values()):
            raise UserError("Ghostscript nevytvořil všechny očekávané tiskové separace.")
        for page, number in zip(numbers, sorted(plates)):
            if number in painted:
                hits[page] = painted[number]
        if on_batch:
            on_batch(start + len(numbers), len(page_numbers))
    if hits:
        raise PlateError(hits)


def fix_gray_blending(folder, hits, repair):
    candidates = sorted(page for page, plates in hits.items() if plates <= {"Cyan", "Magenta", "Yellow"})
    if not candidates:
        return []
    prepared = folder / "hotovo.pdf"
    with pikepdf.Pdf.open(prepared) as pdf:
        fixed = repair(pdf, candidates)
        if fixed:
            pdf.save(folder / "prolinani.pdf", fix_metadata_version=False)
    if fixed:
        os.replace(folder / "prolinani.pdf", prepared)
    return fixed


def verify_k_output(exe, folder, pages, proof_dpi, repair_dpi, request, progress):
    def checked(stage):
        return lambda done, total: progress(stage, done, total)

    try:
        verify_plates(exe, folder, pages, proof_dpi, on_batch=checked("verify"))
    except PlateError as exc:
        hits = exc.hits
    else:
        return [], []

    repaired = set()
    for repair in (use_k_page_blending, use_k_form_blending):
        progress("blend")
        fixed = fix_gray_blending(folder, hits, repair)
        if not fixed:
            continue
        repaired.update(fixed)
        hits = {page: plates for page, plates in hits.items() if page not in fixed}
        try:
            verify_plates(exe, folder, pages, proof_dpi, selection=fixed, on_batch=checked("verify_retry"))
        except PlateError as exc:
            hits.update(exc.hits)
        if not hits:
            return sorted(repaired), []

    error = PlateError(hits)
    if request.get("outline"):
        raise UserError(f"{error}\nVýstup se neuložil. Rastrovou opravu K lze použít při převodu bez křivek.") from error
    if not request.get("allow_raster"):
        raise UserError(f"{error}\nVýstup se neuložil. Pro tyto strany lze povolit rastrovou opravu K ({repair_dpi} dpi).") from error
    progress("raster")
    repair_k_pages(exe, folder, error.pages, repair_dpi, explicit_k=request.get("color_mode") == "k_cmyk")
    verify_plates(exe, folder, pages, proof_dpi, on_batch=checked("verify_retry"))
    return sorted(repaired - hits.keys()), error.pages


def repair_k_pages(exe, folder, pages, dpi=600, *, explicit_k=False):
    page_list = ",".join(map(str, pages))
    run_ghostscript(exe, folder, [
        "-sDEVICE=pdfimage8", f"-r{dpi}", "-sCompression=Flate", f"-sPageList={page_list}",
        "-dOverprint=/simulate", "-sOutputFile=oprava.pdf", "-f", "hotovo.pdf",
    ])
    with pikepdf.Pdf.open(folder / "hotovo.pdf") as pdf, pikepdf.Pdf.open(folder / "oprava.pdf") as raster:
        if len(raster.pages) != len(pages):
            raise UserError("Rastrová oprava vrátila jiný počet stran.")
        if explicit_k:
            gray_to_explicit_k(raster)
        for number, replacement in zip(pages, raster.pages):
            page = pdf.pages[number - 1]
            if (any(abs(float(a) - float(b)) > 72 / dpi + 0.01 for a, b in zip(page.mediabox, replacement.mediabox))
                    or page.obj.get("/Rotate", 0) != replacement.obj.get("/Rotate", 0)):
                raise UserError(f"Rastrová oprava by změnila velikost nebo orientaci strany {number}.")
            page.obj.Contents = pdf.copy_foreign(raster.make_indirect(replacement.obj.Contents))
            page.obj.Resources = pdf.copy_foreign(raster.make_indirect(replacement.obj.Resources))
            if "/Group" in page.obj:
                del page.obj["/Group"]
        pdf.save(folder / "opravene.pdf", fix_metadata_version=False)
    os.replace(folder / "opravene.pdf", folder / "hotovo.pdf")


def _no_progress(stage, done=0, total=0):
    pass


def transform(src, request, *, progress=None, gray_icc_sha256=None):
    report = progress or _no_progress
    color_mode = request.get("color_mode") or ("gray" if request.get("gray") else "unchanged")
    if color_mode not in ("unchanged", "gray", "rich_black", "k_cmyk"):
        raise UserError("Neznámý režim barevného převodu.")
    gray = color_mode in ("gray", "k_cmyk")
    explicit_k = color_mode == "k_cmyk"
    rich_black = color_mode == "rich_black"
    outline = request.get("outline", False)
    profile_key = request.get("profile", "")
    if (gray or rich_black) and profile_key:
        raise UserError("Nelze současně zvolit barevný režim K a běžný převod CMYK.")
    if rich_black and outline:
        raise UserError("Selektivní opravu složené černé nelze spojit s převodem textu na křivky.")
    decrypt = request.get("decrypt", False)
    preset = export_preset(request.get("preset", ""))
    if preset is None:
        raise UserError("Vyberte platnou předvolbu PDF.")
    mode = preset.get("mode")
    variant = preset.get("pdfx")
    if mode and (gray or rich_black or outline or decrypt or (profile_key and mode != "cmyk")):
        raise UserError("Pro tyto úpravy vyberte vlastní nastavení exportu.")
    if mode == "cmyk":
        profile_key = profile_key or preset["profile"]
    flatten = mode == "flatten"
    convert = gray or rich_black or outline or bool(profile_key) or mode in ("rewrite", "rgb", "flatten")
    view = request.get("view", {})
    if not (mode or convert or decrypt or "pages" in view):
        raise UserError("Vyberte alespoň jednu úpravu PDF.")
    options = export_settings(preset.get("options") if mode else request.get("export"))
    proof_dpi, repair_dpi = options["proof_dpi"], options["repair_dpi"]
    exe = ghostscript_path(request) if convert and not rich_black else None

    with open_pdf(src, request.get("pdf_password", "")) as pdf:
        source_pages = len(pdf.pages)
        selection = selected_pages(view, source_pages)
        if mode == "copy" and (selection is None or len(selection) == source_pages):
            report("save")
            with output_file(src, request) as pending:
                shutil.copyfile(src, pending)
            return f"Uložena kopie PDF. Počet stran {source_pages}."
        modified = prepare_edit(pdf, request)
        if selection is not None:
            modified = apply_page_order(pdf, list(pdf.pages), selection) or modified
        if gray:
            modified = bool(preserve_solid_black_for_gray(pdf)) or modified
        pages = len(pdf.pages)
        if rich_black:
            report("convert")
            changed = convert_rich_black(pdf)
            report("save")
            with output_file(src, request) as pending:
                pdf.save(pending, encryption=False, fix_metadata_version=False)
            return ("Uloženo PDF. Upravené operace složené černé: "
                    f"{changed}. Zachovány ostatní barvy a obrázky. Počet stran {pages}.")
        if not convert:
            if decrypt and not pdf.is_encrypted:
                raise UserError("Vstupní PDF už je bez šifrování a omezení heslem.")
            restricted_only = decrypt and pdf.user_password_matched and not request.get("pdf_password")
            report("save")
            with output_file(src, request) as pending:
                pdf.save(pending, encryption=pdf.is_encrypted and not decrypt, fix_metadata_version=False)
            if not decrypt:
                return f"Uloženo PDF. Počet stran {pages}."
            if restricted_only:
                return "Uložena kopie bez omezení tisku a úprav. Heslo vlastníka nebylo potřeba."
            return "Uložena kopie PDF bez hesla."

        if not pages:
            raise UserError("Vstupní PDF nemá žádné strany.")
        fixed, repaired = [], []
        if explicit_k:
            profile_key = request.get("k_profile") or "fogra51"
        profile = get_profile(profile_key, request.get("custom_icc", "")) if profile_key else None
        gray_icc, gray_label = resolve_gray_icc(
            request.get("gray_profile", "automatic"), request.get("gray_custom_icc", "")
        ) if gray else (None, "")
        if gray_icc_sha256 is not None:
            from print_pdf_stage import check_gray_profile
            check_gray_profile(gray_icc, gray_icc_sha256)

        if variant:
            check_profile(profile, variant)
        with tempfile.TemporaryDirectory(prefix="pdftisk-") as tmp:
            folder = Path(tmp)
            staged = folder / "vstup.pdf"
            if flatten:
                stage_flatten_source(pdf, staged)
            elif pdf.is_encrypted or modified:
                pdf.save(staged, encryption=False, fix_metadata_version=False)
            else:
                shutil.copyfile(src, staged)

            if flatten:
                args = ["-sDEVICE=pdfimage24", f"-r{preset['dpi']}", "-sCompression=Flate",
                        "-dPrinted=false", "-dTextAlphaBits=4", "-dGraphicsAlphaBits=4", "-dOverprint=/simulate"]
            else:
                printed = "false" if mode == "rgb" else "true"
                args = ["-sDEVICE=pdfwrite", "-dCompatibilityLevel=1.7", "-dAutoRotatePages=/None",
                        "-dPreserveAnnots=false", f"-dPrinted={printed}", *pdfwrite_settings(options)]
                if mode:
                    args.extend(["-dEmbedAllFonts=true", "-dSubsetFonts=true"])
            args.append("-sOutputFile=hotovo.pdf")
            srgb = None
            if gray:
                args.extend([
                    "-sColorConversionStrategy=Gray", "-dProcessColorModel=/DeviceGray",
                    "-sBlendConversionStrategy=Simple", "-dPreserveSeparation=false", "-dPreserveDeviceN=false",
                    "-dUsePDFX3Profile=false",
                ])
                permitted = []
                if gray_icc:
                    (folder / "gray-output.icc").write_bytes(gray_icc)
                    args.append("-sOutputICCProfile=gray-output.icc")
                    permitted.append("gray-output.icc")
                source = source_cmyk(pdf)
                if source:
                    (folder / "source-cmyk.icc").write_bytes(source)
                    args.append("-sDefaultCMYKProfile=source-cmyk.icc")
                    permitted.append("source-cmyk.icc")
                if permitted:
                    args.append("--permit-file-read=" + os.pathsep.join(permitted))
            elif profile:
                (folder / "cil.icc").write_bytes(profile[0])
                source = source_cmyk(pdf)
                source_path = "cil.icc"
                if source and source != profile[0]:
                    (folder / "zdroj.icc").write_bytes(source)
                    source_path = "zdroj.icc"
                args.extend([
                    "-sColorConversionStrategy=CMYK", "-dProcessColorModel=/DeviceCMYK",
                    "-sBlendConversionStrategy=Simple", "-dUsePDFX3Profile=false",
                    f"--permit-file-read=cil.icc{os.pathsep}{source_path}",
                    "-sOutputICCProfile=cil.icc", f"-sDefaultCMYKProfile={source_path}",
                ])
            elif mode in ("rgb", "flatten"):
                srgb, color_args = srgb_conversion(pdf, folder)
                args.extend(color_args)
                if not flatten:
                    args.extend(["-sColorConversionStrategy=RGB", "-dProcessColorModel=/DeviceRGB",
                                 "-dPreserveDeviceN=false", "-dPreserveSeparation=false"])
            elif mode == "rewrite":
                args.append("-sColorConversionStrategy=LeaveColorUnchanged")
            if explicit_k:
                args.append("-dMaxInlineImageSize=0")
            if outline:
                args.append("-dNoOutputFonts=true")
            inputs = ["vstup.pdf"]
            if variant:
                pdfx_prefix(folder, profile, variant)
                args.extend([f"-dPDFX={variant}", "-dPDFACompatibilityPolicy=2", "-r300",
                             "-dMaxInlineImageSize=0", "-dPreserveSeparation=false", "-dPreserveDeviceN=false"])
                inputs.insert(0, "pdfx.ps")
            if mode and not flatten:
                args.extend(["-c", "<< /NeverEmbed [] >> setdistillerparams"])
            report("convert", 0, pages)

            def page_started(number):
                if 1 < number <= pages:
                    report("convert", number - 1, pages)

            log = run_ghostscript(exe, folder, [*args, "-f", *inputs],
                                  page_started=page_started if progress else None)
            report("postprocess")

            with pikepdf.Pdf.open(folder / "hotovo.pdf") as finished:
                if len(finished.pages) != pages:
                    raise UserError("Počet stran v převedeném PDF se liší od vstupu.")
                if gray:
                    revised = convert_spot_vectors(finished)
                    revised = convert_device_n_images(finished) or revised
                    if "/OutputIntents" in finished.Root:
                        del finished.Root["/OutputIntents"]
                        revised = True
                    clear_pdfx_claim(finished)
                    if explicit_k:
                        converted_vectors, converted_images = gray_to_explicit_k(finished)
                        attach_intent(finished, *profile)
                        revised = True
                    elif gray_icc:
                        attach_gray_output_intent(finished, gray_icc, gray_label)
                        revised = True
                    if revised:
                        finished.save(folder / "vystup-upraveny.pdf", fix_metadata_version=False)
                elif variant:
                    finish_pdfx(pdf, finished, folder / "vystup-upraveny.pdf", variant, profile,
                                Path(request["input"]).stem)
                elif profile:
                    attach_intent(finished, *profile)
                    finished.save(folder / "vystup-upraveny.pdf", fix_metadata_version=False)
                elif srgb is not None:
                    if flatten:
                        restore_raster_geometry(pdf, finished, preset["dpi"])
                    attach_srgb(finished, srgb)
                    finished.save(folder / "vystup-upraveny.pdf", min_version="1.7", fix_metadata_version=False)
                elif mode == "rewrite":
                    if "/OutputIntents" in pdf.Root:
                        finished.Root.OutputIntents = finished.copy_foreign(pdf.make_indirect(pdf.Root.OutputIntents))
                    clear_pdfx_claim(finished)
                    finished.save(folder / "vystup-upraveny.pdf", fix_metadata_version=False)
            revised_pdf = folder / "vystup-upraveny.pdf"
            if revised_pdf.exists():
                os.replace(revised_pdf, folder / "hotovo.pdf")
            if gray:
                fixed, repaired = verify_k_output(exe, folder, pages, proof_dpi, repair_dpi, request, report)
            report("save")
            with output_file(src, request) as pending:
                shutil.copyfile(folder / "hotovo.pdf", pending)
    lines = [f"Uloženo PDF. Počet stran {pages}."]
    if mode:
        lines.append(f"Předvolba {preset['name']}.")
    if gray:
        lines.append(f"Separace při {proof_dpi} dpi ověřeny na všech stranách. C, M, Y i případné přímé desky jsou prázdné.")
        if explicit_k:
            lines.append(f"Explicitní DeviceCMYK C0 M0 Y0 Kx. Operace: {converted_vectors}, obrázky: {converted_images}.")
        lines.append(f"Gray ICC pro přepočet: {gray_label}.")
    if fixed:
        lines.append(f"Opraveno prolínání průhlednosti na stranách: {len(fixed)}.")
    if repaired:
        lines.append(f"Rastrová oprava {repair_dpi} dpi na stranách " + ", ".join(map(str, repaired)) + ".")
    if profile:
        lines.append(f"Výstupní profil CMYK: {profile[1]}. Profil ICC je vložen v PDF.")
    if variant:
        lines.append("Ověřeny rámečky, vložená písma, ICC profil, barvy a pravidla průhlednosti.")
    if outline:
        lines.append("Text zpracován v režimu převodu na křivky.")
    if "substitut" in log.lower() or "couldn't find a font" in log.lower():
        lines.append("Ghostscript hlásí náhradu písma. Zkontrolujte vzhled výstupu.")
    return "\n".join(lines)


def unlock_reader(reader, password):
    from pyhanko.pdf_utils.crypt import AuthStatus

    if reader.encrypted and reader.decrypt(password).status == AuthStatus.FAILED:
        raise UserError("Zadejte platné stávající heslo k PDF.")


def signature_box(reader):
    from math import ceil, floor

    page, _ = reader.find_page_for_modification(0)
    node = page.get_object()
    crop = media = None
    for _ in range(100):
        if crop is None and "/CropBox" in node:
            crop = node["/CropBox"]
        if media is None and "/MediaBox" in node:
            media = node["/MediaBox"]
        if crop is not None and media is not None:
            break
        if "/Parent" not in node:
            break
        node = node["/Parent"]
    box = crop if crop is not None else media
    if box is None:
        raise UserError("Nelze určit rozměry první strany pro viditelný podpis.")
    left, bottom, right, top = (float(x) for x in box)
    x1, x2 = max(ceil(left) + 10, floor(right) - 185), floor(right) - 10
    y1, y2 = ceil(bottom) + 10, min(floor(top) - 10, ceil(bottom) + 58)
    if x2 - x1 < 35 or y2 - y1 < 18:
        raise UserError("První strana je pro viditelný podpis příliš malá.")
    return x1, y1, x2, y2


def sign(src, request):
    from uuid import uuid4

    from pyhanko.pdf_utils.incremental_writer import IncrementalPdfFileWriter
    from pyhanko.pdf_utils.reader import PdfFileReader
    from pyhanko.sign import fields, signers
    from pyhanko.stamp import TextStampStyle

    cert = Path(request["certificate"])
    if not cert.is_file():
        raise UserError("Vyberte soubor s osobním certifikátem .p12 nebo .pfx.")
    signer = signers.SimpleSigner.load_pkcs12(
        str(cert), passphrase=request.get("cert_password", "").encode("utf-8")
    )
    if signer is None:
        raise UserError("Certifikát se nepodařilo otevřít. Zkontrolujte soubor, soukromý klíč a heslo.")

    with src.open("rb") as stream:
        reader = PdfFileReader(stream)
        if reader.encrypted:
            raise UserError("Před podepsáním uložte kopii PDF bez hesla v režimu Upravit.")
        previous = reader.embedded_regular_signatures
        if any(sig.docmdp_level == fields.MDPPerm.NO_CHANGES for sig in previous):
            raise UserError("Platná pravidla certifikace v PDF zakazují další změny.")
        empty = list(fields.enumerate_sig_fields(reader, filled_status=False))
        existing = bool(empty)
        if len(empty) > 1:
            raise UserError("PDF má několik prázdných podpisových polí. V této verzi lze "
                            "automaticky vyplnit jedno připravené pole.")
        if existing:
            name, _, _ = empty[0]
            new_field = None
        else:
            if any(sig.docmdp_level is not None for sig in previous):
                raise UserError("Certifikované PDF musí mít pro další podpis připravené podpisové pole.")
            name = f"Podpis-{uuid4().hex[:12]}"
            box = signature_box(reader) if request.get("visible") else None
            new_field = fields.SigFieldSpec(name, box=box)

        writer = IncrementalPdfFileWriter(stream, prev=reader)
        pdf_signer = signers.PdfSigner(
            signers.PdfSignatureMetadata(
                field_name=name, md_algorithm="sha256", subfilter=fields.SigSeedSubFilter.PADES,
            ),
            signer,
            stamp_style=TextStampStyle(stamp_text="Digitální podpis\n%(ts)s"),
            new_field_spec=new_field,
        )
        with output_file(src, request) as pending:
            with pending.open("wb") as file:
                pdf_signer.sign_pdf(writer, output=file, existing_fields_only=existing)
    return f"Uloženo podepsané PDF.\nPodepisující {signer.signing_cert.subject.human_friendly}.\nPole {name}."


def yes_no(value):
    if value is None:
        return "nelze určit"
    return "ano" if value else "ne"


def verify(src, request):
    import ssl

    from asn1crypto import x509
    from pyhanko.keys import load_certs_from_pemder
    from pyhanko.pdf_utils.reader import PdfFileReader
    from pyhanko.sign.fields import enumerate_sig_fields
    from pyhanko.sign.validation import EmbeddedPdfSignature, validate_pdf_signature, validate_pdf_timestamp
    from pyhanko.sign.validation.settings import KeyUsageConstraints
    from pyhanko_certvalidator import ValidationContext

    roots = []
    if sys.platform == "win32":
        for der, encoding, _purpose in ssl.enum_certificates("ROOT"):
            if encoding == "x509_asn":
                try:
                    roots.append(x509.Certificate.load(der))
                except ValueError:
                    continue
    custom = request.get("trust", "")
    extra = list(load_certs_from_pemder([custom])) if custom else []
    if custom and not extra:
        raise UserError("Soubor s důvěryhodným kořenem neobsahuje certifikát PEM ani DER.")

    with src.open("rb") as file:
        reader = PdfFileReader(file)
        unlock_reader(reader, request.get("pdf_password", ""))
        signatures = list(enumerate_sig_fields(reader, filled_status=True))
        if not signatures:
            return "V PDF nebyl nalezen žádný vložený digitální podpis."
        result = [f"Podpisy a dokumentová časová razítka ({len(signatures)})",
                  "Offline kontrola. Aktuální stav odvolání u vydavatele se neověřuje."]
        coverage = {
            "ENTIRE_FILE": "celý aktuální soubor",
            "ENTIRE_REVISION": "dřívější úplná revize",
            "CONTIGUOUS_BLOCK_FROM_START": "neúplný rozsah",
            "UNCLEAR": "nejasný rozsah",
        }
        for name, _, field in signatures:
            result.extend(("", str(name)))
            try:
                sig = EmbeddedPdfSignature(reader, field, name)
                context = ValidationContext(
                    trust_roots=roots if sys.platform == "win32" else None,
                    extra_trust_roots=extra,
                    allow_fetching=False,
                    revocation_mode="soft-fail",
                )
                timestamp = sig.sig_object.get("/Type") == "/DocTimeStamp"
                if timestamp:
                    status = validate_pdf_timestamp(sig, context)
                    is_valid = status.intact and status.valid and status.trusted and status.docmdp_ok
                else:
                    # Let either signing key usage qualify, including certificates with both.
                    status = validate_pdf_signature(
                        sig, context,
                        key_usage_settings=KeyUsageConstraints(
                            key_usage={"digital_signature", "non_repudiation"}, match_all_key_usages=False
                        ),
                    )
                    is_valid = status.bottom_line
                cert = sig.signer_cert
                result.extend([
                    f"  {'Časové razítko' if timestamp else 'Podepisující'}  {cert.subject.human_friendly}",
                    f"  Vydavatel  {cert.issuer.human_friendly}",
                    f"  Integrita podpisu  {yes_no(status.intact)}",
                    f"  Kryptograficky platný  {yes_no(status.valid)}",
                    f"  Důvěryhodný řetězec certifikátů  {yes_no(status.trusted)}",
                    f"  Rozsah podpisu  {coverage.get(getattr(status.coverage, 'name', ''), 'nelze určit')}",
                    f"  Změny v souladu s pravidly podpisu  {yes_no(status.docmdp_ok)}",
                    f"  Výsledek offline kontroly  {'ověřeno' if is_valid else 'neověřeno'}",
                ])
                time = getattr(status, "timestamp", None) if timestamp else sig.self_reported_timestamp
                if time:
                    title = "Čas razítka" if timestamp else "Čas uvedený podepisujícím"
                    result.append(f"  {title}  {time.isoformat(sep=' ', timespec='seconds')}")
                time_status = getattr(status, "timestamp_validity", None)
                if time_status is not None:
                    ts_valid = time_status.intact and time_status.valid and time_status.trusted
                    result.append(f"  Ověřené časové razítko  {yes_no(ts_valid)}")
            except Exception as exc:
                # A damaged or unsupported signature must not hide other fields.
                result.append(f"  Podpis se nepodařilo ověřit ({type(exc).__name__}).")
    return "\n".join(result)


def selected_pages(view, count):
    if "pages" not in view:
        return None
    pages = view["pages"]
    if (not isinstance(pages, list) or not pages
            or any(type(number) is not int or not 1 <= number <= count for number in pages)):
        raise UserError("Výběr stran obsahuje neplatné číslo stránky.")
    return sorted(set(pages))


def document_order(view, pages):
    order = view.get("order", list(range(1, pages + 1)))
    if (not isinstance(order, list) or not order or len(order) > pages
            or any(type(page) is not int or not 1 <= page <= pages for page in order)
            or len(set(order)) != len(order)):
        raise UserError("Pořadí stran neodpovídá otevřenému PDF.")
    return order


def page_rotations(rotations, count):
    if (not isinstance(rotations, list) or len(rotations) != count
            or any(type(angle) is not int or angle not in (0, 90, 180, 270) for angle in rotations)):
        raise UserError("Otočení stran má neplatný formát.")
    return rotations


def apply_page_order(pdf, pages, order):
    if order == list(range(1, len(pages) + 1)):
        return False
    selected = [pages[number - 1] for number in order]
    labels = [page.label for page in selected] if "/PageLabels" in pdf.Root else None
    # Reuse the page objects so links can still target retained pages.
    del pdf.pages[:]
    pdf.pages.extend(selected)
    if labels is not None:
        numbers = []
        for index, label in enumerate(labels):
            numbers.extend([index, pikepdf.Dictionary(P=label)])
        pdf.Root.PageLabels = pikepdf.Dictionary(Nums=pikepdf.Array(numbers))
    return True


def inspect_document(src, request, *, raster=False, reader=None):
    view = request.get("view", {})
    password = request.get("pdf_password", "")
    action = request["action"]
    reusable = reader if action in ("describe", "screen", "thumbnail") else None
    source = nullcontext(reusable.document(src, password, open_pdf)) if reusable else open_pdf(src, password)
    with source as pdf:
        if not len(pdf.pages):
            raise UserError("Vstupní PDF nemá žádné strany.")
        if action == "reader_notes":
            page = view.get("page")
            if type(page) is not int or not 1 <= page <= len(pdf.pages):
                raise UserError("Vyberte existující stranu PDF.")
            notes = []
            for item in pdf.pages[page - 1].obj.get("/Annots", []):
                if not isinstance(item, pikepdf.Dictionary):
                    continue
                if str(item.get("/Subtype")) not in {
                    "/Text", "/FreeText", "/Highlight", "/Underline", "/StrikeOut",
                    "/Squiggly", "/Stamp", "/Ink", "/Line", "/Square", "/Circle",
                    "/Polygon", "/PolyLine", "/Caret",
                }:
                    continue
                if int(item.get("/F", 0)) & 35:  # invisible, hidden or no-view
                    continue
                body = item.get("/Contents")
                if not isinstance(body, pikepdf.String) or not str(body).strip():
                    continue
                author = item.get("/T")
                prefix = str(author).strip() if isinstance(author, pikepdf.String) else ""
                notes.append((prefix + "\n" if prefix else "") + str(body).strip())
            return "\n\n".join(notes).replace("\x00", "")
        if action == "describe":
            result = {**describe(pdf), "bookmarks": describe_bookmarks(pdf)}
            guides = read_guide_pages(pdf)
            if guides:
                result["blacksmith_guides"] = guides
            return result
        if action in ("screen", "thumbnail") and raster:
            rendered = render_screen(pdf, src, view, password, thumbnail=action == "thumbnail", reader=reusable,
                                     hidden=view.get("hidden_objects", ()))
            if rendered is not None:
                return rendered
        exe = ghostscript_path(request)
        if action in ("screen", "thumbnail") and view.get("hidden_objects"):
            from working_view import working_page
            payload = working_page(pdf, view.get("page", 1), view["hidden_objects"])
            with tempfile.TemporaryDirectory(prefix="pdf-work-view-") as folder:
                copy = Path(folder) / "page.pdf"
                copy.write_bytes(payload)
                with open_pdf(copy, "") as projected:
                    return screen_page(projected, copy, {**view, "page": 1}, exe, run_ghostscript,
                                       stage_for_render, thumbnail=action == "thumbnail")
        if action in ("screen", "thumbnail", "print_page"):
            result = screen_page(pdf, src, view, exe, run_ghostscript, stage_for_render,
                                 printed=action == "print_page", thumbnail=action == "thumbnail")
            if action == "print_page":
                from print_pdf_plan import VERSION
                result["print_plan_version"] = VERSION
            return result
        if action == "scan":
            order = document_order(view, len(pdf.pages))
            settings = export_settings(request.get("export"))
            return scan_plates(pdf, src, {**view, "order": order, "proof_dpi": settings["proof_dpi"]},
                               exe, run_ghostscript, stage_for_render)
        return page_proof(pdf, src, view, exe, run_ghostscript, stage_for_render)


def save_page_edits(src, request):
    view = request.get("view", {})
    password = request.get("pdf_password", "")
    with output_file(src, request) as pending, open_pdf(src, password) as pdf:
        prepare_edit(pdf, request)
        write_page_edits(pdf, src, password, pending, view)
    return "Uložena upravená kopie PDF."


def is_page_local(request, cleared_signatures):
    return (request.get("page_local") is True and not cleared_signatures
            and not request.get("view", {}).keys() & {"order", "rotations", "bookmarks"})


def describe_edit(pdf, request, changed, cleared_signatures, *, pending=None):
    if is_page_local(request, cleared_signatures):
        # Certify geometry against the actual written revision when available.
        # Optional metadata must not turn a successful edit into a failure.
        geometry = None
        try:
            if pending is not None:
                with open_pdf(pending, request.get("pdf_password", "")) as written:
                    if len(written.pages) == len(pdf.pages):
                        geometry = describe_changed_geometry(written, changed)
            else:
                geometry = describe_changed_geometry(pdf, changed)
        except (OSError, UserError, pikepdf.PdfError, ValueError, TypeError, RuntimeError):
            pass
        return {"pages": len(pdf.pages), "changed_pages": changed,
                "changed_page_geometry": geometry}
    if pending is not None:
        with open_pdf(pending, request.get("pdf_password", "")) as written:
            return {**describe(written), "bookmarks": describe_bookmarks(written)}
    return {**describe(pdf), "bookmarks": describe_bookmarks(pdf)}


def write_page_edits(pdf, src, password, pending, view):
    pages = list(pdf.pages)
    order = document_order(view, len(pages))
    rotations = page_rotations(view.get("rotations", [0] * len(pages)), len(pages))
    apply_bookmarks(pdf, view.get("bookmarks", []))
    for page, angle in zip(pages, rotations):
        if angle:
            page.rotate(angle, relative=True)
    if len(order) == len(pages):
        apply_page_order(pdf, pages, order)
        pdf.save(pending, encryption=pdf.is_encrypted, fix_metadata_version=False)
    else:
        with (open_pdf(src, password) if pdf.is_encrypted else pikepdf.Pdf.new()) as kept:
            copy_page_subset(pdf, kept, [number - 1 for number in order],
                             subset_attributes(pdf), pending, keep_document_options=True)


def apply_text_block(pdf, page, edits, models):
    from text_block import insert_block, replace_block
    edit_block = insert_block if edits.get("insert") is True else replace_block
    return edit_block(pdf, page, edits, models)


def swap_document_face(src, request):
    from save_font_plan import swap_plan, require
    from save_font_subset import digest, replace_page_faces, verify_page_faces, verify_swap_positions
    password = request.get("pdf_password", "")
    if (not request.get("output") or request.get("overwrite") or request.get("replace_source")
            or request.get("text_edit") or not is_page_local(request, False)):
        raise UserError("Náhrada vyžaduje novou pracovní kopii.")
    state = src.stat()
    checksum = digest(src)
    try:
        with output_file(src, request) as pending:
            with open_pdf(src, password) as doc:
                # The editor retains pending page order, rotations and bookmarks.
                # Only font resources change in this physical revision.
                document_order({"order": request.get("swap_order", list(range(1, len(doc.pages)+1)))}, len(doc.pages))
                if list(signature_fields(doc)) or "/Perms" in doc.Root:
                    raise UserError("Hromadná náhrada v podepsaném PDF není podporována.")
                data = {}
                check = swap_plan(doc, checksum, request, write_data=data)
                if not check["ready"] or check["plan_id"] != request.get("swap_plan_id"):
                    raise UserError("Dokument nebo písmo se změnilo. Zopakujte kontrolu náhrady.")
                from save_font_subset import backup_faces, adjust_faces
                adjust = request.get("adjust")
                backup = backup_faces(doc, data, adjust) if adjust else None
                changed, expected = replace_page_faces(doc, data)
                if adjust:
                    backup = adjust_faces(doc, data, adjust, backup)
                clear_pdfx_claim(doc)
                doc.save(pending, encryption=doc.is_encrypted, fix_metadata_version=False)
                with open_pdf(pending, password) as written:
                    require(len(written.pages) == len(doc.pages), "pages")
                    verify_page_faces(written, data, expected)
                verify_swap_positions(src, pending, changed, password, adjusted=bool(adjust))
                result = describe_edit(doc, request, changed, False, pending=pending)
                if backup:
                    result.update(backup=backup, face_name=data["identity"]["name"])
            if not same_file_state(state, src.stat()) or digest(src) != checksum:
                raise UserError("Dokument se během náhrady změnil.")
    except UserError:
        raise
    except Exception as exc:
        raise UserError("Náhradu nelze bezpečně dokončit. Dokument zůstal beze změn.") from exc
    return {**result, "message": f"Písmo bylo nahrazeno. Počet upravených stran: {len(changed)}."}


def edit_text_document(src, request):
    from text_edit import TextError, describe_text, replace_runs
    from working_view import capture_working_targets, remap_working_targets

    view, password = request.get("view", {}), request.get("pdf_password", "")
    def selected(pdf):
        number = view.get("page", 1)
        if type(number) is not int or not 1 <= number <= len(pdf.pages):
            raise UserError("Vyberte existující stránku PDF.")
        return pdf.pages[number-1]

    models = request.get("text_fonts") or Path(__file__).resolve().parent / "text-fonts"
    if request["action"] == "text_preview":
        from working_view import copy_view_catalog
        if not view.get("region") or view.get("hidden_objects"):
            raise UserError("Pro tento výřez není náhled textu dostupný.")
        # Always open a private document. Neither the reader cache nor the
        # user's draft may acquire new fonts, changed streams or annotations.
        with open_pdf(src, password) as pdf:
            try:
                apply_text_block(pdf, selected(pdf), request["text_edit"], models)
            except TextError as exc:
                raise UserError(str(exc)) from exc
            with pikepdf.Pdf.new() as preview:
                preview.add_pages_from(pdf, [view.get("page", 1)-1], forms="preserve", outlines="ignore")
                copy_view_catalog(pdf, preview)
                buffer = BytesIO()
                preview.save(buffer)
                rendered = render_screen(preview, buffer.getvalue(), {**view, "page": 1}, "")
                if rendered is None:
                    raise UserError("Náhled textu nelze vykreslit.")
                return rendered

    if request["action"] in ("text_probe", "text_background"):
        with open_pdf(src, password) as pdf:
            page = selected(pdf)
            if request["action"] == "text_probe":
                return {"text_page": describe_text(page, view.get("blocked_text", ()),
                                                   set(view.get("blocked_objects", ())))}
            from text_block import strip_selection
            from working_view import check_text_projection, copy_view_catalog, hidden_paints
            from object_edit import ObjectError
            try:
                hidden = view.get("hidden_objects", ())
                check_text_projection(page, request.get("text_selection"), hidden)
                with hidden_paints(pdf, page, hidden):
                    operators, _, _ = strip_selection(pdf, page, request.get("text_selection"))
                    with pikepdf.Pdf.new() as clean:
                        clean.add_pages_from(pdf, [view.get("page", 1)-1], forms="preserve", outlines="ignore")
                        copy_view_catalog(pdf, clean)
                        clean.pages[0].obj.Contents = clean.make_stream(pikepdf.unparse_content_stream(operators))
                        buffer = BytesIO()
                        clean.save(buffer)
                        rendered = render_screen(clean, buffer.getvalue(), {**view, "page": 1}, "")
            except (TextError, ObjectError) as exc:
                raise UserError(str(exc)) from exc
            if rendered is None:
                raise UserError("Podklad textu se nepodařilo vykreslit.")
            return rendered
    source_state = src.stat()
    with output_file(src, request) as pending:
        with open_pdf(src, password) as pdf:
            cleared = prepare_edit(pdf, request)
            page = selected(pdf)
            tracked = capture_working_targets(page, request)
            try:
                edits = request.get("text_edit", {})
                written_block = 0
                if "block" in edits:
                    written_block = apply_text_block(pdf, page, edits, models)
                else:
                    replace_runs(pdf, selected(pdf), edits, models)
            except TextError as exc:
                raise UserError(str(exc)) from exc
            clear_pdfx_claim(pdf)
            write_page_edits(pdf, src, password, pending, view)
            description = describe_edit(pdf, request, [view.get("page", 1)], cleared, pending=pending)
            if tracked and "changed_pages" in description:
                description["working_remap"] = remap_working_targets(page, tracked)
            if written_block:
                description["written_text_block"] = written_block
        if not same_file_state(source_state, src.stat()):
            raise UserError("Původní PDF se mezitím změnilo. Otevřete je znovu.")
    return {**description, "message": "Text byl upraven v otevřené kartě."}


# Extended Save As stores only non-printing, page-local guide geometry.
# Keep these records out of content streams, annotations and document history.
_GUIDE_KEY = "/PBLayoutGuides"
_GUIDE_LIMIT = 4 << 20


def validate_guide_page(record):
    def fields(item, keys, switches):
        if (type(item) is not dict or set(item) != set(keys.split()) | set(switches.split())
                or any(type(item[k]) is not bool for k in switches.split())):
            raise ValueError("invalid guide fields")
    fields(record, "Version Groups Lines", "Locked Hidden")
    groups, lines = record["Groups"], record["Lines"]
    groups = [] if groups is None else groups
    if (type(record["Version"]) is not int or record["Version"] != 1
            or type(groups) is not list or type(lines) is not list
            or not 1 <= len(lines) <= 8192 or len(groups) > len(lines)):
        raise ValueError("invalid guide counts")
    for group in groups:
        fields(group, "Name", "Locked Hidden Collapsed")
        name = group["Name"]
        if (type(name) is not str or not name.strip() or len(name) > 512 or
                not name.isprintable() or "\\" in name or name.startswith("/")):
            raise ValueError("invalid guide group name")
    members = set()
    for line in lines:
        fields(line, "Axis Coordinate RGB Group", "Locked Hidden")
        rgb, value, group = line["RGB"], line["Coordinate"], line["Group"]
        if (type(line["Axis"]) is not int or line["Axis"] not in (0, 1)
                or type(value) not in (int, float) or not -1e8 <= value <= 1e8
                or type(rgb) is not list or len(rgb) != 3
                or any(type(k) is not int or not 0 <= k <= 255 for k in rgb)
                or type(group) is not int or not 0 <= group <= len(groups)):
            raise ValueError("invalid guide line")
        if group:
            members.add(group)
    if len(members) != len(groups):
        raise ValueError("empty guide group")


def read_guide_pages(doc, *, strict=False):
    pages, remaining = {}, _GUIDE_LIMIT
    for number, page in enumerate(doc.pages, 1):
        try:
            if _GUIDE_KEY not in page.obj:
                continue
            chunks = page.obj[_GUIDE_KEY]
            if not isinstance(chunks, pikepdf.Array) or not 1 <= len(chunks) <= 64:
                raise ValueError("unknown guide format")
            data = bytearray()
            for chunk in chunks:
                if not isinstance(chunk, pikepdf.String) or len(bytes(chunk)) > 16384:
                    raise ValueError("invalid guide data")
                data.extend(bytes(chunk))
                remaining -= len(bytes(chunk))
                if remaining < 0:
                    raise ValueError("too much guide data")
            record = json.loads(data.decode("ascii"))
            validate_guide_page(record)
            pages[str(number)] = record
        except (ValueError, TypeError, RecursionError, OverflowError, pikepdf.PdfError) as exc:
            if strict:
                raise UserError("Neznámá nebo poškozená vodítka. Použijte standardní PDF.") from exc
            if remaining < 0:
                break
    return pages


def save_extended_document(src, request):
    password, view = request.get("pdf_password", ""), request.get("view", {})
    pages = request["blacksmith_guides"]
    if request.get("replace_source") or not isinstance(pages, dict):
        raise UserError("Rozšířené PDF vyžaduje platná vodítka a uložení do kopie.")
    state = src.stat()
    with output_file(src, request) as pending:
        with open_pdf(src, password) as doc:
            prepare_edit(doc, request)
            order = document_order(view, len(doc.pages))
            read_guide_pages(doc, strict=True)
            expected, total = {}, 0
            if not set(pages).issubset({str(n) for n in range(1, len(doc.pages)+1)}):
                raise UserError("Vodítka neodpovídají stranám dokumentu.")
            for index, n in enumerate(order, 1):
                obj = doc.pages[n-1].obj
                if _GUIDE_KEY in obj:
                    del obj[_GUIDE_KEY]
                if str(n) not in pages:
                    continue
                record = pages[str(n)]
                try:
                    validate_guide_page(record)
                    data = json.dumps(record, ensure_ascii=True, separators=(",", ":"), allow_nan=False).encode("ascii")
                except (ValueError, TypeError) as exc:
                    raise UserError("Zkontrolujte vodítka a názvy jejich skupin.") from exc
                total += len(data)
                if len(data) > 1 << 20 or total > _GUIDE_LIMIT:
                    raise UserError("Příliš mnoho vodítek pro rozšířené PDF.")
                obj[_GUIDE_KEY] = pikepdf.Array(pikepdf.String(data[i:i+16384]) for i in range(0,len(data),16384))
                expected[str(index)] = record
            if view.keys() & {"order", "rotations", "bookmarks"}:
                write_page_edits(doc, src, password, pending, view)
            else:
                doc.save(pending, encryption=doc.is_encrypted, fix_metadata_version=False)
        with open_pdf(pending, password) as saved:
            if len(saved.pages) != len(order) or read_guide_pages(saved, strict=True) != expected:
                raise UserError("Ověření vodítek v uloženém PDF selhalo.")
        if not same_file_state(state, src.stat()):
            raise UserError("Původní PDF se během ukládání změnilo.")
    return "Rozšířené PDF bylo uloženo."


def save_document(src, request):
    if "blacksmith_guides" in request:
        return save_extended_document(src, request)
    if request.get("view", {}).keys() & {"rotations", "bookmarks"}:
        save_page_edits(src, request)
    else:
        with output_file(src, request) as pending:
            shutil.copyfile(src, pending)
    return "PDF bylo uloženo."


def edit_object_document(src, request):
    from object_edit import (ObjectError, crop_motion_preview, crop_preview, describe_objects, draws, has_xfa, modify_page, paste_object,
                             pikepdf_operators, selected_draws, snapshot_object)

    view = request.get("view", {})
    edit = request.get("object_edit", {})
    password = request.get("pdf_password", "")
    action = request["action"]
    operation = edit.get("operation")
    ordering = operation in {"raise_object", "lower_object", "raise_to_front", "lower_to_back"}
    grouping = operation in {"group_objects", "ungroup_objects", "rename_object_group"}
    extracting = operation == "extract_group_member"
    inserting_member = operation == "insert_group_member"
    layer_move = operation == "move_layers"
    exact_remap = layer_move or ordering or grouping or extracting or inserting_member or operation == "delete"
    state = src.stat()

    def select(document):
        number, rotation = view.get("page", 1), view.get("rotation", 0)
        if type(number) is not int or not 1 <= number <= len(document.pages):
            raise UserError("Vyberte existující stranu PDF.")
        if type(rotation) is not int or rotation not in (0, 90, 180, 270):
            raise UserError("Strana má neplatné otočení.")
        return number, rotation, document.pages[number-1]

    try:
        if action in ("object_probe", "object_snapshot", "object_crop_preview", "object_crop_motion_preview", "object_drag_preview"):
            with open_pdf(src, password) as document:
                number, rotation, page = select(document)
                from working_view import check_text_projection, hidden_paints
                hidden = view.get("hidden_objects", ()) if action in ("object_drag_preview", "object_crop_motion_preview") else ()
                check_text_projection(page, request.get("text_selection"), hidden)
                with hidden_paints(document, page, hidden):
                    operators = pikepdf_operators(page)
                    candidates = list(draws(page, operators))
                    if action == "object_probe":
                        result = describe_objects(page, operators, candidates, widgets=not has_xfa(document))
                        if blocked := set(view.get("blocked_objects", ())):
                            result["objects"] = [obj for obj in result["objects"] if obj["token"] not in blocked]
                        from object_order import describe_order_neighbors
                        describe_order_neighbors(operators, candidates, result["objects"])
                        return {"object_page": result}
                    if action == "object_drag_preview":
                        from reader_drag import drag_preview
                        return drag_preview(document, page, number, operators, candidates, edit, request.get("text_selection"), view)
                    items = selected_draws(candidates, edit)
                    if action == "object_crop_motion_preview":
                        return crop_motion_preview(document, page, number, operators, items, edit, view)
                    if action == "object_crop_preview":
                        return crop_preview(page, operators, items, rotation)
                    return snapshot_object(document, number, page, operators, candidates, items, rotation,
                                           capsule_only=edit.get("capsule_only") is True)

        with output_file(src, request) as pending:
            with open_pdf(src, password) as document:
                from working_view import capture_working_targets, remap_working_targets
                number, rotation, page = select(document)
                cleared = prepare_edit(document, request)
                tracked = {} if exact_remap else capture_working_targets(page, request)
                operators = pikepdf_operators(page)
                moved = None
                member_token = None
                member_tokens = None
                member_group = None
                working_remap = {}
                if layer_move:
                    from layer_move import move_layers
                    if request.get("text_selection"):
                        raise ObjectError("Vyberte celé objekty v panelu Vrstvy.")
                    member_token, member_tokens, member_group, working_remap, moved = move_layers(
                        document, page, operators, edit, view)
                elif ordering:
                    from object_order import reorder_object
                    if request.get("text_selection"):
                        raise ObjectError("Vyberte jeden grafický objekt.")
                    if "order_group" in edit:
                        from object_group import reorder_group_member
                        member_token, working_remap = reorder_group_member(
                            document, page, operators, list(draws(page, operators)), edit,
                            view.get("blocked_objects", ()), view.get("track_working_tokens", ()))
                    else:
                        moved, working_remap = reorder_object(
                            document, page, operators, list(draws(page, operators)), edit,
                            view.get("blocked_objects", ()), view.get("track_working_tokens", ()))
                elif extracting:
                    from object_group import extract_group_member
                    if request.get("text_selection"):
                        raise ObjectError("Vyberte grafické členy skupiny.")
                    member_token, member_tokens, working_remap, at_page = extract_group_member(
                        document, page, operators, list(draws(page, operators)), edit,
                        view.get("blocked_objects", ()), view.get("track_working_tokens", ()))
                    if at_page:
                        moved = {"object_tokens": member_tokens, "text_tokens": []}
                elif inserting_member:
                    from object_group import insert_group_member
                    if request.get("text_selection"):
                        raise ObjectError("Vyberte grafické objekty.")
                    member_token, member_tokens, member_group, working_remap = insert_group_member(
                        document, page, operators, list(draws(page, operators)), edit,
                        view.get("blocked_objects", ()), view.get("track_working_tokens", ()))
                elif operation == "group_objects" and "order_group" in edit:
                    from layer_move import subgroup
                    member_token, working_remap = subgroup(document, page, operators, edit, view)
                    member_tokens = [member_token]
                elif operation == "ungroup_objects" and "order_group" in edit:
                    from object_group import ungroup_member
                    if request.get("text_selection"):
                        raise ObjectError("Vyberte jednu vnořenou skupinu.")
                    member_tokens, working_remap = ungroup_member(
                        document, page, operators, list(draws(page, operators)), edit,
                        view.get("blocked_objects", ()), view.get("track_working_tokens", ()))
                    if member_tokens:
                        member_token = member_tokens[0]
                elif grouping:
                    from text_group import edit_text_group, is_text_group
                    if ((operation == "group_objects" and request.get("text_selection")) or
                            (operation == "ungroup_objects" and is_text_group(page, operators, edit))):
                        moved, working_remap = edit_text_group(document, page, operators, edit,
                                                              request.get("text_selection"), view)
                    else:
                        from object_group import group_objects, rename_object_group, ungroup_objects
                        if request.get("text_selection"):
                            raise ObjectError("Vyberte grafické objekty nebo jejich skupinu.")
                        group_edit = {"group_objects": group_objects, "ungroup_objects": ungroup_objects,
                                      "rename_object_group": rename_object_group}[operation]
                        moved, working_remap = group_edit(
                            document, page, operators, list(draws(page, operators)), edit,
                            view.get("blocked_objects", ()), view.get("track_working_tokens", ()))
                elif operation in {"move_selection", "scale_selection", "rotate_selection", "skew_selection", "flip_selection"}:
                    from text_move import transform_selection
                    moved = transform_selection(document, page, operators, list(draws(page, operators)),
                                                edit, request.get("text_selection"))
                elif edit.get("operation") == "paste":
                    paste_object(document, page, operators, edit, rotation, box_options(view)[0])
                else:
                    working_remap = modify_page(
                        document, page, operators, list(draws(page, operators)), edit,
                        blocked=view.get("blocked_objects", ()), tracked=view.get("track_working_tokens", ()))
                if moved is not None:
                    order = document_order(view, len(document.pages))
                    if number not in order:
                        raise ObjectError("Přesouvaný výběr je na straně mimo uložený rozsah.")
                    moved["page_position"] = order.index(number)
                if operation != "rename_object_group":
                    clear_pdfx_claim(document)
                write_page_edits(document, src, password, pending, view)
                description = describe_edit(document, request, [number], cleared, pending=pending)
                if moved is not None:
                    description["moved_selection"] = moved
                if member_token is not None:
                    description["order_member_token"] = member_token
                if member_tokens is not None:
                    description["order_member_tokens"] = member_tokens
                if member_group is not None:
                    description["member_group_path"] = member_group
                if "changed_pages" in description:
                    if exact_remap:
                        description["working_remap"] = working_remap
                    elif tracked:
                        description["working_remap"] = remap_working_targets(page, tracked)
            if not same_file_state(state, src.stat()):
                raise UserError("Původní PDF se mezitím změnilo. Otevřete je znovu.")
    except ObjectError as exc:
        raise UserError(str(exc)) from exc
    if layer_move:
        return {**description, "message": "Pořadí ve vrstvách bylo změněno."}
    if extracting:
        return {**description, "message": "Člen byl vyjmut ze skupiny."}
    if inserting_member:
        return {**description, "message": "Objekt byl vložen do skupiny."}
    if grouping:
        message = {"group_objects": "Objekty byly seskupeny.", "ungroup_objects": "Skupina byla rozdělena.",
                   "rename_object_group": "Název skupiny byl změněn."}[operation]
        return {**description, "message": message}
    if ordering:
        if member_token is not None:
            return {**description, "message": "Pořadí člena ve skupině bylo změněno."}
        message = "Objekt byl posunut o krok vpřed." if operation == "raise_object" else "Objekt byl posunut o krok vzad."
        return {**description, "message": message}
    if edit.get("operation") == "move_selection":
        return {**description, "message": "Výběr byl přesunut."}
    if edit.get("operation") == "scale_selection":
        return {**description, "message": "Velikost výběru byla změněna."}
    if edit.get("operation") == "rotate_selection":
        return {**description, "message": "Výběr byl otočen."}
    if edit.get("operation") == "flip_selection":
        return {**description, "message": "Výběr byl zrcadlen."}
    if edit.get("operation") == "skew_selection":
        return {**description, "message": "Výběr byl zkosen."}
    if edit.get("operation") in ("crop", "replace_crop"):
        return {**description, "message": "Obrázek byl oříznut v otevřené kartě."}
    if edit.get("operation") == "translate_crop":
        if edit.get("image_scale", 1) != 1:
            return {**description, "message": "Měřítko obrázku v masce bylo upraveno."}
        return {**description, "message": "Posun ořezu byl potvrzen."}
    if edit.get("operation") == "reset_crop":
        return {**description, "message": "Plný rozsah obrázku byl obnoven."}
    if edit.get("grouping") == "group":
        return {**description, "message": {
            "move": "Výběr byl přesunut jako skupina.",
            "duplicate": "Výběr byl duplikován jako skupina.",
            "paste": "Výběr byl vložen jako skupina.",
            "delete": "Objekt byl smazán.",
        }[edit["operation"]]}
    if edit.get("grouping") == "separate" and edit["operation"] == "paste":
        return {**description, "message": "Objekty byly vloženy samostatně."}
    return {**description, "message": {
        "move": "Objekt byl přesunut.", "duplicate": "Objekt byl duplikován.",
        "paste": "Objekt byl vložen.", "delete": "Objekt byl smazán.",
    }[edit["operation"]]}


def ocr_index(src, request):
    """Recognize one physical source page without editing or saving the PDF."""
    from ocr import OCRError, recognize

    number = request.get("view", {}).get("page")
    source_state = src.stat()
    hits = []
    with open_pdf(src, request.get("pdf_password", "")) as pdf:
        if type(number) is not int or not 1 <= number <= len(pdf.pages):
            raise UserError("Vyberte platnou stranu pro vyhledávání OCR.")
        page = pdf.pages[number-1]
        rotation = int(page.obj.get("/Rotate", 0)) % 360
        boxes = {key: list(page_box(page, key+"box")) for key in ("media", "crop", "trim", "bleed")}
        models = request.get("ocr_models") or Path(__file__).resolve().parent / "tessdata"
        with tempfile.TemporaryDirectory(prefix="pdf-ocr-index-") as work:
            try:
                recognize(pdf, src, [number], Path(work), ghostscript_path(request),
                          run_ghostscript, stage_for_render, request.get("ocr_language", "ces+eng"),
                          models, index=hits)
            except OCRError as exc:
                raise UserError(str(exc)) from exc
    if not same_file_state(source_state, src.stat()):
        raise UserError("Původní PDF se mezitím změnilo. Otevřete je znovu.")
    return {"ocr_page": {"number": number, "rotation": rotation, "boxes": boxes, "hits": hits}}


def ocr_inspect(src, request):
    from ocr import OCRError, crop_preview, verify_vectors

    number = request.get("view", {}).get("page")
    state = src.stat()
    with open_pdf(src, request.get("pdf_password", "")) as pdf:
        if type(number) is not int or not 1 <= number <= len(pdf.pages):
            raise UserError("Vyberte platnou stranu pro ověření OCR.")
        with tempfile.TemporaryDirectory(prefix="pdf-ocr-verify-") as work:
            staged = Path(work) / "source.pdf"
            stage_for_render(pdf, src, staged)
            if request["action"] == "ocr_crop":
                try:
                    result = {"ocr_crop": crop_preview(staged, number, request.get("ocr_crop"))}
                except OCRError as exc:
                    raise UserError(str(exc)) from exc
            else:
                result = {"ocr_check": verify_vectors(staged, number, request.get("ocr_verify"))}
    if not same_file_state(state, src.stat()):
        raise UserError("Původní PDF se mezitím změnilo. Otevřete je znovu.")
    return result


def ocr_document(src, request):
    from ocr import OCRError, recognize

    view = request.get("view", {})
    password = request.get("pdf_password", "")
    source_state = src.stat()
    with output_file(src, request) as pending, tempfile.TemporaryDirectory(prefix="pdf-ocr-") as work:
        folder = Path(work)
        source = src
        if view.keys() & {"rotations", "bookmarks", "order"}:
            source = folder / "draft.pdf"
            save_page_edits(src, {**request, "output": str(source), "overwrite": False})
        with open_pdf(source, password) as pdf:
            if not len(pdf.pages):
                raise UserError("Vstupní PDF nemá žádné strany.")
            cleared = prepare_edit(pdf, request)
            pages = selected_pages(view, len(pdf.pages)) or list(range(1, len(pdf.pages)+1))
            models = request.get("ocr_models") or Path(__file__).resolve().parent / "tessdata"
            try:
                updated, words = recognize(pdf, source, pages, folder, ghostscript_path(request),
                                           run_ghostscript, stage_for_render,
                                           request.get("ocr_language", "ces+eng"), models,
                                           region=request.get("ocr_region"))
            except OCRError as exc:
                raise UserError(str(exc)) from exc
            if not updated:
                raise UserError("OCR ve vybraných stranách nepřidalo žádný nový text. PDF se neuložilo.")
            clear_pdfx_claim(pdf)
            pdf.save(pending, encryption=pdf.is_encrypted, fix_metadata_version=False)
            description = describe_edit(pdf, request, pages, cleared)
        if not same_file_state(source_state, src.stat()):
            raise UserError("Původní PDF se mezitím změnilo. Otevřete je znovu.")
    return {**description, "message": f"OCR přidalo text na {updated} z {len(pages)} vybraných stran.\nSlov přidáno {words}."}


def subset_attributes(pdf):
    return {key: pdf.make_indirect(pdf.Root[key]) for key in ("/OutputIntents", "/Metadata")
            if isinstance(pdf.Root.get(key), (pikepdf.Array, pikepdf.Stream))}


def copy_page_subset(source, target, indices, attributes, destination, *, rotation=0, keep_document_options=False):
    if source.is_encrypted:
        # Retain qpdf's original encryption parameters while rebuilding the catalog.
        del target.pages[:]
        for key in set(target.Root.keys()) - {"/Type", "/Pages"}:
            del target.Root[key]
    target.add_pages_from(source, indices)
    if rotation:
        target.pages[0].rotate(rotation, relative=True)
    if "/Lang" in source.Root:
        target.Root.Lang = str(source.Root.Lang)
    if "/PageLabels" in source.Root:
        labels = []
        for position, index in enumerate(indices):
            labels.extend([position, pikepdf.Dictionary(P=source.pages[index].label)])
        target.Root.PageLabels = pikepdf.Dictionary(Nums=pikepdf.Array(labels))
    for key, attribute in attributes.items():
        target.Root[key] = target.copy_foreign(attribute)
    if keep_document_options:
        for key in ("/PageLayout", "/PageMode"):
            if isinstance(source.Root.get(key), pikepdf.Name):
                target.Root[key] = source.Root[key]
        preferences = source.Root.get("/ViewerPreferences")
        if isinstance(preferences, pikepdf.Dictionary):
            target.Root.ViewerPreferences = target.copy_foreign(source.make_indirect(preferences))
        names = source.Root.get("/Names", {})
        files = names.get("/EmbeddedFiles") if isinstance(names, pikepdf.Dictionary) else None
        if isinstance(files, pikepdf.Dictionary):
            if "/Names" not in target.Root:
                target.Root.Names = pikepdf.Dictionary()
            target.Root.Names.EmbeddedFiles = target.copy_foreign(source.make_indirect(files))
        associated_files = source.Root.get("/AF")
        if isinstance(associated_files, pikepdf.Array):
            target.Root.AF = target.copy_foreign(source.make_indirect(associated_files))
    target.docinfo = target.copy_foreign(source.docinfo)
    # Document-level conformance does not carry over automatically to an extracted page.
    clear_pdfx_claim(target)
    if "/Metadata" in target.Root:
        with target.open_metadata(set_pikepdf_as_editor=False, update_docinfo=False) as metadata:
            for namespace in ("pdfaid", "pdfuaid"):
                for name in ("part", "conformance", "rev", "amd", "corr"):
                    key = f"{namespace}:{name}"
                    if key in metadata:
                        del metadata[key]
    target.save(destination, encryption=source.is_encrypted,
                min_version=(source.pdf_version, source.extension_level), fix_metadata_version=False)


def same_file_state(original, current):
    return (os.path.samestat(original, current)
            and original.st_size == current.st_size and original.st_mtime_ns == current.st_mtime_ns)


def publish_split_pages(staged):
    published = []
    try:
        for draft, target in staged:
            original = draft.stat()
            publish_new_file(draft, target)
            published.append((target, original))
    except OSError as failure:
        remaining = []
        for output, original in published:
            try:
                if same_file_state(original, output.lstat()):
                    output.unlink()
            except FileNotFoundError:
                pass
            except OSError:
                remaining.append(output.name)
        if remaining:
            raise UserError("Rozdělení se nepodařilo dokončit. Ve složce zůstaly soubory: "
                            + ", ".join(remaining[:5])) from failure
        if isinstance(failure, FileExistsError):
            raise UserError(f"Soubor {target.name} už existuje. Vyberte jinou složku.") from failure
        raise


def split_name_key(name):
    return unicodedata.normalize("NFC", name).casefold()


def split_output_names(raw, count):
    if not isinstance(raw, list) or len(raw) != count:
        raise UserError(f"Seznam musí obsahovat právě {count} názvů pro vybrané strany.")
    devices = {"con", "prn", "aux", "nul", "conin$", "conout$"}
    devices.update(prefix + digit for prefix in ("com", "lpt") for digit in "123456789¹²³")
    names, seen = [], set()
    for position, entry in enumerate(raw, 1):
        name = entry.strip() if isinstance(entry, str) else ""
        if (not name or name.endswith(".") or name.casefold() == ".pdf"
                or any(ord(char) < 32 or char in '<>:"/\\|?*' for char in name)
                or name.partition(".")[0].rstrip().casefold() in devices):
            raise UserError(f"Název výstupu {position} není platný název souboru ve Windows.")
        if not name.casefold().endswith(".pdf"):
            name += ".pdf"
        try:
            valid_length = len(name.encode("utf-16-le")) <= 510
        except UnicodeEncodeError:
            valid_length = False
        if not valid_length:
            raise UserError(f"Název výstupu {position} je příliš dlouhý nebo obsahuje neplatný znak.")
        key = split_name_key(name)
        if key in seen:
            raise UserError(f"Název souboru se v seznamu opakuje: {name}")
        seen.add(key)
        names.append(name)
    return names


def split_document(src, request):
    if request.get("output"):
        if request.get("output_dir") or "split_names" in request:
            raise UserError("Pro společné PDF zvolte pouze jeden výstupní soubor.")
        view = request.get("view", {})
        password = request.get("pdf_password", "")
        original = src.stat()
        with output_file(src, request) as pending, open_pdf(src, password) as pdf:
            order = document_order(view, len(pdf.pages))
            positions = selected_pages(view, len(order))
            if positions is not None:
                order = [order[number - 1] for number in positions]
            prepare_edit(pdf, request)
            write_page_edits(pdf, src, password, pending, {**view, "order": order})
            if not same_file_state(original, src.stat()):
                raise UserError("Původní PDF se mezitím změnilo. Otevřete je znovu.")
        return f"PDF bylo uloženo. Počet stran: {len(order)}."

    destination = Path(request.get("output_dir") or "")
    if not request.get("output_dir") or not destination.is_dir():
        raise UserError("Vyberte existující výstupní složku.")
    view = request.get("view", {})
    password = request.get("pdf_password", "")
    original = src.stat()
    with open_pdf(src, password) as pdf:
        count = len(pdf.pages)
        if not count:
            raise UserError("Vstupní PDF nemá žádné strany.")
        order = document_order(view, count)
        rotations = page_rotations(view.get("rotations", [0] * count), count)
        pages = selected_pages(view, len(order)) or range(1, len(order) + 1)
        width = max(3, len(str(len(order))))
        if "split_names" in request:
            names = split_output_names(request["split_names"], len(pages))
            planned = {split_name_key(name): name for name in names}
            with os.scandir(destination) as entries:
                for entry in entries:
                    if collision := planned.get(split_name_key(entry.name)):
                        raise UserError(f"Soubor {collision} už existuje. Vyberte jinou složku.")
        else:
            names = (f"{src.stem}-strana-{number:0{width}d}.pdf" for number in pages)
        outputs = [(order[number-1]-1, destination / name) for number, name in zip(pages, names, strict=True)]
        for _, target in outputs:
            if os.path.lexists(target):
                raise UserError(f"Soubor {target.name} už existuje. Vyberte jinou složku.")

        prepare_edit(pdf, request)
        apply_bookmarks(pdf, view.get("bookmarks", []))
        attributes = subset_attributes(pdf)
        with tempfile.TemporaryDirectory(prefix="pdftisk-", dir=destination) as folder:
            staged = []
            for index, target in outputs:
                draft = Path(folder) / target.name
                with (open_pdf(src, password) if pdf.is_encrypted else pikepdf.Pdf.new()) as single:
                    copy_page_subset(pdf, single, [index], attributes, draft, rotation=rotations[index])
                staged.append((draft, target))
            if not same_file_state(original, src.stat()):
                raise UserError("Původní PDF se mezitím změnilo. Otevřete je znovu.")
            publish_split_pages(staged)
    return f"Počet uložených souborů PDF: {len(outputs)}."


def merge_sources(request, minimum):
    entries = request.get("merge_inputs")
    if (not isinstance(entries, list) or len(entries) < minimum
            or any(not isinstance(entry, dict) or not isinstance(entry.get("path"), str)
                   or not entry["path"] for entry in entries)):
        raise UserError("Vyberte PDF soubory ke sloučení.")
    return entries


def merge_source_state(path, entry):
    if not path.is_file():
        raise UserError(f"Soubor {path.name} nelze otevřít.")
    current = path.stat()
    if "source_size" in entry and (current.st_size, current.st_mtime_ns) != (
            entry["source_size"], entry.get("source_mtime_ns")):
        raise UserError(f"Soubor {path.name} se změnil. Přidejte jej znovu.")
    return current


def inspect_merge(request):
    result = []
    for entry in merge_sources(request, 1):
        path = Path(entry["path"])
        try:
            merge_source_state(path, entry)
            with pikepdf.Pdf.open(path, password=entry.get("pdf_password", "")) as pdf:
                pages = len(pdf.pages)
                result.append({"pages": pages, "message": "" if pages else "PDF neobsahuje žádnou stranu."})
        except pikepdf.PasswordError:
            result.append({"message": "Zadejte platné heslo a načtěte počet stran."})
        except UserError as exc:
            result.append({"message": str(exc)})
        except (OSError, pikepdf.PdfError):
            result.append({"message": f"Soubor {path.name} se nepodařilo načíst jako PDF."})
    return {"merge_info": result}


def merge_intents(pdf):
    intents = pdf.Root.get("/OutputIntents")
    if not intents:
        return (), None
    if not isinstance(intents, pikepdf.Array):
        return None, None
    fingerprints = []
    for intent in intents:
        if not isinstance(intent, pikepdf.Dictionary) or not isinstance(intent.get("/DestOutputProfile"), pikepdf.Stream):
            return None, None
        profile = intent.DestOutputProfile.read_bytes()
        fingerprints.append(tuple(str(intent.get(key, "")) for key in (
            "/S", "/OutputConditionIdentifier", "/RegistryName")) + (sha256(profile).digest(),))
    return tuple(fingerprints), intents


def merge_page_selection(pdf, entry, *, require_selection=False):
    count = len(pdf.pages)
    view = entry.get("view", {})
    order = document_order(view, count)
    rotations = page_rotations(view.get("rotations", [0] * count), count)
    positions = selected_pages(view, len(order))
    if positions is None:
        if require_selection:
            raise UserError("Vyberte strany ke vložení.")
        positions = range(1, len(order) + 1)
    return [order[position-1]-1 for position in positions], rotations


def append_merge_source(target, pdf, entry, *, require_selection=False):
    indices, rotations = merge_page_selection(pdf, entry, require_selection=require_selection)
    view = entry.get("view", {})
    first = len(target.pages)
    apply_bookmarks(pdf, view.get("bookmarks", []))
    target.add_pages_from(pdf, indices)
    for position, index in enumerate(indices, first):
        if rotations[index]:
            target.pages[position].rotate(rotations[index], relative=True)


def merge_documents(request):
    entries = merge_sources(request, 2)
    paths = [Path(entry["path"]) for entry in entries]
    states = [merge_source_state(path, entry) for path, entry in zip(paths, entries)]
    with output_file(paths[0], request, protected=paths) as pending, pikepdf.Pdf.new() as target:
        version = ("1.3", 0)
        shared_fingerprint, shared_intents, mixed = (), None, False
        for index, (path, entry) in enumerate(zip(paths, entries)):
            try:
                with open_pdf(path, entry.get("pdf_password", "")) as pdf:
                    if pdf.is_encrypted and not request.get("allow_unencrypted_merge"):
                        raise MergeEncryption("Vstupní PDF je šifrované.")
                    prepare_edit(pdf, request)
                    append_merge_source(target, pdf, entry)
                    version = max(version, (pdf.pdf_version, pdf.extension_level))
                    fingerprint, intents = merge_intents(pdf)
                    if index == 0:
                        shared_fingerprint = fingerprint
                        if intents is not None:
                            shared_intents = target.copy_foreign(pdf.make_indirect(intents))
                    mixed |= fingerprint is None or fingerprint != shared_fingerprint
            except UserError as exc:
                raise type(exc)(f"{path.name}: {exc}") from exc
            except (OSError, pikepdf.PdfError) as exc:
                raise UserError(f"Soubor {path.name} se nepodařilo přidat do sloučeného PDF.") from exc
        if shared_intents is not None and not mixed:
            target.Root.OutputIntents = shared_intents
        count = len(target.pages)
        target.save(pending, min_version=version, fix_metadata_version=False)
        for path, state in zip(paths, states):
            if not same_file_state(state, path.stat()):
                raise UserError(f"Soubor {path.name} se během sloučení změnil.")
    message = f"PDF bylo sloučeno. Počet stran {count}."
    if mixed:
        message += "\nVstupy nemají shodný vložený výstupní profil ICC."
    return message


def inspect_insertion_colors(src, request):
    insertion = request["insert_pages"]
    entry = insertion["source"]
    source = Path(entry["path"])
    merge_source_state(source, entry)
    with open_pdf(src, request.get("pdf_password", "")) as target:
        order = document_order(request.get("view", {}), len(target.pages))
        before = insertion["before"]
        if type(before) is not int or not 0 <= before <= len(order):
            raise UserError("Cílová pozice je mimo rozsah stran.")
        with open_pdf(source, entry.get("pdf_password", "")) as donor:
            indices, _ = merge_page_selection(donor, entry, require_selection=True)
            _, _, details = transfer_color_plan(target, order, donor, indices)
    return {"insert_color": details}


def insert_document_pages(src, request):
    insertion = request["insert_pages"]
    entry, before = insertion["source"], insertion["before"]
    donor_path = Path(entry["path"])
    donor_state, target_state = merge_source_state(donor_path, entry), src.stat()
    view, password = request.get("view", {}), request.get("pdf_password", "")

    with output_file(src, request, protected=(donor_path,)) as pending:
        target_path = src
        if view.keys() & {"order", "rotations", "bookmarks"}:
            target_path = pending.with_name("upraveny-cil.pdf")
            save_page_edits(src, {**request, "output": str(target_path), "overwrite": False})
        with open_pdf(target_path, password) as target, open_pdf(donor_path, entry.get("pdf_password", "")) as donor:
            prepare_edit(target, request)
            if donor.is_encrypted and not target.is_encrypted and not request.get("allow_unencrypted_merge"):
                raise MergeEncryption("Zdrojové PDF je šifrované, cílové PDF není.")
            first = len(target.pages)
            if type(before) is not int or not 0 <= before <= first:
                raise UserError("Cílová pozice je mimo rozsah stran.")
            converted_count = 0
            if insertion.get("convert"):
                indices, _ = merge_page_selection(donor, entry, require_selection=True)
                destination, conversion, details = transfer_color_plan(target, range(1, first+1), donor, indices)
                if details["reason"]:
                    raise UserError(details["reason"])
            # Import page resources and inter-page links together, then move the new pages
            # within the target PDF so its links and outlines keep their page references.
            clear_signatures(donor, list(signature_fields(donor)))
            append_merge_source(target, donor, entry, require_selection=True)
            if insertion.get("convert"):
                convert_inserted_artwork(target, [first + index for index in conversion], donor, destination,
                                         pending.parent, ghostscript_path(request), run_ghostscript)
                converted_count = len(conversion)
            last = len(target.pages)
            order = [*range(1, before+1), *range(first+1, last+1), *range(before+1, first+1)]
            apply_page_order(target, list(target.pages), order)
            clear_pdfx_claim(target)
            version = (donor.pdf_version, donor.extension_level)
            if converted_count:
                version = max(version, ("1.7", 0))
            target.save(pending, min_version=version,
                        encryption=target.is_encrypted, fix_metadata_version=False)
            description = {**describe(target), "bookmarks": describe_bookmarks(target)}
        if not same_file_state(donor_state, donor_path.stat()) or not same_file_state(target_state, src.stat()):
            raise UserError("Jedno z PDF se během vkládání změnilo. Otevřete je znovu.")
    message = f"Vložené strany: {last-first}."
    if converted_count:
        message = f"Vloženo {last-first} stran, s převodem {converted_count}."
    return {**description, "message": message}


def filtered_copy_export(snapshot, pending, request, digest):
    from export_copy_stage import stage_full_copy
    from export_note_filter import NoteFilterError
    try:
        with stage_full_copy(snapshot, expected_digest=digest,
                             include_notes=request["include_notes"],
                             password=request.get("pdf_password", "")) as (output, counts):
            shutil.copyfile(output, pending)
    except (NoteFilterError, pikepdf.PdfError) as exc:
        raise UserError("Poznámky nelze bezpečně zpracovat. Zkuste kopii se zachováním poznámek.") from exc
    return f"Uložena kopie PDF. Odstraněné poznámky: {counts['notes_removed']}."


def subset_link_contract(pdf, selected):
    """Describe only verified direct destinations and plain HTTP(S) URI actions.

    No link is followed or executed. Reject rather than silently dropping a
    retained link whose destination or additional behavior is unsupported.
    """
    from urllib.parse import urlsplit
    positions = {tuple(pdf.pages[n-1].obj.objgen): i for i, n in enumerate(selected)}
    result = []
    for n in selected:
        links = []
        for annot in pdf.pages[n-1].obj.get("/Annots", []):
            if str(annot.get("/Subtype")) != "/Link":
                continue
            if set(map(str, annot.keys())) - {"/Type", "/Subtype", "/Rect", "/Border", "/BS", "/C",
                                              "/F", "/H", "/P", "/Dest", "/A", "/QuadPoints", "/NM", "/M", "/Contents", "/AP", "/AS"}:
                raise UserError("Odkaz obsahuje nepodporované vlastnosti.")
            if "/P" in annot and tuple(annot.P.objgen) != tuple(pdf.pages[n-1].obj.objgen):
                raise UserError("Odkaz má neplatnou vazbu na stránku.")
            action = annot.get("/A")
            dest = annot.get("/Dest")
            if action is not None:
                if dest is not None or not isinstance(action, pikepdf.Dictionary):
                    raise UserError("Odkaz obsahuje nepodporovanou akci.")
                kind = str(action.get("/S"))
                if kind == "/GoTo" and set(map(str, action.keys())) <= {"/Type", "/S", "/D"}:
                    dest = action.get("/D")
                elif kind == "/URI" and set(map(str, action.keys())) <= {"/Type", "/S", "/URI", "/IsMap"}:
                    uri = action.get("/URI")
                    if not isinstance(uri, pikepdf.String):
                        raise UserError("Odkaz nemá platnou webovou adresu.")
                    try:
                        parsed = urlsplit(str(uri))
                        valid = parsed.scheme.lower() in ("http", "https") and bool(parsed.hostname)
                    except ValueError:
                        valid = False
                    if not valid or bool(action.get("/IsMap", False)):
                        raise UserError("Typ webového odkazu zatím není podporován.")
                    links.append(("uri", str(uri)))
                    continue
                else:
                    raise UserError("Odkaz obsahuje nepodporovanou akci.")
            if not isinstance(dest, pikepdf.Array) or len(dest) < 2:
                raise UserError("Pojmenovaný nebo neplatný cíl odkazu zatím není podporován.")
            target = tuple(dest[0].objgen) if getattr(dest[0], "is_indirect", False) else None
            if target not in positions:
                raise UserError("Odkaz směřuje na vynechanou stránku. Změňte výběr stran.")
            links.append(("page", positions[target], tuple(str(v) for v in dest[1:])))
        result.append(tuple(links))
    return tuple(result)


def check_subset_graph(pdf):
    """Allow actions only on the exact approved link /A edge, not elsewhere.

    Walk both the catalog and trailer. Check every incoming edge before
    deduplicating indirect objects; direct actions are checked by context.
    No action is executed. Unknown page objects and action dictionaries
    outside approved edges are rejected.
    """
    from export_inventory import PikeGraph, ACTION_TYPES, MAX_NODES, MAX_DEPTH
    g = PikeGraph()
    pages = {g.key(page.obj) for page in pdf.pages}
    links = {g.key(a) for page in pdf.pages for a in page.obj.get("/Annots", [])
             if g.name(a.get("/Subtype")) == "/Link"}
    pending = [(pdf.trailer, False, 0), (pdf.Root, False, 0)]
    visited = set()
    count = 0
    while pending:
        obj, action_edge, depth = pending.pop()
        mapping = g.mapping(obj)
        array = g.array(obj)
        if mapping is None and not array:
            continue
        ref = g.key(obj)
        count += 1
        if count > MAX_NODES or depth > MAX_DEPTH:
            raise UserError("Strukturu výběru stran nelze bezpečně ověřit.")
        if mapping is not None:
            kind = g.name(mapping.get("/Type"))
            action_kind = g.name(mapping.get("/S"))
            if kind == "/Page" and ref not in pages:
                raise UserError("Dokument odkazuje na vynechanou stránku.")
            if kind == "/Action" or action_kind in ACTION_TYPES:
                if not action_edge or action_kind not in ("/GoTo", "/URI"):
                    raise UserError("Dokument obsahuje nepodporovanou skrytou akci.")
            if any(k in mapping for k in ("/AA", "/OpenAction", "/JavaScript", "/JS", "/Next")):
                raise UserError("Dokument obsahuje nepodporovanou skrytou akci.")
            if "/A" in mapping and ref not in links:
                raise UserError("Dokument obsahuje nepodporovanou skrytou akci.")
        visit_key = (ref, action_edge)
        if ref is not None:
            if visit_key in visited:
                continue
            visited.add(visit_key)
        if mapping is not None:
            children = [(value, ref in links and str(key) == "/A", depth+1)
                        for key, value in mapping.items()]
        else:
            children = [(value, False, depth+1) for value in obj]
        if len(pending) + len(children) > MAX_NODES:
            raise UserError("Strukturu výběru stran nelze bezpečně ověřit.")
        pending.extend(children)


def filtered_subset_export(snapshot, pending, request, digest):
    """Conservative first subset route: no unverified cross-page structures."""
    from export_inventory import inventory_export_content, PikeGraph
    from export_note_filter import NoteFilterError, check_retained_graph, NotePlan, file_digest, retained_digest
    password = request.get("pdf_password", "")
    with pikepdf.Pdf.open(snapshot, password=password, attempt_recovery=False) as pdf:
        selected = selected_pages(request["view"], len(pdf.pages))
        if selected == list(range(1, len(pdf.pages)+1)):
            return filtered_copy_export(snapshot, pending, request, digest)
        report = inventory_export_content(pdf)
        blocked = ("widgets", "fields", "ambiguous_annotations", "unknown_annotations",
                   "named_link_targets", "signature_values",
                   "has_acroform", "has_xfa", "has_attachments", "permission_signature", "encrypted")
        if (report["issues"] or any(report[k] for k in blocked)
                or report["protected_annotations"] != report["links"]):
            raise UserError("Výběr stran s těmito vazbami zatím nelze bezpečně exportovat s volbou poznámek.")
        # Restrict the catalog and page dictionaries until more structures have
        # their own projection/postflight. In particular reject outlines,
        # destinations, structure trees and optional content.
        if set(map(str,pdf.Root.keys())) - {"/Type", "/Pages", "/Lang"}:
            raise UserError("Výběr stran obsahuje zatím nepodporované vlastnosti dokumentu.")
        check_subset_graph(pdf)
        # Validate even omitted links for supported action types; destination
        # existence in the actual selection is checked only on retained pages.
        subset_link_contract(pdf, list(range(1, len(pdf.pages)+1)))
        expected_links = subset_link_contract(pdf, selected)
        g = PikeGraph()
        check_retained_graph(pdf.Root, [p.obj for p in pdf.pages], g,
                             NotePlan(frozenset(), (), 0, 0), extra_roots=(pdf.trailer,))
        # Filter first; do not sever annotation relationships before validation.
    with tempfile.TemporaryDirectory(prefix="pdf-subset-") as folder:
        full = Path(folder) / "full.pdf"
        filtered_copy_export(snapshot, full, request, digest)
        with pikepdf.Pdf.open(full, attempt_recovery=False) as pdf:
            # Cross-page reply/popups with keep-notes are not yet supported.
            if any("/IRT" in a or "/Popup" in a or "/Parent" in a
                   for page in pdf.pages for a in page.obj.get("/Annots", [])):
                raise UserError("Výběr stran s provázanými poznámkami zatím není podporován.")
            apply_page_order(pdf, list(pdf.pages), selected)
            check_subset_graph(pdf)
            expected = retained_digest(pdf, PikeGraph())
            pdf.save(pending, compress_streams=True, recompress_flate=False, fix_metadata_version=False)
        with pikepdf.Pdf.open(pending, attempt_recovery=False) as saved:
            report = inventory_export_content(saved)
            check_subset_graph(saved)
            if (saved.check_pdf_syntax() or report["issues"] or len(saved.pages) != len(selected)
                    or subset_link_contract(saved, list(range(1, len(saved.pages)+1))) != expected_links
                    or retained_digest(saved, PikeGraph()) != expected
                    or (not request["include_notes"] and (report["notes"] or report["note_popups"]))):
                raise UserError("Výsledek výběru stran neprošel bezpečnostní kontrolou.")
    return f"Uložena kopie PDF. Počet stran {len(selected)}."


def filtered_rotation_export(snapshot, pending, request, digest):
    """First edited-copy route: rotation only, all pages, no signature removal."""
    from export_inventory import inventory_export_content, PikeGraph
    from export_note_filter import NotePlan, check_retained_graph, retained_digest
    view = request["view"]
    with pikepdf.Pdf.open(snapshot, password=request.get("pdf_password", ""),
                           attempt_recovery=False) as pdf:
        count = len(pdf.pages)
        rotations = page_rotations(view["rotations"], count)
        if document_order(view, count) != list(range(1, count+1)):
            raise UserError("Filtr poznámek zatím nepodporuje změnu pořadí stran.")
        report = inventory_export_content(pdf)
        blocked = ("widgets", "fields", "signature_fields", "signature_values",
                   "ambiguous_annotations", "unknown_annotations", "named_link_targets",
                   "has_acroform", "has_xfa", "has_attachments", "permission_signature", "encrypted")
        if (report["issues"] or any(report[k] for k in blocked)
                or report["protected_annotations"] != report["links"]):
            raise UserError("Otočení s volbou poznámek zatím nepodporuje tyto struktury PDF.")
        g = PikeGraph()
        check_retained_graph(pdf.Root, [p.obj for p in pdf.pages], g,
                             NotePlan(frozenset(), (), 0, 0), extra_roots=(pdf.trailer,))
        check_subset_graph(pdf)
        links = subset_link_contract(pdf, list(range(1, count+1)))
    with tempfile.TemporaryDirectory(prefix="pdf-rotation-") as folder:
        full = Path(folder) / "full.pdf"
        filtered_copy_export(snapshot, full, request, digest)
        with pikepdf.Pdf.open(full, attempt_recovery=False) as pdf:
            for page, angle in zip(pdf.pages, rotations):
                if angle:
                    page.rotate(angle, relative=True)
            check_subset_graph(pdf)
            expected = retained_digest(pdf, PikeGraph())
            pdf.save(pending, compress_streams=True, recompress_flate=False,
                     fix_metadata_version=False)
        with pikepdf.Pdf.open(pending, attempt_recovery=False) as saved:
            report = inventory_export_content(saved)
            check_subset_graph(saved)
            if (saved.check_pdf_syntax() or report["issues"] or len(saved.pages) != count
                    or subset_link_contract(saved, list(range(1, count+1))) != links
                    or retained_digest(saved, PikeGraph()) != expected
                    or (not request["include_notes"] and (report["notes"] or report["note_popups"]))):
                raise UserError("Otočená kopie neprošla bezpečnostní kontrolou.")
    return "Uložena otočená kopie PDF."


def guarded_export(src, request, *, progress=None):
    """Only the outer transaction receives public overwrite authorization."""
    from export_target_guard import TargetChanged, capture_target
    from export_target_protocol import verify_export_approval, approved_source_states

    printing = request["action"] == "print_pdf"
    if printing:
        from print_pdf_stage import check_cancelled, print_sheets

        def report(stage, done=0, total=0):
            if progress and progress(stage, done, total) is False:
                raise ProofError("Tisk do PDF byl zrušen.")
            check_cancelled(request)
    else:
        report = progress or _no_progress
    report("prepare")
    progress_options = {"progress": progress} if progress is not None else {}
    original = Path(request.get("replace_document") or src)
    protected = tuple(dict.fromkeys((src, original)))
    try:
        source_states = approved_source_states(*[str(path) for path in (src, original)], request.get("export_sources"))
    except TargetChanged as exc:
        raise UserError("Zdrojové PDF nelze bezpečně ověřit.") from exc

    def recheck():
        try:
            if tuple(capture_target(path) for path in protected) != source_states:
                raise TargetChanged("source_changed")
        except TargetChanged as exc:
            raise UserError("Zdrojové PDF se mezitím změnilo. Otevřete je znovu.") from exc
        try:
            if not all(path.is_file() for path in protected):
                raise TargetChanged("source_unavailable")
            verify_export_approval(request, protected=protected)
        except TargetChanged as exc:
            raise UserError("Cílový soubor se změnil nebo jej nelze bezpečně ověřit. Zvolte export znovu.") from exc

    recheck()
    # Existing output_file retains no-clobber publication for absent targets.
    dst = Path(request["output"])
    with tempfile.TemporaryDirectory(prefix="pdftisk-", dir=dst.parent) as folder:
        pending = Path(folder) / "vystup.pdf"
        private = {k: v for k, v in request.items()
                   if k not in ("export_target", "export_sources", "replace_document", "replace_source")}
        private.update(output=str(pending), overwrite=False)
        # Use the exact bytes verified at transaction entry, not a live PDF.
        snapshot = Path(folder) / "source.pdf"
        shutil.copyfile(src, snapshot)
        if capture_target(snapshot).digest != source_states[0].digest:
            raise UserError("Zdrojové PDF se mezitím změnilo. Otevřete je znovu.")
        recheck()
        view = private.get("view", {})
        if printing:
            result = print_sheets(snapshot, pending, private, source_states, transform, report)
            checked_output = capture_target(pending)
        elif "include_notes" in request and request.get("preset") == "print":
            from export_print_stage import stage_print_notes
            from export_note_filter import NoteFilterError
            # A different input path can be an edited draft, even with no view edits.
            if src != original or request.get("include_notes") is not False:
                raise UserError("Export pro tisk bez poznámek zatím podporuje jen celý nezměněný dokument.")
            try:
                with stage_print_notes(snapshot, private, expected_digest=source_states[0].digest,
                                       include_message=True, **progress_options) as (output, counts, message):
                    shutil.copyfile(output, pending)
                result = message + f"\nOdstraněné poznámky: {counts['notes_removed']}."
            except (NoteFilterError, pikepdf.PdfError) as exc:
                raise UserError("PDF pro tisk bez poznámek neprošlo bezpečnostní kontrolou. Výstup nebyl uložen.") from exc
        elif "include_notes" in request and request.get("preset") in ("digital-small", "digital-high"):
            from export_rgb_stage import stage_rgb_notes
            from export_note_filter import NoteFilterError
            if src != original or request.get("include_notes") is not False:
                raise UserError("Digitální export bez poznámek zatím podporuje jen celý nezměněný dokument.")
            try:
                with stage_rgb_notes(snapshot, private, expected_digest=source_states[0].digest,
                                     include_message=True, **progress_options) as (output, counts, message):
                    shutil.copyfile(output, pending)
                result = message + f"\nOdstraněné poznámky: {counts['notes_removed']}."
            except (NoteFilterError, pikepdf.PdfError) as exc:
                raise UserError("Digitální PDF bez poznámek neprošlo bezpečnostní kontrolou. Výstup nebyl uložen.") from exc
        elif "include_notes" in request:
            report("save")
            # Explicit opt-in only until the UI and other routes are ready.
            if (type(request["include_notes"]) is not bool or request.get("preset") != "export"
                    or "bookmarks" in view
                    or ("rotations" not in view and "order" in view)
                    or ("rotations" in view and "pages" in view)
                    or any(request.get(k) for k in ("gray", "outline", "profile", "decrypt", "allow_raster", "clear_signatures"))
                    or request.get("color_mode") not in (None, "", "unchanged")):
                raise UserError("Volba poznámek není pro tuto kombinaci exportu podporována.")
            if "rotations" in view:
                from export_note_filter import NoteFilterError
                try:
                    result = filtered_rotation_export(snapshot, pending, request, source_states[0].digest)
                except (NoteFilterError, pikepdf.PdfError) as exc:
                    raise UserError("Otočená kopie neprošla bezpečnostní kontrolou.") from exc
            elif "pages" in view:
                from export_note_filter import NoteFilterError
                try:
                    result = filtered_subset_export(snapshot, pending, request, source_states[0].digest)
                except (NoteFilterError, pikepdf.PdfError) as exc:
                    raise UserError("Výběr stran neprošel bezpečnostní kontrolou.") from exc
            else:
                result = filtered_copy_export(snapshot, pending, request, source_states[0].digest)
        elif view.keys() & {"rotations", "bookmarks"}:
            with tempfile.TemporaryDirectory(prefix="pdf-draft-") as draft_folder:
                draft = Path(draft_folder) / "draft.pdf"
                save_page_edits(snapshot, {**private, "output": str(draft)})
                result = transform(draft, private, **progress_options)
        else:
            result = transform(snapshot, private, **progress_options)
        report("save")
        if printing and capture_target(pending) != checked_output:
            raise UserError("Zkontrolované tiskové PDF se mezitím změnilo.")
        recheck()
        if printing:
            check_cancelled(request)
        if request.get("overwrite"):
            os.replace(pending, dst)
        else:
            publish_new_file(pending, dst)
    return result


def dispatch(request, *, raster=False, reader=None, progress=None, font_confirm=None):
    if request.get("action") == "print_pdf":
        from print_pdf_plan import validate_request
        validate_request(request)
        return guarded_export(Path(request["input"]), request, progress=progress)
    if "print_plan" in request:
        raise UserError("Tiskový plán vyžaduje samostatnou akci tisku do PDF.")
    if request.get("action") == "split_name_import":
        from split_name_import import SplitNameImportError, import_names
        try:
            return import_names(Path(request.get("input") or ""))
        except SplitNameImportError as exc:
            raise UserError(str(exc)) from exc
    if request.get("action") == "export_target_probe":
        from export_target_probe import probe_export_transaction
        from export_target_guard import TargetChanged
        try:
            return probe_export_transaction(request)
        except TargetChanged as exc:
            raise UserError("Cílový soubor nelze bezpečně ověřit. Vyberte jej znovu.") from exc
    if request.get("action") == "merge_probe":
        return inspect_merge(request)
    if request.get("action") == "merge":
        return merge_documents(request)
    if request.get("action") == "object_drag_preview" and not raster:
        raise UserError("Průhledný náhled je dostupný v místním vykreslovači.")
    src = Path(request["input"])
    if not src.is_file():
        raise UserError("Vyberte existující soubor PDF.")
    if request["action"] in ("ocr_verify", "ocr_crop"):
        return ocr_inspect(src, request)
    if request["action"] == "ocr_index":
        return ocr_index(src, request)
    if request["action"] == "font_restore":
        from save_font_subset import restore_faces, digest, verify_swap_positions
        if (not request.get("output") or Path(request["output"]).exists() or
                request.get("overwrite") or request.get("replace_source") or not is_page_local(request,False)):
            raise UserError("Obnovení vyžaduje novou pracovní verzi.")
        password = request.get("pdf_password", "")
        checksum = digest(src)
        try:
            with open_pdf(src,password) as doc, output_file(src,request) as pending:
                if list(signature_fields(doc)) or "/Perms" in doc.Root:
                    raise UserError("Dokument obsahuje podpis.")
                changed = sorted({n for payload in request["restore"].split(".")
                                  for n in restore_faces(doc, payload)})
                doc.save(pending,encryption=doc.is_encrypted,fix_metadata_version=False)
                verify_swap_positions(src,pending,changed,password,adjusted=True)
                if digest(src)!=checksum:
                    raise UserError("Dokument se změnil.")
                return describe_edit(doc, request, changed, False, pending=pending)
        except Exception as exc:
            raise UserError("Původní zdroje písma nelze bezpečně obnovit.") from exc

    if request["action"] in ("text_terms", "text_batch"):
        from text_block import text_batch, TextError
        from save_font_subset import digest
        writing = request["action"] == "text_batch"
        if src.stat().st_size > 256*1024*1024:
            raise UserError("Příliš velké PDF.")
        data = src.read_bytes()
        with open_pdf(BytesIO(data), request.get("pdf_password", "")) as doc:
            try:
                if not writing:
                    key = "term_pages" if request.get("term_word") or request.get("font_mark") else "terms"
                    return {key: text_batch(doc, data, request)}
                if (not request.get("output") or Path(request["output"]).exists() or
                        any(request.get(k) for k in ("overwrite","replace_source","replace_document")) or
                        not is_page_local(request, False) or doc.is_encrypted or
                        list(signature_fields(doc)) or "/Perms" in doc.Root):
                    raise UserError("Úprava vyžaduje nechráněný dokument a novou pracovní verzi.")
                with output_file(src, request) as pending:
                    if request.get("ocr_items"):
                        from ocr import OCRError, apply_ocr_items
                        try:
                            if request.get("terms"):
                                with tempfile.TemporaryDirectory(prefix="mixed-edit-") as folder:
                                    intermediate = Path(folder) / "native.pdf"
                                    first = text_batch(doc, data, request, intermediate)
                                    staged = intermediate.read_bytes()
                                    with open_pdf(BytesIO(staged), "") as mixed:
                                        second = apply_ocr_items(mixed, staged, request["ocr_items"], pending, before_text=data)
                                    changed = sorted(set(first) | set(second))
                            else:
                                changed = apply_ocr_items(doc, data, request["ocr_items"], pending)
                        except OCRError as exc:
                            raise UserError(str(exc)) from exc
                    else:
                        changed = text_batch(doc, data, request, pending)
                    if digest(src) != sha256(data).hexdigest():
                        raise UserError("Dokument se změnil.")
                    return describe_edit(doc, request, changed, False, pending=pending)
            except TextError as exc:
                error = UserError(str(exc))
                error.collision = getattr(exc, "collision", None)
                raise error from exc

    if request["action"] in ("text_redaction_preview", "text_redaction_copy"):
        from text_block import redaction_preview, TextError
        from save_font_subset import digest
        writing = request["action"] == "text_redaction_copy"
        if (any(request.get(k) for k in ("output_dir", "replace_source", "overwrite", "replace_document"))
                or bool(request.get("output")) != writing):
            raise UserError("Znečitelnění vyžaduje nový soubor.")
        if src.stat().st_size > 256*1024*1024:
            raise UserError("PDF překračuje limit pro znečitelnění.")
        data = src.read_bytes()
        checksum = sha256(data).hexdigest()
        view = request.get("view", {})
        plan = sha256(json.dumps([checksum, view, request.get("text_selection")],
                                 sort_keys=True).encode()).hexdigest()
        if writing and (request.get("redaction_plan") != plan or request.get("redaction_confirmed") is not True):
            raise UserError("Výběr nebo dokument se změnil. Potvrďte nový náhled.")
        with open_pdf(BytesIO(data), request.get("pdf_password", "")) as doc:
            try:
                signed = bool(list(signature_fields(doc)) or "/Perms" in doc.Root)
                document_order(view, len(doc.pages))
                if not writing:
                    report = redaction_preview(doc, data, request, signed)
                    if report["verified"] and not report["blocked"]:
                        report["plan"] = plan
                    return {"redaction": report}
                count = len(doc.pages)
                order = document_order(view, count)
                rotations = page_rotations(view.get("rotations", [0]*count), count)
                number = view.get("page")
                if number not in order or rotations[number-1] != view.get("rotation", 0):
                    raise UserError("Pořadí nebo otočení stránky se změnilo.")
                if Path(request["output"]).exists():
                    raise UserError("Zvolte dosud nepoužitý název PDF.")
                with output_file(src, request) as pending:
                    redaction_preview(doc, data, request, signed, copy=(order, rotations, pending))
                    if digest(src) != checksum:
                        raise UserError("Zdroj se změnil. Kopie nebyla vydána.")
                return "Kopie s upravitelným textem byla uložena."
            except TextError as exc:
                raise UserError(str(exc)) from exc
            except (ValueError, TypeError, AttributeError, IndexError, KeyError) as exc:
                raise UserError("Znečitelnění nelze ověřit. Vyberte znovu původní text.") from exc
    if request["action"] == "text_edit" and any(k.startswith("swap_") for k in request):
        return swap_document_face(src, request)
    if request["action"] == "font_replacement_check":
        from save_font_plan import replacement_check, swap_plan
        from save_font_subset import digest
        source, target = request.get("swap_source", ""), request.get("swap_target", "")
        if (request.get("output") or request.get("output_dir") or
                not isinstance(source, str) or not isinstance(target, str) or
                len(source) > 255 or len(target) > 64 or (bool(source) != bool(target) and not (source and request.get("swap_priority")))):
            raise UserError("Neplatná kontrola náhrady písma.")
        with open_pdf(src, request.get("pdf_password", "")) as document:
            try:
                if not source:
                    return {"swap": replacement_check(document, order=request.get("swap_order"))}
                if not target:
                    return {"swap": replacement_check(document, source, order=request.get("swap_order"),
                                                      priority=request["swap_priority"])}
                checksum = digest(src)
                preview = request.get("swap_preview")
                data = {} if preview else None
                report = swap_plan(document, checksum, request, write_data=data)
                if preview and report["ready"]:
                    from save_font_subset import swap_preview
                    try:
                        report["preview"] = swap_preview(src, document, data, report, request)
                    except Exception:
                        # Keep the verified check and let the user explicitly decide without a preview.
                        report["preview"] = None
                if digest(src) != checksum:
                    raise UserError("Dokument se změnil.")
                return {"swap": report}
            except Exception as exc:
                raise UserError("Náhradu písma se nepodařilo ověřit.") from exc
    if request["action"] == "document_font_faces":
        from document_fonts import picker_faces
        with open_pdf(src, request.get("pdf_password", "")) as document:
            try:
                return {"document_fonts": picker_faces(document, request.get("font_previews") is True)}
            except Exception as exc:
                raise UserError("Katalog písem dokumentu nelze ověřit.") from exc
    if request["action"] in ("save_font_subset", "save_font_full", "save_font_family"):
        scope = request["action"].removeprefix("save_font_")
        from save_font_subset import Blocked, digest, write_copy
        allowed = {"action", "input", "output", "font_plan_id", "pdf_password", "font_modes", "font_picks"}
        faces = request.get("family_faces")
        if scope in ("full", "family"):
            allowed.add("font_selection")
        if scope == "family":
            allowed.add("family_faces")
            if (not isinstance(faces, list) or not 1 <= len(faces) <= 4096
                    or any(not isinstance(s, str) or not s or len(s) > 255 for s in faces)
                    or len(set(faces)) != len(faces)):
                raise UserError("Potvrďte přesný seznam řezů pro vložení.")
        if (set(request) - allowed or not request.get("output") or not request.get("font_plan_id")
                or request.get("pdf_password")):
            raise UserError("Pro vložení písem vyberte nový soubor a ověřený plán nešifrovaného PDF.")
        target = Path(request["output"])
        destination = target.resolve()
        if os.path.lexists(target) or destination == src.resolve():
            raise UserError("Pro kopii s písmy vyberte nový soubor PDF.")
        with output_file(src, request) as pending:
            snapshot = pending.parent / "source.pdf"
            shutil.copyfile(src, snapshot)
            try:
                checksum = write_copy(snapshot, pending, request["font_plan_id"],
                                      destination, font_confirm, prepare_edit, scope=scope, family_faces=faces, selection=request.get("font_selection"), modes=request.get("font_modes"), picks=request.get("font_picks"))
            except Blocked as exc:
                if str(exc) == "consent":
                    raise UserError("Vložení písem nebylo potvrzeno. Kopie nevznikla.") from exc
                raise UserError("Plán nebo výsledek vložení písem nelze ověřit. Kopie nevznikla.") from exc
            except pikepdf.PasswordError as exc:
                raise UserError("Vložení písem do šifrovaného PDF zatím není podporováno.") from exc
            if (digest(src) != checksum or target.resolve() != destination or os.path.lexists(target)):
                raise UserError("Zdroj nebo cíl se změnil. Kopie nebyla uložena.")
        if scope == "family":
            return "Kopie PDF s vybranými rodinami písem byla uložena."
        if scope == "full":
            return "Kopie PDF s celými použitými řezy byla uložena."
        return "Kopie PDF s podmnožinami písem byla uložena."
    if request["action"] == "save_font_plan":
        from hashlib import file_digest
        from save_font_plan import plan, bind_plan
        scope = request.get("font_scope")
        editable = request.get("editable", True)
        faces = request.get("family_faces", [])
        if (scope not in ("preserve", "subset", "full", "family") or type(editable) is not bool
                or request.get("output") or request.get("output_dir")
                or not isinstance(faces, list) or len(faces) > 4096
                or any(not isinstance(s, str) or not s or len(s) > 255 for s in faces)
                or len(set(faces)) != len(faces) or (faces and scope != "family")):
            raise UserError("Neplatné volby kontroly vložení písem.")
        with src.open("rb") as stream:
            digest = file_digest(stream, "sha256").hexdigest()
        with open_pdf(src, request.get("pdf_password", "")) as document:
            result = plan(document, scope, editable=editable, family_faces=faces, selection=request.get("font_selection"), modes=request.get("font_modes"), picks=request.get("font_picks"))
        with src.open("rb") as stream:
            if digest != file_digest(stream, "sha256").hexdigest():
                raise UserError("Dokument se během kontroly písem změnil.")
        return {"font_plan": bind_plan(result, digest)}
    if request["action"] == "save_font_inventory":
        from save_font_inventory import inventory
        editable = request.get("editable", True)
        if request.get("output") or type(editable) is not bool:
            raise UserError("Kontrola písem nepřijímá výstupní soubor ani neplatný režim.")
        with open_pdf(src, request.get("pdf_password", "")) as document:
            from save_font_plan import plan
            report = inventory(document, editable=editable)
            check = plan(document, "family", editable=editable, discover=True)
            report["candidates"] = check["candidates"]
            report["checks"] = check["entries"]
            report["warnings"] = sorted(set(report["warnings"] + check["warnings"]) - {"review_family_faces"})
            return {"font_inventory": report}
    if request["action"] == "page_inventory":
        from page_inventory import inspect_page
        page = request.get("view", {}).get("page", 1)
        password = request.get("pdf_password", "")
        opened = (nullcontext(reader.document(src, password, open_pdf)) if reader is not None
                  else open_pdf(src, password))
        with opened as document:
            if type(page) is not int or not 1 <= page <= len(document.pages):
                raise UserError("Vyberte existující stranu PDF.")
            return {"inventory": inspect_page(document, document.pages[page-1])}
    operation = {"transform": transform, "sign": sign, "verify": verify,
                 "preview": inspect_document, "scan": inspect_document, "describe": inspect_document,
                 "screen": inspect_document, "thumbnail": inspect_document, "print_page": inspect_document,
                 "reader_notes": inspect_document,
                 "edit_pages": save_page_edits, "save_document": save_document,
                 "split": split_document, "ocr": ocr_document, "insert_pages": insert_document_pages,
                 "insert_probe": inspect_insertion_colors,
                 "text_probe": edit_text_document, "text_edit": edit_text_document,
                 "text_preview": edit_text_document, "text_background": edit_text_document, "object_probe": edit_object_document,
                 "object_snapshot": edit_object_document, "object_crop_preview": edit_object_document,
                 "object_crop_motion_preview": edit_object_document, "object_drag_preview": edit_object_document,
                 "object_edit": edit_object_document}.get(request.get("action"))
    if operation is None:
        raise UserError("Neznámá akce.")
    if operation is inspect_document:
        return inspect_document(src, request, raster=raster, reader=reader)
    view = request.get("view", {})
    if request["action"] == "transform":
        return guarded_export(src, request, progress=progress)
    if request["action"] == "sign" and view.keys() & {"rotations", "bookmarks"}:
        # Keep draft edits in the same transaction as export or signing.
        with tempfile.TemporaryDirectory(prefix="pdf-draft-") as folder, output_file(src, request) as pending:
            draft = Path(folder) / "draft.pdf"
            save_page_edits(src, {**request, "output": str(draft), "overwrite": False})
            return operation(draft, {**request, "output": str(pending), "overwrite": False})
    return operation(src, request)


def respond(payload, *, raster=False, reader=None, progress=None, font_confirm=None):
    pixels = ()
    try:
        options = {"font_confirm": font_confirm} if font_confirm is not None else {}
        result = dispatch(json.loads(payload), raster=raster, reader=reader, progress=progress, **options)
        if raster and isinstance(result, dict):
            if (frame := result.pop("raster", None)) is not None:
                pixels = (frame,)
        if isinstance(result, str):
            response = {"status": "ok", "message": result}
        else:
            response = {"status": "ok", "message": result.pop("message", ""), "view": result}
    except MergeEncryption as exc:
        response = {"status": "merge_encrypted", "message": str(exc)}
    except SignedPDF as exc:
        response = {"status": "signed_pdf", "message": str(exc)}
    except (UserError, ProfileError, ProofError, PDFXError, ColorConversionError, BookmarkError) as exc:
        response = {"status": "error", "message": str(exc)}
        if getattr(exc, "collision", None):
            response["collision"] = exc.collision
    except FileExistsError:
        response = {"status": "error", "message": "Cílový soubor už existuje. Vyberte nový název."}
    except PermissionError:
        response = {"status": "error", "message": "Soubor nebo složku nelze otevřít. "
                    "Zkontrolujte přístup a zavřete soubor v jiné aplikaci."}
    except Exception as exc:
        response = {"status": "error", "message": f"PDF se nepodařilo zpracovat ({type(exc).__name__}).\n{str(exc)[:1600]}"}
    try:
        return json.dumps(response, ensure_ascii=True), pixels
    except RecursionError:
        if "inventory" not in response.get("view", {}):
            raise
        from page_inventory import encode_deep_inventory
        return encode_deep_inventory(response), pixels


def search_responses(payload):
    try:
        from reader_search import search_pdf

        request = json.loads(payload)
        source = Path(request["input"])
        password = request.get("pdf_password", "")
        query = " ".join(request["query"].split())
        if not query or len(query) > 256 or "\x00" in query:
            raise UserError("Zadejte hledaný text o délce nejvýše 256 znaků.")
        with open_pdf(source, password) as pdf:
            order = request["order"]
            if not order or any(type(number) is not int or not 1 <= number <= len(pdf.pages) for number in order):
                raise UserError("Hledání vyžaduje platné stránky otevřeného PDF.")
            yield from search_pdf(pdf, source, password, order, query)
    except UserError as exc:
        yield dict(status="error", message=str(exc))
    except Exception as exc:
        yield dict(status="error", message=f"PDF se nepodařilo prohledat ({type(exc).__name__}).\n{str(exc)[:1200]}")


def _report_export_progress(stage, done=0, total=0):
    event = json.dumps({"stage": stage, "done": done, "total": total}, separators=(",", ":"))
    print("export-progress " + event, file=sys.stderr, flush=True)


def main():
    logging.disable(logging.CRITICAL)
    args = sys.argv[1:]
    raster = args == ["--reader-stream"]
    source, output = sys.stdin.buffer, sys.stdout.buffer
    if args in (["--font-subset"], ["--font-full"], ["--font-family"]):
        expected = "save_font_" + args[0].removeprefix("--font-")
        from save_font_subset import prompt
        from functools import partial
        line = source.readline()
        try:
            job = json.loads(line)
        except ValueError:
            job = None
        if not isinstance(job, dict) or job.get("action") != expected:
            line = json.dumps({"action": expected, "input": ""}).encode("ascii")
        header, _ = respond(line, font_confirm=partial(prompt, source, output))
        output.write(header.encode("ascii") + b"\n")
        output.flush()
        return
    if args == ["--search"]:
        for result in search_responses(source.read()):
            output.write(json.dumps(result, ensure_ascii=True).encode("ascii") + b"\n")
            output.flush()
        return
    reader = ScreenReader() if raster else None
    progress = _report_export_progress if args == ["--export-progress"] else None
    try:
        for line in source if raster or args == ["--stream"] else (source.read(),):
            header, pixels = respond(line, raster=raster, reader=reader, progress=progress)
            output.write(header.encode("ascii") + b"\n")
            for layer in pixels:
                output.write(layer)
            output.flush()
            del header, pixels
    finally:
        if reader is not None:
            reader.close()


if __name__ == "__main__":
    main()
