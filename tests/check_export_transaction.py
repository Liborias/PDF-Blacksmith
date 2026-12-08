import os
import tempfile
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
