"""Run from repository root: python tests/check_export_note_filter.py."""
from pathlib import Path
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from check_export_inventory import Node, Graph
from export_note_filter import NoteFilterError, plan_note_filter, stage_export_notes, file_digest


def fixture():
    note = Node(Subtype="/Text", Contents="private", F=0)
    reply = Node(Subtype="/Highlight", IRT=note, F=4)
    popup = Node(Subtype="/Popup", Parent=note)
    note["/Popup"] = popup
    link = Node(Subtype="/Link", A=Node(S="/URI", URI="https://invalid.example"))
    stamp = Node(Subtype="/Stamp")
    page = Node(Annots=[note, link, reply, stamp, popup])
    root = Node(Pages=Node(Kids=[page]))
    return root, page, note, reply, popup, link, stamp


class NoteFilterTests(unittest.TestCase):
    def plan(self, root, page, **kwargs):
        return plan_note_filter(root, [page], kwargs.pop("encrypted", False), Graph(), **kwargs)

    def test_selective_plan(self):
        root, page, note, reply, popup, link, stamp = fixture()
        plan = self.plan(root, page)
        self.assertEqual(plan.removed, frozenset([note.ref, reply.ref, popup.ref]))
        self.assertEqual(plan.keep, ((1, 3),))
        self.assertEqual((plan.notes, plan.popups), (2, 1))
        self.assertEqual(len(page["/Annots"]), 5)

    def test_include_and_noop(self):
        root, page, *_ = fixture()
        self.assertFalse(self.plan(root, page, include_notes=True, encrypted=True).removed)
        self.assertFalse(self.plan(Node(), Node(), encrypted=True).removed)
        with self.assertRaisesRegex(NoteFilterError, "invalid_note_option"):
            self.plan(root, page, include_notes=1)

    def test_retained_references(self):
        for case in ("link", "root", "trailer", "shared_array"):
            with self.subTest(case=case):
                root, page, note, _, _, link, _ = fixture()
                extra = ()
                if case == "link":
                    link["/CustomRef"] = note
                elif case == "root":
                    root["/CustomRef"] = Node(Kids=[note])
                elif case == "trailer":
                    extra = (Node(Info=Node(CustomRef=note)),)
                else:
                    root["/CustomArray"] = page["/Annots"]
                with self.assertRaisesRegex(NoteFilterError, "retained_reference_to_note"):
                    self.plan(root, page, extra_roots=extra)

    def test_protected(self):
        root, page, *_ = fixture()
        with self.assertRaisesRegex(NoteFilterError, "protected_document"):
            self.plan(root, page, encrypted=True)
        root["/Perms"] = Node(DocMDP=Node())
        with self.assertRaisesRegex(NoteFilterError, "protected_document"):
            self.plan(root, page)
        del root["/Perms"]
        root["/AcroForm"] = Node(Fields=[], XFA=[])
        with self.assertRaisesRegex(NoteFilterError, "xfa_not_supported"):
            self.plan(root, page)
        del root["/AcroForm"]
        root["/Other"] = Node(Type="/DocTimeStamp", ByteRange=[0, 1, 2, 3])
        with self.assertRaisesRegex(NoteFilterError, "protected_document"):
            self.plan(root, page)

    def test_unsafe_properties_and_payload(self):
        root, page, note, *_ = fixture()
        note["/FS"] = Node()
        with self.assertRaisesRegex(NoteFilterError, "unsupported_note_properties"):
            self.plan(root, page)
        del note["/FS"]
        note["/P"] = Node()
        with self.assertRaisesRegex(NoteFilterError, "invalid_note_page"):
            self.plan(root, page)
        del note["/P"]
        note["/AP"] = Node(N=Node(EF=Node()))
        with self.assertRaisesRegex(NoteFilterError, "protected_note_payload"):
            self.plan(root, page)

    def test_broken_relations(self):
        root, page, note, reply, *_ = fixture()
        note["/IRT"] = reply
        with self.assertRaisesRegex(NoteFilterError, "inventory_not_safe"):
            self.plan(root, page)

    def test_real_private_stage(self):
        try:
            import pikepdf as p
        except ImportError:
            self.skipTest("pikepdf runtime unavailable")
        with tempfile.TemporaryDirectory() as temp:
            src = Path(temp) / "original.pdf"
            with p.Pdf.new() as pdf:
                page = pdf.add_blank_page()
                def annot(subtype, **kwargs):
                    return pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name(subtype),
                            Rect=p.Array([10, 10, 20, 20]), **kwargs))
                note = annot("/Text", Contents="private note")
                popup = annot("/Popup", Parent=note)
                note.Popup = popup
                link = annot("/Link", Dest=p.Array([page.obj, p.Name.Fit]))
                field = pdf.make_indirect(p.Dictionary(FT=p.Name.Tx, T="name", V="value"))
                widget = annot("/Widget", Parent=field)
                field.Kids = p.Array([widget])
                pdf.Root.AcroForm = p.Dictionary(Fields=p.Array([field]))
                page.obj.Annots = p.Array([note, popup, link, widget])
                pdf.save(src)
            before = file_digest(src)
            with stage_export_notes(src, include_notes=True) as (copy, counts):
                self.assertEqual(file_digest(copy), before)
                self.assertEqual(counts, {"notes_removed": 0, "popups_removed": 0})
            self.assertFalse(copy.exists())
            with stage_export_notes(src) as (out, counts):
                self.assertEqual(counts, {"notes_removed": 1, "popups_removed": 1})
                with p.Pdf.open(out) as pdf:
                    self.assertEqual([str(a.Subtype) for a in pdf.pages[0].obj.Annots], ["/Link", "/Widget"])
                    self.assertEqual(str(pdf.Root.AcroForm.Fields[0].V), "value")
            self.assertFalse(out.exists())
            self.assertEqual(file_digest(src), before)


    def test_real_nonempty_stream_preservation(self):
        try:
            import pikepdf as p
        except ImportError:
            self.skipTest("pikepdf runtime unavailable")
        from export_inventory import PikeGraph
        from export_note_filter import retained_digest
        with tempfile.TemporaryDirectory() as temp:
            src = Path(temp) / "nonempty.pdf"
            content = b"q 0 0 0 rg 10 10 30 30 re f Q"
            with p.Pdf.new() as pdf:
                page = pdf.add_blank_page()
                page.obj.Contents = pdf.make_stream(content)
                note = pdf.make_indirect(p.Dictionary(Type=p.Name.Annot,
                         Subtype=p.Name.Text, Rect=p.Array([10, 10, 20, 20])))
                page.obj.Annots = p.Array([note])
                pdf.save(src)
            before = file_digest(src)
            with p.Pdf.open(src) as pdf:
                raw = pdf.pages[0].obj.Contents.read_raw_bytes()
                filt = str(pdf.pages[0].obj.Contents.get("/Filter"))
            with stage_export_notes(src) as (out, counts):
                self.assertEqual(counts["notes_removed"], 1)
                with p.Pdf.open(out) as pdf:
                    stream = pdf.pages[0].obj.Contents
                    self.assertEqual(stream.read_raw_bytes(), raw)
                    self.assertEqual(stream.read_bytes(), content)
                    self.assertEqual(str(stream.get("/Filter")), filt)
                    g = PikeGraph()
                    expected = retained_digest(pdf, g)
                    stream.write(b"q 0 1 0 rg 10 10 30 30 re f Q")
                    self.assertNotEqual(retained_digest(pdf, g), expected)
            self.assertEqual(file_digest(src), before)


if __name__ == "__main__":
    unittest.main(verbosity=2)
