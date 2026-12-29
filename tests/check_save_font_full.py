from io import BytesIO
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import TestCase
from unittest.mock import patch

from fontTools.ttLib import TTCollection, TTFont
from fontTools.ttLib.reorderGlyphs import reorderGlyphs
import pikepdf as pdf

import check_save_font_plan as fixtures
from engine import dispatch, UserError
from save_font_inventory import metadata


class FullCopy(TestCase):
    fixture = fixtures.SaveFontPlan.fixture

    def setUp(self):
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.path = Path(folder.name)/"source.pdf"
        self.target = self.path.with_name("full.pdf")
        self.catalog = []
        mock = patch("save_font_plan.local_fonts", return_value=self.catalog)
        mock.start()
        self.addCleanup(mock.stop)
        self.fixture()

    def install(self, collection=False, **kw):
        tt = TTFont(BytesIO(fixtures.program(**kw)))
        reorderGlyphs(tt, [".notdef", "B", "A"])
        file = self.path.with_name("local.ttc" if collection else "local.ttf")
        if collection:
            family = TTCollection()
            family.fonts = [TTFont(BytesIO(fixtures.program(style="Italic"))), tt]
            family.save(file)
            with TTCollection(file) as saved:
                self.catalog[:] = [(metadata(f), file, i) for i, f in enumerate(saved.fonts)]
        else:
            tt.save(file)
            with TTFont(file) as saved:
                self.catalog[:] = [(metadata(saved), file, -1)]
        return file

    def job(self, scope="full"):
        view = dispatch(dict(action="save_font_plan", input=str(self.path), font_scope=scope))
        return dict(action="save_font_"+scope, input=str(self.path), output=str(self.target),
                    font_plan_id=view["font_plan"]["plan_id"])

    def test_complete_used_face(self):
        for cid in (False, True):
            with self.subTest(cid=cid):
                self.fixture(cid=cid)
                original = self.path
                self.target = original.with_name("reduced.pdf")
                dispatch(self.job("subset"))
                self.path = self.target
                self.target = original.with_name("copy.pdf")
                self.install(collection=cid)
                before = self.path.read_bytes()
                dispatch(self.job())
                self.assertEqual(self.path.read_bytes(), before)
                with pdf.open(self.target) as doc:
                    font = doc.pages[0].Resources.Font.F
                    self.assertEqual(str(font.BaseFont), "/Demo-Bold")
                    if cid:
                        font = font.DescendantFonts[0]
                        self.assertEqual(font.CIDToGIDMap.read_bytes()[4:6], b"\x00\x02")
                    desc = font.FontDescriptor
                    self.assertNotIn("/CIDSet", desc)
                    self.assertEqual(str(desc.FontName), "/Demo-Bold")
                    data = desc.FontFile2.read_bytes()
                    self.assertFalse(data.startswith(b"ttcf"))
                    with TTFont(BytesIO(data)) as saved:
                        self.assertEqual(saved["name"].getDebugName(6), "Demo-Bold")
                        self.assertEqual(saved.getGlyphID(saved.getBestCmap()[65]), 2)
                        self.assertIn(66, saved.getBestCmap())
                    self.assertEqual(sum(1 for obj in doc.objects
                                         if isinstance(obj, pdf.Dictionary) and "/FontFile2" in obj), 1)
                self.target.unlink()
                self.path.unlink()
                self.path = original

    def test_reject_mismatch(self):
        for options in (dict(revision=2.0), dict(missing=True), dict(width=501), dict(shape=325)):
            self.install(**options)
            with self.assertRaises(UserError):
                dispatch(self.job(), font_confirm=lambda *_: True)
            self.assertFalse(self.target.exists())

    def test_consent_and_change(self):
        file = self.install(flags=2)
        job = self.job()
        with self.assertRaises(UserError):
            dispatch(job)
        with self.assertRaises(UserError):
            dispatch(job, font_confirm=lambda *_: False)
        def change(report, target):
            self.assertEqual(report["scope"], "full")
            self.assertEqual(report["entries"][0]["reasons"], ["restricted"])
            file.write_bytes(fixtures.program(revision=2.0))
            return True
        with self.assertRaises(UserError):
            dispatch(job, font_confirm=change)
        self.assertFalse(self.target.exists())
        self.install(flags=2)
        dispatch(self.job(), font_confirm=lambda *_: True)
        with pdf.open(self.target) as doc:
            data = doc.pages[0].Resources.Font.F.FontDescriptor.FontFile2.read_bytes()
            self.assertEqual(data, file.read_bytes())

    def test_scope_and_target(self):
        self.install(flags=0x108)
        outdated = self.job("subset")
        outdated["action"] = "save_font_full"
        with self.assertRaises(UserError):
            dispatch(outdated)
        job = self.job()
        dispatch(job)
        before = self.target.read_bytes()
        with self.assertRaises(UserError):
            dispatch(job)
        self.assertEqual(before, self.target.read_bytes())
