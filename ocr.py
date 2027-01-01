"""Recognize page images and keep only Ghostscript's invisible text."""

from contextlib import closing
from ctypes import c_int
from math import ceil, floor, isfinite
from pathlib import Path

import pikepdf
import pypdfium2 as pdfium

from proof import page_box, render_dpi


LANGUAGES = ("ces+eng", "ces", "eng")
BATCH_SIZE = 8


class OCRError(ValueError):
    pass


def checked_models(directory, language):
    path = Path(directory).resolve()
    if language not in LANGUAGES:
        raise OCRError("Vyberte podporovaný jazyk OCR.")
    if any(not (path / f"{code}.traineddata").is_file() for code in language.split("+")):
        raise OCRError("V aplikaci chybí jazyková data OCR. Použijte úplné sestavení PDF Blacksmith.")
    return path


def placement(original, layer):
    """Map the upright OCR output back to PDF user coordinates."""
    left, bottom, right, top = page_box(original, "cropbox")
    x, y, r, t = page_box(layer, "mediabox")
    width, height = r-x, t-y
    if min(width, height, right-left, top-bottom) <= 0:
        raise OCRError("Stránka OCR má neplatné rozměry.")
    rotation = int(original.obj.get("/Rotate", 0)) % 360
    if rotation == 90:
        a, b, c, d, e, f = 0, (top-bottom)/width, (left-right)/height, 0, right, bottom
    elif rotation == 180:
        a, b, c, d, e, f = (left-right)/width, 0, 0, (bottom-top)/height, right, top
    elif rotation == 270:
        a, b, c, d, e, f = 0, (bottom-top)/width, (right-left)/height, 0, left, top
    else:
        a, b, c, d, e, f = (right-left)/width, 0, 0, (top-bottom)/height, left, bottom
    return a, b, c, d, e-a*x-c*y, f-b*x-d*y


def map_bounds(bounds, matrix):
    left, bottom, right, top = bounds
    a, b, c, d, e, f = matrix
    x = [a*u+c*v+e for u in (left, right) for v in (bottom, top)]
    y = [b*u+d*v+f for u in (left, right) for v in (bottom, top)]
    return min(x), min(y), max(x), max(y)


def existing_text(page):
    with closing(page.get_textpage()) as text:
        return [text.get_rect(index) for index in range(text.count_rects())]


def already_searchable(bounds, existing, along_y):
    left, bottom, right, top = bounds
    if along_y:
        left, bottom, right, top = bottom, left, top, right
    covered = []
    for a, b, c, d in existing:
        if along_y:
            a, b, c, d = b, a, d, c
        start, end = max(a, left), min(c, right)
        if start < end and min(top, d)-max(bottom, b) >= 0.5*min(top-bottom, d-b):
            covered.append((start, end))
    overlap, edge = 0, left
    for start, end in sorted(covered):
        if end > edge:
            overlap += end - max(start, edge)
            edge = end
    return overlap >= 0.55*(right-left)


def in_region(bounds, polygon):
    if not polygon:
        return True
    x, y = (bounds[0]+bounds[2])/2, (bounds[1]+bounds[3])/2
    inside = False
    for (a, b), (c, d) in zip(polygon, polygon[1:] + polygon[:1]):
        if (b > y) != (d > y) and x < a + (y-b)*(c-a)/(d-b):
            inside = not inside
    return inside


def invisible_words(layer, matrix, existing, region=None, *, index=None):
    """Extract pdfocr8 words for a search index or invisible text stream."""
    instructions = []
    font, size, stretch, origin = None, 0, 100, None
    words = 0
    for args, operator in pikepdf.parse_content_stream(layer):
        name = str(operator)
        if name == "Tf":
            font, size = args[0], float(args[1])
        elif name == "Tz":
            stretch = float(args[0])
        elif name == "Tm":
            if tuple(args[:4]) != (1, 0, 0, 1):
                raise OCRError("Rozpoznaný text má nepodporovanou orientaci.")
            origin = float(args[4]), float(args[5])
        elif name == "TJ":
            # Ghostscript emits one UTF-16BE string per word, in GlyphLessFont
            # with a default glyph width of 500 units.
            if (font is None or origin is None or size <= 0 or stretch <= 0 or
                    len(args) != 1 or len(args[0]) != 1 or not isinstance(args[0][0], pikepdf.String)):
                raise OCRError("Ghostscript vrátil nepodporovanou textovou vrstvu OCR.")
            source_font = layer.resources.Font[font]
            if source_font.BaseFont != pikepdf.Name.GlyphLessFont or source_font.DescendantFonts[0].DW != 500:
                raise OCRError("Ghostscript vrátil nepodporované písmo OCR.")
            glyphs = len(bytes(args[0][0])) / 2
            if not glyphs:
                continue
            x, y = origin
            word = (x, y, x + glyphs*size*stretch/200, y + size)
            bounds = map_bounds(word, matrix)
            if in_region(bounds, region) and not already_searchable(bounds, existing, matrix[0] == 0):
                if index is not None:
                    try:
                        text = bytes(args[0][0]).decode("utf-16-be").strip()
                    except UnicodeDecodeError as exc:
                        raise OCRError("Ghostscript vrátil neplatné kódování textu OCR.") from exc
                    if text:
                        index.append({"text": text, "rects": [list(bounds)]})
                        words += 1
                    continue
                instructions.extend((([font, size], pikepdf.Operator("Tf")),
                                     ([stretch], pikepdf.Operator("Tz")),
                                     ([1, 0, 0, 1, x, y], pikepdf.Operator("Tm")),
                                     (args, operator)))
                words += 1
        elif name == "Tj":
            raise OCRError("Ghostscript vrátil nepodporovanou textovou vrstvu OCR.")
    return instructions, words


def _cells(rect):
    left, bottom, right, top = (floor(x / 48) for x in rect)
    if (right-left+1)*(top-bottom+1) <= 256:
        for i in range(left, right+1):
            for j in range(bottom, top+1):
                yield i, j


def vector_candidates(page, hits, vertical=False):
    """Hint at outlined glyphs. IDs refer only to this page's current object tree."""
    if not hits:
        return
    grid, matches, uncertain = {}, [[] for _ in hits], set()
    for i, hit in enumerate(hits):
        for cell in _cells(hit["rects"][0]):
            grid.setdefault(cell, set()).add(i)
    raw = pdfium.raw
    # PDFium reports child bounds relative to their containing Form XObject.
    parents = [("", pdfium.PdfMatrix())]
    counters = [0]
    try:
        for obj in page.get_objects(max_depth=12):
            level = obj.level
            prefix, matrix = parents[level]
            key = prefix + str(counters[level])
            counters[level] += 1
            if obj.type == raw.FPDF_PAGEOBJ_FORM:
                parents[level+1:] = [(key+"/", obj.get_matrix().multiply(matrix))]
                counters[level+1:] = [0]
                continue
            if obj.type != raw.FPDF_PAGEOBJ_PATH:
                continue
            fill, stroke = c_int(), c_int()
            if not raw.FPDFPath_GetDrawMode(obj, fill, stroke) or not fill.value:
                continue
            box = matrix.on_rect(*obj.get_bounds())
            if not all(map(isfinite, box)):
                continue
            a, b, c, d = box
            w, h = c-a, d-b
            if min(w, h) <= 0 or max(w, h) > 16*min(w, h):
                continue
            neighbors = set()
            for cell in _cells(box):
                neighbors.update(grid.get(cell, ()))
            owners = []
            for i in neighbors:
                l, bot, r, t = hits[i]["rects"][0]
                overlap = max(0, min(c, r)-max(a, l))*max(0, min(d, t)-max(b, bot))
                height, glyph = (r-l, w) if vertical else (t-bot, h)
                if overlap < 0.3*w*h or not 0.28*height <= glyph <= 1.4*height:
                    continue
                owners.append(i)
                matches[i].append((key, list(box)))
                if level or stroke.value or overlap < 0.85*w*h or glyph < 0.5*height:
                    uncertain.add(i)
            if len(owners) > 1:
                uncertain.update(owners)
    except pdfium.PdfiumError:
        # Optional hints must not prevent ordinary OCR on malformed page objects.
        return

    for i, items in enumerate(matches):
        if not items:
            continue
        hit = hits[i]
        axis = int(vertical)
        bounds = hit["rects"][0]
        spans = sorted((rect[axis], rect[axis+2]) for _, rect in items)
        length = bounds[axis+2]-bounds[axis]
        likely = (i not in uncertain and len(items) == len(hit["text"]) >= 2
                  and sum(end-start for start, end in spans) >= 0.6*length
                  and all(end <= start+0.02*length for (_, end), (start, _) in zip(spans, spans[1:])))
        hit.update(vector_state="likely" if likely else "review",
                   vector_ids=[key for key, _ in items], vector_rects=[rect for _, rect in items])


def _valid_rect(box):
    return (isinstance(box, list) and len(box) == 4
            and all(type(v) in (float, int) and -1e7 < v < 1e7 for v in box)
            and box[0] < box[2] and box[1] < box[3])


def _overlap(a, b):
    return max(a[0], b[0]) < min(a[2], b[2]) and max(a[1], b[1]) < min(a[3], b[3])


def _verify_selection(page, request):
    ids, boxes = request.get("ids"), request.get("rects")
    word, text = request.get("rect"), request.get("text")
    manual = request.get("manual", False)
    if (not _valid_rect(word) or not isinstance(text, str) or not text.strip()
            or not isinstance(manual, bool) or not isinstance(ids, list)
            or not isinstance(boxes, list) or not 1 <= len(ids) == len(boxes) <= 128
            or not all(isinstance(key, str) for key in ids) or len(set(ids)) != len(ids)
            or not all(map(_valid_rect, boxes))):
        raise OCRError("Vyberte platné křivky jednoho výrazu.")
    if any("/" in key for key in ids):
        raise OCRError("Křivka je součástí formuláře, který může být sdílený.")
    hit = dict(text=text, rects=[word])
    vector_candidates(page, [hit], vertical=page.get_rotation() in (90, 270))
    candidates = dict(zip(hit.get("vector_ids", []), hit.get("vector_rects", [])))
    if manual:
        candidates.update(_nearby_paths(page, word))
    for key, box in zip(ids, boxes):
        if key not in candidates or any(abs(a-b) > 0.001 for a, b in zip(box, candidates[key])):
            raise OCRError("Křivky neodpovídají nálezu. Vyhledejte výraz znovu.")
    if not manual and (hit.get("vector_state") != "likely" or set(ids) != set(candidates)):
        raise OCRError("Přiřazení křivek není jednoznačné. Upřesněte výběr ručně.")

    selected = {key: candidates[key] for key in ids}
    objects = {}
    for i, obj in enumerate(page.get_objects(max_depth=1)):
        key = str(i)
        bounds = obj.get_bounds()
        if not all(map(isfinite, bounds)):
            raise OCRError("Rozměry objektu nelze ověřit.")
        if any(other != key and _overlap(bounds, box) for other, box in selected.items()):
            raise OCRError("Vybrané křivky se překrývají s jiným objektem.")
        if key in selected:
            objects[key] = obj
    if len(objects) != len(ids):
        raise OCRError("Vybrané křivky nelze samostatně skrýt.")
    return [(objects[key], selected[key]) for key in ids]


def _changed_runs(image, x, y):
    """Merge contiguous rows with identical runs of nonzero pixels."""
    import re
    from PIL import ImageChops

    red, green, blue = image.split()
    mask = ImageChops.lighter(ImageChops.lighter(red, green), blue).tobytes()
    previous = {}
    for row in range(image.height):
        start = row*image.width
        current = {}
        for match in re.finditer(rb"[^\x00]+", mask[start:start+image.width]):
            span = match.span()
            run = previous.get(span)
            if run is None:
                run = [x+span[0], y+row, x+span[1], y+row+1]
                yield run
            else:
                run[3] += 1
            current[span] = run
        previous = current


def _verify_pixels(page, word, selection):
    """Compare two complete page renders. Only disjoint raster areas are attributable."""
    from PIL import ImageChops

    left, bottom, right, top = page.get_bbox()
    width, height = right-left, top-bottom
    if not (0 < width <= 12000 and 0 < height <= 12000):
        raise OCRError("Rozměry stránky nelze ověřit.")
    scale = min(4, 8000/max(width, height), (10000000/(width*height))**0.5)
    if scale < 1:
        raise OCRError("Stránka je pro přesné porovnání příliš velká.")

    def render():
        with closing(page.render(scale=scale, rotation=(-page.get_rotation()) % 360)) as bitmap:
            return bitmap.to_pil().convert("RGB")

    before = render()
    sx, sy = before.width/width, before.height/height

    def pixels(box):
        l, b, r, t = box
        return floor((l-left)*sx), floor((top-t)*sy), ceil((r-left)*sx), ceil((top-b)*sy)

    regions = []
    for obj, box in selection:
        area = pixels(box)
        if area[0] < 0 or area[1] < 0 or area[2] > before.width or area[3] > before.height:
            raise OCRError("Křivka přesahuje viditelnou část stránky.")
        if any(_overlap(area, other) for other in regions):
            raise OCRError("Křivky jsou příliš blízko pro samostatné ověření.")
        regions.append(area)
        if not pdfium.raw.FPDFPageObj_SetIsActive(obj, False):
            raise OCRError("Křivku nelze samostatně skrýt.")
    diff = ImageChops.difference(before, render())
    l, y, r, z = pixels(word)
    changes = []
    for region in regions:
        local = diff.crop(region).getbbox()
        if not local:
            raise OCRError("Skrytí křivky nemá žádný viditelný účinek.")
        a, b, c, d = (v+region[i % 2] for i, v in enumerate(local))
        if a < l or b < y or c > r or d > z:
            raise OCRError("Změna přesahuje oblast rozpoznaného výrazu.")
        for run in _changed_runs(diff.crop((a, b, c, d)), a, b):
            if len(changes) >= 8192:
                raise OCRError("Změna je příliš složitá. Vyberte méně křivek.")
            changes.append(run)
        diff.paste((0, 0, 0), region)
    if diff.getbbox():
        raise OCRError("Skrytím křivek se mění i okolní obsah stránky.")
    return [[left+a/sx, top-d/sy, left+c/sx, top-b/sy] for a, b, c, d in changes]


def crop_preview(source, number, rect):
    """Render just the requested region in intrinsic reading orientation."""
    if not _valid_rect(rect):
        raise OCRError("Vyberte platnou oblast nálezu OCR.")
    with source.open("rb") as stream, pdfium.PdfDocument(stream) as document:
        with closing(document[number-1]) as page:
            detail = _render_detail(document, page, rect, 0.3)
            context = _render_detail(document, page, rect, 6)
            paths = _nearby_paths(page, rect)
            context.update(vector_ids=list(paths), vector_rects=list(paths.values()))
            detail["context"] = context
            return detail


def _nearby_paths(page, word):
    """Offer independent paths fully inside the zoomed-out context, including marks and logos."""
    left, bottom, right, top = page.get_bbox()
    l, b, r, t = word
    pad = 6 * (r-l if page.get_rotation() % 180 else t-b)
    result = {}
    for i, obj in enumerate(page.get_objects(max_depth=1)):
        if obj.type != pdfium.raw.FPDF_PAGEOBJ_PATH:
            continue
        a, y, c, z = obj.get_bounds()
        if (max(left, l-pad) <= a < c <= min(right, r+pad)
                and max(bottom, b-pad) <= y < z <= min(top, t+pad)):
            result[str(i)] = [a, y, c, z]
            if len(result) == 1024:
                break
    return result


def _render_detail(document, page, rect, padding):
    from base64 import b64encode
    from ctypes import c_double
    from reader_render import paint_screen

    left, bottom, right, top = page.get_bbox()
    rotation = page.get_rotation()
    width, height = page.get_size()
    l, b, r, t = rect
    margin = padding * (r-l if rotation % 180 else t-b)
    if not _overlap(rect, (left, bottom, right, top)):
        raise OCRError("Nález OCR je mimo viditelnou část stránky.")
    l, b = max(left, l-margin), max(bottom, b-margin)
    r, t = min(right, r+margin), min(top, t+margin)
    w, h = (t-b, r-l) if rotation % 180 else (r-l, t-b)
    scale = min(1198/w, 598/h)
    if not 0 < max(width, height)*scale < (1 << 23):
        raise OCRError("Oblast OCR nelze přesně zvětšit.")
    size = max(1, round(width*scale)), max(1, round(height*scale))

    def project(x, y, inverse=False):
        kind = c_double if inverse else c_int
        convert = pdfium.raw.FPDF_DeviceToPage if inverse else pdfium.raw.FPDF_PageToDevice
        u, v = kind(), kind()
        if not convert(page, 0, 0, *size, 0, x, y, u, v):
            raise OCRError("Nelze určit polohu nálezu OCR.")
        return u.value, v.value

    x1, y1 = project(l, b)
    x2, y2 = project(r, t)
    x, y = max(0, min(x1, x2)), max(0, min(y1, y2))
    w, h = min(size[0], max(x1, x2))-x, min(size[1], max(y1, y2))-y
    if not (1 <= w <= 1200 and 1 <= h <= 600):
        raise OCRError("Výřez OCR nelze zobrazit.")
    a, b = project(x, y, True)
    c, d = project(x+w, y+h, True)
    actual = [min(a, c), min(b, d), max(a, c), max(b, d)]
    data = bytearray(paint_screen(pdfium, document, page, (x, y, w, h), size, 0))
    data[3::4] = b"\xff" * (w*h)  # Screen renderer provides opaque BGRx.
    return dict(width=w, height=h, rotation=rotation, rect=actual,
                pixels=b64encode(data).decode("ascii"))


def verify_vectors(source, number, request):
    """Discard all temporary PDFium object state when leaving the document."""
    try:
        if not isinstance(request, dict):
            raise OCRError("Chybí výběr křivek.")
        with source.open("rb") as stream, pdfium.PdfDocument(stream) as document:
            with closing(document[number-1]) as page:
                selection = _verify_selection(page, request)
                word = request["rect"]
                if request.get("manual"):
                    # Explicitly selected adjacent graphics may lie outside the word.
                    # Never relax the test for an object crossing the OCR boundary.
                    for _, box in selection:
                        if not _overlap(request["rect"], box):
                            word = [min(word[0], box[0]), min(word[1], box[1]),
                                    max(word[2], box[2]), max(word[3], box[3])]
                changes = _verify_pixels(page, word, selection)
    except OCRError as exc:
        return dict(ok=False, message=str(exc), changes=[])
    except (pdfium.PdfiumError, ValueError, OverflowError):
        return dict(ok=False, message="Vykreslení křivek nelze bezpečně porovnat.", changes=[])
    return dict(ok=True, message="Vykreslení se změnilo pouze v oblasti vybraných křivek.", changes=changes)


def append_text(pdf, page, layer_pdf, layer, existing, region=None):
    matrix = placement(page, layer)
    instructions, words = invisible_words(layer, matrix, existing, region)
    if not words:
        return 0
    data = b"BT\n3 Tr\n" + pikepdf.unparse_content_stream(instructions) + b"\nET\n"
    fonts = pdf.copy_foreign(layer_pdf.make_indirect(layer.resources.Font))
    form = pdf.make_stream(data, Type=pikepdf.Name.XObject, Subtype=pikepdf.Name.Form,
                           BBox=pikepdf.Array(layer.mediabox), Resources=pikepdf.Dictionary(Font=fonts))
    resources = pikepdf.Dictionary(page.resources)
    resources.XObject = pikepdf.Dictionary(resources.get("/XObject", pikepdf.Dictionary()))
    page.obj.Resources = resources
    name = page.add_resource(form, pikepdf.Name.XObject, prefix="OCR")
    transform = " ".join(f"{value:.10f}" for value in matrix)
    page.contents_add(b"q\n", prepend=True)
    page.contents_add(f"\nQ\nq\n{transform} cm\n{name} Do\nQ\n".encode("ascii"))
    return words


def recognize(pdf, source, pages, folder, exe, gs, stage, language, model_dir, region=None, *, index=None):
    if index is not None and len(pages) != 1:
        raise OCRError("Vyberte jednu stranu pro vyhledávání OCR.")
    if region is not None and (len(pages) != 1 or not isinstance(region, list) or not 3 <= len(region) <= 64
            or any(not isinstance(pair, list) or len(pair) != 2
                   or any(type(value) not in (int, float) or not (-1e7 < value < 1e7) for value in pair) for pair in region)):
        raise OCRError("Oblast OCR musí být uvnitř jedné stránky.")
    models = checked_models(model_dir, language)
    staged = folder / "source.pdf"
    stage(pdf, source, staged)
    output = folder / "layer.pdf"
    updated, words = 0, 0
    with staged.open("rb") as stream, pdfium.PdfDocument(stream) as document:
        for offset in range(0, len(pages), BATCH_SIZE):
            batch = pages[offset:offset+BATCH_SIZE]
            dpi = render_dpi(pdf, batch, 300, 6000, "cropbox")
            gs(exe, folder, ["-q", "-sDEVICE=pdfocr8", f"-r{dpi}", "-dUseCropBox", "-dPrinted=false",
                             "-dShowAnnots=false", f"-sOCRLanguage={language}",
                             "-sPageList=" + ",".join(map(str, batch)),
                             f"-sOutputFile={output.name}", "-f", staged.name],
               extra_env={"TESSDATA_PREFIX": str(models), "OMP_THREAD_LIMIT": "2"})
            with pikepdf.Pdf.open(output) as layer_pdf:
                if len(layer_pdf.pages) != len(batch):
                    raise OCRError("Ghostscript nevrátil textovou vrstvu pro všechny vybrané strany.")
                for number, layer in zip(batch, layer_pdf.pages):
                    original = pdf.pages[number-1]
                    with closing(document[number-1]) as page:
                        existing = existing_text(page)
                        if index is None:
                            added = append_text(pdf, original, layer_pdf, layer, existing, region)
                        else:
                            matrix = placement(original, layer)
                            _, added = invisible_words(layer, matrix, existing, region, index=index)
                            vector_candidates(page, index, vertical=matrix[0] == 0)
                    updated += bool(added)
                    words += added
            output.unlink()
    return updated, words


def _ocr_bitmap(document, index, page, native, operators, box, black):
    """Replace source samples on an independently placed, unmasked scan."""
    from PIL import Image, ImageStat

    images = [obj for obj in native.get_objects(max_depth=1)
              if obj.type == pdfium.raw.FPDF_PAGEOBJ_IMAGE]
    uses = [args[0] for args, op in operators if str(op) == "Do"
            and page.resources.XObject[args[0]].get("/Subtype") == pikepdf.Name.Image]
    if len(images) != 1 or len(uses) != 1:
        raise OCRError("Výběr vyžaduje samostatný obrázek.")
    image = page.resources.XObject[uses[0]]
    if any(key in image for key in ("/Mask", "/SMask", "/Decode", "/ImageMask", "/Alternates")):
        raise OCRError("Obrázek obsahuje masku nebo vlastní převod barev.")
    for i, other in enumerate(document.pages):
        if i != index and any(obj.objgen == image.objgen for _, obj in
                              other.resources.get("/XObject", pikepdf.Dictionary()).items()):
            raise OCRError("Obrázek je sdílený s další stránkou.")
    obj = images[0]
    a, b, c, d, x, y = obj.get_matrix().get()
    l, bot, r, top = box
    if (b or c or a <= 0 or d <= 0 or not (x <= l < r <= x+a and y <= bot < top <= y+d)
            or any(o.type != pdfium.raw.FPDF_PAGEOBJ_IMAGE and _overlap(o.get_bounds(), box)
                   for o in native.get_objects(max_depth=1))):
        raise OCRError("Obrázek je otočený nebo se výběr překrývá s jiným objektem.")
    w, h = int(image.Width), int(image.Height)
    mode = {"/DeviceRGB": "RGB", "/DeviceGray": "L"}.get(str(image.ColorSpace))
    if not mode or image.BitsPerComponent != 8 or not 0 < w*h <= 40000000:
        raise OCRError("Nepodporovaný formát obrázku.")
    try:
        pixels = Image.frombytes(mode, (w, h), image.read_bytes())
    except pikepdf.PdfError:
        pixels = pikepdf.PdfImage(image).as_pil_image().convert(mode)
    u, v = floor((l-x)*w/a), floor((y+d-top)*h/d)
    s, t = ceil((r-x)*w/a), ceil((y+d-bot)*h/d)
    if not 0 <= u < s <= w or not 0 <= v < t <= h:
        raise OCRError("Výběr přesahuje obrázek.")
    fill = 0
    if not black:
        if min(u, v, w-s, h-t) < 2:
            raise OCRError("Kolem výběru chybí vzorek pozadí.")
        ring = pixels.crop((u-2, v-2, s+2, t+2))
        mask = Image.new("L", ring.size, 255)
        mask.paste(0, (2, 2, ring.width-2, ring.height-2))
        stats = ImageStat.Stat(ring, mask)
        if max(stats.stddev) > 5 or min(stats.mean) < 90:
            raise OCRError("Pozadí obrázku není dostatečně světlé a jednolité.")
        fill = tuple(stats.median) if mode == "RGB" else stats.median[0]
    pixels.paste(fill, (u, v, s, t))
    replacement = document.make_stream(pixels.tobytes(), Type=pikepdf.Name.XObject,
        Subtype=pikepdf.Name.Image, Width=w, Height=h, BitsPerComponent=8, ColorSpace=image.ColorSpace)
    if "/Interpolate" in image:
        replacement.Interpolate = image.Interpolate
    resources = pikepdf.Dictionary(page.resources)
    resources.XObject = pikepdf.Dictionary(resources.XObject)
    resources.XObject[uses[0]] = replacement
    page.obj.Resources = resources


def _ocr_remove_paths(page, native, operators, ids):
    """Only remove complete, independent path builders and their paint operator."""
    paths = [str(i) for i, obj in enumerate(native.get_objects(max_depth=1))
             if obj.type == pdfium.raw.FPDF_PAGEOBJ_PATH]
    paints = [i for i, (_, op) in enumerate(operators) if str(op) in
              ("S", "s", "f", "F", "f*", "B", "B*", "b", "b*")]
    if len(paths) != len(paints) or not ids.issubset(paths):
        raise OCRError("Křivky nelze jednoznačně přiřadit obsahu stránky.")
    for key, end in reversed(list(zip(paths, paints))):
        if key not in ids:
            continue
        start = end
        while start and str(operators[start-1][1]) in ("m", "l", "h", "c", "v", "y", "re"):
            start -= 1
        if start == end or str(operators[start][1]) not in ("m", "re"):
            raise OCRError("Křivka není samostatná.")
        operators[start:end+1] = [None]*(end-start+1)
    return pikepdf.unparse_content_stream([op for op in operators if op is not None])


def _ocr_live_text(document, page, box, value):
    from io import BytesIO
    from text_edit import encoded_runs
    if not isinstance(value, str) or not 0 < len(value.strip()) <= 256 or not value.isprintable():
        raise OCRError("Zadejte náhradní text na jeden řádek.")
    data, _ = encoded_runs([value.strip()], {"family": 0, "size": 20},
                           Path(__file__).resolve().parent / "text-fonts")
    with pdfium.PdfDocument(data) as template, closing(template[0]) as source:
        a, b, c, d = next(source.get_objects()).get_bounds()
    l, bot, r, top = box
    if c <= a or d <= b:
        raise OCRError("Rozměry náhradního textu nelze určit.")
    scale = min((r-l)/(c-a), (top-bot)/(d-b))*0.96
    if scale*20 < 1:
        raise OCRError("Náhradní text je pro výběr příliš dlouhý.")
    with pikepdf.Pdf.open(BytesIO(data)) as encoded:
        source = encoded.pages[0]
        resources = pikepdf.Dictionary(page.resources)
        resources.Font = pikepdf.Dictionary(resources.get("/Font", pikepdf.Dictionary()))
        page.obj.Resources = resources
        font = next(iter(source.resources.Font.items()))[1]
        name = page.add_resource(document.copy_foreign(encoded.make_indirect(font)), pikepdf.Name.Font)
        show = next(op for op in pikepdf.parse_content_stream(source) if str(op.operator) in ("Tj", "TJ"))
        tx, ty = l+0.02*(r-l)-scale*a, (bot+top-scale*(b+d))/2
        return (f"q 0 g BT {name} 20 Tf 0 Tc 0 Tw 100 Tz 0 Ts 0 Tr "
                f"{scale:.8f} 0 0 {scale:.8f} {tx:.6f} {ty:.6f} Tm ").encode("ascii") + \
               pikepdf.unparse_content_stream([show]) + b" ET Q\n"


def _reindex_paths(before, after, jobs):
    """Native edits can remove text objects. Original paths retain their order.
    Native blackout markers are appended after all original paints.
    """
    def paths(page):
        return [(str(i), tuple(obj.get_bounds())) for i, obj in enumerate(page.get_objects(max_depth=1))
                if obj.type == pdfium.raw.FPDF_PAGEOBJ_PATH]

    old, new = paths(before), paths(after)
    if len(new) < len(old) or any(a[1] != b[1] for a, b in zip(old, new)):
        raise OCRError("Po úpravě textu se změnila geometrie křivek.")
    keys = {a[0]: b[0] for a, b in zip(old, new)}
    result = []
    for item in jobs:
        if item.get("draft") is None:
            _verify_selection(before, item)
            item = dict(item, ids=[keys[key] for key in item["ids"]])
        result.append(item)
    return result


def _ocr_batch(document, data, items, pending, prior):
    from text_block import _project_bands, _redaction_pixels

    if not isinstance(items, list) or not 1 <= len(items) <= 128:
        raise OCRError("Vyberte jeden až 128 nálezů OCR.")
    grouped = {}
    for item in items:
        number = item["source"]
        if type(number) is not int or not 1 <= number <= len(document.pages) or not _valid_rect(item["rect"]):
            raise OCRError("Neplatná strana nebo nález OCR.")
        grouped.setdefault(number, []).append(item)
    regions = {}
    with pdfium.PdfDocument(data) as original:
        for n, jobs in grouped.items():
            page = document.pages[n-1]
            if page.obj.get("/Annots") or int(page.obj.get("/Rotate", 0)) % 360:
                raise OCRError("Úprava OCR vyžaduje neotočenou stránku bez anotací.")
            operators = list(pikepdf.parse_content_stream(page))
            ids, masks, overlays = set(), [], []
            with closing(original[n-1]) as native:
                if prior is not None and any(item.get("draft") is None for item in jobs):
                    with closing(prior[n-1]) as before:
                        jobs = _reindex_paths(before, native, jobs)
                for item in jobs:
                    black = item.get("black", False)
                    if type(black) is not bool:
                        raise OCRError("Neplatný způsob náhrady OCR.")
                    draft = item.get("draft")
                    if draft is not None:
                        if not _valid_rect(draft) or not _overlap(draft, item["rect"]):
                            raise OCRError("Vyberte část obrázku přes rozpoznaný výraz.")
                        _ocr_bitmap(document, n-1, page, native, operators, draft, black)
                        boxes = [draft]
                    else:
                        selection = _verify_selection(native, item)
                        boxes = [box for _, box in selection]
                        scope = list(item["rect"])
                        if item.get("manual"):
                            for box in boxes:
                                if not _overlap(item["rect"], box):
                                    scope = [min(scope[0], box[0]), min(scope[1], box[1]),
                                             max(scope[2], box[2]), max(scope[3], box[3])]
                        _verify_pixels(native, scope, selection)
                        ids.update(item["ids"])
                    l, b, r, t = min(x[0] for x in boxes), min(x[1] for x in boxes), max(x[2] for x in boxes), max(x[3] for x in boxes)
                    box = [l, b, r, t]
                    if any(_overlap(box, previous) for previous in masks):
                        raise OCRError("Výběry OCR se překrývají.")
                    masks.append(box)
                    if not draft:
                        for i, obj in enumerate(native.get_objects(max_depth=1)):
                            if str(i) not in item["ids"] and _overlap(obj.get_bounds(), box):
                                raise OCRError("V oblasti výběru je další obsah.")
                    if not black:
                        overlays.append(_ocr_live_text(document, page, box, item.get("value")))
                    elif not draft:
                        overlays.append(f"q 0 g {l:.6f} {b:.6f} {r-l:.6f} {t-b:.6f} re f Q\n".encode())
                if ids:
                    content = _ocr_remove_paths(page, native, operators, ids)
                    page.Contents = document.make_stream(content)
                if overlays:
                    page.contents_add(b"q\n", prepend=True)
                    page.contents_add(b"\nn Q\n"+b"".join(overlays))
                regions[n] = masks
        document.save(pending)
        with pdfium.PdfDocument(pending) as updated:
            for n, masks in regions.items():
                with closing(original[n-1]) as before, closing(updated[n-1]) as after:
                    w, h = before.get_size()
                    if not 0 < w*h < 6000000:
                        raise OCRError("Stránka je pro kontrolu příliš velká.")
                    size, boxes = _project_bands(before, masks, 0, w, h, min(3, (9000000/(w*h))**0.5))
                    # Suppressing paths in the disposable document only changes pixels inside masks.
                    if _redaction_pixels(original, before, size, 0, boxes) != _redaction_pixels(updated, after, size, 0, boxes):
                        raise OCRError("Úprava OCR mění i okolní obsah stránky.")
                    with closing(after.get_textpage()) as layer:
                        text = layer.get_text_bounded()
                        if any(not item.get("black") and item["value"].strip() not in text for item in grouped[n]):
                            raise OCRError("Náhradní text nelze přečíst.")
    return sorted(grouped)


def apply_ocr_items(document, data, items, pending, *, before_text=None):
    """Write only to the engine's unpublished transaction target."""
    try:
        if before_text is not None:
            with pdfium.PdfDocument(before_text) as prior:
                return _ocr_batch(document, data, items, pending, prior)
        return _ocr_batch(document, data, items, pending, None)
    except OCRError:
        raise
    except Exception as exc:
        raise OCRError("Nález OCR nelze v tomto PDF bezpečně upravit.") from exc
