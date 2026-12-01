"""Real PDF staging contract; never publishes a public destination."""
from pathlib import Path
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from export_copy_stage import stage_full_copy
from export_note_filter import NoteFilterError, file_digest


class CopyStageTests(unittest.TestCase):
    def setUp(self):
        try:
            import pikepdf
        except ImportError:
            self.skipTest("pikepdf runtime unavailable")
        self.p = pikepdf
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.source = Path(self.temp.name) / "source.pdf"

    def fixture(self, *, signed=False, encrypted=False, unknown=False):
        p = self.p
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            note = pdf.make_indirect(p.Dictionary(Type=p.Name.Annot,
                Subtype=p.Name("/Unknown" if unknown else "/Text"),
                Rect=p.Array([10, 10, 20, 20])))
            link = pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Link,
                Rect=p.Array([20, 20, 30, 30]), Dest=p.Array([page.obj, p.Name.Fit])))
            page.obj.Annots = p.Array([note, link])
            if signed:
                pdf.Root.Custom = pdf.make_indirect(p.Dictionary(
                    Type=p.Name.Sig, ByteRange=p.Array([0, 1, 2, 3])))
            kwargs = {"encryption": p.Encryption(owner="owner", user="user")} if encrypted else {}
            pdf.save(self.source, **kwargs)
        return file_digest(self.source)

    def test_exact_copy_and_cleanup(self):
        before = self.fixture()
        with stage_full_copy(self.source, expected_digest=before, include_notes=True) as (out, counts):
            self.assertEqual(file_digest(out), before)
            self.assertEqual(counts["notes_removed"], 0)
        self.assertFalse(out.exists())
        self.assertEqual(file_digest(self.source), before)

    def test_filtered_copy(self):
        before = self.fixture()
        with stage_full_copy(self.source, expected_digest=before, include_notes=False) as (out, counts):
            self.assertEqual(counts, {"notes_removed": 1, "popups_removed": 0})
            with self.p.Pdf.open(out) as pdf:
                self.assertEqual([str(a.Subtype) for a in pdf.pages[0].obj.Annots], ["/Link"])
        self.assertFalse(out.exists())
        self.assertEqual(file_digest(self.source), before)

    def test_signature_outside_fields(self):
        before = self.fixture(signed=True)
        with self.assertRaisesRegex(NoteFilterError, "protected_document"):
            with stage_full_copy(self.source, expected_digest=before, include_notes=False):
                self.fail("unexpected staged output")
        with stage_full_copy(self.source, expected_digest=before, include_notes=True) as (out, _):
            self.assertEqual(file_digest(out), before)

    def test_encrypted_and_unknown(self):
        for options in ({"encrypted": True}, {"unknown": True}):
            before = self.fixture(**options)
            password = "user" if options.get("encrypted") else ""
            with self.assertRaisesRegex(NoteFilterError, "preflight_blocked"):
                with stage_full_copy(self.source, expected_digest=before, include_notes=False, password=password):
                    self.fail("unexpected staged output")
            with stage_full_copy(self.source, expected_digest=before, include_notes=True, password=password) as (out, _):
                self.assertEqual(file_digest(out), before)

    def test_source_change_and_invalid_identity(self):
        before = self.fixture()
        with self.assertRaisesRegex(NoteFilterError, "invalid_source_identity"):
            with stage_full_copy(self.source, expected_digest=b"", include_notes=True):
                self.fail("unexpected staged output")
        with self.assertRaisesRegex(NoteFilterError, "source_changed"):
            with stage_full_copy(self.source, expected_digest=before, include_notes=True) as (out, _):
                with self.source.open("ab") as f:
                    f.write(b"\n% changed\n")
        self.assertFalse(out.exists())
        with self.assertRaisesRegex(NoteFilterError, "source_changed"):
            with stage_full_copy(self.source, expected_digest=before, include_notes=True):
                self.fail("unexpected staged output")


if __name__ == "__main__":
    unittest.main()
