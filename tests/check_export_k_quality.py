"""Real Ghostscript regression for mixed PDFs and verified K-only output."""

from contextlib import closing
import json
import os
from io import BytesIO
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

import pikepdf as p
import pypdfium2 as pdfium
from PIL import Image, ImageChops

import engine
from export_target_probe import probe_export_transaction


def mixed_pdf(target, *, form_blending=False):
    with p.Pdf.new() as pdf, Image.new("RGB", (18, 12)) as rgb, BytesIO() as jpeg:
        rgb.putdata([(x * 14, y * 22, (x * 7 + y * 12) % 256) for y in range(12) for x in range(18)])
        rgb.save(jpeg, "JPEG", quality=92)
        mask = pdf.make_stream(bytes(40 + (42*x + 18*y)%216 for y in range(12) for x in range(18)),
                               Type=p.Name.XObject, Subtype=p.Name.Image, Width=18, Height=12,
                               ColorSpace=p.Name.DeviceGray, BitsPerComponent=8)
        photo = pdf.make_stream(jpeg.getvalue(), Type=p.Name.XObject, Subtype=p.Name.Image,
                                Width=18, Height=12, ColorSpace=p.Name.DeviceRGB, BitsPerComponent=8,
                                Filter=p.Name.DCTDecode, SMask=mask)
        font = pdf.make_indirect(p.Dictionary(Type=p.Name.Font, Subtype=p.Name.Type1, BaseFont=p.Name.Helvetica))
        group = pdf.make_indirect(p.Dictionary(Type=p.Name.Group, S=p.Name.Transparency, CS=p.Name.DeviceRGB, I=True))
        alpha = p.Dictionary(Alpha=p.Dictionary(ca=.63, BM=p.Name.Multiply))
        artwork = b"q /Alpha gs .82 .45 .23 rg 20 24 118 110 re f 140 0 0 100 48 30 cm /Photo Do Q\n"
        if form_blending:
            box = p.Array([0, 0, 220, 180])
            layer = pdf.make_stream(artwork, Type=p.Name.XObject, Subtype=p.Name.Form, BBox=box, Group=group,
                                    Resources=p.Dictionary(XObject=p.Dictionary(Photo=photo), ExtGState=alpha))
            wrapper = pdf.make_stream(b"/Layer Do", Type=p.Name.XObject, Subtype=p.Name.Form, BBox=box,
                                      Resources=p.Dictionary(XObject=p.Dictionary(Layer=layer)))
        for number in range(1, 13):
            page = pdf.add_blank_page(page_size=(220, 180))
            page.Resources = p.Dictionary(Font=p.Dictionary(F=font))
            content = (f".18 .53 .75 rg 6 6 208 168 re f BT /F 13 Tf 15 145 Td 0 g (Mixed page {number}) Tj ET\n").encode()
            if number in (1, 11):
                if form_blending:
                    page.Resources.XObject = p.Dictionary(Wrapper=wrapper)
                    content += b"/Wrapper Do\n"
                else:
                    page.Group = group
                    page.Resources.XObject = p.Dictionary(Photo=photo)
                    page.Resources.ExtGState = alpha
                    content += artwork
            page.Contents = pdf.make_stream(content)
        pdf.save(target)


class KExportQualityTests(unittest.TestCase):
    def setUp(self):
        self.gs = os.environ["BLACKSMITH_TEST_GS"]
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.folder = Path(folder.name)
        self.source = self.folder / "mixed.pdf"
        mixed_pdf(self.source)

    def request(self, target, **extra):
        probe = dict(action="export_target_probe", input=str(self.source), output=str(target))
        return dict(probe, **probe_export_transaction(probe)) | dict(action="transform", ghostscript=self.gs, **extra)

    def test_gray_conversion_reports_progress_and_keeps_mixed_content(self):
        output = self.folder / "gray.pdf"
        original = self.source.read_bytes()
        result = subprocess.run([sys.executable, str(Path(engine.__file__)), "--export-progress"],
                                input=json.dumps(self.request(output, color_mode="gray")),
                                capture_output=True, encoding="utf-8", check=True, timeout=100)
        final = json.loads(result.stdout)
        self.assertEqual(final["status"], "ok", final)
        events = [json.loads(line.removeprefix("export-progress ")) for line in result.stderr.splitlines()
                  if line.startswith("export-progress ")]
        steps = [(event["stage"], event["done"], event["total"]) for event in events]
        self.assertEqual(steps[0], ("prepare", 0, 0))
        self.assertIn(("convert", 11, 12), steps)
        self.assertIn(("verify", 10, 12), steps)
        self.assertIn(("verify", 12, 12), steps)
        self.assertIn(("verify_retry", 2, 2), steps)
        self.assertEqual(steps[-1], ("save", 0, 0))
        self.assertEqual(original, self.source.read_bytes())

        with p.Pdf.open(output, attempt_recovery=False) as pdf, pdfium.PdfDocument(output) as reader:
            self.assertEqual(pdf.check_pdf_syntax(), [])
            self.assertEqual(len(pdf.pages), 12)
            for i, page in enumerate(pdf.pages):
                with closing(reader[i]) as rendered, closing(rendered.get_textpage()) as text:
                    self.assertIn(f"Mixed page {i+1}", text.get_text_bounded())
                self.assertTrue({"re", "m"} & {str(op) for _, op in p.parse_content_stream(page)}, i + 1)
            for index in (0, 10):
                page = pdf.pages[index]
                self.assertEqual(page.Group.CS, p.Name.DeviceCMYK)
                self.assertTrue(page.Group.I)
                self.assertTrue(any("/SMask" in img for img in page.Resources.XObject.values()))

        engine.run_ghostscript(self.gs, self.folder, ["-q", "-sDEVICE=tiffsep", "-r150",
                               "-dDeviceGrayToK=true", "-sOutputFile=plate-%d.tif", "-f", output.name])
        for color in ("Cyan", "Magenta", "Yellow", "Black"):
            plates = list(self.folder.glob(f"plate-*({color}).tif"))
            self.assertEqual(len(plates), 12)
            for plate in plates:
                with Image.open(plate) as image:
                    self.assertEqual(image.getextrema()[0] == 255, color != "Black", plate)

    def test_device_n_vector_colours_print_only_on_k(self):
        with p.Pdf.new() as pdf:
            tint = pdf.make_stream(b"{ 0 0 }", FunctionType=4, Domain=p.Array([0, 1, 0, 1]),
                                   Range=p.Array([0, 1] * 4))
            inks = p.Array([p.Name("/PANTONE 300 C"), p.Name("/Print purple")])
            space = p.Array([p.Name.DeviceN, inks, p.Name.DeviceCMYK, tint])
            page = pdf.add_blank_page(page_size=(120, 100))
            page.Resources = p.Dictionary(ColorSpace=p.Dictionary(Inks=space))
            page.Contents = pdf.make_stream(
                b"/Inks cs .8 .6 scn 10 5 40 90 re f .1 .25 scn 70 5 40 90 re f")
            pdf.save(self.source)
        original = self.source.read_bytes()
        tones = []
        for mode, paint in (("gray", "g"), ("k_cmyk", "k")):
            output = self.folder / (mode + "-spot.pdf")
            request = self.request(output, color_mode=mode)
            if mode == "k_cmyk":
                profile = Path(self.gs).parent.parent / "iccprofiles" / "default_cmyk.icc"
                request.update(k_profile="custom", custom_icc=str(profile))
            encoded, _ = engine.respond(json.dumps(request))
            reply = json.loads(encoded)
            self.assertEqual(reply["status"], "ok", reply)
            with p.Pdf.open(output, attempt_recovery=False) as pdf:
                page = pdf.pages[0]
                self.assertEqual(len(pdf.pages), 1)
                self.assertEqual(pdf.check_pdf_syntax(), [])
                ops = [(list(args), str(op)) for args, op in p.parse_content_stream(page)]
                self.assertEqual(sum(op == "re" for _, op in ops), 2)
                self.assertFalse(any(op == "Do" for _, op in ops), ops)
                paints = [args for args, op in ops if op == paint][-2:]
                if mode == "k_cmyk":
                    self.assertTrue(all(args[:3] == [0, 0, 0] for args in paints), paints)
                tones.append([1 - float(args[0]) if mode == "gray" else float(args[3]) for args in paints])
            plates = engine.dispatch(dict(action="scan", input=str(output), ghostscript=self.gs,
                                          view={"tac_limit": 100}))
            self.assertEqual(plates["used_plates"], [{"name": "Black", "pages": [1]}])
            self.assertFalse(plates["tac_check"]["over_limit"])
        self.assertGreater(tones[0][0], tones[0][1] + .1)
        for gray, explicit in zip(*tones, strict=True):
            self.assertAlmostEqual(gray, explicit, places=7)
        self.assertEqual(self.source.read_bytes(), original)

    def test_transparency_inside_a_painted_form_stays_vector(self):
        mixed_pdf(self.source, form_blending=True)
        original = self.source.read_bytes()
        output = self.folder / "hotovo.pdf"
        steps = []
        encoded, _ = engine.respond(json.dumps(self.request(output, color_mode="gray")),
                                    progress=lambda *step: steps.append(step))
        reply = json.loads(encoded)
        self.assertEqual(reply["status"], "ok", reply)
        self.assertIn(("verify_retry", 2, 2), steps)
        self.assertFalse(any(step[0] == "raster" for step in steps))
        self.assertEqual(self.source.read_bytes(), original)
        engine.verify_plates(self.gs, self.folder, 12)
        with p.Pdf.open(output, attempt_recovery=False) as pdf, pdfium.PdfDocument(output) as reader:
            self.assertEqual(pdf.check_pdf_syntax(), [])
            self.assertEqual(len(pdf.pages), 12)
            for index in (0, 10):
                self.assertNotIn("/Group", pdf.pages[index].obj)
                with closing(reader[index]) as page, closing(page.get_textpage()) as text:
                    self.assertIn(f"Mixed page {index+1}", text.get_text_bounded())
            forms = [obj for obj in pdf.objects if isinstance(obj, p.Stream) and obj.get("/Subtype") == p.Name.Form]
            self.assertTrue(any("/Group" in obj and obj.Group.CS == p.Name.DeviceCMYK for obj in forms))
            self.assertTrue(any(isinstance(obj, p.Stream) and obj.get("/Subtype") == p.Name.Image and
                                "/SMask" in obj for obj in pdf.objects))

    def export_k_pair(self, pages=12):
        original = self.source.read_bytes()
        profile = Path(self.gs).parent.parent / "iccprofiles" / "default_cmyk.icc"
        gray, explicit = self.folder / "gray.pdf", self.folder / "hotovo.pdf"
        for path, opts in ((gray, dict(color_mode="gray")),
                           (explicit, dict(color_mode="k_cmyk", k_profile="custom", custom_icc=str(profile)))):
            encoded, _ = engine.respond(json.dumps(self.request(path, **opts)))
            final = json.loads(encoded)
            self.assertEqual(final["status"], "ok", final)
        self.assertEqual(self.source.read_bytes(), original)
        engine.verify_plates(self.gs, self.folder, pages)
        return gray, explicit, profile

    def assert_same_k_plates(self, gray, explicit, pages):
        for path in (gray, explicit):
            engine.run_ghostscript(self.gs, self.folder, ["-q", "-sDEVICE=tiffsep", "-r150",
                                   "-dDeviceGrayToK=true", "-sPageList=" + ",".join(map(str, pages)),
                                   f"-sOutputFile={path.stem}-%d.tif", "-f", path.name])
        reference_plates = sorted(self.folder.glob("gray-*(Black).tif"))
        explicit_plates = sorted(self.folder.glob("hotovo-*(Black).tif"))
        self.assertEqual(len(reference_plates), len(pages))
        for reference, result in zip(reference_plates, explicit_plates, strict=True):
            with Image.open(reference) as a, Image.open(result) as b:
                diff = ImageChops.difference(a, b)
                self.assertLessEqual(diff.getextrema()[1], 1, result.name)

    def test_linear_and_radial_shadings_print_only_on_k_and_stay_vector(self):
        with p.Pdf.open(self.source) as pdf:
            domain = p.Array([0, 1])
            functions = [p.Dictionary(FunctionType=2, Domain=domain, N=1, C0=p.Array([.85]), C1=p.Array([.1])),
                         pdf.make_stream(bytes([228, 205, 132, 63, 24]), FunctionType=0, Domain=domain,
                                         Range=domain, BitsPerSample=8, Size=p.Array([5]))]
            for page_index, kind, coords, function in zip((3, 7), (2, 3),
                    ([20, 0, 190, 0], [100, 73, 0, 101, 74, 82]), functions):
                page = pdf.pages[page_index]
                page.Resources.Shading = p.Dictionary(Fade=p.Dictionary(ShadingType=kind, ColorSpace=p.Name.DeviceGray,
                                                                        Coords=p.Array(coords), Function=function,
                                                                        Extend=p.Array([True, True])))
                page.contents_add(b"q 20 18 174 112 re W n /Fade sh Q\n")
            self.source = self.folder / "shadings.pdf"
            pdf.save(self.source)
        gray, explicit, profile = self.export_k_pair()
        self.assert_same_k_plates(gray, explicit, (4, 8))
        with p.Pdf.open(explicit, attempt_recovery=False) as pdf, pdfium.PdfDocument(explicit) as reader:
            self.assertEqual(pdf.check_pdf_syntax(), [])
            self.assertEqual(pdf.Root.OutputIntents[0].DestOutputProfile.read_bytes(), profile.read_bytes())
            for page_index, kind in ((3, 2), (7, 3)):
                page = pdf.pages[page_index]
                active = []
                for args, op in p.parse_content_stream(page):
                    if str(op) == "sh":
                        active.append(page.Resources.Shading[str(args[0])])
                    if str(op) in ("scn", "SCN") and len(args) == 1:
                        pattern = page.Resources.get("/Pattern", {}).get(str(args[0]))
                        if isinstance(pattern, p.Dictionary) and pattern.get("/PatternType") == 2:
                            active.append(pattern.Shading)
                self.assertEqual([shade.ShadingType for shade in active], [kind])
                self.assertEqual(active[0].ColorSpace, p.Name.DeviceCMYK)
                with closing(reader[page_index]) as rendered, closing(rendered.get_textpage()) as text:
                    self.assertIn(f"Mixed page {page_index + 1}", text.get_text_bounded())
                    with closing(rendered.render(scale=1, grayscale=True)) as bitmap:
                        tones = bitmap.to_pil().convert("L")
                        lighter_x = 35 if kind == 2 else 100
                        self.assertGreater(tones.getpixel((lighter_x, 105)) - tones.getpixel((175, 105)), 30)

    def test_device_n_photo_keeps_soft_mask_in_both_k_modes(self):
        alpha_samples = bytes((0, 144, 186, 255))
        with p.Pdf.new() as pdf:
            tint = pdf.make_stream(b"{ 0 0 }", FunctionType=4, Domain=p.Array([0, 1, 0, 1]),
                                   Range=p.Array([0, 1] * 4))
            inks = p.Array([p.Name("/PANTONE 300 C"), p.Name("/Print purple")])
            space = p.Array([p.Name.DeviceN, inks, p.Name.DeviceCMYK, tint])
            alpha = pdf.make_stream(alpha_samples, Type=p.Name.XObject, Subtype=p.Name.Image,
                                    ColorSpace=p.Name.DeviceGray, Width=2, Height=2, BitsPerComponent=8)
            photo = pdf.make_stream(bytes((255, 160, 0, 64, 128, 255, 208, 0)), Type=p.Name.XObject,
                                    Subtype=p.Name.Image, Width=2, Height=2, BitsPerComponent=8,
                                    ColorSpace=space, SMask=alpha)
            page = pdf.add_blank_page(page_size=(120, 100))
            page.Resources = p.Dictionary(XObject=p.Dictionary(Photo=photo))
            page.Contents = pdf.make_stream(b"q 80 0 0 80 20 10 cm /Photo Do Q")
            pdf.save(self.source)

        gray, explicit, _ = self.export_k_pair(pages=1)
        samples = []
        for path, space in ((gray, p.Name.DeviceGray), (explicit, p.Name.DeviceCMYK)):
            with p.Pdf.open(path, attempt_recovery=False) as pdf:
                self.assertEqual(pdf.check_pdf_syntax(), [])
                page, = pdf.pages
                photo, = (image for image in page.Resources.XObject.values() if "/SMask" in image)
                self.assertEqual(photo.ColorSpace, space)
                self.assertEqual((photo.Width, photo.Height, photo.BitsPerComponent), (2, 2, 8))
                self.assertEqual(photo.SMask.ColorSpace, p.Name.DeviceGray)
                self.assertEqual(photo.SMask.read_bytes(), alpha_samples)
                self.assertTrue(any(str(op) == "Do" for _, op in p.parse_content_stream(page)))
                samples.append(photo.read_bytes())
            plates = engine.dispatch(dict(action="scan", input=str(path), ghostscript=self.gs,
                                          view={"tac_limit": 100}))
            self.assertEqual(plates["used_plates"], [{"name": "Black", "pages": [1]}])
        self.assertGreater(len(set(samples[0])), 1)
        self.assertEqual(samples[1], bytes(component for gray in samples[0] for component in (0, 0, 0, 255-gray)))

    def test_masked_photos_keep_their_transparency_in_explicit_k(self):
        with p.Pdf.open(self.source) as pdf, Image.new("RGB", (12, 8), (140, 50, 80)) as rgb, BytesIO() as jpeg:
            rgb.save(jpeg, "JPEG", quality=94)
            hard = pdf.make_stream(bytes([0x42, 0xF0]) * 8, Type=p.Name.XObject, Subtype=p.Name.Image,
                                   Width=12, Height=8, ImageMask=True, BitsPerComponent=1, Decode=p.Array([1, 0]))
            masked = pdf.make_stream(jpeg.getvalue(), Type=p.Name.XObject, Subtype=p.Name.Image,
                                     ColorSpace=p.Name.DeviceRGB, Width=12, Height=8, BitsPerComponent=8,
                                     Filter=p.Name.DCTDecode, Mask=hard)
            keyed = pdf.make_stream(bytes([32, 90, 160, 224] * 24), Type=p.Name.XObject, Subtype=p.Name.Image,
                                    ColorSpace=p.Name.DeviceGray, Width=12, Height=8, BitsPerComponent=8,
                                    Mask=p.Array([90, 160]), Decode=p.Array([.4, .4]))
            interpolated = pdf.make_stream(keyed.read_bytes(), Type=p.Name.XObject, Subtype=p.Name.Image,
                                           ColorSpace=p.Name.DeviceGray, Width=12, Height=8, BitsPerComponent=8,
                                           Mask=p.Array([90, 160]), Decode=p.Array([1, 0]), Interpolate=True)
            for page_index, photo in ((3, masked), (7, keyed), (9, interpolated)):
                page = pdf.pages[page_index]
                page.Resources.XObject = p.Dictionary(MaskedPhoto=photo)
                page.contents_add(b"q .87 g 20 32 180 100 re f 180 0 0 100 20 32 cm /MaskedPhoto Do Q\n")
            self.source = self.folder / "masked-photos.pdf"
            pdf.save(self.source)

        gray, explicit, _ = self.export_k_pair()
        self.assert_same_k_plates(gray, explicit, (4, 8, 10))
        with p.Pdf.open(explicit, attempt_recovery=False) as pdf, pdfium.PdfDocument(explicit) as reader:
            self.assertEqual(pdf.check_pdf_syntax(), [])
            for index in (3, 7, 9):
                images = [image for image in pdf.pages[index].Resources.XObject.values()
                          if image.get("/Subtype") == p.Name.Image and image.get("/ColorSpace") == p.Name.DeviceCMYK]
                self.assertEqual(len(images), 1)
                if index == 9:
                    self.assertEqual(images[0].Mask, p.Array([0, 0, 0, 0, 0, 0, 90, 160]))
                else:
                    self.assertIsInstance(images[0].Mask, p.Stream)
                    self.assertTrue(images[0].Mask.ImageMask)
                with closing(reader[index]) as page, closing(page.get_textpage()) as text:
                    self.assertIn(f"Mixed page {index + 1}", text.get_text_bounded())
            with closing(reader[7]) as page, closing(page.render(scale=1, grayscale=True)) as bitmap:
                tones = bitmap.to_pil().convert("L")
                self.assertGreater(tones.getpixel((42, 110)) - tones.getpixel((26, 110)), 30)

    def test_remaining_ink_prevents_publication(self):
        output = self.folder / "blocked.pdf"
        events = []
        residual = engine.PlateError({1: {"Cyan"}})
        with patch.object(engine, "verify_plates", side_effect=residual):
            encoded, _ = engine.respond(json.dumps(self.request(output, color_mode="gray")),
                                        progress=lambda stage, *_: events.append(stage))
        self.assertEqual(json.loads(encoded)["status"], "error")
        self.assertIn("1: Cyan", json.loads(encoded)["message"])
        self.assertNotIn("save", events)
        self.assertFalse(output.exists())


if __name__ == "__main__":
    unittest.main()
