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

from save_font_plan import Blocked, bind_plan, collect, load_face, outline, plan, require


def digest(path):
    with path.open("rb") as stream:
        return file_digest(stream, "sha256").hexdigest()


def prompt(source, output, report, destination):
    """One challenge per process. Never accept a saved flag in a job or PDF."""
    ticket = secrets.token_hex(24)
    issues = [dict(name=e["name"], reasons=e["reasons"], pages=e["pages"])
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


def rewrite(document, report):
    resources, warnings = collect(document)
    require(not warnings and len(resources) == len(report["entries"]), "resources")
    expected = Counter()
    for (row, font, codes), entry in zip(resources, report["entries"]):
        require(row["name"] and row["name"] == entry["name"] and
                list(font.objgen) == entry["objgen"] and
                codes == {item["code"] for item in entry["mapping"]}, "mapping")
        cid = font.Subtype == pdf.Name.Type0
        # Clone the descriptor and program so unused fonts sharing them stay intact.
        face = pdf.Dictionary(font.DescendantFonts[0]) if cid else font
        descriptor = pdf.Dictionary(face.FontDescriptor)
        data = descriptor.FontFile2.read_bytes()
        require(sha256(data).hexdigest() == entry["embedded"]["sha256"], "font_changed")
        program = reduced(data, entry["glyphs"])
        stream = document.make_stream(program)
        stream.Length1 = len(program)
        descriptor.FontFile2 = stream
        if cid and "/CIDSet" in descriptor:
            mask = bytearray(max(codes)//8+1)
            for code in codes | {0}:
                mask[code//8] |= 128 >> (code % 8)
            descriptor.CIDSet = document.make_stream(bytes(mask))
        tag = "".join(chr(65+n % 26) for n in sha256(program).digest()[:6])
        label = pdf.Name("/"+tag+"+"+row["name"])
        descriptor.FontName = label
        face.FontDescriptor = document.make_indirect(descriptor)
        font.BaseFont = face.BaseFont = label
        if cid:
            font.DescendantFonts = [document.make_indirect(face)]
        expected[(row["name"], sha256(program).hexdigest(), tuple(sorted(codes)))] += 1
    return expected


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


def write_copy(snapshot, pending, plan_id, destination, confirm, prepare_edit):
    checksum = digest(snapshot)
    with pdf.open(snapshot) as document:
        require(not document.is_encrypted, "encrypted")
        prepare_edit(document, {})
        report = bind_plan(plan(document, "subset"), checksum)
        require(report["plan_id"] == plan_id, "stale")
        require(report["status"] in ("ready", "confirm") and report["entries"], "unsupported")
        if report["status"] == "confirm":
            require(confirm is not None and confirm(report, destination) is True, "consent")
        require(digest(snapshot) == checksum, "stale")
        expected = rewrite(document, report)
        document.save(pending)
    with pdf.open(pending) as saved:
        require(not saved.check_pdf_syntax(), "syntax")
        actual = plan(saved, "subset")
        require(actual["status"] == report["status"], "status")
        programs = Counter((e["name"], e["embedded"]["sha256"],
                            tuple(m["code"] for m in e["mapping"])) for e in actual["entries"])
        require(programs == expected, "programs")
    compare_pages(snapshot, pending)
    return checksum
