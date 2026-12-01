"""Isolated digital RGB conversion; never publishes a public destination."""
from contextlib import contextmanager
from pathlib import Path
from tempfile import TemporaryDirectory
import shutil
import pikepdf as p
from PIL import ImageCms

from export_note_filter import NoteFilterError, file_digest, stage_export_notes
from export_preflight import preflight_rgb_notes
from export_print_stage import geometry, postflight_print_notes
from print_profiles import icc_matches


def postflight_rgb_notes(output, expected):
    # Reuse the established syntax, signature, annotation and geometry checks.
    postflight_print_notes(output, expected)
    reference = ImageCms.ImageCmsProfile(ImageCms.createProfile("sRGB")).tobytes()
    with p.Pdf.open(output, attempt_recovery=False) as pdf:
        if "/OutputIntents" in pdf.Root:
            raise NoteFilterError("rgb_postflight_old_output_intent")
        if any(k in pdf.docinfo for k in ("/GTS_PDFXVersion", "/GTS_PDFXConformance")):
            raise NoteFilterError("rgb_postflight_pdfx_claim")
        for page in pdf.pages:
            cs = page.obj.get("/Resources", {}).get("/ColorSpace", {}).get("/DefaultRGB")
            if (not isinstance(cs, p.Array) or len(cs) != 2 or cs[0] != p.Name.ICCBased
                    or not isinstance(cs[1], p.Stream) or cs[1].get("/N") != 3
                    or cs[1].get("/Alternate") != p.Name.DeviceRGB):
                raise NoteFilterError("rgb_postflight_missing_profile")
            data = cs[1].read_bytes()
            # LCMS-generated sRGB tag table/payload must match our runtime.
            # Header creation timestamp and profile ID can differ between calls.
            if (not icc_matches(data, b"RGB ") or data[12:24] != reference[12:24]
                    or data[128:] != reference[128:]):
                raise NoteFilterError("rgb_postflight_wrong_profile")


@contextmanager
def stage_rgb_notes(source, request, *, expected_digest):
    from engine import transform
    source = Path(source)
    if type(expected_digest) is not bytes or len(expected_digest) != 32:
        raise NoteFilterError("invalid_source_identity")
    with TemporaryDirectory(prefix="blacksmith-rgb-") as temp:
        folder = Path(temp)
        snapshot = folder / "source.pdf"
        if file_digest(source) != expected_digest:
            raise NoteFilterError("source_changed")
        shutil.copyfile(source, snapshot)
        if file_digest(snapshot) != expected_digest or file_digest(source) != expected_digest:
            raise NoteFilterError("source_changed")
        with p.Pdf.open(snapshot, password=request.get("pdf_password", ""),
                        attempt_recovery=False) as pdf:
            _, plan = preflight_rgb_notes(pdf, request, input_unchanged=True)
            expected = geometry(pdf)
        with stage_export_notes(snapshot, password=request.get("pdf_password", ""),
                                include_notes=False) as (clean, counts):
            if counts != {"notes_removed": plan.notes, "popups_removed": plan.popups}:
                raise NoteFilterError("rgb_preflight_mismatch")
            output = folder / "converted.pdf"
            transform(clean, {"action": "transform", "preset": request["preset"],
                              "input": str(clean), "output": str(output), "overwrite": False,
                              "ghostscript": request.get("ghostscript")})
            try:
                postflight_rgb_notes(output, expected)
            except (p.PdfError, OSError) as exc:
                raise NoteFilterError("rgb_postflight_invalid_output") from exc
            if file_digest(source) != expected_digest:
                raise NoteFilterError("source_changed")
            yield output, counts
        if file_digest(source) != expected_digest:
            raise NoteFilterError("source_changed")
