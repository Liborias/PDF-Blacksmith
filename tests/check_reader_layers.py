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


def check_axis_resize(folder):
    source = folder / "side-source.pdf"
    fixture(source)
    original = source.read_bytes()
    base = dict(input=str(source))
    _, red, _, _, field = dispatch({**base, "action": "object_probe"})["object_page"]["objects"]
    text, = dispatch({**base, "action": "text_probe"})["text_page"]["objects"]
    pivot = (36, 300)
    for factors, rotation in (([1.5, 1], 90), ([1, .6], 270)):
        output = folder / f"side-{rotation}.pdf"
        request = {**base, "view": dict(page=1, box="crop", rotation=rotation, drag_bounds=[0, 0, .8, .8], drag_zoom=1),
                   "object_edit": dict(operation="scale_selection", tokens=[red["token"], field["token"]],
                                       selection_scales=factors, anchor=list(pivot)),
                   "text_selection": [dict(token=text["block_token"], glyphs=[1])]}
        preview = dispatch({**request, "action": "object_drag_preview"}, raster=True)
        dispatch({**request, "action": "object_edit", "output": str(output), "page_local": True})
        compare_drag_with_saved(preview, output, 600, 440, rotation)
        assert bytes(screen(source, 2)["raster"]) == bytes(screen(output, 2)["raster"])
        runs = dispatch(dict(action="text_probe", input=str(output)))["text_page"]["objects"]
        assert [r["text"] for r in runs] == ["A", "B", "C"] and all(r["editable"] for r in runs)

        def expected(values):
            return tuple(pivot[i%2] + (value-pivot[i%2])*factors[i%2] for i,value in enumerate(values))

        for prior, after in zip(text["glyphs"], runs):
            for key in ("bounds", "origin"):
                want = expected(prior[key]) if prior["text"] == "B" else prior[key]
                assert all(abs(a-b) < .02 for a,b in zip(after["glyphs"][0][key], want))
        with Pdf.open(output) as pdf:
            assert not pdf.check_pdf_syntax()
            rect = tuple(map(float, pdf.pages[0].Annots[0].Rect))
            assert all(abs(a-b) < .001 for a,b in zip(rect, expected(field["bounds"])))
            assert str(pdf.pages[0].Annots[0].V) == "Keep this value"
            assert not pdf.pages[0].resources.get("/XObject")
    for factor in ([1, 0], [1, 1, 1], [True, 1]):
        invalid = folder / "invalid-axis-factor.pdf"
        try:
            dispatch({**request, "action": "object_edit", "output": str(invalid),
                      "object_edit": {**request["object_edit"], "selection_scales": factor}})
        except UserError:
            assert not invalid.exists()
        else:
            raise AssertionError(f"Invalid axis factors {factor} were accepted.")
    assert source.read_bytes() == original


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


def check_skew(folder):
    source = folder / "skew-source.pdf"
    fixture(source)
    original = source.read_bytes()
    base = dict(input=str(source))
    _, red, _, _, field = dispatch({**base, "action": "object_probe"})["object_page"]["objects"]
    text, = dispatch({**base, "action": "text_probe"})["text_page"]["objects"]
    anchor = (36, 300)
    for terms, rotation in (([.7, 0], 90), ([0, -.4], 270)):
        output = folder / f"skew-{rotation}.pdf"
        req = {**base, "view": dict(page=1, box="crop", rotation=rotation, drag_bounds=[0, 0, .8, .8], drag_zoom=1),
               "object_edit": dict(operation="skew_selection", tokens=[red["token"]],
                                   selection_shear=terms, anchor=list(anchor)),
               "text_selection": [dict(token=text["block_token"], glyphs=[1])]}
        preview = dispatch({**req, "action": "object_drag_preview"}, raster=True)
        result = dispatch({**req, "action": "object_edit", "output": str(output), "page_local": True})
        assert result["changed_pages"] == [1]
        compare_drag_with_saved(preview, output, 600, 440, rotation)
        assert bytes(screen(source, 2)["raster"]) == bytes(screen(output, 2)["raster"])
        runs = dispatch(dict(action="text_probe", input=str(output)))["text_page"]["objects"]
        assert [r["text"] for r in runs] == ["A", "B", "C"] and all(r["editable"] for r in runs)
        for before, after in zip(text["glyphs"], runs, strict=True):
            start = before["origin"]
            expected = (start[0]+terms[0]*(start[1]-anchor[1]), start[1]+terms[1]*(start[0]-anchor[0]))
            if before["text"] != "B":
                expected = start
            assert all(abs(a-b) < .002 for a, b in zip(after["glyphs"][0]["origin"], expected))
        _, warped_red, *_ = dispatch(dict(action="object_probe", input=str(output)))["object_page"]["objects"]
        minx, miny, maxx, maxy = red["bounds"]
        values = [(x+terms[0]*(y-anchor[1]), y+terms[1]*(x-anchor[0]))
                  for x in (minx, maxx) for y in (miny, maxy)]
        xs, ys = zip(*values)
        assert all(abs(a-b) < .002 for a, b in zip(warped_red["bounds"], (min(xs), min(ys), max(xs), max(ys))))
        with Pdf.open(output) as pdf:
            assert not pdf.check_pdf_syntax()
            assert not pdf.pages[0].resources.get("/XObject")
            assert tuple(pdf.pages[0].Annots[0].Rect) == field["bounds"]
            assert str(pdf.pages[0].Annots[0].V) == "Keep this value"

    edit = req["object_edit"]
    invalid = folder / "invalid-shear.pdf"
    invalid_edits = [{**edit, "selection_shear": terms} for terms in (None, [True, 0], [1, 1], [0, -2.01], [0])]
    invalid_edits.append({**edit, "tokens": [red["token"], field["token"]]})
    for invalid_edit in invalid_edits:
        try:
            dispatch({**req, "action": "object_edit", "output": str(invalid), "object_edit": invalid_edit})
        except UserError:
            assert not invalid.exists()
        else:
            raise AssertionError(f"Invalid shear {invalid_edit} was written.")
    assert source.read_bytes() == original


def check_flip_rejects_mixed_selection(folder):
    source, output = folder / "mixed-flip-source.pdf", folder / "mixed-flip-output.pdf"
    fixture(source)
    original = source.read_bytes()
    base = dict(input=str(source))
    _, red, _, _, field = dispatch({**base, "action": "object_probe"})["object_page"]["objects"]
    text, = dispatch({**base, "action": "text_probe"})["text_page"]["objects"]
    for widgets, glyphs in (([field["token"]], []), ([], [dict(token=text["block_token"], glyphs=[1])])):
        try:
            dispatch({**base, "action": "object_edit", "output": str(output), "text_selection": glyphs,
                      "object_edit": dict(operation="flip_selection", tokens=[red["token"], *widgets],
                                          selection_axis="x", anchor=[60, 300])})
        except UserError:
            assert not output.exists()
        else:
            raise AssertionError("A reflection of mixed text or widgets was written.")
    assert source.read_bytes() == original


def check_retained_move(folder):
    source, output, again = (folder / f"retained-{name}.pdf" for name in ("source", "output", "again"))
    fixture(source)
    original = source.read_bytes()
    text, = dispatch({"input": str(source), "action": "text_probe"})["text_page"]["objects"]
    shapes = dispatch({"input": str(source), "action": "object_probe"})["object_page"]["objects"]
    clipped = next(o for o in shapes if o["bounds"][0] == 95)
    field = next(o for o in shapes if o["kind"] == "widget")
    req = dict(input=str(source), action="object_edit", output=str(output), page_local=True, view={"page": 1},
               text_selection=[dict(token=text["block_token"], glyphs=[1])],
               object_edit=dict(operation="move_selection", tokens=[clipped["token"], field["token"]],
                                delta=[1, 0], retain_selection=True))
    moved = dispatch(req)["moved_selection"]
    assert moved["page_position"] == 0
    runs = dispatch({"input": str(output), "action": "text_probe"})["text_page"]["objects"]
    assert [r["text"] for r in runs] == ["A", "B", "C"]
    assert [r["block_token"] for r in runs if r["text"] == "B"] == moved["text_tokens"]
    for i, (after, before) in enumerate(zip(runs, text["glyphs"])):
        assert abs(after["glyphs"][0]["origin"][0] - before["origin"][0] - (i == 1)) < .001
    remapped = dispatch({"input": str(output), "action": "object_probe"})["object_page"]["objects"]
    selected = [o for o in remapped if o["token"] in moved["object_tokens"]]
    assert [o["bounds"][0] for o in selected] == [96, 231]
    result = dispatch({**req, "input": str(output), "output": str(again), "text_selection": [],
                       "object_edit": {**req["object_edit"], "tokens": moved["object_tokens"]}})
    assert not result["moved_selection"]["text_tokens"]
    assert bytes(screen(again, 2)["raster"]) == bytes(screen(source, 2)["raster"])
    with Pdf.open(again) as pdf:
        assert not pdf.check_pdf_syntax()
        assert tuple(pdf.pages[0].Annots[0].Rect) == (232, 286, 292, 312)
        assert str(pdf.pages[0].Annots[0].V) == "Keep this value"
    assert source.read_bytes() == original


def check_moved_form_instance(folder):
    source, output = (folder / f"form-relocation-{name}.pdf" for name in ("source", "output"))
    with Pdf.new() as pdf:
        page = pdf.add_blank_page()
        other = pdf.add_blank_page()
        font = Dictionary(Type=Name.Font, Subtype=Name.Type1, BaseFont=Name.Helvetica)
        form = pdf.make_stream(b"BT /F 14 Tf 10 20 Td (AB) Tj ET", Type=Name.XObject,
                               Subtype=Name.Form, BBox=Array([0, 0, 100, 100]),
                               Resources=Dictionary(Font=Dictionary(F=font)))
        page.Resources = Dictionary(XObject=Dictionary(X=form))
        page.Contents = pdf.make_stream(b"q 1 0 0 1 30 180 cm /X Do Q q 1 0 0 1 110 180 cm /X Do Q")
        other.Contents = pdf.make_stream(b"0 0 30 30 re f")
        pdf.save(source)
    beginning, second = dispatch({"input": str(source), "action": "text_probe"})["text_page"]["objects"]
    result = dispatch({"input": str(source), "output": str(output), "action": "object_edit", "view": {"page": 1, "order": [2, 1]},
                       "text_selection": [dict(token=second["block_token"], glyphs=[0])],
                       "object_edit": {"operation": "move_selection", "delta": [1, 0], "retain_selection": True}})
    moved = result["moved_selection"]
    assert moved["page_position"] == 1
    original_run, selected, following = dispatch({"input": str(output), "action": "text_probe", "view": {"page": 2}})["text_page"]["objects"]
    assert original_run["glyphs"] == beginning["glyphs"]
    assert selected["text"] == "A" and following["text"] == "B"
    assert moved["text_tokens"] == [selected["block_token"]]
    assert abs(selected["glyphs"][0]["origin"][0]-second["glyphs"][0]["origin"][0]-1) < .001
    before, = second["glyphs"][1:]
    after, = following["glyphs"]
    assert after["text"] == before["text"]
    # Splitting the show operation can round PDFium's advances differently.
    for field in ("origin", "bounds"):
        assert all(abs(actual-expected) < .001 for actual, expected in
                   zip(after[field], before[field], strict=True)), (field, before[field], after[field])


def check_coincident_moved_object(folder):
    source, output, again = (folder / f"coincident-{name}.pdf" for name in ("source", "output", "again"))
    with Pdf.new() as pdf:
        page = pdf.add_blank_page()
        page.Contents = pdf.make_stream(b"1 0 0 rg 70 80 20 30 re f 71 80 20 30 re f")
        pdf.save(source)

    def objects(path):
        return dispatch(dict(input=str(path), action="object_probe"))["object_page"]["objects"]

    left, right = objects(source)
    req = dict(input=str(source), action="object_edit", output=str(output), page_local=True, view={"page": 1},
               object_edit=dict(operation="move_selection", tokens=[left["token"]], delta=[1, 0],
                                retain_selection=True))
    moved = dispatch(req)["moved_selection"]
    first, second = objects(output)
    assert first["bounds"] == second["bounds"] == right["bounds"]
    assert moved["object_tokens"] == [first["token"]]
    dispatch({**req, "input": str(output), "output": str(again),
              "object_edit": {**req["object_edit"], "tokens": moved["object_tokens"]}})
    assert [o["bounds"][0] for o in objects(again)] == [72, 71]


def check_placed_pdf_viewport(folder):
    src = folder / "placed-viewport.pdf"
    with Pdf.new() as pdf:
        page = pdf.add_blank_page(page_size=(360, 240))
        page.Resources = Dictionary(Properties=Dictionary(Import=Dictionary()))
        # The rectangular placement clips both stationary blue and selected red.
        # Red sits in its own translated graphics save before a later foreground paint.
        page.Contents = pdf.make_stream(b"/PlacedPDF /Import BDC q 30 55 95 50 re W n "
                                        b"0 0 1 rg 100 60 60 35 re f "
                                        b"q 1 0 0 1 8 0 cm 1 0 0 rg 92 66 40 20 re f Q "
                                        b"1 0 1 rg 46 72 12 12 re f Q EMC "
                                        b"0 1 0 rg 219 68 8 18 re f")
        pdf.save(src)
    unchanged = src.read_bytes()
    api = {"input": str(src)}
    _, red, magenta, _ = dispatch({**api, "action": "object_probe"})["object_page"]["objects"]
    edit = {"tokens": [red["token"], magenta["token"]], "delta": [110, 0]}
    request = {**api, "action": "object_drag_preview", "object_edit": edit,
               "view": {"page": 1, "box": "crop", "drag_bounds": [0, 0, .8, .9], "drag_zoom": 1}}
    preview = dispatch(request, raster=True)
    output = folder / "moved-viewport.pdf"
    result = dispatch({**request, "action": "object_edit", "output": str(output), "page_local": True,
                       "object_edit": {**edit, "operation": "move_selection", "retain_selection": True}})
    assert len(result["moved_selection"]["object_tokens"]) == 2
    compare_drag_with_saved(preview, output, 360, 240)
    image = pixels(screen(output, region=dict(zoom=1, x=0, y=0, width=360, height=240)))
    assert image.getpixel((213, 165))[:3] == (255, 0, 0), "Red must appear outside the former placement"
    assert image.getpixel((222, 165))[:3] == (0, 255, 0), "Later paint must stay above the moved object"
    assert image.getpixel((238, 165))[:3] == (255, 255, 255), "Original clipping of red must travel with it"
    assert image.getpixel((160, 162))[:3] == (255, 0, 255), "All selected paints should leave the old viewport"
    assert image.getpixel((104, 170))[:3] == (0, 0, 255), "Stationary paint remains in its original slot"
    assert image.getpixel((128, 170))[:3] == (255, 255, 255), "Stationary paint retains its original clip"
    with Pdf.open(output) as pdf:
        assert not pdf.check_pdf_syntax()
    assert src.read_bytes() == unchanged


if __name__ == "__main__":
    with TemporaryDirectory(prefix="pdfbs-layers-") as directory:
        folder = Path(directory)
        check_snap_fields(folder)
        check_layers(folder)
        check_placed_pdf_viewport(folder)
        check_drag_order(folder)
        check_resize(folder)
        check_axis_resize(folder)
        check_rotation(folder)
        check_skew(folder)
        check_flip_rejects_mixed_selection(folder)
        check_retained_move(folder)
        check_moved_form_instance(folder)
        check_coincident_moved_object(folder)
    print("Ordered drag previews, native mixed transformations, form fields and reader reuse passed.")
