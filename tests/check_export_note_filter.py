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
            # Diagnose differences only on this synthetic fixture. Never
            # log graph tokens from a user's document or the production API.
            from unittest.mock import patch
            import export_note_filter as mod
            import hashlib
            traces = []
            original_digest = mod.retained_digest

            def traced_digest(*args, **kwargs):
                events = []
                class Recorder:
                    def __init__(self):
                        self.inner = hashlib.sha256()
                    def update(self, payload):
                        events.append((payload[:1].decode("ascii"),
                                       payload[9:] if payload[:1] == b"K" else
                                       hashlib.sha256(payload[9:]).hexdigest()[:12]))
                        self.inner.update(payload)
                    def digest(self):
                        return self.inner.digest()
                def factory(*args):
                    return hashlib.sha256(*args) if args else Recorder()
                with patch.object(mod, "sha256", side_effect=factory):
                    result = original_digest(*args, **kwargs)
                traces.append(events)
                return result

            try:
                with patch.object(mod, "retained_digest", side_effect=traced_digest):
                    with stage_export_notes(src) as (out, counts):
                        self.assertEqual(counts, {"notes_removed": 1, "popups_removed": 1})
                        with p.Pdf.open(out) as pdf:
                            self.assertEqual([str(a.Subtype) for a in pdf.pages[0].obj.Annots], ["/Link", "/Widget"])
                            self.assertEqual(str(pdf.Root.AcroForm.Fields[0].V), "value")
            except NoteFilterError:
                if len(traces) == 2:
                    from difflib import SequenceMatcher
                    for op, a0, a1, b0, b1 in SequenceMatcher(None, *traces, autojunk=False).get_opcodes():
                        if op != "equal":
                            print("Synthetic retained graph diff", op, a0, a1, b0, b1,
                                  traces[0][max(0, a0-4):a1+4],
                                  traces[1][max(0, b0-4):b1+4], flush=True)
                raise
            self.assertFalse(out.exists())
            self.assertEqual(file_digest(src), before)


if __name__ == "__main__":
    unittest.main(verbosity=2)
