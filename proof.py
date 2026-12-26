"""Plate proofs from Ghostscript's actual rendered separations."""

from base64 import b64encode
from collections import OrderedDict
from contextlib import ExitStack, nullcontext
from dataclasses import dataclass
from io import BytesIO
import math
from pathlib import Path
import re
from tempfile import TemporaryDirectory
import zlib

from PIL import Image, ImageChops, ImageCms, ImageMath

from print_profiles import get_profile, source_cmyk


PROCESS = ("Cyan", "Magenta", "Yellow", "Black")
PLATE_ORDER = {name: n for n, name in enumerate(PROCESS)}
TONE_BAND_ROWS = 32
BOXES = {"media": ("mediabox", None), "crop": ("cropbox", "-dUseCropBox"),
         "trim": ("trimbox", "-dUseTrimBox"), "bleed": ("bleedbox", "-dUseBleedBox")}


class ProofError(ValueError):
    pass


def plate_order(name):
    return PLATE_ORDER.get(name, 4), name.casefold(), name


def output_intent(pdf):
    for intent in pdf.Root.get("/OutputIntents", []):
        condition = str(intent.get("/OutputConditionIdentifier", "")).strip()
        description = str(intent.get("/Info", "")).strip()
        if condition and condition.casefold() not in description.casefold():
            return f"{condition} · {description}" if description else condition
        if description:
            return description
    return ""


def print_profile(exe, folder, pdf, key):
    source = source_cmyk(pdf)
    label = "Výchozí CMYK Ghostscriptu"
    profile = None
    if key:
        profile, label, _ = get_profile(key, "")
    elif source:
        profile = source
        label = "CMYK z výstupního záměru PDF"
    if not profile:
        bundled = Path(exe).parent.parent / "iccprofiles" / "default_cmyk.icc"
        system = Path("/usr/share/color/icc/ghostscript/default_cmyk.icc")
        for path in (bundled, system):
            if path.is_file():
                profile = path.read_bytes()
                break
    if not profile:
        return None, label, []

    (folder / "simulace.icc").write_bytes(profile)
    if source and source != profile:
        (folder / "zdroj.icc").write_bytes(source)
        source_file = "zdroj.icc"
    else:
        source_file = "simulace.icc"
    args = ["-dUsePDFX3Profile=false", "--permit-file-read=simulace.icc",
            "-sOutputICCProfile=simulace.icc", f"-sDefaultCMYKProfile={source_file}"]
    if source_file != "simulace.icc":
        args.append("--permit-file-read=zdroj.icc")
    return profile, label, args


def render_dpi(pdf, pages, requested, pixel_limit, box, *, fractional=False):
    max_inches = max(max(page_size(pdf.pages[n-1], box)) for n in pages) / 72
    if max_inches <= 0 or (max_inches > pixel_limit and not fractional):
        raise ProofError("Formát stránky je pro bezpečný náhled příliš velký nebo neplatný.")
    limit = pixel_limit / max_inches
    return min(requested, limit if fractional else int(limit))


def render(exe, folder, gs, source, pages, dpi, profile_args, prefix, spot_colors=None):
    args = ["-q", "-sDEVICE=tiffsep", "-dPrinted=true",
            "-dOverprint=/enable", "-dDeviceGrayToK=true", "-sCompression=lzw",
            f"-r{dpi}", "-sPageList=" + ",".join(map(str, pages)),
            f"-sOutputFile={prefix}-%d.tif", *profile_args]
    if spot_colors is not None:
        args.append("-dPrintSpotCMYK=true")
    log = gs(exe, folder, [*args, "-f", source])
    if re.search(r"too many (?:spot colors|colorants)|maximum number.*(?:spots|colorants)", log, re.I):
        raise ProofError("Ghostscript překročil počet podporovaných tiskových desek.")
    if spot_colors is not None:
        for name, c, m, y, k in re.findall(
                r'^%%SeparationColor: "(.*)" 100% ink = (\d+) (\d+) (\d+) (\d+) CMYK\r?$', log, re.M):
            weights = tuple(map(int, (c, m, y, k)))
            if max(weights) <= FULL_INK:
                spot_colors[name] = weights
    groups = {}
    pattern = re.compile(rf"^{re.escape(prefix)}-(\d+)(?:\((.*)\))?\.tif$", re.S)
    for path in folder.glob(f"{prefix}-*.tif"):
        match = pattern.fullmatch(path.name)
        if match:
            groups.setdefault(int(match[1]), {})[match[2]] = path
    rendered = [group for _, group in sorted(groups.items())]
    if len(rendered) != len(pages) or any(None not in group for group in rendered):
        raise ProofError("Ghostscript nevytvořil tiskový náhled všech vybraných stran.")
    if any(not set(PROCESS).issubset(group) for group in rendered):
        raise ProofError("Ghostscript nevytvořil úplné procesní separace.")
    return rendered


def box_options(req):
    box = BOXES.get(req.get("box", "media"))
    if box is None:
        raise ProofError("Typ rámečku stránky je neplatný.")
    attribute, flag = box
    if attribute in ("trimbox", "bleedbox"):
        # A missing TrimBox or BleedBox takes the CropBox as its default.
        return attribute, [flag, "-dUseCropBox"]
    return attribute, [flag] if flag else []


def page_box(page, box, *, media=None):
    left, bottom, right, top = map(float, getattr(page, box))
    left, right = sorted((left, right))
    bottom, top = sorted((bottom, top))
    if box != "mediabox":
        ml, mb, mr, mt = media if media is not None else page_box(page, "mediabox")
        left, right = max(left, ml), min(right, mr)
        bottom, top = max(bottom, mb), min(top, mt)
    return left, bottom, right, top


def page_size(page, box):
    return box_size(page_box(page, box), *page_units(page))


def page_units(page):
    return float(page.obj.get("/UserUnit", 1)), int(page.obj.get("/Rotate", 0)) % 180 == 90


def box_size(bounds, unit, turned):
    left, bottom, right, top = bounds
    width, height = max(1, (right-left)*unit), max(1, (top-bottom)*unit)
    return (height, width) if turned else (width, height)


def describe_page_geometry(page, bounds, sizes):
    """Raw PDF coordinates, separate from physical points and draft rotation.

    Optional metadata only: do not change legacy rendering or guess a box
    when its physical extent cannot be confirmed against the reader sizes.
    """
    try:
        raw_unit = page.obj.get("/UserUnit", 1)
        raw_angle = page.obj.get("/Rotate", 0)
        unit, angle = float(raw_unit), float(raw_angle)
        if isinstance(raw_unit, bool) or isinstance(raw_angle, bool):
            return None
        if not math.isfinite(unit) or unit <= 0 or not math.isfinite(angle) or angle % 90:
            return None
        # pikepdf normally resolves inheritable page attributes at open.
        # If a parent rotation remains unresolved, do not claim exactness.
        if "/Rotate" not in page.obj:
            node = page.obj
            for _ in range(100):
                node = node.get("/Parent")
                if node is None:
                    break
                if "/Rotate" in node:
                    if float(node["/Rotate"]) != 0:
                        return None
                    break
            else:
                return None
        rotation = int(angle) % 360
        valid = {}
        for name, box in bounds.items():
            left, bottom, right, top = box
            width, height = (right-left)*unit, (top-bottom)*unit
            if not all(math.isfinite(x) for x in (*box, width, height)):
                continue
            if min(width, height) < 1:
                continue
            physical = (height, width) if rotation % 180 else (width, height)
            if physical == sizes[name]:
                valid[name] = box
        if "media" not in valid:
            return None
        return dict(boxes=valid, user_unit=unit, rotation=rotation)
    except (ValueError, TypeError, OverflowError, AttributeError, KeyError, RuntimeError):
        return None


def describe_page_dimensions(page):
    media = page_box(page, "mediabox")
    units = page_units(page)
    bounds = {name: media if attr == "mediabox" else page_box(page, attr, media=media)
              for name, (attr, _) in BOXES.items()}
    dimensions = {name: box_size(box, *units) for name, box in bounds.items()}
    return dimensions, describe_page_geometry(page, bounds, dimensions)


def describe_changed_geometry(pdf, changed):
    """Only changed source pages; order matches changed_pages in the reply."""
    geometry = []
    for number in changed:
        try:
            if type(number) is not int or not 1 <= number <= len(pdf.pages):
                return None
            _, entry = describe_page_dimensions(pdf.pages[number-1])
        except (ValueError, TypeError, OverflowError, RuntimeError, pikepdf.PdfError):
            entry = None
        geometry.append(entry)
    return geometry


def describe(pdf):
    sizes, geometry = [], []
    for page in pdf.pages:
        dimensions, entry = describe_page_dimensions(page)
        sizes.append(dimensions)
        geometry.append(entry)
    return dict(pages=len(sizes), sizes=sizes, output_intent=output_intent(pdf),
                page_geometry=geometry)


def page_options(pdf, req):
    page = req.get("page", 1)
    rotation = req.get("rotation", 0)
    if type(page) is not int or not 1 <= page <= len(pdf.pages):
        raise ProofError("Vyberte existující stránku PDF.")
    if type(rotation) is not int or rotation not in (0, 90, 180, 270):
        raise ProofError("Otočení stránky musí být násobkem 90 stupňů.")
    return page, rotation


def render_source(pdf, src, folder, stage):
    if pdf.is_encrypted:
        stage(pdf, src, folder / "nahled.pdf")
        return "nahled.pdf"
    return str(src.resolve())


def screen_target(req, printed, *, thumbnail=False):
    target = req.get("pixels", 1850)
    minimum, maximum = (128, 640) if thumbnail else (400, 4096 if printed else 3200)
    if type(target) is not int or not minimum <= target <= maximum:
        raise ProofError("Rozlišení náhledu je neplatné.")
    return target


def screen_region(page, box, rotation, region):
    if not isinstance(region, dict):
        raise ProofError("Výřez náhledu je neplatný.")
    zoom = region.get("zoom")
    coordinates = [region.get(key) for key in ("x", "y", "width", "height")]
    if (type(zoom) not in (int, float) or not 0 < zoom <= 256
            or any(type(value) is not int for value in coordinates)):
        raise ProofError("Výřez náhledu je neplatný.")
    x, y, w, h = coordinates
    if min(x, y) < 0 or not (1 <= w <= 4096 and 1 <= h <= 4096) or w*h > (4 << 20):
        raise ProofError("Rozměry výřezu náhledu jsou neplatné.")
    width, height = (max(1, math.floor(points*zoom + 0.5)) for points in page_size(page, box))
    rotated_width, rotated_height = (height, width) if rotation % 180 else (width, height)
    if x + w > rotated_width or y + h > rotated_height:
        raise ProofError("Výřez přesahuje stránku.")
    return zoom, (x, y, w, h), (width, height)


def screen_region_args(page, box, rotation, region):
    zoom, (x, y, w, h), (width, height) = screen_region(page, box, rotation, region)
    # Undo the reader's draft rotation before placing the region on the device.
    if rotation == 90:
        x, y, w, h = y, height-x-w, h, w
    elif rotation == 180:
        x, y = width-x-w, height-y-h
    elif rotation == 270:
        x, y, w, h = width-y-h, x, h, w
    # PageOffset is in device directions. Its Y origin shifts when the device
    # height is reduced from the full page to the region height.
    dx, dy = -x/zoom, (height-y-h)/zoom
    return [f"-r{zoom*72:.12f}", f"-g{w}x{h}", "-dFIXEDMEDIA",
            "-c", f"<< /PageOffset [{dx:.12f} {dy:.12f}] >> setpagedevice"]


# Only ordinary comment/markup annotations are working notes. Preserve
# links, signatures, redaction appearances, rich media and unknown kinds.
PRINT_NOTE_SUBTYPES = frozenset({
    "/Text", "/FreeText", "/Line", "/Square", "/Circle", "/Polygon",
    "/PolyLine", "/Highlight", "/Underline", "/Squiggly", "/StrikeOut",
    "/Stamp", "/Caret", "/Ink", "/FileAttachment", "/Sound",
})


def print_content_options(req):
    options = req.get("print_content", {})
    if not isinstance(options, dict):
        raise ProofError("Nastavení obsahu tisku je neplatné.")
    forms = options.get("forms", True)
    notes = options.get("notes", False)
    if type(forms) is not bool or type(notes) is not bool:
        raise ProofError("Nastavení obsahu tisku je neplatné.")
    return forms, notes


def print_widget_field_type(widget):
    import pikepdf

    # Field type can be inherited through several parents. Fail closed
    # for unknown/cyclic fields rather than accidentally hiding a signature.
    field = widget
    seen = set()
    for _ in range(64):
        if not isinstance(field, pikepdf.Dictionary):
            break
        if field.is_indirect:
            if field.objgen in seen:
                break
            seen.add(field.objgen)
        if "/FT" in field:
            return str(field.FT)
        field = field.get("/Parent")
    return None


def is_print_note(annot):
    import pikepdf

    if not isinstance(annot, pikepdf.Dictionary):
        return False
    subtype = str(annot.get("/Subtype", ""))
    if subtype in PRINT_NOTE_SUBTYPES:
        return True
    if subtype == "/Popup":
        parent = annot.get("/Parent")
        return (isinstance(parent, pikepdf.Dictionary)
                and str(parent.get("/Subtype", "")) in PRINT_NOTE_SUBTYPES)
    return False


def print_annotation_included(annot, forms, notes):
    """Shared print policy. The renderer still applies the PDF Print flag."""
    import pikepdf

    if not notes and is_print_note(annot):
        return False
    if (not forms and isinstance(annot, pikepdf.Dictionary)
            and str(annot.get("/Subtype", "")) == "/Widget"):
        field_type = print_widget_field_type(annot)
        if field_type in ("/Tx", "/Btn", "/Ch"):
            return False
        if field_type != "/Sig":
            raise ProofError("Neznámý typ formulářového pole nelze bezpečně skrýt.")
    return True


def stage_print_content(pdf, src, folder, stage, page_number, req):
    """Filter ONLY a freshly opened, disposable print-page PDF snapshot.

    Preserve field trees and values, /AP, signatures and links. Normal PDF
    annotation visibility/Print flags still apply. Never save to src.
    """
    import pikepdf

    forms, notes = print_content_options(req)
    acroform = pdf.Root.get("/AcroForm")
    if (not forms and isinstance(acroform, pikepdf.Dictionary)
            and "/XFA" in acroform):
        raise ProofError("Skrytí formulářových polí XFA při tisku není podporováno.")
    if forms and notes:
        return render_source(pdf, src, folder, stage)
    page = pdf.pages[page_number - 1]
    annots = page.obj.get("/Annots")
    if annots is None:
        return render_source(pdf, src, folder, stage)
    if not isinstance(annots, pikepdf.Array):
        raise ProofError("Anotace stránky nelze bezpečně připravit k tisku.")
    kept = [annot for annot in annots if print_annotation_included(annot, forms, notes)]
    if len(kept) == len(annots):
        return render_source(pdf, src, folder, stage)
    # The source document is opened independently for each print request.
    # Restore even the in-memory page array after saving a private temporary
    # render input, and keep the original file bytes untouched.
    destination = folder / "tisk-obsah.pdf"
    try:
        page.obj.Annots = pikepdf.Array(kept)
        pdf.save(destination, encryption=False, fix_metadata_version=False)
    finally:
        page.obj.Annots = annots
    return destination.name


def screen_page(pdf, src, req, exe, gs, stage, *, printed=False, thumbnail=False):
    page, rotation = page_options(pdf, req)
    box, args = box_options(req)
    target = screen_target(req, printed, thumbnail=thumbnail)
    if not printed and "region" in req:
        resolution = screen_region_args(pdf.pages[page-1], box, rotation, req["region"])
    else:
        dpi = render_dpi(pdf, [page], 300 if printed else 4608, target, box, fractional=thumbnail)
        resolution = [f"-r{dpi}"]
    with TemporaryDirectory(prefix="pdf-view-") as name:
        folder = Path(name)
        source = (stage_print_content(pdf, src, folder, stage, page, req) if printed
                  else render_source(pdf, src, folder, stage))
        gs(exe, folder, ["-q", "-sDEVICE=png16m", f"-dPrinted={'true' if printed else 'false'}", "-dGraphicsAlphaBits=4",
                         "-dTextAlphaBits=4", f"-sPageList={page}",
                         "-sOutputFile=obraz.png", *args, *resolution, "-f", source])
        png = folder / "obraz.png"
        if rotation:
            with Image.open(png) as image:
                data = BytesIO()
                image.rotate(-rotation, expand=True).save(data, "PNG", compress_level=3)
                return dict(image=b64encode(data.getvalue()).decode("ascii"))
        return dict(image=b64encode(png.read_bytes()).decode("ascii"))


def plate_stat(image, name):
    if image.mode != "L":
        raise ProofError(f"Deska {name} má neočekávaný formát.")
    histogram = image.histogram()
    size = image.width * image.height
    pixels = size - histogram[255]
    peak = 255 - next(index for index, count in enumerate(histogram) if count)
    return dict(name=name, active=pixels > 0, coverage=100 * pixels / size, maximum=100 * peak / 255)


def maximum_process_ink(channels):
    """Maximum sum of CMYK plate tones at the same raster pixel, as a percent."""
    width, height = channels[0].size
    if any(image.mode != "L" or image.size != (width, height) for image in channels):
        raise ProofError("Tiskové desky nemají shodný rozměr nebo formát.")
    # The TIFF samples represent paper white as 255. Sum using integer
    # arithmetic in strips so the four-channel coverage never clips at 100%.
    full_white = 4 * 255
    minimum = full_white
    for top in range(0, height, 128):
        bounds = (0, top, width, min(height, top + 128))
        with ExitStack() as stack:
            c, m, y, k = (stack.enter_context(image.crop(bounds)) for image in channels)
            with ImageMath.lambda_eval(lambda args: args["c"] + args["m"] + args["y"] + args["k"],
                                       c=c, m=m, y=y, k=k) as combined:
                minimum = min(minimum, combined.getextrema()[0])
        if minimum == 0:
            break
    return 100 * (full_white - minimum) / 255


def tone_bands(image):
    """Lossless, independently readable bands of the original 8-bit plate."""
    low, high = image.getextrema()
    if low == high:
        return [b64encode(bytes((low,))).decode("ascii")]
    bands = []
    for top in range(0, image.height, TONE_BAND_ROWS):
        bounds = (0, top, image.width, min(image.height, top + TONE_BAND_ROWS))
        with image.crop(bounds) as band:
            low, high = band.getextrema()
            if low == high:
                data = bytes((low,))
            else:
                data = band.tobytes()
                compressed = zlib.compress(data, level=1)
                if len(compressed) < len(data):
                    data = compressed
        bands.append(b64encode(data).decode("ascii"))
    return bands


def plate_metrics(group, names):
    with ExitStack() as stack:
        process = {name: stack.enter_context(Image.open(group[name])) for name in PROCESS}
        width, height = process[PROCESS[0]].size
        bands = []
        plates = []
        for name in names:
            raster = nullcontext(process[name]) if name in process else Image.open(group[name])
            with raster as image:
                if image.size != (width, height):
                    raise ProofError("Tiskové desky nemají shodný rozměr nebo formát.")
                plates.append(plate_stat(image, name))
                bands.append(tone_bands(image))
        coverage = maximum_process_ink(tuple(process.values()))
        return plates, coverage, dict(width=width, height=height, bands=bands)


def proof_image(raw, profile):
    if profile:
        try:
            return ImageCms.profileToProfile(raw, BytesIO(profile), ImageCms.createProfile("sRGB"),
                                            renderingIntent=1, outputMode="RGB")
        except ImageCms.PyCMSError as exc:
            raise ProofError("Výstupní ICC nelze použít pro zobrazení na monitoru.") from exc
    return raw.convert("RGB")


@dataclass
class ProofSnapshot:
    profile: bytes | None
    spot_colors: dict
    rasters: dict
    overview: dict

    def open_raster(self, name):
        source = self.rasters[name]
        return Image.open(BytesIO(source) if isinstance(source, bytes) else source)


# Keep the current page and a visible neighboring page within a single budget.
# The reader process closes with the document, and nothing is retained on disk.
_proof_cache = OrderedDict()
PROOF_CACHE_LIMIT = 24 << 20
FULL_INK = 32760  # Ghostscript writes spot equivalents in its fixed-point frac units.


def composite_plates(snapshot, selected, size):
    empty = Image.new("L", size, 0)
    channels = [empty] * 4
    spot_ink = [None] * 4
    for name in selected:
        with snapshot.open_raster(name) as gray:
            if gray.size != size or gray.mode != "L":
                raise ProofError("Tiskové desky nemají shodný rozměr nebo formát.")
            coverage = ImageChops.invert(gray)
        if name in PROCESS:
            channels[PROCESS.index(name)] = coverage
            continue
        weights = snapshot.spot_colors.get(name)
        if weights is None:
            raise ProofError(f"Chybí náhledová barva přímé desky {name}.")
        intensity = coverage.convert("I")
        for index, weight in enumerate(weights):
            if not weight:
                continue
            total = spot_ink[index]
            spot_ink[index] = ImageMath.lambda_eval(
                lambda operands: operands["previous"] + operands["coverage"] * weight,
                previous=0 if total is None else total, coverage=intensity)
    for index, total in enumerate(spot_ink):
        if total is not None:
            extra = ImageMath.lambda_eval(lambda operands: operands["ink"] / FULL_INK, ink=total)
            channels[index] = ImageChops.add(channels[index], extra.convert("L"))
    return Image.merge("CMYK", channels)


def render_proof_selection(snapshot, selection, hidden, rotation, display="color"):
    names = [plate["name"] for plate in snapshot.overview["plates"]]
    enabled = ([name for name in names if name not in hidden] if selection is None
               else [name for name in names if name in selection])
    with snapshot.open_raster(None) as full:
        if display == "composite":
            image = proof_image(full, snapshot.profile)
        elif display == "gray":
            # Use actual separation rasters, not luminance of the ink color.
            # Multiple selected plates show the darkest selected tone.
            image = Image.new("L", full.size, 255)
            for name in enabled:
                with snapshot.open_raster(name) as gray:
                    if gray.size != full.size or gray.mode != "L":
                        raise ProofError("Tiskové desky nemají shodný rozměr nebo formát.")
                    image = ImageChops.darker(image, gray)
            image = image.convert("RGB")
        elif not enabled:
            image = Image.new("RGB", full.size, "white")
        elif len(enabled) == len(names):
            image = proof_image(full, snapshot.profile)
        else:
            image = proof_image(composite_plates(snapshot, enabled, full.size), snapshot.profile)
    if rotation:
        image = image.rotate(-rotation, expand=True)
    encoded = BytesIO()
    image.save(encoded, "PNG", compress_level=1)
    return {**snapshot.overview, "image": b64encode(encoded.getvalue()).decode("ascii")}


def page_proof(pdf, src, req, exe, gs, stage):
    page, rotation = page_options(pdf, req)
    selected = req.get("plates")
    display = req.get("proof_display", "color")
    if display not in ("composite", "gray", "color"):
        raise ProofError("Neplatný režim náhledu desek.")
    hidden = req.get("hide_plates", [])
    if not isinstance(hidden, list) or any(not isinstance(name, str) for name in hidden):
        raise ProofError("Výběr tiskových desek je neplatný.")
    if selected is not None and (not isinstance(selected, list) or any(not isinstance(name, str) for name in selected)):
        raise ProofError("Výběr tiskových desek je neplatný.")
    box, box_args = box_options(req)
    profile_key = req.get("proof_profile", "")
    file_status = src.stat()
    key = (src.resolve(), file_status.st_dev, file_status.st_ino, file_status.st_size,
           file_status.st_mtime_ns, exe, page, box, profile_key)
    if key in _proof_cache:
        _proof_cache.move_to_end(key)
        return render_proof_selection(_proof_cache[key][0], selected, hidden, rotation, display)
    with TemporaryDirectory(prefix="pdf-proof-") as name:
        folder = Path(name)
        source = render_source(pdf, src, folder, stage)
        profile, label, args = print_profile(exe, folder, pdf, profile_key)
        dpi = render_dpi(pdf, [page], 192, 1850, box)
        spot_colors = {}
        group = render(exe, folder, gs, source, [page], dpi, args+box_args, "plate", spot_colors)[0]
        names = sorted((name for name in group if name is not None), key=plate_order)
        plates, maximum_tac, tones = plate_metrics(group, names)
        overview = dict(pages=len(pdf.pages), dpi=dpi, plates=plates, maximum_tac=maximum_tac,
                        plate_tones=tones, output_intent=output_intent(pdf), simulation=label)
        for plate in overview["plates"]:
            weights = spot_colors.get(plate["name"])
            if weights is not None and len(weights) == 4:
                plate["preview_cmyk"] = list(weights)
        cost = (sum(path.stat().st_size for path in group.values()) + len(profile or b"")
                + sum(len(band) for plate in tones["bands"] for band in plate))
        if cost <= PROOF_CACHE_LIMIT:
            while len(_proof_cache) >= 2 or sum(entry[1] for entry in _proof_cache.values()) + cost > PROOF_CACHE_LIMIT:
                _proof_cache.popitem(last=False)
            group = {name: path.read_bytes() for name, path in group.items()}
        snapshot = ProofSnapshot(profile, spot_colors, group, overview)
        if cost <= PROOF_CACHE_LIMIT:
            _proof_cache[key] = snapshot, cost
        return render_proof_selection(snapshot, selected, hidden, rotation, display)


def scan_page_plates(group, measure_tac):
    with ExitStack() as stack:
        process = ({ink: stack.enter_context(Image.open(group[ink])) for ink in PROCESS}
                   if measure_tac else {})
        used = []
        for ink, path in group.items():
            if ink is None:
                continue
            raster = nullcontext(process[ink]) if ink in process else Image.open(path)
            with raster as image:
                if image.mode != "L":
                    raise ProofError(f"Deska {ink} má neočekávaný formát.")
                if image.getextrema()[0] < 255:
                    used.append(ink)
        total = maximum_process_ink(tuple(process.values())) if measure_tac else None
        return used, total


def scan_plates(pdf, src, req, exe, gs, stage):
    pages = sorted(req.get("order") or range(1, len(pdf.pages) + 1))
    limit = req.get("tac_limit")
    if limit is not None and (type(limit) not in (int, float) or not 0 <= limit <= 400):
        raise ProofError("Limit TAC musí být v rozsahu 0 až 400 %.")
    found = {}
    over_limit = []
    with TemporaryDirectory(prefix="pdf-plates-") as name:
        folder = Path(name)
        stage(pdf, src, folder / "nahled.pdf")
        _, label, args = print_profile(exe, folder, pdf, req.get("proof_profile", ""))
        box, box_args = box_options(req)
        args += box_args
        requested = req.get("proof_dpi", 150)
        lowest = requested
        for offset in range(0, len(pages), 4):
            batch = pages[offset:offset + 4]
            dpi = render_dpi(pdf, batch, requested, 2200, box)
            lowest = min(lowest, dpi)
            frames = render(exe, folder, gs, "nahled.pdf", batch, dpi, args, "scan")
            for number, group in zip(batch, frames):
                used, total = scan_page_plates(group, limit is not None)
                for ink in used:
                    found.setdefault(ink, []).append(number)
                if total is not None and total > limit:
                    over_limit.append(dict(page=number, maximum_tac=total))
                for path in group.values():
                    path.unlink()
        result = dict(pages=len(pages), dpi=lowest, simulation=label,
                      output_intent=output_intent(pdf),
                      used_plates=[dict(name=name, pages=found[name]) for name in sorted(found, key=plate_order)])
        if limit is not None:
            result["tac_check"] = dict(limit=limit, over_limit=over_limit)
        return result
