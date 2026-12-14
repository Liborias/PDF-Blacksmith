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
from PIL import Image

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
