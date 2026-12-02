import os
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
import pikepdf as p
import engine
from export_note_filter import NoteFilterError, file_digest
from export_print_stage import geometry
from export_rgb_stage import stage_rgb_notes, postflight_rgb_notes


class RGBStageTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.source = self.root / "source.pdf"
        self.gs = os.environ["BLACKSMITH_TEST_GS"]
        self.request = {"action": "transform", "preset": "digital-high",
                        "include_notes": False, "ghostscript": self.gs}
        with p.Pdf.new() as pdf:
            for index, (width, height) in enumerate(((200, 300), (300, 240), (200, 300))):
                page = pdf.add_blank_page(page_size=(width, height))
                color = (b"0 1 1 0 k", b"0 1 0 rg", b"0 0 1 rg")[index]
                page.obj.Contents = pdf.make_stream(color + b" 10 10 40 40 re f")
                appearance = pdf.make_stream(b"1 0 1 rg 0 0 50 50 re f")
                appearance.Type = p.Name.XObject
                appearance.Subtype = p.Name.Form
                appearance.BBox = p.Array([0, 0, 50, 50])
                appearance.Resources = p.Dictionary()
                page.obj.Annots = p.Array([pdf.make_indirect(p.Dictionary(
                    Type=p.Name.Annot, Subtype=p.Name.Square, Rect=p.Array([70,70,120,120]),
                    F=4 if index == 0 else 0, AP=p.Dictionary(N=appearance)))])
            pdf.save(self.source)

    def render(self, path, stem):
        engine.run_ghostscript(self.gs, self.root, ["-q", "-sDEVICE=ppmraw", "-r72",
            "-sOutputFile="+stem+"-%d.ppm", "-f", str(path)])
        return [x.read_bytes() for x in sorted(self.root.glob(stem+"-*.ppm"))]

    def test_both_presets_real_conversion(self):
        digest = file_digest(self.source)
        clean = self.root / "reference.pdf"
        with p.Pdf.open(self.source) as pdf:
            for page in pdf.pages:
                del page.obj.Annots
            pdf.save(clean)
        self.assertNotEqual(self.render(self.source, "annotated"), self.render(clean, "clean"))
        for preset in ("digital-small", "digital-high"):
            with self.subTest(preset=preset):
                reference = self.root / (preset+"-reference.pdf")
                engine.transform(clean, {"action":"transform", "preset":preset,
                    "input":str(clean), "output":str(reference), "ghostscript":self.gs})
                with stage_rgb_notes(self.source, {**self.request, "preset":preset},
                                     expected_digest=digest) as (output, counts):
                    self.assertEqual(counts["notes_removed"], 3)
                    actual = self.render(output, preset+"-actual")
                    self.assertEqual(actual, self.render(reference, preset+"-expected"))
                    self.assertEqual(len(actual), 3)
                    self.assertNotEqual(actual[0], actual[2])
                self.assertFalse(output.exists())
                self.assertEqual(file_digest(self.source), digest)

    def test_postflight_rejects_missing_or_wrong_profile(self):
        digest = file_digest(self.source)
        with p.Pdf.open(self.source) as pdf:
            expected = geometry(pdf)
        with stage_rgb_notes(self.source, self.request, expected_digest=digest) as (output, _):
            for wrong in (False, True):
                bad = self.root / ("bad-"+str(wrong)+".pdf")
                with p.Pdf.open(output) as pdf:
                    cs = pdf.pages[0].obj.Resources.ColorSpace
                    if wrong:
                        cs.DefaultRGB[1].write(b"not an ICC profile")
                    else:
                        del cs.DefaultRGB
                    pdf.save(bad)
                with self.assertRaises(NoteFilterError):
                    postflight_rgb_notes(bad, expected)

    def test_corrupt_output_and_changed_source(self):
        digest = file_digest(self.source)
        with patch.object(engine, "transform", return_value="no output"):
            with self.assertRaises(NoteFilterError):
                with stage_rgb_notes(self.source, self.request, expected_digest=digest):
                    self.fail("unverified output")
        actual = engine.transform
        def convert(src, request):
            result = actual(src, request)
            self.source.write_bytes(b"changed")
            return result
        with patch.object(engine, "transform", side_effect=convert):
            with self.assertRaisesRegex(NoteFilterError, "source_changed"):
                with stage_rgb_notes(self.source, self.request, expected_digest=digest):
                    self.fail("unverified output")


    def test_bitmap_presets_nested_rgb_cmyk(self):
        from PIL import Image
        from io import BytesIO
        source = self.root / "bitmaps.pdf"
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page(page_size=(200, 200))
            images = []
            for channels, space in ((3, p.Name.DeviceRGB), (4, p.Name.DeviceCMYK)):
                # Two-tone patches avoid single-color image optimization.
                row = b"".join((bytes((240, 20, 20) if x < 150 else (220, 40, 40))
                                if channels == 3 else
                                bytes((255, 0, 255, 0) if x < 150 else (230, 0, 230, 0)))
                               for x in range(300))
                image = pdf.make_stream(row * 300)
                image.Type = p.Name.XObject
                image.Subtype = p.Name.Image
                image.Width = image.Height = 300
                image.BitsPerComponent = 8
                image.ColorSpace = space
                images.append(image)
            form = pdf.make_stream(b"q 72 0 0 72 0 0 cm /Im Do Q")
            form.Type = p.Name.XObject
            form.Subtype = p.Name.Form
            form.BBox = p.Array([0, 0, 72, 72])
            form.Resources = p.Dictionary(XObject=p.Dictionary(Im=images[1]))
            page.obj.Resources = p.Dictionary(XObject=p.Dictionary(Rgb=images[0], Nested=form))
            page.obj.Contents = pdf.make_stream(
                b"q 72 0 0 72 10 20 cm /Rgb Do Q q 1 0 0 1 100 20 cm /Nested Do Q")
            pdf.save(source)
        digest = file_digest(source)
        rendered = {}
        for preset, width, wanted_filter in (("digital-small", 150, "/DCTDecode"),
                                              ("digital-high", 300, "/FlateDecode")):
            with self.subTest(preset=preset):
                with stage_rgb_notes(source, {**self.request, "preset":preset},
                                     expected_digest=digest) as (output, counts):
                    self.assertEqual(counts["notes_removed"], 0)
                    with p.Pdf.open(output) as pdf:
                        images = [obj for obj in pdf.objects if isinstance(obj, p.Stream)
                                  and obj.get("/Subtype") == p.Name.Image]
                        self.assertEqual(len(images), 2)
                        for image in images:
                            self.assertEqual((int(image.Width), int(image.Height)), (width, width))
                            filters = image.get("/Filter")
                            names = [str(x) for x in filters] if isinstance(filters, p.Array) else [str(filters)]
                            self.assertIn(wanted_filter, names)
                    image = Image.open(BytesIO(self.render(output, preset+"-bitmap")[0])).convert("RGB")
                    red, green = image.getpixel((28, 145)), image.getpixel((118, 145))
                    self.assertGreater(red[0], max(red[1], red[2]) + 60)
                    self.assertGreater(green[1], max(green[0], green[2]) + 30)
                    rendered[preset] = (red, green)
        for small, high in zip(rendered["digital-small"], rendered["digital-high"]):
            self.assertLessEqual(max(abs(a-b) for a,b in zip(small, high)), 20)
        self.assertEqual(file_digest(source), digest)

    def test_nested_cmyk_resource_and_paint_rejected(self):
        from export_rgb_stage import check_rgb_resources
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            form = pdf.make_stream(b"0 1 1 0 k 0 0 20 20 re f")
            form.Type = p.Name.XObject
            form.Subtype = p.Name.Form
            form.BBox = p.Array([0, 0, 20, 20])
            form.Resources = p.Dictionary()
            page.obj.Resources = p.Dictionary(XObject=p.Dictionary(Nested=form))
            page.obj.Contents = pdf.make_stream(b"/Nested Do")
            with self.assertRaisesRegex(NoteFilterError, "rgb_postflight_cmyk_paint"):
                check_rgb_resources(pdf)
            form.write(b"0 1 0 rg 0 0 20 20 re f")
            form.Resources.ColorSpace = p.Dictionary(Bad=p.Name.DeviceCMYK)
            with self.assertRaisesRegex(NoteFilterError, "rgb_postflight_unverified_color_space"):
                check_rgb_resources(pdf)
            form.Resources.ColorSpace.Bad = p.Name.DeviceRGB
            check_rgb_resources(pdf)


    def test_explicit_and_unresolved_color_operands(self):
        from export_rgb_stage import check_rgb_resources
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            page.obj.Resources = p.Dictionary(ColorSpace=p.Dictionary(Local=p.Name.DeviceRGB))
            for content in (b"/DeviceRGB cs 1 0 0 sc", b"/Local CS 1 0 0 SC"):
                page.obj.Contents = pdf.make_stream(content)
                check_rgb_resources(pdf)
            for content in (b"/DeviceCMYK cs", b"/DeviceCMYK CS",
                            b"/Missing cs", b"/Separation CS", b"42 cs"):
                page.obj.Contents = pdf.make_stream(content)
                with self.subTest(content=content), self.assertRaisesRegex(
                        NoteFilterError, "rgb_postflight_unverified_color_operand"):
                    check_rgb_resources(pdf)

    def test_form_alias_scope_is_not_global(self):
        from export_rgb_stage import check_rgb_resources
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            form = pdf.make_stream(b"/Local cs 0 1 0 sc")
            form.Type = p.Name.XObject
            form.Subtype = p.Name.Form
            form.BBox = p.Array([0,0,20,20])
            form.Resources = p.Dictionary()
            page.obj.Resources = p.Dictionary(ColorSpace=p.Dictionary(Local=p.Name.DeviceRGB),
                                              XObject=p.Dictionary(Fm=form))
            page.obj.Contents = pdf.make_stream(b"/Fm Do")
            with self.assertRaisesRegex(NoteFilterError, "rgb_postflight_unverified_color_operand"):
                check_rgb_resources(pdf)
            form.Resources.ColorSpace = p.Dictionary(Local=p.Name.DeviceRGB)
            check_rgb_resources(pdf)

    def test_inline_image_is_conservatively_rejected(self):
        from export_rgb_stage import check_rgb_resources
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            page.obj.Contents = pdf.make_stream(
                b"q BI /W 1 /H 1 /BPC 8 /CS /RGB ID abc EI Q")
            with self.assertRaisesRegex(NoteFilterError, "rgb_postflight_inline_image_unverified"):
                check_rgb_resources(pdf)

    def test_tiling_pattern_and_type3(self):
        from export_rgb_stage import check_rgb_resources
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            pattern = pdf.make_stream(b"0 1 1 0 k 0 0 10 10 re f")
            pattern.Type = p.Name.Pattern
            pattern.PatternType = 1
            pattern.PaintType = 1
            pattern.TilingType = 1
            pattern.BBox = p.Array([0,0,10,10])
            pattern.XStep = pattern.YStep = 10
            pattern.Resources = p.Dictionary()
            page.obj.Resources = p.Dictionary(Pattern=p.Dictionary(Pat=pattern))
            page.obj.Contents = pdf.make_stream(b"/Pattern cs /Pat scn 0 0 20 20 re f")
            with self.assertRaisesRegex(NoteFilterError, "rgb_postflight_cmyk_paint"):
                check_rgb_resources(pdf)
            pattern.write(b"0 1 0 rg 0 0 10 10 re f")
            check_rgb_resources(pdf)
            page.obj.Resources.Font = p.Dictionary(F=p.Dictionary(
                Type=p.Name.Font, Subtype=p.Name.Type3))
            with self.assertRaisesRegex(NoteFilterError, "rgb_postflight_type3_unverified"):
                check_rgb_resources(pdf)


    def test_embedded_rgb_and_cmyk_intent_real_conversion(self):
        from PIL import ImageCms
        from export_preflight import validate_rgb_source_intent
        from print_profiles import source_icc
        cmyk = Path(self.gs).parent.parent / "iccprofiles" / "default_cmyk.icc"
        self.assertTrue(cmyk.is_file(), "Pinned Ghostscript CMYK profile is required")
        srgb = ImageCms.ImageCmsProfile(ImageCms.createProfile("sRGB")).tobytes()
        for mode, data, n, space in (("RGB",srgb,3,p.Name.DeviceRGB),
                                      ("CMYK",cmyk.read_bytes(),4,p.Name.DeviceCMYK)):
            with self.subTest(mode=mode):
                source = self.root / (mode+"-intent.pdf")
                with p.Pdf.open(self.source) as pdf:
                    profile = pdf.make_stream(data,N=n,Alternate=space)
                    pdf.Root.OutputIntents = p.Array([pdf.make_indirect(p.Dictionary(
                        Type=p.Name.OutputIntent,S=p.Name.GTS_PDFX,
                        OutputConditionIdentifier=mode,DestOutputProfile=profile))])
                    self.assertEqual(validate_rgb_source_intent(pdf), data)
                    pdf.save(source)
                digest = file_digest(source)
                reference_input = self.root / (mode+"-clean.pdf")
                with p.Pdf.open(source) as pdf:
                    for page in pdf.pages:
                        del page.obj.Annots
                    pdf.save(reference_input)
                reference_output = self.root / (mode+"-reference.pdf")
                engine.transform(reference_input, {"action":"transform","preset":"digital-high",
                    "input":str(reference_input),"output":str(reference_output),"ghostscript":self.gs})
                actual_transform = engine.transform
                def convert(src, request):
                    with p.Pdf.open(src) as pdf:
                        self.assertEqual(source_icc(pdf, b"RGB " if n==3 else b"CMYK"), data)
                    return actual_transform(src, request)
                with patch.object(engine,"transform",side_effect=convert):
                    with stage_rgb_notes(source,self.request,expected_digest=digest) as (output, counts):
                        self.assertEqual(counts["notes_removed"],3)
                        self.assertEqual(self.render(output,mode+"-actual"),
                                         self.render(reference_output,mode+"-expected"))
                        with p.Pdf.open(output) as pdf:
                            self.assertNotIn("/OutputIntents",pdf.Root)
                self.assertEqual(file_digest(source),digest)


    def test_source_profile_identity_change_blocks_conversion(self):
        from contextlib import contextmanager
        from PIL import ImageCms
        import export_rgb_stage
        source = self.root / "profile-source.pdf"
        with p.Pdf.open(self.source) as pdf:
            profile = pdf.make_stream(ImageCms.ImageCmsProfile(
                ImageCms.createProfile("sRGB")).tobytes(), N=3, Alternate=p.Name.DeviceRGB)
            pdf.Root.OutputIntents = p.Array([pdf.make_indirect(p.Dictionary(
                Type=p.Name.OutputIntent,S=p.Name.GTS_PDFX,
                OutputConditionIdentifier="sRGB",DestOutputProfile=profile))])
            pdf.save(source)
        digest = file_digest(source)
        real_stage = export_rgb_stage.stage_export_notes

        @contextmanager
        def changed_stage(*args, **kwargs):
            with real_stage(*args, **kwargs) as (clean, counts):
                changed = self.root / "changed-profile.pdf"
                with p.Pdf.open(clean) as pdf:
                    del pdf.Root.OutputIntents
                    pdf.save(changed)
                yield changed, counts

        with patch.object(export_rgb_stage, "stage_export_notes", side_effect=changed_stage), \
                patch.object(engine, "transform") as convert:
            with self.assertRaisesRegex(NoteFilterError, "rgb_source_profile_changed"):
                with stage_rgb_notes(source,self.request,expected_digest=digest):
                    self.fail("unverified profile")
            convert.assert_not_called()
        self.assertEqual(file_digest(source),digest)


    def transaction(self, target, original=None, **options):
        from export_target_protocol import capture_export_approval, capture_source_approval
        original = original or self.source
        approval = capture_export_approval(target, protected=(self.source,original))
        return {**self.request, "input":str(self.source), "output":str(target),
                "replace_document":str(original), "export_target":approval,
                "overwrite":approval["state"] is not None,
                "export_sources":capture_source_approval(str(self.source),str(original)),
                **options}

    def test_guarded_rgb_new_and_existing_targets(self):
        target = self.root / "target.pdf"
        digest = file_digest(self.source)
        for preset in ("digital-small", "digital-high"):
            with self.subTest(preset=preset):
                reply = engine.dispatch(self.transaction(target,preset=preset))
                self.assertIn("Odstraněné poznámky: 3",reply)
                with p.Pdf.open(target) as pdf:
                    self.assertEqual(len(pdf.pages),3)
                    self.assertTrue(all(not page.obj.get("/Annots",[]) for page in pdf.pages))
                    self.assertIn("/DefaultRGB",pdf.pages[0].obj.Resources.ColorSpace)
        self.assertEqual(file_digest(self.source),digest)

    def test_guarded_rgb_rejects_draft_and_options_without_fallback(self):
        target = self.root / "target.pdf"
        target.write_bytes(b"old")
        original = self.root / "original.pdf"
        original.write_bytes(self.source.read_bytes())
        with patch.object(engine,"transform") as convert:
            for request in (self.transaction(target,original),
                            self.transaction(target,include_notes=True),
                            self.transaction(target,view={"pages":[1]}),
                            self.transaction(target,color_mode="gray")):
                with self.assertRaises(engine.UserError):
                    engine.dispatch(request)
            convert.assert_not_called()
        self.assertEqual(target.read_bytes(),b"old")

    def test_guarded_rgb_target_change_and_legacy(self):
        target = self.root / "target.pdf"
        target.write_bytes(b"old")
        request = self.transaction(target)
        actual = engine.transform
        def convert(src, req):
            result = actual(src,req)
            target.write_bytes(b"external")
            return result
        with patch.object(engine,"transform",side_effect=convert):
            with self.assertRaises(engine.UserError):
                engine.dispatch(request)
        self.assertEqual(target.read_bytes(),b"external")
        legacy = self.transaction(target)
        del legacy["include_notes"]
        with patch("export_rgb_stage.stage_rgb_notes") as guarded:
            engine.dispatch(legacy)
            guarded.assert_not_called()
