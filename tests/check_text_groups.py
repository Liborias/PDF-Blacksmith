"""Round-trip complete text objects and mixed graphics through the document engine."""

from pathlib import Path
import sys
from tempfile import TemporaryDirectory

from pikepdf import Dictionary, Name, Pdf, parse_content_stream
from pypdfium2 import PdfDocument

from engine import UserError, dispatch


def fixture(path):
    with Pdf.new() as pdf:
        page = pdf.add_blank_page(page_size=(360, 240))
        font = pdf.make_indirect(Dictionary(Type=Name.Font, Subtype=Name.Type1, BaseFont=Name.Helvetica))
        page.Resources = Dictionary(Font=Dictionary(F=font))
        page.Contents = pdf.make_stream(
            b"q 0.1 0.3 0.2 0 k 24 120 175 64 re f Q\n"
            b"BT /F 18 Tf 32 155 Td (Alpha) Tj ET\n"
            b"BT /F 14 Tf 32 130 Td (Beta) Tj ET\n"
            b"q 0.2 0.5 0.8 rg 180 72 44 60 re f Q\n"
            b"BT /F 12 Tf 32 82 Td (Outside) Tj ET\n"
        )
        pdf.save(path)


def bitmap(path):
    with PdfDocument(path) as doc:
        return doc[0].render(scale=2).to_pil().tobytes()


def objects(path):
    return dispatch(dict(action="object_probe", input=str(path)))["object_page"]["objects"]


def text(path):
    return dispatch(dict(action="text_probe", input=str(path)))["text_page"]["objects"]


def selection(run):
    return dict(token=run["block_token"], glyphs=list(range(len(run["glyphs"]))))


def check_group_move(work, grouped, group, mixed):
    moved, saved, split = [work / f"{grouped.stem}-{name}.pdf" for name in ("move", "save", "split")]
    before = grouped.read_bytes()
    result = dispatch(dict(action="object_edit", input=str(grouped), output=str(moved), page_local=True,
                           object_edit=dict(operation="move", tokens=[group["token"]], delta=[12, 8])))
    assert result["changed_pages"] == [1] and result["pages"] == 1
    dispatch(dict(action="save_document", input=str(moved), output=str(saved)))
    assert saved.read_bytes() == moved.read_bytes() and grouped.read_bytes() == before
    reopened, = (item for item in objects(saved) if item.get("text_group"))
    assert reopened["object_group"]
    result = dispatch(dict(action="object_edit", input=str(saved), output=str(split), page_local=True,
                           object_edit=dict(operation="ungroup_objects", token=reopened["token"])))
    assert result["changed_pages"] == [1]
    assert bitmap(saved) != bitmap(grouped) and bitmap(split) == bitmap(saved)

    def translated(bounds):
        return tuple(v + d for v, d in zip(bounds, (12, 8, 12, 8)))

    for path in (saved, split):
        with Pdf.open(path) as pdf:
            assert not pdf.check_pdf_syntax()
        runs = text(path)
        assert len(runs) == 3
        for i, (old, new) in enumerate(zip(text(grouped), runs)):
            assert new["editable"]
            for field in ("text", "font", "size", "fill"):
                assert new[field] == old[field]
            expected = translated(old["bounds"]) if i < 2 else old["bounds"]
            assert max(abs(x-y) for x, y in zip(expected, new["bounds"])) < .001
    panel, other = objects(work / "source.pdf")
    assert [o["bounds"] for o in objects(split)] == [
        translated(panel["bounds"]) if mixed else panel["bounds"], other["bounds"]]
    selected = result["moved_selection"]
    assert sorted(selected["text_tokens"]) == sorted(r["block_token"] for r in text(split)[:2])
    assert selected["object_tokens"] == ([objects(split)[0]["token"]] if mixed else [])


def check_caption_group(work):
    src = work / "transparency.pdf"
    with Pdf.new() as doc:
        page = doc.add_blank_page(page_size=(360, 240))
        font = doc.make_indirect(Dictionary(Type=Name.Font, Subtype=Name.Type1, BaseFont=Name.Helvetica))
        caption = doc.make_stream(b"BT /F 16 Tf 30 180 Td (Caption) Tj ET",
                                  Type=Name.XObject, Subtype=Name.Form, BBox=[0, 0, 360, 240],
                                  Group=Dictionary(S=Name.Transparency),
                                  Resources=Dictionary(Font=Dictionary(F=font)))
        page.Resources = Dictionary(XObject=Dictionary(Label=caption))
        page.Contents = doc.make_stream(b"q 0.3 g 20 40 170 80 re f Q 260 40 10 10 re f /Label Do")
        doc.save(src)
    row, = text(src)
    panel, other, label = objects(src)
    assert label["caption"] and row["group_owner"] == label["token"] and not row["editable"]
    group_request = dict(action="object_edit", input=str(src), page_local=True,
                         object_edit=dict(operation="group_objects", grouping="caption",
                                          tokens=[panel["token"], label["token"]]))
    for i, glyphs in enumerate((list(range(len(row["glyphs"]))), None)):
        grouped = work / f"caption-{i}.pdf"
        dispatch(dict(**group_request, output=str(grouped),
                      text_selection=[dict(token=label["token"], glyphs=glyphs)]))
        untouched, group = objects(grouped)
        assert text(grouped)[0]["selection_group"] == group["token"]
        items = dispatch(dict(action="page_inventory", input=str(grouped)))["inventory"]["items"]
        nested = next(x for x in items if x.get("text_group"))
        caption = next(x for x in nested["children"] if x["kind"] == "group")
        assert caption["children"][0]["selection_group"] == nested["object"] == group["token"]
        assert not any(x["kind"] == "text" for x in items)
        assert group["text_group"] and untouched["bounds"] == other["bounds"] and bitmap(grouped) == bitmap(src)
        split = work / f"caption-split-{i}.pdf"
        result = dispatch(dict(action="object_edit", input=str(grouped), output=str(split),
                               object_edit=dict(operation="ungroup_objects", token=group["token"])))
        assert len(result["moved_selection"]["object_tokens"]) == 2 and bitmap(split) == bitmap(src)
        assert text(split)[0]["group_owner"] == objects(split)[-1]["token"]
    for glyphs, hidden in (([0], []), (None, [label["token"]])):
        rejected = work / "bad-caption.pdf"
        try:
            dispatch(dict(**group_request, output=str(rejected), view=dict(blocked_objects=hidden),
                          text_selection=[dict(token=label["token"], glyphs=glyphs)]))
        except UserError:
            assert not rejected.exists()
        else:
            raise AssertionError("partial or blocked caption grouped")


def check_catalog_groups(work):
    for title in (False, True):
        src, grouped, split = [work / f"catalog-{title}-{i}.pdf" for i in range(3)]
        with Pdf.new() as doc:
            page = doc.add_blank_page(page_size=(360, 240))
            font = doc.make_indirect(Dictionary(Type=Name.Font, Subtype=Name.Type1, BaseFont=Name.Helvetica))
            photo = doc.make_stream(b"0.3 g 0 0 170 100 re f", Type=Name.XObject, Subtype=Name.Form,
                                    BBox=[0, 0, 170, 100], Group=Dictionary(S=Name.Transparency),
                                    Resources=Dictionary())
            label = doc.make_stream(b"BT /F 14 Tf 25 190 Td (Armatura ) Tj [(XERIS)] TJ ET",
                                    Type=Name.XObject, Subtype=Name.Form, BBox=[0, 0, 360, 240],
                                    Group=Dictionary(S=Name.Transparency), Resources=Dictionary(Font=Dictionary(F=font)))
            page.Resources = Dictionary(Font=Dictionary(F=font), XObject=Dictionary(Label=label, Photo=photo))
            page.Contents = doc.make_stream(
                b"/Artifact BMC q 25 80 150 90 re W n 1 0 0 1 20 75 cm /Photo Do Q EMC "
                + (b"/Figure <</MCID 0>> BDC 120 90 90 60 re f EMC /Artifact BMC /Label Do EMC " if title else
                   b"q /P <</MCID 0>> BDC BT /F 14 Tf 25 54 Td (Zavod 2) Tj 210 0 Td (Other) Tj -210 -18 Td (Logistika) Tj ET EMC Q ")
                + b"280 20 20 20 re f")
            doc.save(src)
        rows = text(src)
        items = objects(src)
        edit = dict(operation="group_objects", tokens=[items[0]["token"]])
        if title:
            assert len(rows) == 2 and items[2]["caption"]
            owner = items[2]["token"]
            edit.update(grouping="caption", tokens=[items[0]["token"], owner])
            chars = [g for row in rows for g in row["glyphs"]]
            indices = [i for i, g in enumerate(chars) if not g["text"].isspace()]
            parts = [dict(token=owner, glyphs=indices)]
            try:
                dispatch(dict(action="object_edit", input=str(src), output=str(grouped), object_edit=edit,
                              text_selection=[dict(token=owner, glyphs=indices[1:])]))
            except UserError:
                assert not grouped.exists()
            else:
                raise AssertionError("incomplete multipart title")
        else:
            parts = [selection(rows[0]), selection(rows[2])]
        dispatch(dict(action="object_edit", input=str(src), output=str(grouped), object_edit=edit,
                      text_selection=parts))
        grouped_items = objects(grouped)
        assert grouped_items[0]["text_group"] and grouped_items[-1]["bounds"] == items[-1]["bounds"]
        group = grouped_items[0]
        if title:
            assert grouped_items[1]["bounds"] == items[1]["bounds"]
        if not title:
            assert [r["text"] for r in text(grouped) if not r.get("selection_group")] == ["Other"]
        dispatch(dict(action="object_edit", input=str(grouped), output=str(split),
                      object_edit=dict(operation="ungroup_objects", token=group["token"])))
        assert bitmap(src) == bitmap(grouped) == bitmap(split)
        assert len(objects(split)) == len(items)
        for path in (grouped, split):
            with Pdf.open(path) as doc:
                tags = [op.operands[1].MCID for op in parse_content_stream(doc.pages[0])
                        if str(op.operator) == "BDC" and "/MCID" in op.operands[1]]
                assert tags == [0]


def check_interleaved_fill(work):
    src, group, moved, split, removed, hidden = [work / f"fills-{i}.pdf" for i in range(6)]
    with Pdf.new() as doc:
        page = doc.add_blank_page(page_size=(360, 240))
        font = doc.make_indirect(Dictionary(Type=Name.Font, Subtype=Name.Type1, BaseFont=Name.Helvetica))
        label = doc.make_stream(b"BT /F 14 Tf 40 122 Td (Label) Tj ET",
                                Type=Name.XObject, Subtype=Name.Form, BBox=[0, 0, 360, 240],
                                Group=Dictionary(S=Name.Transparency), Resources=Dictionary(Font=Dictionary(F=font)))
        page.Resources = Dictionary(XObject=Dictionary(Label=label))
        page.Contents = doc.make_stream(b"0.9 g 30 40 140 110 re f 0.5 g 30 40 140 110 re f "
                                        b"0.2 g 60 60 80 50 re f /Label Do")
        doc.save(src)
    back, middle, front, title = objects(src)
    def edit(source, target, operation, **args):
        return dispatch(dict(action="object_edit", input=str(source), output=str(target),
                             object_edit=dict(operation=operation, **args),
                             text_selection=[dict(token=title["token"])] if operation == "group_objects" else []))
    edit(src, group, "group_objects", grouping="caption", tokens=[o["token"] for o in (back, front, title)])
    fixed, unit = objects(group)
    assert unit["text_group"] and bitmap(group) == bitmap(src)
    assert fixed["bounds"] == middle["bounds"]
    from working_view import working_page
    with Pdf.open(group) as doc:
        hidden.write_bytes(working_page(doc, 1, [unit["token"]]))
    edit(group, removed, "delete", token=unit["token"])
    assert len(objects(removed)) == 1 and bitmap(hidden) == bitmap(removed)
    edit(group, moved, "move", tokens=[unit["token"]], delta=[15, 5])
    fixed, unit = objects(moved)
    assert fixed["bounds"] == middle["bounds"]
    result = edit(moved, split, "ungroup_objects", token=unit["token"])
    assert bitmap(split) == bitmap(moved) != bitmap(src)
    layers = objects(split)
    assert result["moved_selection"]["object_tokens"] == [layers[i]["token"] for i in (0, 2, 3)]
    for i, old in enumerate((back, middle, front, title)):
        delta = [0]*4 if i == 1 else [15, 5, 15, 5]
        assert all(abs(a+d-b) < .001 for a, d, b in zip(old["bounds"], delta, layers[i]["bounds"]))


def check_layer_subgroup(work):
    src, moved, grouped, nested, split, locked, ordered, outer_split = [
        work / f"nested-layer-{i}.pdf" for i in range(8)]
    with Pdf.new() as doc:
        page = doc.add_blank_page(page_size=(360, 240))
        font = doc.make_indirect(Dictionary(Type=Name.Font, Subtype=Name.Type1, BaseFont=Name.Helvetica))
        page.Resources = Dictionary(Font=Dictionary(F=font))
        page.Contents = doc.make_stream(
            b"/Artifact BMC q 0.6 g 20 120 100 80 re f Q EMC "
            b"q /P <</MCID 0>> BDC BT /F 14 Tf 25 90 Td (Plant) Tj ET EMC Q "
            b"q /P <</MCID 1>> BDC BT /F 12 Tf 25 65 Td (Hall) Tj ET EMC Q "
            b"q /P <</MCID 2>> BDC BT /F 12 Tf 200 65 Td (Other) Tj ET EMC Q")
        doc.save(src)

    def tree(file):
        return dispatch(dict(action="page_inventory", input=str(file)))["inventory"]["items"]

    def change(file, target, operation, parts=(), blocked=(), **edit):
        return dispatch(dict(action="object_edit", input=str(file), output=str(target),
                             object_edit=dict(operation=operation, **edit), page_local=True,
                             text_selection=list(parts), view=dict(blocked_objects=list(blocked))))

    panel, a, b, outside = tree(src)
    change(src, moved, "move_layers", token=panel["object"], order_neighbor=outside["text"], drop_edge=-1)
    assert tree(moved)[-1]["kind"] == "path" and bitmap(src) == bitmap(moved)
    with Pdf.open(moved) as doc:
        assert sorted(op.operands[1].MCID for op in parse_content_stream(doc.pages[0])
                      if str(op.operator) == "BDC") == [0, 1, 2]
    change(src, grouped, "group_objects", parts=map(selection, text(src)[:2]), tokens=[panel["object"]])
    parent, other = tree(grouped)
    root = parent["object"]
    change(grouped, ordered, "move_layers", token=root, order_neighbor=other["text"], drop_edge=-1)
    assert tree(ordered)[-1]["text_group"] and bitmap(ordered) == bitmap(src)
    tokens = [c["member_text"] for c in parent["children"] if c["kind"] == "text"]
    branch = dict(order_group=root, order_group_path=parent["id"])
    try:
        change(grouped, locked, "group_objects", token=tokens[0], tokens=tokens, blocked=[root], **branch)
    except UserError:
        assert not locked.exists()
    else:
        raise AssertionError("locked parent changed")
    result = change(grouped, nested, "group_objects", token=tokens[0], tokens=tokens, **branch)
    panel, sub = tree(nested)[0]["children"]
    assert sub["member_order"]["token"] == result["order_member_token"]
    assert [c["kind"] for c in sub["children"]] == ["text", "text"]
    restored = change(nested, split, "ungroup_objects", token=result["order_member_token"], **branch)
    assert restored["order_member_tokens"] == [c["member_text"] for c in tree(split)[0]["children"][1:]]
    change(nested, outer_split, "ungroup_objects", token=root)
    assert any(c.get("text_group") for c in tree(outer_split))
    for file in (nested, split, outer_split):
        assert bitmap(file) == bitmap(src)
        with Pdf.open(file) as doc:
            assert not doc.check_pdf_syntax()


def check_text_groups(work, fonts=None):
    check_layer_subgroup(work)
    check_interleaved_fill(work)
    check_catalog_groups(work)
    check_caption_group(work)
    source = work / "source.pdf"
    fixture(source)
    original, pixels = source.read_bytes(), bitmap(source)
    first, second, outside = text(source)
    panel, other = objects(source)
    alpha, beta, more = map(selection, (first, second, outside))
    req = dict(action="object_edit", input=str(source), page_local=True)
    for case, tokens in (("text", []), ("mixed", [panel["token"]])):
        grouped, restored = work / f"{case}.pdf", work / f"{case}-restored.pdf"
        grouped_result = dispatch(dict(**req, output=str(grouped), text_selection=[beta, alpha],
                                       object_edit=dict(operation="group_objects", tokens=tokens)))
        moved = grouped_result["moved_selection"]
        assert moved["text_tokens"] == [] and len(moved["object_tokens"]) == 1, moved
        group, = (item for item in objects(grouped) if item["token"] in moved["object_tokens"])
        assert group["kind"] == "form" and group["object_group"] and len(objects(grouped)) == 3-len(tokens)
        assert bitmap(grouped) == pixels, case
        check_group_move(work, grouped, group, bool(tokens))
        nodes = dispatch(dict(action="page_inventory", input=str(grouped)))["inventory"]["items"]
        node = next(n for n in nodes if n.get("object") == group["token"])
        assert node["kind"] == "object_group" and node["text_group"] and group["text_group"]
        assert [c["kind"] for c in node["children"]] == ["path"] * len(tokens) + ["text", "text"]
        with Pdf.open(grouped) as pdf:
            assert not pdf.check_pdf_syntax()
            assert any(form.get("/PBObjectGroup") for form in pdf.pages[0].Resources.XObject.values())
        try:
            dispatch(dict(action="object_edit", input=str(grouped), output=str(restored),
                          view=dict(blocked_objects=[group["token"]]),
                          object_edit=dict(operation="ungroup_objects", token=group["token"])))
        except UserError:
            assert not restored.exists()
        else:
            raise AssertionError("locked group split")
        split = dispatch(dict(action="object_edit", page_local=True, input=str(grouped), output=str(restored),
                              object_edit=dict(operation="ungroup_objects", token=group["token"])))
        assert bitmap(restored) == pixels, case
        with Pdf.open(restored) as pdf:
            assert not pdf.check_pdf_syntax()
        for path in (grouped, restored):
            runs = text(path)
            assert [r["text"] for r in runs] == ["Alpha", "Beta", "Outside"]
            for before, after in zip((first, second, outside), runs):
                assert after["editable"] and after["block_token"] > 0
                for key in ("font", "size", "fill", "bounds"):
                    assert before[key] == after[key], (case, key, before[key], after[key])
        selected = split["moved_selection"]
        assert sorted(selected["text_tokens"]) == sorted(r["block_token"] for r in runs[:2]), selected
        assert selected["object_tokens"] == [o["token"] for o in objects(restored)[:len(tokens)]], selected
        assert [o["bounds"] for o in objects(restored)] == [panel["bounds"], other["bounds"]]
        if fonts is not None:
            changed = work / f"{case}-inside.pdf"
            after = work / f"{case}-inside-split.pdf"
            replacement = "Delší český text"
            block = dict(text=replacement, align="left", width=230, height=46, rotation=0,
                         leading=1.2, tracking=0, origin=[32, 172], selection=[selection(text(grouped)[0])])
            dispatch(dict(action="text_edit", input=str(grouped), output=str(changed), text_fonts=str(fonts),
                          text_edit=dict(font="Liberation Sans", size=18, block=block)))
            current = next(o for o in objects(changed) if o.get("object_group"))
            result = dispatch(dict(action="object_edit", input=str(changed), output=str(after),
                                   object_edit=dict(operation="ungroup_objects", token=current["token"])))
            assert bitmap(after) == bitmap(changed)
            modified = text(after)
            assert [r["text"] for r in modified] == [replacement, "Beta", "Outside"]
            assert result["moved_selection"]["text_tokens"] == [r["block_token"] for r in modified[:2]]
            edited = work / f"{case}-edited.pdf"
            dispatch(dict(action="text_edit", input=str(restored), output=str(edited), text_fonts=str(fonts),
                          text_edit=dict(family=0, size=18, runs=[dict(token=runs[0]["token"], text="Delta")])))
            assert sorted(r["text"] for r in text(edited)) == ["Beta", "Delta", "Outside"]
        assert source.read_bytes() == original

    projected = work / "front.pdf"
    dispatch(dict(**req, output=str(projected), text_selection=[beta],
                  object_edit=dict(operation="group_objects", tokens=[panel["token"]])))
    assert sorted(r["text"] for r in text(projected)) == ["Alpha", "Beta", "Outside"]
    group, = (r for r in objects(projected) if r.get("text_group"))
    again = work / "front-split.pdf"
    dispatch(dict(action="object_edit", input=str(projected), output=str(again),
                  object_edit=dict(operation="ungroup_objects", token=group["token"])))
    assert bitmap(again) == bitmap(projected)
    # Non-adjacent text is supported. Keep the intervening vector on the
    # page, outside the group, with identical appearance after both edits.
    separated = work / "nonadjacent-text.pdf"
    dispatch(dict(**req, output=str(separated), text_selection=[more, beta],
                  object_edit=dict(operation="group_objects", tokens=[])))
    nodes = dispatch(dict(action="page_inventory", input=str(separated)))["inventory"]["items"]
    assert [n["kind"] for n in nodes] == ["path", "text", "path", "object_group"]
    assert [n["kind"] for n in nodes[-1]["children"]] == ["text", "text"]
    group_token = nodes[-1]["object"]
    assert [r["text"] for r in text(separated) if r.get("selection_group") == group_token] == ["Beta", "Outside"]
    restored = work / "nonadjacent-restored.pdf"
    dispatch(dict(action="object_edit", input=str(separated), output=str(restored),
                  object_edit=dict(operation="ungroup_objects", token=group_token)))
    for path in (separated, restored):
        assert bitmap(path) == pixels
        assert [o["bounds"] for o in objects(path) if not o.get("object_group")] == [panel["bounds"], other["bounds"]]
        assert [r["text"] for r in text(path)] == ["Alpha", "Beta", "Outside"]
    assert source.read_bytes() == original
    rejected = work / "rejected.pdf"
    for tokens, sels, view in (
        ([], [alpha, alpha], {}),
        ([], [alpha], {}),
        ([], [dict(alpha, glyphs=[0, 0, 1, 2, 3, 4]), beta], {}),
        ([panel["token"]], [dict(alpha, glyphs=[0, 1])], {}),
        ([], [beta, more], dict(blocked_objects=[other["token"]])),  # Locked intervening vector.
        ([panel["token"]], [beta], dict(blocked_text=[beta["token"]])),
        ([panel["token"]], [alpha], dict(blocked_objects=[panel["token"]])),
        ([], [alpha, beta], dict(blocked_text=[alpha["token"]])),
    ):
        try:
            dispatch(dict(**req, output=str(rejected), text_selection=sels, view=view,
                          object_edit=dict(operation="group_objects", tokens=tokens)))
        except UserError:
            assert not rejected.exists() and source.read_bytes() == original
        else:
            raise AssertionError((tokens, sels, view))


def check_decorated_group(work, fonts):
    source, inserted, grouped, split = (work / f"rich-{n}.pdf" for n in range(4))
    with Pdf.new() as pdf:
        page = pdf.add_blank_page(page_size=(360, 240))
        page.Contents = pdf.make_stream(b"q 0.2 0.5 0.8 rg 24 120 175 64 re f Q")
        pdf.save(source)
    content = "Příliš žluťoučký kůň"
    block = dict(text=content, align="left", width=270, height=95, leading=1.2, tracking=0,
                 baseline_offset=18, rotation=0, origin=[32, 172], runs=[
                     dict(tracking=0, font="Liberation Sans", start=0, end=6, color=0x663344,
                          bold=True, size=16, underline=True),
                     dict(tracking=0, font="Liberation Serif", start=6, end=len(content), color=0x665500,
                          italic=True, size=13, strike=True)])
    dispatch(dict(action="text_edit", input=str(source), output=str(inserted), text_fonts=str(fonts),
                  text_edit=dict(insert=True, size=16, block=block)))
    obj = objects(inserted)[0]["token"]
    dispatch(dict(action="object_edit", input=str(inserted), output=str(grouped),
                  object_edit=dict(operation="group_objects", tokens=[obj]),
                  text_selection=list(map(selection, text(inserted)))))
    result = dispatch(dict(action="object_edit", input=str(grouped), output=str(split),
                           object_edit=dict(operation="ungroup_objects", token=objects(grouped)[0]["token"])))
    assert bitmap(inserted) == bitmap(grouped) == bitmap(split)
    assert result["moved_selection"]["object_tokens"] == [objects(split)[0]["token"]]
    for path in (grouped, split):
        runs = text(path)
        assert len(runs) == 2 and runs[0]["underline"] and runs[1]["strike"]
        for before, after in zip(text(inserted), runs):
            assert after["editable"]
            for field in ("text", "font", "size", "fill", "bounds", "bold", "italic", "block"):
                assert before[field] == after[field], field


if __name__ == "__main__":
    with TemporaryDirectory() as folder:
        check_text_groups(Path(folder), Path(sys.argv[1]) if len(sys.argv) > 1 else None)
        if len(sys.argv) > 1:
            check_decorated_group(Path(folder), Path(sys.argv[1]))
    print("Round trips for text and mixed groups passed.")
