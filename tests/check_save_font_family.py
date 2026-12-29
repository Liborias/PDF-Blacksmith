from io import BytesIO
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import TestCase
from unittest.mock import patch

from fontTools.ttLib import TTFont
import pikepdf as pdf
from pypdfium2 import PdfDocument

import check_save_font_plan as fixtures
from engine import dispatch, UserError
from save_font_inventory import metadata


class FamilyCopy(TestCase):
    fixture = fixtures.SaveFontPlan.fixture

    def setUp(self):
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.path = Path(folder.name)/"source.pdf"
        self.target = self.path.with_name("family.pdf")
        self.edited = self.path.with_name("edited.pdf")
        self.catalog = []
        mock = patch("save_font_plan.local_fonts", return_value=self.catalog)
        mock.start()
        self.addCleanup(mock.stop)
        self.fixture()
        self.add("Bold")
        self.names = ["Demo-Bold", "Demo-Italic"]

    def add(self, style, flags=8):
        path = self.path.with_name(style+".ttf")
        with TTFont(BytesIO(fixtures.program(style=style, flags=flags))) as tt:
            for table in tt["cmap"].tables:
                if table.isUnicode():
                    table.cmap[32] = "B"  # empty glyph in the synthetic face
            tt.save(path)
        with TTFont(path) as tt:
            self.catalog.append((metadata(tt), path, -1))
        return path

    def job(self, names=None):
        faces = self.names if names is None else names
        result = dispatch(dict(action="save_font_plan", input=str(self.path),
                               font_scope="family", family_faces=faces))["font_plan"]
        return dict(action="save_font_family", input=str(self.path), output=str(self.target),
                    font_plan_id=result["plan_id"], family_faces=faces)

    def faces(self, path):
        result = dispatch(dict(action="document_font_faces", input=str(path)))
        return {r["name"]: r for r in result["document_fonts"]}

    def edit(self, alias, rich=False):
        block = dict(text="A", origin=[40, 400], align="left", width=120, height=60,
                     rotation=0, leading=1.2, tracking=0)
        if rich:
            block["runs"] = [dict(start=0, end=1, font=alias, size=14, tracking=0, color=0)]
        changes = dict(insert=True, font=alias, size=14, block=block)
        dispatch(dict(action="text_edit", input=str(self.target), output=str(self.edited),
                      text_edit=changes, page_local=True, view=dict(page=1)))

    def test_edit_offline(self):
        italic = self.add("Italic")
        expected = italic.read_bytes()
        original = self.path.read_bytes()
        dispatch(self.job())
        self.assertEqual(self.path.read_bytes(), original)
        for _, file, _ in self.catalog:
            file.unlink()
        self.catalog.clear()
        faces = self.faces(self.target)
        self.assertEqual(set(faces), set(self.names))
        with pdf.open(self.target) as doc:
            self.assertEqual(len(doc.pages[0].Resources.Font), 1)
            catalog = doc.Root.PBFontFamilies.Faces
            self.assertEqual(len(catalog), 2)
            self.assertEqual(catalog[0].FontFile2.objgen,
                             doc.pages[0].Resources.Font.F.FontDescriptor.FontFile2.objgen)
        for rich in (False, True):
            self.edit(faces["Demo-Italic"]["alias"], rich)
            with pdf.open(self.edited) as doc:
                fonts = list(doc.pages[0].Resources.Font.items())
                chosen = [f for _, f in fonts if str(f.BaseFont) == "/Demo-Italic"]
                self.assertEqual(len(chosen), 1)
                self.assertEqual(chosen[0].DescendantFonts[0].FontDescriptor.FontFile2.read_bytes(), expected)
            with PdfDocument(self.edited) as doc:
                self.assertIn("A", doc[0].get_textpage().get_text_bounded())
            self.assertEqual(self.faces(self.edited), faces)
            self.edited.unlink()

    def test_required_list(self):
        with self.assertRaises(UserError):
            dispatch(self.job())
        self.add("Italic")
        job = self.job()
        for names in ([], self.names[:1], self.names+["Other"], self.names*2):
            with self.assertRaises(UserError):
                dispatch(dict(job, family_faces=names))
        self.assertFalse(self.target.exists())

    def test_unused_restricted(self):
        self.add("Italic", 2)
        job = self.job()
        with self.assertRaises(UserError):
            dispatch(job)
        def confirm(report, target):
            issues = [e for e in report["entries"] if e["status"] == "confirm"]
            self.assertEqual([e["name"] for e in issues], ["Demo-Italic"])
            self.assertTrue(issues[0]["unused"])
            return True
        dispatch(job, font_confirm=confirm)
        face = self.faces(self.target)["Demo-Italic"]
        self.assertIn("restricted", face["reasons"])
        with self.assertRaises(UserError):
            self.edit(face["alias"])
        self.assertFalse(self.edited.exists())

    def test_changed_and_invalid_catalog(self):
        file = self.add("Italic", 2)
        job = self.job()
        before = file.read_bytes()
        def change(report, target):
            file.write_bytes(fixtures.program(style="Italic", revision=2.0))
            return True
        with self.assertRaises(UserError):
            dispatch(job, font_confirm=change)
        self.assertFalse(self.target.exists())
        file.write_bytes(before)
        dispatch(job, font_confirm=lambda *_: True)
        with pdf.open(self.target) as doc:
            doc.Root.PBFontFamilies.Faces[1].Digest = "bad"
            doc.save(self.edited)
        with self.assertRaises(UserError):
            self.faces(self.edited)

    def test_explicit_reduction(self):
        self.add("Italic")
        dispatch(self.job())
        result = dispatch(dict(action="save_font_plan", input=str(self.target), font_scope="subset"))
        dispatch(dict(action="save_font_subset", input=str(self.target), output=str(self.edited),
                      font_plan_id=result["font_plan"]["plan_id"]))
        self.assertEqual(self.faces(self.edited), {})

    def test_partial_and_nameless(self):
        # Like a PDF producer which strips name and OS/2 and uses image tiles.
        with pdf.open(self.path) as doc:
            page = doc.pages[0]
            font = page.Resources.Font.F
            with TTFont(BytesIO(font.FontDescriptor.FontFile2.read_bytes())) as tt:
                del tt["name"]
                del tt["OS/2"]
                data = BytesIO()
                tt.save(data)
                font.FontDescriptor.FontFile2 = doc.make_stream(data.getvalue())
            tile = doc.make_stream(b"q Q")
            tile.Type = pdf.Name.Pattern
            tile.PatternType = 1
            tile.PaintType = tile.TilingType = 1
            tile.BBox = [0, 0, 1, 1]
            tile.XStep = tile.YStep = 1
            tile.Resources = pdf.Dictionary()
            page.Resources.Pattern = pdf.Dictionary(P=tile)
            other = pdf.Dictionary(font)
            other.BaseFont = pdf.Name("/ABCDEF+Absent")
            page.Resources.Font.G = doc.make_indirect(other)
            page.Contents = doc.make_stream(b"BT /F 12 Tf (A) Tj /G 12 Tf (A) Tj ET")
            doc.save(self.edited)
        self.add("Italic")
        for selection in ([], ["Demo"]):
            args = dict(input=str(self.edited), family_faces=self.names, font_selection=selection)
            plan = dispatch(dict(args, action="save_font_plan", font_scope="family"))["font_plan"]
            self.assertEqual(plan["status"], "confirm", plan)
            self.assertEqual([x["name"] for x in plan["skipped"]], ["Absent"])
            self.assertEqual(plan["skipped"][0]["reasons"], ["missing_face"])
            job = dict(args, action="save_font_family", output=str(self.target), font_plan_id=plan["plan_id"])
            dispatch(job, font_confirm=lambda *_: True)
            with pdf.open(self.target) as doc:
                self.assertEqual(str(doc.pages[0].Resources.Font.G.BaseFont), "/ABCDEF+Absent")
                self.assertEqual(len(doc.Root.PBFontFamilies.Faces), 2)
            self.target.unlink()
