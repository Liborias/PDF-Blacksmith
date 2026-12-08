import tempfile
import os
import unittest
from pathlib import Path
from unittest.mock import patch
import pikepdf
import engine
from export_target_protocol import capture_export_approval, capture_source_approval


class ExportTransactionTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.src = self.root / "source.pdf"
        self.dst = self.root / "target.pdf"
        with pikepdf.Pdf.new() as pdf:
            pdf.add_blank_page()
            pdf.save(self.src)
        self.original = self.src.read_bytes()

    def request(self):
        snapshot = capture_export_approval(self.dst, protected=(self.src,))
        return {"action": "transform", "input": str(self.src), "output": str(self.dst),
                "preset": "export", "overwrite": snapshot["state"] is not None,
                "export_target": snapshot, "replace_document": str(self.src),
                "export_sources": capture_source_approval(str(self.src), str(self.src))}

    def test_separation_copy_all_color_modes(self):
        with pikepdf.Pdf.new() as pdf:
            page = pdf.add_blank_page(page_size=(120, 120))
            page.obj.Contents = pdf.make_stream(b"0.4 0.3 0.2 1 k 10 10 30 30 re f")
            pdf.save(self.src)
        before = self.src.read_bytes()
        for mode in ("gray", "rich_black", "k_cmyk"):
            with self.subTest(mode=mode):
                self.dst = self.root / (mode + ".pdf")
                approval = engine.dispatch({"action": "export_target_probe",
                    "input": str(self.src), "output": str(self.dst),
                    "replace_document": str(self.src)})
                engine.dispatch({"action": "transform", "input": str(self.src),
                    "output": str(self.dst), "replace_document": str(self.src),
                    "color_mode": mode, "gray": mode == "gray",
                    "gray_profile": "automatic", "ghostscript": os.environ["BLACKSMITH_TEST_GS"],
                    **approval})
                with pikepdf.Pdf.open(self.dst) as pdf:
                    self.assertEqual(len(pdf.pages), 1)
                    ops = [(list(args), str(op)) for args, op in
                           pikepdf.parse_content_stream(pdf.pages[0])]
                    if mode == "rich_black":
                        self.assertIn(([0, 0, 0, 1], "k"), ops)
                    elif mode == "k_cmyk":
                        self.assertTrue(any(op == "k" for _, op in ops))
                        self.assertTrue(all(list(args[:3]) == [0, 0, 0]
                            for args, op in ops if op in ("k", "K")))
                    else:
                        self.assertTrue(any(op in ("g", "G") for _, op in ops))
                self.assertEqual(self.src.read_bytes(), before)

    def test_real_copy_new_and_existing(self):
        for existing in (False, True):
            if existing:
                self.dst.write_bytes(b"old")
            engine.dispatch(self.request())
            self.assertEqual(self.dst.read_bytes(), self.original)
        self.assertEqual(self.src.read_bytes(), self.original)

    def test_missing_and_changed_approval(self):
        req = self.request()
        with self.assertRaises(engine.UserError):
            engine.dispatch({k:v for k,v in req.items() if k != "export_target"})
        self.dst.write_bytes(b"new")
        with self.assertRaises(engine.UserError):
            engine.dispatch(req)
        self.assertEqual(self.dst.read_bytes(), b"new")

    def test_change_during_transform(self):
        self.dst.write_bytes(b"old")
        req = self.request()
        actual = engine.transform
        def mutate(src, private):
            self.assertNotIn("export_target", private)
            self.assertFalse(private["overwrite"])
            result = actual(src, private)
            self.dst.write_bytes(b"changed externally")
            return result
        with patch.object(engine, "transform", side_effect=mutate):
            with self.assertRaises(engine.UserError):
                engine.dispatch(req)
        self.assertEqual(self.dst.read_bytes(), b"changed externally")
        self.assertEqual(self.src.read_bytes(), self.original)
        self.assertFalse(list(self.root.glob("pdftisk-*")))

    def test_draft_private_output(self):
        req = self.request()
        req["view"] = {"order":[1], "rotations":[90], "bookmarks":[]}
        engine.dispatch(req)
        with pikepdf.Pdf.open(self.dst) as pdf:
            self.assertEqual(int(pdf.pages[0].obj.Rotate), 90)
        self.assertEqual(self.src.read_bytes(), self.original)

    def test_retry_unchanged_approval(self):
        self.dst.write_bytes(b"old")
        req = self.request()
        with patch.object(engine, "transform", side_effect=engine.SignedPDF("signed")):
            with self.assertRaises(engine.SignedPDF):
                engine.dispatch(req)
        self.dst.write_bytes(b"changed")
        with self.assertRaises(engine.UserError):
            engine.dispatch({**req, "clear_signatures": True})
        self.assertEqual(self.dst.read_bytes(), b"changed")

    def test_source_change_during_export(self):
        self.dst.write_bytes(b"old")
        req = self.request()
        actual = engine.transform
        def mutate(source, private):
            self.assertNotEqual(source, self.src)
            result = actual(source, private)
            self.src.write_bytes(b"external source change")
            return result
        with patch.object(engine, "transform", side_effect=mutate):
            with self.assertRaisesRegex(engine.UserError, "Zdrojové PDF"):
                engine.dispatch(req)
        self.assertEqual(self.dst.read_bytes(), b"old")
        self.assertEqual(self.src.read_bytes(), b"external source change")
        self.assertFalse(list(self.root.glob("pdftisk-*")))

    def test_original_change_with_draft(self):
        original = self.root / "original.pdf"
        original.write_bytes(self.original)
        req = self.request()
        req["replace_document"] = str(original)
        req["export_sources"] = capture_source_approval(str(self.src), str(original))
        actual = engine.transform
        def mutate(source, private):
            result = actual(source, private)
            original.write_bytes(b"changed")
            return result
        with patch.object(engine, "transform", side_effect=mutate):
            with self.assertRaisesRegex(engine.UserError, "Zdrojové PDF"):
                engine.dispatch(req)
        self.assertFalse(self.dst.exists())
        self.assertEqual(self.src.read_bytes(), self.original)

    def test_new_target_appears_at_publication(self):
        req = self.request()
        publish = engine.publish_new_file
        def race(pending, destination):
            if destination == self.dst:
                destination.write_bytes(b"other writer")
            return publish(pending, destination)
        with patch.object(engine, "publish_new_file", side_effect=race):
            with self.assertRaises(FileExistsError):
                engine.dispatch(req)
        self.assertEqual(self.dst.read_bytes(), b"other writer")

    def test_save_document_without_export_approval(self):
        with engine.output_file(self.src, {"action":"save_document", "output":str(self.dst)}) as pending:
            pending.write_bytes(self.original)
        self.assertEqual(self.dst.read_bytes(), self.original)


    def test_source_change_after_confirmation(self):
        req = self.request()
        self.src.write_bytes(b"changed before execution")
        with self.assertRaises(engine.UserError):
            engine.dispatch(req)
        self.assertFalse(self.dst.exists())

    def test_source_change_before_signature_retry(self):
        req = self.request()
        with patch.object(engine, "transform", side_effect=engine.SignedPDF("signed")):
            with self.assertRaises(engine.SignedPDF):
                engine.dispatch(req)
        self.src.write_bytes(b"changed before retry")
        with self.assertRaises(engine.UserError):
            engine.dispatch({**req, "clear_signatures": True})
        self.assertFalse(self.dst.exists())

    def test_missing_source_approval(self):
        req = self.request()
        del req["export_sources"]
        with self.assertRaises(engine.UserError):
            engine.dispatch(req)
        self.assertFalse(self.dst.exists())

    def test_probe_returns_source_approval(self):
        result = engine.dispatch({"action":"export_target_probe", "input":str(self.src),
                                  "output":str(self.dst), "replace_document":str(self.src)})
        self.assertEqual(len(result["export_sources"]), 1)
        engine.dispatch({"action":"transform", "input":str(self.src), "output":str(self.dst),
                         "preset":"export", **result})
        self.assertEqual(self.dst.read_bytes(), self.original)


    def note_fixture(self, signed=False):
        p = pikepdf
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            note = pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Text,
                Rect=p.Array([10,10,20,20])))
            link = pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Link,
                Rect=p.Array([20,20,30,30]), Dest=p.Array([page.obj,p.Name.Fit])))
            page.obj.Annots = p.Array([note,link])
            if signed:
                pdf.Root.Custom = pdf.make_indirect(p.Dictionary(Type=p.Name.Sig,
                    ByteRange=p.Array([0,1,2,3])))
            pdf.save(self.src)
        return self.src.read_bytes()

    def test_explicit_note_filter(self):
        before = self.note_fixture()
        engine.dispatch({**self.request(), "include_notes":False})
        with pikepdf.Pdf.open(self.dst) as pdf:
            self.assertEqual([str(a.Subtype) for a in pdf.pages[0].obj.Annots], ["/Link"])
        self.assertEqual(self.src.read_bytes(), before)

    def test_explicit_keep_notes_byte_copy(self):
        before = self.note_fixture(signed=True)
        engine.dispatch({**self.request(), "include_notes":True})
        self.assertEqual(self.dst.read_bytes(), before)

    def test_signed_note_filter_blocked(self):
        before = self.note_fixture(signed=True)
        self.dst.write_bytes(b"old")
        with self.assertRaises(engine.UserError):
            engine.dispatch({**self.request(), "include_notes":False})
        self.assertEqual(self.dst.read_bytes(), b"old")
        self.assertEqual(self.src.read_bytes(), before)

    def test_note_option_unsupported_route(self):
        for extra in ({"view":{"rotations":[90], "bookmarks":[]}},
                      {"preset":"press"}, {"include_notes":"false"}):
            with self.assertRaises(engine.UserError):
                engine.dispatch({**self.request(), "include_notes":False, **extra})
        self.assertFalse(self.dst.exists())


    def test_subset_notes_and_page_order(self):
        p = pikepdf
        with p.Pdf.new() as pdf:
            for width in (200, 300, 400):
                page = pdf.add_blank_page(page_size=(width, 500))
                page.obj.Annots = p.Array([pdf.make_indirect(p.Dictionary(
                    Type=p.Name.Annot, Subtype=p.Name.Text, Rect=p.Array([10,10,20,20])))])
            pdf.save(self.src)
        before = self.src.read_bytes()
        for include in (False, True):
            engine.dispatch({**self.request(), "include_notes":include, "view":{"pages":[3,1]}})
            with p.Pdf.open(self.dst) as pdf:
                self.assertEqual([int(pg.obj.MediaBox[2]) for pg in pdf.pages], [200,400])
                self.assertEqual(sum(len(pg.obj.get("/Annots",[])) for pg in pdf.pages), 2 if include else 0)
        self.assertEqual(self.src.read_bytes(), before)

    def test_subset_link_to_removed_page_blocked(self):
        p = pikepdf
        with p.Pdf.new() as pdf:
            first = pdf.add_blank_page()
            second = pdf.add_blank_page()
            first.obj.Annots = p.Array([pdf.make_indirect(p.Dictionary(Type=p.Name.Annot,
                Subtype=p.Name.Link, Rect=p.Array([10,10,20,20]), Dest=p.Array([second.obj,p.Name.Fit])))])
            pdf.save(self.src)
        self.dst.write_bytes(b"old")
        with self.assertRaises(engine.UserError):
            engine.dispatch({**self.request(), "include_notes":False, "view":{"pages":[1]}})
        self.assertEqual(self.dst.read_bytes(), b"old")


    def test_subset_retains_internal_and_web_links(self):
        p = pikepdf
        with p.Pdf.new() as pdf:
            first = pdf.add_blank_page()
            pdf.add_blank_page()
            third = pdf.add_blank_page()
            first.obj.Annots = p.Array([
                pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Link,
                    Rect=p.Array([10,10,20,20]), Dest=p.Array([third.obj,p.Name.Fit]))),
                pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Link,
                    Rect=p.Array([30,30,40,40]), A=p.Dictionary(S=p.Name.URI, URI=p.String("https://example.org/")))),
                pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Text, Rect=p.Array([50,50,60,60])))
            ])
            pdf.save(self.src)
        before = self.src.read_bytes()
        engine.dispatch({**self.request(), "include_notes":False, "view":{"pages":[1,3]}})
        with p.Pdf.open(self.dst) as pdf:
            annots = pdf.pages[0].obj.Annots
            self.assertEqual(len(annots),2)
            self.assertEqual(annots[0].Dest[0].objgen,pdf.pages[1].obj.objgen)
            self.assertEqual(str(annots[1].A.URI),"https://example.org/")
        self.assertEqual(self.src.read_bytes(),before)

    def test_subset_chained_action_blocked(self):
        p = pikepdf
        with p.Pdf.new() as pdf:
            first = pdf.add_blank_page()
            pdf.add_blank_page()
            first.obj.Annots = p.Array([pdf.make_indirect(p.Dictionary(Type=p.Name.Annot,
                Subtype=p.Name.Link, Rect=p.Array([10,10,20,20]),
                A=p.Dictionary(S=p.Name.URI, URI=p.String("https://example.org/"),
                    Next=p.Dictionary(S=p.Name.URI, URI=p.String("https://example.net/")))))])
            pdf.save(self.src)
        with self.assertRaises(engine.UserError):
            engine.dispatch({**self.request(), "include_notes":True, "view":{"pages":[1]}})
        self.assertFalse(self.dst.exists())


    def test_subset_hidden_action_not_masked_by_links(self):
        p = pikepdf
        with p.Pdf.new() as pdf:
            first = pdf.add_blank_page()
            pdf.add_blank_page()
            first.obj.Annots = p.Array([
                pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Link,
                    Rect=p.Array([10,10,20,20]), Dest=p.Array([first.obj,p.Name.Fit]))),
                pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Link,
                    Rect=p.Array([30,30,40,40]), Dest=p.Array([first.obj,p.Name.Fit])))])
            first.obj.Custom = p.Dictionary(S=p.Name.JavaScript, JS=p.String("void(0)"))
            pdf.save(self.src)
        self.dst.write_bytes(b"old")
        with self.assertRaises(engine.UserError):
            engine.dispatch({**self.request(), "include_notes":True, "view":{"pages":[1]}})
        self.assertEqual(self.dst.read_bytes(),b"old")

    def test_subset_hidden_reference_to_removed_page(self):
        p = pikepdf
        with p.Pdf.new() as pdf:
            first = pdf.add_blank_page()
            second = pdf.add_blank_page()
            first.obj.Custom = second.obj
            pdf.save(self.src)
        with self.assertRaises(engine.UserError):
            engine.dispatch({**self.request(), "include_notes":False, "view":{"pages":[1]}})
        self.assertFalse(self.dst.exists())

    def test_subset_goto_action(self):
        p = pikepdf
        with p.Pdf.new() as pdf:
            first = pdf.add_blank_page()
            pdf.add_blank_page()
            third = pdf.add_blank_page()
            first.obj.Annots = p.Array([pdf.make_indirect(p.Dictionary(Type=p.Name.Annot,
                Subtype=p.Name.Link, Rect=p.Array([10,10,20,20]),
                A=p.Dictionary(S=p.Name.GoTo, D=p.Array([third.obj,p.Name.Fit]))))])
            pdf.save(self.src)
        engine.dispatch({**self.request(), "include_notes":False, "view":{"pages":[1,3]}})
        with p.Pdf.open(self.dst) as pdf:
            self.assertEqual(pdf.pages[0].obj.Annots[0].A.D[0].objgen,pdf.pages[1].obj.objgen)


    def test_rotation_copy_preserves_link_and_note_option(self):
        before = self.note_fixture()
        for include in (False, True):
            req = {**self.request(), "include_notes":include,
                   "view":{"order":[1], "rotations":[90]}}
            engine.dispatch(req)
            with pikepdf.Pdf.open(self.dst) as pdf:
                page = pdf.pages[0]
                self.assertEqual(int(page.obj.Rotate),90)
                self.assertEqual([str(a.Subtype) for a in page.obj.Annots],
                                 ["/Text","/Link"] if include else ["/Link"])
                self.assertEqual(page.obj.Annots[-1].Dest[0].objgen,page.obj.objgen)
        self.assertEqual(self.src.read_bytes(),before)

    def test_rotation_signed_copy_blocked_even_keep_notes(self):
        before = self.note_fixture(signed=True)
        self.dst.write_bytes(b"old")
        with self.assertRaises(engine.UserError):
            engine.dispatch({**self.request(), "include_notes":True,
                             "view":{"rotations":[90]}})
        self.assertEqual(self.dst.read_bytes(),b"old")
        self.assertEqual(self.src.read_bytes(),before)

    def test_rotation_invalid_combinations_blocked(self):
        for view in ({"rotations":[45]}, {"rotations":[90],"pages":[1]},
                     {"rotations":[90],"order":[2]}, {"rotations":[90],"bookmarks":[]}):
            with self.assertRaises(engine.UserError):
                engine.dispatch({**self.request(), "include_notes":False,"view":view})
        self.assertFalse(self.dst.exists())


class SplitTransactionTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.src = self.root / "source.pdf"
        self.output = self.root / "output"
        self.output.mkdir()
        with pikepdf.Pdf.new() as pdf:
            for width in (320, 400, 480):
                pdf.add_blank_page(page_size=(width, 510))
            pdf.save(self.src)
        self.original = self.src.read_bytes()

    def request(self, **fields):
        return dict(action="split", input=str(self.src), output_dir=str(self.output), **fields)

    def test_names_follow_current_page_order(self):
        engine.dispatch(self.request(view=dict(pages=[3, 1, 3], order=[3, 1, 2], rotations=[0, 0, 90]),
                                     split_names=["  Přehled září  ", "Příloha.PDF"]))
        self.assertEqual({name.name for name in self.output.iterdir()}, {"Přehled září.pdf", "Příloha.PDF"})
        for name, width, rotation in (("Přehled září.pdf", 480, 90), ("Příloha.PDF", 400, 0)):
            with pikepdf.Pdf.open(self.output / name) as pdf:
                self.assertEqual(len(pdf.pages), 1)
                self.assertEqual(list(pdf.pages[0].MediaBox), [0, 0, width, 510])
                self.assertEqual(int(pdf.pages[0].obj.get("/Rotate", 0)), rotation)
                self.assertFalse(pdf.check_pdf_syntax())
        self.assertEqual(self.src.read_bytes(), self.original)

    def test_missing_list_keeps_numbered_names(self):
        engine.dispatch(self.request(view=dict(pages=[2])))
        self.assertEqual({name.name for name in self.output.iterdir()}, {"source-strana-002.pdf"})

    def test_named_split_preserves_encryption(self):
        encrypted = self.root / "encrypted.pdf"
        with pikepdf.Pdf.open(self.src) as pdf:
            pdf.save(encrypted, encryption=pikepdf.Encryption(owner="owner-secret", user="read-secret", R=6))
        req = self.request(view=dict(pages=[2]), split_names=["Chráněná strana"])
        engine.dispatch({**req, "input": str(encrypted), "pdf_password": "read-secret"})
        target = self.output / "Chráněná strana.pdf"
        with self.assertRaises(pikepdf.PasswordError):
            pikepdf.Pdf.open(target)
        with pikepdf.Pdf.open(target, password="read-secret") as pdf:
            self.assertTrue(pdf.is_encrypted)
            self.assertEqual(list(pdf.pages[0].MediaBox), [0, 0, 400, 510])

    def test_invalid_names_create_no_files(self):
        for names in (["only one"], ["A", "B", "C"], ["A", 4], ["", "B"], ["A", ".pdf"],
                      ["A", "../outside"], ["A", r"C:\outside"], ["A", "AUX.txt"], ["A", "LPT¹"],
                      ["A", "trailing."], ["A", "unprintable\x00"], ["A", "x"*252],
                      ["PŘÍLOHA", "příloha.PDF"], ["Café", "Cafe\u0301.pdf"]):
            with self.subTest(names=names):
                with self.assertRaises(engine.UserError):
                    engine.dispatch(self.request(view=dict(pages=[1, 2]), split_names=names))
                self.assertFalse(list(self.output.iterdir()))
                self.assertEqual(self.src.read_bytes(), self.original)
        self.assertFalse((self.root / "outside.pdf").exists())

    def test_existing_name_blocks_the_entire_batch(self):
        other = self.output / "PŘÍLOHA.PDF"
        other.write_bytes(b"other document")
        with self.assertRaisesRegex(engine.UserError, "už existuje"):
            engine.dispatch(self.request(view=dict(pages=[1, 2]), split_names=["První", "příloha"]))
        self.assertEqual(list(self.output.iterdir()), [other])
        self.assertEqual(other.read_bytes(), b"other document")

    def test_publication_race_rolls_back_earlier_outputs(self):
        other = self.output / "second.pdf"
        publish = engine.publish_new_file

        def race(pending, target):
            if target == other:
                other.write_bytes(b"other writer")
            return publish(pending, target)

        with patch.object(engine, "publish_new_file", side_effect=race):
            with self.assertRaisesRegex(engine.UserError, "už existuje"):
                engine.dispatch(self.request(view=dict(pages=[1, 2]), split_names=["first", "second"]))
        self.assertEqual(list(self.output.iterdir()), [other])
        self.assertEqual(other.read_bytes(), b"other writer")
        self.assertEqual(self.src.read_bytes(), self.original)


class SplitNameImportTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)

    def importing(self, source):
        return engine.dispatch(dict(action="split_name_import", input=str(source)))

    def test_txt_preserves_user_delimiters_and_encoding(self):
        source = self.root / "České názvy.txt"
        text = "Přehled | Žádost\r\nPříloha"
        for encoding in ("utf-8-sig", "utf-16", "cp1250"):
            with self.subTest(encoding=encoding):
                source.write_bytes(text.encode(encoding))
                self.assertEqual(self.importing(source), dict(split_names_text=text.replace("\r\n", "\n"),
                                                             split_names_literal=False))

    def test_csv_quotes_and_first_column(self):
        source = self.root / "čísla.csv"
        for delimiter in (",", ";", "\t"):
            with self.subTest(delimiter=delimiter):
                source.write_text(f'"A, Příloha"{delimiter}ignorovat\n{delimiter}nepoužít\n"Výkaz; září"{delimiter}99\n',
                                  encoding="utf-8-sig")
                self.assertEqual(self.importing(source), dict(split_names_text="A, Příloha\nVýkaz; září",
                                                             split_names_literal=True))
        source.write_text('"Jméno, pouze jeden sloupec"\nDalší soubor\n', encoding="utf-8")
        self.assertEqual(self.importing(source)["split_names_text"], "Jméno, pouze jeden sloupec\nDalší soubor")

    def book(self, target="/xl/worksheets/start.xml", mode="Internal"):
        from zipfile import ZipFile

        source = self.root / "list.xlsx"
        ns = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"
        ids = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
        relationships = "http://schemas.openxmlformats.org/package/2006/relationships"
        with ZipFile(source, "w") as archive:
            archive.writestr("xl/workbook.xml", f'<workbook xmlns="{ns}" xmlns:r="{ids}"><sheets>'
                             '<sheet name="Start" sheetId="50" r:id="main"/><sheet name="Jiný" sheetId="52" r:id="other"/>'
                             '</sheets></workbook>')
            archive.writestr("xl/_rels/workbook.xml.rels", f'<Relationships xmlns="{relationships}">'
                             f'<Relationship Id="main" Type="{ids}/worksheet" Target="{target}" TargetMode="{mode}"/>'
                             f'<Relationship Id="other" Type="{ids}/worksheet" Target="worksheets/other.xml"/>'
                             '</Relationships>')
            archive.writestr("xl/worksheets/start.xml", f'<worksheet xmlns="{ns}"><sheetData>'
                             '<row><c r="A1" t="s"><v>0</v></c><c r="B1"><v>33</v></c></row>'
                             '<row><c r="B2" t="inlineStr"><is><t>Jiný sloupec</t></is></c></row>'
                             '<row><c r="A3" t="inlineStr"><is><t>Výpis, září</t></is></c></row>'
                             '<row><c r="A4"><v>2026</v></c></row>'
                             '</sheetData></worksheet>')
            archive.writestr("xl/worksheets/other.xml", f'<worksheet xmlns="{ns}"><sheetData>'
                             '<row><c r="A1"><v>999</v></c></row></sheetData></worksheet>')
            archive.writestr("xl/sharedStrings.xml", f'<sst xmlns="{ns}"><si><r><t>Příloha</t></r>'
                             '<r><t xml:space="preserve"> 1</t></r></si></sst>')
        return source

    def test_xlsx_uses_first_sheet_and_column(self):
        for target in ("/xl/worksheets/start.xml", "worksheets/start.xml"):
            source = self.book(target=target)
            before = source.read_bytes()
            self.assertEqual(self.importing(source), dict(split_names_text="Příloha 1\nVýpis, září\n2026",
                                                         split_names_literal=True))
            self.assertEqual(source.read_bytes(), before)

    def test_import_rejects_bad_lists_before_exposing_names(self):
        external = self.book(target="https://example.invalid/book.xml", mode="External")
        with self.assertRaises(engine.UserError):
            self.importing(external)
        bad = self.root / "bad.csv"
        for value in ('"unterminated', '"one\ntwo"\n', "\n  \n"):
            bad.write_text(value, encoding="utf-8")
            with self.assertRaises(engine.UserError):
                self.importing(bad)
