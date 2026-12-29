import json
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

import pikepdf as pdf
from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen

from engine import dispatch, UserError
from save_font_inventory import inventory, restrictions, local_fonts


def face(flags=8):
    return dict(postscript="Demo-Bold", family="Demo", face="Bold", revision=1.0,
                version=4, flags=flags, glyphs=20, truetype=True)


def fixture(path):
    from io import BytesIO
    builder = FontBuilder(1000, isTTF=True)
    builder.setupGlyphOrder([".notdef", "A"])
    builder.setupCharacterMap({65: "A"})
    builder.setupGlyf({k: TTGlyphPen(None).glyph() for k in (".notdef", "A")})
    builder.setupHorizontalMetrics({k: (500, 0) for k in (".notdef", "A")})
    builder.setupHorizontalHeader(ascent=800, descent=-200)
    builder.setupNameTable(dict(familyName="Demo", styleName="Bold", psName="Demo-Bold"))
    builder.setupOS2(fsType=2)
    builder.setupPost()
    buf = BytesIO()
    builder.save(buf)
    D, N = pdf.Dictionary, pdf.Name
    with pdf.Pdf.new() as doc:
        page = doc.add_blank_page()
        font = doc.make_indirect(D(Type=N.Font, Subtype=N.TrueType, BaseFont=N("/ABCDEF+Demo-Bold"),
                                   FontDescriptor=D(FontFile2=doc.make_stream(buf.getvalue()))))
        unused = doc.make_indirect(D(Type=N.Font, Subtype=N.Type1, BaseFont=N.Helvetica))
        form = doc.make_stream(b"BT /F 12 Tf (A) Tj ET")
        form.Subtype = N.Form
        form.BBox = [0, 0, 20, 20]
        form.Resources = D(Font=D(F=font))
        page.Resources = D(Font=D(A=font, B=unused), XObject=D(X=form))
        page.Contents = doc.make_stream(b"BT /B 10 Tf ET /X Do")
        ap = doc.make_stream(b"BT /C 10 Tf [(Z)] TJ ET")
        ap.Subtype = N.Form
        ap.BBox = [0, 0, 20, 20]
        ap.Resources = D(Font=D(C=D(Type=N.Font, Subtype=N.Type1, BaseFont=N.Courier)))
        page.Annots = [D(Subtype=N.Stamp, Rect=[0, 0, 20, 20], AP=D(N=ap))]
        doc.save(path)


class SaveFonts(unittest.TestCase):
    def test_permissions(self):
        for version, flags, expected in [(4, 0, []), (4, 8, []), (4, 2, ["restricted"]),
                                         (4, 4, ["preview_print_only"]), (4, 12, ["unknown"]),
                                         (2, 12, []), (1, 0x308, []), (None, None, ["unknown"]),
                                         (4, 0x308, ["no_subsetting", "bitmap_only"])]:
            self.assertEqual(restrictions(version, flags, subset=True, editable=True), expected)
        self.assertEqual(restrictions(4, 0x104, subset=False, editable=False), [])

    def test_read_only(self):
        with TemporaryDirectory() as work:
            path = Path(work) / "fonts.pdf"
            fixture(path)
            before = path.read_bytes()
            with patch("save_font_inventory.local_fonts", return_value=[]):
                result = dispatch(dict(action="save_font_inventory", input=str(path)))["font_inventory"]
            json.dumps(result, allow_nan=False)
            self.assertEqual(result["warnings"], [])
            self.assertEqual(len(result["fonts"]), 3)
            rows = {r["name"]: r for r in result["fonts"]}
            self.assertFalse(rows["Helvetica"]["used"])
            self.assertTrue(rows["Courier"]["used"])
            row = rows["Demo-Bold"]
            self.assertTrue(row["used"] and row["subset_hint"])
            self.assertEqual(row["preserve"]["status"], "unchanged")
            self.assertEqual(row["subset"], dict(status="confirm", reasons=["restricted"]))
            self.assertEqual(row["full"]["status"], "unavailable")
            with self.assertRaises(UserError):
                dispatch(dict(action="save_font_inventory", input=str(path), output=str(path)))
            self.assertEqual(before, path.read_bytes())

    def test_faces(self):
        with TemporaryDirectory() as work:
            path = Path(work) / "fonts.pdf"
            fixture(path)
            with pdf.open(path) as doc:
                def check(catalog):
                    report = inventory(doc, catalog=catalog)
                    item = next(r for r in report["fonts"] if r["name"] == "Demo-Bold")
                    return item, report["families"]["Demo"]
                row, family = check([face(2), dict(face(), postscript="Demo-Italic", face="Italic")])
                self.assertEqual(len(family), 2)
                self.assertEqual(row["full"]["status"], "confirm")
                self.assertEqual(check([face()])[0]["full"]["status"], "candidate")
                self.assertIsNone(check([dict(face(), revision=2.0)])[0]["local"])
                self.assertTrue(check([face(), face()])[0]["ambiguous"])

    def test_windows_catalog(self):
        import os
        if os.name == "nt":
            self.assertTrue(any(f["postscript"] and f["truetype"] for f in local_fonts(set())))
