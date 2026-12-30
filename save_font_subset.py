"""Write only to a private pending file. The caller publishes after verification."""
from collections import Counter
from hashlib import file_digest, sha256
from io import BytesIO
import json
from math import isfinite
import secrets

from fontTools import subset
import pikepdf as pdf
from pypdfium2 import PdfDocument

from document_fonts import read_faces, replace_catalog
from save_font_plan import Blocked, bind_plan, collect, load_face, outline, plan, require


def digest(path):
    with path.open("rb") as stream:
        return file_digest(stream, "sha256").hexdigest()


def prompt(source, output, report, destination):
    """One challenge per process. Never accept a saved flag in a job or PDF."""
    ticket = secrets.token_hex(24)
    issues = [dict(name=e["name"], reasons=e["reasons"], pages=e.get("pages", []), unused=e.get("unused", False))
              for e in report["entries"] if e["status"] == "confirm"]
    message = dict(status="font_confirmation", ticket=ticket, plan_id=report["plan_id"],
                   output=str(destination), issues=issues)
    output.write(json.dumps(message).encode("ascii") + b"\n")
    output.flush()
    reply = source.readline(4097)
    if len(reply) > 4096 or not reply.endswith(b"\n"):
        return False
    try:
        answer = json.loads(reply)
    except (ValueError, UnicodeError):
        return False
    return (isinstance(answer, dict) and answer.get("ticket") == ticket
            and answer.get("plan_id") == report["plan_id"] and answer.get("confirm") is True)


def reduced(data, glyphs):
    tt, before, _ = load_face(data)
    opts = subset.Options()
    opts.retain_gids = True
    opts.notdef_outline = True
    opts.name_IDs = ["*"]
    opts.name_languages = ["*"]
    opts.name_legacy = True
    opts.recalc_timestamp = False
    worker = subset.Subsetter(options=opts)
    worker.populate(gids=glyphs)
    worker.subset(tt)
    output = BytesIO()
    tt.save(output)
    result = output.getvalue()
    saved, after, _ = load_face(result)
    require((before["version"], before["flags"]) == (after["version"], after["flags"]), "rights")
    original, _, _ = load_face(data)
    left, right = original.getGlyphSet(), saved.getGlyphSet()
    for gid in glyphs:
        a, b = original.getGlyphName(gid), saved.getGlyphName(gid)
        require(original["hmtx"][a] == saved["hmtx"][b], "metrics")
        require(outline(left, a) == outline(right, b), "outline")
    return result


def complete_program(path, identity):
    # Reopen only the local file selected by the fresh plan, never a request path.
    with path.open("rb") as stream:
        data = stream.read((64 << 20) + 1)
    index = identity["index"]
    tt, info, current = load_face(data, index)
    require(current == identity, "source_changed")
    if index < 0:
        require(not data.startswith(b"ttcf"), "collection")
        return data
    # A TTC is a container, not a standalone PDF FontFile2. Extract one face
    # without changing its glyph order or copying other family members.
    tt.recalcTimestamp = False
    buffer = BytesIO()
    tt.save(buffer)
    program = buffer.getvalue()
    saved, meta, _ = load_face(program)
    require(not program.startswith(b"ttcf") and meta == info and
            saved.getBestCmap() == tt.getBestCmap() and
            saved.getGlyphOrder() == tt.getGlyphOrder(), "collection")
    return program


def mapping_key(entry, field):
    return tuple((item["code"], item["unicode"], item["width"], item[field])
                 for item in entry["mapping"])


def rewrite(document, report, sources):
    resources, warnings = collect(document)
    used = [e for e in report["entries"] if not e.get("unused")]
    skipped = [e for e in report.get("skipped", []) if not e.get("unused")]
    require(not warnings and len(resources) == len(used) + len(skipped), "resources")
    expected = Counter()
    streams = {}

    def complete_stream(identity):
        key = identity["sha256"], identity["index"]
        if key not in streams:
            program = complete_program(sources[key], identity)
            stream = document.make_stream(program)
            stream.Length1 = len(program)
            streams[key] = (stream, sha256(program).hexdigest())
        return streams[key]

    for entry in used:
        full = entry.get("mode", report["scope"]) in ("full", "family")
        row, font, codes = resources[entry["resource"]]
        require(row["name"] and row["name"] == entry["name"] and
                list(font.objgen) == entry["objgen"] and
                codes == {item["code"] for item in entry["mapping"]}, "mapping")
        cid = font.Subtype == pdf.Name.Type0
        # Clone the descriptor and program so unused fonts sharing them stay intact.
        face = pdf.Dictionary(font.DescendantFonts[0]) if cid else font
        descriptor = pdf.Dictionary(face.FontDescriptor)
        data = descriptor.FontFile2.read_bytes()
        require(sha256(data).hexdigest() == entry["embedded"]["sha256"], "font_changed")
        if full:
            identity = entry["source"]
            stream, program_hash = complete_stream(identity)
            label = pdf.Name("/"+identity["name"])
            for field in ("/CIDSet", "/CharSet"):
                if field in descriptor:
                    del descriptor[field]
            if cid:
                # The content still uses its original CIDs. Only their physical
                # glyph indices change. ToUnicode and the PDF widths stay intact.
                gids = bytearray(2*(max(codes)+1))
                for pair in entry["mapping"]:
                    offset = 2*pair["code"]
                    gids[offset:offset+2] = pair["source_gid"].to_bytes(2, "big")
                face.CIDToGIDMap = document.make_stream(bytes(gids))
        else:
            program = reduced(data, entry["glyphs"])
            program_hash = sha256(program).hexdigest()
            stream = document.make_stream(program)
            stream.Length1 = len(program)
            tag = "".join(chr(65+n % 26) for n in sha256(program).digest()[:6])
            label = pdf.Name("/"+tag+"+"+row["name"])
        descriptor.FontFile2 = stream
        if not full and cid and "/CIDSet" in descriptor:
            mask = bytearray(max(codes)//8+1)
            for code in codes | {0}:
                mask[code//8] |= 128 >> (code % 8)
            descriptor.CIDSet = document.make_stream(bytes(mask))
        descriptor.FontName = label
        face.FontDescriptor = document.make_indirect(descriptor)
        font.BaseFont = face.BaseFont = label
        if cid:
            font.DescendantFonts = [document.make_indirect(face)]
        expected[(row["name"], program_hash, mapping_key(entry, "source_gid"))] += 1
    catalog = {}
    if report["scope"] == "family":
        for entry in report["entries"]:
            if entry.get("mode", "family") != "family":
                continue
            item = complete_stream(entry["source"])
            name = entry["name"]
            require(name not in catalog or catalog[name][1] == item[1], "ambiguous_face")
            catalog[name] = item
    replace_catalog(document, catalog)
    return expected, {name: item[1] for name, item in catalog.items()}


def page_signature(page):
    width, height = page.get_size()
    require(all(isfinite(x) and x > 0 for x in (width, height)), "geometry")
    scale = min(2, 4096/max(width, height))
    text = page.get_textpage()
    try:
        content = text.get_text_bounded()
    finally:
        text.close()
    bitmap = page.render(scale=scale, draw_annots=True)
    try:
        return (width, height, page.get_rotation(), content, sha256(bytes(bitmap.buffer)).digest())
    finally:
        bitmap.close()


def compare_pages(source, pending):
    with PdfDocument(source) as before, PdfDocument(pending) as after:
        require(len(before) == len(after), "page_count")
        for index in range(len(before)):
            left, right = before[index], after[index]
            try:
                require(page_signature(left) == page_signature(right), "appearance")
            finally:
                left.close()
                right.close()


def write_copy(snapshot, pending, plan_id, destination, confirm, prepare_edit, *, scope="subset", family_faces=None, selection=None, modes=None, picks=None):
    checksum = digest(snapshot)
    with pdf.open(snapshot) as document:
        require(not document.is_encrypted, "encrypted")
        prepare_edit(document, {})
        require(scope in ("subset", "full", "family"), "scope")
        sources = {}
        report = bind_plan(plan(document, scope, sources=sources, family_faces=family_faces, selection=selection, modes=modes, picks=picks), checksum)
        require(report["plan_id"] == plan_id, "stale")
        require(report["status"] in ("ready", "confirm") and report["entries"], "unsupported")
        if report["status"] == "confirm":
            require(confirm is not None and confirm(report, destination) is True, "consent")
        require(digest(snapshot) == checksum, "stale")
        expected, catalog = rewrite(document, report, sources)
        document.save(pending)
    with pdf.open(pending) as saved:
        require(not saved.check_pdf_syntax(), "syntax")
        actual = plan(saved, "subset")
        # For a full face the prohibition on subsetting is irrelevant. Use
        # this scan solely to reconstruct the saved mappings and program hashes.
        ignored = {e["resource"]: e["name"] for e in report.get("skipped", []) if not e.get("unused")}
        require(not actual["warnings"] and len(actual["entries"]) == len(ignored) +
                sum(not e.get("unused") for e in report["entries"]), "mapping")
        for entry in actual["entries"]:
            if entry["resource"] in ignored:
                require(entry["name"] == ignored[entry["resource"]], "preserved_face")
            else:
                require(entry["status"] != "blocked", "mapping")
        if scope == "subset":
            require(actual["status"] == report["status"], "status")
        programs = Counter((e["name"], e["embedded"]["sha256"],
                            mapping_key(e, "embedded_gid")) for e in actual["entries"] if e["resource"] not in ignored)
        require(programs == expected, "programs")
        reopened = {info["name"]: info["digest"] for info, _ in read_faces(saved)}
        require(reopened == catalog, "family_catalog")
    compare_pages(snapshot, pending)
    for (expected_digest, _), path in sources.items():
        require(digest(path) == expected_digest, "source_changed")
    return checksum


def replace_page_faces(document, data):
    """Clone only paths to painted resources. Shared forms outside the edit stay intact."""
    from copy import copy
    from text_edit import code_size, source_widths

    program = complete_program(data["path"], data["identity"])
    tt, info, _ = load_face(program)
    base = pdf.Name("/" + info["postscript"])
    stream = document.make_stream(program, Length1=len(program))
    scale = 1000 / tt["head"].unitsPerEm
    head, hhea = tt["head"], tt["hhea"]
    angle = float(tt["post"].italicAngle) if "post" in tt else 0
    descriptor = document.make_indirect(pdf.Dictionary(
        Type=pdf.Name.FontDescriptor, FontName=base, Flags=32 | (64 if angle else 0),
        FontBBox=pdf.Array(round(v*scale) for v in (head.xMin, head.yMin, head.xMax, head.yMax)),
        Ascent=round(hhea.ascent*scale), Descent=round(hhea.descent*scale),
        CapHeight=round(getattr(tt["OS/2"], "sCapHeight", hhea.ascent)*scale),
        ItalicAngle=angle, StemV=85, FontFile2=stream))
    tree = {}
    for (number, path, tag), codes in data["locations"].items():
        node = tree.setdefault(number, {})
        for key in path:
            node = node.setdefault("children", {}).setdefault(key, {})
        node.setdefault("fonts", {})[tag] = codes

    def rewrite_resources(resources, node):
        result = pdf.Dictionary(resources)
        if "children" in node:
            forms = pdf.Dictionary(resources.XObject)
            for tag, child in node["children"].items():
                original = forms[tag]
                require("/Resources" in original and "/StructParent" not in original and
                        "/StructParents" not in original, "shared_form")
                form = copy(original)
                form.Resources = rewrite_resources(original.Resources, child)
                forms[tag] = form
            result.XObject = forms
        if "fonts" in node:
            fonts = pdf.Dictionary(resources.Font)
            for tag, codes in node["fonts"].items():
                font = pdf.Dictionary(fonts[tag])
                step = code_size(font)
                require(step in (1, 2) and codes and
                        len(source_widths(font, step, codes)) == len(codes), "widths")
                # Keep the original /W or /Widths, text matrices and TJ arrays.
                # CID assignments are private to each original encoding.
                face = pdf.Dictionary(font.DescendantFonts[0]) if step == 2 else font
                if step == 2:
                    require(face.Subtype in (pdf.Name.CIDFontType2, pdf.Name.CIDFontType0), "cid")
                    gids = bytearray(2*(max(codes)+1))
                    for code, text in codes.items():
                        gids[2*code:2*code+2] = data["gids"][text].to_bytes(2, "big")
                    face.Subtype = pdf.Name.CIDFontType2
                    face.CIDToGIDMap = document.make_stream(bytes(gids))
                    face.PBBaseCMap = True
                else:
                    require(font.Subtype == pdf.Name.TrueType and
                            font.Encoding == pdf.Name.WinAnsiEncoding, "encoding")
                face.FontDescriptor = descriptor
                font.BaseFont = face.BaseFont = base
                if step == 2:
                    font.DescendantFonts = [document.make_indirect(face)]
                fonts[tag] = document.make_indirect(font)
            result.Font = fonts
        return result

    require(tree, "no_changes")
    for number, node in tree.items():
        page = document.pages[number-1]
        page.obj.Resources = rewrite_resources(page.resources, node)
    return sorted(tree), sha256(program).digest()


def verify_page_faces(written, data, expected, order=None):
    """Check every targeted path in the reopened output, including shared XObjects."""
    checked = set()
    for (number, path, tag), codes in data["locations"].items():
        page = written.pages[(order.index(number) if order else number-1)]
        resources = page.resources
        for key in path:
            resources = resources.XObject[key].Resources
        font = resources.Font[tag]
        require(str(font.BaseFont) == "/"+data["identity"]["name"], "name")
        face = font
        if font.Subtype == pdf.Name.Type0:
            face = font.DescendantFonts[0]
            gids = face.CIDToGIDMap.read_bytes()
            for code, text in codes.items():
                require(int.from_bytes(gids[2*code:2*code+2], "big") == data["gids"][text], "mapping")
        blob = face.FontDescriptor.FontFile2
        if blob.objgen not in checked:
            require(sha256(blob.read_bytes()).digest() == expected, "program")
            checked.add(blob.objgen)


def verify_swap_positions(source, pending, pages, password):
    """Reject silent character substitution or movement before publishing a draft."""
    from contextlib import closing
    from ctypes import byref, c_double
    from itertools import zip_longest
    from pypdfium2 import raw

    def positions(layer):
        x, y = c_double(), c_double()
        for i in range(layer.count_chars()):
            if raw.FPDFText_IsGenerated(layer, i) == 1:
                continue
            require(raw.FPDFText_GetCharOrigin(layer, i, byref(x), byref(y)), "origin")
            yield raw.FPDFText_GetUnicode(layer, i), x.value, y.value

    with PdfDocument(source, password=password) as before, PdfDocument(pending, password=password) as after:
        for number in pages:
            with closing(before[number-1]) as a, closing(after[number-1]) as b:
                with closing(a.get_textpage()) as left, closing(b.get_textpage()) as right:
                    for x, y in zip_longest(positions(left), positions(right)):
                        require(x and y and x[0] == y[0] and abs(x[1]-y[1]) <= .001
                                and abs(x[2]-y[2]) <= .001, "text_moved")
