"""Check object editing against transformed paths, images and shared forms."""

from base64 import b64decode
from io import BytesIO
from pathlib import Path
from tempfile import TemporaryDirectory

from pikepdf import Array, Dictionary, Name, OutlineItem, Pdf, parse_content_stream
from PIL import Image, ImageCms
from pypdfium2 import PdfDocument

from engine import UserError, dispatch


def check_snap_nodes():
    from types import SimpleNamespace
    from object_edit import path_outline
    with Pdf.new() as document:
        page = document.add_blank_page()
        page.Contents = document.make_stream(
            b"0 0 m 2 4 6 8 10 0 c 12 4 15 0 v 18 2 20 0 y 0 0 l h 2 2 3 4 re S")
        ops = parse_content_stream(page)
        draw = SimpleNamespace(first=0, end=len(ops), matrix=(2, 0, 0, 1, 7, 9))
        outline = path_outline(ops, draw, (0, 0, 100, 100))
        assert outline["nodes"] == [(7, 9), (27, 9), (37, 9), (47, 9),
                                    (11, 11), (17, 11), (17, 15), (11, 15)]
        assert len(outline["contours"][0]) > len(outline["nodes"])


def fixture(path):
    with Pdf.new() as document:
        page = document.add_blank_page(page_size=(420, 340))
        second = document.add_blank_page(page_size=(420, 340))
        form = document.make_stream(b".72 .18 .20 rg 0 0 44 40 re f", Type=Name.XObject,
                                    Subtype=Name.Form, BBox=Array([0, 0, 44, 40]), Resources=Dictionary())
        image = document.make_stream(bytes([20, 60, 210]*4), Type=Name.XObject, Subtype=Name.Image, Width=2,
                                     Height=2, BitsPerComponent=8, ColorSpace=Name.DeviceRGB)
        font = document.make_indirect(Dictionary(Subtype=Name.Type1, Type=Name.Font, BaseFont=Name.Helvetica))
        page.obj.Resources = Dictionary(XObject=Dictionary(Group=form, Picture=image), Font=Dictionary(F=font))
        page.Contents = document.make_stream(
            b"0 .78 1 0 k 40 200 70 60 re f\n"
            b"q 2 0 0 1 220 80 cm 0 1 0 rg 0 0 33 38 re f Q\n"
            b"q 65 0 0 52 150 210 cm /Picture Do Q\n"
            b"q 1 0 0 1 300 210 cm /Group Do Q\n"
            b"BT /F 12 Tf 40 305 Td (Spare text) Tj ET\n"
        )
        second.obj.Resources = Dictionary(XObject=Dictionary(Group=form))
        second.Contents = document.make_stream(b"q 1 0 0 1 332 70 cm /Group Do Q\n")
        with document.open_outline() as outline:
            outline.root.append(OutlineItem("Second sheet", 1))
        document.save(path)


def probe(path, page=1):
    return dispatch({"action": "object_probe", "input": str(path), "view": {"page": page}})["object_page"]["objects"]


def check_image_crop(work):
    source = work / "crop-source.pdf"
    jpeg = BytesIO()
    Image.new("RGB", (20, 16), (30, 80, 220)).save(jpeg, format="JPEG")
    profile = ImageCms.ImageCmsProfile(ImageCms.createProfile("sRGB")).tobytes()
    with Pdf.new() as document:
        page = document.add_blank_page(page_size=(420, 340))
        icc = document.make_stream(profile, N=3)
        mask = document.make_stream(bytes([192])*320, Type=Name.XObject, Subtype=Name.Image,
                                    Width=20, Height=16, BitsPerComponent=8, ColorSpace=Name.DeviceGray)
        image = document.make_stream(
            jpeg.getvalue(), Type=Name.XObject, Subtype=Name.Image, Filter=Name.DCTDecode,
            Width=20, Height=16, BitsPerComponent=8, ColorSpace=Array([Name.ICCBased, icc]), SMask=mask)
        page.obj.Resources = Dictionary(XObject=Dictionary(Picture=image))
        page.Contents = document.make_stream(b"q 80 20 -15 54 100 135 cm /Picture Do Q\n"
                                             b"q 60 0 0 48 245 138 cm /Picture Do Q\n")
        document.save(source)
    before = source.read_bytes()
    first, second = probe(source)

    def edit(input, output, operation, token, **fields):
        dispatch(dict(action="object_edit", input=str(input), output=str(output), view={"page": 1},
                      object_edit=dict(operation=operation, token=token, **fields)))

    def all_bounds(path):
        return [tuple(round(value, 3) for value in obj["bounds"]) for obj in probe(path)]

    def render(path):
        with PdfDocument(path) as document:
            return document[0].render().to_pil().copy()

    cropped = work / "cropped.pdf"
    edit(source, cropped, "crop", first["token"], crop=[115, 150, 145, 177])
    assert [obj["kind"] for obj in probe(cropped)] == ["image", "image"]
    assert all_bounds(cropped) == [(115, 150, 145, 177), second["bounds"]]
    def clip_operators(path):
        with Pdf.open(path) as document:
            assert not document.check_pdf_syntax()
            page = document.pages[0]
            image = page.resources.XObject.Picture
            assert (image.Width, image.Height, image.Filter) == (20, 16, Name.DCTDecode)
            assert image.read_raw_bytes() == jpeg.getvalue()
            assert image.ColorSpace[1].read_bytes() == profile
            assert image.SMask.read_bytes() == bytes([192])*320
            return [str(op) for _, op in parse_content_stream(page)]

    assert "W" in clip_operators(cropped)
    flipped_crop = work / "flipped-crop.pdf"
    mask_before = probe(cropped)[0]["image_mask"]
    cropped_token = probe(cropped)[0]["token"]
    result = dispatch(dict(action="object_edit", input=str(cropped), output=str(flipped_crop), page_local=True,
                           object_edit=dict(operation="flip_selection", tokens=[cropped_token], selection_axis="x",
                                            anchor=[130, 163.5], retain_selection=True)))
    transformed, sibling = probe(flipped_crop)
    assert result["moved_selection"]["object_tokens"] == [transformed["token"]]
    assert sibling["bounds"] == second["bounds"]
    assert all_bounds(flipped_crop)[0] == (115, 150, 145, 177), transformed
    mask_after = transformed["image_mask"]
    for key in ("source_outline", "clip_outline"):
        for (u, v), (x, y) in zip(mask_after[key], mask_before[key], strict=True):
            assert abs(u-(260-x)) < .001 and abs(v-y) < .001
    assert "W" in clip_operators(flipped_crop)
    reordered_crop = work / "reordered-crop.pdf"
    cropped_image, other_image = probe(flipped_crop)
    result = dispatch(dict(action="object_edit", input=str(flipped_crop), output=str(reordered_crop), page_local=True,
                           object_edit=dict(operation="raise_object", token=cropped_image["token"],
                                            order_neighbor=other_image["token"])))
    other, reordered = probe(reordered_crop)
    assert result["moved_selection"]["object_tokens"] == [reordered["token"]]
    assert other["bounds"] == other_image["bounds"]
    assert reordered["image_mask"] == cropped_image["image_mask"]
    assert render(flipped_crop).tobytes() == render(reordered_crop).tobytes()
    assert "W" in clip_operators(reordered_crop)
    grouped_images = work / "grouped-cropped-images.pdf"
    grouped = dispatch(dict(action="object_edit", input=str(flipped_crop), output=str(grouped_images), page_local=True,
                            object_edit=dict(operation="group_objects", tokens=[cropped_image["token"], other_image["token"]])))
    assert grouped["moved_selection"]["object_tokens"] == [probe(grouped_images)[0]["token"]]
    assert render(flipped_crop).tobytes() == render(grouped_images).tobytes()
    with Pdf.open(grouped_images) as pdf:
        assert not pdf.check_pdf_syntax()
        contained = next(value for value in pdf.pages[0].Resources.XObject.values() if value.get("/PBObjectGroup"))
        image = contained.Resources.XObject.Picture
        assert image.read_raw_bytes() == jpeg.getvalue()
        assert image.ColorSpace[1].read_bytes() == profile
        assert image.SMask.read_bytes() == bytes([192])*320
        assert any(str(op.operator) == "W" for op in parse_content_stream(contained))
    restored_flip = work / "restored-flip.pdf"
    edit(flipped_crop, restored_flip, "reset_crop", transformed["token"])
    assert "W" not in clip_operators(restored_flip)
    assert all_bounds(restored_flip)[0] == tuple(round(value, 3) for value in mask_after["source_bounds"])

    original, final = render(source), render(cropped)
    inside, outside, shared = (132, 173), (155, 185), (268, 171)
    assert final.getpixel(inside) == original.getpixel(inside)
    assert final.getpixel(outside) != original.getpixel(outside)
    assert final.getpixel(shared) == original.getpixel(shared)

    narrower = work / "cropped-again.pdf"
    edit(cropped, narrower, "crop", probe(cropped)[0]["token"], crop=[108, 160, 139, 184])
    assert all_bounds(narrower) == [(115, 160, 139, 177), second["bounds"]]
    moved = work / "moved-crop.pdf"
    edit(narrower, moved, "move", probe(narrower)[0]["token"], delta=[20, -5])
    assert all_bounds(moved) == [(135, 155, 159, 172), second["bounds"]]
    copied = work / "copied-crop.pdf"
    edit(moved, copied, "duplicate", probe(moved)[0]["token"], delta=[-40, -30])
    assert all_bounds(copied) == [(135, 155, 159, 172), (95, 125, 119, 142), second["bounds"]]
    snapshot = dispatch(dict(action="object_snapshot", input=str(cropped), view={"page": 1},
                             object_edit={"token": probe(cropped)[0]["token"]}))
    with Pdf.open(BytesIO(b64decode(snapshot["object_clipboard"]))) as clipboard:
        assert any(str(op) == "W" for _, op in parse_content_stream(clipboard.pages[0]))
        assert clipboard.pages[0].resources.XObject.Picture.read_raw_bytes() == jpeg.getvalue()

    oval = work / "oval.pdf"
    edit(cropped, oval, "crop", probe(cropped)[0]["token"], crop=[115, 150, 145, 177], crop_shape="ellipse")
    assert clip_operators(oval).count("c") == 4
    assert all_bounds(oval) == [(115, 150, 145, 177), second["bounds"]]
    oval_render = render(oval)
    corner = (117, 188)
    assert final.getpixel(corner) == original.getpixel(corner)
    assert oval_render.getpixel(corner) == (255, 255, 255)
    assert oval_render.getpixel(inside) == original.getpixel(inside)
    assert oval_render.getpixel(shared) == original.getpixel(shared)

    partial = work / "partial-oval.pdf"
    edit(oval, partial, "crop", probe(oval)[0]["token"], crop=[115, 151, 133, 176])
    ops = clip_operators(partial)
    assert ops.count("c") == 4 and ops.count("W") == 3
    result = render(partial)
    assert result.getpixel(corner) == (255, 255, 255)
    assert result.getpixel(inside) == original.getpixel(inside)
    assert result.getpixel((139, 173)) == (255, 255, 255)

    circle = work / "circle.pdf"
    edit(source, circle, "crop", first["token"], crop=[118, 152, 142, 176], crop_shape="ellipse")
    assert clip_operators(circle).count("W") == 1
    assert all_bounds(circle) == [(118, 152, 142, 176), second["bounds"]]
    moved_circle = work / "moved-circle.pdf"
    edit(circle, moved_circle, "move", probe(circle)[0]["token"], delta=[8, 15])
    assert clip_operators(moved_circle).count("c") == 4
    assert all_bounds(moved_circle) == [(126, 167, 150, 191), second["bounds"]]
    assert render(moved_circle).getpixel((127, 172)) == (255, 255, 255)
    assert render(moved_circle).getpixel((138, 161)) == original.getpixel(inside)

    legacy_mask = probe(partial)[0]
    assert tuple(legacy_mask["image_mask"]["source_bounds"]) == first["bounds"]
    assert len(legacy_mask["image_mask"]["outline"]) > 4
    replaced = work / "replaced-oval.pdf"
    edit(partial, replaced, "replace_crop", legacy_mask["token"], crop=[114, 147, 151, 180], crop_shape="ellipse")
    assert all_bounds(replaced) == [(114, 147, 151, 180), second["bounds"]]
    assert clip_operators(replaced).count("W") == 1

    preview = dispatch({"action": "object_crop_preview", "input": str(partial), "view": {"page": 1, "rotation": 90},
                        "object_edit": {"token": legacy_mask["token"]}})
    with Image.open(BytesIO(b64decode(preview["image"]))) as ghost:
        assert max(ghost.size) <= 651 and ghost.mode == "RGBA"
        alpha = ghost.getchannel("A")
        lower, upper = alpha.getextrema()
        assert lower == 0 and 170 < upper < 210
        assert ghost.getpixel((ghost.width // 2, ghost.height // 2))[3] > 170
    recovered = (139, 173)
    assert result.getpixel(recovered) == (255, 255, 255)
    assert render(replaced).getpixel(recovered) == original.getpixel(recovered)
    restored = work / "restored.pdf"
    edit(replaced, restored, "reset_crop", probe(replaced)[0]["token"])
    assert all_bounds(restored) == [first["bounds"], second["bounds"]]
    assert "image_mask" not in probe(restored)[0] and "W" not in clip_operators(restored)
    assert render(restored).tobytes() == original.tobytes()

    # A separately positioned image retains its placement and any enclosing
    # graphics clip when replacing or removing its own crop mask.
    positioned = work / "positioned-mask.pdf"
    expected = work / "positioned-without-mask.pdf"
    header = b"q 60 0 0 54 100 135 cm 0 0 .6 1 re W n "
    placement = b"q .8 0 0 .8 .1 .1 cm /Picture Do Q "
    with Pdf.open(source) as document:
        page = document.pages[0]
        page.Contents = document.make_stream(
            header + b"/PBImageCrop BMC q .25 .25 m .55 .25 l .55 .55 l .25 .55 l h W n "
            + placement[2:] + b"EMC Q")
        document.save(positioned)
        page.Contents = document.make_stream(header + placement + b"Q")
        document.save(expected)
    positioned_mask = probe(positioned)[0]["image_mask"]
    assert all_bounds(positioned) == [(115, 148.5, 133, 164.7)]
    assert tuple(round(value, 3) for value in positioned_mask["source_bounds"]) == (106, 140.4, 154, 183.6)
    expanded = work / "positioned-expanded.pdf"
    edit(positioned, expanded, "replace_crop", probe(positioned)[0]["token"], crop=[110, 146, 145, 171])
    assert tuple(probe(expanded)[0]["image_mask"]["source_bounds"]) == tuple(positioned_mask["source_bounds"])
    assert clip_operators(expanded).count("W") == 2
    restored_positioned = work / "positioned-reset.pdf"
    edit(expanded, restored_positioned, "reset_crop", probe(expanded)[0]["token"])
    assert clip_operators(restored_positioned).count("W") == 1
    assert render(restored_positioned).tobytes() == render(expected).tobytes()

    unchanged = work / "no-restore.pdf"
    try:
        edit(source, unchanged, "reset_crop", first["token"])
    except UserError:
        assert not unchanged.exists()
    else:
        raise AssertionError("Resetting a bare image unexpectedly edited the PDF.")

    for input_path, rect, shape in [(oval, [115, 150, 117, 152], "ellipse"),
                                    (oval, [115, 150, 145, 177], "ellipse"),
                                    (source, [115, 150, 145, 177], "unknown")]:
        output = work / "invalid-oval.pdf"
        try:
            edit(input_path, output, "crop", probe(input_path)[0]["token"], crop=rect, crop_shape=shape)
        except UserError:
            assert not output.exists()
        else:
            raise AssertionError(f"Invalid or unchanged {shape} crop modified the PDF: {rect}")

    for invalid in ([130, 150, 110, 170], [0, 0, 100, 100], [85, 135, 180, 209]):
        output = work / "invalid-crop.pdf"
        try:
            edit(source, output, "crop", first["token"], crop=invalid)
        except UserError:
            assert not output.exists()
        else:
            raise AssertionError(f"Invalid crop modified the PDF: {invalid}")
    assert source.read_bytes() == before


def check_crop_motion(work):
    source = work / "crop-motion-source.pdf"
    pixels = bytes(([255, 0, 0]*10 + [0, 0, 255]*10)*16)
    with Pdf.new() as doc:
        page = doc.add_blank_page(page_size=(360, 300))
        image = doc.make_stream(pixels, Type=Name.XObject, Subtype=Name.Image,
                                Width=20, Height=16, BitsPerComponent=8, ColorSpace=Name.DeviceRGB)
        page.Resources = Dictionary(XObject=Dictionary(Pattern=image))
        page.Contents = doc.make_stream(b"q 100 0 0 80 100 100 cm /Pattern Do Q "
                                       b"q 70 0 0 50 240 130 cm /Pattern Do Q "
                                       b"0 1 0 rg 155 150 10 6 re f")
        doc.save(source)

    def edit(src, output, operation, **fields):
        request = dict(action="object_edit", input=str(src), output=str(output), view={"page": 1, "rotation": 90},
                       object_edit=dict(operation=operation, token=probe(src)[0]["token"], **fields))
        dispatch(request)
        return request

    def image_state(path):
        cropped, other, _ = probe(path)
        assert other["bounds"] == (240, 130, 310, 180)
        with Pdf.open(path) as doc:
            assert not doc.check_pdf_syntax()
            assert doc.pages[0].resources.XObject.Pattern.read_bytes() == pixels
        return tuple(cropped["bounds"]), tuple(cropped["image_mask"]["source_bounds"])

    def sample(path, x, y):
        with PdfDocument(path) as pdf:
            return pdf[0].render().to_pil().getpixel((x, 300-y))

    cut = work / "crop-motion-cut.pdf"
    edit(source, cut, "replace_crop", crop=[120, 120, 170, 160])
    before = cut.read_bytes()
    fixed, placement = image_state(cut)
    content = work / "crop-motion-content.pdf"
    request = edit(cut, content, "translate_crop", image_delta=[18, 0])
    assert image_state(content) == (fixed, (118, 100, 218, 180))
    assert sample(cut, 157, 135) == (0, 0, 255) and sample(content, 157, 135) == (255, 0, 0)
    assert sample(content, 160, 153) == (0, 255, 0)  # The foreground stays above the image.
    preview = dispatch({**request, "action": "object_crop_motion_preview"})
    with Image.open(BytesIO(b64decode(preview["image"]))) as image:
        assert image.height == 1200  # Reader rotation is included in the preview.
        factor = image.height / 360
        assert image.getpixel((int(factor*135), int(factor*157))) == (255, 0, 0)

    mask = work / "crop-motion-mask.pdf"
    edit(cut, mask, "translate_crop", mask_delta=[16, 0])
    assert image_state(mask) == ((136, 120, 186, 160), placement)
    assert sample(mask, 124, 130) == (255, 255, 255) and sample(mask, 180, 130) == (0, 0, 255)

    together = work / "crop-motion-pair.pdf"
    edit(cut, together, "translate_crop", mask_delta=[25, 15], image_delta=[25, 15])
    assert image_state(together) == ((145, 135, 195, 175), (125, 115, 225, 195))
    assert sample(together, 182, 150) == sample(cut, 157, 135)
    combined = work / "crop-motion-resize.pdf"
    edit(cut, combined, "translate_crop", image_delta=[18, 0], mask_delta=[5, 0],
         crop=[123, 123, 179, 163], crop_shape="ellipse")
    assert image_state(combined) == ((123, 123, 179, 163), (118, 100, 218, 180))
    assert probe(combined)[0]["image_mask"]["shape"] == "ellipse"
    scaled = work / "crop-scaled.pdf"
    # Uniform scale anchored at the center of the fixed mask (145, 140).
    request = edit(cut, scaled, "translate_crop", image_scale=2, image_delta=[-145, -140])
    assert image_state(scaled) == (fixed, (55, 60, 255, 220))
    assert sample(scaled, 146, 135) == (255, 0, 0) and sample(cut, 146, 135) == (255, 0, 0)
    assert sample(scaled, 153, 135) == (255, 0, 0) and sample(cut, 153, 135) == (0, 0, 255)
    preview = dispatch({**request, "action": "object_crop_motion_preview"})
    with Image.open(BytesIO(b64decode(preview["image"]))) as image:
        factor = image.height / 360
        assert image.getpixel((int(factor*135), int(factor*153))) == (255, 0, 0)

    smaller = work / "crop-scaled-down.pdf"
    edit(cut, smaller, "translate_crop", image_scale=.6, image_delta=[58, 56])
    fixed_after, smaller_image = image_state(smaller)
    assert fixed_after == fixed and all(abs(a-b) < .001 for a, b in zip(smaller_image, (118, 116, 178, 164)))
    oval = work / "crop-scale-and-reshape.pdf"
    edit(cut, oval, "translate_crop", image_scale=.5, image_delta=[75, 70],
         crop=[133, 125, 167, 155], crop_shape="ellipse")
    assert image_state(oval) == ((133, 125, 167, 155), (125, 120, 175, 160))
    assert probe(oval)[0]["image_mask"]["shape"] == "ellipse"
    restored = work / "crop-scale-restore.pdf"
    edit(scaled, restored, "reset_crop")
    assert probe(restored)[0]["bounds"] == (55, 60, 255, 220)

    for scale in (.4, 0, -1, 8.1, True):
        invalid_scale = work / "crop-scale-invalid.pdf"
        try:
            edit(cut, invalid_scale, "translate_crop", image_scale=scale,
                 image_delta=[145*(1-scale), 140*(1-scale)])
        except UserError:
            assert not invalid_scale.exists()
        else:
            raise AssertionError(f"Invalid or gap-producing scale {scale} changed the PDF.")
    invalid = work / "crop-motion-blank.pdf"
    try:
        edit(cut, invalid, "translate_crop", image_delta=[60, 0])
    except UserError:
        assert not invalid.exists()
    else:
        raise AssertionError("Moving the image beyond the mask opened a gap.")
    assert cut.read_bytes() == before


def check_objects(work):
    source = work / "original.pdf"
    fixture(source)
    original = source.read_bytes()
    scene = probe(source)
    assert [obj["kind"] for obj in scene] == ["path", "path", "image", "form"], scene
    red, green, image, group = scene

    def edit(source, output, operation, *, page=1, rotation=0, **fields):
        return dispatch({"action": "object_edit", "input": str(source), "output": str(output),
                         "view": {"page": page, "rotation": rotation},
                         "object_edit": {"operation": operation, **fields}})

    moved = work / "moved.pdf"
    edit(source, moved, "move", token=green["token"], delta=[24, -20])
    updated = probe(moved)
    assert updated[1]["bounds"] == (244, 60, 310, 98)
    for i in (0, 2, 3):
        assert updated[i]["bounds"] == scene[i]["bounds"]
    with Pdf.open(moved) as document:
        assert b"(Spare text) Tj" in document.pages[0].Contents.read_bytes()
        assert len(document.open_outline().root) == 1

    copied = work / "duplicated.pdf"
    edit(source, copied, "duplicate", token=group["token"], delta=[-22, 17])
    assert probe(copied)[-1]["bounds"] == (278, 227, 322, 267)
    assert probe(copied, 2) == probe(source, 2)

    removed = work / "removed.pdf"
    edit(source, removed, "delete", token=image["token"])
    assert [item["kind"] for item in probe(removed)] == ["path", "path", "form"]
    assert probe(removed, 2) == probe(source, 2)

    snapshot = dispatch({"action": "object_snapshot", "input": str(source), "view": {"page": 1},
                         "object_edit": {"token": red["token"]}})
    assert b64decode(snapshot["image"]).startswith(b"\x89PNG")
    with Pdf.open(BytesIO(b64decode(snapshot["object_clipboard"]))) as document:
        ops = parse_content_stream(document.pages[0])
        assert any(str(op) == "k" and list(map(float, args)) == [0, .78, 1, 0] for args, op in ops)
        assert sum(str(op) == "f" for _, op in ops) == 1

    pasted = work / "pasted.pdf"
    edit(source, pasted, "paste", page=2, rotation=90, clipboard=snapshot["object_clipboard"], at=[.5, .4])
    new = probe(pasted, 2)[-1]
    assert new["kind"] == "form" and new["bounds"] == (138, 135, 198, 205), new
    with Pdf.open(pasted) as document:
        assert not document.check_pdf_syntax()
        resources = document.pages[1].resources.XObject
        form = next(value for key, value in resources.items() if str(key).startswith("/PBObject"))
        assert form.Subtype == Name.Form
        assert any(str(op) == "k" and list(map(float, args)) == [0, .78, 1, 0]
                   for args, op in parse_content_stream(form))
    assert source.read_bytes() == original

    tokens = [red["token"], image["token"]]
    group_snapshot = dispatch({"action": "object_snapshot", "input": str(source),
                               "view": {"page": 1}, "object_edit": {"tokens": tokens}})
    with Pdf.open(BytesIO(b64decode(group_snapshot["object_clipboard"]))) as document:
        selected = list(parse_content_stream(document.pages[0]))
        assert sum(str(op) == "f" for _, op in selected) == 1
        assert sum(str(op) == "Do" for _, op in selected) == 1
    moved_group = work / "moved-group.pdf"
    edit(source, moved_group, "move", tokens=tokens, delta=[20, -10], grouping="separate")
    assert [tuple(round(value, 3) for value in obj["bounds"]) for obj in probe(moved_group)] == [
        (60, 190, 130, 250), green["bounds"], (170, 200, 235, 252), group["bounds"],
    ]

    grouped = work / "grouped-move.pdf"
    edit(source, grouped, "move", tokens=tokens, delta=[20, -10], grouping="group")
    moved = probe(grouped)
    assert [obj["kind"] for obj in moved] == ["path", "form", "form"]
    assert [obj["bounds"] for obj in moved[:2]] == [green["bounds"], group["bounds"]]
    assert all(abs(a-b) < .03 for a, b in zip(moved[-1]["bounds"], (60, 190, 235, 252))), moved[-1]
    assert probe(grouped, 2) == probe(source, 2)
    with Pdf.open(grouped) as document:
        page = document.pages[0]
        form = next(value for key, value in page.resources.XObject.items() if str(key).startswith("/PBObject"))
        contents = list(parse_content_stream(form))
        assert [str(op) for _, op in contents if str(op) in ("f", "Do")] == ["f", "Do"]
        assert any(str(op) == "k" and list(map(float, args)) == [0, .78, 1, 0] for args, op in contents)
        assert b"(Spare text) Tj" in page.Contents.read_bytes()
        assert not document.check_pdf_syntax()

    duplicated_group = work / "grouped-duplicate.pdf"
    edit(source, duplicated_group, "duplicate", tokens=tokens, delta=[12, -12], grouping="group")
    duplicated = probe(duplicated_group)
    assert [(obj["kind"], obj["bounds"]) for obj in duplicated[:-1]] == [
        (obj["kind"], obj["bounds"]) for obj in scene
    ]
    assert duplicated[-1]["kind"] == "form"

    pasted_group = work / "grouped-paste.pdf"
    pasted_separately = work / "separate-paste.pdf"
    clipboard = group_snapshot["object_clipboard"]
    edit(source, pasted_group, "paste", page=2, grouping="group", rotation=90, at=[.5, .4], clipboard=clipboard)
    edit(source, pasted_separately, "paste", page=2, grouping="separate", rotation=90, at=[.5, .4], clipboard=clipboard)
    one = probe(pasted_group, 2)
    separate = probe(pasted_separately, 2)
    assert len(one) == 2 and len(separate) == 3
    first, second = [item["bounds"] for item in separate[-2:]]
    combined = (min(first[0], second[0]), min(first[1], second[1]),
                max(first[2], second[2]), max(first[3], second[3]))
    assert all(abs(a-b) < .02 for a, b in zip(combined, one[-1]["bounds"]))
    with Pdf.open(pasted_separately) as document:
        assert not document.check_pdf_syntax()
        parts = [value for key, value in document.pages[1].resources.XObject.items() if str(key).startswith("/PBObject")]
        paints = {tuple(str(op) for _, op in parse_content_stream(part) if str(op) in ("f", "Do")) for part in parts}
        assert paints == {("f",), ("Do",)}, paints
    moved_part = work / "single-pasted-part-moved.pdf"
    edit(pasted_separately, moved_part, "move", page=2, token=separate[-1]["token"], delta=[0, 8])
    assert [obj["bounds"] for obj in probe(moved_part, 2)[:-1]] == [obj["bounds"] for obj in separate[:-1]]
    assert source.read_bytes() == original

    invalid = work / "invalid.pdf"
    try:
        edit(source, invalid, "delete", token=999)
    except UserError:
        assert not invalid.exists()
    else:
        raise AssertionError("An invalid object token modified the PDF.")


def check_flip_selection(work):
    source = work / "flip-source.pdf"
    fixture(source)
    original = source.read_bytes()
    objects = probe(source)
    first, vector, _, group = objects
    anchor = (192, 170)
    chosen = (first, vector, group)

    def reflection(bounds, axis):
        x, y, right, top = bounds
        u, v = anchor
        if axis == "x":
            return (2*u-right, y, 2*u-x, top)
        return (x, 2*v-top, right, 2*v-y)

    def assert_bounds(actual, expected):
        assert all(abs(a-b) < .001 for a, b in zip(actual, expected)), (actual, expected)

    for axis in ("x", "y"):
        flipped, again = work / f"flip-{axis}.pdf", work / f"flip-again-{axis}.pdf"
        req = dict(action="object_edit", input=str(source), output=str(flipped), page_local=True,
                   object_edit=dict(operation="flip_selection", tokens=[item["token"] for item in chosen],
                                    anchor=list(anchor), selection_axis=axis, retain_selection=True))
        result = dispatch(req)
        assert result["changed_pages"] == [1]
        moved = result["moved_selection"]
        assert moved["page_position"] == 0 and not moved["text_tokens"]
        new = probe(flipped)
        assert [item["kind"] for item in new] == ["path", "path", "image", "form"]
        for before, after in zip(objects, new, strict=True):
            expected = reflection(before["bounds"], axis) if before in chosen else before["bounds"]
            assert_bounds(after["bounds"], expected)
        assert moved["object_tokens"] == [new[i]["token"] for i in (0, 1, 3)]
        with Pdf.open(source) as before, Pdf.open(flipped) as after:
            assert not after.check_pdf_syntax()
            assert after.pages[1].Contents.read_bytes() == before.pages[1].Contents.read_bytes()
            assert after.pages[0].Resources.XObject.Group.read_bytes() == after.pages[1].Resources.XObject.Group.read_bytes()
            assert after.pages[0].Resources.XObject.Group.read_bytes() == before.pages[0].Resources.XObject.Group.read_bytes()
            assert after.pages[0].Resources.XObject.Picture.read_bytes() == before.pages[0].Resources.XObject.Picture.read_bytes()
            assert any(str(op.operator) == "k" for op in parse_content_stream(after.pages[0]))
            assert sum(str(op.operator) == "re" for op in parse_content_stream(after.pages[0])) == 2

        dispatch({**req, "input": str(flipped), "output": str(again),
                  "object_edit": {**req["object_edit"], "tokens": moved["object_tokens"]}})
        for expected, actual in zip(objects, probe(again), strict=True):
            assert_bounds(actual["bounds"], expected["bounds"])
        with PdfDocument(again) as actual, PdfDocument(source) as expected:
            assert actual[0].render().to_pil().tobytes() == expected[0].render().to_pil().tobytes()

    invalid = work / "invalid-flip.pdf"
    try:
        dispatch({**req, "output": str(invalid), "object_edit": {**req["object_edit"], "selection_axis": "z"}})
    except UserError:
        assert not invalid.exists()
    else:
        raise AssertionError("Invalid reflection axis created a PDF draft.")
    assert source.read_bytes() == original


def check_object_order(work):
    source, expected, raised, restored = (work / f"order-{name}.pdf"
                                          for name in ("source", "expected", "raised", "restored"))
    intro = b"q 0 0 420 340 re W n /OC /Optional BDC "
    red = b"q 1 0 0 1 30 10 cm 0 1 1 0 k 35 92 100 80 re f Q "
    setup = b"q 90 90 130 100 re W n /Blend gs "
    form = b"/Panel Do "
    tail = (b"0 1 0 rg 190 118 58 45 re f Q EMC Q "
            b"BT /F 12 Tf 25 300 Td (Protected text) Tj ET "
            b"0 g 235 220 15 15 re f 235 220 15 15 re f "
            b"/OC /Optional BDC 1 1 0 rg 220 215 29 24 re f EMC")
    content = intro + red + setup + form + tail
    expected_content = intro + setup + form + b"Q " + red + setup + tail
    for target, stream in ((source, content), (expected, expected_content)):
        with Pdf.new() as pdf:
            page = pdf.add_blank_page(page_size=(420, 340))
            other = pdf.add_blank_page(page_size=(420, 340))
            ocg = pdf.make_indirect(Dictionary(Type=Name.OCG, Name="Layer with transparency"))
            pdf.Root.OCProperties = Dictionary(OCGs=Array([ocg]),
                                              D=Dictionary(Order=Array([ocg]), BaseState=Name.ON))
            layer = pdf.make_stream(b"0 0 1 rg 90 110 75 78 re f",
                                    Type=Name.XObject, Subtype=Name.Form, BBox=Array([0, 0, 420, 340]),
                                    Group=Dictionary(S=Name.Transparency, I=True), Resources=Dictionary())
            font = Dictionary(Type=Name.Font, Subtype=Name.Type1, BaseFont=Name.Helvetica)
            page.Resources = Dictionary(XObject=Dictionary(Panel=layer), Properties=Dictionary(Optional=ocg),
                                        ExtGState=Dictionary(Blend=Dictionary(ca=.63, BM=Name.Multiply)),
                                        Font=Dictionary(F=font))
            page.Contents = pdf.make_stream(stream)
            other.Contents = pdf.make_stream(b"0 0 0 rg 20 40 95 14 re f")
            pdf.save(target)

    def bitmap(path):
        with PdfDocument(path) as document:
            return document[0].render().to_pil().tobytes()

    original = source.read_bytes()
    red_shape, blue_group, clipped_green, duplicate_a, duplicate_b, optional = probe(source)
    assert red_shape["front_neighbor"] == blue_group["token"] and "back_neighbor" not in red_shape
    assert blue_group["front_neighbor"] == clipped_green["token"]
    assert "front_neighbor" not in clipped_green and "back_neighbor" not in duplicate_a
    assert duplicate_a["front_neighbor"] == duplicate_b["token"]
    assert "front_neighbor" not in duplicate_b and "back_neighbor" not in optional
    blocked = dispatch(dict(input=str(source), action="object_probe",
                            view=dict(blocked_objects=[blue_group["token"]])))["object_page"]["objects"]
    assert "front_neighbor" not in blocked[0]
    assert "back_neighbor" not in next(item for item in blocked if item["token"] == clipped_green["token"])

    def text_run(path):
        return dispatch(dict(input=str(path), action="text_probe"))["text_page"]["objects"][0]

    text = text_run(source)
    tracked = [text["block_token"], duplicate_a["token"], duplicate_b["token"], clipped_green["token"]]
    edit = dict(operation="raise_object", token=red_shape["token"], order_neighbor=blue_group["token"])
    req = dict(input=str(source), action="object_edit", output=str(raised), page_local=True, object_edit=edit,
               view=dict(track_working_tokens=tracked))
    result = dispatch(req)
    group, moved, green, copy_a, copy_b, _ = probe(raised)
    assert group["kind"] == "form" and moved["bounds"] == red_shape["bounds"]
    assert moved["back_neighbor"] == group["token"] and moved["front_neighbor"] == green["token"]
    assert result["moved_selection"]["object_tokens"] == [moved["token"]]
    assert result["working_remap"] == dict(zip(tracked, [text_run(raised)["block_token"], copy_a["token"],
                                                        copy_b["token"], green["token"]]))
    assert result["changed_pages"] == [1]
    assert text_run(raised)["glyphs"] == text["glyphs"]
    assert bitmap(raised) == bitmap(expected) and bitmap(raised) != bitmap(source)
    with Pdf.open(raised) as pdf:
        assert not pdf.check_pdf_syntax()
        assert pdf.pages[1].Contents.read_bytes() == b"0 0 0 rg 20 40 95 14 re f"
        assert len(pdf.Root.OCProperties.OCGs) == 1
        assert list(pdf.pages[0].Resources.XObject.keys()) == ["/Panel"]
        assert pdf.pages[0].Resources.XObject.Panel.Group.S == Name.Transparency

    dispatch({**req, "input": str(raised), "output": str(restored), "view": {},
              "object_edit": dict(operation="lower_object", token=moved["token"], order_neighbor=group["token"])})
    assert bitmap(restored) == bitmap(source)
    invalid = work / "invalid-order.pdf"
    for overrides in ({"view": {"blocked_objects": [blue_group["token"]]}},
                      {"object_edit": {**edit, "order_neighbor": clipped_green["token"]}},
                      {"object_edit": {**edit, "token": clipped_green["token"], "order_neighbor": duplicate_a["token"]}},
                      {"object_edit": {**edit, "token": duplicate_b["token"], "order_neighbor": optional["token"]}}):
        try:
            dispatch({**req, "output": str(invalid), **overrides})
        except UserError:
            assert not invalid.exists()
        else:
            raise AssertionError(f"Unsafe reorder created a draft: {overrides}")
    assert source.read_bytes() == original


def check_separated_selection(work):
    red = b"q 1 0 0 rg 10 10 60 60 re f Q "
    green = b"q 0 1 0 rg 20 20 60 60 re f Q "
    blue = b"q 0 0 1 rg 30 30 60 60 re f Q "
    top = b"0 g 40 40 10 10 re f "
    text = b"BT /F 18 Tf 24 32 Td (ABC) Tj ET "

    def write(path, data):
        with Pdf.new() as pdf:
            page = pdf.add_blank_page(page_size=(100, 100))
            font = Dictionary(Type=Name.Font, Subtype=Name.Type1, BaseFont=Name.Helvetica)
            page.Resources = Dictionary(Font=Dictionary(F=font))
            page.Contents = pdf.make_stream(data)
            pdf.save(path)

    def bitmap(path):
        with PdfDocument(path) as doc:
            return doc[0].render(scale=2).to_pil().tobytes()

    for label, low, middle, high in [
            ("paths", red, green, blue), ("mixed", text, green, blue),
            ("across-text", red, text, blue), ("texts", text, green, text.replace(b"ABC", b"XYZ"))]:
        source, expected, output, split = [work / f"{label}-{suffix}.pdf"
                                          for suffix in ("in", "expected", "out", "split")]
        write(source, low + middle + high + top)
        write(expected, middle + low + high + top)
        original = source.read_bytes()
        rows = dispatch(dict(action="page_inventory", input=str(source)))["inventory"]["items"]
        tokens = [r["object"] for r in (rows[2], rows[0]) if r.get("object")]
        edit = dict(operation="group_objects")
        if tokens:
            edit["tokens"] = tokens
        req = dict(input=str(source), action="object_edit", output=str(output), page_local=True,
                   object_edit=edit, view=dict(track_working_tokens=[rows[-1]["object"]]))
        if low == text:
            runs = dispatch(dict(action="text_probe", input=str(source)))["text_page"]["objects"]
            req["text_selection"] = [dict(token=r["block_token"], glyphs=list(range(len(r["glyphs"]))))
                                     for r in runs]
        if label == "paths":
            try:
                dispatch({**req, "view": dict(blocked_objects=[rows[1]["object"]])})
            except UserError:
                assert not output.exists()
            else:
                raise AssertionError("Moved across a locked object")
        result = dispatch(req)
        tree = dispatch(dict(action="page_inventory", input=str(output)))["inventory"]["items"]
        assert len(tree) == 3 and len(tree[1]["children"]) == 2, tree
        assert result["working_remap"][rows[-1]["object"]] == tree[-1]["object"]
        assert result["moved_selection"]["object_tokens"] == [tree[1]["object"]]
        assert bitmap(output) == bitmap(expected) != bitmap(source), label
        if label == "mixed":
            outer, expanded = work / "mixed-outer.pdf", work / "mixed-expanded.pdf"
            dispatch(dict(input=str(output), action="object_edit", output=str(outer), page_local=True,
                          object_edit=dict(operation="group_objects", tokens=[r["object"] for r in tree[1:]])))
            root = dispatch(dict(action="page_inventory", input=str(outer)))["inventory"]["items"][1]
            inner = root["children"][0]
            assert inner["text_group"]
            dispatch(dict(input=str(outer), action="object_edit", output=str(expanded), page_local=True,
                          object_edit=dict(operation="ungroup_objects", order_group=root["object"],
                                           order_group_path=root["id"], token=inner["member_order"]["token"])))
            parent = dispatch(dict(action="page_inventory", input=str(expanded)))["inventory"]["items"][1]
            assert parent["text_group"] and [r["kind"] for r in parent["children"]] == ["text", "path", "path"]
            assert bitmap(expanded) == bitmap(expected)
        dispatch(dict(input=str(output), action="object_edit", output=str(split), page_local=True,
                      object_edit=dict(operation="ungroup_objects", token=tree[1]["object"])))
        assert bitmap(split) == bitmap(expected)
        assert source.read_bytes() == original


def check_layer_move(work):
    source = work / "drag-original.pdf"
    paints = [f"q {r} {g} {b} rg {x} 12 50 42 re f Q ".encode()
              for x, (r,g,b) in enumerate(((1,0,0), (0,1,0), (0,0,1), (1,1,0), (1,0,1)), 4)]
    def write(path, order):
        with Pdf.new() as pdf:
            page = pdf.add_blank_page(page_size=(120,100))
            page.Contents = pdf.make_stream(b"".join(paints[i] for i in order))
            pdf.save(path)

    def verify(path, order):
        reference = work/"order-reference.pdf"
        write(reference, order)
        with Pdf.open(path) as pdf:
            assert not pdf.check_pdf_syntax()
        with PdfDocument(reference) as before, PdfDocument(path) as after:
            assert before[0].render(scale=2).to_pil().tobytes() == after[0].render(scale=2).to_pil().tobytes(), path
        return dispatch(dict(action="page_inventory", input=str(path)))["inventory"]["items"]

    def move(path, label, rows, target, edge, blocked=(), reject=False, step=0):
        def token(row):
            return row.get("object") or row.get("text") or row.get("member_text") or row["member_order"]["token"]
        parent = rows[0]["id"].rpartition("/")[0]
        dest = target["id"].rpartition("/")[0]
        edit = dict(operation="move_layers", token=token(rows[0]), tokens=list(map(token,rows)),
                    order_group_path=parent, order_neighbor=token(target), drop_parent=dest, drop_edge=edge)
        if parent:
            edit["order_group"] = int(parent.split("/")[0])
        if step:
            for field in ("order_neighbor", "drop_parent", "drop_edge"):
                del edit[field]
            edit["order_step"] = step
        output = work/f"drag-{label}.pdf"
        req = dict(action="object_edit", input=str(path), output=str(output), page_local=True, object_edit=edit,
                   view=dict(blocked_objects=list(blocked), track_working_tokens=list(blocked)))
        try:
            result = dispatch(req)
        except UserError:
            if not reject:
                raise
            assert not output.exists()
            return
        assert not reject
        tree = dispatch(dict(action="page_inventory", input=str(output)))["inventory"]["items"]
        for key in result["member_group_path"].split("/") if result["member_group_path"] else ():
            tree = next(r["children"] for r in tree if token(r) == int(key))
        assert result["order_member_token"] in list(map(token,tree))
        assert len(result["order_member_tokens"]) == len(rows)
        return output

    write(source,range(5))
    original = source.read_bytes()
    a,b,c,d,e = verify(source,range(5))
    def shortcut(rows, step, expected, blocked=()):
        label = f"key-{step}-" + "-".join(r["id"] for r in rows) + ("-blocked" if blocked else "")
        output = move(source, label, rows, rows[0], 0, blocked, expected is None, step)
        if expected is not None:
            verify(output, expected)
            with Pdf.open(output) as pdf:
                xs = [int(args[0])-4 for args, op in parse_content_stream(pdf.pages[0]) if str(op) == "re"]
                assert xs == expected, (xs, expected)

    shortcut([a], 1, [1,0,2,3,4])
    shortcut([e], -1, [0,1,2,4,3])
    shortcut([c,b], 1, [0,3,1,2,4])
    shortcut([d,b], -1, [1,0,3,2,4])
    shortcut([c,a], 1, [1,0,3,2,4])
    shortcut([c,a], 2, [1,3,4,0,2])
    shortcut([d,b], -2, [1,3,0,2,4])
    shortcut([e,b], 1, [0,2,1,3,4])
    shortcut([e], 1, None)
    shortcut([a], -2, None)
    shortcut([a,c], 1, None, [d["object"]])
    shortcut([a], 2, None, [c["object"]])
    shortcut([e], -2, None, [b["object"]])
    shortcut([c], 3, None)
    assert source.read_bytes() == original
    move(source,"locked",[a],d,-1,[b["object"]],True)
    move(source,"locked-source",[a],d,-1,[a["object"]],True)
    move(source,"locked-target",[a],d,-1,[d["object"]],True)
    raised = move(source,"above",[a],d,-1,[e["object"]])
    rows = verify(raised,[1,2,3,0,4])
    below = move(raised,"below",[rows[3]],rows[0],1)
    verify(below,range(5))
    verify(move(source,"batch",[c,a],e,-1),[1,3,4,0,2])

    def group(path, label, rows):
        output = work/f"drag-group-{label}.pdf"
        dispatch(dict(action="object_edit",input=str(path),output=str(output),page_local=True,
                      object_edit=dict(operation="group_objects", tokens=[r["object"] for r in rows])))
        return output
    first = group(source,"first",[a,b])
    ab,c,d,e = verify(first,range(5))
    second = group(first,"second",[d,e])
    ab,c,de = verify(second,range(5))
    verify(move(second,"key-group",[ab],ab,0,step=1),[2,0,1,3,4])
    member = ab["children"][0]
    swapped = move(second,"key-member",[member],member,0,step=2)
    left, middle, right = verify(swapped,[1,0,2,3,4])
    assert len(left["children"]) == len(right["children"]) == 2
    move(second,"key-parent-locked",[member],member,0,[ab["object"]],True,1)
    verify(move(second,"whole",[ab],de,-1),[2,3,4,0,1])
    move(second,"cycle",[ab],ab["children"][0],-1,reject=True)
    move(second,"locked-parent",[ab["children"][0]],de,0,[ab["object"]],True)
    move(second,"locked-destination",[c],de["children"][0],1,[de["object"]],True)
    nested = move(second,"nested",[ab],de,0)
    c,outer = verify(nested,[2,3,4,0,1])
    assert [r["kind"] for r in outer["children"]] == ["path","path","object_group"]
    inner = outer["children"][-1]
    moved = move(nested,"extract",[inner],c,1)
    ab,c,de = verify(moved,range(5))
    assert len(ab["children"]) == len(de["children"]) == 2
    cross = move(moved,"cross",[ab["children"][0]],de["children"][0],-1)
    bgroup,c,dagroup = verify(cross,[1,2,3,0,4])
    assert len(bgroup["children"]) == 1 and len(dagroup["children"]) == 3
    inside = move(cross,"inside",[dagroup["children"][0]],dagroup["children"][2],-1)
    bgroup,c,grouped = verify(inside,[1,2,0,4,3])
    last = move(inside,"last",[bgroup["children"][0]],grouped,0)
    c,grouped = verify(last,[2,0,4,3,1])
    assert len(grouped["children"]) == 4 and source.read_bytes() == original


    # A complete text object can travel into and back out of a group.
    mixed = work/"drag-text.pdf"
    with Pdf.new() as pdf:
        page = pdf.add_blank_page(page_size=(120,100))
        font = Dictionary(Type=Name.Font, Subtype=Name.Type1, BaseFont=Name.Helvetica)
        page.Resources = Dictionary(Font=Dictionary(F=font))
        page.Contents = pdf.make_stream(paints[0]+paints[1]+b"BT /F 18 Tf 15 24 Td (ABC) Tj ET")
        pdf.save(mixed)
    def tree(file):
        return dispatch(dict(action="page_inventory", input=str(file)))["inventory"]["items"]
    def identical(first, second):
        with PdfDocument(first) as before, PdfDocument(second) as after:
            assert before[0].render(scale=2).to_pil().tobytes() == after[0].render(scale=2).to_pil().tobytes()
    pair = group(mixed,"text",tree(mixed)[:2])
    ab,txt = tree(pair)
    move(pair,"locked-text",[txt],ab,0,[txt["text"]],True)
    split = work/"drag-split.pdf"
    with Pdf.open(mixed) as pdf:
        page = pdf.pages[0]
        page.Contents = pdf.make_stream(paints[0]+b"BT /F 18 Tf 15 24 Td (A) Tj (BC) Tj ET")
        pdf.save(split)
    art, start, end = tree(split)
    move(split,"partial-text",[start],art,1,reject=True)
    move(split,"partial-text-end",[end],art,1,reject=True)
    # The front two rows share one text matrix. Cross them as a unit.
    for count in (1, 2):
        label = f"front-{count}"
        path = work/f"{label}.pdf"
        ref = work/f"{label}-expected.pdf"
        shapes = b"".join(paints[:count])
        text = b"BT /F 18 Tf 15 24 Td (A) Tj (BC) Tj ET "
        with Pdf.open(mixed) as pdf:
            page = pdf.pages[0]
            page.Contents = pdf.make_stream(shapes + text)
            pdf.save(path)
            page.Contents = pdf.make_stream(b"q " + text + b"Q " + shapes)
            pdf.save(ref)
        if count == 2:
            path = group(path, label, tree(path)[:2])
        obj, first, last = tree(path)
        move(path, label+"-inside", [obj], first, -1, reject=True)
        move(path, label+"-locked", [obj], last, -1, [first["text"]], True)
        for step in (0, 2):
            name = f"{label}-{step}"
            front = move(path, name, [obj], last, -1, step=step)
            assert [r["kind"] for r in tree(front)] == ["text", "text", obj["kind"]]
            identical(ref, front)
            top = tree(front)[-1]
            back = move(front, name+"-back", [top], top, 0, step=-2)
            identical(path, back)
            bottom = tree(back)[0]
            again = move(back, name+"-again", [bottom], bottom, 0, step=2)
            identical(ref, again)

    keyed = move(pair,"key-text",[txt],txt,0,step=-1)
    assert [r["kind"] for r in tree(keyed)] == ["text", "object_group"]
    combined = move(pair,"text-in",[txt],ab,0)
    outer, = tree(combined)
    assert outer["text_group"] and outer["children"][-1]["kind"] == "text"
    identical(mixed,combined)
    restored = move(combined,"text-out",[outer["children"][-1]],outer,-1)
    assert [r["kind"] for r in tree(restored)] == ["object_group","text"]
    identical(mixed,restored)

    # Editing one invocation of a shared, transformed Form must not alter
    # another invocation or move the artwork on the page.
    shared = work/"drag-shared.pdf"
    nested_group_order_fixture(shared)
    first,second,foreign = tree(shared)
    inner = first["children"][0]["children"][0]
    target = second["children"][0]["children"][0]
    cross = move(shared,"across-shared",[inner["children"][1]],target,0)
    identical(shared,cross)
    left,right,unchanged = tree(cross)
    assert unchanged["kind"] == foreign["kind"]
    assert len(left["children"][0]["children"][0]["children"]) == 1
    assert len(right["children"][0]["children"][0]["children"]) == 3
    assert len(left["children"][1]["children"][0]["children"]) == 2
    with PdfDocument(shared) as before, PdfDocument(cross) as after:
        assert before[1].render().to_pil().tobytes() == after[1].render().to_pil().tobytes()


def check_group_objects(work):
    check_layer_move(work)
    check_separated_selection(work)
    source, grouped, moved = (work / f"group-{name}.pdf" for name in ("source", "result", "moved"))
    with Pdf.new() as pdf:
        page = pdf.add_blank_page(page_size=(420, 340))
        other = pdf.add_blank_page(page_size=(420, 340))
        ocg = pdf.make_indirect(Dictionary(Type=Name.OCG, Name="Source artwork"))
        pdf.Root.OCProperties = Dictionary(OCGs=Array([ocg]),
                                          D=Dictionary(Order=Array([ocg]), BaseState=Name.ON))
        panel = pdf.make_stream(b"0 0 1 rg 90 110 75 78 re f",
                                Type=Name.XObject, Subtype=Name.Form, BBox=Array([0, 0, 420, 340]),
                                Group=Dictionary(S=Name.Transparency, I=True), Resources=Dictionary())
        font = Dictionary(Type=Name.Font, Subtype=Name.Type1, BaseFont=Name.Helvetica)
        page.Resources = Dictionary(XObject=Dictionary(Panel=panel), Properties=Dictionary(Optional=ocg),
                                    ExtGState=Dictionary(Blend=Dictionary(ca=.63, BM=Name.Multiply)),
                                    Font=Dictionary(F=font))
        page.Contents = pdf.make_stream(
            b".85 .98 .8 rg 10 5 390 315 re f "
            b"q 0.85 .23 -.12 0.94 50 30 cm /OC /Optional BDC "
            b"q 1 0 0 1 30 10 cm 0 1 1 0 k 35 92 100 80 re f Q "
            b"q 90 90 130 100 re W n /Blend gs /Panel Do "
            b"0 1 0 rg 190 118 58 45 re f Q EMC Q "
            b"BT /F 12 Tf 25 300 Td (Protected text) Tj ET "
            b"0 g 235 220 15 15 re f 235 220 15 15 re f"
        )
        other.Contents = pdf.make_stream(b"0 0 0 rg 20 40 95 14 re f")
        pdf.save(source)

    def bitmap(path):
        with PdfDocument(path) as document:
            return document[0].render(scale=2).to_pil().tobytes()

    original = source.read_bytes()
    backdrop, red, blue, green, identical_a, identical_b = probe(source)
    assert red["group_neighbor"] == blue["token"]
    assert blue["group_neighbor"] == green["token"]
    assert "group_neighbor" not in green
    tracked = [identical_a["token"], identical_b["token"], green["token"]]
    req = dict(input=str(source), action="object_edit", output=str(grouped), page_local=True,
               object_edit=dict(operation="group_objects", tokens=[blue["token"], red["token"]]),
               view=dict(track_working_tokens=tracked))
    result = dispatch(req)
    assert result["changed_pages"] == [1]
    background, group, untouched, a, b = probe(grouped)
    assert background["bounds"] == backdrop["bounds"] and untouched["bounds"] == green["bounds"]
    assert group["kind"] == "form" and result["moved_selection"]["object_tokens"] == [group["token"]]
    assert result["working_remap"] == dict(zip(tracked, [a["token"], b["token"], untouched["token"]]))
    assert bitmap(grouped) == bitmap(source)
    with Pdf.open(grouped) as pdf:
        assert not pdf.check_pdf_syntax()
        assert pdf.pages[1].Contents.read_bytes() == b"0 0 0 rg 20 40 95 14 re f"
        form = next(value for value in pdf.pages[0].Resources.XObject.values() if value.get("/PBObjectGroup"))
        assert "/Group" not in form and form.Resources.XObject.Panel.Group.S == Name.Transparency
        assert all(any(str(op.operator) == kind for op in parse_content_stream(form)) for kind in ("k", "f", "Do", "W"))

    inventory = dispatch(dict(action="page_inventory", input=str(grouped)))["inventory"]
    assert len(inventory["layers"]) == 1
    entry = next(item for item in inventory["items"] if item.get("object") == group["token"])
    assert entry["kind"] == "object_group" and entry["group_number"] == 1 and len(entry["layers"]) == 1
    assert [child["kind"] for child in entry["children"]] == ["path", "group"]
    assert inventory["items"][3]["kind"] == "text"

    two_groups = work / "two-groups.pdf"
    dispatch({**req, "input": str(grouped), "output": str(two_groups), "view": {},
              "object_edit": dict(operation="group_objects", tokens=[a["token"], b["token"]])})
    tree = dispatch(dict(action="page_inventory", input=str(two_groups)))["inventory"]["items"]
    assert [item["group_number"] for item in tree if item["kind"] == "object_group"] == [1, 2]
    assert bitmap(two_groups) == bitmap(source)

    dispatch(dict(action="object_edit", input=str(grouped), output=str(moved), page_local=True,
                  object_edit=dict(operation="move", token=group["token"], delta=[12, -9])))
    _, translated, unchanged, *_ = probe(moved)
    expected = tuple(value+(12 if i%2 == 0 else -9) for i, value in enumerate(group["bounds"]))
    assert all(abs(a-b) < .001 for a, b in zip(translated["bounds"], expected))
    assert unchanged["bounds"] == untouched["bounds"]
    assert bitmap(moved) != bitmap(grouped)
    moved_tree = dispatch(dict(action="page_inventory", input=str(moved)))["inventory"]["items"]
    assert next(item["group_number"] for item in moved_tree if item["kind"] == "object_group") == 1

    shared, named, reset = (work / f"group-{name}.pdf" for name in ("shared", "named", "reset"))
    with Pdf.open(grouped) as pdf:
        page, other = pdf.pages
        resource = next(name for name, value in page.Resources.XObject.items() if value.get("/PBObjectGroup"))
        other.Resources = page.Resources
        other.Contents = pdf.make_stream(f"{resource} Do".encode("ascii"))
        page.Contents = pdf.make_stream(page.Contents.read_bytes() + f"\nq 1 0 0 1 30 55 cm {resource} Do Q".encode("ascii"))
        pdf.save(shared)
    group, same_form = [item for item in probe(shared) if item.get("object_group")]
    req_rename = dict(action="object_edit", input=str(shared), output=str(named), page_local=True,
                      object_edit=dict(operation="rename_object_group", token=group["token"],
                                       group_name="  Přední   kresba  "),
                      view=dict(track_working_tokens=[same_form["token"]]))
    rename_result = dispatch(req_rename)
    assert rename_result["changed_pages"] == [1]
    assert rename_result["moved_selection"]["object_tokens"] == [group["token"]]
    assert rename_result["working_remap"] == {same_form["token"]: same_form["token"]}
    assert bitmap(named) == bitmap(shared)
    by_token = {item["token"]: item for item in probe(named)}
    assert by_token[group["token"]]["group_name"] == "Přední kresba"
    assert "group_name" not in by_token[same_form["token"]]
    for number, expected in ((1, ["Přední kresba", None]), (2, [None])):
        tree = dispatch(dict(action="page_inventory", input=str(named), view=dict(page=number)))["inventory"]["items"]
        assert [item.get("name") for item in tree if item["kind"] == "object_group"] == expected
    with Pdf.open(named) as pdf:
        assert not pdf.check_pdf_syntax()
        renamed = next(value for value in pdf.pages[0].Resources.XObject.values() if "/PBGroupName" in value)
        original_form = next(value for value in pdf.pages[1].Resources.XObject.values() if value.get("/PBObjectGroup"))
        assert renamed.PBGroupNumber == original_form.PBGroupNumber
        assert renamed.read_bytes() == original_form.read_bytes()

    # Delete one occurrence as a single canvas edit and preserve the locks
    # on two geometrically identical survivors and the shared Form elsewhere.
    deleted = work / "group-deleted.pdf"
    paints = probe(named)
    first, second = [item["token"] for item in paints if item.get("object_group")]
    duplicate_paths = [item["token"] for item in paints if item["bounds"] == a["bounds"]]
    assert len(duplicate_paths) == 2
    tree = dispatch(dict(action="page_inventory", input=str(named)))["inventory"]["items"]
    text_token = next(item["text"] for item in tree if item["kind"] == "text")
    tracked = [second, *duplicate_paths, text_token]
    delete_request = dict(action="object_edit", input=str(named), output=str(deleted), page_local=True,
                          object_edit=dict(operation="delete", token=first),
                          view=dict(blocked_objects=tracked, track_working_tokens=tracked))
    original_named = named.read_bytes()
    deleted_result = dispatch(delete_request)
    assert deleted_result["changed_pages"] == [1]
    remaining = probe(deleted)
    assert len(remaining) == len(paints) - 1
    assert [item["bounds"] for item in remaining] == [item["bounds"] for item in paints if item["token"] != first]
    assert deleted_result["working_remap"] == {token: token - 1 for token in tracked}
    assert [item.get("group_name") for item in remaining if item.get("object_group")] == [None]
    with Pdf.open(deleted) as pdf:
        assert not pdf.check_pdf_syntax()
    with PdfDocument(named) as before, PdfDocument(deleted) as after:
        assert before[0].render(scale=2).to_pil().tobytes() != after[0].render(scale=2).to_pil().tobytes()
        assert before[1].render(scale=2).to_pil().tobytes() == after[1].render(scale=2).to_pil().tobytes()
    for tokens in ([second], [first, second]):
        rejected = work / "locked-group-delete.pdf"
        try:
            dispatch({**delete_request, "output": str(rejected), "object_edit": dict(operation="delete", tokens=tokens)})
        except UserError:
            assert not rejected.exists()
        else:
            raise AssertionError("Delete accepted a locked group")
    assert named.read_bytes() == original_named

    rename = req_rename["object_edit"]
    dispatch({**req_rename, "input": str(named), "output": str(reset), "object_edit": {**rename, "group_name": ""}})
    assert not any("group_name" in item for item in probe(reset))
    assert bitmap(reset) == bitmap(shared)
    for overrides in ({"view": {"blocked_objects": [group["token"]]}},
                      {"object_edit": {**rename, "token": backdrop["token"]}},
                      {"object_edit": {**rename, "group_name": "A"*161}}):
        rejected = work / "invalid-group-name.pdf"
        try:
            dispatch({**req_rename, "output": str(rejected), **overrides})
        except UserError:
            assert not rejected.exists()
        else:
            raise AssertionError("Invalid group rename changed the PDF")

    invalid = work / "invalid-group.pdf"
    edit = req["object_edit"]
    for overrides in ({"view": {"blocked_objects": [blue["token"]]}},
                      {"object_edit": {**edit, "tokens": [red["token"]]}},
                      {"object_edit": {**edit, "tokens": [red["token"], red["token"]]}},
                      {"object_edit": {**edit, "tokens": [green["token"], identical_a["token"]]}}):
        try:
            dispatch({**req, "output": str(invalid), **overrides})
        except UserError:
            assert not invalid.exists()
        else:
            raise AssertionError(f"An incompatible selection created a group: {overrides}")
    assert source.read_bytes() == original


def check_shading_and_group_order(work):
    def bitmap(path):
        with PdfDocument(path) as pdf:
            return pdf[0].render(scale=2).to_pil().tobytes()

    def edit(path, output, operation, *, blocked=(), **selection):
        output = work / (output + ".pdf")
        result = dispatch(dict(action="object_edit", input=str(path), output=str(output), page_local=True,
                               view=dict(blocked_objects=list(blocked)), object_edit=dict(operation=operation, **selection)))
        with Pdf.open(output) as pdf:
            assert not pdf.check_pdf_syntax()
        return output, result

    source = work / "shading-and-groups.pdf"
    with Pdf.new() as pdf:
        page = pdf.add_blank_page(page_size=(360, 320))
        gradient = Dictionary(ShadingType=2, ColorSpace=Name.DeviceRGB, Coords=Array([40, 40, 120, 40]),
                              Extend=Array([True, True]), Function=Dictionary(
                                  FunctionType=2, Domain=Array([0, 1]), C0=Array([1, 0, 0]), C1=Array([0, 0, 1]), N=1))
        page.Resources = Dictionary(Shading=Dictionary(Gradient=gradient),
                                    Font=Dictionary(F=Dictionary(Subtype=Name.Type1, BaseFont=Name.Helvetica)))
        page.Contents = pdf.make_stream(b".8 g 15 15 220 205 re f q 40 40 80 65 re W n /Gradient sh Q "
                                        b"1 0 0 rg 70 70 55 55 re f 0 0 1 rg 90 90 55 55 re f 0 1 0 rg 108 108 55 55 re f "
                                        b"BT /F 10 Tf 35 260 Td (Text border) Tj ET 0 g 150 100 48 48 re f ")
        pdf.save(source)
    before = probe(source)
    assert [item["kind"] for item in before] == ["path", "shading", "path", "path", "path", "path"]
    shading = before[1]
    tree = dispatch(dict(action="page_inventory", input=str(source)))["inventory"]["items"]
    assert next(item for item in tree if item["kind"] == "shading")["object"] == shading["token"]
    assert tuple(shading["bounds"]) == (40, 40, 120, 105)
    shifted, _ = edit(source, "shift-gradient", "move", token=shading["token"], delta=[25, 15])
    assert tuple(probe(shifted)[1]["bounds"]) == (65, 55, 145, 120)

    # Some placed files nest the shading and a compatibility section inside
    # the clip's save, so the clip is not immediately next to the paint.
    nested = work / "nested-shading-clip.pdf"
    with Pdf.open(source) as pdf:
        page = pdf.pages[0]
        content = page.Contents.read_bytes().replace(b"/Gradient sh Q ", b"q BX /Gradient sh EX Q Q ", 1)
        page.Contents = pdf.make_stream(content)
        pdf.save(nested)
    nested_shading = probe(nested)[1]
    shifted_nested, _ = edit(nested, "shift-nested-gradient", "move", token=nested_shading["token"], delta=[25, 15])
    assert tuple(probe(shifted_nested)[1]["bounds"]) == (65, 55, 145, 120)
    assert bitmap(shifted_nested) == bitmap(shifted)

    grouped, _ = edit(source, "group", "group_objects", tokens=[before[2]["token"], before[3]["token"]])
    assert bitmap(grouped) == bitmap(source)
    items = probe(grouped)
    group = items[2]
    assert group["object_group"]
    up, _ = edit(grouped, "step-up", "raise_object", token=group["token"], order_neighbor=group["front_neighbor"])
    group_up = probe(up)[3]
    assert group_up["object_group"] and group_up["bounds"] == group["bounds"] and bitmap(up) != bitmap(grouped)
    down, _ = edit(up, "step-down", "lower_object", token=group_up["token"], order_neighbor=group_up["back_neighbor"])
    assert bitmap(down) == bitmap(grouped)
    top, _ = edit(grouped, "to-front", "raise_to_front", token=group["token"], order_neighbor=group["front_neighbor"])
    assert bitmap(top) == bitmap(up)  # Text remains a boundary even for this command.
    bottom, _ = edit(grouped, "to-back", "lower_to_back", token=group["token"], order_neighbor=group["back_neighbor"])
    assert probe(bottom)[0]["object_group"] and bitmap(bottom) != bitmap(grouped)
    guarded, _ = edit(grouped, "locked-bottom", "lower_to_back", token=group["token"],
                      order_neighbor=group["back_neighbor"], blocked=[items[0]["token"]])
    assert probe(guarded)[1]["object_group"]

    moved, _ = edit(up, "translated", "move", token=group_up["token"], delta=[45, 15])
    moved_group = next(item for item in probe(moved) if item.get("object_group"))
    ungrouped, result = edit(moved, "ungroup", "ungroup_objects", token=moved_group["token"])
    assert bitmap(ungrouped) == bitmap(moved)
    retained = result["moved_selection"]["object_tokens"]
    members = [item for item in probe(ungrouped) if item["token"] in retained]
    assert len(retained) == 2 and [item["kind"] for item in members] == ["path", "path"]
    independently_moved, _ = edit(ungrouped, "move-member", "move", token=members[0]["token"], delta=[105, 0])
    assert any(item["bounds"][0] > members[0]["bounds"][0] + 104 and item["bounds"][2] > 220
               for item in probe(independently_moved))
    assert bitmap(independently_moved) != bitmap(ungrouped)

    inline = work / "inline-image.pdf"
    with Pdf.new() as pdf:
        page = pdf.add_blank_page()
        page.Contents = pdf.make_stream(b"q 40 0 0 40 50 50 cm BI /W 1 /H 1 /CS /RGB /BPC 8 ID \xff\x00\x00 EI Q")
        pdf.save(inline)
    image, = probe(inline)
    assert image["kind"] == "inline_image" and tuple(image["bounds"]) == (50, 50, 90, 90)
    tree = dispatch(dict(action="page_inventory", input=str(inline)))["inventory"]["items"]
    assert tree[0]["object"] == image["token"]
    moved, _ = edit(inline, "moved-inline-image", "move", token=image["token"], delta=[25, 15])
    assert tuple(probe(moved)[0]["bounds"]) == (75, 65, 115, 105)



def check_group_member_order(work):
    source, grouped, shared = (work / f"member-order-{name}.pdf" for name in ("source", "grouped", "shared"))
    base = b".87 .9 .94 rg 0 0 510 350 re f "
    transform = b"q .95 .10 -.08 .90 16 24 cm "
    paints = [
        b"q 32 30 110 110 re W n /Multiply gs 1 .15 0 rg 20 25 155 140 re f Q ",
        b"q 1 0 0 1 18 2 cm /Glaze Do Q ",
        b"q .84 0 0 .76 44 12 cm /Inner Do Q ",
    ]
    tail = b"Q 0 g 365 184 12 14 re f "
    with Pdf.new() as pdf:
        page = pdf.add_blank_page(page_size=(510, 350))
        pdf.add_blank_page(page_size=(510, 350))
        glaze = pdf.make_stream(b"0 .1 .85 rg 64 71 117 101 re f",
                                Type=Name.XObject, Subtype=Name.Form, BBox=Array([0, 0, 197, 194]),
                                Group=Dictionary(S=Name.Transparency, I=True), Resources=Dictionary())
        inner = pdf.make_stream(b"0 .69 0 rg 81 49 108 90 re f 1 .9 .2 rg 102 64 12 17 re f",
                                Type=Name.XObject, Subtype=Name.Form, BBox=Array([0, 0, 197, 194]),
                                Resources=Dictionary(), PBObjectGroup=True, PBGroupNumber=1, PBGroupName="Vnořená")
        page.Resources = Dictionary(XObject=Dictionary(Glaze=glaze, Inner=inner),
                                    ExtGState=Dictionary(Multiply=Dictionary(BM=Name.Multiply, ca=.75)))
        page.Contents = pdf.make_stream(base + transform + b"".join(paints) + tail)
        pdf.save(source)

    tokens = [item["token"] for item in probe(source)[1:4]]
    dispatch(dict(action="object_edit", input=str(source), output=str(grouped), page_local=True,
                  object_edit=dict(operation="group_objects", tokens=tokens)))
    with Pdf.open(grouped) as pdf:
        page, other = pdf.pages
        resource, group_form = next((name, value) for name, value in page.Resources.XObject.items()
                                    if value.get("/PBGroupNumber") == 2)
        group_form.PBGroupName = "Tisková kresba"
        suffix = f"q 1 0 0 1 254 18 cm {resource} Do Q".encode("ascii")
        page.Contents = pdf.make_stream(page.Contents.read_bytes() + b" " + suffix)
        other.Resources = page.Resources
        other.Contents = pdf.make_stream(suffix)
        pdf.save(shared)

    def members(path):
        tree = dispatch(dict(action="page_inventory", input=str(path)))["inventory"]["items"]
        groups = [node for node in tree if node["kind"] == "object_group"]
        return groups[0], groups[1]

    group, same_form = members(shared)
    labels = ["path", "group", "object_group"]
    assert group["name"] == "Tisková kresba"
    assert [node["kind"] for node in group["children"]] == labels
    assert all("object" not in node for node in group["children"])
    assert all("member_order" in node for node in group["children"][-1]["children"])
    first, middle, last = [node["member_order"] for node in group["children"]]
    tracked = [same_form["object"]]
    original = shared.read_bytes()
    for operation, selected, adjacent, expected_order in (
        ("raise_object", first, middle, [1, 0, 2]),
        ("raise_to_front", first, middle, [1, 2, 0]),
        ("lower_object", last, middle, [0, 2, 1]),
        ("lower_to_back", last, middle, [2, 0, 1]),
    ):
        result_path = work / f"member-order-{operation}.pdf"
        req = dict(action="object_edit", input=str(shared), output=str(result_path), page_local=True,
                   object_edit=dict(operation=operation, order_group=group["object"], token=selected["token"],
                                    order_neighbor=adjacent["token"]),
                   view=dict(blocked_objects=tracked, track_working_tokens=tracked))
        result = dispatch(req)
        assert result["changed_pages"] == [1]
        assert result["working_remap"] == {token: token for token in tracked}
        revised, untouched = members(result_path)
        assert revised["name"] == group["name"] and revised["object"] == group["object"]
        assert untouched == same_form
        assert [node["kind"] for node in revised["children"]] == [labels[i] for i in expected_order]
        followed = next(node for node in revised["children"] if node["member_order"]["token"] == result["order_member_token"])
        assert followed["kind"] == ("path" if selected == first else "object_group")
        reference = work / f"member-order-reference-{operation}.pdf"
        with Pdf.open(shared) as pdf:
            page = pdf.pages[0]
            original_form = page.Resources.XObject[resource]
            expected_form = pdf.make_stream(b"".join(paints[i] for i in expected_order),
                                            Type=Name.XObject, Subtype=Name.Form,
                                            BBox=original_form.BBox, Resources=original_form.Resources)
            page.Resources.XObject.Expected = expected_form
            page.Contents = pdf.make_stream(base + transform + b"/Expected Do " + tail + suffix)
            pdf.save(reference)
        with Pdf.open(result_path) as pdf:
            assert not pdf.check_pdf_syntax()
        with PdfDocument(reference) as expected, PdfDocument(result_path) as actual, PdfDocument(shared) as before:
            assert expected[0].render(scale=2).to_pil().tobytes() == actual[0].render(scale=2).to_pil().tobytes()
            assert before[0].render(scale=2).to_pil().tobytes() != actual[0].render(scale=2).to_pil().tobytes()
            assert before[1].render(scale=2).to_pil().tobytes() == actual[1].render(scale=2).to_pil().tobytes()
        opposite = {
            "raise_object": ("lower_object", "back_neighbor"), "raise_to_front": ("lower_to_back", "back_neighbor"),
            "lower_object": ("raise_object", "front_neighbor"), "lower_to_back": ("raise_to_front", "front_neighbor"),
        }
        restore_op, neighbor_key = opposite[operation]
        order = followed["member_order"]
        restored_path = work / f"member-order-restored-{operation}.pdf"
        dispatch({**req, "input": str(result_path), "output": str(restored_path),
                  "object_edit": {**req["object_edit"], "operation": restore_op,
                                  "token": order["token"], "order_neighbor": order[neighbor_key]}})
        with PdfDocument(shared) as expected, PdfDocument(restored_path) as actual:
            assert expected[0].render(scale=2).to_pil().tobytes() == actual[0].render(scale=2).to_pil().tobytes()

    rejected = work / "member-order-rejected.pdf"
    for overrides in ({"view": {"blocked_objects": [group["object"]]}},
                      {"object_edit": {**req["object_edit"], "order_neighbor": first["token"]}}):
        try:
            dispatch({**req, "output": str(rejected), **overrides})
        except UserError:
            assert not rejected.exists()
        else:
            raise AssertionError("Group member reorder accepted a blocked or stale target")
    assert shared.read_bytes() == original


def nested_group_order_fixture(path, *, changed=False):
    with Pdf.new() as pdf:
        def form(name, data, box, **xobjects):
            return pdf.make_stream(data, Type=Name.XObject, Subtype=Name.Form, BBox=Array(box),
                                   Resources=Dictionary(XObject=Dictionary(**xobjects)),
                                   PBObjectGroup=True, PBGroupName=name)

        shade = pdf.make_stream(b"0 .2 .9 rg 16 15 48 32 re f", Type=Name.XObject, Subtype=Name.Form,
                                BBox=Array([0, 0, 75, 58]), Group=Dictionary(S=Name.Transparency, I=True),
                                Resources=Dictionary())
        red = b"q 4 4 46 36 re W n 1 .2 .15 rg 0 0 63 47 re f Q "
        blue = b"q 1 0 0 1 2 4 cm /Shade Do Q "
        inner = form("Vnitřní", red+blue, [0, 0, 75, 58], Shade=shade)
        changed_inner = form("Vnitřní", blue+red, [0, 0, 75, 58], Shade=shade) if changed else inner

        # Both invocations even use the same resource name in the input.
        inner_pair = b"/Original Do q 1 0 0 1 88 0 cm /Original Do Q"
        middle = form("Střední", inner_pair, [0, 0, 164, 58], Original=inner)
        changed_middle = form("Střední", inner_pair.replace(b"/Original Do", b"/Edited Do", 1),
                              [0, 0, 164, 58], Edited=changed_inner, Original=inner)
        outer_pair = b"/Original Do q 1 0 0 1 0 86 cm /Original Do Q"
        outer = form("Vnější", outer_pair, [0, 0, 164, 145], Original=middle)
        changed_outer = form("Vnější", outer_pair.replace(b"/Original Do", b"/Edited Do", 1),
                             [0, 0, 164, 145], Edited=changed_middle, Original=middle)

        # A regular imported Form is outside the editable group hierarchy.
        foreign = pdf.make_stream(b"/Inner Do", Type=Name.XObject, Subtype=Name.Form,
                                  BBox=inner.BBox, Resources=Dictionary(XObject=Dictionary(Inner=inner)))
        for number in range(2):
            page = pdf.add_blank_page(page_size=(460, 360))
            page.Resources = Dictionary(XObject=Dictionary(Edited=changed_outer if number == 0 else outer,
                                                          Original=outer, Foreign=foreign))
            first = b"/Edited" if changed and number == 0 else b"/Original"
            page.Contents = pdf.make_stream(b"q .90 .06 -.08 .98 14 33 cm " + first + b" Do Q "
                                            b"q 1 0 0 1 237 29 cm /Original Do Q "
                                            b"q 1 0 0 1 86 236 cm /Foreign Do Q")
        pdf.save(path)


def check_deep_inventory(work):
    import json
    from engine import respond
    from page_inventory import encode_deep_inventory
    path = work / "deep-inventory.pdf"
    with Pdf.new() as pdf:
        page = pdf.add_blank_page()
        resources = Dictionary(XObject=Dictionary())
        for level in range(550):
            form = pdf.make_stream(b"/Child Do" if level else b"0 0 10 10 re f",
                                   Type=Name.XObject, Subtype=Name.Form, BBox=Array([0, 0, 10, 10]),
                                   PBObjectGroup=True, Resources=resources)
            resources = Dictionary(XObject=Dictionary(Child=form))
        page.Resources = resources
        page.Contents = pdf.make_stream(b"/Child Do")
        pdf.save(path)
    payload = dict(action="page_inventory", input=str(path))
    message, _ = respond(json.dumps(payload))
    assert message.count('"kind": "object_group"') == 550 and '"limited": false' in message
    with Pdf.open(path, allow_overwriting_input=True) as pdf:
        top = pdf.pages[0].Resources.XObject.Child
        top.Resources.XObject.Child = top
        pdf.save(path)
    result = dispatch(payload)
    assert result["inventory"]["limited"]
    assert encode_deep_inventory(result) == json.dumps(result)


def check_nested_group_split(work):
    source = work / "stack-source.pdf"
    with Pdf.new() as pdf:
        page = pdf.add_blank_page(page_size=(160, 100))
        page.Contents = pdf.make_stream(b" ".join(
            f"q {i%2} 0 {1-i%2} rg {i*9} 20 18 40 re f Q".encode() for i in range(13)))
        pdf.save(source)

    def bitmap(path):
        with PdfDocument(path) as doc:
            return doc[0].render(scale=2).to_pil().tobytes()

    def tree(path):
        inventory = dispatch(dict(action="page_inventory", input=str(path)))["inventory"]
        assert not inventory["limited"]
        return inventory["items"]

    def edit(path, output, operation, **args):
        return dispatch(dict(action="object_edit", input=str(path), output=str(output), page_local=True,
                             object_edit=dict(operation=operation, **args)))

    current = source
    for level in range(1, 13):
        first, second, *_ = tree(current)
        output = work / f"stack-{level}.pdf"
        edit(current, output, "group_objects", tokens=[second["object"], first["object"]])
        current = output
    root, = tree(current)
    parent = root
    for level in range(12, 1, -1):
        assert parent["group_number"] == level
        child, sibling = parent["children"]
        assert sibling["kind"] == "path" and child["kind"] == "object_group"
        if level > 2:
            parent = child
    assert len(child["children"]) == 2
    assert bitmap(current) == bitmap(source)
    split = work / "stack-split.pdf"
    result = edit(current, split, "ungroup_objects", order_group=root["object"],
                  order_group_path=parent["id"], token=child["member_order"]["token"])
    node, = tree(split)
    for _ in range(10):
        node = node["children"][0]
    assert node["group_number"] == 2
    assert [r["kind"] for r in node["children"]] == ["path"] * 3
    assert result["order_member_tokens"] == [r["member_order"]["token"] for r in node["children"][:2]]
    assert bitmap(split) == bitmap(source)
    outer = work / "stack-outer.pdf"
    edit(current, outer, "ungroup_objects", token=root["object"])
    group, sibling = tree(outer)
    assert group["group_number"] == 11 and sibling["kind"] == "path"
    assert bitmap(outer) == bitmap(source)


def check_nested_group_member_order(work):
    check_nested_group_split(work)
    check_deep_inventory(work)
    source, expected, actual, restored = (work/f"nested-{name}.pdf" for name in ("source", "expected", "edited", "restored"))
    nested_group_order_fixture(source)
    nested_group_order_fixture(expected, changed=True)

    def tree(path, page=1):
        return dispatch(dict(action="page_inventory", input=str(path), view=dict(page=page)))["inventory"]["items"]

    inventory = tree(source)
    root, shared, imported = inventory
    assert [row["name"] for row in (root, shared)] == ["Vnější", "Vnější"]
    middle = root["children"][0]
    inner = middle["children"][0]
    assert [middle["name"], inner["name"]] == ["Střední", "Vnitřní"]
    assert all("object" not in row for row in (middle, inner, *inner["children"]))
    assert all("member_order" not in row for row in imported["children"][0]["children"])
    first, second = [node["member_order"] for node in inner["children"]]
    request = dict(action="object_edit", input=str(source), output=str(actual), page_local=True,
                   object_edit=dict(operation="raise_object", order_group=root["object"], order_group_path=inner["id"],
                                    token=first["token"], order_neighbor=second["token"]),
                   view=dict(blocked_objects=[shared["object"]], track_working_tokens=[shared["object"]]))
    snapshot = source.read_bytes()
    split = work/"split-shared.pdf"
    dispatch({**request, "output": str(split),
              "object_edit": dict(operation="ungroup_objects", order_group=root["object"],
                                  order_group_path=middle["id"], token=inner["member_order"]["token"])})
    edited, untouched, foreign = tree(split)
    assert untouched == shared and foreign == imported and tree(split, 2) == tree(source, 2)
    assert edited["children"][1] == root["children"][1]
    assert [r["kind"] for r in edited["children"][0]["children"]] == ["path", "group", "object_group"]
    with PdfDocument(source) as before, PdfDocument(split) as after:
        assert before[0].render(scale=2).to_pil().tobytes() == after[0].render(scale=2).to_pil().tobytes()
    result = dispatch(request)
    assert result["changed_pages"] == [1]
    assert result["working_remap"] == {shared["object"]: shared["object"]}
    revised, unchanged, foreign = tree(actual)
    assert unchanged == shared and foreign == imported
    assert revised["children"][1] == root["children"][1]
    assert revised["children"][0]["children"][1] == middle["children"][1]
    edited_inner = revised["children"][0]["children"][0]
    assert edited_inner["id"] == inner["id"]
    assert [row["kind"] for row in edited_inner["children"]] == ["group", "path"]
    current = edited_inner["children"][1]["member_order"]
    assert current["token"] == result["order_member_token"]
    assert tree(actual, 2) == tree(source, 2)
    with Pdf.open(actual) as pdf:
        assert not pdf.check_pdf_syntax()
    with PdfDocument(actual) as edited, PdfDocument(expected) as reference:
        for i in range(len(reference)):
            assert edited[i].render(scale=2).to_pil().tobytes() == reference[i].render(scale=2).to_pil().tobytes()

    change = request["object_edit"]
    dispatch({**request, "input": str(actual), "output": str(restored),
              "object_edit": {**change, "operation": "lower_object", "token": current["token"],
                              "order_neighbor": current["back_neighbor"]}})
    with PdfDocument(source) as before, PdfDocument(restored) as after:
        assert before[0].render(scale=2).to_pil().tobytes() == after[0].render(scale=2).to_pil().tobytes()

    rejected = work/"nested-rejected.pdf"
    for overrides in ({"view": {"blocked_objects": [root["object"]]}},
                      {"object_edit": {**change, "order_group": imported["object"],
                                       "order_group_path": imported["children"][0]["id"]}},
                      {"object_edit": {**change, "order_group_path": f'{inner["id"]}/0'}},
                      {"object_edit": {**change, "order_group_path": f'{inner["id"]}/999'}},
                      {"object_edit": {**change, "order_group_path": "/".join([str(root["object"])]*9)}}):
        try:
            dispatch({**request, "output": str(rejected), **overrides})
        except UserError:
            assert not rejected.exists()
        else:
            raise AssertionError("Invalid nested target affected the output")
    assert source.read_bytes() == snapshot


def check_extract_group_member(work):
    fixture = work / "extract-fixtures"
    fixture.mkdir()
    check_group_member_order(fixture)
    source = fixture / "member-order-shared.pdf"
    original = source.read_bytes()

    def tree(path, page=1):
        return dispatch(dict(action="page_inventory", input=str(path), view=dict(page=page)))["inventory"]["items"]

    inventory = tree(source)
    group, shared = [item for item in inventory if item["kind"] == "object_group"]
    position = inventory.index(group)
    members = group["children"]
    assert all(item["member_order"]["extractable"] for item in members)
    for index in range(len(members)):
        target = work/f"extracted-{index}.pdf"
        req = dict(action="object_edit", input=str(source), output=str(target), page_local=True,
                   object_edit=dict(operation="extract_group_member", order_group=group["object"],
                                    order_group_path=group["id"], token=members[index]["member_order"]["token"]),
                   view=dict(blocked_objects=[shared["object"]], track_working_tokens=[shared["object"]]))
        result = dispatch(req)
        selected = result["order_member_token"]
        assert result["changed_pages"] == [1]
        assert result["moved_selection"]["object_tokens"] == [selected]
        output = tree(target)
        isolated = output[position+(index > 0)]
        assert isolated["object"] == selected and len(isolated["children"]) == 1
        assert isolated["children"][0]["kind"] == members[index]["kind"]
        assert isolated["kind"] == ("object_group" if index == 2 else "form")
        shared_output = output[-1]
        assert shared_output["kind"] == "object_group" and shared_output["name"] == shared["name"]
        assert result["working_remap"] == {shared["object"]: shared_output["object"]}
        num_parts = 3 if index == 1 else 2
        residual = [item for item in output[position:position+num_parts] if item["object"] != selected]
        assert residual[0]["name"] == group["name"]
        assert [row["kind"] for part in residual for row in part["children"]] == [
            member["kind"] for i, member in enumerate(members) if i != index]
        if len(residual) == 2:
            assert residual[0]["group_number"] != residual[1]["group_number"]
            assert "name" not in residual[1]
        assert tree(target, 2) == tree(source, 2)
        with Pdf.open(target) as pdf:
            assert not pdf.check_pdf_syntax()
        with PdfDocument(source) as before, PdfDocument(target) as after:
            assert all(before[i].render(scale=2).to_pil().tobytes() == after[i].render(scale=2).to_pil().tobytes()
                       for i in range(len(before)))
        if index == 1:
            moved_pdf = work / "extracted-member-moved.pdf"
            bounds = next(item["bounds"] for item in probe(target) if item["token"] == selected)
            dispatch(dict(action="object_edit", input=str(target), output=str(moved_pdf), page_local=True,
                          object_edit=dict(operation="move", token=selected, delta=[140, 50])))
            moved = probe(moved_pdf)[position+1]
            assert all(abs(new - old - delta) < .001 for new, old, delta in zip(moved["bounds"], bounds, (140, 50, 140, 50)))
            remaining_pdf = work/"one-member-ungrouped.pdf"
            dispatch(dict(action="object_edit", input=str(target), output=str(remaining_pdf),
                          object_edit=dict(operation="ungroup_objects", token=residual[0]["object"])))
            assert tree(remaining_pdf)[position]["kind"] == members[0]["kind"]

    rejected = work/"extraction-not-written.pdf"
    for overrides in ({"view": {"blocked_objects": [group["object"]]}},
                      {"object_edit": {**req["object_edit"], "token": 100000}}):
        try:
            dispatch({**req, "output": str(rejected), **overrides})
        except UserError:
            assert not rejected.exists()
        else:
            raise AssertionError("An invalid or locked extraction wrote a PDF")
    assert source.read_bytes() == original

    source = work / "nested-extract-source.pdf"
    target = work / "nested-extracted.pdf"
    nested_group_order_fixture(source)
    root, shared, imported = tree(source)
    middle = root["children"][0]
    inner = middle["children"][0]
    first = inner["children"][0]["member_order"]["token"]
    result = dispatch(dict(action="object_edit", input=str(source), output=str(target), page_local=True,
                           object_edit=dict(operation="extract_group_member", order_group=root["object"],
                                            order_group_path=inner["id"], token=first),
                           view=dict(track_working_tokens=[shared["object"]])))
    assert "moved_selection" not in result
    assert result["working_remap"] == {shared["object"]: shared["object"]}
    revised, unchanged, foreign = tree(target)
    assert unchanged == shared and foreign == imported
    assert revised["children"][1] == root["children"][1]
    direct_children = revised["children"][0]["children"]
    assert direct_children[0]["member_order"]["token"] == result["order_member_token"]
    assert direct_children[0]["kind"] == "form" and direct_children[0]["children"][0]["kind"] == "path"
    assert direct_children[1]["name"] == inner["name"] and len(direct_children[1]["children"]) == 1
    with PdfDocument(source) as before, PdfDocument(target) as after:
        assert all(before[i].render(scale=2).to_pil().tobytes() == after[i].render(scale=2).to_pil().tobytes()
                   for i in range(len(before)))


def check_insert_group_member(work):
    fixture = work / "insert-fixtures"
    fixture.mkdir()
    check_extract_group_member(fixture)
    source = fixture / "extracted-1.pdf"
    original = source.read_bytes()

    def tree(path, page=1):
        return dispatch(dict(action="page_inventory", input=str(path), view=dict(page=page)))["inventory"]["items"]

    inventory = tree(source)
    group = next(row for row in inventory if row.get("name") == "Tisková kresba")
    slot = inventory.index(group)
    member, forward = inventory[slot+1:slot+3]
    assert set(member["insert_groups"]) == {group["object"], forward["object"]}
    shared = inventory[-1]
    req = dict(action="object_edit", input=str(source), page_local=True,
               object_edit=dict(operation="insert_group_member", token=member["object"], target_group=group["object"]),
               view=dict(blocked_objects=[shared["object"]], track_working_tokens=[shared["object"]]))
    for target, direction in ((group, "back"), (forward, "front")):
        result_path = work/f"inserted-{direction}.pdf"
        result = dispatch({**req, "output": str(result_path),
                           "object_edit": {**req["object_edit"], "target_group": target["object"]}})
        assert result["changed_pages"] == [1]
        updated = tree(result_path)
        revised = next(row for row in updated if row["id"] == result["member_group_path"])
        assert revised["kind"] == "object_group"
        assert revised["group_number"] == target["group_number"] and revised.get("name") == target.get("name")
        assert len(revised["children"]) == 2
        inserted = revised["children"][1 if direction == "back" else 0]
        assert inserted["kind"] == "form" and inserted["member_order"]["token"] == result["order_member_token"]
        assert inserted["children"][0]["kind"] == member["children"][0]["kind"]
        assert result["working_remap"] == {shared["object"]: updated[-1]["object"]}
        assert updated[-1]["name"] == shared["name"]
        assert tree(result_path, 2) == tree(source, 2)
        with Pdf.open(result_path) as pdf:
            assert not pdf.check_pdf_syntax()
        with PdfDocument(source) as before, PdfDocument(result_path) as after:
            assert all(before[i].render(scale=2).to_pil().tobytes() == after[i].render(scale=2).to_pil().tobytes()
                       for i in range(len(before)))

    rejected = work/"insert-rejected.pdf"
    for overrides in ({"view": {"blocked_objects": [group["object"]]}},
                      {"view": {"blocked_objects": [member["object"]]}},
                      {"object_edit": {**req["object_edit"], "target_group": shared["object"]}}):
        try:
            dispatch({**req, "output": str(rejected), **overrides})
        except UserError:
            assert not rejected.exists()
        else:
            raise AssertionError("A locked or nonadjacent insertion wrote a PDF")
    assert source.read_bytes() == original

    source = fixture/"nested-extracted.pdf"
    root, shared, imported = tree(source)
    middle = root["children"][0]
    member, neighbor, _ = middle["children"]
    assert member["insert_groups"] == [int(neighbor["id"].rsplit("/", 1)[-1])]
    result_path = work/"nested-inserted.pdf"
    result = dispatch(dict(action="object_edit", input=str(source), output=str(result_path), page_local=True,
                           object_edit=dict(operation="insert_group_member", order_group=root["object"], order_group_path=middle["id"],
                                            token=member["member_order"]["token"], target_group=member["insert_groups"][0]),
                           view=dict(track_working_tokens=[shared["object"]])))
    assert result["member_group_path"].startswith(middle["id"]+"/")
    revised, unchanged, foreign = tree(result_path)
    assert unchanged == shared and foreign == imported
    assert revised["children"][1] == root["children"][1]
    destination = revised["children"][0]["children"][0]
    assert destination["id"] == result["member_group_path"] and destination["name"] == neighbor["name"]
    assert [row["kind"] for row in destination["children"]] == ["form","group"]
    with PdfDocument(source) as before, PdfDocument(result_path) as after:
        assert all(before[i].render(scale=2).to_pil().tobytes() == after[i].render(scale=2).to_pil().tobytes()
                   for i in range(len(before)))


def check_batch_group_members(work):
    fixture = work / "batch-fixtures"
    fixture.mkdir()
    check_group_member_order(fixture)
    source = fixture / "member-order-shared.pdf"
    original = source.read_bytes()

    def tree(path, page=1):
        return dispatch(dict(action="page_inventory", input=str(path), view=dict(page=page)))["inventory"]["items"]

    def edit(path, output, **change):
        view = change.pop("view", {})
        return dispatch(dict(action="object_edit", input=str(path), output=str(output), page_local=True,
                             object_edit=change, view=view))

    def verify(path, reference=source):
        with Pdf.open(path) as pdf:
            assert not pdf.check_pdf_syntax()
        with PdfDocument(reference) as before, PdfDocument(path) as after:
            assert len(before) == len(after)
            for i in range(len(before)):
                assert before[i].render(scale=2).to_pil().tobytes() == after[i].render(scale=2).to_pil().tobytes()
        assert tree(path, 2) == tree(reference, 2)

    base, group, tail, shared = tree(source)
    first, second, third = group["children"]
    tokens = [first["member_order"]["token"], second["member_order"]["token"]]
    request = dict(operation="extract_group_member", order_group=group["object"], order_group_path=group["id"],
                   token=tokens[1], tokens=tokens[::-1])
    excluded = work/"batch-rejected.pdf"
    for overrides in ({"tokens": [tokens[0], third["member_order"]["token"]], "token": tokens[0]},
                      {"view": {"blocked_objects": [group["object"]]}},
                      {"token": third["member_order"]["token"]}):
        try:
            edit(source, excluded, **(request | overrides))
        except UserError:
            assert not excluded.exists()
        else:
            raise AssertionError("Invalid batch extraction wrote a PDF")

    extracted = work / "batch-extracted.pdf"
    result = edit(source, extracted, **request, view=dict(track_working_tokens=[tail["object"], shared["object"]]))
    first, second, residual, new_tail, new_shared = tree(extracted)[1:]
    moved = [first["object"], second["object"]]
    assert result["changed_pages"] == [1]
    assert result["order_member_token"] == moved[1]
    assert result["order_member_tokens"] == moved == result["moved_selection"]["object_tokens"]
    assert [first["children"][0]["kind"], second["children"][0]["kind"]] == ["path", "group"]
    assert residual["name"] == group["name"] and len(residual["children"]) == 1
    assert result["working_remap"] == {tail["object"]: new_tail["object"], shared["object"]: new_shared["object"]}
    verify(extracted)

    request = dict(operation="insert_group_member", target_group=residual["object"], token=moved[0], tokens=moved[::-1])
    for overrides in ({"tokens": [base["object"], moved[1]], "token": moved[1]},
                      {"tokens": [moved[1], residual["object"]], "token": moved[1]},
                      {"view": {"blocked_objects": [moved[1]]}},
                      {"view": {"blocked_objects": [residual["object"]]}}):
        try:
            edit(extracted, excluded, **(request | overrides))
        except UserError:
            assert not excluded.exists()
        else:
            raise AssertionError("Invalid batch insertion wrote a PDF")
    inserted = work / "batch-inserted.pdf"
    result = edit(extracted, inserted, **request)
    destination = tree(inserted)[1]
    assert destination["id"] == result["member_group_path"]
    assert destination["name"] == group["name"]
    assert [child["kind"] for child in destination["children"]] == ["form", "form", "object_group"]
    first, second, _ = destination["children"]
    assert result["order_member_tokens"] == [first["member_order"]["token"], second["member_order"]["token"]]
    assert result["order_member_token"] == first["member_order"]["token"]
    verify(inserted)
    assert source.read_bytes() == original

    nested = work / "batch-nested.pdf"
    nested_group_order_fixture(nested)
    root, shared, foreign = tree(nested)
    middle = root["children"][0]
    inner = middle["children"][0]
    tokens = [child["member_order"]["token"] for child in inner["children"]]
    assert len(tokens) == 2
    detached = work / "batch-nested-detached.pdf"
    result = edit(nested, detached, operation="extract_group_member", order_group=root["object"],
                  order_group_path=inner["id"], token=tokens[1], tokens=tokens)
    next_root, next_shared, next_foreign = tree(detached)
    siblings = next_root["children"][0]["children"]
    moved = [child["member_order"]["token"] for child in siblings[:2]]
    assert result["order_member_tokens"] == moved and result["order_member_token"] == moved[1]
    assert "moved_selection" not in result and next_shared == shared and next_foreign == foreign
    verify(detached, nested)

    nested_inserted = work / "batch-nested-inserted.pdf"
    result = edit(detached, nested_inserted, operation="insert_group_member", order_group=root["object"],
                  order_group_path=middle["id"], target_group=siblings[2]["member_order"]["token"],
                  token=moved[0], tokens=moved)
    nested_group, = tree(nested_inserted)[0]["children"][0]["children"]
    assert nested_group["id"] == result["member_group_path"]
    assert nested_group["name"] == siblings[2]["name"]
    assert [child["kind"] for child in nested_group["children"]] == ["form", "form", "path", "group"]
    assert result["order_member_tokens"] == [child["member_order"]["token"] for child in nested_group["children"][:2]]
    verify(nested_inserted, nested)

if __name__ == "__main__":
    with TemporaryDirectory(prefix="blacksmith-objects-") as directory:
        check_snap_nodes()
        check_objects(Path(directory))
        check_image_crop(Path(directory))
        check_crop_motion(Path(directory))
        check_flip_selection(Path(directory))
        check_object_order(Path(directory))
        check_group_objects(Path(directory))
        check_group_member_order(Path(directory))
        check_nested_group_member_order(Path(directory))
        check_extract_group_member(Path(directory))
        check_insert_group_member(Path(directory))
        check_batch_group_members(Path(directory))
        check_shading_and_group_order(Path(directory))
    print("Object edits, image clipping, graphics state, rotated paste and bookmarks passed.")
