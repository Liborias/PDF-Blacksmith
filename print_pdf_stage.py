"""Private vector imposition for print_pdf. Only guarded_export may publish."""

from hashlib import sha256
from io import BytesIO
from pathlib import Path
import shutil

import pikepdf as p
from PIL import ImageCms

from color_conversion import resolve_gray_icc
from export_inventory import PikeGraph, inventory_export_content
from export_note_filter import NoteFilterError, NotePlan, check_retained_graph, file_digest
from export_print_stage import postflight_print_notes
from print_pdf_plan import check, conversion_options, validate_sheets, profile_entry
from print_profiles import icc_matches
from proof import ProofError, print_annotation_included, print_widget_field_type


def check_cancelled(request):
    if "cancel_file" in request:
        try:
            Path(request["cancel_file"]).lstat()
        except FileNotFoundError:
            return
        raise ProofError("Tisk do PDF byl zrušen.")


def check_gray_profile(data, expected):
    """Check the very bytes transform is about to pass to Ghostscript."""
    check(icc_matches(data, b"GRAY") and sha256(data).hexdigest() == expected,
          "Otisk nebo barevný prostor zvoleného šedého profilu ICC nesouhlasí.")
    try:
        profile = ImageCms.ImageCmsProfile(BytesIO(data))
        ImageCms.buildTransformFromOpenProfiles(ImageCms.createProfile("sRGB"), profile, "RGB", "L")
    except (ValueError, OSError, ImageCms.PyCMSError) as exc:
        raise ProofError("Zvolený profil ICC nelze použít jako výstupní šedý profil.") from exc


def check_source(pdf):
    if pdf.is_encrypted and not pdf.owner_password_matched:
        check(pdf.allow.print_lowres and pdf.allow.print_highres and pdf.allow.extract,
              "Oprávnění PDF nedovolují vektorový tisk do nové kopie.")
    report = inventory_export_content(pdf)
    check(not report["has_xfa"], "Tisk formulářů XFA do PDF není podporován.")
    check(not report["signature_values"] and not report["permission_signature"],
          "Tisk podepsaného dokumentu do PDF není podporován.")
    check(not report["issues"], "Strukturu dokumentu nelze bezpečně připravit k tisku do PDF.")
    # Also detect signatures and timestamps outside the ordinary field tree.
    check_retained_graph(pdf.Root, [page.obj for page in pdf.pages], PikeGraph(),
                         NotePlan(frozenset(), (), 0, 0), extra_roots=(pdf.trailer,))


def check_button_state(annot):
    """A radio group may have a different sibling selected."""
    field = annot
    for _ in range(64):
        if "/V" in field or "/Parent" not in field:
            break
        field = field.Parent
    state = annot.get("/AS")
    value = field.get("/V", p.Name.Off)
    normal = annot.get("/AP", {}).get("/N")
    if isinstance(normal, p.Dictionary):
        check(isinstance(value, p.Name), "Neplatná hodnota zaškrtávacího pole.")
        expected = value if str(value) in normal else p.Name.Off
        check(isinstance(state, p.Name) and state == expected and str(state) in normal,
              "Vzhled zaškrtávacího pole neodpovídá jeho hodnotě.")


def appearances(pdf, page, plan, slot, out, objects):
    """Paint only printable normal appearances, without importing live annotations."""
    for index, annot in enumerate(page.obj.get("/Annots", ())):
        if not print_annotation_included(annot, plan["forms"], plan["notes"]):
            continue
        flags = annot.get("/F", 0)
        check(type(flags) is int and flags >= 0, "Neplatné příznaky tiskové anotace.")
        subtype = annot.get("/Subtype")
        if not flags & 4 or flags & 3 or subtype == p.Name.Popup:
            continue
        if subtype == p.Name.Link and "/AP" not in annot:
            # A borderless link has no printed appearance or action on the sheet.
            border = annot.get("/Border", [0, 0, 1])
            check(annot.get("/BS", {}).get("/W", border[2]) == 0,
                  "Viditelný odkaz nemá připravený tiskový vzhled.")
            continue
        if subtype == p.Name.Widget:
            field_type = print_widget_field_type(annot)
            check(field_type in ("/Tx", "/Btn", "/Ch", "/Sig")
                  and not pdf.Root.AcroForm.get("/NeedAppearances", False),
                  "Formulář nemá spolehlivý tiskový vzhled.")
            if field_type == "/Btn":
                check_button_state(annot)
        annotation = p.Annotation(annot)
        appearance = annotation.get_appearance_stream(p.Name.N)
        name = p.Name(f"/A{slot}_{index}")
        # QPDF handles the AP's own BBox/Matrix and NoRotate flag. Do not
        # draw the page's annotation array again in the converter.
        content = annotation.get_page_content_for_appearance(name, int(page.obj.get("/Rotate", 0)) % 360, 4)
        check(isinstance(appearance, p.Stream) and appearance.get("/Subtype") == p.Name.Form
              and content and "/OC" not in annot,
              "Anotace nebo formulářové pole nemá podporovaný tiskový vzhled.")
        objects[name] = out.copy_foreign(appearance)
        yield content


def operands(values):
    # Scientific notation is not legal in a PDF content stream.
    return " ".join(f"{n:.14f}".rstrip("0").rstrip(".") for n in values)


def assemble(pdf, plan, destination, report):
    with p.Pdf.new() as out:
        for key in ("/OutputIntents", "/OCProperties"):
            if key in pdf.Root:
                out.Root[key] = out.copy_foreign(pdf.make_indirect(pdf.Root[key]))
        total = len(plan["sheets"])
        for index, side in enumerate(plan["sheets"]):
            report("prepare", index, total)
            sheet = out.add_blank_page(page_size=tuple(plan["paper_pt"]))
            objects = p.Dictionary()
            content = []
            for slot, cell in enumerate(side):
                page = pdf.pages[cell["page"] - 1]
                # as_form_xobject defaults to TrimBox and a transformed page.
                # The UI matrix already includes CropBox, UserUnit and both turns.
                form = page.as_form_xobject(handle_transformations=False)
                form.BBox = p.Array(cell["crop"])
                name = p.Name(f"/Cell{slot}")
                objects[name] = out.copy_foreign(form)
                x, y, r, t = cell["clip_pt"]
                clip = operands((x, y, r - x, t - y))
                matrix = operands(cell["matrix"])
                content.append(f"q\n{clip} re W n\n{matrix} cm\n{name} Do\n".encode("ascii"))
                content.extend(appearances(pdf, page, plan, slot, out, objects))
                content.append(b"Q\n")
            sheet.Resources = p.Dictionary(XObject=objects)
            sheet.Contents = out.make_stream(b"".join(content))
        report("prepare", total, total)
        out.save(destination, min_version="1.7", fix_metadata_version=False)


def profile_digests(pdf):
    return [sha256(profile.read_bytes()).digest() for intent in pdf.Root.get("/OutputIntents", ())
            if isinstance(profile := intent.get("/DestOutputProfile"), p.Stream)]


def check_output(path, plan, original_profiles):
    box = (0, 0, *plan["paper_pt"])
    expected = [((box,) * 5, 1, 0)] * len(plan["sheets"])
    postflight_print_notes(path, expected)
    colors = plan["conversion"]
    error = "Výstupní profil tiskových listů neodpovídá zadání."
    with p.Pdf.open(path, attempt_recovery=False) as pdf:
        if colors["mode"] in ("unchanged", "rich_black"):
            check(profile_digests(pdf) == original_profiles, error)
            return
        intents = pdf.Root.get("/OutputIntents", ())
        if colors["mode"] == "gray" and colors["gray_profile"] == "automatic":
            check(not intents, error)
            return
        check(len(intents) == 1, error)
        stream = intents[0].get("/DestOutputProfile")
        check(isinstance(stream, p.Stream), error)
        data = stream.read_bytes()
        if colors["mode"] == "k_cmyk":
            profile = profile_entry(colors["k_profile"])
            check(stream.N == 4 and icc_matches(data, b"CMYK") and sha256(data).hexdigest() == profile["sha256"], error)
        elif colors["gray_profile"] == "custom":
            check(stream.N == 1 and sha256(data).hexdigest() == colors["icc_sha256"], error)
        else:
            gamma, _ = resolve_gray_icc(colors["gray_profile"])
            # The generated ICC creation date occupies bytes 24..35.
            check(stream.N == 1 and data[:24] == gamma[:24] and data[36:] == gamma[36:], error)


def print_sheets(snapshot, pending, request, sources, transform, report):
    plan = request["print_plan"]
    check(plan["source_sha256"] == sources[0].digest.hex(),
          "Otisk tiskového plánu neodpovídá pracovnímu PDF.")
    options = conversion_options(plan["conversion"])
    password = request.get("pdf_password", "")
    assembled = pending.with_name("sheets.pdf")
    try:
        if len(sources) == 2:
            original = pending.with_name("original.pdf")
            shutil.copyfile(sources[1].path, original)
            check(file_digest(original) == sources[1].digest, "Původní PDF se mezitím změnilo.")
            with p.Pdf.open(original, password=password, attempt_recovery=False) as pdf:
                check_source(pdf)
        with p.Pdf.open(snapshot, password=password, attempt_recovery=False) as pdf:
            check_source(pdf)
            validate_sheets(pdf, plan)
            original_profiles = profile_digests(pdf)
            assemble(pdf, plan, assembled, report)
        check(file_digest(snapshot) == sources[0].digest, "Pracovní PDF se mezitím změnilo.")
        if options["color_mode"] == "unchanged":
            assembled.replace(pending)
            result = f"Uloženo PDF. Počet listů {len(plan['sheets'])}."
        else:
            # No public target, passwords, overwrite approval or UI options.
            private = dict(action="transform", input=str(assembled), output=str(pending), overwrite=False,
                           ghostscript=request.get("ghostscript"), **options)
            result = transform(assembled, private, progress=report,
                               gray_icc_sha256=plan["conversion"].get("icc_sha256"))
        check_output(pending, plan, original_profiles)
        return result
    except p.PasswordError as exc:
        raise ProofError("Zadejte platné heslo k PDF.") from exc
    except (NoteFilterError, p.PdfError) as exc:
        raise ProofError("Kontrola tiskových listů nebo ochrany dokumentu se nezdařila.") from exc
