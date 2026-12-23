"""Run from the repo root. Set BLACKSMITH_TEST_GS to the Ghostscript executable.

python tests/check_print_pdf.py -v
python tests/check_print_pdf.py --reference ../ui/testdata/print_pdf_v1 --output-dir ../new-result
"""

import argparse
from base64 import b64decode
from contextlib import closing
from copy import deepcopy
from hashlib import sha256
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

import pikepdf as p
import pypdfium2 as pdfium
from PIL import Image

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))
sys.path.insert(0, str(ROOT / "tests"))

import engine
from check_print_pixels import check_pixels, fixture
from color_conversion import gray_gamma_icc
from print_pdf_plan import conversion_options
from proof import ProofError

REFERENCE = ROOT / "testdata" / "print_pdf_v1"
SOURCE_SHA = "28bc1766bc7aa4b6d01d2851cdbcf4f16f736caf54e4ab9678bf7de6d9ebc281"


def digest(path):
    return sha256(path.read_bytes()).hexdigest()


def run_engine(request):
    process = subprocess.run([sys.executable, str(ROOT / "engine.py"), "--export-progress"],
                             input=json.dumps(request), encoding="utf-8", capture_output=True,
                             timeout=120, check=True)
    events = [json.loads(line.removeprefix("export-progress ")) for line in process.stderr.splitlines()
              if line.startswith("export-progress ")]
    return json.loads(process.stdout), events


def ghostscript():
    return os.environ.get("BLACKSMITH_TEST_GS") or shutil.which("gs") or shutil.which("gswin64c")


def run_reference(reference, folder):
    """Drive the same two separate stdin/stdout operations as the Win32 caller."""
    source = reference.resolve() / "source.pdf"
    plan = json.loads((reference / "request.json").read_text(encoding="utf-8"))
    before = digest(source)
    if before != SOURCE_SHA or before != plan["source_sha256"]:
        raise AssertionError("Wrong reference source")
    folder.mkdir(parents=True, exist_ok=False)
    output = folder.resolve() / "print.pdf"
    probe = dict(action="export_target_probe", input=str(source), replace_document=str(source), output=str(output))
    approval, _ = run_engine(probe)
    if approval["status"] != "ok" or approval["view"]["export_target"]["state"] is not None:
        raise AssertionError(approval)
    request = dict(probe, action="print_pdf", print_plan=plan, ghostscript=ghostscript(), **approval["view"])
    result, events = run_engine(request)
    if result["status"] != "ok" or digest(source) != before:
        raise AssertionError(result)
    if (events[0]["stage"] != "prepare" or events[-1]["stage"] != "save"
            or dict(stage="verify", done=2, total=2) not in events):
        raise AssertionError(events)
    with p.open(output, attempt_recovery=False) as pdf, pdfium.PdfDocument(output) as reader:
        if len(pdf.pages) != 2 or pdf.check_pdf_syntax() or "/AcroForm" in pdf.Root:
            raise AssertionError("Invalid output structure")
        profile = pdf.Root.OutputIntents[0].DestOutputProfile
        data = profile.read_bytes()
        gamma = gray_gamma_icc(2.2)
        if profile.N != 1 or data[:24] != gamma[:24] or data[36:] != gamma[36:]:
            raise AssertionError("Expected the embedded Gray Gamma 2.2 curve")
        if any(isinstance(obj, p.Stream) and obj.get("/Subtype") == p.Name.Image for obj in pdf.objects):
            raise AssertionError("Unexpected raster image")
        for i, page in enumerate(pdf.pages):
            with closing(reader[i]) as opened, closing(opened.get_textpage()) as text:
                digits = sorted(c for c in text.get_text_bounded() if c.isdigit())
            ops = {str(op) for _, op in p.parse_content_stream(page)}
            if ("/Annots" in page.obj or "INLINE IMAGE" in ops or not ops.intersection(("re", "m"))
                    or not ops.intersection(("Tj", "TJ")) or digits != list(("1234", "5")[i])):
                raise AssertionError((digits, ops))
    return dict(result=result, source_before=before, source_after=digest(source),
                output=str(output), sha256=digest(output), progress=events)


def single_plan(source, size=(240, 160), pages=(1, 2)):
    box = [0, 0, *size]
    cell = dict(rotation=0, crop=box, bounds_pt=box, destination_pt=box,
                clip_pt=box, scale=1, matrix=[1, 0, 0, 1, 0, 0])
    return dict(version=1, source_sha256=digest(source), paper_pt=list(size), grid=[1, 1],
                forms=True, notes=True, conversion=dict(mode="unchanged", allow_raster=False),
                sheets=[[dict(cell, page=page)] for page in pages])


class PrintPDFTests(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name)
        self.source = self.root / "working.pdf"
        shutil.copyfile(REFERENCE / "source.pdf", self.source)
        self.other = self.root / "original.pdf"
        self.output = self.root / "result.pdf"
        self.plan = json.loads((REFERENCE / "request.json").read_text(encoding="utf-8"))
        self.plan["conversion"] = dict(mode="unchanged", allow_raster=False)

    def request(self, original=None, **extra):
        probe = dict(action="export_target_probe", input=str(self.source), output=str(self.output),
                     replace_document=str(original or self.source))
        return dict(probe, **engine.dispatch(probe), action="print_pdf", overwrite=self.output.exists(),
                    ghostscript=ghostscript(), print_plan=deepcopy(self.plan), **extra)

    def reject(self, request):
        before = self.source.read_bytes()
        old = self.output.read_bytes() if self.output.exists() else None
        response = json.loads(engine.respond(json.dumps(request))[0])
        self.assertEqual(response["status"], "error", response)
        self.assertEqual(before, self.source.read_bytes())
        self.assertEqual(old, self.output.read_bytes() if self.output.exists() else None)
        self.assertFalse(list(self.root.glob("pdftisk-*")))

    def test_reference_from_real_process(self):
        run_reference(REFERENCE, self.root / "reference")

    def test_preview_version_only_on_successful_print_page(self):
        request = dict(action="print_page", input=str(self.source), ghostscript=ghostscript(),
                       view=dict(page=1, pixels=720))
        view = engine.dispatch(request)
        self.assertIs(type(view["print_plan_version"]), int)
        self.assertEqual(view["print_plan_version"], 1)
        self.assertTrue(b64decode(view["image"]).startswith(b"\x89PNG"))
        self.assertNotIn("print_plan_version", engine.dispatch(dict(request, action="screen")))

    def test_unchanged_imposes_crop_without_double_rotation_or_extra_cells(self):
        self.output.write_bytes(b"approved old target")
        engine.dispatch(self.request())
        with p.open(self.output) as pdf:
            self.assertEqual(len(pdf.pages), 2)
            for page, side in zip(pdf.pages, self.plan["sheets"]):
                objects = page.Resources.XObject
                self.assertEqual(sum(name.startswith("/Cell") for name in objects.keys()), len(side))
                ops = [(list(args), str(op)) for args, op in p.parse_content_stream(page)]
                matrices = [list(map(float, ops[j-1][0])) for j, (args, op) in enumerate(ops)
                            if op == "Do" and str(args[0]).startswith("/Cell")]
                self.assertEqual(len(matrices), len(side))
                for i, cell in enumerate(side):
                    form = objects[f"/Cell{i}"]
                    self.assertNotIn("/Matrix", form)
                    self.assertEqual(list(form.BBox), cell["crop"])
                    self.assertIn(b"1 0 0 rg", form.read_bytes())
                    for a, b in zip(matrices[i], cell["matrix"]):
                        self.assertAlmostEqual(a, b)
                self.assertNotIn("/Annots", page.obj)
        self.assertEqual(digest(self.source), SOURCE_SHA)

    def test_reordered_subset_and_real_print_content(self):
        fixture(self.source)
        original = digest(self.source)
        self.plan = single_plan(self.source, pages=(2, 1))
        for forms in (False, True):
            for notes in (False, True):
                with self.subTest(forms=forms, notes=notes):
                    self.plan.update(forms=forms, notes=notes)
                    engine.dispatch(self.request())
                    engine.run_ghostscript(ghostscript(), self.root, [
                        "-q", "-sDEVICE=png16m", "-r72", "-sOutputFile=check-%d.png", "-f", self.output.name])
                    for i, number in enumerate((2, 1), 1):
                        with Image.open(self.root / f"check-{i}.png") as image:
                            check_pixels(image, forms, notes, page=number)
                    with p.open(self.output) as pdf:
                        self.assertNotIn("/AcroForm", pdf.Root)
                        self.assertNotIn("/Annots", pdf.pages[1].obj)
                        self.assertEqual(len(pdf.pages[1].Resources.XObject), 2 + forms + notes)
                    self.assertEqual(original, digest(self.source))

    def test_custom_clip_unit_rotation_and_trim(self):
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            page.MediaBox = [-50, -20, 200, 400]
            page.CropBox = [-20, 10, 100, 210]
            page.TrimBox = [0, 40, 90, 150]
            page.UserUnit = 2.5
            page.Rotate = 90
            page.Contents = pdf.make_stream(b"0 g 10 80 10 10 re f")
            pdf.save(self.source)
        self.plan = single_plan(self.source, (300, 240), (1,))
        self.plan["sheets"][0][0].update(rotation=90, crop=[-20, 10, 100, 210],
            destination_pt=[-100, -30, 400, 270], matrix=[0, -2.5, 2.5, 0, -125, 220])
        engine.dispatch(self.request())
        with p.open(self.output) as pdf:
            sheet = pdf.pages[0]
            self.assertEqual(list(sheet.Resources.XObject.Cell0.BBox), [-20, 10, 100, 210])
            self.assertIn(b"0 0 300 240 re W n\n0 -2.5 2.5 0 -125 220 cm", sheet.Contents.read_bytes())

    def test_rich_black_and_existing_color(self):
        with p.Pdf.new() as pdf:
            page = pdf.add_blank_page(page_size=(120, 100))
            page.Contents = pdf.make_stream(b".5 .5 .5 1 k 0 0 50 50 re f 1 0 0 rg 60 0 50 50 re f")
            pdf.save(self.source)
        self.plan = single_plan(self.source, (120, 100), (1,))
        self.plan["conversion"]["mode"] = "rich_black"
        engine.dispatch(self.request())
        with p.open(self.output) as pdf:
            form = pdf.pages[0].Resources.XObject.Cell0
            ops = {str(op): list(args) for args, op in p.parse_content_stream(form)}
            self.assertEqual(ops["k"], [0, 0, 0, 1])
            self.assertEqual(ops["rg"], [1, 0, 0])

    def test_k_cmyk_uses_profile_and_verified_sheets(self):
        # Offline CI substitutes a real local CMYK profile for the ECI download.
        data = (Path(ghostscript()).parent.parent / "iccprofiles" / "default_cmyk.icc").read_bytes()
        self.plan["conversion"] = dict(mode="k_cmyk", gray_profile="gamma18", k_profile="fogra51",
                                       allow_raster=False, proof_dpi=75)
        with (patch("engine.get_profile", return_value=(data, "test CMYK", "TEST")) as lookup,
              patch("print_pdf_stage.profile_entry", return_value={"sha256": sha256(data).hexdigest()}),
              patch("engine.verify_k_output", wraps=engine.verify_k_output) as verify):
            message = engine.dispatch(self.request())
            lookup.assert_called_once_with("fogra51", "")
            self.assertEqual(verify.call_args.args[2:5], (2, 75, 600))
            self.assertIn("Gray Gamma 1.8", message)
        with p.open(self.output) as pdf:
            self.assertEqual(pdf.Root.OutputIntents[0].DestOutputProfile.read_bytes(), data)
            self.assertIn("k", [str(op) for _, op in p.parse_content_stream(pdf.pages[0])])

    def test_custom_gray_uses_verified_bytes_and_active_options(self):
        profile = self.root / "gray.icm"
        profile.write_bytes(gray_gamma_icc(1.8))
        colors = dict(mode="gray", gray_profile="custom", gray_custom_icc=str(profile), icc_sha256=digest(profile),
                      allow_raster=True, proof_dpi=75, repair_dpi=300)
        self.plan["conversion"] = colors
        with (patch("engine.repair_k_pages") as repair,
              patch("engine.verify_k_output", wraps=engine.verify_k_output) as verify):
            engine.dispatch(self.request())
            self.assertEqual(verify.call_args.args[2:5], (2, 75, 300))
            self.assertTrue(verify.call_args.args[5]["allow_raster"])
            repair.assert_not_called()
        with p.open(self.output) as pdf:
            self.assertEqual(pdf.Root.OutputIntents[0].DestOutputProfile.read_bytes(), profile.read_bytes())
        request = self.request()
        profile.write_bytes(gray_gamma_icc(2.2))
        self.reject(request)
        # Substitution after the path was selected, including an invalid profile with a correct hash.
        rgb = (Path(ghostscript()).parent.parent / "iccprofiles" / "default_rgb.icc").read_bytes()
        for data in (rgb, rgb[:16] + b"GRAY" + rgb[20:128] + bytes(len(rgb) - 128)):
            profile.write_bytes(data)
            colors["icc_sha256"] = digest(profile)
            self.reject(self.request())

    def test_inactive_fields_bad_profiles_and_raster(self):
        gray = dict(mode="gray", gray_profile="automatic", allow_raster=False, proof_dpi=150)
        for colors in ({}, dict(mode="unknown", allow_raster=False), dict(gray, mode="unchanged"),
                       dict(gray, mode="rich_black"), dict(gray, mode="k_cmyk"),
                       dict(gray, mode="k_cmyk", k_profile="custom"),
                       dict(gray, mode="k_cmyk", k_profile="fogra51", allow_raster=True, repair_dpi=300),
                       dict(gray, allow_raster=True), dict(gray, allow_raster=1), dict(gray, repair_dpi=600),
                       dict(gray, proof_dpi=150.0), dict(gray, proof_dpi=120), dict(gray, gray_profile="custom"),
                       dict(gray, gray_profile="rgb"), dict(gray, gray_custom_icc="file.icc")):
            with self.subTest(colors=colors):
                self.plan["conversion"] = colors
                self.reject(self.request())
        self.assertEqual(conversion_options(gray)["export"]["repair_dpi"], 600)

    def test_reject_plan_or_approval_mismatch_without_fallback(self):
        self.output.write_bytes(b"keep")
        base = self.request()
        for k in ("print_plan", "export_sources", "export_target"):
            self.reject({key: value for key, value in base.items() if key != k})
        for changes in (dict(action="transform", preset="export"), dict(overwrite=False),
                        dict(view={}), dict(allow_raster=True), dict(clear_signatures=True)):
            self.reject(dict(base, **changes))
        for change in (dict(version=True), dict(version=2), dict(source_sha256="0" * 64), dict(forms=1),
                       dict(notes="yes"), dict(grid=[1, 2]), dict(grid=[2.0, 2]), dict(grid=[5, 5]),
                       dict(paper_pt=[1e20, 100]), dict(sheets=[]), dict(sheets=[[]]), dict(pdf_password="secret")):
            self.reject(dict(base, print_plan=dict(self.plan, **change)))

    def test_malformed_geometry_grid_and_page_numbers(self):
        self.output.write_bytes(b"keep")
        for change in (dict(page=True), dict(page=0), dict(page=6), dict(page=1), dict(rotation=45),
                       dict(crop=[0, 0, 400, 600]), dict(bounds_pt=[0, 0, 1, 1]),
                       dict(clip_pt=[0, 0, 1, 1]), dict(destination_pt=[1, 1, 2, 2]),
                       dict(scale=True), dict(scale=float("nan")), dict(matrix=[0] * 6),
                       dict(matrix=[0, -1, 1, 0, float("inf"), 0])):
            with self.subTest(change=change):
                request = self.request()
                request["print_plan"]["sheets"][-1][0].update(change)
                self.reject(request)
        first, last = self.plan["sheets"]
        for sides in ([first[:-1], last], [first + last], [first[::-1], last], [last, first]):
            self.reject(dict(self.request(), print_plan=dict(self.plan, sheets=sides)))

    def test_signatures_xfa_and_unreliable_appearances(self):
        self.output.write_bytes(b"keep")
        for problem in ("field", "permissions", "nested", "xfa", "missing", "stale", "needs_appearance"):
            with self.subTest(problem=problem), p.open(REFERENCE / "source.pdf") as pdf:
                widget = pdf.Root.AcroForm.Fields[0]
                signature = p.Dictionary(Type=p.Name.Sig, ByteRange=[0, 1, 2, 3])
                if problem == "field":
                    widget.FT, widget.V = p.Name.Sig, signature
                elif problem == "permissions":
                    pdf.Root.Perms = p.Dictionary(DocMDP=signature)
                elif problem == "nested":
                    pdf.Root.Extra = p.Dictionary(Hidden=signature)
                elif problem == "xfa":
                    pdf.Root.AcroForm.XFA = pdf.make_stream(b"")
                    self.plan["forms"] = False
                elif problem == "missing":
                    del widget.AP
                elif problem == "stale":
                    widget.AS = p.Name.Off
                else:
                    pdf.Root.AcroForm.NeedAppearances = True
                pdf.save(self.source)
                self.plan["source_sha256"] = digest(self.source)
                self.reject(self.request())
                self.plan["forms"] = True

    def test_encrypted_source_permission_and_password(self):
        for allowed in (False, True):
            permissions = p.Permissions(print_highres=allowed)
            with p.open(REFERENCE / "source.pdf") as pdf:
                pdf.save(self.source, encryption=p.Encryption(owner="owner", user="open", allow=permissions))
            self.plan["source_sha256"] = digest(self.source)
            request = self.request(pdf_password="open")
            self.reject(dict(request, pdf_password="incorrect-password"))
            if not allowed:
                self.reject(request)
            else:
                reply, events = run_engine(request)
                self.assertEqual(reply["status"], "ok", reply)
                self.assertNotIn("open", json.dumps([reply, events]))
                self.assertEqual(digest(self.source), self.plan["source_sha256"])

    def test_guard_draft_original_target_and_cancellation(self):
        for change in ("draft", "original", "target", "cancel", "marker"):
            with self.subTest(change=change):
                for path in (self.source, self.other):
                    shutil.copyfile(REFERENCE / "source.pdf", path)
                self.output.write_bytes(b"keep")
                marker = self.root / "cancel"
                request = self.request(original=self.other, cancel_file=str(marker))

                def interrupt(stage, done, total):
                    if stage == "save":
                        if change == "cancel":
                            return False
                        if change == "marker":
                            marker.touch()
                        else:
                            {"draft": self.source, "original": self.other, "target": self.output}[change].write_bytes(b"changed")

                with self.assertRaises((engine.UserError, ProofError)):
                    engine.dispatch(request, progress=interrupt)
                for key, path in (("draft", self.source), ("original", self.other)):
                    self.assertEqual(digest(path), sha256(b"changed").hexdigest() if key == change else SOURCE_SHA)
                self.assertEqual(self.output.read_bytes(), b"changed" if change == "target" else b"keep")
                self.assertFalse(list(self.root.glob("pdftisk-*")))

    def test_blank_sheet_is_valid_and_repair_requires_consent(self):
        with p.Pdf.new() as pdf:
            pdf.add_blank_page(page_size=(120, 100))
            page = pdf.add_blank_page(page_size=(120, 100))
            page.Contents = pdf.make_stream(b"0 g 10 5 100 90 re f")
            pdf.save(self.source)
        self.plan = single_plan(self.source, (120, 100))
        self.plan["conversion"] = dict(mode="gray", gray_profile="automatic", allow_raster=False, proof_dpi=75)
        engine.dispatch(self.request())
        # Simulate one bad spot plate. The retry uses the real Ghostscript repair and check.
        verify = engine.verify_plates
        for consent in (False, True):
            hit = [True]

            def first_hit(*args, **kwargs):
                if hit:
                    hit.pop()
                    raise engine.PlateError({2: {"Spot"}})
                return verify(*args, **kwargs)

            with (patch("engine.verify_plates", side_effect=first_hit),
                  patch("engine.repair_k_pages", wraps=engine.repair_k_pages) as repair):
                if not consent:
                    self.reject(self.request())
                    repair.assert_not_called()
                else:
                    self.plan["conversion"].update(allow_raster=True, repair_dpi=300)
                    engine.dispatch(self.request())
                    self.assertEqual(repair.call_args.args[2:], ([2], 300))
                    with p.open(self.output) as pdf:
                        self.assertFalse(pdf.pages[0].get_images())
                        self.assertTrue(pdf.pages[1].get_images())

    def test_changed_source_and_signed_original_are_blocked(self):
        self.output.write_bytes(b"keep")
        request = self.request()
        with self.source.open("ab") as stream:
            stream.write(b"\n% another revision")
        self.reject(request)
        self.reject(self.request())
        self.plan["source_sha256"] = digest(self.source)
        with p.open(self.source) as pdf:
            pdf.Root.Perms = p.Dictionary(DocMDP=p.Dictionary(Type=p.Name.Sig, ByteRange=[0, 1, 2, 3]))
            pdf.save(self.other)
        self.reject(self.request(original=self.other))

    def test_cancel_during_ghostscript_progress(self):
        self.plan["conversion"] = dict(mode="gray", gray_profile="automatic", allow_raster=False, proof_dpi=75)
        with self.assertRaisesRegex(ProofError, "zrušen"):
            engine.dispatch(self.request(), progress=lambda stage, done, total: (stage, done) != ("convert", 1))
        self.assertFalse(self.output.exists())
        self.assertFalse(list(self.root.glob("pdftisk-*")))

    def test_invalid_result_never_published(self):
        self.output.write_bytes(b"keep")
        self.plan["conversion"] = dict(mode="rich_black", allow_raster=False)
        for sizes in ([], [(420, 297)], [(420, 297)] * 2):
            def broken(_, private, **kwargs):
                with p.Pdf.new() as pdf:
                    for size in sizes:
                        pdf.add_blank_page(page_size=size)
                    pdf.save(private["output"])
            with patch("engine.transform", side_effect=broken):
                self.reject(self.request())


if __name__ == "__main__":
    if "--reference" in sys.argv:
        args = argparse.ArgumentParser(description=__doc__)
        args.add_argument("--reference", type=Path, required=True)
        args.add_argument("--output-dir", type=Path, required=True)
        config = args.parse_args()
        print(json.dumps(run_reference(config.reference, config.output_dir), indent=2))
    else:
        unittest.main()
