import json
from pathlib import Path
import tempfile
import unittest

from export_target_guard import capture_target, TargetChanged
from export_target_protocol import capture_export_approval, parse_snapshot, snapshot_payload, verify_export_approval


class TargetProtocolTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.target = Path(self.temp.name) / "target.pdf"

    def request(self):
        payload = capture_export_approval(self.target)
        return {"action": "transform", "output": str(self.target),
                "overwrite": payload["state"] is not None,
                "export_target": json.loads(json.dumps(payload))}

    def test_roundtrip(self):
        for exists in (False, True):
            if exists:
                self.target.write_bytes(b"old")
            req = self.request()
            self.assertEqual(parse_snapshot(req["export_target"]), capture_target(self.target))
            verify_export_approval(req)

    def test_retry_does_not_refresh(self):
        self.target.write_bytes(b"old")
        req = self.request()
        verify_export_approval(req)
        self.target.write_bytes(b"new")
        with self.assertRaisesRegex(TargetChanged, "target_changed"):
            verify_export_approval({**req, "clear_signatures": True})

    def test_wrong_scope_and_destination(self):
        req = self.request()
        for change in ({"action": "save_document"}, {"replace_source": True},
                       {"overwrite": True}, {"output": str(self.target.with_name("draft.pdf"))}):
            with self.assertRaises(TargetChanged):
                verify_export_approval({**req, **change})

    def test_invalid_payload(self):
        base = self.request()["export_target"]
        for change in ({"version": True}, {"version": 2}, {"parent": [1, 2]},
                       {"parent": ["1", "0"]}, {"sha256": "a"*64},
                       {"path": ""}, {"unexpected": True}):
            with self.assertRaisesRegex(TargetChanged, "invalid_target_snapshot"):
                parse_snapshot({**base, **change})

    def test_large_integer_precision(self):
        payload = self.request()["export_target"]
        payload["parent"] = ["2", "90071992547409931234"]
        self.assertEqual(snapshot_payload(parse_snapshot(payload)), payload)
