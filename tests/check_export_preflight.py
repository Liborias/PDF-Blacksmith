"""Policy regression tests; real fixture is mandatory in Windows CI."""
import json
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from export_preflight import decide_export
from export_inventory import inventory_graph, inventory_export_content
from check_export_inventory import Node, Graph, mixed_fixture


class PreflightTests(unittest.TestCase):
    def report(self, **kw):
        report = inventory_graph(Node(), [Node()], False, Graph())
        report.update(kw)
        return report

    def decide(self, report=None, **kw):
        options = dict(route="copy", input_unchanged=True)
        options.update(kw)
        return decide_export(self.report() if report is None else report, **options)

    def test_exact_copy(self):
        for key in ("encrypted", "permission_signature", "has_xfa"):
            self.assertEqual(self.decide(self.report(**{key: True}),
                                         include_notes=True).status, "byte_copy")
        self.assertEqual(self.decide().status, "byte_copy")
        self.assertEqual(self.decide(input_unchanged=False).status, "blocked")
        self.assertEqual(self.decide(all_pages_in_order=False).status, "blocked")

    def test_notes(self):
        r = self.report(notes=1, note_popups=1, widgets=1, fields=1, has_acroform=True)
        d = self.decide(r)
        self.assertEqual(d.status, "validation_required")
        self.assertTrue(d.filter_notes)
        self.assertEqual(self.decide(r, include_notes=True).status, "byte_copy")
        self.assertEqual(self.decide(r, route="pdfwrite").status, "blocked")

    def test_protected(self):
        for key in ("widgets", "fields", "signature_fields", "links",
                    "ambiguous_annotations", "protected_annotations", "action_objects",
                    "named_link_targets", "has_acroform", "has_attachments"):
            for route in ("pdfwrite", "pdfx", "flatten"):
                value = True if key.startswith("has_") else 1
                with self.subTest(key=key, route=route):
                    self.assertEqual(self.decide(self.report(**{key: value}),
                                                 route=route).status, "blocked")

    def test_signed_encrypted_and_invalid(self):
        for key in ("signature_values", "permission_signature", "encrypted", "has_xfa"):
            value = 1 if key == "signature_values" else True
            for route in ("structural", "rich_black", "pdfwrite", "pdfx", "flatten"):
                self.assertEqual(self.decide(self.report(**{key: value}),
                                             route=route).status, "blocked")
        for r in ({}, self.report(issues=["malformed"]), self.report(notes=True),
                  self.report(unknown_annotations=1), self.report(pages=0)):
            self.assertEqual(self.decide(r).status, "blocked")
        self.assertEqual(self.decide(route="unrecognized").status, "blocked")
        self.assertEqual(self.decide(include_notes="false").status, "blocked")

    def test_conversion_and_preset_catalog(self):
        presets = json.loads((Path(__file__).resolve().parents[1] /
                              "export_presets.json").read_text(encoding="utf-8"))
        self.assertEqual(len(presets), 10)
        for preset in presets:
            mode = preset.get("mode")
            route = ("pdfx" if preset.get("pdfx") else
                     {"copy": "copy", "flatten": "flatten", "rewrite": "pdfwrite",
                      "cmyk": "pdfwrite", "rgb": "pdfwrite", None: "structural"}[mode])
            for include in (False, True):
                d = self.decide(route=route, include_notes=include)
                self.assertEqual(d.status, "byte_copy" if route == "copy" else "validation_required")
        self.assertIn("explicit_flatten_confirmation", self.decide(route="flatten").reasons)
        self.assertIn("raster_postflight_required", self.decide(route="pdfwrite", allow_raster=True).reasons)
        self.assertEqual(self.decide(route="copy", decrypt=True).status, "blocked")
        self.assertEqual(self.decide(route="structural", decrypt=True).status, "blocked")
        self.assertEqual(self.decide(self.report(notes=1), route="pdfx", include_notes=True).status, "blocked")

    def test_mixed_inventory(self):
        root, pages = mixed_fixture()
        report = inventory_graph(root, pages, True, Graph())
        self.assertEqual(self.decide(report, include_notes=True).status, "byte_copy")
        self.assertEqual(self.decide(report).status, "blocked")

    def test_real_pdf(self):
        try:
            import pikepdf as p
        except ImportError:
            self.skipTest("pikepdf runtime unavailable")
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            note = pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Text,
                          Rect=p.Array([10, 10, 20, 20]), Contents="private"))
            link = pdf.make_indirect(p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Link,
                          Rect=p.Array([20, 20, 30, 30]), Dest=p.Array([page.obj, p.Name.Fit])))
            page.obj.Annots = p.Array([note, link])
            report = inventory_export_content(pdf)
            self.assertEqual(report["issues"], [])
            self.assertTrue(self.decide(report).filter_notes)
            self.assertEqual(self.decide(report, route="pdfwrite").status, "blocked")
            self.assertEqual(len(page.obj.Annots), 2)


if __name__ == "__main__":
    unittest.main()
