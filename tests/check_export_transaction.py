import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
import pikepdf
import engine
from export_target_protocol import capture_export_approval, capture_source_approval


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
                "export_target": snapshot, "replace_document": str(self.src),
                "export_sources": capture_source_approval(str(self.src), str(self.src))}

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

    def test_source_change_during_export(self):
        self.dst.write_bytes(b"old")
        req = self.request()
        actual = engine.transform
        def mutate(source, private):
            self.assertNotEqual(source, self.src)
            result = actual(source, private)
            self.src.write_bytes(b"external source change")
            return result
        with patch.object(engine, "transform", side_effect=mutate):
            with self.assertRaisesRegex(engine.UserError, "Zdrojové PDF"):
                engine.dispatch(req)
        self.assertEqual(self.dst.read_bytes(), b"old")
        self.assertEqual(self.src.read_bytes(), b"external source change")
        self.assertFalse(list(self.root.glob("pdftisk-*")))

    def test_original_change_with_draft(self):
        original = self.root / "original.pdf"
        original.write_bytes(self.original)
        req = self.request()
        req["replace_document"] = str(original)
        req["export_sources"] = capture_source_approval(str(self.src), str(original))
        actual = engine.transform
        def mutate(source, private):
            result = actual(source, private)
            original.write_bytes(b"changed")
            return result
        with patch.object(engine, "transform", side_effect=mutate):
            with self.assertRaisesRegex(engine.UserError, "Zdrojové PDF"):
                engine.dispatch(req)
        self.assertFalse(self.dst.exists())
        self.assertEqual(self.src.read_bytes(), self.original)

    def test_new_target_appears_at_publication(self):
        req = self.request()
        publish = engine.publish_new_file
        def race(pending, destination):
            if destination == self.dst:
                destination.write_bytes(b"other writer")
            return publish(pending, destination)
        with patch.object(engine, "publish_new_file", side_effect=race):
            with self.assertRaises(FileExistsError):
                engine.dispatch(req)
        self.assertEqual(self.dst.read_bytes(), b"other writer")

    def test_save_document_without_export_approval(self):
        with engine.output_file(self.src, {"action":"save_document", "output":str(self.dst)}) as pending:
            pending.write_bytes(self.original)
        self.assertEqual(self.dst.read_bytes(), self.original)


    def test_source_change_after_confirmation(self):
        req = self.request()
        self.src.write_bytes(b"changed before execution")
        with self.assertRaises(engine.UserError):
            engine.dispatch(req)
        self.assertFalse(self.dst.exists())

    def test_source_change_before_signature_retry(self):
        req = self.request()
        with patch.object(engine, "transform", side_effect=engine.SignedPDF("signed")):
            with self.assertRaises(engine.SignedPDF):
                engine.dispatch(req)
        self.src.write_bytes(b"changed before retry")
        with self.assertRaises(engine.UserError):
            engine.dispatch({**req, "clear_signatures": True})
        self.assertFalse(self.dst.exists())

    def test_missing_source_approval(self):
        req = self.request()
        del req["export_sources"]
        with self.assertRaises(engine.UserError):
            engine.dispatch(req)
        self.assertFalse(self.dst.exists())

    def test_probe_returns_source_approval(self):
        result = engine.dispatch({"action":"export_target_probe", "input":str(self.src),
                                  "output":str(self.dst), "replace_document":str(self.src)})
        self.assertEqual(len(result["export_sources"]), 1)
        engine.dispatch({"action":"transform", "input":str(self.src), "output":str(self.dst),
                         "preset":"export", **result})
        self.assertEqual(self.dst.read_bytes(), self.original)
