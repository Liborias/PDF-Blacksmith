import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
import pikepdf
import engine
from export_target_protocol import capture_export_approval


class ExportTransactionTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.src = self.root / "source.pdf"
        self.dst = self.root / "target.pdf"
        with pikepdf.Pdf.new() as pdf:
            pdf.add_blank_page()
            pdf.save(self.src)
        self.original = self.src.read_bytes()

    def request(self):
        snapshot = capture_export_approval(self.dst, protected=(self.src,))
        return {"action": "transform", "input": str(self.src), "output": str(self.dst),
                "preset": "export", "overwrite": snapshot["state"] is not None,
                "export_target": snapshot, "replace_document": str(self.src)}

    def test_real_copy_new_and_existing(self):
        for existing in (False, True):
            if existing:
                self.dst.write_bytes(b"old")
            engine.dispatch(self.request())
            self.assertEqual(self.dst.read_bytes(), self.original)
        self.assertEqual(self.src.read_bytes(), self.original)

    def test_missing_and_changed_approval(self):
        req = self.request()
        with self.assertRaises(engine.UserError):
            engine.dispatch({k:v for k,v in req.items() if k != "export_target"})
        self.dst.write_bytes(b"new")
        with self.assertRaises(engine.UserError):
            engine.dispatch(req)
        self.assertEqual(self.dst.read_bytes(), b"new")

    def test_change_during_transform(self):
        self.dst.write_bytes(b"old")
        req = self.request()
        actual = engine.transform
        def mutate(src, private):
            self.assertNotIn("export_target", private)
            self.assertFalse(private["overwrite"])
            result = actual(src, private)
            self.dst.write_bytes(b"changed externally")
            return result
        with patch.object(engine, "transform", side_effect=mutate):
            with self.assertRaises(engine.UserError):
                engine.dispatch(req)
        self.assertEqual(self.dst.read_bytes(), b"changed externally")
        self.assertEqual(self.src.read_bytes(), self.original)
        self.assertFalse(list(self.root.glob("pdftisk-*")))

    def test_draft_private_output(self):
        req = self.request()
        req["view"] = {"order":[1], "rotations":[90], "bookmarks":[]}
        engine.dispatch(req)
        with pikepdf.Pdf.open(self.dst) as pdf:
            self.assertEqual(int(pdf.pages[0].obj.Rotate), 90)
        self.assertEqual(self.src.read_bytes(), self.original)

    def test_retry_unchanged_approval(self):
        self.dst.write_bytes(b"old")
        req = self.request()
        with patch.object(engine, "transform", side_effect=engine.SignedPDF("signed")):
            with self.assertRaises(engine.SignedPDF):
                engine.dispatch(req)
        self.dst.write_bytes(b"changed")
        with self.assertRaises(engine.UserError):
            engine.dispatch({**req, "clear_signatures": True})
        self.assertEqual(self.dst.read_bytes(), b"changed")
