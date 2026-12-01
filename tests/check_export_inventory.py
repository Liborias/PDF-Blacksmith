"""Run: python tests/check_export_inventory.py (pikepdf optional for core tests)."""
import hashlib
import json
from pathlib import Path
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from export_inventory import classify_annotation, inventory_graph, inventory_export_content


class Node(dict):
    next_id = 1

    def __init__(self, **kwargs):
        super().__init__({"/" + k: v for k, v in kwargs.items()})
        self.ref = (Node.next_id, 0)
        Node.next_id += 1


class Graph:
    def dictionary(self, obj):
        return isinstance(obj, dict)

    def array(self, obj):
        return isinstance(obj, list)

    def mapping(self, obj):
        return obj if self.dictionary(obj) else None

    def name(self, obj):
        return obj if isinstance(obj, str) and obj.startswith("/") else None

    def key(self, obj):
        return getattr(obj, "ref", None)


def mixed_fixture():
    page, second = Node(), Node()
    field = Node(FT="/Tx", T="private field name", V="private field value")
    w1 = Node(Subtype="/Widget", Parent=field, AP=Node(N=Node()))
    w2 = Node(Subtype="/Widget", Parent=field)
    field["/Kids"] = [w1, w2]
    sig = Node(Subtype="/Widget", FT="/Sig", T="signature", V=Node(ByteRange=[0, 1, 2, 3]))
    blank_sig = Node(Subtype="/Widget", FT="/Sig", T="empty signature")
    note = Node(Subtype="/Text", Contents="private note", F=0)
    reply = Node(Subtype="/Highlight", IRT=note, F=4)
    popup = Node(Subtype="/Popup", Parent=note)
    note["/Popup"] = popup
    link = Node(Subtype="/Link", Dest=[second, "/Fit"])
    uri = Node(Subtype="/Link", A=Node(S="/URI", URI="https://invalid.example/private"))
    page["/Annots"] = [w1, sig, blank_sig, note, reply, popup, link, uri,
                       Node(Subtype="/Redact"), Node(Subtype="/Stamp"),
                       Node(Subtype="/FileAttachment", FS=Node(EF=Node())),
                       Node(Subtype="/Sound"), Node(Subtype="/Unknown")]
    second["/Annots"] = [w2]
    root = Node(AcroForm=Node(Fields=[field, sig, blank_sig], XFA=[]),
                Perms=Node(DocMDP=Node()), OpenAction=Node(S="/JavaScript", JS="private script"),
                Pages=Node(Kids=[page, second]))
    return root, [page, second]


class InventoryTests(unittest.TestCase):
    def inspect(self, root, pages, encrypted=False):
        return inventory_graph(root, pages, encrypted, Graph())

    def test_empty(self):
        r = self.inspect(Node(), [Node()])
        self.assertEqual(r["issues"], [])
        self.assertEqual(r["notes"], 0)
        self.assertFalse(r["has_acroform"])

    def test_mixed_and_privacy(self):
        root, pages = mixed_fixture()
        r = self.inspect(root, pages, True)
        for k, expected in {"pages": 2, "notes": 2, "note_popups": 1,
                            "fields": 3, "widgets": 4, "signature_fields": 2,
                            "signature_values": 1, "links": 2,
                            "ambiguous_annotations": 3, "unknown_annotations": 1,
                            "protected_annotations": 7, "missing_widget_appearances": 3}.items():
            self.assertEqual(r[k], expected, k)
        self.assertTrue(all(r[k] for k in ("encrypted", "has_xfa", "has_acroform",
                                           "permission_signature", "has_attachments")))
        self.assertGreaterEqual(r["action_objects"], 2)
        self.assertEqual(r["issues"], [])
        output = json.dumps(r)
        self.assertNotIn("private", output)
        self.assertNotIn("invalid.example", output)
        self.assertEqual(pages[0]["/Annots"][3]["/Contents"], "private note")
        self.assertEqual(root["/AcroForm"]["/Fields"][0]["/V"], "private field value")

    def test_inherited_field_type(self):
        parent = Node(FT="/Ch", T="group")
        child = Node(Subtype="/Widget", T="child", Parent=parent)
        parent["/Kids"] = [child]
        r = self.inspect(Node(AcroForm=Node(Fields=[parent])), [Node(Annots=[child])])
        self.assertEqual((r["fields"], r["widgets"]), (1, 1))
        self.assertEqual(r["issues"], [])

    def test_unsafe_relations(self):
        a, b = Node(Subtype="/Text"), Node(Subtype="/Highlight")
        a["/IRT"], b["/IRT"] = b, a
        orphan = Node(Subtype="/Widget")
        dangling = Node(Subtype="/Popup", Parent=Node(Subtype="/Text"))
        link = Node(Subtype="/Link", Dest=[Node(), "/Fit"], IRT=a)
        field = Node(FT="/Tx")
        field["/Kids"] = [field]
        r = self.inspect(Node(AcroForm=Node(Fields=[field])),
                         [Node(Annots=[a, b, orphan, dangling, link])])
        for issue in ("cyclic_note_reply", "orphan_widget", "dangling_annotation_relation",
                      "ambiguous_popup_parent", "missing_link_target", "mixed_note_relationship",
                      "duplicate_or_cyclic_field"):
            self.assertIn(issue, r["issues"])

    def test_malformed(self):
        r = self.inspect(Node(AcroForm=Node(Fields="bad"), Perms="bad"),
                         [Node(Annots="bad"), Node(Annots=[12, {"/Subtype": "/Text"}])])
        for issue in ("invalid_fields", "invalid_permissions", "invalid_annots",
                      "invalid_annotation", "direct_annotation"):
            self.assertIn(issue, r["issues"])

    def test_classification(self):
        for subtype, expected in [("/Text", "note"), ("/Popup", "popup"),
                                  ("/Stamp", "ambiguous"), ("/FileAttachment", "ambiguous"),
                                  ("/Sound", "ambiguous"), ("/Widget", "protected"),
                                  ("/Link", "protected"), ("/Redact", "protected"),
                                  ("/3D", "protected"), ("/Unknown", "unknown"), (None, "unknown")]:
            self.assertEqual(classify_annotation(subtype), expected)

    def test_real_pdf_reopen(self):
        try:
            import pikepdf as p
        except ImportError:
            self.skipTest("pikepdf runtime unavailable")
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / "fixture.pdf"
            with p.Pdf.new() as pdf:
                page = pdf.add_blank_page()
                field = pdf.make_indirect(p.Dictionary(FT=p.Name.Tx, T="private-name", V="private-value"))
                widget = pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Widget,
                           Rect=p.Array([10, 10, 20, 20]), Parent=field))
                field.Kids = p.Array([widget])
                note = pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Text,
                          Rect=p.Array([20, 20, 30, 30]), Contents="private-note"))
                popup = pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Popup,
                           Rect=p.Array([30, 30, 40, 40]), Parent=note))
                note.Popup = popup
                link = pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Link,
                          Rect=p.Array([40, 40, 50, 50]), Dest=p.Array([page.obj, p.Name.Fit])))
                page.obj.Annots = p.Array([widget, note, popup, link])
                pdf.Root.AcroForm = p.Dictionary(Fields=p.Array([field]))
                pdf.save(path)
            before = hashlib.sha256(path.read_bytes()).digest()
            with p.Pdf.open(path) as pdf:
                r = inventory_export_content(pdf)
                self.assertEqual((r["fields"], r["widgets"], r["notes"], r["note_popups"], r["links"]),
                                 (1, 1, 1, 1, 1))
                self.assertEqual(r["issues"], [])
                self.assertNotIn("private", json.dumps(r))
                self.assertEqual(str(pdf.Root.AcroForm.Fields[0].V), "private-value")
                self.assertEqual(len(pdf.pages[0].obj.Annots), 4)
            self.assertEqual(hashlib.sha256(path.read_bytes()).digest(), before)


if __name__ == "__main__":
    unittest.main(verbosity=2)
