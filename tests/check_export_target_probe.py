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


class SaveAsProbeTests(unittest.TestCase):
    def setUp(self):
        import pikepdf as p
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        root = Path(self.temp.name)
        self.original = root / "original.pdf"
        self.src = root / "working.pdf"
        self.out = root / "copy.pdf"
        self.req = {"action": "export_target_probe", "input": str(self.src),
                    "replace_document": str(self.original), "output": str(self.out),
                    "save_as_copy": True}
        with p.Pdf.new() as pdf:
            pdf.add_blank_page()
            pdf.save(self.original)
        with p.Pdf.new() as pdf:
            for size in [(120, 160), (210, 250)]:
                page = pdf.add_blank_page(page_size=size)
                page.obj.Contents = pdf.make_stream(
                    b"0.4 0.3 0.2 1 k 10 10 30 30 re f 1 0 0 rg 10 50 30 25 re f")
            pdf.save(self.src)

    def test_refusal_precedes_approval_and_never_touches_target(self):
        import engine
        import pikepdf as p
        self.out.write_bytes(b"existing")
        for kind in ("Text", "Link", "Widget", "AcroForm", "Signature", "Timestamp",
                     "Encrypted", "Restricted", "Broken"):
            with self.subTest(kind=kind):
                expected = "protected"
                with p.Pdf.new() as pdf:
                    page = pdf.add_blank_page()
                    options = {}
                    if kind == "AcroForm":
                        pdf.Root.AcroForm = p.Dictionary(Fields=p.Array([]))
                    elif kind == "Widget":
                        widget = pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Widget,
                            FT=p.Name.Tx, T="field", V="keep", Rect=p.Array([1, 1, 10, 10])))
                        page.obj.Annots = p.Array([widget])
                        pdf.Root.AcroForm = p.Dictionary(Fields=p.Array([widget]))
                    elif kind == "Signature":
                        pdf.Root.Perms = p.Dictionary(DocMDP=pdf.make_indirect(p.Dictionary(Type=p.Name.Sig)))
                    elif kind == "Timestamp":
                        pdf.Root.Extra = pdf.make_indirect(p.Dictionary(Type=p.Name.DocTimeStamp))
                    elif kind in ("Encrypted", "Restricted"):
                        options["encryption"] = p.Encryption(owner="owner", user="open" if kind == "Encrypted" else "")
                        expected = "encrypted"
                    elif kind == "Broken":
                        expected = "unverified"
                    else:
                        page.obj.Annots = p.Array([pdf.make_indirect(p.Dictionary(
                            Type=p.Name.Annot, Subtype=p.Name("/" + kind), Rect=p.Array([1, 1, 10, 10])))])
                    pdf.save(self.src, **options)
                if kind == "Broken":
                    self.src.write_bytes(b"invalid")
                source = self.src.read_bytes()
                self.assertEqual(engine.dispatch(self.req), {"save_as_check": expected})
                self.assertEqual(self.src.read_bytes(), source)
                self.assertEqual(self.out.read_bytes(), b"existing")
                # The existing export probe and ordinary Save As remain independent.
                ordinary = engine.dispatch({**self.req, "save_as_copy": False})
                self.assertEqual(set(ordinary), {"export_target", "export_sources"})
                if kind == "Text":
                    other = self.out.with_name("unchanged.pdf")
                    engine.dispatch(dict(action="save_document", input=str(self.src), output=str(other)))
                    self.assertEqual(other.read_bytes(), source)
                    swapped = dict(self.req, input=str(self.original), replace_document=str(self.src))
                    self.assertEqual(engine.dispatch(swapped), {"save_as_check": "protected"})

    def test_changed_source_during_or_after_inspection(self):
        import engine
        from unittest.mock import patch
        approval = engine.dispatch(self.req)
        self.assertEqual(approval.pop("save_as_check"), "ok")
        self.src.write_bytes(self.original.read_bytes())
        with self.assertRaises(engine.UserError):
            engine.dispatch({**self.req, **approval, "action": "transform", "color_mode": "rich_black"})

        def change_during_check(path):
            if path == str(self.src):
                self.src.write_bytes(b"changed")
            return "ok"

        with patch("export_target_probe._save_as_check", side_effect=change_during_check):
            with self.assertRaises(engine.UserError):
                engine.dispatch(self.req)
        self.assertFalse(self.out.exists())

    def test_converted_draft_preserves_order_orientation_and_bookmark(self):
        import os
        import engine
        import pikepdf as p
        before = (self.src.read_bytes(), self.original.read_bytes())
        view = {"order": [2, 1], "rotations": [90, 0],
                "bookmarks": [{"index": 0, "title": "Nová záložka", "page": 1}]}
        for mode in ("gray", "rich_black", "k_cmyk"):
            with self.subTest(mode=mode):
                approval = engine.dispatch(self.req)
                self.assertEqual(approval.pop("save_as_check"), "ok")
                engine.dispatch({**self.req, **approval, "action": "transform", "color_mode": mode,
                                 "view": view, "overwrite": self.out.exists(), "gray": mode == "gray",
                                 "ghostscript": os.environ["BLACKSMITH_TEST_GS"]})
                with p.Pdf.open(self.out) as pdf:
                    sizes = []
                    for page in pdf.pages:
                        x, y, right, top = map(float, page.mediabox)
                        size = (right - x, top - y)
                        sizes.append(size[::-1] if page.obj.get("/Rotate", 0) % 180 else size)
                    self.assertEqual(sizes, [(210, 250), (160, 120)])
                    self.assertEqual(engine.describe_bookmarks(pdf),
                                     [{"title": "Nová záložka", "page": 2, "depth": 0}])
                    if mode == "k_cmyk":
                        self.assertEqual(pdf.Root.OutputIntents[0].DestOutputProfile.N, 4)
                self.assertEqual((self.src.read_bytes(), self.original.read_bytes()), before)
