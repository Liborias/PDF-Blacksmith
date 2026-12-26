"""Check ordered drag previews, native PDF moves and durable page-local edits."""

import json
from math import atan2, cos, degrees, radians, sin
from pathlib import Path
from tempfile import TemporaryDirectory

from PIL import Image
from pikepdf import Array, Dictionary, Name, Pdf, String, parse_content_stream

from engine import UserError, dispatch, open_pdf, respond
from reader_render import ScreenReader


def fixture(path):
    with Pdf.new() as doc:
        page = doc.add_blank_page(page_size=(600, 440))
        second = doc.add_blank_page(page_size=(420, 360))
        normal = doc.make_stream(b".7 .1 .9 rg 0 0 60 26 re f", Type=Name.XObject, Subtype=Name.Form,
                                 BBox=Array([0, 0, 60, 26]))
        font = doc.make_indirect(Dictionary(Type=Name.Font, Subtype=Name.Type1, BaseFont=Name.Helvetica))
        field = doc.make_indirect(Dictionary(Type=Name.Annot, Subtype=Name.Widget, FT=Name.Tx,
            T=String("Native field"), V=String("Keep this value"), Rect=Array([230, 286, 290, 312]), F=4,
            AP=Dictionary(N=normal), P=page.obj))
        locked = doc.make_indirect(Dictionary(Type=Name.Annot, Subtype=Name.Widget, FT=Name.Tx,
            T=String("Fixed field"), Rect=Array([330, 286, 390, 312]), F=132, AP=Dictionary(N=normal), P=page.obj))
        page.Annots = Array([field, locked])
        doc.Root.AcroForm = Dictionary(Fields=Array([field, locked]), DA=String("/F 10 Tf 0 g"),
                                       DR=Dictionary(Font=Dictionary(F=font)))
        blend = doc.make_indirect(Dictionary(Type=Name.ExtGState, ca=.5))
        page.Resources = Dictionary(Font=Dictionary(F=font), ExtGState=Dictionary(Translucent=blend))
        page.Contents = doc.make_stream(
            b".9 .8 .5 rg 0 0 600 440 re f "
            b"q /Translucent gs 1 0 0 rg 36 300 64 28 re f Q "
            b"q 110 300 55 28 re W n 0 .7 0 rg 95 292 88 42 re f Q "
            b"0 0 1 rg 176 300 25 25 re f "
            b"BT /F 36 Tf .1 .15 .2 rg 40 205 Td (ABC) Tj ET "
        )
        second.Contents = doc.make_stream(b"0 1 1 rg 0 0 141 250 re f")
        doc.save(path)


def pixels(frame):
    return Image.frombytes("RGBA", (frame["raster_width"], frame["raster_height"]),
                           bytes(frame["raster"]), "raw", "BGRA")


def screen(source, page=1, **view):
    return dispatch({"input": str(source), "action": "screen", "view": {"box": "crop", "page": page, **view}},
                    raster=True)


def compare_drag_with_saved(preview, path, width, height, rotation=0):
    if rotation % 180:
        width, height = height, width
    zoom = preview["raster_scale"]
    left, top, _, _ = preview["drag_bounds"]
    region = dict(zoom=zoom, x=round(left*round(width*zoom)), y=round(top*round(height*zoom)),
                  width=preview["raster_width"], height=preview["raster_height"])
    saved = screen(path, region=region, rotation=rotation)
    assert bytes(preview["raster"]) == bytes(saved["raster"]), "Drag patch differs from saved PDF"


def check_snap_fields(folder):
    from object_edit import snap_comb_cells
    parent = Dictionary(FT=Name.Tx, Ff=1 << 24, MaxLen=8)
    child = Dictionary(Parent=parent)
    assert snap_comb_cells(child) == 8
    for flags in (0, 1, 1 << 12, 1 << 13, 1 << 20):
        child.Ff = (1 << 24) | flags if flags else 0
        assert not snap_comb_cells(child)
    del child.Ff
    child.MK = Dictionary(R=90)
    assert not snap_comb_cells(child)
    path = folder / "cells.pdf"
    fixture(path)
    with Pdf.open(path, allow_overwriting_input=True) as doc:
        widget = doc.pages[0].Annots[0]
        widget.Ff, widget.MaxLen = 1 << 24, 16
        doc.save(path)
    original = path.read_bytes()
    items = dispatch({"input": str(path), "action": "object_probe"})["object_page"]["objects"]
    assert [obj.get("comb_cells") for obj in items if obj["kind"] == "widget"] == [16]
    assert original == path.read_bytes()


def check_layers(folder):
    src = folder / "original.pdf"
    fixture(src)
    original = src.read_bytes()
    api = {"input": str(src)}
    objects = dispatch({**api, "action": "object_probe"})["object_page"]["objects"]
    assert [item["kind"] for item in objects] == ["path", "path", "path", "path", "widget"]
    _, red, green, _, field = objects
    text = dispatch({**api, "action": "text_probe"})["text_page"]["objects"]
    chosen = [{"token": text[0]["block_token"], "glyphs": [1]}]
    edit = {"tokens": [red["token"], green["token"], field["token"]], "delta": [38, -45]}
    drag_request = {**api, "action": "object_drag_preview",
        "view": {"page": 1, "box": "crop", "drag_bounds": [0, 0, .74, .72], "drag_zoom": 1},
        "object_edit": edit, "text_selection": chosen}
    preview = dispatch(drag_request, raster=True)

    out = folder / "moved.pdf"
    result = dispatch({**api, "action": "object_edit", "output": str(out), "page_local": True,
        "view": {"page": 1}, "object_edit": {**edit, "operation": "move_selection"},
        "text_selection": chosen})
    assert result["pages"] == 2 and result["changed_pages"] == [1] and "sizes" not in result
    assert bytes(screen(src, 2)["raster"]) == bytes(screen(out, 2)["raster"])
    compare_drag_with_saved(preview, out, 600, 440)
    new = pixels(screen(out, pixels=600))
    assert new.getpixel((163, 171))[:3] == (0, 179, 0), "Moved clip should travel with its paint"
    original_page = pixels(screen(src, pixels=600))
    background = original_page.getpixel((17, 40))[:3]
    for location in [(50, 125), (125, 126), (245, 145)]:
        assert new.getpixel(location)[:3] == background, "Selected paint remains at the origin"
    assert new.getpixel((185, 130))[:3] == (0, 0, 255)
    assert new.getpixel((90, 170)) == original_page.getpixel((52, 125)), "Moved opacity changed"
    assert new.getpixel((283, 190)) == original_page.getpixel((245, 145)), "Widget appearance changed"
    moved_glyphs = dispatch({"input": str(out), "action": "text_probe"})["text_page"]["objects"]
    glyph_bounds = {glyph["text"]: glyph["bounds"] for run in moved_glyphs for glyph in run["glyphs"]}
    for glyph in text[0]["glyphs"]:
        old = glyph["bounds"]
        expected = tuple(value + ([0, 0] if glyph["text"] != "B" else edit["delta"])[axis % 2]
                         for axis, value in enumerate(old))
        assert all(abs(a-b) < .02 for a, b in zip(expected, glyph_bounds[glyph["text"]])), glyph
    assert bytes(src.read_bytes()) == original
    with Pdf.open(out) as edited:
        assert not edited.check_pdf_syntax()
        moved, fixed = edited.pages[0].Annots
        assert tuple(moved.Rect) == (268, 241, 328, 267)
        assert tuple(fixed.Rect) == (330, 286, 390, 312)
        assert str(moved.V) == "Keep this value"
        assert moved.AP.N.read_bytes().endswith(b"re f")
        assert edited.Root.AcroForm.Fields[0].objgen == moved.objgen
        ops = {str(op.operator) for op in parse_content_stream(edited.pages[0])}
        assert {"re", "W", "TJ"} <= ops, ops
        assert not edited.pages[0].resources.get("/XObject"), "Movement rasterized PDF artwork"

    invalid = folder / "locked-move.pdf"
    try:
        dispatch({**api, "action": "object_edit", "output": str(invalid),
                  "object_edit": {"operation": "move", "tokens": [-2], "delta": [10, 10]}})
    except UserError:
        assert not invalid.exists()
    else:
        raise AssertionError("The locked form field moved")

    reader = ScreenReader()
    try:
        first = reader.document(src, "", open_pdf)
        assert reader.document(src, "", open_pdf) is first
        requests = [(1, "crop", 90), (1, "media", 0), (2, "crop", 270), (1, "crop", 0)]
        for number, box, rotation in requests:
            req = {**api, "action": "screen", "view": {"box": box, "page": number, "rotation": rotation}}
            cached = dispatch(req, raster=True, reader=reader)
            fresh = dispatch(req, raster=True)
            assert bytes(cached["raster"]) == bytes(fresh["raster"])
        assert reader.document(out, "", open_pdf) is not first, "Source switch reused a stale PDF"
    finally:
        reader.close()


def check_drag_order(folder):
    src = folder / "overlap.pdf"
    with Pdf.new() as doc:
        page = doc.add_blank_page(page_size=(360, 240))
        font = doc.make_indirect(Dictionary(Type=Name.Font, Subtype=Name.Type1, BaseFont=Name.Helvetica))
        page.Resources = Dictionary(Font=Dictionary(F=font),
            ExtGState=Dictionary(Half=Dictionary(ca=.5), Multiply=Dictionary(BM=Name.Multiply)))
        page.Contents = doc.make_stream(
            b"0 1 1 rg 130 130 100 40 re f "
            b"q /Multiply gs 1 0 0 rg 30 130 60 40 re f Q "
            b"0 0 1 rg 135 130 30 40 re f "
            b"q /Half gs 0 0 1 rg 165 130 30 40 re f Q "
            b"BT /F 18 Tf 0 g 30 100 Td (Move me) Tj ET"
        )
        doc.save(src)
    api = {"input": str(src)}
    original = src.read_bytes()
    objects = dispatch({**api, "action": "object_probe"})["object_page"]["objects"]
    item = next(item for item in objects if item["bounds"][0] == 30)
    text, = dispatch({**api, "action": "text_probe"})["text_page"]["objects"]
    selected = [{"token": text["block_token"], "glyphs": list(range(len(text["glyphs"])))}]
    for rotation, delta, glyphs in [(0, [120, 0], selected), (90, [76, 19], selected), (180, [83, 9], [])]:
        edit = {"tokens": [item["token"]], "delta": delta}
        request = {**api, "action": "object_drag_preview",
            "view": {"page": 1, "box": "crop", "rotation": rotation, "drag_bounds": [.06, .09, .97, .87], "drag_zoom": 1},
            "object_edit": edit, "text_selection": glyphs}
        header, payloads = respond(json.dumps(request), raster=True)
        response = json.loads(header)
        assert response["status"] == "ok", response
        raster, = payloads
        preview = {**response["view"], "raster": raster}
        assert preview["raster_width"] * preview["raster_height"] < 360*240
        out = folder / f"overlap-{rotation}.pdf"
        dispatch({**request, "action": "object_edit", "output": str(out),
                  "object_edit": {**edit, "operation": "move_selection" if glyphs else "move"}})
        compare_drag_with_saved(preview, out, 360, 240, rotation)
        if rotation == 0:
            frame = pixels(preview)
            x = round(preview["drag_bounds"][0]*360)
            y = round(preview["drag_bounds"][1]*240)
            opaque, translucent, multiply = (frame.getpixel((column-x, 80-y))[:3] for column in (157, 177, 201))
            assert opaque == (0, 0, 255)
            assert translucent[0:2] == (0, 0) and 110 < translucent[2] < 145
            assert multiply == (0, 0, 0)
    assert src.read_bytes() == original


def check_resize(folder):
    source, output = folder / "resize-source.pdf", folder / "resize-output.pdf"
    fixture(source)
    original = source.read_bytes()
    api = {"input": str(source)}
    _, red, _, _, field = dispatch({**api, "action": "object_probe"})["object_page"]["objects"]
    text = dispatch({**api, "action": "text_probe"})["text_page"]["objects"][0]
    scale, anchor, rotation = 1.5, (36, 328), 90
    edit = {"operation": "scale_selection", "tokens": [red["token"], field["token"]],
            "selection_scale": scale, "anchor": list(anchor)}
    request = {**api, "action": "object_drag_preview", "object_edit": edit,
               "text_selection": [{"token": text["block_token"], "glyphs": [1]}],
               "view": {"page": 1, "box": "crop", "rotation": rotation, "drag_bounds": [0, 0, .8, .8], "drag_zoom": 1}}
    preview = dispatch(request, raster=True)
    result = dispatch({**request, "action": "object_edit", "output": str(output), "page_local": True})
    assert result["changed_pages"] == [1]
    compare_drag_with_saved(preview, output, 600, 440, rotation)
    assert bytes(screen(source, 2)["raster"]) == bytes(screen(output, 2)["raster"])
    assert source.read_bytes() == original

    def expect(values):
        return tuple(anchor[i%2] + (value-anchor[i%2])*scale for i, value in enumerate(values))

    moved = dispatch({"input": str(output), "action": "text_probe"})["text_page"]["objects"]
    assert [run["text"] for run in moved] == ["A", "B", "C"]
    assert all(run["editable"] for run in moved)
    for before, run in zip(text["glyphs"], moved):
        after = run["glyphs"][0]
        for key in ("bounds", "origin"):
            target = expect(before[key]) if before["text"] == "B" else before[key]
            assert all(abs(a-b) < .02 for a, b in zip(after[key], target)), (key, after, target)
    with Pdf.open(output) as pdf:
        assert not pdf.check_pdf_syntax()
        page = pdf.pages[0]
        widget = page.Annots[0]
        assert tuple(widget.Rect) == expect(field["bounds"])
        assert str(widget.V) == "Keep this value"
        assert not page.resources.get("/XObject"), "Scaling rasterized vector paths"
        assert any(str(op.operator) == "re" for op in parse_content_stream(page))
    for factor in (-1, 0, 21):
        invalid = folder / "invalid-scale.pdf"
        try:
            dispatch({**request, "action": "object_edit", "output": str(invalid),
                      "object_edit": {**edit, "selection_scale": factor}})
        except UserError:
            assert not invalid.exists()
        else:
            raise AssertionError(f"Invalid scale {factor} was accepted")


def check_rotation(folder):
    source, output = folder / "rotate-source.pdf", folder / "rotate-output.pdf"
    fixture(source)
    original = source.read_bytes()
    api = {"input": str(source)}
    _, red, _, _, field = dispatch({**api, "action": "object_probe"})["object_page"]["objects"]
    text = dispatch({**api, "action": "text_probe"})["text_page"]["objects"][0]
    anchor, angle = (83, 248), 37.25
    edit = {"operation": "rotate_selection", "tokens": [red["token"]],
            "selection_angle": angle, "anchor": list(anchor)}
    request = {**api, "action": "object_drag_preview", "object_edit": edit,
               "text_selection": [{"token": text["block_token"], "glyphs": [1]}],
               "view": {"page": 1, "box": "crop", "rotation": 270, "drag_bounds": [0, 0, .8, .8], "drag_zoom": 1}}
    preview = dispatch(request, raster=True)
    result = dispatch({**request, "action": "object_edit", "output": str(output), "page_local": True})
    assert result["changed_pages"] == [1]
    compare_drag_with_saved(preview, output, 600, 440, 270)
    assert bytes(screen(source, 2)["raster"]) == bytes(screen(output, 2)["raster"])
    assert source.read_bytes() == original
    left, middle, right = dispatch({"input": str(output), "action": "text_probe"})["text_page"]["objects"]
    assert [run["text"] for run in (left, middle, right)] == ["A", "B", "C"]
    assert all(run["editable"] for run in (left, middle, right))
    assert abs(degrees(atan2(middle["matrix"][1], middle["matrix"][0]))-angle) < .001
    x, y = (value-pivot for value, pivot in zip(text["glyphs"][1]["origin"], anchor))
    c, s = cos(radians(angle)), sin(radians(angle))
    expected = (anchor[0]+c*x-s*y, anchor[1]+s*x+c*y)
    assert all(abs(a-b) < .002 for a, b in zip(middle["glyphs"][0]["origin"], expected))
    for unchanged, before in ((left, text["glyphs"][0]), (right, text["glyphs"][2])):
        glyph, = unchanged["glyphs"]
        for key in ("bounds", "origin"):
            assert all(abs(a-b) < .0002 for a, b in zip(glyph[key], before[key])), (glyph, before)
    with Pdf.open(output) as pdf:
        assert not pdf.check_pdf_syntax()
        assert not pdf.pages[0].resources.get("/XObject")
        assert tuple(pdf.pages[0].Annots[0].Rect) == field["bounds"]
    for edit in ({**edit, "selection_angle": 200}, {**edit, "tokens": [red["token"], field["token"]]}):
        invalid = folder / "invalid-rotation.pdf"
        try:
            dispatch({**request, "action": "object_edit", "output": str(invalid), "object_edit": edit})
        except UserError:
            assert not invalid.exists()
        else:
            raise AssertionError("Invalid rotation was written")


if __name__ == "__main__":
    with TemporaryDirectory(prefix="pdfbs-layers-") as directory:
        folder = Path(directory)
        check_snap_fields(folder)
        check_layers(folder)
        check_drag_order(folder)
        check_resize(folder)
        check_rotation(folder)
    print("Ordered drag previews, native mixed transformations, form fields and reader reuse passed.")
