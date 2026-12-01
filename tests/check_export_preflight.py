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



class PrintNotePreflightTests(unittest.TestCase):
    def request(self, **kw):
        return {"action":"transform", "preset":"print", "include_notes":False, **kw}

    def check(self, pdf, **kw):
        from export_preflight import preflight_print_notes
        return preflight_print_notes(pdf, self.request(**kw), input_unchanged=True)

    def test_print_note_plan_read_only(self):
        import pikepdf as p
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            page.obj.Annots = p.Array([pdf.make_indirect(p.Dictionary(
                Type=p.Name.Annot, Subtype=p.Name.Text, Rect=p.Array([1,1,20,20])))])
            decision, plan = self.check(pdf)
            self.assertEqual(decision.status, "validation_required")
            self.assertEqual(plan.notes, 1)
            self.assertEqual(len(page.obj.Annots), 1)

    def test_print_rejects_other_routes_and_options(self):
        import pikepdf as p
        from export_note_filter import NoteFilterError
        from export_preflight import preflight_print_notes
        with p.Pdf.new() as pdf:
            pdf.add_blank_page()
            for kw in ({"include_notes":True}, {"preset":"press"}, {"view":{"pages":[1]}},
                       {"view":{"rotations":[90]}}, {"clear_signatures":True},
                       {"profile":"fogra51"}, {"color_mode":"gray"}, {"allow_raster":True}):
                with self.subTest(kw=kw), self.assertRaises(NoteFilterError):
                    self.check(pdf, **kw)
            with self.assertRaises(NoteFilterError):
                preflight_print_notes(pdf, self.request(), input_unchanged=False)

    def test_print_rejects_hidden_signature_without_notes(self):
        import pikepdf as p
        from export_note_filter import NoteFilterError
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            page.obj.Custom = p.Dictionary(Type=p.Name.Sig, ByteRange=p.Array([0,1,2,3]))
            with self.assertRaises(NoteFilterError):
                self.check(pdf)

    def test_print_rejects_link_and_unknown_annotation(self):
        import pikepdf as p
        from export_note_filter import NoteFilterError
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            for subtype in ("/Link", "/Stamp", "/Unknown"):
                page.obj.Annots = p.Array([pdf.make_indirect(p.Dictionary(
                    Type=p.Name.Annot, Subtype=p.Name(subtype), Rect=p.Array([1,1,20,20])))])
                with self.subTest(subtype=subtype), self.assertRaises(NoteFilterError):
                    self.check(pdf)

    def test_print_rejects_hidden_graph_and_catalog(self):
        import pikepdf as p
        from export_note_filter import NoteFilterError
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            page.obj.Custom = p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Text)
            with self.assertRaises(NoteFilterError):
                self.check(pdf)
            del page.obj.Custom
            pdf.Root.Names = p.Dictionary()
            with self.assertRaises(NoteFilterError):
                self.check(pdf)

    def test_print_rejects_form_and_encryption(self):
        import pikepdf as p
        from io import BytesIO
        from export_note_filter import NoteFilterError
        with p.Pdf.new() as pdf:
            pdf.add_blank_page()
            pdf.Root.AcroForm = p.Dictionary(Fields=p.Array())
            with self.assertRaises(NoteFilterError):
                self.check(pdf)
            del pdf.Root.AcroForm
            buf = BytesIO()
            pdf.save(buf, encryption=p.Encryption(owner="owner", user="user", R=6))
            buf.seek(0)
            with p.Pdf.open(buf, password="user") as encrypted:
                with self.assertRaises(NoteFilterError):
                    self.check(encrypted)

class RGBNotePreflightTests(unittest.TestCase):
    def check(self, pdf, *, unchanged=True, **kw):
        from export_preflight import preflight_rgb_notes
        request = {"action": "transform", "preset": "digital-small",
                   "include_notes": False, **kw}
        return preflight_rgb_notes(pdf, request, input_unchanged=unchanged)

    def test_rgb_both_presets_read_only(self):
        import pikepdf as p
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            page.obj.Contents = pdf.make_stream(b"0 1 1 0 k 0 0 50 50 re f")
            page.obj.Annots = p.Array([pdf.make_indirect(p.Dictionary(
                Type=p.Name.Annot, Subtype=p.Name.Text, Rect=p.Array([1,1,20,20])))])
            for preset in ("digital-small", "digital-high"):
                decision, plan = self.check(pdf, preset=preset)
                self.assertEqual(decision.status, "validation_required")
                self.assertTrue(decision.filter_notes)
                self.assertEqual(plan.notes, 1)
            self.assertEqual(len(page.obj.Annots), 1)
            self.assertEqual(page.obj.Contents.read_bytes(), b"0 1 1 0 k 0 0 50 50 re f")

    def test_rgb_rejects_noncanonical_requests(self):
        import pikepdf as p
        from export_note_filter import NoteFilterError
        with p.Pdf.new() as pdf:
            pdf.add_blank_page()
            for kw in ({"unchanged": False}, {"include_notes": True},
                       {"include_notes": None}, {"include_notes": 0},
                       {"preset": "print"}, {"preset": "flatten"},
                       {"action": "save"}, {"view": {"pages": [1]}},
                       {"view": {"order": []}}, {"view": {"unknown": 1}},
                       {"view": None}, {"color_mode": "gray"},
                       {"outline": True}, {"profile": "fogra51"},
                       {"custom_icc": "custom.icc"}, {"export": {"image_dpi": 300}},
                       {"clear_signatures": True}, {"decrypt": True},
                       {"allow_raster": True}):
                with self.subTest(kw=kw), self.assertRaises(NoteFilterError):
                    self.check(pdf, **kw)

    def test_rgb_rejects_output_intent_even_without_notes(self):
        import pikepdf as p
        from export_note_filter import NoteFilterError
        with p.Pdf.new() as pdf:
            pdf.add_blank_page()
            pdf.Root.OutputIntents = p.Array()
            with self.assertRaises(NoteFilterError):
                self.check(pdf)

    def test_rgb_rejects_links_forms_and_hidden_signature(self):
        import pikepdf as p
        from export_note_filter import NoteFilterError
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            page.obj.Annots = p.Array([pdf.make_indirect(p.Dictionary(
                Type=p.Name.Annot, Subtype=p.Name.Link, Rect=p.Array([1,1,20,20]),
                Dest=p.Array([page.obj, p.Name.Fit])))])
            with self.assertRaises(NoteFilterError):
                self.check(pdf)
            del page.obj.Annots
            pdf.Root.AcroForm = p.Dictionary(Fields=p.Array())
            with self.assertRaises(NoteFilterError):
                self.check(pdf)
            del pdf.Root.AcroForm
            page.obj.Custom = p.Dictionary(Type=p.Name.Sig, ByteRange=p.Array([0,1,2,3]))
            with self.assertRaises(NoteFilterError):
                self.check(pdf)

    def test_rgb_rejects_hidden_action_and_annotation(self):
        import pikepdf as p
        from export_note_filter import NoteFilterError
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            page.obj.Custom = p.Dictionary(AA=p.Dictionary())
            with self.assertRaises(NoteFilterError):
                self.check(pdf)
            page.obj.Custom = p.Dictionary(Type=p.Name.Annot, Subtype=p.Name.Text)
            with self.assertRaises(NoteFilterError):
                self.check(pdf)

    def test_rgb_and_print_keep_distinct_route_errors(self):
        import pikepdf as p
        from export_preflight import preflight_print_notes
        from export_note_filter import NoteFilterError
        with p.Pdf.new() as pdf:
            pdf.add_blank_page()
            pdf.Root.OutputIntents = p.Array()
            with self.assertRaisesRegex(NoteFilterError, "unsupported_rgb_catalog"):
                self.check(pdf)
            with self.assertRaisesRegex(NoteFilterError, "unsupported_print_catalog"):
                preflight_print_notes(pdf, {"action":"transform", "preset":"print",
                    "include_notes":False}, input_unchanged=True)


class RGBIntentTests(unittest.TestCase):
    def request(self):
        return {"action":"transform", "preset":"digital-high", "include_notes":False}

    def fixture(self, pdf):
        import pikepdf as p
        from PIL import ImageCms
        data = ImageCms.ImageCmsProfile(ImageCms.createProfile("sRGB")).tobytes()
        profile = pdf.make_stream(data, N=3, Alternate=p.Name.DeviceRGB)
        intent = pdf.make_indirect(p.Dictionary(Type=p.Name.OutputIntent, S=p.Name.GTS_PDFX,
                      OutputConditionIdentifier="sRGB", DestOutputProfile=profile))
        pdf.Root.OutputIntents = p.Array([intent])
        return intent, data

    def test_single_rgb_intent_and_print_still_blocked(self):
        import pikepdf as p
        from export_preflight import preflight_rgb_notes, preflight_print_notes, validate_rgb_source_intent
        from export_note_filter import NoteFilterError
        with p.Pdf.new() as pdf:
            pdf.add_blank_page()
            intent, data = self.fixture(pdf)
            self.assertEqual(validate_rgb_source_intent(pdf), data)
            self.assertEqual(preflight_rgb_notes(pdf,self.request(),
                input_unchanged=True)[0].status, "validation_required")
            self.assertEqual(intent.DestOutputProfile.read_bytes(), data)
            with self.assertRaisesRegex(NoteFilterError, "unsupported_print_catalog"):
                preflight_print_notes(pdf, {**self.request(),"preset":"print"}, input_unchanged=True)

    def test_invalid_or_multiple_intents_and_hidden_objects(self):
        import pikepdf as p
        from export_preflight import preflight_rgb_notes
        from export_note_filter import NoteFilterError
        for variant in ("multiple", "bad_header", "bad_tags", "wrong_n", "alternate",
                        "external", "wrong_kind", "hidden_signature"):
            with self.subTest(variant=variant), p.Pdf.new() as pdf:
                page = pdf.add_blank_page()
                intent, data = self.fixture(pdf)
                if variant == "multiple":
                    pdf.Root.OutputIntents.append(intent)
                elif variant == "bad_header":
                    intent.DestOutputProfile.write(b"bad")
                elif variant == "bad_tags":
                    bad = bytearray(data[:132])
                    bad[:4] = len(bad).to_bytes(4,"big")
                    bad[128:132] = b"\x00"*4
                    intent.DestOutputProfile.write(bytes(bad))
                elif variant == "wrong_n":
                    intent.DestOutputProfile.N = 4
                elif variant == "alternate":
                    intent.DestOutputProfile.Alternate = p.Name.DeviceCMYK
                elif variant == "external":
                    intent.DestOutputProfileRef = p.Dictionary()
                elif variant == "wrong_kind":
                    intent.S = p.Name.GTS_PDFA1
                else:
                    page.obj.Custom = p.Dictionary(Type=p.Name.Sig, ByteRange=p.Array([0,1,2,3]))
                with self.assertRaises(NoteFilterError):
                    preflight_rgb_notes(pdf,self.request(),input_unchanged=True)


class BoundedICCStreamTests(unittest.TestCase):
    def test_limit_and_flate_integrity(self):
        import zlib
        from unittest.mock import patch
        import pikepdf as p
        from export_preflight import bounded_icc_bytes
        from export_note_filter import NoteFilterError
        with p.Pdf.new() as pdf, patch("print_profiles.MAX_ICC_BYTES", 1024):
            good = b"x"*1024
            stream = pdf.make_stream(zlib.compress(good), Filter=p.Name.FlateDecode, N=3)
            self.assertEqual(bounded_icc_bytes(stream), good)
            for data in (zlib.compress(b"x"*1025), zlib.compress(good)[:-1],
                         zlib.compress(good)+b"extra", b"invalid"):
                stream = pdf.make_stream(data, Filter=p.Name.FlateDecode, N=3)
                with self.subTest(data=data[:16]), self.assertRaises(NoteFilterError):
                    bounded_icc_bytes(stream)
            self.assertEqual(bounded_icc_bytes(pdf.make_stream(good,N=3)),good)
            with self.assertRaises(NoteFilterError):
                bounded_icc_bytes(pdf.make_stream(b"x"*1025,N=3))


if __name__ == "__main__":
    unittest.main()
