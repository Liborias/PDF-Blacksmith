import os
from io import BytesIO
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import TestCase
from unittest.mock import patch

from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont
import pikepdf as pdf

from engine import dispatch, UserError
from save_font_inventory import metadata


def program(style="Bold", revision=1.0, flags=8, width=500, shape=320, missing=False):
    b = FontBuilder(1000, isTTF=True)
    b.font["head"].fontRevision = revision
    b.setupGlyphOrder([".notdef", "A", "B"])
    b.setupCharacterMap({66: "B"} if missing else {65: "A", 66: "B"})
    pen = TTGlyphPen(None)
    pen.moveTo((0, 0))
    pen.lineTo((shape, 0))
    pen.lineTo((100, 550))
    pen.closePath()
    b.setupGlyf({".notdef": TTGlyphPen(None).glyph(), "A": pen.glyph(), "B": TTGlyphPen(None).glyph()})
    b.setupHorizontalMetrics({k: (width, 0) for k in (".notdef", "A", "B")})
    b.setupHorizontalHeader(ascent=800, descent=-200)
    b.setupNameTable(dict(familyName="Demo", styleName=style, psName="Demo-"+style))
    b.setupOS2(fsType=flags)
    b.setupPost()
    buf = BytesIO()
    b.save(buf)
    return buf.getvalue()


class SaveFontPlan(TestCase):
    def setUp(self):
        folder = TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.path = Path(folder.name)/"sample.pdf"
        self.catalog = []
        mock = patch("save_font_plan.local_fonts", return_value=self.catalog)
        mock.start()
        self.addCleanup(mock.stop)
        self.fixture()

    def test_external_change_preserves_draft_and_allows_copy(self):
        from shutil import copyfile
        draft = self.path.with_name("draft.pdf")
        draft.write_bytes(self.path.read_bytes())
        expected = draft.read_bytes()
        with pdf.Pdf.new() as other:
            other.add_blank_page()
            other.save(self.path)
        external = self.path.read_bytes()
        self.assertNotEqual(len(expected), len(external))
        for during in (False, True):
            with self.subTest(during=during):
                self.path.write_bytes(expected)
                state = self.path.stat()
                request = dict(action="save_document", input=str(draft), output=str(self.path),
                               replace_document=str(self.path), replace_source=True, overwrite=True,
                               source_size=state.st_size, source_mtime_ns=state.st_mtime_ns)

                def concurrent_write(src, pending):
                    copyfile(src, pending)
                    self.path.write_bytes(external)

                if not during:
                    self.path.write_bytes(external)
                with patch("engine.shutil.copyfile", side_effect=concurrent_write) as writer:
                    with self.assertRaisesRegex(UserError, "Původní PDF se mezitím změnilo"):
                        dispatch(request)
                    self.assertEqual(writer.call_count, int(during))
                self.assertEqual(draft.read_bytes(), expected)
                copy = self.path.with_name(f"recovered-{during}.pdf")
                dispatch(dict(action="save_document", input=str(draft), output=str(copy)))
                self.assertEqual(copy.read_bytes(), expected)
                self.assertEqual(self.path.read_bytes(), external)

    def fixture(self, flags=8, width=500, cid=False, target="0041"):
        D, N = pdf.Dictionary, pdf.Name
        with pdf.Pdf.new() as doc:
            page = doc.add_blank_page()
            desc = D(FontFile2=doc.make_stream(program(flags=flags)))
            base = N("/ABCDEF+Demo-Bold")
            font = D(Type=N.Font, BaseFont=base)
            if cid:
                font.Subtype = N.Type0
                font.Encoding = N("/Identity-H")
                child = D(Subtype=N.CIDFontType2, BaseFont=base, FontDescriptor=desc, DW=width,
                          CIDToGIDMap=doc.make_stream(b"\0\0\0\0\0\1"))
                font.DescendantFonts = [child]
                font.ToUnicode = doc.make_stream(f"1 beginbfchar\n<0002> <{target}>\nendbfchar".encode())
                text = b"<0002> Tj"
            else:
                font.Subtype = N.TrueType
                font.Encoding = N.WinAnsiEncoding
                font.FontDescriptor = desc
                font.FirstChar = 65
                font.Widths = [width]
                text = b"[(A) -12 (A)] TJ"
            page.Resources = D(Font=D(F=doc.make_indirect(font)))
            page.Contents = doc.make_stream(b"BT /F 12 Tf "+text+b" ET")
            doc.save(self.path)

    if os.environ.get("BLACKSMITH_TEST_GS") and os.name == "nt":
        def test_ocr_index_ghostscript(self):
            from PIL import Image, ImageDraw, ImageFont

            models = real_ocr_models()
            font = ImageFont.truetype("arial.ttf", 120)
            # Each page repeats its own native word as pixels at a different
            # position. Only the image occurrence should survive deduplication.
            samples = [("MARKET", 360), ("GARDEN", 180)]
            with pdf.Pdf.new() as doc:
                for word, bottom in samples:
                    page = doc.add_blank_page(page_size=(612, 792))
                    bitmap = Image.new("L", (1200, 240), 255)
                    ImageDraw.Draw(bitmap).text((600, 120), word, fill=0, font=font, anchor="mm")
                    image = doc.make_stream(bitmap.tobytes(), Type=pdf.Name.XObject,
                                            Subtype=pdf.Name.Image, Width=1200, Height=240,
                                            ColorSpace=pdf.Name.DeviceGray, BitsPerComponent=8)
                    native = pdf.Dictionary(Type=pdf.Name.Font, Subtype=pdf.Name.Type1,
                                            BaseFont=pdf.Name.Helvetica)
                    page.Resources = pdf.Dictionary(Font=pdf.Dictionary(F=native),
                                                    XObject=pdf.Dictionary(Im=image))
                    page.Contents = doc.make_stream((
                        f"BT /F 30 Tf 240 650 Td ({word}) Tj ET\n"
                        f"q 300 0 0 60 156 {bottom} cm /Im Do Q\n").encode("ascii"))
                doc.save(self.path)
            before = self.path.read_bytes()
            for number, (word, bottom) in enumerate(samples, 1):
                with self.subTest(page=number):
                    result = dispatch(dict(action="ocr_index", input=str(self.path),
                                           view=dict(page=number), ocr_language="eng",
                                           ghostscript=os.environ["BLACKSMITH_TEST_GS"],
                                           ocr_models=str(models)))["ocr_page"]
                    self.assertEqual(result["number"], number)
                    self.assertEqual(result["rotation"], 0)
                    self.assertEqual(result["boxes"]["crop"], [0, 0, 612, 792])
                    self.assertEqual([hit["text"].upper() for hit in result["hits"]], [word])
                    (rect,) = result["hits"][0]["rects"]
                    left, low, right, high = rect
                    self.assertTrue(156 <= left < 306 < right <= 456, rect)
                    self.assertTrue(bottom <= low < bottom+30 < high <= bottom+60, rect)
                    self.assertEqual(self.path.read_bytes(), before)

        def test_ocr_outlines_ghostscript(self):
            from fontTools.pens.basePen import BasePen

            commands = []

            class Outline(BasePen):
                def _moveTo(self, pt):
                    commands.append("%g %g m" % pt)

                def _lineTo(self, pt):
                    commands.append("%g %g l" % pt)

                def _curveToOne(self, a, b, c):
                    commands.append("%g %g %g %g %g %g c" % (a+b+c))

                def _closePath(self):
                    commands.append("h")

            with TTFont(Path(os.environ["WINDIR"]) / "Fonts" / "arial.ttf") as font:
                scale = 36 / font["head"].unitsPerEm
                glyphs = font.getGlyphSet()
                commands.append(f"q {scale:.8f} 0 0 {scale:.8f} 150 400 cm")
                for char in "MARKET":
                    glyph = glyphs[font.getBestCmap()[ord(char)]]
                    glyph.draw(Outline(glyphs))
                    commands.append(f"f 1 0 0 1 {glyph.width} 0 cm")
                commands.append("Q 140 390 200 1 re f")
            with pdf.Pdf.new() as doc:
                page = doc.add_blank_page()
                page.Contents = doc.make_stream("\n".join(commands).encode("ascii"))
                doc.save(self.path)
            before = self.path.read_bytes()
            result = dispatch(dict(action="ocr_index", input=str(self.path),
                                   view=dict(page=1), ocr_language="eng",
                                   ghostscript=os.environ["BLACKSMITH_TEST_GS"],
                                   ocr_models=str(real_ocr_models())))["ocr_page"]
            word, = result["hits"]
            self.assertEqual(word["text"].upper(), "MARKET")
            self.assertEqual(word["vector_state"], "likely")
            self.assertEqual(len(set(word["vector_ids"])), 6)
            self.assertTrue(all(399 <= box[1] < box[3] < 430 for box in word["vector_rects"]))
            self.assertEqual(before, self.path.read_bytes())

    def test_ocr_crop_rotation_and_clipping(self):
        from base64 import b64decode

        with pdf.Pdf.new() as doc:
            for angle in (0, 90, 180, 270):
                page = doc.add_blank_page(page_size=(220, 160))
                page.CropBox = [10, 20, 200, 150]
                page.Rotate = angle
                page.Contents = doc.make_stream(
                    b"1 0 0 rg 50 60 10 10 re f 0 1 0 rg 50 50 10 10 re f "
                    b"0 0 1 rg 60 50 10 10 re f 0 0 0 rg 60 60 10 10 re f")
            doc.save(self.path)
        before = self.path.read_bytes()

        def crop(number, rect):
            return dispatch(dict(action="ocr_crop", input=str(self.path), view=dict(page=number),
                                 ocr_crop=rect))["ocr_crop"]

        for i, bgr in enumerate(((0, 0, 255), (0, 255, 0), (255, 0, 0), (0, 0, 0))):
            result = crop(i+1, [50, 50, 70, 70])
            self.assertEqual(result["rotation"], i*90)
            for value, expected in zip(result["rect"], [44, 44, 76, 76]):
                self.assertAlmostEqual(value, expected, delta=0.06)
            w, h = result["width"], result["height"]
            self.assertTrue(1 <= w <= 1200 and 1 <= h <= 600)
            pixels = b64decode(result["pixels"], validate=True)
            self.assertEqual(len(pixels), 4*w*h)
            offset = 4*((h//4)*w+w//4)
            self.assertEqual(pixels[offset:offset+4], bytes((*bgr, 255)))
            self.assertEqual(pixels[:4], bytes([255]*4))
        edge = crop(1, [10, 20, 100, 25])
        self.assertAlmostEqual(edge["rect"][0], 10, places=3)
        self.assertAlmostEqual(edge["rect"][1], 20, places=3)
        self.assertTrue(1196 <= edge["width"] <= 1200)
        for rect in ([1, 1, 5, 5], [40, 50, 30, 60], [], None):
            with self.assertRaises(UserError):
                crop(1, rect)
        self.assertEqual(before, self.path.read_bytes())

    def test_ocr_verify_pixels(self):
        with pdf.Pdf.new() as doc:
            page = doc.add_blank_page(page_size=(200, 150))
            page.CropBox = [5, 5, 195, 145]
            page.Contents = doc.make_stream(
                b"10 20 m 14 20 l 12 30 l h f 16 20 4 10 re f "
                b"30 20 m 34 20 l 32 30 l h f 36 20 4 10 re f "
                b"50 20 4 10 re f 52 20 4 10 re f "
                b"1 g 70 20 4 10 re f")
            doc.save(self.path)
        before = self.path.read_bytes()

        def verify(**kwargs):
            payload = dict(rect=[10, 20, 20, 30], ids=["0", "1"],
                           rects=[[10, 20, 14, 30], [16, 20, 20, 30]], text="AB", manual=False)
            payload.update(kwargs)
            return dispatch(dict(action="ocr_verify", input=str(self.path), view=dict(page=1),
                                 ocr_verify=payload))["ocr_check"]

        result = verify()
        self.assertTrue(result["ok"], result)
        self.assertGreater(len(result["changes"]), 2)
        self.assertIn([16, 20, 20, 30], result["changes"])
        self.assertTrue(all(10 <= a < c <= 20 and 20 <= b < d <= 30
                            for a, b, c, d in result["changes"]))
        subset = dict(ids=["1"], rects=[[16, 20, 20, 30]])
        self.assertFalse(verify(**subset)["ok"])
        self.assertEqual(verify(**subset, manual=True)["changes"], [[16, 20, 20, 30]])
        for options in (dict(ids=["2", "3"]), dict(ids=["0/0", "1"]),
                        dict(rects=[[10, 21, 14, 30], [16, 20, 20, 30]]),
                        dict(rect=[11, 20, 20, 30]), dict(ids=["1", "1"]),
                        dict(rect=[50, 20, 56, 30], ids=["4"], rects=[[50, 20, 54, 30]]),
                        dict(rect=[70, 20, 74, 30], ids=["6"], rects=[[70, 20, 74, 30]])):
            with self.subTest(options=options):
                blocked = verify(manual=True, **options)
                self.assertFalse(blocked["ok"], blocked)
                self.assertTrue(blocked["message"])
                self.assertEqual(blocked["changes"], [])
        self.assertEqual(before, self.path.read_bytes())

    def test_ocr_vector_candidates(self):
        from contextlib import closing
        import pypdfium2 as pdfium
        from ocr import vector_candidates

        with pdf.Pdf.new() as doc:
            page = doc.add_blank_page()
            shapes = b"0 0 m 4 0 l 2 10 l h f 6 0 m 10 0 l 8 10 l h f "
            form = doc.make_stream(shapes, Type=pdf.Name.XObject, Subtype=pdf.Name.Form,
                                   BBox=[0, 0, 10, 10], Resources=pdf.Dictionary())
            page.Resources = pdf.Dictionary(XObject=pdf.Dictionary(Fm=form))
            page.Contents = doc.make_stream(
                b"0 0 300 300 re f 0 23 200 1 re f 10 20 m 190 20 l S "
                b"q 1 0 0 1 10 20 cm " + shapes + b"Q "
                b"q 1 0 0 1 30 20 cm /Fm Do Q q 1 0 0 1 50 20 cm /Fm Do Q "
                b"70 20 6 10 re f 74 20 6 10 re f "
                b"90 20 10 10 re f")
            doc.save(self.path)
        before = self.path.read_bytes()
        hits = [{"text": "AB", "rects": [[x, 20, x+10, 30]]} for x in (10, 30, 50, 70, 90, 94, 120)]
        with pdfium.PdfDocument(before) as document, closing(document[0]) as page:
            vector_candidates(page, hits)
        self.assertEqual(hits[0]["vector_state"], "likely")
        self.assertEqual(hits[0]["vector_rects"], [[10, 20, 14, 30], [16, 20, 20, 30]])
        for hit in hits[1:6]:
            self.assertEqual(hit["vector_state"], "review")
        self.assertEqual(hits[1]["vector_rects"][0], [30, 20, 34, 30])
        self.assertNotEqual(hits[1]["vector_ids"], hits[2]["vector_ids"])
        self.assertEqual(hits[4]["vector_ids"], hits[5]["vector_ids"])
        self.assertNotIn("vector_state", hits[6])
        self.assertEqual(before, self.path.read_bytes())

    def test_ocr_index_rotated_crop_and_empty(self):
        from ocr import invisible_words, placement

        with pdf.Pdf.new() as doc:
            original = doc.add_blank_page()
            original.CropBox = [10, 20, 310, 420]
            original.Rotate = 90
            layer = doc.add_blank_page(page_size=(400, 300))
            font = pdf.Dictionary(BaseFont=pdf.Name.GlyphLessFont,
                                  DescendantFonts=[pdf.Dictionary(DW=500)])
            layer.Resources = pdf.Dictionary(Font=pdf.Dictionary(F=font))
            layer.Contents = doc.make_stream(b"BT /F 10 Tf 1 0 0 1 5 10 Tm [<0041>] TJ ET")
            matrix = placement(original, layer)
            hits = []
            self.assertEqual(invisible_words(layer, matrix, [], index=hits), ([], 1))
            self.assertEqual(hits, [{"text": "A", "rects": [[290, 25, 300, 30]]}])
            existing = hits[0]["rects"]
            hits = []
            self.assertEqual(invisible_words(layer, matrix, existing, index=hits), ([], 0))
            self.assertEqual(hits, [])

    def test_ocr_index_read_only(self):
        with pdf.Pdf.open(self.path, allow_overwriting_input=True) as doc:
            page = doc.pages[0]
            page.Contents = doc.make_stream(b"BT /F 12 Tf 40 700 Td (AAA) Tj ET")
            doc.add_blank_page()
            doc.pages.reverse()
            doc.save(self.path)
        before = self.path.read_bytes()
        models = self.path.parent
        (models / "ces.traineddata").touch()
        request = dict(action="ocr_index", input=str(self.path), view=dict(page=2),
                       ocr_models=str(models), ocr_language="ces")

        def simulate(exe, folder, args, **kwargs):
            self.assertIn("-sPageList=2", args)
            self.assertIn("-sOCRLanguage=ces", args)
            with pdf.Pdf.new() as layer:
                page = layer.add_blank_page()
                font = pdf.Dictionary(BaseFont=pdf.Name.GlyphLessFont,
                                      DescendantFonts=[pdf.Dictionary(DW=500)])
                page.Resources = pdf.Dictionary(Font=pdf.Dictionary(F=font))
                page.Contents = layer.make_stream(
                    b"BT /F 12 Tf 100 Tz 1 0 0 1 40 700 Tm [<004100410041>] TJ "
                    b"1 0 0 1 100 650 Tm [<006B016F0148>] TJ ET")
                layer.save(folder / "layer.pdf")

        with patch("engine.ghostscript_path", return_value="gs"), \
                patch("engine.run_ghostscript", side_effect=simulate), \
                patch("ocr.append_text", side_effect=AssertionError):
            result = dispatch(request)["ocr_page"]
        self.assertEqual(result["number"], 2)
        self.assertEqual(result["rotation"], 0)
        self.assertEqual(result["boxes"]["crop"], [0, 0, 612, 792])
        self.assertEqual(result["hits"], [{"text": "kůň", "rects": [[100, 650, 118, 662]]}])
        self.assertEqual(before, self.path.read_bytes())
        for number in (0, True, 3):
            with self.assertRaises(UserError):
                dispatch(dict(request, view=dict(page=number)))

    def add(self, **kw):
        file = self.path.with_name(f"local-{len(self.catalog)}.ttf")
        file.write_bytes(program(**kw))
        with TTFont(file) as tt:
            self.catalog.append((metadata(tt), file, -1))

    def check(self, scope="full", **kw):
        return dispatch(dict(action="save_font_plan", input=str(self.path), font_scope=scope, **kw))["font_plan"]

    def test_physical_choice_and_changed_file(self):
        from save_font_plan import Blocked
        self.add()
        self.add(flags=2)
        self.add(shape=640)
        result = dispatch(dict(action="save_font_inventory", input=str(self.path)))["font_inventory"]
        options = result["candidates"]["Demo-Bold"]
        self.assertEqual(len(options), 2)
        self.assertNotIn(str(self.path.parent), str(options))
        args = dict(font_modes={"Demo-Bold":"full"})
        def selected(i):
            return self.check(font_picks={"Demo-Bold":options[i]["key"]}, **args)
        self.assertEqual(selected(0)["status"], "ready")
        self.assertEqual(selected(1)["status"], "confirm")
        self.assertNotEqual(selected(0)["plan_id"], selected(1)["plan_id"])
        self.catalog[0][1].write_bytes(program(shape=510))
        with self.assertRaises((Blocked, UserError)):
            selected(0)

    def test_metric_priority_and_strict_height(self):
        self.add(width=600)
        self.add()
        meta, path, index = self.catalog[1]
        with TTFont(path) as tt:
            tt["glyf"]["A"].coordinates[2] = (100, 660)
            output = BytesIO()
            tt.save(output)
        path.write_bytes(output.getvalue())
        req = dict(action="font_replacement_check", input=str(self.path), swap_source="Demo-Bold")
        def ranked(priority):
            return dispatch(dict(req, swap_priority=priority))["swap"]["targets"]
        self.assertEqual(ranked("width")[0]["file"], "local-1.ttf")
        self.assertEqual(ranked("height")[0]["file"], "local-0.ttf")
        for i, face in enumerate(ranked("exact")):
            report = dispatch(dict(req, swap_priority="exact", swap_target=face["key"]))["swap"]
            self.assertEqual(report["ready"], i == 0)
            self.assertEqual(report["height_mismatch"], i == 1)

    def test_adjusted_height_and_size(self):
        self.add(style="Regular")
        _, path, _ = self.catalog[0]
        with TTFont(path) as tt:
            tt["glyf"]["A"].coordinates[2] = (100, 660)
            output = BytesIO()
            tt.save(output)
        path.write_bytes(output.getvalue())
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            doc.pages[0].Contents = doc.make_stream(b"BT /F 12 Tf 40 700 Td (AA) Tj /F 18 Tf 0 -36 Td (AA) Tj ET")
            doc.save(self.path)
        req = dict(input=str(self.path), action="font_replacement_check",
                   swap_order=[1], swap_priority="width", swap_source="Demo-Bold")
        face = dispatch(req)["swap"]["targets"][0]
        self.assertAlmostEqual(face["heightRatio"], 550/660)
        self.assertLess(face["heightScore"], face["score"])
        req["swap_target"] = face["key"]
        plan = dispatch(req)["swap"]["plan_id"]

        def sizes(path):
            with pdf.open(path) as doc:
                return [float(op.operands[1]) for op in pdf.parse_content_stream(doc.pages[0])
                        if str(op.operator) == "Tf"]

        for i, (adjust, expected) in enumerate([(dict(matchHeight=True, fit=True), [10, 15]),
                                                (dict(matchHeight=True, sizeDelta=.3, auto=True, tracking=.1, fit=True, widthDelta=2), [10.3,15.3]),
                                                (dict(sizeDelta=.1, tracking=.1), [12.1, 18.1]),
                                                (dict(sizeDelta=-.1, auto=True, fit=True), [11.9, 17.9])]):
            out = self.path.with_name(f"changed{i}.pdf")
            result = dispatch(dict(req, action="text_edit", page_local=True, output=str(out),
                                   swap_plan_id=plan, adjust=adjust))
            self.assertEqual(sizes(out), expected)
            restored = self.path.with_name(f"restored{i}.pdf")
            dispatch(dict(input=str(out), action="font_restore", page_local=True,
                          restore=result["backup"], output=str(restored)))
            self.assertEqual(sizes(restored), [12, 18])

    def test_batch_ligature_advance_and_origin_rounding(self):
        from collections import Counter
        from text_block import _recover_advances, _same_live_glyphs
        from text_edit import text_tree
        self.fixture(cid=True,target="00660069")
        with pdf.open(self.path) as doc:
            _, sources=text_tree(doc.pages[0])
            run=dict(advances=[],glyphs=[dict(text="f"),dict(text="i")])
            _recover_advances(run,next(iter(sources.values())))
            self.assertEqual(run["glyph_indices"],[0,0])
            self.assertEqual(run["advances"],[500])
        old=Counter({("7",461.43,723.59):2})
        new=Counter({("7",461.42,723.59):1,("7",461.43,723.59):1})
        self.assertTrue(_same_live_glyphs(old,new))
        self.assertFalse(_same_live_glyphs(old,Counter({("7",461.42,723.59):1})))
        self.assertFalse(_same_live_glyphs(old,Counter({("7",461.41,723.59):2})))
        self.assertFalse(_same_live_glyphs(old,Counter({("8",461.43,723.59):2})))

    def test_batch_layout_guard(self):
        # The fixture has a 6 pt advance. Neighbours in the same TJ,
        # in another text object and on a rotated baseline must all count.
        for i, (content, blocked) in enumerate((
            (b"BT /F 12 Tf 72 720 Td (AA) Tj ET BT /F 12 Tf 87 720 Td (A) Tj ET", True),
            (b"BT /F 12 Tf 72 720 Td (AA) Tj ET BT /F 12 Tf 125 720 Td (A) Tj ET", False),
            (b"BT /F 12 Tf 0 1 -1 0 72 600 Tm (AA) Tj 0 1 -1 0 72 615 Tm (A) Tj ET", True),
            (b"BT /F 12 Tf 72 720 Td (AA) Tj ET BT /F 12 Tf 87 690 Td (A) Tj ET", False),
            (b"BT /F 12 Tf 72 720 Td (AA A) Tj ET", True),
        )):
            with pdf.open(self.path, allow_overwriting_input=True) as doc:
                page=doc.pages[0]
                font=page.Resources.Font.F
                font.FirstChar=32
                font.Widths=[400]+[500]*33
                page.Contents=doc.make_stream(content)
                doc.save(self.path)
            out=self.path.with_name(f"spacing{i}.pdf")
            original=self.path.read_bytes()
            req=dict(input=str(self.path),page_local=True,view=dict(page=1),
                     action="text_batch",output=str(out),terms=[dict(word="AA",value="AAAA",count=1)])
            with self.subTest(case=i):
                if blocked:
                    with self.assertRaisesRegex(UserError,"Strana 1.*AAAA.*překrývá"):
                        dispatch(req)
                    self.assertFalse(out.exists())
                else:
                    self.assertEqual(dispatch(req)["changed_pages"],[1])
                self.assertEqual(self.path.read_bytes(),original)

    def test_batch_collision_location(self):
        # The second occurrence on the second physical page is the first
        # collision in the user's reordered view. Return its original extent.
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            page = doc.pages[0]
            page.Contents = doc.make_stream(b"BT /F 12 Tf 72 720 Td (AA) Tj ET")
            doc.pages.append(page)
            second = doc.pages[1]
            second.Rotate = 90
            second.Contents = doc.make_stream(
                b"BT /F 12 Tf 72 720 Td (AA) Tj ET BT /F 12 Tf 200 400 Td (AA) Tj "
                b"15 0 Td (A) Tj ET")
            doc.save(self.path)
        out = self.path.with_name("collision.pdf")
        req = dict(input=str(self.path),page_local=True,view=dict(page=1),term_order=[2,1],
                   action="text_batch",output=str(out),terms=[dict(word="AA",value="AAAA",count=3)])
        with self.assertRaises(UserError) as error:
            dispatch(req)
        hit = error.exception.collision
        self.assertEqual((hit["word"],hit["value"]),("AA","AAAA"))
        self.assertEqual((hit["position"],hit["source"],hit["rotation"]),(1,2,90))
        self.assertAlmostEqual(hit["bounds"][0],200,places=2)
        self.assertAlmostEqual(hit["bounds"][1],400,places=2)
        self.assertLess(hit["bounds"][2],215)
        self.assertFalse(out.exists())

    def test_exact_term_navigation(self):
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            page = doc.pages[0]
            page.Contents = doc.make_stream(b"BT /F 12 Tf 72 720 Td (AAA AA AA-A AA) Tj ET")
            doc.pages.append(page)
            doc.pages[1].Rotate = 90
            doc.save(self.path)
        original = self.path.read_bytes()
        req = dict(input=str(self.path), page_local=True, action="text_terms", term_order=[2,1])
        pages = dispatch(dict(req, term_word="AA"))["term_pages"]
        self.assertEqual([(p["position"], p["number"], p["rotation"], len(p["hits"])) for p in pages],
                         [(1, 2, 90, 2), (2, 1, 0, 2)])
        for page in pages:
            first, second = [h["rects"][0] for h in page["hits"]]
            self.assertLess(first[2], second[0])
        self.assertEqual(dispatch(dict(req, term_word="aa"))["term_pages"], [])
        self.assertEqual(original, self.path.read_bytes())

    def test_batch_terms_live_text(self):
        import pypdfium2 as pdfium
        from contextlib import closing
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            page = doc.pages[0]
            page.Contents = doc.make_stream(b"BT /F 12 Tf 72 720 Td (AAA) Tj 0 -36 Td (AA) Tj ET")
            doc.pages.append(page)
            doc.save(self.path)
        original = self.path.read_bytes()
        req = dict(input=str(self.path), page_local=True, view=dict(page=1))
        terms = dispatch(dict(req, action="text_terms", term_query="a"))["terms"]
        self.assertEqual(terms, [dict(word="AA", count=2), dict(word="AAA", count=2)])
        out = self.path.with_name("batch.pdf")
        batch = dict(req, action="text_batch", output=str(out), terms=[
            dict(terms[0],value="A"),dict(terms[1],black=True)])
        result = dispatch(batch)
        self.assertEqual(result["changed_pages"], [1,2])
        with closing(pdfium.PdfDocument(out)) as doc:
            for n in range(2):
                with closing(doc[n]) as page, closing(page.get_textpage()) as text:
                    self.assertEqual(text.get_text_bounded().strip(),"A")
        self.assertEqual(original,self.path.read_bytes())
        out.unlink()
        batch["terms"][0]["count"]=1
        with self.assertRaises(UserError):
            dispatch(batch)
        self.assertFalse(out.exists())

    def test_adjusted_font_session_restore(self):
        self.add(style="Regular",width=560)
        req = dict(input=str(self.path), action="font_replacement_check",
                   swap_order=[1],swap_priority="width",swap_source="Demo-Bold")
        target = dispatch(req)["swap"]["targets"][0]
        self.assertTrue(0 < target["score"] <= 100)
        self.assertIn(target["category"],range(1,8))
        req["swap_target"]=target["key"]
        plan=dispatch(req)["swap"]["plan_id"]
        for i in range(3):
            out=self.path.with_name(f"font{i}.pdf")
            result=dispatch(dict(req,action="text_edit",page_local=True,output=str(out),
                                 swap_plan_id=plan,adjust=dict(auto=i==0,tracking=5,fit=i==1)))
            with pdf.open(out) as doc:
                page=doc.pages[0]
                self.assertEqual(float(page.Resources.Font.F.Widths[0]),505 if i==0 else 565)
                self.assertEqual(b"Tz" in page.Contents.read_bytes(),i==1)
            restored=self.path.with_name(f"original{i}.pdf")
            dispatch(dict(input=str(out),action="font_restore",page_local=True,
                          restore=result["backup"],output=str(restored)))
            with pdf.open(restored) as doc:
                page=doc.pages[0]
                self.assertEqual(str(page.Resources.Font.F.BaseFont),"/ABCDEF+Demo-Bold")
                self.assertEqual(float(page.Resources.Font.F.Widths[0]),500)
                self.assertNotIn(b"Tz",page.Contents.read_bytes())

    def test_column_origins_survive_width_change(self):
        from save_font_subset import _scale_runs
        widths={"/F":(1,{65:500,32:250,9:500},{65:700,32:320,9:670})}
        for show in (b"(A  A) Tj", b"(A\\011A) Tj", b"[(A) -500 (A)] TJ"):
            with pdf.Pdf.new() as doc:
                page=doc.add_blank_page()
                page.Contents=doc.make_stream(b"BT /F 10 Tf "+show+b" ET")
                original=pdf.unparse_content_stream(pdf.parse_content_stream(page))
                layout=_scale_runs(doc,page,widths,fit=False,stretch=1.1,spaces={"/F":{32:1,9:2}})
                items=next(args[0] for args,op in pdf.parse_content_stream(page) if str(op)=="TJ")
                advance=sum(sum(widths["/F"][2][k] for k in bytes(item)) if isinstance(item,pdf.String)
                            else -float(item) for item in list(items)[:-1])
                self.assertAlmostEqual(advance*1.1,1000,places=5)
                _scale_runs(doc,page,widths,restore=True,fit=False,stretch=1.1,layout=layout)
                self.assertEqual(original,page.Contents.read_bytes())

    def test_long_replaced_run_editable(self):
        from text_edit import describe_text
        for cid in (False,True):
            self.fixture(cid=cid)
            self.catalog.clear()
            self.add(style="Regular")
            with pdf.open(self.path,allow_overwriting_input=True) as doc:
                show=b"<"+b"0002"*32+b">" if cid else b"("+b"A"*32+b")"
                doc.pages[0].Contents=doc.make_stream(b"BT /F 20 Tf 40 700 Td "+show+b" Tj ET")
                doc.save(self.path)
            req=dict(input=str(self.path), action="font_replacement_check",
                     swap_order=[1],swap_priority="width",swap_source="Demo-Bold")
            req["swap_target"]=dispatch(req)["swap"]["targets"][0]["key"]
            out=self.path.with_name("long%d.pdf"%cid)
            dispatch(dict(req,action="text_edit",page_local=True,output=str(out),
                          swap_plan_id=dispatch(req)["swap"]["plan_id"],adjust=dict(tracking=.8)))
            with pdf.open(out) as doc:
                obj=describe_text(doc.pages[0])["objects"][0]
                self.assertEqual(obj["text"],"A"*32)
                self.assertTrue(obj["editable"] and obj["block_token"])

    def test_same_page_native_paths_and_scan(self):
        from text_edit import describe_text
        with pdf.open(self.path,allow_overwriting_input=True) as doc:
            p=doc.pages[0]
            samples=bytearray([255])*30000
            samples[125*200+20:125*200+27]=bytes([40])*7
            p.Resources.XObject=pdf.Dictionary(Im=doc.make_stream(bytes(samples), Type=pdf.Name.XObject,Subtype=pdf.Name.Image,
                Width=200,Height=150,ColorSpace=pdf.Name.DeviceGray,BitsPerComponent=8))
            p.Contents=doc.make_stream(b"BT /F 12 Tf 72 720 Td (AAA) Tj ET "
                b"10 20 m 14 20 l 12 30 l h f 16 20 4 10 re f 30 20 4 10 re f "
                b"q 200 0 0 150 100 0 cm /Im Do Q")
            doc.save(self.path)
        before=self.path.read_bytes()
        output=self.path.with_name("mixed.pdf")
        req=dict(input=str(self.path),action="text_batch",page_local=True,view=dict(page=1),output=str(output),term_order=[1])
        native=dict(word="AAA",count=1,value="AA",source=1,rects=[[72,718,90,732]])
        vector=dict(source=1,rect=[10,20,20,30],ids=["1","2"],rects=[[10,20,14,30],[16,20,20,30]],text="AB",value="AA")
        scan=dict(source=1,rect=[110,20,140,30],draft=[110,20,140,30],text="AB",value="AA")
        fonts=self.path.parent/"text-fonts"
        fonts.mkdir()
        (fonts/"LiberationSans-Regular.ttf").write_bytes(program(style="Regular"))
        with patch("ocr.__file__",str(self.path.parent/"ocr.py")):
            with self.assertRaises(UserError):
                dispatch(dict(req,terms=[native],ocr_items=[vector,dict(scan,draft=[110,70,120,80])]))
            self.assertFalse(output.exists())
            self.assertEqual(self.path.read_bytes(),before)
            # IDs valid only after the preceding text object is removed must
            # never be accepted as the user's original selection.
            with self.assertRaises(UserError):
                dispatch(dict(req,terms=[dict(native,black=True,value="")],
                              ocr_items=[dict(vector,ids=["0","1"]),scan]))
            self.assertFalse(output.exists())
            erased=self.path.with_name("erased.pdf")
            dispatch(dict(req,output=str(erased),terms=[dict(native,black=True,value="")],
                          ocr_items=[dict(item,black=True,value="") for item in (vector,scan)]))
            with pdf.open(erased) as doc:
                page=doc.pages[0]
                self.assertFalse(describe_text(page)["objects"])
                self.assertEqual(page.Resources.XObject.Im.read_bytes().count(bytes([0])),300)
                self.assertIn(b"30 20 4 10 re",pdf.unparse_content_stream(pdf.parse_content_stream(page)))
            dispatch(dict(req,terms=[native],ocr_items=[vector,scan]))
        with pdf.open(output) as doc:
            page=doc.pages[0]
            runs=describe_text(page)["objects"]
            self.assertEqual([o["text"] for o in runs],["AA"]*3)
            self.assertTrue(all(o["editable"] and o["block_token"] for o in runs))
            self.assertEqual(page.Resources.XObject.Im.read_bytes(),bytes([255])*30000)
            self.assertIn(b"30 20 4 10 re",pdf.unparse_content_stream(pdf.parse_content_stream(page)))
        second=self.path.with_name("again.pdf")
        dispatch(dict(req,input=str(output),output=str(second),terms=[dict(word="AA",count=3,value="A")]))
        with pdf.open(second) as doc:
            self.assertEqual([o["text"] for o in describe_text(doc.pages[0])["objects"]],["A"]*3)
        self.assertEqual(self.path.read_bytes(),before)

    def test_scoped_word_actions(self):
        from text_edit import describe_text
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            page=doc.pages[0]
            page.Contents=doc.make_stream(b"BT /F 12 Tf 72 720 Td (AAA) Tj 0 -36 Td (AAA) Tj ET")
            doc.pages.append(page)
            doc.save(self.path)
        before=self.path.read_bytes()
        def terms(path):
            return dispatch(dict(input=str(path), action="text_terms",term_query="A"))["terms"]
        for whole in (False,True):
            out=self.path.with_name(f"scoped{whole}.pdf")
            item=dict(word="aa",source=2,rects=[[72,718,84,732]],count=1,black=True,whole=whole)
            dispatch(dict(action="text_batch",page_local=True,input=str(self.path),view=dict(page=2),
                          output=str(out),terms=[item],term_order=[2]))
            expected=[dict(word="AAA",count=3)]
            if not whole:
                expected.insert(0,dict(word="A",count=1))
            self.assertEqual(terms(out),expected)
        item=dict(word="AAA",source=2,rects=[[72,718,90,732]],count=1,value="AA")
        first=self.path.with_name("first.pdf")
        req=dict(action="text_batch",page_local=True,input=str(self.path),view=dict(page=2),
                 output=str(first),terms=[item],term_order=[2])
        dispatch(req)
        with pdf.open(first) as doc:
            self.assertTrue(describe_text(doc.pages[1])["objects"][0]["block_token"])
        second=self.path.with_name("second.pdf")
        dispatch(dict(req,input=str(first),output=str(second),terms=[dict(item,word="AA",value="A")]))
        self.assertEqual(terms(second),[dict(word="A",count=1),dict(word="AAA",count=3)])
        self.assertEqual(self.path.read_bytes(),before)

    def test_ocr_apply_independent_paths_and_pixels(self):
        with pdf.Pdf.new() as doc:
            page=doc.add_blank_page(page_size=(200,150))
            page.Contents=doc.make_stream(b"10 20 m 14 20 l 12 30 l h f 16 20 4 10 re f 30 20 4 10 re f")
            page=doc.add_blank_page(page_size=(200,150))
            samples=bytearray([255])*30000
            samples[125*200+20:125*200+27]=bytes([40])*7
            image=doc.make_stream(bytes(samples), Type=pdf.Name.XObject,Subtype=pdf.Name.Image,
                Width=200,Height=150,ColorSpace=pdf.Name.DeviceGray,BitsPerComponent=8)
            page.Resources=pdf.Dictionary(XObject=pdf.Dictionary(Im=image))
            page.Contents=doc.make_stream(b"q 200 0 0 150 0 0 cm /Im Do Q")
            doc.save(self.path)
        before=self.path.read_bytes()
        vector=dict(source=1,rect=[10,20,20,30],ids=["0","1"],rects=[[10,20,14,30],[16,20,20,30]],text="AB",black=True)
        scan=dict(source=2,rect=[10,20,40,30],draft=[10,20,40,30],text="ABC",black=True)
        output=self.path.with_name("both.pdf")
        req=dict(input=str(self.path),action="text_batch",page_local=True,view=dict(page=1),output=str(output))
        dispatch(dict(req,ocr_items=[vector,scan]))
        with pdf.open(output) as doc:
            self.assertNotIn(b"12 30 l",doc.pages[0].Contents.read_bytes() if isinstance(doc.pages[0].Contents,pdf.Stream) else pdf.unparse_content_stream(pdf.parse_content_stream(doc.pages[0])))
            pixels=doc.pages[1].Resources.XObject.Im.read_bytes()
            self.assertEqual(pixels.count(b"\x00"),300)
        output.unlink()
        from text_edit import describe_text
        fonts=self.path.parent/"text-fonts"
        fonts.mkdir()
        (fonts/"LiberationSans-Regular.ttf").write_bytes(program(style="Regular"))
        with patch("ocr.__file__", str(self.path.parent/"ocr.py")):
            dispatch(dict(req,ocr_items=[dict(item,black=False,value="AA") for item in (vector,scan)]))
        with pdf.open(output) as doc:
            for page in doc.pages:
                obj=describe_text(page)["objects"][0]
                self.assertEqual(obj["text"],"AA")
                self.assertTrue(obj["editable"] and obj["block_token"])
            self.assertEqual(doc.pages[1].Resources.XObject.Im.read_bytes(), bytes([255])*30000)
        output.unlink()
        with self.assertRaises(UserError):
            dispatch(dict(req,ocr_items=[vector,dict(scan,draft=[10,70,20,80])]))
        self.assertFalse(output.exists())
        self.assertEqual(self.path.read_bytes(),before)

    def test_replaced_cid_redaction(self):
        from text_block import _check_font_graph
        from text_edit import describe_text, TextError
        self.fixture(cid=True)
        self.add(style="Regular")
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            doc.pages[0].Contents = doc.make_stream(b"BT /F 20 Tf 40 700 Td <00020002000200020002> Tj 0 -36 Td <0002> Tj ET")
            doc.save(self.path)
        req = dict(input=str(self.path), action="font_replacement_check",
                   swap_order=[1], swap_priority="width", swap_source="Demo-Bold")
        req["swap_target"] = dispatch(req)["swap"]["targets"][0]["key"]
        plan = dispatch(req)["swap"]["plan_id"]
        swapped = self.path.with_name("swapped.pdf")
        dispatch(dict(req, action="text_edit", page_local=True, output=str(swapped),
                      swap_plan_id=plan, adjust=dict(auto=False, tracking=0.8, fit=False)))
        with pdf.open(swapped) as doc:
            font = doc.pages[0].Resources.Font.F
            face = font.DescendantFonts[0]
            self.assertIs(face.PBBaseCMap, True)
            token = describe_text(doc.pages[0])["objects"][0]["block_token"]
            _check_font_graph(font, set())
            face.PBBaseCMap = pdf.String("private")
            with self.assertRaises(TextError):
                _check_font_graph(font, set())
        marks = dispatch(dict(input=str(swapped), action="text_terms", font_mark="Demo-Regular"))["term_pages"]
        self.assertEqual(len(marks), 1)
        self.assertEqual(len(marks[0]["hits"][0]["rects"]), 2)
        out = self.path.with_name("clean.pdf")
        dispatch(dict(input=str(swapped), action="text_batch", page_local=True, view=dict(page=1),
                      text_selection=[dict(token=token, glyphs=[0,1,2,3])], output=str(out)))
        self.assertEqual(dispatch(dict(input=str(out), action="text_terms", term_query="A"))["terms"],
                         [dict(word="A", count=2)])

    def test_redaction_preview(self):
        from base64 import b64decode
        from text_edit import describe_text
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            page = doc.pages[0]
            page.Contents = doc.make_stream(b"BT /F 12 Tf 40 700 Td (AAA) Tj 0 -18 Td (AAA) Tj ET")
            doc.save(self.path)
        with pdf.open(self.path) as doc:
            first, second = describe_text(doc.pages[0])["objects"]
        original = self.path.read_bytes()
        selection = [dict(token=first["block_token"], glyphs=[0, 2]),
                     dict(token=second["block_token"], glyphs=[0, 1])]
        req = dict(action="text_redaction_preview", input=str(self.path), view=dict(page=1),
                   text_selection=selection)
        for angle in (0, 90, 180, 270):
            req["view"]["rotation"] = angle
            result = dispatch(req)["redaction"]
            self.assertTrue(result["verified"])
            self.assertEqual((result["bands"], result["count"]), (3, 4))
            pixels = b64decode(result["image"])
            self.assertEqual(len(pixels), result["width"]*result["height"]*4)
            self.assertIn(bytes(40), pixels)
        for bad in ([], selection*2, [dict(token=first["block_token"], glyphs=[3])]):
            with self.assertRaises(UserError):
                dispatch(dict(req, text_selection=bad))
        with self.assertRaises(UserError):
            dispatch(dict(req, output=str(self.path)))
        self.assertEqual(original, self.path.read_bytes())
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            doc.Root.Perms = pdf.Dictionary()
            doc.Root.StructTreeRoot = pdf.Dictionary()
            doc.save(self.path)
        result = dispatch(req)["redaction"]
        self.assertTrue(result["protected"] and result["extra"])
        self.assertFalse(result["verified"])

    def test_redaction_edge_rounding(self):
        from text_block import _matching_redaction_pixels as matches
        size = (20, 50)
        self.assertTrue(matches(bytes([1, 1, 1])+bytes(2997), bytes(3000), size))
        self.assertFalse(matches(bytes([2])+bytes(2999), bytes(3000), size))
        self.assertFalse(matches(bytes([1])*4+bytes(2996), bytes(3000), size))
        self.assertFalse(matches(b"", b"", size))
        boxes=[(2,2,10,10)]
        self.assertTrue(matches(bytes([3])+bytes(2999),bytes(3000),size,boxes))
        self.assertFalse(matches(bytes([4])+bytes(2999),bytes(3000),size,boxes))
        self.assertFalse(matches(bytes(2999)+bytes([2]),bytes(3000),size,boxes))

    def test_redaction_shared_form(self):
        from text_edit import describe_text
        D, N = pdf.Dictionary, pdf.Name
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            page = doc.pages[0]
            page.MediaBox = [0, 0, 160, 100]
            leaf = doc.make_stream(b"BT /F 12 Tf 5 10 Td (AAAA) Tj ET")
            leaf.Resources = page.Resources
            branch = doc.make_stream(b"q /Leaf Do Q")
            branch.Resources = D(XObject=D(Leaf=leaf))
            background = doc.make_stream(b"q /GS0 gs 0.9 g 0 0 90 30 re f Q")
            background.Group = D(S=N.Transparency, I=True)
            background.Resources = D(ExtGState=D(GS0=D(OP=False, op=False, OPM=1)))
            for form in (leaf, branch, background):
                form.Type, form.Subtype = N.XObject, N.Form
                form.BBox = [0, 0, 100, 30]
                form.Matrix = [1, 0, 0, 1, 0, 0]
            leaf.Metadata = doc.make_stream(b"unused metadata")
            page.Resources = D(XObject=D(Shared=branch, Background=background))
            page.Contents = doc.make_stream(b"q 1 0 0 1 10 55 cm /Background Do /Shared Do Q "
                                            b"q 1 0 0 1 10 10 cm /Shared Do Q")
            doc.save(self.path)
        with pdf.open(self.path) as doc:
            runs = describe_text(doc.pages[0])["objects"]
            self.assertEqual([r["text"] for r in runs], ["AAAA", "AAAA"])
            self.assertNotEqual(runs[0]["block_token"], runs[1]["block_token"])
        original = self.path.read_bytes()
        dest = self.path.with_name("shared.pdf")
        for choice in (0, 1):
            req = dict(input=str(self.path), action="text_redaction_preview", view=dict(page=1),
                       text_selection=[dict(token=runs[choice]["block_token"], glyphs=[1, 2])])
            report = dispatch(req)["redaction"]
            self.assertTrue(report["verified"])
            self.assertFalse(report["blocked"])
            self.assertEqual(report["repeated"], [1])
            dispatch(dict(req, action="text_redaction_copy", output=str(dest),
                          redaction_confirmed=True, redaction_plan=report["plan"]))
            with pdf.open(dest) as doc:
                page = doc.pages[0]
                after = describe_text(page)["objects"]
                self.assertEqual(after[choice]["text"].replace(" ", ""), "AA")
                self.assertEqual(after[1-choice]["text"], "AAAA")
                self.assertEqual(after[1-choice]["glyphs"], runs[1-choice]["glyphs"])
                self.assertTrue(all(r["editable"] for r in after))
                self.assertTrue(page.Resources.XObject.Background.Group.I)
                self.assertEqual(len(page.Resources.XObject), 3)
                for obj in doc.objects:
                    if isinstance(obj, pdf.Stream):
                        self.assertNotIn("/Metadata", obj)
            dest.unlink()
            self.assertEqual(original, self.path.read_bytes())

    def test_redaction_form_diagnostics(self):
        from text_block import _redaction_content, TextError
        D, N = pdf.Dictionary, pdf.Name
        with pdf.Pdf.new() as doc:
            page = doc.add_blank_page()
            page.Contents = doc.make_stream(b"/Panel Do")
            panel = doc.make_stream(b"/Detail Do")
            panel.Subtype, panel.BBox = N.Form, [0, 0, 100, 30]
            page.Resources = D(XObject=D(Panel=panel))
            image = doc.make_stream(b"")
            image.Subtype = N.Image
            panel.Resources = D(XObject=D(Detail=image))
            with self.assertRaisesRegex(TextError, "/Panel → /Detail → Obrázek"):
                _redaction_content(page)
            panel.Resources.XObject.Detail = panel
            with self.assertRaisesRegex(TextError, "/Panel → /Detail → Cyklický"):
                _redaction_content(page)
            panel.write(b"q /Pattern cs /P0 scn 0 0 2 2 re f Q")
            with self.assertRaisesRegex(TextError, "/Panel → Vzor"):
                _redaction_content(page)
            panel.write(b"/Fade gs")
            panel.Resources = D(ExtGState=D(Fade=D(ca=0.5)))
            with self.assertRaisesRegex(TextError, "/Panel → /Fade → Nepodporovaná průhlednost"):
                _redaction_content(page)

    def test_redaction_image_placement(self):
        from text_block import _image_hits_selection, _redaction_content, TextError
        from text_edit import describe_text
        D, N = pdf.Dictionary, pdf.Name
        # The corner of the axis-aligned bounds is outside the actual diamond.
        self.assertFalse(_image_hits_selection((10, 10, -10, 10, 10, 0), [(0, 0, 2, 2)]))
        self.assertTrue(_image_hits_selection((10, 10, -10, 10, 10, 0), [(9, 9, 11, 11)]))
        self.assertTrue(_image_hits_selection((-10, 0, 0, 10, 10, 0), [(2, 3, 5, 6)]))
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            page = doc.pages[0]
            page.MediaBox = [0, 0, 130, 100]
            image = doc.make_stream(b"\xff\x00\x00\x00\x00\xff", Subtype=N.Image,
                                    Width=2, Height=1, BitsPerComponent=8, ColorSpace=N.DeviceRGB)
            image.SMask = doc.make_stream(b"\xff\x60", Subtype=N.Image, Width=2, Height=1,
                                          BitsPerComponent=8, ColorSpace=N.DeviceGray)
            image.Metadata = doc.make_stream(b"unused image metadata")
            panel = doc.make_stream(b"q 20 0 0 14 0 0 cm /Pic Do Q")
            panel.Subtype, panel.BBox, panel.Matrix = N.Form, [0, 0, 20, 14], [1, 0, 0, 1, 8, 0]
            panel.Resources = D(XObject=D(Pic=image))
            page.Resources.XObject = D(Panel=panel)
            content = (b"BT /F 12 Tf 10 40 Td (AAAA) Tj ET "
                       b"q 1 0 0 1 80 50 cm /Panel Do Q q 1 0 0 1 0 38 cm /Panel Do Q")
            page.Contents = doc.make_stream(content)
            doc.save(self.path)
        with pdf.open(self.path) as doc:
            token = describe_text(doc.pages[0])["objects"][0]["block_token"]
        req = dict(input=str(self.path), action="text_redaction_preview", view=dict(page=1),
                   text_selection=[dict(token=token, glyphs=[0, 1])])
        report = dispatch(req)["redaction"]
        self.assertIn("Strana 1 – /Panel → /Pic → Obrázek zasahuje", report["blocked"])
        self.assertNotIn("plan", report)
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            doc.pages[0].Contents = doc.make_stream(content.replace(b"0 38 cm", b"0 10 cm"))
            doc.save(self.path)
        report = dispatch(req)["redaction"]
        self.assertFalse(report["blocked"])
        dest = self.path.with_name("image-copy.pdf")
        dispatch(dict(req, action="text_redaction_copy", output=str(dest),
                      redaction_confirmed=True, redaction_plan=report["plan"]))
        with pdf.open(dest) as doc:
            page = doc.pages[0]
            image = page.Resources.XObject.Panel.Resources.XObject.Pic
            self.assertEqual(image.read_bytes(), b"\xff\x00\x00\x00\x00\xff")
            self.assertEqual(image.SMask.read_bytes(), b"\xff\x60")
            self.assertNotIn("/Metadata", image)
            self.assertEqual(describe_text(page)["objects"][0]["text"].strip(), "AA")
            image.SMask.Width = 1
            with self.assertRaisesRegex(TextError, "Maska neodpovídá"):
                _redaction_content(page)

    def test_redaction_marked_content(self):
        from text_edit import describe_text
        from text_block import strip_selection
        D, N = pdf.Dictionary, pdf.Name
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            page = doc.pages[0]
            page.MediaBox = [0, 0, 120, 90]
            page.StructParents = 0
            panel = doc.make_stream(b"/Artifact BMC 0.9 g 0 0 20 10 re f EMC")
            panel.Subtype, panel.BBox, panel.Resources = N.Form, [0, 0, 20, 10], D()
            page.Resources.XObject = D(Panel=panel)
            page.Contents = doc.make_stream(
                b"/Figure << /MCID 0 >> BDC /Panel Do EMC "
                b"/P << /MCID 1 >> BDC BT /F 12 Tf 10 40 Td (AAAA) Tj ET EMC")
            doc.Root.MarkInfo = D(Marked=True)
            tree = doc.make_indirect(D(Type=N.StructTreeRoot))
            tree.K = doc.make_indirect(D(Type=N.StructElem, S=N.P, P=tree, Pg=page.obj, K=1,
                                         ActualText="PRIVATE-AAAA", Alt="PRIVATE-ALT"))
            doc.Root.StructTreeRoot = tree
            doc.save(self.path)
        with pdf.open(self.path) as doc:
            token = describe_text(doc.pages[0])["objects"][0]["block_token"]
        req = dict(input=str(self.path), action="text_redaction_preview", view=dict(page=1),
                   text_selection=[dict(token=token, glyphs=[1, 2])])
        report = dispatch(req)["redaction"]
        self.assertTrue(report["verified"] and report["extra"])
        self.assertFalse(report["blocked"])
        dest = self.path.with_name("untagged.pdf")
        dispatch(dict(req, action="text_redaction_copy", output=str(dest),
                      redaction_confirmed=True, redaction_plan=report["plan"]))
        with pdf.open(dest) as doc:
            page = doc.pages[0]
            self.assertNotIn("/StructTreeRoot", doc.Root)
            self.assertNotIn("/MarkInfo", doc.Root)
            self.assertNotIn("/StructParents", page.obj)
            for obj in doc.objects:
                if isinstance(obj, (pdf.Stream, pdf.Dictionary)):
                    self.assertNotIn("/ActualText", obj)
                    self.assertNotIn("/Alt", obj)
            for stream in (page.Contents, page.Resources.XObject.Panel):
                self.assertNotRegex(stream.read_bytes(), b"MCID|BMC|BDC|EMC|AAAA|PRIVATE")
            run = describe_text(page)["objects"][0]
            self.assertTrue(run["editable"])
            self.assertEqual(run["text"].replace(" ", ""), "AA")
            ops, _, _ = strip_selection(doc, page, [dict(token=run["block_token"], glyphs=[0])])
            page.Contents = doc.make_stream(pdf.unparse_content_stream(ops))
            self.assertEqual(describe_text(page)["objects"][0]["text"].strip(), "A")

    def test_editor_layout_redaction_tags(self):
        from text_block import _redaction_content, TextError
        with pdf.Pdf.new() as doc:
            page=doc.add_blank_page()
            for extra in (b"", b"/ActualText (secret)", b"/Alt (secret)", b"/PBTracking (secret)", b"/PBUnknown 1"):
                with self.subTest(extra=extra):
                    page.Contents=doc.make_stream(b"/Span << /PBRow 0 /PBParagraph 0 /PBWordWrap 0 "+extra+b" >> BDC EMC")
                    if extra:
                        with self.assertRaises(TextError):
                            _redaction_content(page)
                    else:
                        content,_=_redaction_content(page)
                        self.assertFalse(content.strip())

    def test_redaction_unsafe_tags(self):
        from text_block import _redaction_content, _check_untagged_output, TextError
        with pdf.Pdf.new() as doc:
            page = doc.add_blank_page()
            for payload in (b"EMC", b"/Artifact BMC", b"/OC /Layer BDC EMC",
                            b"/P << /MCID -1 >> BDC EMC", b"/Figure /Props BDC EMC",
                            b"/P << /MCID 2 /ActualText (secret) >> BDC EMC",
                            b"/P << /MCID 3 >> BDC EMC /P << /MCID 3 >> BDC EMC",
                            b"/Figure << /MCID 0 /Alt (secret) >> BDC EMC"):
                with self.subTest(payload=payload):
                    page.Contents = doc.make_stream(payload)
                    with self.assertRaises(TextError):
                        _redaction_content(page)
                    with self.assertRaises(TextError):
                        _check_untagged_output(page, set())

    def test_redaction_line_styles(self):
        from decimal import Decimal
        from text_edit import describe_text
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            page = doc.pages[0]
            page.MediaBox = [0, 0, 120, 90]
            states = pdf.Dictionary()
            content = [b"BT /F 12 Tf 10 70 Td (AAAA) Tj ET"]
            for i, limit in enumerate((Decimal("1.415"), 1, 10)):
                states[f"/Style{i}"] = doc.make_indirect(pdf.Dictionary(LC=i, LJ=i, ML=limit))
                x = 10 + 35*i
                content.append(f"q /Style{i} gs 6 w {x} 12 m {x} 40 l {x+20} 40 l S Q".encode())
            page.Resources.ExtGState = states
            page.Contents = doc.make_stream(b" ".join(content))
            doc.save(self.path)
        with pdf.open(self.path) as doc:
            token = describe_text(doc.pages[0])["objects"][0]["block_token"]
        source = self.path.read_bytes()
        dest = self.path.with_name("strokes.pdf")
        req = dict(input=str(self.path), action="text_redaction_preview", view=dict(page=1),
                   text_selection=[dict(token=token, glyphs=[1, 2])])
        report = dispatch(req)["redaction"]
        self.assertFalse(report["blocked"])
        dispatch(dict(req, action="text_redaction_copy", output=str(dest),
                      redaction_confirmed=True, redaction_plan=report["plan"]))
        self.assertEqual(source, self.path.read_bytes())
        with pdf.open(dest) as doc:
            page = doc.pages[0]
            for i, limit in enumerate((Decimal("1.415"), 1, 10)):
                state = page.Resources.ExtGState[f"/Style{i}"]
                self.assertEqual((state.LC, state.LJ, state.ML), (i, i, limit))
            run = describe_text(page)["objects"][0]
            self.assertTrue(run["editable"])
            self.assertEqual(run["text"].replace(" ", ""), "AA")

    def test_redaction_line_diagnostics(self):
        from text_block import _redaction_content, TextError
        with pdf.Pdf.new() as doc:
            page = doc.add_blank_page()
            page.Resources = pdf.Dictionary(ExtGState=pdf.Dictionary())
            page.Contents = doc.make_stream(b"/GS1 gs")
            with self.assertRaisesRegex(TextError, "/GS1 → Chybí definice"):
                _redaction_content(page)
            for key, value, reason in (("LC", 3, "zakončení"), ("LC", False, "zakončení"),
                                       ("LJ", -1, "spojení"), ("LJ", 1.5, "spojení"),
                                       ("ML", 0.99, "limit"), ("ML", "1.415", "limit"),
                                       ("ca", 0.5, "průhlednost"), ("BM", pdf.Name.Multiply, "prolnutí"),
                                       ("LW", 2, "parametr")):
                with self.subTest(key=key, value=value):
                    page.Resources.ExtGState.GS1 = pdf.Dictionary(**{key: value})
                    with self.assertRaisesRegex(TextError, f"/GS1 → .*{reason}.*{key}"):
                        _redaction_content(page)
            for bad in (b"3 J", b"-1 j", b"0.9 M", b"1 2 M"):
                page.Contents = doc.make_stream(bad)
                with self.assertRaises(TextError):
                    _redaction_content(page)
            page.Contents = doc.make_stream(b"0 J 2 j 1.415 M")
            _redaction_content(page)

    def test_redaction_curve_bounds(self):
        from text_block import _redaction_content, TextError
        with pdf.Pdf.new() as doc:
            page = doc.add_blank_page()
            band = [(10, 10, 15, 15)]

            def check(data):
                page.Contents = doc.make_stream(data)
                return _redaction_content(page, bands=band)[0]

            curve = b"0 0 m 3 2 7 2 10 0 c"
            self.assertIn(b" c", check(curve+b" f"))
            check(b"q 1 0 0 1 10 10 cm Q "+curve+b" f")
            for data in (b"1 0 0 1 10 10 cm "+curve+b" f",
                         b"0 1 -1 0 14 10 cm "+curve+b" W n",
                         b"2 0 0 2 0 0 cm 1 j 6 w "+curve+b" S",
                         b"0 0 m 0 30 30 30 30 0 c 0 0 l f*",
                         b"0 0 m 10 10 20 20 v S", b"0 0 m 9 11 20 11 y S",
                         b"0 0 m 10 10 l 20 0 l f"):
                with self.subTest(data=data), self.assertRaisesRegex(TextError, "zasahovat"):
                    check(data)
            for data in (b"0 0 m 1 2 c f", b"1 2 3 4 v S", curve, b"-1 w"):
                with self.assertRaises(TextError):
                    check(data)
            form = doc.make_stream(curve+b" S")
            form.Subtype, form.BBox = pdf.Name.Form, [-10, -10, 30, 30]
            form.Matrix = [1, 0, 0, 1, 5, 6]
            form.Resources = pdf.Dictionary()
            page.Resources = pdf.Dictionary(XObject=pdf.Dictionary(Path=form))
            check(b"1 j 1 w /Path Do")
            with self.assertRaisesRegex(TextError, "/Path → Křivka"):
                check(b"1 j 1 w /Path Do q 5 w /Path Do Q")

    def test_redaction_image_tile(self):
        from text_edit import describe_text
        from text_block import _redaction_content, _check_untagged_output, TextError
        D, N = pdf.Dictionary, pdf.Name
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            page = doc.pages[0]
            page.MediaBox = [0, 0, 120, 90]
            pic = doc.make_stream(bytes([255, 0, 0, 0, 0, 255]), Subtype=N.Image,
                                  Width=2, Height=1, ColorSpace=N.DeviceRGB, BitsPerComponent=8)
            tile = doc.make_stream(b"q 8 0 0 4 0 0 cm /Pic Do Q", PatternType=1, PaintType=1,
                                   TilingType=1, BBox=[0, 0, 8, 4], XStep=8, YStep=4,
                                   Resources=D(XObject=D(Pic=pic, Unused=doc.make_stream(b"SECRET"))))
            paint = b"q /Pattern cs /Tile scn 0 0 32 16 re f* Q"
            panel = doc.make_stream(paint, Subtype=N.Form, BBox=[0, 0, 32, 16],
                                    Resources=D(Pattern=D(Tile=tile)))
            page.Resources.XObject = D(Panel=panel)
            page.Resources.Pattern = D(Tile=tile)
            page.Contents = doc.make_stream(paint+b" q 1 0 0 1 70 30 cm /Panel Do Q "
                                            b"BT /F 12 Tf 10 70 Td (AAAA) Tj ET")
            doc.save(self.path)
        with pdf.open(self.path) as doc:
            token = describe_text(doc.pages[0])["objects"][0]["block_token"]
        req = dict(input=str(self.path), action="text_redaction_preview", view=dict(page=1),
                   text_selection=[dict(token=token, glyphs=[1, 2])])
        report = dispatch(req)["redaction"]
        self.assertFalse(report["blocked"])
        dest = self.path.with_name("tile-copy.pdf")
        dispatch(dict(req, action="text_redaction_copy", output=str(dest),
                      redaction_confirmed=True, redaction_plan=report["plan"]))
        with pdf.open(dest) as doc:
            page = doc.pages[0]
            for node in (page, page.Resources.XObject.Panel):
                tile = node.Resources.Pattern.Tile
                self.assertEqual((tile.XStep, tile.YStep), (8, 4))
                self.assertEqual(set(tile.Resources.XObject.keys()), {"/Pic"})
                self.assertEqual(tile.Resources.XObject.Pic.read_bytes(), bytes([255, 0, 0, 0, 0, 255]))
            self.assertTrue(describe_text(page)["objects"][0]["editable"])
            for band in ((1, 1, 2, 2), (80, 31, 82, 35)):
                with self.assertRaisesRegex(TextError, "zasahuje"):
                    _redaction_content(page, bands=[band])
            tile.XStep = 0
            with self.assertRaisesRegex(TextError, "rozměr"):
                _redaction_content(page)
            tile.XStep = 8
            tile.write(b"q 8 0 0 4 0 0 cm /Pic Do Q BT (SECRET) Tj ET")
            with self.assertRaisesRegex(TextError, "další příkazy"):
                _redaction_content(page)
            with self.assertRaises(TextError):
                _check_untagged_output(page, set())

    def test_redaction_copy(self):
        from text_edit import describe_text
        import pypdfium2 as pdfium
        from contextlib import closing
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            page = doc.pages[0]
            page.MediaBox = [0, 0, 120, 80]
            page.Contents = doc.make_stream(b"BT /F 12 Tf 10 40 Td (AAAA) Tj ET")
            other = doc.add_blank_page(page_size=(120, 80))
            other.Resources = page.Resources
            other.Contents = doc.make_stream(b"0.9 g 0 0 120 80 re f 0 g 2 2 116 76 re S 2 20 m 118 20 l S "
                                             b"BT /F 12 Tf 10 40 Td (AA) Tj ET")
            doc.docinfo.Title = "PRIVATE-MARKER"
            with doc.open_metadata(set_pikepdf_as_editor=False) as meta:
                meta["dc:title"] = "PRIVATE-MARKER"
            doc.save(self.path)
        with pdf.open(self.path) as doc:
            token = describe_text(doc.pages[0])["objects"][0]["block_token"]
        source = self.path.read_bytes()
        dest = self.path.with_name("clean.pdf")

        def plan(indices):
            req = dict(input=str(self.path), action="text_redaction_preview",
                       view=dict(page=1, rotation=90, order=[2, 1], rotations=[90, 0]),
                       text_selection=[dict(token=token, glyphs=indices)])
            report = dispatch(req)["redaction"]
            self.assertTrue(report["verified"])
            self.assertFalse(report["blocked"])
            if len(indices) == 1:
                self.assertEqual(report["repeated"], [1, 2])
            return dict(req, action="text_redaction_copy", output=str(dest),
                        redaction_confirmed=True, redaction_plan=report.get("plan", ""))

        plan([0])
        req = plan([0, 1, 2])
        for bad in (dict(req, overwrite=True), dict(req, redaction_confirmed=False),
                    dict(req, output=str(self.path)), dict(req, redaction_plan="stale"),
                    dict(req, text_selection=[])):
            with self.assertRaises(UserError):
                dispatch(bad)
            self.assertFalse(dest.exists())
        dispatch(req)
        self.assertEqual(source, self.path.read_bytes())
        clean = dest.read_bytes()
        self.assertNotIn(b"PRIVATE-MARKER", clean)
        self.assertEqual(clean.count(b"%%EOF"), 1)
        with pdf.open(dest) as doc:
            self.assertEqual(len(doc.pages), 2)
            self.assertEqual(list(doc.pages[1].MediaBox), [0, 0, 120, 80])
            self.assertEqual(doc.pages[1].Rotate, 90)
            self.assertNotIn("/Info", doc.trailer)
            self.assertNotIn("/Metadata", doc.Root)
            self.assertIn("/Font", doc.pages[1].Resources)
            self.assertNotIn("/XObject", doc.pages[1].Resources)
            self.assertIn(b"re\nf", doc.pages[0].Contents.read_bytes())
            self.assertIn(b"re f", doc.pages[1].Contents.read_bytes())
            self.assertNotIn(b"AAAA", doc.pages[1].Contents.read_bytes())
            from text_block import strip_selection
            run = describe_text(doc.pages[1])["objects"][0]
            self.assertTrue(run["editable"])
            self.assertEqual(run["text"], "A")
            ops, _, _ = strip_selection(doc, doc.pages[1], [dict(token=run["block_token"], glyphs=[0])])
            doc.pages[1].Contents = doc.make_stream(pdf.unparse_content_stream(ops))
            self.assertFalse(describe_text(doc.pages[1])["objects"])
        with closing(pdfium.PdfDocument(dest)) as doc:
            for i, value in enumerate(("AA", "A")):
                with closing(doc[i]) as page, closing(page.get_textpage()) as text:
                    self.assertEqual(text.get_text_bounded(), value)
        with self.assertRaises(UserError):
            dispatch(req)
        self.assertEqual(clean, dest.read_bytes())
        dest.unlink()
        with patch("text_block._redaction_pixels", side_effect=[b"changed", b"original"]):
            with self.assertRaises(UserError):
                dispatch(req)
        self.assertFalse(dest.exists())
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            doc.pages[1].Contents = doc.make_stream(b"0 0 m 10 20 20 10 30 40 c S")
            doc.save(self.path)
        preview = dispatch(dict(input=str(self.path), action="text_redaction_preview",
                                view=req["view"], text_selection=req["text_selection"]))["redaction"]
        self.assertFalse(preview["blocked"])
        dispatch(dict(req, redaction_plan=preview["plan"]))
        with pdf.open(dest) as doc:
            self.assertIn(b"10 20 20 10 30 40 c", doc.pages[0].Contents.read_bytes())
        dest.unlink()
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            doc.pages[0].contents_add(b"0 0 m 10 20 20 10 30 45 c S")
            doc.save(self.path)
        preview = dispatch(dict(input=str(self.path), action="text_redaction_preview",
                                view=req["view"], text_selection=req["text_selection"]))["redaction"]
        self.assertIn("Strana 2 – Křivka", preview["blocked"])
        self.assertNotIn("plan", preview)
        self.path.write_bytes(source+b"\n")
        with self.assertRaises(UserError):
            dispatch(req)
        self.assertFalse(dest.exists())

    def test_independent_embedding_choices(self):
        self.add()
        with pdf.open(self.path, allow_overwriting_input=True) as doc:
            page = doc.pages[0]
            other = pdf.Dictionary(page.Resources.Font.F)
            other.BaseFont = pdf.Name("/ABCDEF+Demo-Italic")
            other.FontDescriptor = pdf.Dictionary(FontFile2=doc.make_stream(program(style="Italic")))
            page.Resources.Font.I = doc.make_indirect(other)
            page.Contents = doc.make_stream(b"BT /F 12 Tf (A) Tj /I 12 Tf (A) Tj ET")
            doc.save(self.path)
        choices = {"Demo-Bold": "full", "Demo-Italic": "subset"}
        report = self.check("full", font_modes=choices)
        self.assertEqual(report["status"], "ready")
        target = self.path.with_name("mixed.pdf")
        req = dict(action="save_font_full", input=str(self.path), output=str(target),
                   font_plan_id=report["plan_id"], font_modes=choices)
        with self.assertRaises(UserError):
            dispatch(dict(req, font_modes=dict.fromkeys(choices, "full")))
        self.assertFalse(target.exists())
        dispatch(req)
        with pdf.open(target) as saved:
            resources = saved.pages[0].Resources.Font
            self.assertEqual(str(resources.F.BaseFont), "/Demo-Bold")
            self.assertRegex(str(resources.I.BaseFont), r"^/[A-Z]{6}\+Demo-Italic$")

    def test_face_change_keeps_columns_and_legacy_rights(self):
        from block_fonts import block_face
        from text_block import replace_block
        from text_edit import describe_text, TextError

        def face(version, flags):
            font = TTFont(BytesIO(program(flags=flags)))
            font["OS/2"].version = version
            for table in font["cmap"].tables:
                if table.isUnicode():
                    table.cmap[32] = "B"
            stream = BytesIO()
            font.save(stream)
            return stream.getvalue()

        for version, flags in [(1, 2), (1, 4), (3, 14), (3, 512)]:
            with self.assertRaises(TextError):
                block_face("Demo", {}, ".", face(version, flags))
        data = face(1, 14)
        with pdf.open(self.path) as doc:
            page = doc.pages[0]
            page.Contents = doc.make_stream(b"q .73 0 .12 1 57 700 cm BT /F 6.49 Tf [(A) -5000 (A)] TJ ET Q")
            src = describe_text(page)["objects"][0]
            a, b = [g["origin"] for g in src["glyphs"]]
            block = dict(text="AA", width=180, height=100, align="left", rotation=0,
                         leading=1.2, tracking=0, baseline_offset=6, origin=[a[0]+.72,a[1]+6],
                         geometry_stretch=.73, geometry_shear=.12, original_lines=[[0,6]],
                         source_steps=[[b[0]-a[0]]],
                         selection=[dict(token=src["block_token"], glyphs=[0,1])],
                         runs=[dict(start=0,end=2,font="Demo",size=6.49,tracking=0,bold=True,color=0)])
            with patch("text_block.editing_program", return_value=data):
                replace_block(doc,page,dict(size=6.49,block=block),".")
            result = self.path.with_name("swapped.pdf")
            doc.save(result)
        with pdf.open(result) as doc:
            dst = next(r for r in describe_text(doc.pages[0])["objects"] if r["block"])
            self.assertTrue(dst["bold"])
            self.assertAlmostEqual(dst["size"], 6.49, places=4)
            self.assertEqual(len(dst["glyphs"]), 2)
            for x, y in zip(dst["geometry"], (.73, .12)):
                self.assertAlmostEqual(x, y, places=4)
            for g, expected in zip(dst["glyphs"], (a,b)):
                for x, y in zip(g["origin"], expected):
                    self.assertAlmostEqual(x, y, places=3)

    def test_face_replacement_preflight(self):
        self.add()
        self.add(missing=True)
        self.add(flags=2)
        req = dict(action="font_replacement_check", input=str(self.path))
        before = self.path.read_bytes()
        choices = dispatch(req)["swap"]
        self.assertEqual(choices["sources"], [dict(name="Demo-Bold", count=1, pages=[1])])
        keys = {x["file"]: x["key"] for x in choices["targets"]}
        self.assertEqual(len(keys), 3)
        def check(i):
            return dispatch(dict(req, swap_source="Demo-Bold", swap_target=keys[f"local-{i}.ttf"]))["swap"]
        self.assertTrue(check(0)["ready"])
        self.assertEqual(check(1)["missing"], ["A"])
        self.assertFalse(check(1)["ready"])
        self.assertEqual(check(2)["reasons"], ["restricted"])
        self.assertFalse(check(2)["ready"])
        with self.assertRaises(UserError):
            dispatch(dict(req, output=str(self.path)))
        self.assertEqual(self.path.read_bytes(), before)
        self.fixture(cid=True, target="FFFD")
        self.assertTrue(check(0)["unknown"])
        self.assertFalse(check(0)["ready"])

    def test_face_replacement_form_occurrences(self):
        from save_font_plan import replacement_check
        with pdf.open(self.path) as doc:
            page = doc.pages[0]
            form = doc.make_stream(page.Contents.read_bytes())
            form.Subtype = pdf.Name.Form
            form.BBox = [0,0,100,100]
            form.Resources = page.Resources
            page.Resources = pdf.Dictionary(XObject=pdf.Dictionary(X=form))
            page.Contents = doc.make_stream(b"/X Do /X Do")
            unused = doc.add_blank_page()
            unused.Resources = form.Resources
            report = replacement_check(doc, order=[2,1,1])
            self.assertFalse(report["incomplete"])
            self.assertEqual(report["sources"], [dict(name="Demo-Bold", count=4, pages=[2,3])])

    def swap_request(self):
        check = dict(action="font_replacement_check", input=str(self.path))
        target = dispatch(check)["swap"]["targets"][0]["key"]
        check.update(swap_target=target, swap_source="Demo-Bold", swap_order=[1])
        report = dispatch(check)["swap"]
        self.assertTrue(report["ready"], report)
        return dict(check, action="text_edit", page_local=True, swap_plan_id=report["plan_id"],
                    output=str(self.path.with_name("swapped.pdf")))

    def test_line_preview_and_overlap(self):
        from base64 import b64decode
        from save_font_subset import overlap_growth
        a, b = (0,0,5,8), (6,0,11,8)
        wide = (0,0,8,8)
        self.assertTrue(overlap_growth(a,b,wide,b))
        self.assertFalse(overlap_growth(wide,b,wide,b))
        self.assertFalse(overlap_growth(wide,b,a,b))
        self.add(style="Italic", width=650)
        original = self.path.read_bytes()
        req = self.swap_request()
        view = dict(req, action="font_replacement_check", swap_preview=1)
        del view["output"]
        result = dispatch(view)["swap"]
        self.assertEqual(result["plan_id"],req["swap_plan_id"])
        self.assertEqual(result["preview"]["page"],1)
        sample = result["preview"]["samples"][0]
        for rotation in (90, 180, 270):
            rotated = dispatch(dict(view, swap_rotation=rotation))["swap"]
            self.assertEqual(rotated["preview"]["samples"][0]==sample, True)
        for field in ("before","after"):
            self.assertEqual(len(b64decode(sample[field])),1200*148*4)
        self.assertEqual(original,self.path.read_bytes())
        self.assertFalse(Path(req["output"]).exists())
        self.assertEqual(dispatch(req)["changed_pages"],[1])

    def test_swap_reopen_shared_form(self):
        self.fixture(cid=True)
        self.add(style="Italic", width=650)
        with pdf.open(self.path) as doc:
            p = doc.pages[0]
            form = doc.make_stream(b"0 1 1 0 k BT /F 12 Tf .73 0 .1 1 52 700 Tm <0002> Tj ET")
            form.Subtype = pdf.Name.Form
            form.BBox = [0,0,600,800]
            form.Resources = p.Resources
            p.Resources = pdf.Dictionary(XObject=pdf.Dictionary(X=form))
            p.Contents = doc.make_stream(b"/X Do q 1 0 0 1 0 -24 cm /X Do Q")
            other = doc.add_blank_page()
            other.Resources, other.Contents = p.Resources, p.Contents
            path = self.path.with_name("two.pdf")
            doc.save(path)
        self.path = path
        original = path.read_bytes()
        req = self.swap_request()
        self.assertEqual(dispatch(req)["changed_pages"], [1])
        with pdf.open(req["output"]) as result:
            first, second = [p.Resources.XObject.X for p in result.pages]
            self.assertEqual(first.read_bytes(), second.read_bytes())
            self.assertEqual(str(first.Resources.Font.F.BaseFont), "/Demo-Italic")
            self.assertEqual(str(second.Resources.Font.F.BaseFont), "/ABCDEF+Demo-Bold")
            self.assertEqual(first.Resources.Font.F.DescendantFonts[0].DW, 500)
        self.assertEqual(path.read_bytes(), original)

    def test_swap_rejects_stale_input_and_failed_verification(self):
        self.add(style="Italic")
        req = self.swap_request()
        before = self.path.read_bytes()
        with patch("save_font_subset.verify_swap_positions", side_effect=ValueError):
            with self.assertRaises(UserError):
                dispatch(req)
        self.assertFalse(Path(req["output"]).exists())
        self.assertEqual(self.path.read_bytes(), before)
        self.fixture(width=530)
        with self.assertRaises(UserError):
            dispatch(req)
        req = self.swap_request()
        self.catalog[0][1].write_bytes(program(style="Italic", shape=220))
        with self.assertRaises(UserError):
            dispatch(req)
        self.assertFalse(Path(req["output"]).exists())

    def test_extended_guides_roundtrip(self):
        from save_font_subset import compare_pages
        line = dict(Axis=0, Coordinate=125.625, RGB=[10,20,30], Group=1, Locked=True, Hidden=False)
        group = dict(Name="Sazba – řádek", Locked=False, Hidden=True, Collapsed=True)
        page = dict(Version=1, Locked=False, Hidden=False, Groups=[group], Lines=[line, dict(line, Axis=1)])
        extended = self.path.with_name("extended.pdf")
        standard = self.path.with_name("standard.pdf")
        req = dict(action="save_document", input=str(self.path))
        dispatch(dict(req, output=str(standard)))
        self.assertEqual(self.path.read_bytes(), standard.read_bytes())
        dispatch(dict(req, output=str(extended), blacksmith_guides={"1":page}))
        compare_pages(standard, extended)
        def read(path):
            return dispatch(dict(action="describe", input=str(path))).get("blacksmith_guides")
        self.assertIsNone(read(standard))
        self.assertEqual(read(extended), {"1":page})
        second = self.path.with_name("second.pdf")
        dispatch(dict(req, input=str(extended), output=str(second)))
        self.assertEqual(read(second), {"1":page})
        cleared = self.path.with_name("clear.pdf")
        dispatch(dict(req, input=str(extended), output=str(cleared), blacksmith_guides={}))
        self.assertIsNone(read(cleared))
        with pdf.open(self.path) as doc:
            doc.add_blank_page()
            src = self.path.with_name("ordered.pdf")
            doc.save(src)
        ordered = self.path.with_name("moved.pdf")
        dispatch(dict(req, input=str(src), output=str(ordered), blacksmith_guides={"1":page},
                      view=dict(order=[2,1],rotations=[90,0])))
        self.assertEqual(read(ordered), {"2":page})
        removed = self.path.with_name("removed.pdf")
        dispatch(dict(req, input=str(src), output=str(removed), blacksmith_guides={"1":page},
                      view=dict(order=[2],rotations=[0,0])))
        self.assertIsNone(read(removed))

    def test_invalid_guides_do_not_break_open_or_overwrite(self):
        src = self.path.with_name("future.pdf")
        with pdf.open(self.path) as doc:
            doc.pages[0].obj.PBLayoutGuides = pdf.Array([pdf.String('{"Version":2}')])
            doc.save(src)
        self.assertNotIn("blacksmith_guides", dispatch(dict(action="describe", input=str(src))))
        target = self.path.with_name("output.pdf")
        target.write_bytes(b"untouched")
        req = dict(action="save_document", input=str(src), output=str(target), overwrite=True)
        with self.assertRaises(UserError):
            dispatch(dict(req, blacksmith_guides={}))
        with self.assertRaises(UserError):
            dispatch(dict(req, input=str(self.path), blacksmith_guides={"1":{"history":[]}}))
        self.assertEqual(target.read_bytes(), b"untouched")

    def test_subset(self):
        before = self.path.read_bytes()
        result = self.check("subset")
        self.assertEqual(result["status"], "ready", result)
        self.assertEqual(result["entries"][0]["glyphs"], [0, 1])
        self.assertEqual(self.check("subset"), result)
        self.assertEqual(self.check()["entries"][0]["reasons"], ["missing_face"])
        self.assertEqual(self.path.read_bytes(), before)
        self.fixture(flags=0x108)
        limited = self.check("subset")
        self.assertEqual(limited["status"], "confirm")
        self.assertNotEqual(limited["plan_id"], result["plan_id"])
        self.assertEqual(self.check("preserve")["entries"], [])

    def test_source_checks(self):
        for options, reason in [({"revision": 2.0}, "version_mismatch"),
                                ({"missing": True}, "missing_glyph"),
                                ({"width": 510}, "metrics_mismatch"),
                                ({"shape": 330}, "outline_mismatch")]:
            self.catalog.clear()
            self.add(**options)
            result = self.check()
            self.assertEqual(result["status"], "blocked")
            self.assertEqual(result["entries"][0]["reasons"], [reason], result)
        self.fixture(width=510)
        self.assertEqual(self.check("subset")["entries"][0]["reasons"], ["pdf_width_mismatch"])

    def test_cid(self):
        self.fixture(cid=True)
        self.add()
        result = self.check()
        self.assertEqual(result["status"], "ready", result)
        self.assertEqual(result["entries"][0]["mapping"][0]["source_gid"], 1)
        self.fixture(cid=True, target="0042")
        self.assertEqual(self.check()["entries"][0]["reasons"], ["unicode_mismatch"])

    def test_legacy_cid_ligature(self):
        for text, slot in (("00660069", 0xF001), ("0066006C", 0xF002)):
            self.fixture(cid=True, target=text)
            out = self.path.with_name("ligature.pdf")
            with pdf.open(self.path) as doc:
                child = doc.pages[0].Resources.Font.F.DescendantFonts[0]
                with TTFont(BytesIO(child.FontDescriptor.FontFile2.read_bytes())) as tt:
                    for table in tt["cmap"].tables:
                        if table.isUnicode():
                            table.cmap[slot] = "A"
                    data = BytesIO()
                    tt.save(data)
                    child.FontDescriptor.FontFile2 = doc.make_stream(data.getvalue())
                doc.save(out)
            report = dispatch(dict(action="save_font_plan", input=str(out), font_scope="subset"))["font_plan"]
            self.assertEqual(report["status"], "ready", report)
            self.assertEqual(report["entries"][0]["mapping"][0]["unicode"], slot)

    def test_family(self):
        self.add()
        self.add(style="Italic", flags=2)
        names = ["Demo-Bold", "Demo-Italic"]
        self.assertEqual(self.check("family", family_faces=names[:1])["status"], "blocked")
        result = self.check("family", family_faces=names)
        self.assertEqual(result["status"], "confirm", result)
        self.assertTrue(result["entries"][1]["unused"])
        missing = self.check("family", family_faces=names+["Demo-Regular"])
        self.assertEqual(missing["status"], "blocked")
        self.assertEqual(missing["entries"][-1]["reasons"], ["missing_face"])

    def test_alternate_appearance(self):
        D, N = pdf.Dictionary, pdf.Name
        with pdf.open(self.path) as doc:
            page = doc.pages[0]
            font = page.Resources.Font.F
            font.Widths = [500, 500]
            def appearance(letter):
                stream = doc.make_stream(b"BT /F 12 Tf ("+letter+b") Tj ET")
                stream.Resources = D(Font=D(F=font))
                stream.Subtype = N.Form
                stream.BBox = [0, 0, 20, 20]
                return stream
            page.Annots = [D(Subtype=N.Stamp, Rect=[0, 0, 20, 20],
                             AP=D(N=appearance(b"A"), D=appearance(b"B")))]
            target = self.path.with_name("annotation.pdf")
            doc.save(target)
        self.path = target
        result = self.check("subset")
        self.assertEqual(result["status"], "ready", result)
        self.assertEqual(result["entries"][0]["glyphs"], [0, 1, 2])

    def test_unverified_resources(self):
        with pdf.open(self.path) as doc:
            doc.Root.AcroForm = pdf.Dictionary(Fields=[pdf.Dictionary(FT=pdf.Name.Tx)])
            target = self.path.with_name("form.pdf")
            doc.save(target)
        self.path = target
        result = self.check("subset")
        self.assertEqual(result["status"], "blocked")
        self.assertIn("dynamic_form_fields", result["warnings"])
        self.assertEqual(self.check("preserve")["status"], "ready")

    def test_invalid_requests(self):
        for scope, args in [("other", {}), ("subset", dict(output=str(self.path))),
                            ("full", dict(family_faces=["Demo"])), ("family", dict(family_faces="Demo"))]:
            with self.assertRaises(UserError):
                self.check(scope, **args)


def real_ocr_models():
    """Use the English model pinned by the review build in the Windows integration run."""
    from hashlib import sha256
    import re
    from urllib.request import urlopen

    build = (Path(__file__).resolve().parents[1] / "build.sh").read_text(encoding="utf-8")
    base = re.search(r"ocr_models='(https://raw\.githubusercontent\.com/tesseract-ocr/tessdata_fast/[0-9a-f]{40})'", build)[1]
    expected = re.search(r"([0-9a-f]{64})  eng\.traineddata", build)[1]
    folder = Path(os.environ["BLACKSMITH_TEST_GS"]).parent.parent / "test-tessdata"
    folder.mkdir(exist_ok=True)
    target = folder / "eng.traineddata"
    if not target.exists() or sha256(target.read_bytes()).hexdigest() != expected:
        with urlopen(base + "/eng.traineddata", timeout=40) as src:
            data = src.read()
        if sha256(data).hexdigest() != expected:
            raise ValueError("Unexpected OCR model digest")
        target.write_bytes(data)
    return folder

def italic_swap_probe(folder, source, target):
    """Use installed faces in temporary PDFs only. Return the draft and reopened copy."""
    from text_edit import describe_text
    source,target=Path(source),Path(target)
    path=Path(folder)/"italic.pdf"
    with TTFont(source) as tt, pdf.Pdf.new() as doc:
        ps=tt["name"].getDebugName(6)
        face=pdf.Name("/"+ps)
        cmap=tt.getBestCmap()
        widths=[round(tt["hmtx"][cmap[i]][0]*1000/tt["head"].unitsPerEm) for i in range(32,127)]
        desc=pdf.Dictionary(Type=pdf.Name.FontDescriptor,FontName=face,Flags=96,
            ItalicAngle=float(tt["post"].italicAngle),FontBBox=[-500,-300,1500,1100],
            Ascent=910,Descent=-220,CapHeight=710,StemV=80,FontFile2=doc.make_stream(source.read_bytes()))
        font=doc.make_indirect(pdf.Dictionary(Type=pdf.Name.Font,Subtype=pdf.Name.TrueType,BaseFont=face,
            Encoding=pdf.Name.WinAnsiEncoding,FirstChar=32,LastChar=126,Widths=widths,FontDescriptor=desc))
        for _ in range(2):
            page=doc.add_blank_page(page_size=(612,792))
            page.Resources=pdf.Dictionary(Font=pdf.Dictionary(F=font))
            page.Contents=doc.make_stream(b"BT /F 18 Tf 72 700 Td (Test Arial Italic) Tj 0 -36 Td (Italic test) Tj ET")
        # Multi-column price row: one Identity-H show instruction, uneven
        # horizontal scaling and individual kerning adjustments between CIDs.
        chars="123456789 "+"Test Arial Italic with several words in a narrow table column 2027. "+"Sample test for italic text. "+"1234 1234567890123 0.123 1 -- "
        glyphs=b"".join((tt.getGlyphID(cmap[k]) if k in cmap else 0).to_bytes(2,"big") for k in range(127))
        child=pdf.Dictionary(Type=pdf.Name.Font,Subtype=pdf.Name.CIDFontType2,BaseFont=face,
            CIDSystemInfo=pdf.Dictionary(Registry="Adobe",Ordering="Identity",Supplement=0),
            FontDescriptor=desc,CIDToGIDMap=doc.make_stream(glyphs),W=[32,widths])
        mapping=("94 beginbfchar\n"+"\n".join(f"<{k:04x}> <{k:04x}>" for k in range(32,127) if k!=63)+"\nendbfchar").encode()
        cid=pdf.Dictionary(Type=pdf.Name.Font,Subtype=pdf.Name.Type0,BaseFont=face,Encoding=pdf.Name("/Identity-H"),
            ToUnicode=doc.make_stream(mapping),DescendantFonts=[doc.make_indirect(child)])
        page.Resources=pdf.Dictionary(Font=pdf.Dictionary(F=doc.make_indirect(cid)))
        gaps={10:-1914.4,78:-7723.1,107:-23669.4,112:-565,126:-605.8,132:-1683.3,134:-2272.1,137:-2338.6}
        row=" ".join(f"<{ord(ch):04x}> {gaps.get(i,-.2)}" for i,ch in enumerate(chars,1))
        page.Contents=doc.make_stream(("BT /F 5.69056 Tf .833837 0 0 1.14224 57.325 434.693 Tm ["+row+"] TJ ET").encode())
        doc.save(path)
    with TTFont(target) as tt:
        info=metadata(tt)
    req=dict(input=str(path),action="font_replacement_check",swap_order=[1,2],swap_source=ps,swap_priority="width")
    draft=path.with_name("italic-draft.pdf")
    copy=path.with_name("italic-copy.pdf")
    with patch("save_font_plan.local_fonts",return_value=[(info,target,-1)]):
        req["swap_target"]=dispatch(req)["swap"]["targets"][0]["key"]
        plan=dispatch(req)["swap"]["plan_id"]
        dispatch(dict(req,action="text_edit",page_local=True,output=str(draft),swap_plan_id=plan,adjust=dict(tracking=0.1)))
    with pdf.open(draft) as doc:
        for page in doc.pages:
            assert info["postscript"] in str(page.Resources.Font.F.BaseFont)
        doc.save(copy)
    return [dispatch(dict(action="text_probe",input=str(p),view=dict(page=n)))["text_page"] for n in (1,2) for p in (draft,copy)]


def verify_italic_commit(source, output, edit):
    """Save an actual RichEdit request, reopen via the reader and check neighboring cells."""
    import json
    from engine import search_responses
    from embedded_fonts import unicode_codes

    def probe(path):
        return dispatch(dict(action="text_probe", input=str(path), view=dict(page=2)))["text_page"]

    def anchors(model):
        row=next(o for o in model["objects"] if o["block"] is None)
        text="".join(g["text"] for g in row["glyphs"])
        return [row["glyphs"][text.index(word)]["origin"] for word in ("Test Arial","1234 ","0.123","--")]

    with pdf.open(source) as doc:
        codes=unicode_codes(doc.pages[1].Resources.Font.F)
        assert not set("ž?ř").intersection(codes.values())
    original=probe(source)
    dispatch(dict(action="text_edit", input=str(source), output=str(output), page_local=True,
                  view=dict(page=2), text_edit=edit))
    saved=probe(output)
    for start, end in zip(anchors(original), anchors(saved)):
        assert all(abs(a-b)<.01 for a,b in zip(start,end)), (start,end)
    runs=[o for o in saved["objects"] if o["block"] is not None]
    expected=edit["block"]["text"].strip()
    assert "".join(o["text"] for o in runs)==expected, [o["text"] for o in runs]
    assert all(o["italic"] and o["editable"] and o["block_token"] and
               o["font"].replace(" ","").startswith("Calibri") for o in runs), [
                   (o["font"],o["italic"],o["editable"]) for o in runs]
    query=expected[expected.index("ž"):expected.index("?")+1]
    assert query in ("ž?","žř?"), query
    events=list(search_responses(json.dumps(dict(input=str(output),order=[1,2],query=query))))
    assert events[-1]["status"]=="ok" and events[-1]["total"]==1 and events[0]["page"]["number"]==2, events
    return saved


def verify_italic_history(source, active, redacted, again=None):
    """Read the actual revision selected by Win32, including undo/redo."""
    import json
    from engine import search_responses

    def runs(path):
        return dispatch(dict(action="text_probe", input=path, view=dict(page=2)))["text_page"]["objects"]

    def hits(path, text):
        events=list(search_responses(json.dumps(dict(input=path,order=[1,2],query=text))))
        assert events[-1]["status"]=="ok", events
        return events[-1]["total"]

    def glyphs(objects):
        return [(g["text"], *g["origin"]) for o in objects for g in o["glyphs"] if not g["text"].isspace()]

    before=glyphs(runs(source))
    objects=runs(active)
    after=glyphs(objects)
    if redacted:
        before=[g for g in before if g[0] not in "žř?"]
    assert len(before)==len(after)
    for (a,x,y),(b,u,v) in zip(before,after):
        assert a==b and abs(x-u)<.01 and abs(y-v)<.01, (a,x,y,b,u,v)
    assert hits(active,"žř?")==int(not redacted)
    assert hits(active,"mple test")==1
    assert all(o["italic"] and o["editable"] for o in objects)
    if again:
        # Change only a survivor, using existing letters from this font.
        dispatch(dict(input=active,output=again,action="text_batch",page_local=True,view=dict(page=2),
                      term_order=[2],terms=[dict(word="italic",count=1,value="ital")]))
        assert hits(again,"ital text")==1 and hits(again,"žř?")==0
