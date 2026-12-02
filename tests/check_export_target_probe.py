import tempfile
import unittest
from pathlib import Path
from export_target_probe import probe_export_target
from export_target_guard import TargetChanged
from export_target_protocol import parse_snapshot


class TargetProbeTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.src = Path(self.temp.name) / "source.pdf"
        self.src.write_bytes(b"source")
        self.out = self.src.with_name("output.pdf")
        self.req = {"action": "export_target_probe", "input": str(self.src), "output": str(self.out)}

    def test_absent_and_existing(self):
        self.assertIsNone(parse_snapshot(probe_export_target(self.req)).file_state)
        self.assertFalse(self.out.exists())
        self.out.write_bytes(b"old")
        self.assertIsNotNone(parse_snapshot(probe_export_target(self.req)).file_state)
        self.assertEqual(self.out.read_bytes(), b"old")

    def test_protected(self):
        with self.assertRaisesRegex(TargetChanged, "protected_destination"):
            probe_export_target({**self.req, "output": str(self.src)})
        self.out.write_bytes(b"original")
        with self.assertRaisesRegex(TargetChanged, "protected_destination"):
            probe_export_target({**self.req, "replace_document": str(self.out)})

    def test_invalid(self):
        for change in ({"action": "transform"}, {"overwrite": True}, {"replace_source": True},
                       {"export_target": {}}, {"output": str(self.out.with_suffix(".txt"))},
                       {"input": str(self.out)}):
            with self.assertRaises(TargetChanged):
                probe_export_target({**self.req, **change})
