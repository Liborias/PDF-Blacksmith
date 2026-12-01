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
