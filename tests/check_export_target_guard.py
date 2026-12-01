from pathlib import Path
import os
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from export_target_guard import capture_target, verify_target, TargetChanged


class TargetGuardTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.target = self.root / "target.pdf"

    def test_absent_and_appears(self):
        approved = capture_target(self.target)
        self.assertIsNone(approved.file_state)
        verify_target(self.target, approved)
        self.target.write_bytes(b"new")
        with self.assertRaisesRegex(TargetChanged, "target_changed"):
            verify_target(self.target, approved)

    def test_unchanged_and_changed(self):
        self.target.write_bytes(b"old")
        approved = capture_target(self.target)
        verify_target(self.target, approved)
        before = self.target.stat()
        self.target.write_bytes(b"new")
        os.utime(self.target, ns=(before.st_atime_ns, before.st_mtime_ns))
        with self.assertRaisesRegex(TargetChanged, "target_changed"):
            verify_target(self.target, approved)

    def test_replacement_and_removal(self):
        self.target.write_bytes(b"old")
        approved = capture_target(self.target)
        new = self.root / "new.pdf"
        new.write_bytes(b"old")
        os.replace(new, self.target)
        with self.assertRaisesRegex(TargetChanged, "target_changed"):
            verify_target(self.target, approved)
        approved = capture_target(self.target)
        self.target.unlink()
        with self.assertRaisesRegex(TargetChanged, "target_changed"):
            verify_target(self.target, approved)

    def test_protected_and_wrong_path(self):
        self.target.write_bytes(b"source")
        approved = capture_target(self.target)
        with self.assertRaisesRegex(TargetChanged, "protected_destination"):
            verify_target(self.target, approved, protected=(self.target,))
        alias = self.root / "alias.pdf"
        os.link(self.target, alias)
        with self.assertRaisesRegex(TargetChanged, "protected_destination"):
            verify_target(alias, capture_target(alias), protected=(self.target,))
        with self.assertRaisesRegex(TargetChanged, "target_changed"):
            verify_target(alias, approved)

    def test_directory_and_missing_parent(self):
        self.target.mkdir()
        with self.assertRaisesRegex(TargetChanged, "unsupported_target"):
            capture_target(self.target)
        with self.assertRaisesRegex(TargetChanged, "target_unavailable"):
            capture_target(self.root / "missing" / "out.pdf")
        with self.assertRaisesRegex(TargetChanged, "missing_target_snapshot"):
            verify_target(self.target, None)

    def test_parent_replaced(self):
        folder = self.root / "folder"
        folder.mkdir()
        target = folder / "out.pdf"
        approved = capture_target(target)
        folder.rename(self.root / "old-folder")
        folder.mkdir()
        with self.assertRaisesRegex(TargetChanged, "target_changed"):
            verify_target(target, approved)


if __name__ == "__main__":
    unittest.main()
