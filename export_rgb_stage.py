"""Isolated digital RGB conversion; never publishes a public destination."""
from contextlib import contextmanager
from pathlib import Path
from tempfile import TemporaryDirectory
import shutil
from hashlib import sha256
import pikepdf as p
from PIL import ImageCms

from export_note_filter import NoteFilterError, file_digest, stage_export_notes
from export_preflight import preflight_rgb_notes, validate_rgb_source_intent, bounded_icc_bytes
from export_print_stage import geometry, postflight_print_notes
from print_profiles import icc_matches
from export_inventory import PikeGraph, MAX_DEPTH, MAX_NODES


def check_rgb_resources(pdf):
    """Conservative scan of reachable explicit color definitions and CMYK paint.

    This is not a full interpreter: unverified inline images and Type3
    fonts are rejected, and named spaces require a local definition.
    """
    g = PikeGraph()
    seen = set()
    todo = [(page.obj, 0) for page in pdf.pages]
    count = 0

    def color(value, depth=0):
        if depth > MAX_DEPTH:
            raise NoteFilterError("rgb_postflight_color_limit")
        if isinstance(value, p.Name):
            if str(value) not in ("/DeviceRGB", "/DeviceGray", "/Pattern"):
                raise NoteFilterError("rgb_postflight_unverified_color_space")
            return
        if not isinstance(value, p.Array) or not len(value):
            raise NoteFilterError("rgb_postflight_unverified_color_space")
        kind = str(value[0])
        if kind == "/ICCBased" and len(value) == 2 and isinstance(value[1], p.Stream):
            profile = value[1]
            n = profile.get("/N")
            if n not in (1, 3) or not icc_matches(bounded_icc_bytes(profile), b"RGB " if n == 3 else b"GRAY"):
                raise NoteFilterError("rgb_postflight_unverified_color_space")
            if "/Alternate" in profile:
                color(profile.Alternate, depth + 1)
        elif kind == "/Indexed" and len(value) == 4:
            color(value[1], depth + 1)
        elif kind == "/Pattern" and len(value) == 2:
            color(value[1], depth + 1)
        elif kind not in ("/CalRGB", "/CalGray") or len(value) != 2:
            raise NoteFilterError("rgb_postflight_unverified_color_space")

    def resources(mapping, *, page):
        # Page resources are inheritable; Form/Pattern scopes are local.
        # Missing local resources cannot authorize an arbitrary alias.
        visited = set()
        for _ in range(MAX_DEPTH + 1):
            if "/Resources" in mapping:
                value = mapping.get("/Resources")
                if not isinstance(value, p.Dictionary):
                    raise NoteFilterError("rgb_postflight_invalid_resources")
                return value
            if not page or "/Parent" not in mapping:
                return p.Dictionary()
            mapping = mapping.get("/Parent")
            if not isinstance(mapping, p.Dictionary):
                raise NoteFilterError("rgb_postflight_invalid_resources")
            ref = g.key(mapping)
            if ref is not None:
                if ref in visited:
                    raise NoteFilterError("rgb_postflight_color_limit")
                visited.add(ref)
        raise NoteFilterError("rgb_postflight_color_limit")

    def check_content(obj, mapping, *, page):
        scope = resources(mapping, page=page)
        spaces = scope.get("/ColorSpace", p.Dictionary())
        if not isinstance(spaces, p.Dictionary):
            raise NoteFilterError("rgb_postflight_invalid_resources")
        for instruction in p.parse_content_stream(obj):
            operator = str(instruction.operator)
            if operator in ("k", "K"):
                raise NoteFilterError("rgb_postflight_cmyk_paint")
            if operator in ("INLINE IMAGE", "BI", "ID", "EI") or getattr(instruction, "iimage", None) is not None:
                raise NoteFilterError("rgb_postflight_inline_image_unverified")
            if operator in ("cs", "CS"):
                args = instruction.operands
                if len(args) != 1 or not isinstance(args[0], p.Name):
                    raise NoteFilterError("rgb_postflight_unverified_color_operand")
                name = str(args[0])
                if name in ("/DeviceRGB", "/DeviceGray", "/Pattern"):
                    color(args[0])
                elif name in ("/DeviceCMYK", "/Separation", "/DeviceN") or name not in spaces:
                    raise NoteFilterError("rgb_postflight_unverified_color_operand")
                else:
                    color(spaces[name])

    while todo:
        obj, depth = todo.pop()
        mapping = g.mapping(obj)
        if mapping is None and not g.array(obj):
            continue
        key = g.key(obj)
        if key is not None:
            if key in seen:
                continue
            seen.add(key)
        count += 1
        if depth > MAX_DEPTH or count > MAX_NODES:
            raise NoteFilterError("rgb_postflight_color_limit")
        if mapping is not None:
            if "/ColorSpace" in mapping:
                spaces = mapping.get("/ColorSpace")
                if isinstance(spaces, p.Dictionary):
                    for definition in spaces.values():
                        color(definition)
                else:
                    color(spaces)
            if mapping.get("/S") == p.Name.Transparency and "/CS" in mapping:
                color(mapping.get("/CS"))
            if mapping.get("/Subtype") == p.Name.Type3:
                raise NoteFilterError("rgb_postflight_type3_unverified")
            is_page = mapping.get("/Type") == p.Name.Page
            is_form = isinstance(obj, p.Stream) and mapping.get("/Subtype") == p.Name.Form
            is_pattern = mapping.get("/PatternType") == 1
            if is_pattern and not isinstance(obj, p.Stream):
                raise NoteFilterError("rgb_postflight_invalid_pattern")
            if is_page or is_form or is_pattern:
                check_content(obj, mapping, page=is_page)
            children = list(mapping.values())
        else:
            children = list(obj)
        if len(todo) + len(children) > MAX_NODES:
            raise NoteFilterError("rgb_postflight_color_limit")
        todo.extend((child, depth + 1) for child in children)


def source_profile_identity(pdf):
    if "/OutputIntents" not in pdf.Root:
        return None
    return sha256(validate_rgb_source_intent(pdf)).digest()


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
            data = bounded_icc_bytes(cs[1])
            # LCMS-generated sRGB tag table/payload must match our runtime.
            # Header creation timestamp and profile ID can differ between calls.
            if (not icc_matches(data, b"RGB ") or data[12:24] != reference[12:24]
                    or data[128:] != reference[128:]):
                raise NoteFilterError("rgb_postflight_wrong_profile")
        check_rgb_resources(pdf)


@contextmanager
def stage_rgb_notes(source, request, *, expected_digest, include_message=False, progress=None):
    from engine import transform

    progress_options = {"progress": progress} if progress is not None else {}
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
            profile_identity = source_profile_identity(pdf)
        with stage_export_notes(snapshot, password=request.get("pdf_password", ""),
                                include_notes=False) as (clean, counts):
            if counts != {"notes_removed": plan.notes, "popups_removed": plan.popups}:
                raise NoteFilterError("rgb_preflight_mismatch")
            with p.Pdf.open(clean, attempt_recovery=False) as filtered:
                if source_profile_identity(filtered) != profile_identity:
                    raise NoteFilterError("rgb_source_profile_changed")
            output = folder / "converted.pdf"
            message = transform(clean, {"action": "transform", "preset": request["preset"],
                              "input": str(clean), "output": str(output), "overwrite": False,
                              "ghostscript": request.get("ghostscript")}, **progress_options)
            try:
                postflight_rgb_notes(output, expected)
            except (p.PdfError, OSError) as exc:
                raise NoteFilterError("rgb_postflight_invalid_output") from exc
            if file_digest(source) != expected_digest:
                raise NoteFilterError("source_changed")
            yield (output, counts, message) if include_message else (output, counts)
        if file_digest(source) != expected_digest:
            raise NoteFilterError("source_changed")
