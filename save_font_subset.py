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


def verify_swap_positions(source, pending, pages, password, *, adjusted=False):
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
                        require(x and y and x[0] == y[0] and (adjusted or (abs(x[1]-y[1]) <= .001
                                and abs(x[2]-y[2]) <= .001)), "text_moved")


def overlap_growth(old_a, old_b, new_a, new_b):
    """Tight glyph bounds can intersect without ink touching, e.g. AV."""
    def area(a, b):
        return max(0, min(a[2], b[2])-max(a[0], b[0])) * max(0, min(a[3], b[3])-max(a[1], b[1]))
    return area(new_a, new_b)-area(old_a, old_b) > max(.04, .025*min(area(new_a,new_a), area(new_b,new_b)))


def preview_lines(before, after, source, target):
    import ctypes as c
    import re
    from contextlib import closing
    from pypdfium2 import raw

    def glyphs(text):
        buf = c.create_string_buffer(512)
        require(text.count_chars() <= 150000, "preview_limit")
        for index in range(text.count_chars()):
            if raw.FPDFText_IsGenerated(text, index) == 1:
                continue
            value = raw.FPDFText_GetUnicode(text, index)
            length = raw.FPDFText_GetFontInfo(text, index, buf, len(buf), None)
            name = re.sub(r"^[A-Z]{6}\+", "", buf.value.decode("utf8", "replace")) if 0 < length <= len(buf) else ""
            yield value, name, text.get_charbox(index), raw.FPDFText_GetCharAngle(text, index)

    with closing(before.get_textpage()) as left, closing(after.get_textpage()) as right:
        old, new = list(glyphs(left)), list(glyphs(right))
    require(len(old)==len(new), "preview_text")
    lines, line = [], []
    for (code, name, a, angle), (other, replacement, b, _) in zip(old, new):
        require(code==other, "preview_text")
        if chr(code).isspace():
            continue
        if not all(isfinite(x) for x in (*a, *b, angle)):
            continue
        direction = round(angle*2/3.14159265359)%4
        vertical = direction%2
        if line:
            prev, _, _, axis = line[-1]
            k = 1-vertical
            height = max(a[k+2]-a[k], prev[k+2]-prev[k], 1)
            gap = max(a[vertical]-prev[vertical+2], prev[vertical]-a[vertical+2])
            if direction!=axis or abs((a[k]+a[k+2])-(prev[k]+prev[k+2]))>1.3*height or gap>2*height:
                line = []
        if not line:
            lines.append(line)
        line.append((a, b, name==source and replacement==target, direction))
    for line in lines:
        affected = [i for i,g in enumerate(line) if g[2]]
        if not affected:
            continue
        hits = [i for i in range(1,len(line)) if (line[i-1][2] or line[i][2]) and
                overlap_growth(*[line[j][k] for k in (0,1) for j in (i-1,i)])]
        yield line, affected, hits


def swap_preview(src, document, data, report, request):
    """Only the disposable preflight document is edited. No draft or destination is opened."""
    from contextlib import closing
    from base64 import b64encode
    from ctypes import byref, c_int
    from pypdfium2 import raw
    import pypdfium2 as pdfium
    from reader_render import paint_screen

    order = request["swap_order"]
    page = request["swap_preview"]
    require(type(page) is int and 1 <= page <= len(order), "page")
    if page not in report["selected"]["pages"]:
        page = report["selected"]["pages"][0]
    number = order[page-1]
    anchor = request.get("swap_anchor") if page==request["swap_preview"] else None
    rotation = request.get("swap_rotation", 0) if page==request["swap_preview"] else 0
    require(rotation in (0,90,180,270), "rotation")
    changed, expected = replace_page_faces(document, data)
    if request.get("adjust"):
        adjust_faces(document, data, request["adjust"])
    require(number in changed, "preview_page")
    buffer = BytesIO()
    document.save(buffer)
    buffer.seek(0)
    with pdf.open(buffer) as check:
        verify_page_faces(check, data, expected)
    buffer.seek(0)
    with PdfDocument(src, password=request.get("pdf_password") or None) as original, PdfDocument(buffer) as edited, \
            closing(original[number-1]) as before, closing(edited[number-1]) as after:
        width, height = before.get_size()
        require((width,height)==after.get_size() and 0<width<100000 and 0<height<100000, "geometry")
        def screen(x,y,turn):
            w,h = (height,width) if turn%180 else (width,height)
            u,v = c_int(),c_int()
            require(raw.FPDF_PageToDevice(before,0,0,round(w*10),round(h*10),turn//90,
                                          x,y,byref(u),byref(v)), "position")
            return u.value/10,v.value/10
        def bounds(box, turn=rotation):
            x,y = screen(*box[:2],turn)
            u,v = screen(*box[2:],turn)
            return min(x,u),min(y,v),max(x,u),max(y,v)
        candidates = []
        for line, affected, hits in preview_lines(before, after, request["swap_source"], data["identity"]["name"]):
            boxes = [bounds(g[0]) for g in line]
            def distance(i):
                if anchor is None:
                    return 0
                x,y,u,v = boxes[i]
                w,h = (height,width) if rotation%180 else (width,height)
                return ((x+u)/2-anchor[0]*w)**2 + ((y+v)/2-anchor[1]*h)**2
            nearest = min(affected,key=distance)
            candidates.append((distance(nearest),line,boxes,affected,hits,nearest))
        require(candidates,"preview_empty")
        closest = min(candidates,key=lambda x:x[0]) if anchor is not None else None
        candidates.sort(key=lambda c:(c is not closest,-len(c[4]),-len(c[3])))
        results = []
        for candidate in candidates[:5]:
            _,line,boxes,affected,hits,nearest = candidate
            focus = nearest if candidate is closest else hits[0] if hits else affected[len(affected)//2]
            # Locate the click in the displayed orientation, then read the
            # compared line upright regardless of the workspace rotation.
            angle = (-90*line[focus][3]-before.get_rotation())%360
            full_w, full_h = (height,width) if angle%180 else (width,height)
            w,h = 1200,148
            boxes = [bounds(g[0],angle) for g in line]
            left,top = min(b[0] for b in boxes),min(b[1] for b in boxes)
            right,bottom = max(b[2] for b in boxes),max(b[3] for b in boxes)
            scale = min(16, 86/max(1,bottom-top))
            if (right-left)*scale < 1450:
                scale = min(scale,1120/max(1,right-left))
                cx,cy = (left+right)/2,(top+bottom)/2
            else:
                x,y,u,v = boxes[focus]
                cx,cy = (x+u)/2,(y+v)/2
            rect = (round(cx*scale-w/2),round(cy*scale-h/2),w,h)
            size = max(1,round(full_w*scale)),max(1,round(full_h*scale))
            marks = []
            for i in hits:
                a,b = (bounds(line[j][1],angle) for j in (i-1,i))
                pos = (max(a[0],b[0])+min(a[2],b[2]))/2
                offset = round(pos*scale)-rect[0]
                if 0 <= offset < w:
                    marks.append(offset)
            def render(doc,p):
                pixels = paint_screen(pdfium,doc,p,rect,size,angle)
                return b64encode(pixels).decode("ascii")
            results.append(dict(width=w,height=h,before=render(original,before),after=render(edited,after),
                                overlaps=len(hits),marks=marks))
        return dict(page=page, samples=results, overlaps=sum(len(c[4]) for c in candidates))


def _resource_owner(document, number, path):
    owner = document.pages[number-1]
    resources = owner.resources
    for key in path:
        owner = resources.XObject[key]
        resources = owner.Resources
    return owner, resources


def _size_adjustment(data, adjust):
    scale = data.get("height_ratio", 0) if adjust.get("matchHeight") else 1
    delta = float(adjust.get("sizeDelta", 0))
    require(isfinite(scale) and 0 < scale <= 10 and isfinite(delta) and abs(delta) <= 500, "size")
    return scale, delta


def _new_size(size, scale, delta):
    if not size:
        return size
    result = abs(size)*scale + delta
    require(isfinite(result) and result > 0, "size")
    return result if size > 0 else -result


def backup_faces(document, data, adjust):
    """The undo payload contains resource dictionaries only, never original text."""
    from base64 import b64encode
    with pdf.Pdf.new() as out:
        rows = pdf.Array()
        for number, path, tag in data["locations"]:
            _, resources = _resource_owner(document, number, path)
            font = resources.Font[tag]
            if not font.is_indirect:
                font = document.make_indirect(font)
            rows.append(pdf.Dictionary(PageNumber=number, PathKeys=pdf.Array(map(str,path)),
                                      Tag=str(tag), Original=out.copy_foreign(font)))
        out.Root.Faces = rows
        out.Root.Target = data["identity"]["name"]
        out.Root.Fit = bool(adjust.get("fit") or adjust.get("widthDelta"))
        scale, delta = _size_adjustment(data, adjust)
        out.Root.SizeScale, out.Root.SizeDelta = str(scale), str(delta)
        buf = BytesIO()
        out.save(buf)
        require(0<buf.tell()<=48<<20,"backup")
        return b64encode(buf.getvalue()).decode()


def _restore_columns(op, layout):
    """The undo token stores boundaries and kern values, never original glyph bytes."""
    from text_edit import instruction
    name, shape = layout
    require(str(op.operator) == "TJ" and name in ("TJ", "Tj"), "changed_run")
    data = b"".join(bytes(item) for item in op.operands[0] if isinstance(item, pdf.String))
    result, start = [], 0
    for part in shape:
        if isinstance(part, int):
            require(0 <= part <= len(data)-start, "changed_run")
            result.append(pdf.String(data[start:start+part]))
            start += part
        else:
            result.append(float(part))
    require(start == len(data), "changed_run")
    return instruction(name, result[0] if name == "Tj" else pdf.Array(result))


def _scale_runs(doc, owner, widths, restore=False, *, scale=1, delta=0, fit=True,
                stretch=1., spaces=None, layout=None):
    """Fit text and keep each tab stop anchored, including gaps encoded as TJ shifts."""
    from text_edit import instruction, show_items
    ops = list(pdf.parse_content_stream(owner))
    result, stack = [], []
    tag, size, tc, tw, tz = None, 0, 0, 0, 100
    skip = False
    drift = padding = 0
    wrap = fit or stretch != 1
    layout = {} if layout is None else layout
    ordinal = 0
    changed = False
    for i,op in enumerate(ops):
        if skip:
            skip=False
            continue
        name, args = str(op.operator), op.operands
        if name in ("BT","Tm","Td","TD","T*","'",'"'):
            drift = padding = 0
        if name=="q":
            stack.append((tag,size,tc,tw,tz))
        elif name=="Q":
            tag,size,tc,tw,tz=stack.pop()
        elif name=="Tf":
            tag,size=str(args[0]),float(args[1])
            if tag in widths and (scale != 1 or delta):
                new_size = (_new_size(size, 1/scale, -delta/scale) if restore else _new_size(size, scale, delta))
                op = instruction("Tf", args[0], round(new_size, 6))
                changed = True
        elif name=="Tc":
            tc=float(args[0])
        elif name=="Tw":
            tw=float(args[0])
        elif name=="Tz":
            tz=float(args[0])
        elif name=='"':
            tw,tc=map(float,args[:2])
        if name not in ("Tj","TJ","'",'"') or tag not in widths:
            result.append(op)
            continue
        ordinal += 1
        key = str(ordinal)
        if restore:
            if key in layout:
                op = _restore_columns(op, layout.pop(key))
                changed = True
            if wrap:
                require(i>0 and i+1<len(ops) and str(ops[i-1].operator)==str(ops[i+1].operator)=="Tz","changed_run")
                result.pop()
                tz=float(ops[i+1].operands[0])
                skip=True
                changed=True
            result.append(op)
            continue
        step,old,new=widths[tag]
        before=after=0.
        adjusted_size = _new_size(size, scale, delta)
        anchors = []
        values = list(show_items(op)) if name in ("TJ","Tj") else [args[-1]]
        gaps = (spaces or {}).get(tag,{})
        for j,value in enumerate(values):
            if isinstance(value,pdf.String):
                raw=bytes(value)
                for k in range(0,len(raw),step):
                    code=int.from_bytes(raw[k:k+step],"big")
                    if code in gaps:
                        padding += gaps[code]
                    else:
                        if padding >= 2 and name in ("TJ","Tj"):
                            anchors.append((j,k,before,after))
                        padding = 0
                    extra=tc+(tw if step==1 and code==32 else 0)
                    before+=int(old[code])*size/1000+extra
                    after+=int(new[code])*adjusted_size/1000+extra
            else:
                if float(value)<=-500:
                    padding = 2
                before-=float(value)*size/1000
                after-=float(value)*adjusted_size/1000
        # The final field determines length once the prior columns are anchored.
        a,b = anchors[-1][2:] if anchors else (0,0)
        ratio=(before-a)/(after-b) if fit and after!=b else 1.
        ratio*=stretch
        require(isfinite(ratio) and .5<=ratio<=2,"extreme_scale")
        signed_scale=round(tz*ratio,6)
        shift=drift
        if anchors and signed_scale and adjusted_size:
            inserts={}
            for j,k,x,y in anchors:
                correction=(shift + y*signed_scale - x*tz)*1000/(signed_scale*adjusted_size)
                if abs(correction)>1e-6:
                    inserts.setdefault(j,[]).append((k,round(correction,6)))
                    shift-=round(correction,6)*signed_scale*adjusted_size/1000
            if inserts:
                items=pdf.Array()
                for j,v in enumerate(values):
                    if j not in inserts:
                        items.append(v)
                        continue
                    data=bytes(v)
                    start=0
                    for k,amount in inserts[j]:
                        if k>start:
                            items.append(pdf.String(data[start:k]))
                        items.append(amount)
                        start=k
                    items.append(pdf.String(data[start:]))
                layout[key] = [name,[len(bytes(v)) if isinstance(v,pdf.String) else str(v) for v in values]]
                op=instruction("TJ",items)
                changed=True
        drift = shift + after*signed_scale-before*tz
        if wrap:
            result.extend([instruction("Tz",signed_scale),op,instruction("Tz",tz)])
            changed=True
        else:
            result.append(op)
    if restore:
        require(not layout,"changed_run")
    if changed:
        raw=pdf.unparse_content_stream(result)
        if isinstance(owner,pdf.Page):
            owner.obj.Contents=doc.make_stream(raw)
        else:
            owner.write(raw)
    return layout


def adjust_faces(document, data, adjust, backup=None):
    from text_edit import source_widths, code_size, show_items
    tt, _, _=load_face(complete_program(data["path"],data["identity"]))
    grouped={}
    for (number,path,tag),mapping in data["locations"].items():
        owner,resources=_resource_owner(document,number,path)
        font=resources.Font[tag]
        step=code_size(font)
        old=source_widths(font,step,mapping)
        natural={c:1000*tt["hmtx"][tt.getGlyphName(data["gids"][s])][0]/tt["head"].unitsPerEm
                 for c,s in mapping.items()}
        grouped.setdefault((number,path),{})[tag]=(step,old,natural)
    scale, size_delta = _size_adjustment(data, adjust)
    delta=weight=0.
    if adjust.get("auto"):
        for (number,path),fonts in grouped.items():
            owner,_=_resource_owner(document,number,path)
            tag,size=None,0
            stack=[]
            for op in pdf.parse_content_stream(owner):
                name=str(op.operator)
                if name=="q":
                    stack.append((tag,size))
                elif name=="Q":
                    tag,size=stack.pop()
                elif name=="Tf":
                    tag,size=str(op.operands[0]),abs(float(op.operands[1]))
                elif name in ("Tj","TJ","'",'"') and tag in fonts:
                    step,old,new=fonts[tag]
                    for item in show_items(op):
                        if isinstance(item,pdf.String):
                            raw=bytes(item)
                            for k in range(0,len(raw),step):
                                code=int.from_bytes(raw[k:k+step],"big")
                                adjusted_size = _new_size(size, scale, size_delta)
                                delta += old[code]*size - new[code]*adjusted_size
                                weight += adjusted_size
    tracking=(delta/weight if weight else 0)+float(adjust.get("tracking",0))
    require(isfinite(tracking) and abs(tracking)<=500,"tracking")
    stretch = 1+float(adjust.get("widthDelta",0))/100
    require(isfinite(stretch) and .5 <= stretch <= 2, "extreme_scale")
    layout = []
    for (number,path),fonts in grouped.items():
        owner,resources=_resource_owner(document,number,path)
        for tag,(step,old,new) in fonts.items():
            font=resources.Font[tag]
            for k in new:
                new[k]=round(new[k]+tracking,5)
                require(new[k]>=0,"tracking")
            if step==1:
                widths=pdf.Array(font.Widths)
                for code,value in new.items():
                    widths[code-int(font.FirstChar)]=value
                font.Widths=widths
            else:
                font.DescendantFonts[0].W=pdf.Array(x for code,value in sorted(new.items())
                                                    for x in (code,pdf.Array([value])))
        spaces = {tag:{code:2 if value=="\t" else 1 for code,value in data["locations"][number,path,tag].items()
                       if value.isspace()} for tag in fonts}
        changes = _scale_runs(document, owner, fonts, scale=scale, delta=size_delta, fit=bool(adjust.get("fit")),
                              stretch=stretch, spaces=spaces)
        if changes:
            layout.append([number,list(map(str,path)),changes])
    if not layout or not backup:
        return backup
    from base64 import b64decode,b64encode
    with pdf.open(BytesIO(b64decode(backup,validate=True))) as saved:
        saved.Root.ColumnLayout = saved.make_stream(json.dumps(layout).encode())
        buf=BytesIO()
        saved.save(buf)
        require(0<buf.tell()<=48<<20,"backup")
        return b64encode(buf.getvalue()).decode()


def restore_faces(document, backup):
    from base64 import b64decode
    grouped={}
    with pdf.open(BytesIO(b64decode(backup,validate=True))) as saved:
        layout = {(n,tuple(path)):entries for n,path,entries in
                  json.loads(saved.Root.ColumnLayout.read_bytes())} if "/ColumnLayout" in saved.Root else {}
        for record in saved.Root.Faces:
            number,path,tag=int(record.PageNumber),tuple(map(str,record.PathKeys)),str(record.Tag)
            owner,resources=_resource_owner(document,number,path)
            current=resources.Font[tag]
            require(str(current.BaseFont)=="/"+str(saved.Root.Target) and
                    current.Subtype==record.Original.Subtype and str(current.Encoding)==str(record.Original.Encoding),
                    "stale_font")
            grouped.setdefault((number,path),{})[tag]=document.copy_foreign(record.Original)
        for (number,path),fonts in grouped.items():
            owner,resources=_resource_owner(document,number,path)
            scale = float(str(saved.Root.get("/SizeScale", 1)))
            delta = float(str(saved.Root.get("/SizeDelta", 0)))
            columns = layout.get((number,tuple(map(str,path))))
            if saved.Root.Fit or scale != 1 or delta or columns:
                _scale_runs(document, owner, fonts, restore=True, scale=scale, delta=delta,
                            fit=bool(saved.Root.Fit), layout=columns)
            for tag,font in fonts.items():
                resources.Font[tag]=font
    return sorted({n for n,_ in grouped})
