"""Exercise native text editing without disturbing unrelated PDF content."""

from pathlib import Path
from tempfile import TemporaryDirectory
import sys

import pikepdf as pdf
import pypdfium2 as pdfium
from PIL import ImageChops

from check_ocr import read_page
from engine import UserError, dispatch


def fixture(path):
    with pdf.Pdf.new() as document:
        font = pdf.Dictionary(F1=document.make_indirect(pdf.Dictionary(
            Type=pdf.Name.Font, Subtype=pdf.Name.Type1, BaseFont=pdf.Name.Helvetica)))
        form = document.make_stream(b"BT /F1 12 Tf 10 25 Td (Nested) Tj ET", Type=pdf.Name.XObject,
                                    Subtype=pdf.Name.Form, BBox=pdf.Array([0, 0, 120, 100]),
                                    Resources=pdf.Dictionary(Font=font))
        for number in range(4):
            page = document.add_blank_page(page_size=(420, 340))
            page.obj.Resources = pdf.Dictionary(Font=font, XObject=pdf.Dictionary(Nested=form))
            page.obj.Contents = document.make_stream(
                f"q 1 0 0 1 30 300 cm 0 0.75 0.25 0.2 k BT /F1 18 Tf 0 0 Td (Header {number+1}) Tj ET Q\n"
                "BT /F1 14 Tf 35 238 Td (A line of editable text) Tj 0 -23 Td (Another line) Tj ET\n"
                "BT /F1 12 Tf 35 174 Td (Runs ) Tj (on one line) Tj ET\n"
                "q 1 0 0 1 40 91 cm /Nested Do Q\n"
                "q 0 1 1 0 k 220 50 77 65 re f Q\n"
                "BT /F1 16 Tf 315 140 Td 7 Tr (Clip) Tj 0 Tr 0 -30 Td (Clip dependency) Tj ET\n"
                "/Span << /ActualText (Tagged description) >> BDC BT /F1 10 Tf 235 80 Td (Tagged) Tj ET EMC\n"
                .encode("ascii")
            )
        with document.open_outline() as outline:
            outline.root.append(pdf.OutlineItem("Beginning", 0))
        document.save(path)


def find_text(description, value):
    return next(run for run in description["objects"] if run["text"] == value)


def check_inserted_frame(folder, fonts):
    source, output = folder / "insert-source.pdf", folder / "insert-output.pdf"
    fixture(source)
    with pdf.Pdf.open(source, allow_overwriting_input=True) as document:
        page = document.pages[1]
        page.obj.Rotate = 90
        original_stream = page.obj.Contents.read_bytes()
        document.save(source)
    original = source.read_bytes()
    content = "Vložený český odstavec zalamuje slova.\nRuční odřádkování."
    block = dict(text=content, align="left", width=113, height=190, leading=1.2,
                 tracking=0, baseline_offset=10.8, origin=[164, 90], rotation=90, wrap=True,
                 runs=[dict(start=0, end=len(content), font="Liberation Sans", size=12, color=0, tracking=0)])
    request = dict(action="text_edit", input=str(source), output=str(output),
                   text_fonts=str(fonts), view={"page": 2}, text_edit=dict(insert=True, size=12, block=block))

    # Exercise the actual JSON + binary reader protocol on a non-first,
    # rotated page with a wrapped Unicode paragraph.
    import json
    from engine import respond
    view = {"page": 2, "region": {"zoom": 1.5, "x": 0, "y": 0, "width": 510, "height": 630}}
    payload = {**request, "action": "text_preview", "view": view}
    header, frames = respond(json.dumps(payload), raster=True)
    assert json.loads(header)["status"] == "ok" and len(frames) == 1, header
    assert not output.exists() and source.read_bytes() == original
    result = dispatch(request)
    committed = dispatch(dict(action="screen", input=str(output), view=view), raster=True)
    assert bytes(frames[0]) == bytes(committed["raster"])
    assert source.read_bytes() == original
    with pdf.Pdf.open(output) as changed:
        assert not changed.check_pdf_syntax()
        assert changed.pages[1].obj.Rotate == 90
        assert changed.pages[1].obj.Contents[1].read_bytes() == original_stream
        with changed.open_outline() as outline:
            assert outline.root[0].title == "Beginning"
    details = dispatch(dict(action="text_probe", input=str(output), view={"page": 2}))["text_page"]
    added = [run for run in details["objects"] if run["block"]]
    assert len(added) >= 3 and all(run["editable"] for run in added)
    assert {run["block"]["id"] for run in added} == {result["written_text_block"]} == {1}
    assert {run["block"]["width"] for run in added} == {113}
    assert {run["block"]["paragraph"] for run in added} == {0, 1}
    assert all(run["block"]["fixed_width"] for run in added)
    assert any(run["block"]["space_after"] for run in added)
    assert find_text(details, "Header 2")["token"] > 0
    assert "Vložený český" in " ".join(run["text"] for run in added)
    with pdfium.PdfDocument(source) as before, pdfium.PdfDocument(output) as after:
        for index in (0, 2, 3):
            assert ImageChops.difference(read_page(before, index)[1], read_page(after, index)[1]).getbbox() is None

    for invalid in (dict(text="   "), dict(height=10), dict(selection=[dict(token=1, glyphs=[0])])):
        rejected = folder / "insert-rejected.pdf"
        try:
            dispatch({**request, "output": str(rejected),
                      "text_edit": {**request["text_edit"], "block": {**block, **invalid}}})
        except UserError:
            assert not rejected.exists()
        else:
            raise AssertionError(f"Invalid new frame was written: {invalid}")


def check_text(folder, fonts):
    original = folder / "input.pdf"
    fixture(original)
    before = original.read_bytes()
    probe = dict(action="text_probe", input=str(original), view={"page": 1})
    description = dispatch(probe)["text_page"]
    assert find_text(description, "Nested")["token"] == 0
    assert find_text(description, "Runs")["token"] == 0
    assert find_text(description, "Clip dependency")["token"] == 0
    header = find_text(description, "Header 1")
    line = find_text(description, "A line of editable text")
    assert header["token"] > 0 and line["token"] > 0

    output = folder / "changed.pdf"
    edit = dict(family=1, size=20, bold=True, italic=True, underline=True,
                runs=[dict(token=header["token"], text="Příliš žluťoučký kůň"),
                      dict(token=line["token"], text="Změna řádku")])
    request = dict(action="text_edit", input=str(original), output=str(output),
                   text_fonts=str(fonts), text_edit=edit, view={"page": 1})
    dispatch(request)
    assert original.read_bytes() == before
    with pdfium.PdfDocument(original) as old, pdfium.PdfDocument(output) as changed:
        extracted, after_image = read_page(changed, 0)
        assert "Příliš žluťoučký kůň" in extracted and "Změna řádku" in extracted and "Header 1" not in extracted
        assert "Another line" in extracted and "Nested" in extracted and "Runs on one line" in extracted
        difference = ImageChops.difference(read_page(old, 0)[1], after_image).getbbox()
        assert difference and difference[3] < 125, difference
        for index in range(1, len(old)):
            assert ImageChops.difference(read_page(old, index)[1], read_page(changed, index)[1]).getbbox() is None

    revised = dispatch({**probe, "input": str(output)})["text_page"]
    updated = find_text(revised, "Příliš žluťoučký kůň")
    assert updated["token"] and updated["size"] == 20 and updated["underline"] and updated["bold"] and updated["italic"]
    assert find_text(revised, "Another line")["bounds"] == find_text(description, "Another line")["bounds"]
    stripped = folder / "revised.pdf"
    repeat = {**request, "input": str(output), "output": str(stripped),
              "view": {"page": 1, "order": [2, 1, 4], "rotations": [90, 0, 0, 0]}}
    repeat["text_edit"] = {**edit, "underline": False, "runs": [dict(token=updated["token"], text="Příliš žluťoučký kůň")]}
    result = dispatch(repeat)
    assert len(result["sizes"]) == 3 and result["bookmarks"][0]["page"] == 2
    revised = dispatch({**probe, "input": str(stripped), "view": {"page": 2}})["text_page"]
    assert revised["rotation"] == 90 and not find_text(revised, "Příliš žluťoučký kůň")["underline"]
    with pdf.Pdf.open(stripped) as saved:
        assert not saved.check_pdf_syntax()
        assert sum(1 for args, op in pdf.parse_content_stream(saved.pages[1])
                   if str(op) == "BMC" and args[0] == pdf.Name.PBUnderline) == 1

    rejected = folder / "rejected.pdf"
    try:
        dispatch({**request, "output": str(rejected), "text_edit": {**edit, "runs": [{"token": 0, "text": "Lost"}]}})
    except UserError:
        assert not rejected.exists()
    else:
        raise AssertionError("Read-only text was replaced")


def block_fixture(path):
    with pdf.Pdf.new() as document:
        page = document.add_blank_page(page_size=(420, 340))
        font = pdf.Dictionary(Type=pdf.Name.Font, Subtype=pdf.Name.Type1, BaseFont=pdf.Name.Helvetica)
        page.obj.Resources = pdf.Dictionary(Font=pdf.Dictionary(F=font))
        page.obj.Contents = document.make_stream(
            b"BT /F 16 Tf 30 303 Td (Title) Tj ET\n"
            b"BT /F 13 Tf 30 265 Td (First) Tj 31 0 Td (line) Tj 25 0 Td (continues) Tj ET\n"
            b"BT /F 13 Tf 30 247 Td (on) Tj 17 0 Td (this) Tj 24 0 Td (line.) Tj ET\n"
            b"BT /F 13 Tf 275 265 Td (Other column) Tj 0 -18 Td (on both rows.) Tj ET\n"
            b"BT /F 13 Tf 30 213 Td (Separate paragraph.) Tj ET\n"
            b"BT /F 13 Tf 30 163 Td 0.30 Tc 1.1 Tw 81 Tz [(Left editable) -15 ( words)] TJ ( Right) Tj ET\n"
            b"q 0 1 1 0 k 250 60 80 43 re f Q\n")
        document.save(path)


def check_block(folder, fonts):
    original = folder / "source-block.pdf"
    block_fixture(original)
    probe = dict(action="text_probe", input=str(original))
    before = dispatch(probe)["text_page"]
    run = find_text(before, "Left editable words")
    outside = find_text(before, "Right")
    phrase = "".join(item["text"] for item in run["glyphs"])
    start = phrase.index("editable")
    end = start + len("editable words")
    assert run["token"] == 0 and run["editable"] and run["block_token"] > 0
    assert abs(run["tracking"] - 0.243) < 0.00001
    assert run["horizontal_scale"] == 81
    assert run["word_spacing"] == .891
    original_bytes = original.read_bytes()
    selection = [{"token": run["block_token"], "glyphs": list(range(start, end))}]
    output = folder / "laid-out.pdf"
    content = "Příliš žluťoučký kůň přeběhl silnici a vrátil se do stáje.\n\nDruhý odstavec."
    description = {"text": content, "align": "justify", "width": 146, "height": 150,
                   "leading": 1.5, "tracking": .35, "rotation": 0, "origin": [27, 150],
                   "selection": selection}
    edit = dict(font="Liberation Serif", size=12, bold=False, italic=False, underline=True, block=description)
    request = dict(action="text_edit", input=str(original), output=str(output), text_fonts=str(fonts), text_edit=edit)
    # Rasterize identical page regions before commit and after reopening.
    previews = []
    for zoom in (.5, 1, 1.25, 1.5, 2, 4):
        view = {"page": 1, "region": {"zoom": zoom, "x": 0, "y": int(150*zoom),
                                     "width": int(224*zoom), "height": int(180*zoom)}}
        live = dispatch({**request, "action": "text_preview", "view": view}, raster=True)
        raster = bytes(live["raster"])
        assert raster != bytes(dispatch(dict(action="screen", input=str(original), view=view), raster=True)["raster"])
        previews.append((view, raster))
    assert not output.exists() and original.read_bytes() == original_bytes
    dispatch(request)
    for view, expected in previews:
        reopened = dispatch(dict(action="screen", input=str(output), view=view), raster=True)
        assert expected == bytes(reopened["raster"]), view
    assert original.read_bytes() == original_bytes
    after = dispatch({**probe, "input": str(output)})["text_page"]
    with pdfium.PdfDocument(original) as a, pdfium.PdfDocument(output) as b:
        source_text, source_image = read_page(a, 0)
        result_text, result_image = read_page(b, 0)
        assert "editable words" in source_text and "editable words" not in result_text and "Druhý odstavec." in result_text
        assert "Příliš žluťoučký kůň" in result_text and "Left" in result_text and "Right" in result_text
        assert ImageChops.difference(source_image, result_image).crop((235, 0, 420, 340)).getbbox() is None
    assert all(abs(a-b)<.001 for a,b in zip(find_text(after, "Right")["bounds"], outside["bounds"]))
    inserted = [run for run in after["objects"] if run["underline"]]
    assert len(inserted) >= 4 and all(run["editable"] for run in inserted)
    assert len({run["block"]["id"] for run in inserted}) == 1
    assert inserted[-1]["block"]["paragraph"] == 2
    assert inserted[0]["block"]["width"] == 146 and inserted[0]["block"]["alignment"] == 3
    assert inserted[0]["matrix"][5] - inserted[1]["matrix"][5] == 18
    with pdf.Pdf.open(output) as result:
        page = result.pages[0]
        assert not result.check_pdf_syntax()
        assert any(str(op) == "Tc" and abs(float(args[0])-.35)<.0001 for args,op in pdf.parse_content_stream(page))
        assert any(str(op) == "TJ" and len(args[0]) >= 5 for args,op in pdf.parse_content_stream(page))

    rotated = folder / "centered.pdf"
    spec = {**description, "text": "Zarovnání", "align": "center", "width": 150,
            "rotation": 90, "origin": [230,90]}
    dispatch({**request, "output": str(rotated), "text_edit": {**edit, "block": spec}})
    written = find_text(dispatch({**probe, "input": str(rotated)})["text_page"], "Zarovnání")
    assert tuple(written["matrix"][:4]) == (0., 1., -1., 0.)
    assert written["matrix"][5] > 130

    removed = folder / "removed.pdf"
    entire = [{"token": run["block_token"], "glyphs": list(range(len(run["glyphs"])))}]
    dispatch({**request, "output": str(removed), "text_edit": {**edit, "block": {
        **description, "text": "", "selection": entire}}})
    remaining = dispatch({**probe, "input": str(removed)})["text_page"]
    assert all(abs(a-b)<.001 for a,b in zip(find_text(remaining, "Right")["bounds"], outside["bounds"]))


def check_font_fallback(folder, fonts):
    from fontTools.ttLib import TTFont

    fallback = folder / "fonts"
    fallback.mkdir()
    for file in fonts.glob("*.ttf"):
        (fallback / file.name).symlink_to(file)
    target = fallback / "LiberationMono-BoldItalic.ttf"
    target.unlink()
    # Simulate a family without a bold or italic variant and without one Czech glyph.
    with TTFont(fonts / "LiberationMono-Regular.ttf") as font:
        for table in font["cmap"].tables:
            table.cmap.pop(ord("ž"), None)
        font.save(target)
    original=folder / "mixed-source.pdf"
    output=folder / "mixed-fonts.pdf"
    block_fixture(original)
    probe=dict(action="text_probe",input=str(original))
    run=find_text(dispatch(probe)["text_page"],"Title")
    edit=dict(font="Liberation Mono",size=13,bold=True,italic=True,block=dict(
        text="AžB",align="left",width=100,height=80,rotation=0,leading=1.2,tracking=0,origin=[30,320],
        selection=[dict(token=run["block_token"],glyphs=list(range(len(run["glyphs"]))))]))
    dispatch(dict(action="text_edit",input=str(original),output=str(output),text_fonts=str(fallback),text_edit=edit))
    content=dispatch({**probe,"input":str(output)})["text_page"]["objects"]
    written=[run for run in content if run["block"]]
    assert "".join(run["text"] for run in written)=="AžB"
    assert len({run["font"] for run in written})==2
    assert all(run["editable"] and run["bold"] and run["italic"] for run in written)
    assert written[0]["matrix"][2]>.2
    with pdf.Pdf.open(output) as document:
        assert not document.check_pdf_syntax()
        assert any(str(op)=="Tr" and int(args[0])==2 for args,op in pdf.parse_content_stream(document.pages[0]))


def catalog_fixture(path, fonts):
    from block_fonts import block_face, embed_face
    from text_edit import instruction

    cells = ("002610699", "Armatura pod umyvadlo", "bez zdroje, chrom", "17030")
    with pdf.Pdf.new() as document:
        page = document.add_blank_page(page_size=(420, 340))
        face = block_face("Liberation Sans", {}, fonts)
        chars = sorted(set("".join(cells)))
        name, cids = embed_face(document, page, face, chars)
        # PDF glyph codes and advances are independent of Unicode and the
        # font program's nominal advances. Keep the next cells dependent.
        advances = {char: face.widths[char] + 110 for char in chars}
        page.Resources.Font[name].DescendantFonts[0].W = pdf.Array([
            1, pdf.Array(advances[char] for char in chars),
        ])
        x = (20, 80, 233, 360)
        positioned = []
        for i, cell in enumerate(cells):
            positioned.append(pdf.String(b"".join(cids[char] for char in cell)))
            if i+1 < len(cells):
                positioned.append(sum(advances[char] for char in cell) - (x[i+1]-x[i])*1000/10)
        page.obj.Contents = document.make_stream(pdf.unparse_content_stream([
            instruction("g", .9), instruction("re", 0, 181, 420, 17), instruction("f"),
            instruction("g", .77), instruction("re", 265, 181, 4, 17), instruction("f"),
            instruction("g", 0), instruction("BT"), instruction("Tf", name, 10),
            instruction("Td", x[0], 186), instruction("TJ", pdf.Array(positioned)),
            instruction("TL", 20), instruction("'", pdf.String(b"".join(cids[char] for char in cells[0]))),
            instruction("ET"),
        ]))
        document.save(path)


def check_metric_previews(folder, fonts):
    """Match intermediate paragraph previews to the reopened page with a private PDF face."""
    source = folder / "metric-source.pdf"
    catalog_fixture(source, fonts)
    original = source.read_bytes()
    row = dispatch(dict(action="text_probe", input=str(source)))["text_page"]["objects"][0]
    content = "bez zdroje, chrom\nbez zdroje"
    selection = [dict(token=row["block_token"], glyphs=list(range(len(row["glyphs"]))))]
    view = dict(page=1, region=dict(zoom=2, x=0, y=0, width=840, height=600))
    changes = [(0, 1.2, 116, 100), (7, 1.2, 116, 100), (7, 1.65, 116, 100),
               (7, 1.65, 65, 100), (7, 1.65, 65, 130), (2, 1.3, 103, 82)]
    for angle in (0, 90):
        last = None
        for index, (indent, leading, width, scale) in enumerate(changes):
            target = folder / f"metric-{angle}-{index}.pdf"
            run = dict(start=0, end=len(content), font=row["face"], size=10,
                       tracking=0, color=0, horizontal_scale=scale)
            block = dict(text=content, runs=[run], align="left", origin=[100, 150],
                         baseline_offset=9, rotation=angle, width=width, height=145, wrap=True,
                         leading=leading, tracking=0, selection=selection,
                         paragraph_spacing=[dict(left=indent), dict(left=indent)])
            request = dict(input=str(source), text_fonts=str(fonts), text_edit=dict(size=10, block=block))
            image = bytes(dispatch(dict(**request, action="text_preview", view=view), raster=True)["raster"])
            assert image != last and source.read_bytes() == original and not target.exists()
            last = image
            dispatch(dict(**request, action="text_edit", output=str(target)))
            reopened = dispatch(dict(action="screen", input=str(target), view=view), raster=True)
            assert image == bytes(reopened["raster"]), (angle, index)
            objects = dispatch(dict(action="text_probe", input=str(target)))["text_page"]["objects"]
            rows = [r for r in objects if r.get("block")]
            assert len(rows) >= 2 and all(r.get("face") and r["font"].replace(" ", "") ==
                                          row["font"].replace(" ", "") for r in rows)


def check_catalog(folder, fonts):
    source, target = folder / "catalog.pdf", folder / "catalog-edited.pdf"
    catalog_fixture(source, fonts)
    probe = {"action": "text_probe", "input": str(source)}
    objects = dispatch(probe)["text_page"]["objects"]
    assert len(objects) == 2 and all(run["editable"] and not run["whole_run_only"] for run in objects), objects
    row = objects[0]
    phrase = "bez zdroje, chrom"
    text = "".join(glyph["text"] for glyph in row["glyphs"])
    start = text.index(phrase)
    selection = [{"token": row["block_token"], "glyphs": list(range(start, start+len(phrase)))}]
    patch = dispatch({**probe, "action": "text_background", "text_selection": selection,
                      "view": {"region": {"zoom": 2, "x": 462, "y": 286, "width": 215, "height": 33}}})
    pixels = bytes(patch["raster"])
    # The gray stripe beneath the edited cell is part of the PDF artwork.
    assert pixels[(2*215+70)*4] < pixels[(2*215+20)*4]
    saved = dict(font="Liberation Sans", size=10, bold=True, block=dict(
        text="Baterie s termostatem", align="left", width=125, height=40,
        rotation=0, leading=1.2, tracking=0, origin=[233, 195], selection=selection))
    before = source.read_bytes()
    view = {"page": 1, "region": {"zoom": 2, "x": 462, "y": 286, "width": 215, "height": 33}}
    live = {**probe, "action": "text_preview", "view": view, "text_edit": saved,
            "text_fonts": str(fonts), "output": str(target)}
    preview = bytes(dispatch(live, raster=True)["raster"])
    assert preview != pixels and not target.exists() and source.read_bytes() == before
    dispatch({**probe, "action": "text_edit", "output": str(target), "text_edit": saved, "text_fonts": str(fonts)})
    confirmed = dispatch(dict(action="screen", input=str(target), view=view), raster=True)
    assert preview == bytes(confirmed["raster"]), "Preview and committed PDF differ"
    updated = dispatch({**probe, "input": str(target)})["text_page"]["objects"]
    before_x = next(glyph["origin"] for i, glyph in enumerate(row["glyphs"]) if text[i:] == "17030")
    after_x = next(glyph["origin"] for run in updated for i, glyph in enumerate(run["glyphs"])
                   if "".join(g["text"] for g in run["glyphs"][i:]) == "17030")
    assert all(abs(old-new) < .001 for old, new in zip(before_x, after_x))
    assert any(run["text"] == "Baterie s termostatem" and run["bold"] for run in updated)



def check_rich_text_in_shared_form(folder, fonts):
    source, target = folder / "shared-text.pdf", folder / "shared-edited.pdf"
    with pdf.Pdf.new() as document:
        page = document.add_blank_page(page_size=(500, 400))
        font = document.make_indirect(pdf.Dictionary(Type=pdf.Name.Font, Subtype=pdf.Name.Type1,
                                                    BaseFont=pdf.Name.Helvetica))
        inner = document.make_stream(
            b"BT /F 12 Tf 1 0 0 1 10 38 Tm (Original heading) Tj 1 0 0 1 20 18 Tm (Second line) Tj ET",
            Type=pdf.Name.XObject, Subtype=pdf.Name.Form, BBox=[0, 0, 160, 62],
            Resources=pdf.Dictionary(Font=pdf.Dictionary(F=font)))
        outer = document.make_stream(b"/Inner Do", Type=pdf.Name.XObject, Subtype=pdf.Name.Form,
                                     BBox=[0, 0, 160, 62], Resources=pdf.Dictionary(XObject=pdf.Dictionary(Inner=inner)))
        page.obj.Resources = pdf.Dictionary(XObject=pdf.Dictionary(Outer=outer))
        page.Contents = document.make_stream(b"q .8 g 40 200 160 62 re f Q "
                                            b"q 1 0 0 1 40 200 cm /Outer Do Q "
                                            b"q 1 0 0 1 220 200 cm /Outer Do Q")
        document.save(source)

    probe = dict(action="text_probe", input=str(source))
    initial = dispatch(probe)["text_page"]["objects"]
    assert len({item["block_token"] for item in initial if item["editable"]}) == 4, initial
    group = [item for item in initial if item["bounds"][0] < 190]
    assert [item["text"] for item in group] == ["Original heading", "Second line"]
    selection = [dict(token=item["block_token"], glyphs=list(range(len(item["glyphs"])))) for item in group]
    content = "New heading\nSecond line"
    regular = dict(font="Liberation Sans", size=12, tracking=0, color=0, bold=False, italic=False, underline=False)
    bold = {**regular, "bold": True, "size": 14, "underline": True, "tracking": .25}
    runs = [dict(regular, start=0, end=4), dict(bold, start=4, end=11),
            dict(regular, start=11, end=len(content))]
    block = dict(text=content, runs=runs, selection=selection, width=160, height=245, leading=1.2, tracking=0,
                 align="left", rotation=0, origin=[50, 247], baseline_offset=9, original_lines=[[0, 9], [10, 29]])
    dispatch({**probe, "action": "text_edit", "output": str(target), "text_fonts": str(fonts),
              "text_edit": dict(font="Liberation Sans", size=12, block=block)})

    changed = dispatch({**probe, "input": str(target)})["text_page"]
    heading, first = (find_text(changed, phrase) for phrase in ("heading", "New"))
    assert heading["bold"] and heading["underline"] and heading["size"] == 14
    assert heading["block"]["tracking"] == .25
    assert not first["bold"] and tuple(first["glyphs"][0]["origin"]) == (50, 238)
    second = next(run for run in changed["objects"] if run["text"] == "Second line" and run["bounds"][0] < 190)
    assert tuple(second["glyphs"][0]["origin"]) == (60, 218)
    assert find_text(changed, "Original heading")["bounds"][0] > 210
    assert all(run["block"] and run["editable"] for run in (first, second, heading))


def check_strikethrough(folder, fonts):
    source, target, revised = (folder / f"strike-{name}.pdf" for name in ("source", "inserted", "revised"))
    fixture(source)
    original = source.read_bytes()
    word = "Přeškrtnutí"
    content = "Úvod " + word + " závěr"
    regular = dict(font="Liberation Sans", size=16, tracking=.35, color=0, bold=True)
    start, end = 5, 5+len(word)
    block = dict(text=content, align="left", width=265, height=110, leading=1.2,
                 tracking=.35, baseline_offset=15, origin=[35, 185], rotation=0,
                 runs=[dict(regular, start=0, end=start, underline=True),
                       dict(regular, start=start, end=end, strike=True, underline=True),
                       dict(regular, start=end, end=len(content))])
    request = dict(action="text_edit", input=str(source), output=str(target),
                   text_fonts=str(fonts), text_edit=dict(insert=True, size=16, block=block))
    dispatch(request)

    def decorations(path):
        from text_edit import decoration_rects, source_objects, strike_marks, text_tree, transform_point
        with pdf.Pdf.open(path) as document:
            assert not document.check_pdf_syntax()
            page = document.pages[0]
            _, shows = text_tree(page)
            runs = source_objects(page, shows)
            marks = []
            for run in runs:
                if run["strike"]:
                    operators, token, *_ = shows[run["block_token"]]
                    span = strike_marks(operators, token)
                    rects, _ = decoration_rects(operators, span.start-1)
                    for index in rects:
                        x, y, w, h = map(float, operators[index].operands)
                        if rects.start == span.start+2:
                            matrix = tuple(map(float, operators[span.start+1].operands))
                            x, y = transform_point(matrix, (x, y))
                        marks.append((x, y, w, h))
            return runs, marks

    initial, rectangles = decorations(target)
    run = next(run for run in initial if run["text"] == word)
    assert run["strike"] and run["bold"] and run["underline"]
    assert len(rectangles) == len(word)
    assert next(run for run in initial if run["text"] == "Úvod")["underline"]
    assert not next(run for run in initial if run["text"] == "závěr")["strike"]
    moved = folder / "strike-moved.pdf"
    dispatch(dict(action="object_edit", input=str(target), output=str(moved),
                  text_selection=[dict(token=run["block_token"], glyphs=list(range(len(run["glyphs"]))))],
                  object_edit=dict(operation="move_selection", delta=[15, -20], tokens=[])))
    moved_runs, moved_rectangles = decorations(moved)
    assert next(item for item in moved_runs if item["text"] == word)["strike"]
    for (x, y, width, height), actual in zip(rectangles, moved_rectangles, strict=True):
        assert all(abs(a-b) < .001 for a, b in zip(actual, (x+15, y-20, width, height)))

    scaled = folder / "strike-scaled.pdf"
    dispatch(dict(action="object_edit", input=str(target), output=str(scaled),
                  text_selection=[dict(token=run["block_token"], glyphs=list(range(len(run["glyphs"]))))],
                  object_edit=dict(operation="scale_selection", selection_scale=.8, anchor=[35, 185])))
    scaled_runs, scaled_rectangles = decorations(scaled)
    span = next(item for item in scaled_runs if item["text"] == word)
    assert span["strike"] and span["underline"] and span["block_token"]
    for (x, y, width, height), actual in zip(rectangles, scaled_rectangles, strict=True):
        desired = (x*.8, y*.8, width*.8, height*.8)  # Rectangles are relative to the authored frame origin.
        assert all(abs(a-b) < .001 for a, b in zip(actual, desired))

    rotated = folder / "strike-rotated.pdf"
    dispatch(dict(action="object_edit", input=str(target), output=str(rotated),
                  text_selection=[dict(token=run["block_token"], glyphs=list(range(len(run["glyphs"]))))],
                  object_edit=dict(operation="rotate_selection", selection_angle=90, anchor=[35, 185])))
    rotated_runs, rotated_rectangles = decorations(rotated)
    span = next(item for item in rotated_runs if item["text"] == word)
    assert span["strike"] and span["underline"] and span["block_token"]
    for (x, y, width, height), actual in zip(rectangles, rotated_rectangles, strict=True):
        assert all(abs(a-b) < .001 for a, b in zip(actual, (-y, x, width, height)))

    left, right = 3, 6
    glyphs = run["glyphs"]
    replacement = word[left:right]
    block = {**block, "text": replacement, "origin": [glyphs[left]["origin"][0], 185],
             "selection": [dict(token=run["block_token"], glyphs=list(range(left, right)))],
             "runs": [dict(regular, start=0, end=len(replacement), underline=True)]}
    dispatch({**request, "input": str(target), "output": str(revised),
              "text_edit": dict(size=16, block=block)})
    reopened, retained = decorations(revised)
    assert retained == rectangles[:left] + rectangles[right:]
    plain = next(run for run in reopened if run["text"] == replacement and not run["strike"])
    assert plain["bold"] and plain["underline"]
    assert abs(plain["glyphs"][0]["origin"][0] - glyphs[left]["origin"][0]) < .001
    assert next(run for run in reopened if run["text"] == "Úvod")["underline"]
    assert source.read_bytes() == original
    before_probe = dispatch(dict(action="object_probe", input=str(source)))["object_page"]["objects"]
    after_probe = dispatch(dict(action="object_probe", input=str(target)))["object_page"]["objects"]
    # Strikethrough stays attached to the text. Only the two existing-style
    # underlines are exposed as independent paths by the object probe.
    assert len(after_probe) == len(before_probe) + 2
    with pdfium.PdfDocument(source) as a, pdfium.PdfDocument(revised) as b:
        assert ImageChops.difference(read_page(a, 1)[1], read_page(b, 1)[1]).getbbox() is None



def check_scripts(folder, fonts):
    source, target, revised, invalid = (folder / f"script-{name}.pdf"
                                         for name in ("source", "inserted", "revised", "invalid"))
    fixture(source)
    original = source.read_bytes()
    content = "H2O x3"
    regular = dict(font="Liberation Sans", size=20, tracking=.35, color=0, bold=True)
    runs = [dict(regular, start=start, end=end, script=script) for start, end, script in
            ((0, 1, 0), (1, 2, -1), (2, 5, 0), (5, 6, 1))]
    runs[-1]["strike"] = True
    block = dict(text=content, align="left", width=140, height=140, leading=1.2,
                 tracking=.35, baseline_offset=18, origin=[180, 95], rotation=90, wrap=True,
                 runs=runs)
    request = dict(action="text_edit", input=str(source), output=str(target),
                   text_fonts=str(fonts), text_edit=dict(insert=True, size=20, block=block))
    dispatch(request)

    def frame(path):
        desc = dispatch(dict(action="text_probe", input=str(path)))["text_page"]
        return {run["text"]: run for run in desc["objects"] if run["block"]}

    inserted = frame(target)
    assert set(inserted) == {"H", "2", "O x", "3"}
    assert all(run["editable"] and run["bold"] for run in inserted.values())
    base = inserted["H"]["glyphs"][0]["origin"][0]
    for digit, kind, expected_rise in (("2", -1, -4.), ("3", 1, 6.4)):
        run = inserted[digit]
        assert run["script"] == kind and run["base_size"] == 20 and run["size"] == 15
        assert run["script_rise"] == expected_rise
        # A quarter turn maps positive rise to decreasing page X.
        assert abs(run["glyphs"][0]["origin"][0] + expected_rise - base) < .001
        assert run["block"]["row"] == inserted["H"]["block"]["row"]
    assert inserted["3"]["strike"] and "script" not in inserted["O x"]

    wrapped = folder / "script-wrapped.pdf"
    dispatch({**request, "output": str(wrapped), "text_edit": {
        "insert": True, "size": 20, "block": {**block, "width": 48}}})
    wrapped_runs = frame(wrapped)
    assert wrapped_runs["2"]["block"]["row"] == 0 and wrapped_runs["3"]["block"]["row"] == 1
    assert wrapped_runs["2"]["block"]["paragraph"] == wrapped_runs["3"]["block"]["paragraph"]

    full_frame = [dict(token=run["block_token"], glyphs=list(range(len(run["glyphs"]))))
                  for run in inserted.values()]
    replacement = [dict(run) for run in runs]
    replacement[-1]["script"] = 0
    dispatch({**request, "input": str(target), "output": str(revised), "text_edit": {
        "size": 20, "block": {**block, "selection": full_frame, "runs": replacement}}})
    reopened = frame(revised)
    assert reopened["2"]["script"] == -1 and reopened["2"]["glyphs"] == inserted["2"]["glyphs"]
    assert reopened["3"]["size"] == 20 and reopened["3"]["strike"] and "script" not in reopened["3"]
    assert abs(reopened["3"]["glyphs"][0]["origin"][0] - base) < .001
    assert source.read_bytes() == original
    with pdf.Pdf.open(revised) as document:
        assert not document.check_pdf_syntax()
    with pdfium.PdfDocument(source) as a, pdfium.PdfDocument(revised) as b:
        assert ImageChops.difference(read_page(a, 1)[1], read_page(b, 1)[1]).getbbox() is None

    replacement[-1]["script"] = 2
    try:
        dispatch({**request, "output": str(invalid), "text_edit": {
            "insert": True, "size": 20, "block": {**block, "runs": replacement}}})
    except UserError:
        assert not invalid.exists()
    else:
        raise AssertionError("Invalid script format was written.")


def check_small_caps(folder, fonts):
    from io import BytesIO
    import shutil

    from fontTools.feaLib.builder import addOpenTypeFeaturesFromString
    from fontTools.ttLib import TTFont

    from block_fonts import block_face, embed_face, small_cap_glyphs
    from embedded_fonts import embedded_truetype, unicode_codes
    from text_edit import show_items, text_tree

    local_fonts = folder / "small-caps-fonts"
    local_fonts.mkdir()
    font_path = local_fonts / "LiberationSans-Regular.ttf"
    shutil.copyfile(fonts / font_path.name, font_path)
    with TTFont(font_path) as font:
        # Deliberately distinctive substitutions with a supported default
        # Latin feature. The b is left alone to exercise synthetic fallback.
        addOpenTypeFeaturesFromString(font, """
            languagesystem latn dflt;
            lookup caps useExtension { sub a by A; sub ccaron by Ccaron; } caps;
            feature smcp { lookup caps; } smcp;
        """)
        font.save(font_path)

    # Older app PDFs may use a complete font but include only lowercase
    # characters in the PDF mapping. The uppercase fallback still exists.
    with pdf.Pdf.new() as document:
        page = document.add_blank_page()
        face = block_face("Liberation Sans", {}, fonts)
        name, _ = embed_face(document, page, face, ["b"])
        embedded_font = page.Resources.Font[name]
        alias, _, data = embedded_truetype(embedded_font, unicode_codes(embedded_font))
        # A condensed screen copy keeps the writer's character map, ID,
        # advances and outlines without the original grid-fitting program.
        codes = unicode_codes(embedded_font)
        writer = embedded_truetype(embedded_font, codes, .73)
        screen = embedded_truetype(embedded_font, codes, .73, screen=True)
        assert writer[:2] == screen[:2]
        with TTFont(BytesIO(writer[2])) as saved, TTFont(BytesIO(screen[2])) as live:
            assert saved.getBestCmap() == live.getBestCmap()
            assert saved["hmtx"].metrics == live["hmtx"].metrics
            assert not {"fpgm", "prep", "cvt "}.intersection(live.keys())
            for key in live.getGlyphOrder():
                assert not getattr(live["glyf"][key], "program", None)
                assert saved["glyf"][key].getCoordinates(saved["glyf"])[0] == live["glyf"][key].getCoordinates(live["glyf"])[0]
        recovered = block_face(alias, {}, fonts, data)
        assert small_cap_glyphs(recovered, "b")["b"].glyph == "B"

    source, target, revised = (folder / f"small-caps-{name}.pdf" for name in ("source", "inserted", "revised"))
    fixture(source)
    original = source.read_bytes()
    content = "aA čab"
    normal = dict(font="Liberation Sans", size=20, tracking=.3, color=0)
    block = dict(text=content, align="left", width=135, height=125, leading=1.2,
                 tracking=.3, baseline_offset=18, origin=[35, 185], rotation=0, wrap=True,
                 runs=[dict(normal, start=0, end=1), dict(normal, start=1, end=6, small_caps=True)])
    request = dict(action="text_edit", input=str(source), output=str(target),
                   text_fonts=str(local_fonts), text_edit=dict(insert=True, size=20, block=block))
    dispatch(request)

    probe = dict(action="text_probe", input=str(target))
    description = dispatch(probe)["text_page"]
    runs = [run for run in description["objects"] if run["block"]]
    assert [run["text"] for run in runs] == ["a", "A ča", "b"], runs
    assert [run.get("small_caps", False) for run in runs] == [False, True, True]
    assert runs[1]["size"] == 20 and runs[2]["size"] == 16 and runs[2]["base_size"] == 20
    assert all(run["editable"] for run in runs)
    aliases = {run["face"] for run in runs}
    assert len(aliases) == 1
    alias = aliases.pop()
    assert alias in description["fonts"]

    def painted_glyphs(path, spans):
        painted = []
        with pdf.Pdf.open(path) as document:
            assert not document.check_pdf_syntax()
            page = document.pages[0]
            _, shows = text_tree(page)
            for run in spans:
                operators, index, state, *_ = shows[run["block_token"]]
                font = state[0].DescendantFonts[0]
                mapping = font.CIDToGIDMap.read_bytes()
                with TTFont(BytesIO(font.FontDescriptor.FontFile2.read_bytes())) as embedded:
                    codes = b"".join(bytes(value) for value in show_items(operators[index-1])
                                     if isinstance(value, pdf.String))
                    for start in range(0, len(codes), 2):
                        cid = int.from_bytes(codes[start:start+2], "big")
                        painted.append(embedded.getGlyphName(int.from_bytes(mapping[2*cid:2*cid+2], "big")))
        return painted

    assert painted_glyphs(target, runs) == ["a", "A", "space", "Ccaron", "A", "B"]
    selection = [dict(token=run["block_token"], glyphs=list(range(len(run["glyphs"])))) for run in runs]
    dispatch({**request, "input": str(target), "output": str(revised), "text_fonts": str(fonts), "text_edit": {
        "size": 20, "block": {**block, "selection": selection,
                               "runs": [dict(normal, font=alias, start=0, end=len(content))]}}})
    reopened = [run for run in dispatch({**probe, "input": str(revised)})["text_page"]["objects"] if run["block"]]
    assert len(reopened) == 1 and reopened[0]["text"] == content and reopened[0]["size"] == 20
    assert not reopened[0].get("small_caps", False)
    assert painted_glyphs(revised, reopened) == ["a", "A", "space", "ccaron", "a", "b"]
    assert source.read_bytes() == original


def check_baseline_shift(folder, fonts):
    source, target, revised, invalid = (folder / f"baseline-{name}.pdf"
                                         for name in ("source", "inserted", "revised", "invalid"))
    fixture(source)
    original = source.read_bytes()
    content = "ArčK"
    style = dict(font="Liberation Sans", size=20, tracking=.3, color=0)
    runs = [dict(style, start=0, end=1, baseline_shift=5.5),
            dict(style, start=1, end=2, baseline_shift=-3.25, underline=True),
            dict(style, start=2, end=3, baseline_shift=-6.4, script=1, small_caps=True),
            dict(style, start=3, end=4)]
    block = dict(text=content, align="left", width=140, height=140, leading=1.2,
                 tracking=.3, baseline_offset=18, origin=[180, 95], rotation=90, wrap=True,
                 runs=runs)
    request = dict(action="text_edit", input=str(source), output=str(target),
                   text_fonts=str(fonts), text_edit=dict(insert=True, size=20, block=block))
    dispatch(request)

    def frame(path):
        desc = dispatch(dict(action="text_probe", input=str(path)))["text_page"]
        return {run["text"]: run for run in desc["objects"] if run["block"]}

    inserted = frame(target)
    assert set(inserted) == set(content)
    assert all(run["editable"] for run in inserted.values())
    base = inserted["K"]["glyphs"][0]["origin"][0]
    for char, shift, total in (("A", 5.5, 5.5), ("r", -3.25, -3.25), ("č", -6.4, 0)):
        run = inserted[char]
        assert run["baseline_shift"] == shift
        # A quarter turn maps positive rise to decreasing page X.
        assert abs(run["glyphs"][0]["origin"][0] + total - base) < .001
        assert run["block"]["row"] == inserted["K"]["block"]["row"]
    assert inserted["r"]["underline"] and inserted["r"]["size"] == 20
    scripted = inserted["č"]
    assert scripted["script"] == 1 and scripted["script_rise"] == 6.4 and scripted["small_caps"]
    assert abs(scripted["size"] - 12) < .001 and abs(scripted["base_size"] - 20) < .001

    replacement = [dict(run) for run in runs]
    replacement[1]["baseline_shift"] = 0
    selection = [dict(token=run["block_token"], glyphs=list(range(len(run["glyphs"]))))
                 for run in inserted.values()]
    dispatch({**request, "input": str(target), "output": str(revised), "text_edit": {
        "size": 20, "block": {**block, "selection": selection, "runs": replacement}}})
    reopened = frame(revised)
    assert reopened["A"]["glyphs"] == inserted["A"]["glyphs"] and reopened["A"]["baseline_shift"] == 5.5
    assert "baseline_shift" not in reopened["r"] and reopened["r"]["underline"]
    assert abs(reopened["r"]["glyphs"][0]["origin"][0] - base) < .001
    assert reopened["č"]["baseline_shift"] == -6.4 and reopened["č"]["script"] == 1
    assert source.read_bytes() == original
    with pdf.Pdf.open(revised) as document:
        assert not document.check_pdf_syntax()
    with pdfium.PdfDocument(source) as a, pdfium.PdfDocument(revised) as b:
        assert ImageChops.difference(read_page(a, 1)[1], read_page(b, 1)[1]).getbbox() is None

    replacement[0]["baseline_shift"] = 20.05
    try:
        dispatch({**request, "output": str(invalid), "text_edit": {
            "insert": True, "size": 20, "block": {**block, "runs": replacement}}})
    except UserError:
        assert not invalid.exists()
    else:
        raise AssertionError("Invalid baseline shift was written.")


def check_character_width(folder, fonts):
    from block_fonts import block_face

    source, target, revised, invalid = (folder / f"char-width-{name}.pdf"
                                         for name in ("source", "inserted", "revised", "invalid"))
    fixture(source)
    original = source.read_bytes()
    content = "MM MM MM"
    style = dict(font="Liberation Sans", size=20, tracking=1.5, color=0)
    runs = [dict(style, start=0, end=3, horizontal_scale=75, underline=True),
            dict(style, start=3, end=6, horizontal_scale=150, baseline_shift=3),
            dict(style, start=6, end=8)]
    block = dict(text=content, align="left", width=160, height=140, leading=1.2,
                 tracking=1.5, baseline_offset=18, origin=[180, 95], rotation=90, wrap=True,
                 runs=runs)
    request = dict(action="text_edit", input=str(source), output=str(target),
                   text_fonts=str(fonts), text_edit=dict(insert=True, size=20, block=block))
    dispatch(request)

    def frame(path):
        desc = dispatch(dict(action="text_probe", input=str(path)))["text_page"]
        return desc, [run for run in desc["objects"] if run["block"]]

    nominal_advance = block_face("Liberation Sans", {}, fonts).widths["M"] * .02
    desc, spans = frame(target)
    assert len(spans) == 3 and all(run["editable"] for run in spans)
    assert {run["block"]["width"] for run in spans} == {160}
    aliases = {run["face"] for run in spans}
    assert len(aliases) == 1
    alias = aliases.pop()
    assert alias in desc["fonts"]
    for run, scale in zip(spans, (75, 150, 100)):
        assert run.get("horizontal_scale", 100) == scale
        assert run["text"] == "MM" and run["size"] == 20
        assert abs(run["tracking"] - 1.5) < .001
        # With the frame turned by 90°, advance goes along the PDF Y axis.
        first, second = run["glyphs"][:2]
        assert abs(second["origin"][1] - first["origin"][1] - nominal_advance*scale/100 - 1.5) < .001
    assert spans[0]["underline"] and spans[1]["baseline_shift"] == 3

    selection = [dict(token=run["block_token"], glyphs=list(range(len(run["glyphs"])))) for run in spans]
    changed = [dict(run, font=alias) for run in runs]
    changed[1]["horizontal_scale"] = 100
    dispatch({**request, "input": str(target), "output": str(revised), "text_edit": {
        "size": 20, "block": {**block, "selection": selection, "runs": changed}}})
    _, reopened = frame(revised)
    assert reopened[0]["glyphs"] == spans[0]["glyphs"]
    assert reopened[1]["baseline_shift"] == 3 and "horizontal_scale" not in reopened[1]
    first, second = reopened[1]["glyphs"][:2]
    assert abs(second["origin"][1] - first["origin"][1] - nominal_advance - 1.5) < .001
    assert source.read_bytes() == original
    with pdf.Pdf.open(revised) as document:
        assert not document.check_pdf_syntax()
        assert {75, 100} <= {float(args[0]) for args, op in pdf.parse_content_stream(document.pages[0]) if str(op) == "Tz"}
        assert all(run.get("horizontal_scale", 100) != 150 for run in reopened)

    for scale, expected in ((75, [3, 1]), (150, [1, 1, 1, 1])):
        wrapped = folder / f"char-width-wrap-{scale}.pdf"
        dispatch({**request, "output": str(wrapped), "text_edit": {
            "insert": True, "size": 20, "block": {**block, "width": 45, "text": "MMMM",
                "runs": [dict(style, start=0, end=4, horizontal_scale=scale)]}}})
        _, wrapped_runs = frame(wrapped)
        assert [len(run["text"]) for run in wrapped_runs] == expected

    changed[0] = dict(style, start=0, end=3, horizontal_scale=200.05)
    try:
        dispatch({**request, "output": str(invalid), "text_edit": {
            "insert": True, "size": 20, "block": {**block, "runs": changed}}})
    except UserError:
        assert not invalid.exists()
    else:
        raise AssertionError("Invalid character scale was written.")


def check_word_spacing(folder, fonts):
    from block_fonts import block_face

    source, target, revised, invalid = (folder / f"word-space-{name}.pdf"
                                         for name in ("source", "inserted", "revised", "invalid"))
    fixture(source)
    original = source.read_bytes()
    content = "A B C D"
    style = dict(font="Liberation Sans", size=20, tracking=1.5, color=0)
    runs = [dict(style, start=0, end=4, horizontal_scale=150, word_spacing=7.25, underline=True),
            dict(style, start=4, end=7, horizontal_scale=75, word_spacing=-2.5)]
    block = dict(text=content, align="left", width=160, height=140, leading=1.2, tracking=1.5,
                 baseline_offset=18, origin=[180, 95], rotation=90, wrap=True, runs=runs)
    request = dict(action="text_edit", input=str(source), output=str(target),
                   text_fonts=str(fonts), text_edit=dict(insert=True, size=20, block=block))
    dispatch(request)

    def frame(path):
        desc = dispatch(dict(action="text_probe", input=str(path)))["text_page"]
        return [run for run in desc["objects"] if run["block"]]

    def spacing(run, glyph):
        widths = block_face("Liberation Sans", {}, fonts).widths
        scale = run["horizontal_scale"]/100
        displayed = run["glyphs"][2]["origin"][1] - run["glyphs"][0]["origin"][1]
        return displayed - (widths[glyph] + widths[" "])*.02*scale - 3

    before = frame(target)
    assert [run["text"] for run in before] == ["A B", "C D"]
    assert all(run["editable"] for run in before)
    assert before[0]["underline"]
    for run, glyph, expected in zip(before, "AC", (7.25, -2.5)):
        assert run["word_spacing"] == expected
        assert abs(spacing(run, glyph) - expected) < .001

    selection = [dict(token=run["block_token"], glyphs=list(range(len(run["glyphs"])))) for run in before]
    changed = [dict(run, font=source_run["face"]) for run, source_run in zip(runs, before)]
    changed[1]["word_spacing"] = 0
    dispatch({**request, "input": str(target), "output": str(revised), "text_edit": {
        "size": 20, "block": {**block, "selection": selection, "runs": changed}}})
    reopened = frame(revised)
    assert reopened[0]["glyphs"] == before[0]["glyphs"]
    assert reopened[1].get("word_spacing", 0) == 0
    assert abs(spacing(reopened[1], "C")) < .001
    assert all(run["tracking"] == 1.5 for run in reopened)
    assert source.read_bytes() == original
    with pdf.Pdf.open(revised) as document:
        assert not document.check_pdf_syntax()
        assert any(str(op) == "TJ" for _, op in pdf.parse_content_stream(document.pages[0]))

    for gap, rows in ((0, [0, 0, 0]), (15.5, [0, 0, 1])):
        tight = folder / f"word-space-wrap-{gap}.pdf"
        separate = [dict(style, start=index, end=index+1, word_spacing=gap if index == 1 else 0,
                         horizontal_scale=75 if index == 1 else 100) for index in range(3)]
        dispatch({**request, "output": str(tight), "text_edit": {
            "insert": True, "size": 20, "block": {**block, "width": 40, "text": "A B", "runs": separate}}})
        spans = frame(tight)
        assert [run["block"]["row"] for run in spans] == rows
        assert "".join(glyph["text"] for run in spans for glyph in run["glyphs"]) == "A B"
        assert spans[1].get("word_spacing", 0) == gap and spans[1]["editable"]

    changed[0]["word_spacing"] = 40.1
    try:
        dispatch({**request, "output": str(invalid), "text_edit": {
            "insert": True, "size": 20, "block": {**block, "runs": changed}}})
    except UserError:
        assert not invalid.exists()
    else:
        raise AssertionError("Invalid word spacing was written.")


def check_justified_frame(folder, fonts):
    from block_fonts import block_face

    source, left, justified, reopened = (folder / f"justify-{name}.pdf"
                                         for name in ("source", "left", "block", "reopened"))
    fixture(source)
    original = source.read_bytes()
    content = "A  B C " + "M"*12 + "\nD E\n\nF G"
    style = dict(font="Liberation Sans", size=12, tracking=.35, color=0)
    runs = [dict(style, start=0, end=3, horizontal_scale=125, word_spacing=1.75, underline=True),
            dict(style, start=3, end=7, horizontal_scale=75, word_spacing=-.5, strike=True),
            dict(style, start=7, end=len(content))]
    block = dict(text=content, align="justify", width=124, height=140, leading=1.2, tracking=.35,
                 baseline_offset=10.8, origin=[180, 95], rotation=90, wrap=True, runs=runs)
    request = dict(action="text_edit", input=str(source), text_fonts=str(fonts))
    for path, alignment in ((left, "left"), (justified, "justify")):
        dispatch({**request, "output": str(path), "text_edit": {
            "insert": True, "size": 12, "block": {**block, "align": alignment}}})

    def frame(path):
        desc = dispatch(dict(action="text_probe", input=str(path)))["text_page"]
        return [run for run in desc["objects"] if run["block"]]

    def origins(spans, row):
        return [glyph["origin"][1] for run in spans if run["block"]["row"] == row
                for glyph in run["glyphs"] if glyph["text"] != " "]

    natural, aligned = frame(left), frame(justified)
    assert all(run["editable"] for run in aligned)
    assert {run["block"]["alignment"] for run in aligned} == {3}
    assert [(run["block"]["row"], run["block"]["paragraph"]) for run in aligned] == [
        (0, 0), (0, 0), (1, 0), (2, 1), (4, 3)]
    assert all(run["block"]["word_wrap"] == (run["block"]["row"] == 0) for run in aligned)
    assert ["".join(glyph["text"] for glyph in run["glyphs"]) for run in aligned[:2]] == ["A  ", "B C "]
    assert aligned[0]["word_spacing"] == 1.75 and aligned[1]["word_spacing"] == -.5
    before, after = origins(natural, 0), origins(aligned, 0)
    assert len(before) == len(after) == 3
    assert abs(after[0]-before[0]) < .001
    assert after[1]-before[1] > 10
    assert abs((after[2]-before[2]) - 2*(after[1]-before[1])) < .001
    final_c = block_face("Liberation Sans", {}, fonts).widths["C"]*.012*.75
    assert abs((after[2]+final_c)-after[0]-block["width"]) < .001
    for row in (1, 2, 4):
        assert origins(natural, row) == origins(aligned, row)

    selection = [dict(token=run["block_token"], glyphs=list(range(len(run["glyphs"])))) for run in aligned]
    changed = [dict(run, font=source_run["face"]) for run, source_run in zip(runs, aligned)]
    dispatch({**request, "input": str(justified), "output": str(reopened), "text_edit": {
        "size": 12, "block": {**block, "selection": selection, "runs": changed}}})
    saved = frame(reopened)
    assert [run["glyphs"] for run in saved] == [run["glyphs"] for run in aligned]
    with pdf.Pdf.open(reopened) as document:
        assert not document.check_pdf_syntax()
    assert source.read_bytes() == original


def check_paragraph_spacing(folder, fonts):
    source, plain, target, revised, invalid = (folder / f"paragraph-gaps-{name}.pdf"
                                               for name in ("source", "plain", "inserted", "revised", "invalid"))
    fixture(source)
    original = source.read_bytes()
    content = "A B C " + "M"*12 + "\n\nD E\n"
    style = dict(font="Liberation Sans", size=12, tracking=0, color=0)
    gaps = [dict(before=6.25, after=9), dict(before=3.5, after=4), {}, dict(before=6)]
    block = dict(text=content, align="justify", width=124, height=140, leading=1.2, tracking=0,
                 baseline_offset=10.8, origin=[180, 95], rotation=90, wrap=True,
                 runs=[dict(style, start=0, end=len(content))])
    request = dict(action="text_edit", input=str(source), text_fonts=str(fonts))
    for path, spacing in ((plain, {}), (target, dict(paragraph_spacing=gaps))):
        dispatch({**request, "output": str(path), "text_edit": {
            "insert": True, "size": 12, "block": {**block, **spacing}}})

    def frame(path):
        result = dispatch(dict(action="text_probe", input=str(path)))["text_page"]
        return [run for run in result["objects"] if run["block"]]

    base, moved = frame(plain), frame(target)
    assert [r["text"] for r in moved] == ["A B C", "M"*12, "D E"]
    assert "paragraph_spacing" not in base[0]["block"]
    assert moved[0]["block"]["baseline_offset"] == 10.8
    expected = [dict(before=item.get("before", 0), after=item.get("after", 0)) for item in gaps]
    assert moved[0]["block"]["paragraph_spacing"] == expected
    assert all("paragraph_spacing" not in run["block"] for run in moved[1:])
    for natural, expanded, offset in zip(base, moved, (6.25, 6.25, 22.75)):
        x, y = natural["glyphs"][0]["origin"]
        after_x, after_y = expanded["glyphs"][0]["origin"]
        assert abs(after_x-x-offset) < .001 and after_y == y

    selection = [dict(token=run["block_token"], glyphs=list(range(len(run["glyphs"])))) for run in moved]
    dispatch({**request, "input": str(target), "output": str(revised), "text_edit": {
        "size": 12, "block": {**block, "selection": selection, "paragraph_spacing": expected}}})
    assert [r["glyphs"] for r in frame(revised)] == [r["glyphs"] for r in moved]
    assert frame(revised)[0]["block"]["paragraph_spacing"] == expected
    with pdf.Pdf.open(revised) as document:
        assert not document.check_pdf_syntax()
    assert source.read_bytes() == original

    for wrong, height in (([{**gaps[0], "before": -.1}, *gaps[1:]], 140),
                          ([*gaps[:3], dict(after=121)], 140), (gaps[:3], 140), (gaps, 54)):
        try:
            dispatch({**request, "output": str(invalid), "text_edit": {
                "insert": True, "size": 12, "block": {**block, "paragraph_spacing": wrong, "height": height}}})
        except UserError:
            assert not invalid.exists()
        else:
            raise AssertionError("Invalid paragraph spacing was written.")


def check_paragraph_indents(folder, fonts):
    source, target, revised, invalid = (folder / f"paragraph-indents-{name}.pdf"
                                         for name in ("source", "inserted", "revised", "invalid"))
    fixture(source)
    original = source.read_bytes()
    content = "AAA BBB CCC DDD EEE FFF GGG HHH\n\nIII JJJ"
    style = dict(font="Liberation Mono", size=12, tracking=0, color=0)
    formats = [dict(left=20, right=30, first=-8.5, before=5),
               dict(left=7, right=8, first=-2),
               dict(left=10, right=12, first=6)]
    block = dict(text=content, align="justify", width=155, height=150, leading=1.2, tracking=0,
                 baseline_offset=10.8, origin=[180, 95], rotation=90, wrap=True,
                 paragraph_spacing=formats, runs=[dict(style, start=0, end=len(content))])
    request = dict(action="text_edit", input=str(source), text_fonts=str(fonts))
    dispatch({**request, "output": str(target), "text_edit": {"insert": True, "size": 12, "block": block}})

    def frame(path):
        desc = dispatch(dict(action="text_probe", input=str(path)))["text_page"]
        return [r for r in desc["objects"] if r["block"]]

    runs = frame(target)
    assert [r["text"] for r in runs] == ["AAA BBB CCC DDD", "EEE FFF GGG", "HHH", "III JJJ"]
    assert [r["block"]["paragraph"] for r in runs] == [0, 0, 0, 2]
    for r, inset in zip(runs, (11.5, 20, 20, 16)):
        assert abs(r["glyphs"][0]["origin"][1] - (95+inset)) < .001
    for r in runs[:2]:
        last = next(g for g in reversed(r["glyphs"]) if g["text"] != " ")
        assert abs(last["origin"][1] + 7.2 - (95+155-30)) < .001
    expected = [{**dict(before=0., after=0.), **item} for item in formats]
    assert runs[0]["block"]["paragraph_spacing"] == expected

    selected = [dict(token=r["block_token"], glyphs=list(range(len(r["glyphs"])))) for r in runs]
    result = dispatch({**request, "input": str(target), "output": str(revised), "text_edit": {
        "size": 12, "block": {**block, "selection": selected, "paragraph_spacing": expected}}})
    reopened_runs = frame(revised)
    assert [r["glyphs"] for r in reopened_runs] == [r["glyphs"] for r in runs]
    assert reopened_runs[0]["block"]["paragraph_spacing"] == expected
    assert {run["block"]["id"] for run in reopened_runs} == {result["written_text_block"]}
    with pdf.Pdf.open(revised) as document:
        assert not document.check_pdf_syntax()
    assert source.read_bytes() == original

    grown = folder / "paragraph-indents-scaled.pdf"
    pivot, factor = (180, 95), 1.2
    dispatch(dict(action="object_edit", input=str(target), output=str(grown), text_selection=selected,
                  object_edit=dict(operation="scale_selection", selection_scale=factor, anchor=list(pivot))))
    scaled = frame(grown)
    assert len(scaled) == len(runs)
    assert scaled[0]["block"]["paragraph_spacing"] == [
        {key: round(value*factor, 2) for key, value in layout.items()} for layout in expected]
    for before, after in zip(runs, scaled):
        assert after["editable"] and after["text"] == before["text"]
        assert after["block"]["origin"] == pivot and after["block"]["width"] == 186
        assert abs(after["matrix"][1]-factor) < .001
        for glyph, actual in zip(before["glyphs"], after["glyphs"]):
            desired = tuple(anchor + (value-anchor)*factor for value, anchor in zip(glyph["origin"], pivot))
            assert all(abs(a-b) < .02 for a, b in zip(actual["origin"], desired))
    reopened = folder / "paragraph-indents-scaled-reopened.pdf"
    grown_selection = [dict(token=r["block_token"], glyphs=list(range(len(r["glyphs"])))) for r in scaled]
    new_size = block["runs"][0]["size"]*factor
    grown_edit = {**block, "width": scaled[0]["block"]["width"],
                  "baseline_offset": scaled[0]["block"]["baseline_offset"],
                  "paragraph_spacing": scaled[0]["block"]["paragraph_spacing"],
                  "runs": [{**block["runs"][0], "size": new_size}], "selection": grown_selection}
    dispatch({**request, "input": str(grown), "output": str(reopened),
              "text_edit": {"size": new_size, "block": grown_edit}})
    reread = frame(reopened)
    assert [r["text"] for r in reread] == [r["text"] for r in scaled]
    for run, prior in zip(reread, scaled):
        for glyph, before in zip(run["glyphs"], prior["glyphs"], strict=True):
            assert all(abs(a-b) < .02 for a, b in zip(glyph["origin"], before["origin"]))

    rotated, edited = (folder / f"paragraph-indents-{suffix}.pdf" for suffix in ("rotated", "rotated-edited"))
    dispatch(dict(action="object_edit", input=str(target), output=str(rotated), text_selection=selected,
                  object_edit=dict(operation="rotate_selection", selection_angle=37.25, anchor=[180, 95])))
    turned = frame(rotated)
    assert [r["text"] for r in turned] == [r["text"] for r in runs]
    saved = turned[0]["block"]
    assert saved["rotation"] == 127.25 and saved["origin"] == (180, 95)
    assert saved["paragraph_spacing"] == expected
    tokens = [dict(token=r["block_token"], glyphs=list(range(len(r["glyphs"])))) for r in turned]
    dispatch({**request, "input": str(rotated), "output": str(edited), "text_edit": {
        "size": 12, "block": {**block, "selection": tokens, "rotation": saved["rotation"]}}})
    for after, before in zip(frame(edited), turned, strict=True):
        assert after["text"] == before["text"] and after["block"]["rotation"] == 127.25
        for glyph, rotated_glyph in zip(after["glyphs"], before["glyphs"], strict=True):
            assert all(abs(a-b) < .02 for a, b in zip(glyph["origin"], rotated_glyph["origin"]))

    for bad_indent in (dict(left=-1), dict(first=120), dict(left=150, right=8), dict(left=20, first=108, right=30)):
        try:
            dispatch({**request, "output": str(invalid), "text_edit": {
                "insert": True, "size": 12, "block": {**block, "paragraph_spacing": [bad_indent, *formats[1:]]}}})
        except UserError:
            assert not invalid.exists()
        else:
            raise AssertionError("Invalid paragraph indentation was written.")


def check_embedded_subset(folder, fonts):
    from io import BytesIO
    from fontTools.ttLib import TTFont

    source, target = folder / "subset-catalog.pdf", folder / "subset-edited.pdf"
    catalog_fixture(source, fonts)
    with pdf.Pdf.open(source, allow_overwriting_input=True) as document:
        page = document.pages[0]
        font = next(iter(page.Resources.Font.items()))[1]
        file = font.DescendantFonts[0].FontDescriptor.FontFile2
        with TTFont(BytesIO(file.read_bytes())) as face:
            for table in ("OS/2", "name", "post"):
                del face[table]
            data = BytesIO()
            face.save(data)
        file.write(data.getvalue())
        document.save(source)

    probe = dict(action="text_probe", input=str(source))
    description = dispatch(probe)["text_page"]
    row = next(run for run in description["objects"] if "002610699" in run["text"] and len(run["glyphs"]) > 30)
    assert row["face"] in description["fonts"], description["fonts"]
    before = "".join(glyph["text"] for glyph in row["glyphs"])
    cell = before.index("bez zdroje, chrom")
    value = "bez zdroje"
    run = dict(font=row["face"], color=0, size=10, tracking=0, start=0, end=len(value))
    block = dict(text=value, runs=[run], width=125, height=80, align="left", rotation=0, origin=[233, 195],
                 baseline_offset=9, leading=1.2, tracking=0,
                 selection=[dict(token=row["block_token"], glyphs=list(range(cell, cell+len("bez zdroje, chrom"))))])
    dispatch({**probe, "action": "text_edit", "output": str(target), "text_fonts": str(fonts),
              "text_edit": dict(size=10, block=block)})
    changed = dispatch({**probe, "input": str(target)})["text_page"]
    saved = find_text(changed, value)
    assert saved["font"] == "LiberationSans" and saved["face"] in changed["fonts"]
    after = next(glyph["origin"] for run in changed["objects"] for index, glyph in enumerate(run["glyphs"])
                 if "".join(g["text"] for g in run["glyphs"][index:]) == "17030")
    assert all(abs(x-y) < .001 for x, y in zip(after, row["glyphs"][before.index("17030")]["origin"]))


def check_positioned_move(folder):
    source, result, invalid = (folder / name for name in ("move-source.pdf", "moved.pdf", "move-invalid.pdf"))
    with pdf.Pdf.new() as document:
        font = document.make_indirect(pdf.Dictionary(Type=pdf.Name.Font, Subtype=pdf.Name.Type1,
                                                    BaseFont=pdf.Name.Helvetica))
        form = document.make_stream(b"BT /F 14 Tf 12 30 Td (XY) Tj ET", Type=pdf.Name.XObject,
                                    Subtype=pdf.Name.Form, BBox=pdf.Array([0, 0, 100, 80]),
                                    Resources=pdf.Dictionary(Font=pdf.Dictionary(F=font)))
        page = document.add_blank_page(page_size=(400, 400))
        page.Resources = pdf.Dictionary(Font=pdf.Dictionary(F=font), XObject=pdf.Dictionary(Fm=form))
        page.Contents = document.make_stream(
            b"0.1 0.2 0.3 rg BT /F 20 Tf 85 Tz 3 Ts 1 0 0 1 50 300 Tm [(AB) -200 (CD)] TJ (EF) Tj ET "
            b"0 1 0 rg 70 160 45 20 re f "
            b"q 1 0 0 1 100 70 cm /Fm Do Q q 1 0 0 1 210 70 cm /Fm Do Q")
        document.save(source)
    original = source.read_bytes()

    def text(path):
        return dispatch(dict(action="text_probe", input=str(path)))["text_page"]["objects"]

    def graphics(path):
        return dispatch(dict(action="object_probe", input=str(path)))["object_page"]["objects"]

    before, objects = text(source), graphics(source)
    nested = next(item for item in before if item["text"] == "XY")
    chosen = [dict(token=before[0]["block_token"], glyphs=[1, 2]),
              dict(token=nested["block_token"], glyphs=[0, 1])]
    delta = [17, -26]
    req = dict(action="object_edit", input=str(source), output=str(result), text_selection=chosen,
               object_edit=dict(operation="move_selection", delta=delta, tokens=[objects[0]["token"], objects[1]["token"]]))
    dispatch(req)
    after = text(result)
    assert all(run["fill"] == before[0]["fill"] for run in after if any(g["text"] in "ABCDEF" for g in run["glyphs"]))
    old = {g["text"]: g["origin"] for run in before for g in run["glyphs"] if g["text"] in "ABCDEF"}
    new = {g["text"]: g["origin"] for run in after for g in run["glyphs"] if g["text"] in "ABCDEF"}
    for char, origin in old.items():
        offset = delta if char in "BC" else (0, 0)
        assert all(abs(new[char][i]-origin[i]-offset[i]) < .002 for i in range(2)), (char, old, new)
    # Text inside a selected Form follows the Form once, with its other instance untouched.
    for char in "XY":
        starts = sorted(g["origin"] for run in before for g in run["glyphs"] if g["text"] == char)
        ends = sorted(g["origin"] for run in after for g in run["glyphs"] if g["text"] == char)
        assert all(abs(ends[0][i]-starts[0][i]-delta[i]) < .002 for i in range(2))
        assert ends[1] == starts[1]
    for index, item in enumerate(graphics(result)):
        offset = delta if index < 2 else (0, 0)
        assert all(abs(item["bounds"][i]-objects[index]["bounds"][i]-offset[i % 2]) < .002 for i in range(4))
    try:
        dispatch({**req, "output": str(invalid), "text_selection": [dict(token=0, glyphs=[0])]})
    except UserError:
        assert not invalid.exists() or not invalid.stat().st_size
    else:
        raise AssertionError("A partially invalid mixed move may not publish a draft")
    assert source.read_bytes() == original

def check_sheared_frame_reopens(folder, fonts):
    source, authored, scaled, edited = (folder / f"frame-edge-{name}.pdf"
                                        for name in ("source", "author", "scaled", "edit"))
    with pdf.Pdf.new() as document:
        document.add_blank_page(page_size=(520, 620))
        document.save(source)

    def runs(path):
        return dispatch(dict(action="text_probe", input=str(path)))["text_page"]["objects"]

    content = "Wide WORD"
    style = dict(start=0, end=len(content), font="Liberation Sans", size=18, tracking=1, color=0, underline=True)
    frame = dict(text=content, align="left", width=142, height=180, leading=1.2, tracking=1,
                 baseline_offset=16.2, origin=[90, 390], rotation=30, wrap=True,
                 paragraph_spacing=[dict(left=8, before=5, after=7)], runs=[style])
    request = dict(action="text_edit", text_fonts=str(fonts))
    dispatch({**request, "input": str(source), "output": str(authored),
              "text_edit": dict(insert=True, size=18, block=frame)})
    before, = runs(authored)
    base = dict(action="object_edit", input=str(authored), output=str(scaled),
                text_selection=[dict(token=before["block_token"], glyphs=list(range(len(before["glyphs"]))))])
    dispatch({**base, "object_edit": dict(operation="scale_selection", selection_scales=[1.6, 1], anchor=frame["origin"])})
    after, = runs(scaled)
    saved = after["block"]
    assert after["editable"] and after["underline"] and after["text"] == content
    a,b,c,d,_,_ = after["matrix"]
    horizontal = (a*a+b*b)**.5
    vertical = (a*d-b*c)/horizontal
    assert abs(saved["width"] - frame["width"]*horizontal) < .01
    assert abs(saved["baseline_offset"] - frame["baseline_offset"]*vertical) < .01
    metrics = saved["paragraph_spacing"][0]
    assert abs(metrics["left"]-8*horizontal) < .05 and abs(metrics["before"]-5*vertical) < .05
    assert abs(saved["shear"]) > .1
    for first, last in zip(before["glyphs"], after["glyphs"], strict=True):
        x,y = first["origin"]
        assert abs(last["origin"][0] - (90 + (x-90)*1.6)) < .02
        assert abs(last["origin"][1] - y) < .02

    assert after["face"]
    aspect, shear = after["geometry"]
    new_size = after["size"]*vertical
    updated = {**frame, "text": "Wide WORX", "origin": list(saved["origin"]),
               "width": saved["width"], "baseline_offset": saved["baseline_offset"], "rotation": saved["rotation"],
               "paragraph_spacing": saved["paragraph_spacing"],
               "geometry_stretch": aspect/after["face_stretch"], "geometry_shear": shear,
               "runs": [{**style, "font": after["face"], "size": new_size, "tracking": after["tracking"]}],
               "selection": [dict(token=after["block_token"], glyphs=list(range(len(after["glyphs"]))))]}
    dispatch({**request, "input": str(scaled), "output": str(edited), "text_edit": dict(size=new_size, block=updated)})
    reopened, = runs(edited)
    assert reopened["text"] == updated["text"] and reopened["editable"] and reopened["underline"]
    assert abs(reopened["block"]["shear"]-saved["shear"]) < 1e-6
    for glyph, original in zip(reopened["glyphs"][:-1], after["glyphs"][:-1], strict=True):
        for metric in ("bounds", "origin"):
            assert all(abs(a-b) < .12 for a,b in zip(glyph[metric], original[metric])), (glyph, original, metric)
    with pdf.Pdf.open(edited) as document:
        assert not document.check_pdf_syntax()


if __name__ == "__main__":
    with TemporaryDirectory(prefix="blacksmith-check-text-") as tmp:
        fonts = Path(sys.argv[1]).resolve()
        check_text(Path(tmp), fonts)
        check_inserted_frame(Path(tmp), fonts)
        check_block(Path(tmp), fonts)
        check_font_fallback(Path(tmp), fonts)
        check_catalog(Path(tmp), fonts)
        check_metric_previews(Path(tmp), fonts)
        check_rich_text_in_shared_form(Path(tmp), fonts)
        check_strikethrough(Path(tmp), fonts)
        check_scripts(Path(tmp), fonts)
        check_small_caps(Path(tmp), fonts)
        check_baseline_shift(Path(tmp), fonts)
        check_character_width(Path(tmp), fonts)
        check_word_spacing(Path(tmp), fonts)
        check_justified_frame(Path(tmp), fonts)
        check_paragraph_spacing(Path(tmp), fonts)
        check_paragraph_indents(Path(tmp), fonts)
        check_sheared_frame_reopens(Path(tmp), fonts)
        check_embedded_subset(Path(tmp), fonts)
        check_positioned_move(Path(tmp))
    print("Text blocks preserve nearby glyphs and graphics, and reflow with spacing, alignment and rotation.")
