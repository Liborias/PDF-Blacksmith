"""Check maximum process ink against the actual proof separation rasters."""

from contextlib import ExitStack
import json
import os
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

import pikepdf as p
from PIL import Image

import engine
from proof import maximum_process_ink, plate_metrics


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
            plates, coverage = plate_metrics(paths, list(paths))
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


if __name__ == "__main__":
    unittest.main()
