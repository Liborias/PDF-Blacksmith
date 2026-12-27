"""Small original TrueType fixtures for PDF subset completion."""
from io import BytesIO
import unittest

from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont

from embedded_fonts import complete_subset


def fixture(full=False, rights=0):
    fb = FontBuilder(1000, isTTF=True)
    names = [".notdef", "space", "A", "B"] + (["question"] if full else [])
    fb.setupGlyphOrder(names)
    fb.setupCharacterMap(dict(zip((32, 65, 66, 63), names[1:])))
    outlines = {}
    for name in names:
        pen = TTGlyphPen(None)
        if name != "space":
            pen.moveTo((0, 0))
            pen.lineTo((300, 600))
            pen.lineTo((300, 0))
            pen.closePath()
        outlines[name] = pen.glyph()
    fb.setupGlyf(outlines)
    fb.setupHorizontalMetrics({n: (600 if full else 438, 0) for n in names})
    fb.setupHorizontalHeader(ascent=800, descent=-200)
    fb.setupNameTable(dict(familyName="Catalog Test", styleName="Bold", psName="CatalogTest-Bold"))
    fb.setupOS2(fsType=rights)
    fb.setupPost()
    buf = BytesIO()
    fb.save(buf)
    return buf.getvalue()


class SubsetCompletion(unittest.TestCase):
    def test_compressed_question(self):
        font = TTFont(BytesIO(fixture()))
        cmap = dict(font.getBestCmap())
        def load(family, bold, italic):
            self.assertEqual((family, bold, italic), ("Catalog Test", True, False))
            return fixture(True)
        complete_subset(font, cmap, "CatalogTest-Bold", "Catalog Test-Bold", True, False, {63, 65}, load)
        self.assertEqual(cmap[65], "A")
        self.assertEqual(font["hmtx"][cmap[63]], (438, 0))
        FontBuilder(font=font).setupCharacterMap(cmap)
        out = BytesIO()
        font.save(out)
        saved = TTFont(BytesIO(out.getvalue()))
        self.assertEqual(saved["glyf"][saved.getBestCmap()[63]].xMax, 219)

    def test_mismatch_and_restricted_embedding(self):
        for name, rights in [("Other-Bold", 0), ("CatalogTest-Bold", 2), ("CatalogTest-Bold", 256)]:
            font = TTFont(BytesIO(fixture()))
            cmap = dict(font.getBestCmap())
            complete_subset(font, cmap, name, "Catalog Test", True, False, {63},
                            lambda *_: fixture(True, rights))
            self.assertNotIn(63, cmap)
