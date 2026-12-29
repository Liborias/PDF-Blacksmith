from io import BytesIO
import json
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory
from unittest import TestCase
from unittest.mock import patch

import pikepdf as pdf
from fontTools.ttLib import TTFont

import check_save_font_plan as fixtures
from engine import UserError, dispatch
from save_font_plan import Blocked


class SubsetCopy(TestCase):
    fixture = fixtures.SaveFontPlan.fixture

    def setUp(self):
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.path = Path(folder.name)/"source.pdf"
        self.target = self.path.with_name("copy.pdf")
        self.fixture()

    def job(self):
        result = dispatch(dict(action="save_font_plan", input=str(self.path), font_scope="subset"))
        return dict(action="save_font_subset", input=str(self.path), output=str(self.target),
                    font_plan_id=result["font_plan"]["plan_id"])

    def verify(self, flags=8):
        with pdf.open(self.target) as doc:
            font = doc.pages[0].Resources.Font.F
            if font.Subtype == pdf.Name.Type0:
                font = font.DescendantFonts[0]
            stream = font.FontDescriptor.FontFile2
            data = stream.read_bytes()
            self.assertEqual(len(data), stream.Length1)
            with TTFont(BytesIO(data)) as tt:
                self.assertEqual(tt["OS/2"].fsType, flags)
                self.assertEqual(tt["maxp"].numGlyphs, 2)
                self.assertEqual(tt.getGlyphID(tt.getBestCmap()[65]), 1)
                self.assertNotIn(66, tt.getBestCmap())

    def test_roundtrip(self):
        for cid in (False, True):
            self.fixture(cid=cid)
            before = self.path.read_bytes()
            dispatch(self.job())
            self.verify()
            self.assertEqual(before, self.path.read_bytes())
            self.target.unlink()

    def test_target_guards(self):
        job = self.job()
        before = self.path.read_bytes()
        self.target.write_bytes(b"keep")
        for request in (job, dict(job, overwrite=True), dict(job, output=str(self.path))):
            with self.assertRaises(UserError):
                dispatch(request)
        self.assertEqual(self.target.read_bytes(), b"keep")
        self.assertEqual(before, self.path.read_bytes())

    def test_check_failure(self):
        job = self.job()
        before = self.path.read_bytes()
        with patch("save_font_subset.compare_pages", side_effect=Blocked("appearance")):
            with self.assertRaises(UserError):
                dispatch(job)
        self.assertEqual(before, self.path.read_bytes())
        self.assertEqual(list(self.path.parent.iterdir()), [self.path])
        self.fixture(flags=2)
        with self.assertRaises(UserError):
            dispatch(job, font_confirm=lambda *_: True)
        self.assertFalse(self.target.exists())

    def test_consent(self):
        self.fixture(flags=0x108)
        job = self.job()
        with self.assertRaises(UserError):
            dispatch(job)
        with self.assertRaises(UserError):
            dispatch(dict(job, confirm=True))
        self.assertFalse(self.target.exists())
        def attempt(previous=None):
            engine = Path(__file__).resolve().parents[1]/"engine.py"
            with subprocess.Popen([sys.executable, str(engine), "--font-subset"],
                                  stdin=subprocess.PIPE, stdout=subprocess.PIPE) as proc:
                proc.stdin.write(json.dumps(job).encode()+b"\n")
                proc.stdin.flush()
                first = json.loads(proc.stdout.readline())
                if first["status"] != "font_confirmation":
                    proc.kill()
                    self.fail(first)
                answer = dict(ticket=first["ticket"], plan_id=first["plan_id"], confirm=True)
                output, _ = proc.communicate(json.dumps(previous or answer).encode()+b"\n", timeout=30)
                self.assertEqual(first["issues"][0]["reasons"], ["no_subsetting"])
                return answer, json.loads(output)
        previous, result = attempt()
        self.assertEqual(result["status"], "ok", result)
        self.verify(0x108)
        self.target.unlink()
        _, result = attempt(previous)
        self.assertEqual(result["status"], "error")
        self.assertFalse(self.target.exists())

    def test_changes_during_prompt(self):
        self.fixture(flags=2)
        job = self.job()
        def change(report, target):
            target.write_bytes(b"other file")
            return True
        with self.assertRaises(UserError):
            dispatch(job, font_confirm=change)
        self.assertEqual(self.target.read_bytes(), b"other file")
        self.target.unlink()
        def changed_source(report, target):
            self.path.write_bytes(b"new source")
            return True
        with self.assertRaises(UserError):
            dispatch(job, font_confirm=changed_source)
        self.assertFalse(self.target.exists())
        self.assertEqual(self.path.read_bytes(), b"new source")
