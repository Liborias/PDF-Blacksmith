"""Check maximum process ink and point measurements on actual proof plates."""

from base64 import b64decode
from contextlib import ExitStack
import json
import os
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
import zlib

import pikepdf as p
from PIL import Image

import engine
from proof import TONE_BAND_ROWS, maximum_process_ink, plate_metrics


class ProcessInkTests(unittest.TestCase):
    def test_sums_values_in_the_same_pixel_and_finds_peaks_in_later_strips(self):
        with ExitStack() as stack:
            channels = [stack.enter_context(Image.new("L", (3, 140), 255)) for _ in range(4)]
            self.assertEqual(maximum_process_ink(channels), 0)
            channels[0].putpixel((0, 0), 0)
            channels[1].putpixel((1, 0), 0)
            self.assertEqual(maximum_process_ink(channels), 100)
            for image in channels:
                image.putpixel((1, 135), 0)
            self.assertEqual(maximum_process_ink(channels), 400)

    def test_excludes_spot_equivalents_from_process_coverage(self):
        with TemporaryDirectory() as folder:
            paths = {}
            for name in ("Cyan", "Magenta", "Yellow", "Black", "Varnish"):
                path = Path(folder) / f"{name}.tif"
                with Image.new("L", (1, 1), 0 if name in ("Cyan", "Varnish") else 255) as image:
                    image.save(path)
                paths[name] = path
            plates, coverage, _ = plate_metrics(paths, list(paths))
            self.assertEqual(coverage, 100)
            self.assertTrue(next(plate for plate in plates if plate["name"] == "Varnish")["active"])

    def test_ghostscript_proof_measures_the_selected_print_box(self):
        with TemporaryDirectory() as folder:
            source = Path(folder) / "coverage.pdf"
            with p.Pdf.new() as pdf:
                page = pdf.add_blank_page(page_size=(120, 100))
                page.TrimBox = p.Array([0, 0, 49, 100])
                page.Contents = pdf.make_stream(b"1 0 0 0 k 0 0 45 100 re f .4 .6 .2 .8 k 58 0 62 100 re f")
                pdf.save(source)
            original = source.read_bytes()
            request = dict(action="preview", input=str(source), ghostscript=os.environ["BLACKSMITH_TEST_GS"])

            def preview(box, **options):
                encoded, _ = engine.respond(json.dumps(dict(request, view=dict(page=1, box=box, **options))))
                reply = json.loads(encoded)
                self.assertEqual(reply["status"], "ok", reply)
                return reply["view"]["maximum_tac"]

            self.assertAlmostEqual(preview("media"), 200, delta=1)
            self.assertAlmostEqual(preview("trim"), 100, delta=1)
            self.assertAlmostEqual(preview("media", plates=[], rotation=90), 200, delta=1)
            self.assertEqual(source.read_bytes(), original)

    def test_ghostscript_proof_exposes_exact_process_and_spot_tones(self):
        with TemporaryDirectory() as folder:
            source = Path(folder) / "spot.pdf"
            with p.Pdf.new() as pdf:
                page = pdf.add_blank_page(page_size=(120, 100))
                page.TrimBox = p.Array([55, 10, 110, 95])
                alternate = p.Dictionary(FunctionType=2, Domain=[0, 1], C0=[0, 0, 0, 0],
                                         C1=[0, 0, 0, 1], N=1)
                page.Resources = p.Dictionary(ColorSpace=p.Dictionary(
                    V=p.Array([p.Name.Separation, p.Name.Varnish, p.Name.DeviceCMYK, alternate])))
                page.Contents = pdf.make_stream(
                    b".25 .5 .75 1 k 0 0 48 100 re f /V cs .6 scn 55 0 65 100 re f")
                pdf.save(source)
            original = source.read_bytes()
            request = dict(action="preview", input=str(source), ghostscript=os.environ["BLACKSMITH_TEST_GS"])

            def preview(**options):
                encoded, _ = engine.respond(json.dumps(dict(request, view=dict(page=1, **options))))
                reply = json.loads(encoded)
                self.assertEqual(reply["status"], "ok", reply)
                return reply["view"]

            def sample(result, x_fraction, y_fraction):
                raster = result["plate_tones"]
                width, height = raster["width"], raster["height"]
                x, y = int(width * x_fraction), int(height * y_fraction)
                band, row = divmod(y, TONE_BAND_ROWS)
                size = width * min(TONE_BAND_ROWS, height - band * TONE_BAND_ROWS)
                values = {}
                for plate, codes in zip(result["plates"], raster["bands"], strict=True):
                    data = b64decode(codes[0] if len(codes) == 1 else codes[band])
                    if len(data) == 1:
                        gray = data[0]
                    else:
                        if len(data) != size:
                            data = zlib.decompress(data)
                        self.assertEqual(len(data), size)
                        gray = data[row * width + x]
                    values[plate["name"]] = (255 - gray) * 100 / 255
                return values

            full = preview(box="media")
            left = sample(full, .2, .4)
            self.assertEqual(list(left), ["Cyan", "Magenta", "Yellow", "Black", "Varnish"])
            for name, tint in zip(left, (25, 50, 75, 100, 0), strict=True):
                self.assertAlmostEqual(left[name], tint, delta=.5, msg=name)
            spot = sample(full, .75, .4)
            self.assertEqual([spot[name] for name in ("Cyan", "Magenta", "Yellow", "Black")], [0]*4)
            self.assertAlmostEqual(spot["Varnish"], 60, delta=.5)
            hidden = preview(box="media", rotation=90, proof_display="gray", hide_plates=list(left))
            self.assertEqual(hidden["plate_tones"], full["plate_tones"])
            trim = preview(box="trim", rotation=270)
            self.assertEqual(sample(trim, .2, .4), spot)
            self.assertEqual(source.read_bytes(), original)


    def test_document_scan_lists_pages_above_tac_for_all_and_selected_pages(self):
        with TemporaryDirectory() as folder:
            source = Path(folder) / "mixed-coverage.pdf"
            with p.Pdf.new() as pdf:
                page = pdf.add_blank_page(page_size=(120, 100))
                page.TrimBox = p.Array([0, 0, 49, 100])
                page.Contents = pdf.make_stream(b"1 0 0 0 k 0 0 45 100 re f 1 1 1 1 k 58 0 62 100 re f")
                for content in (
                    b"1 1 1 0 k 0 0 120 100 re f",
                    b"1 1 0 0 k 0 0 120 100 re f",
                    b"",
                    b"1 1 1 1 k 0 0 120 100 re f",
                ):
                    page = pdf.add_blank_page(page_size=(120, 100))
                    page.Contents = pdf.make_stream(content)
                page = pdf.add_blank_page(page_size=(120, 100))
                alternate = p.Dictionary(FunctionType=2, Domain=[0, 1], C0=[0, 0, 0, 0],
                                         C1=[1, 1, 1, 1], N=1)
                page.Resources = p.Dictionary(ColorSpace=p.Dictionary(
                    V=p.Array([p.Name.Separation, p.Name.Varnish, p.Name.DeviceCMYK, alternate])))
                page.Contents = pdf.make_stream(b"/V cs 1 scn 0 0 120 100 re f")
                pdf.save(source)
            original = source.read_bytes()
            request = dict(action="scan", input=str(source), ghostscript=os.environ["BLACKSMITH_TEST_GS"])

            def scan(**options):
                encoded, _ = engine.respond(json.dumps(dict(request, view=options)))
                reply = json.loads(encoded)
                self.assertEqual(reply["status"], "ok", reply)
                return reply["view"]

            full = scan(tac_limit=300)
            self.assertEqual(full["pages"], 6)
            self.assertEqual(full["tac_check"], {"limit": 300, "over_limit": [
                {"page": 1, "maximum_tac": 400}, {"page": 5, "maximum_tac": 400}]})
            selected = scan(order=[6, 5, 2], tac_limit=300, hide_plates=["Cyan", "Magenta", "Yellow", "Black"])
            self.assertEqual(selected["pages"], 3)
            self.assertEqual(selected["tac_check"], {"limit": 300, "over_limit": [{"page": 5, "maximum_tac": 400}]})
            self.assertIn({"name": "Varnish", "pages": [6]}, selected["used_plates"])
            trim = scan(box="trim", order=[1, 2], tac_limit=150.5)
            self.assertEqual(trim["tac_check"], {"limit": 150.5, "over_limit": [{"page": 2, "maximum_tac": 300}]})
            self.assertEqual(scan(order=[4], tac_limit=0)["tac_check"], {"limit": 0, "over_limit": []})
            self.assertEqual(scan(order=[3], tac_limit=0)["tac_check"]["over_limit"], [{"page": 3, "maximum_tac": 200}])
            self.assertNotIn("tac_check", scan())
            for invalid in ("300", True, -1, 401, float("nan")):
                encoded, _ = engine.respond(json.dumps(dict(request, view=dict(tac_limit=invalid))))
                reply = json.loads(encoded)
                self.assertEqual(reply["status"], "error", reply)
                self.assertIn("Limit TAC", reply["message"])
            self.assertEqual(source.read_bytes(), original)


if __name__ == "__main__":
    unittest.main()
