"""Experimental export preflight decisions. No I/O, execution or publication.

A route is derived from effective transform options, not a UI label.
Only byte_copy is a candidate for unchanged output; even that requires
identity of the actual staged input. Other decisions are not authorization.
"""
from dataclasses import dataclass

COUNTS = ("pages", "notes", "note_popups", "widgets", "fields",
          "signature_fields", "signature_values", "links",
          "ambiguous_annotations", "unknown_annotations",
          "protected_annotations", "missing_widget_appearances",
          "action_objects", "named_link_targets")
FLAGS = ("has_acroform", "has_xfa", "permission_signature", "encrypted",
         "has_attachments")
ROUTES = frozenset(("copy", "structural", "rich_black", "pdfwrite", "pdfx", "flatten"))


@dataclass(frozen=True)
class Decision:
    status: str
    route: str
    reasons: tuple
    filter_notes: bool = False


def decide_export(report, *, route, include_notes=False, all_pages_in_order=True,
                  input_unchanged=False, decrypt=False, allow_raster=False):
    """Pure conservative gate for future integration, not a transform wrapper.

    all_pages_in_order means exact identity ordering, not merely equal count.
    input_unchanged means no draft/staging modification of original bytes.
    A full-graph signature scan and postflight are separate requirements.
    """
    def result(status, *reasons, filter_notes=False):
        return Decision(status, route, reasons, filter_notes)

    if (not isinstance(route, str) or route not in ROUTES or
            any(type(v) is not bool for v in (include_notes, all_pages_in_order,
                input_unchanged, decrypt, allow_raster))):
        return Decision("blocked", "invalid", ("invalid_options",))
    if (not isinstance(report, dict) or
            any(type(report.get(k)) is not int or report[k] < 0 for k in COUNTS) or
            any(type(report.get(k)) is not bool for k in FLAGS) or
            not isinstance(report.get("issues"), list) or
            any(not isinstance(i, str) for i in report["issues"]) or
            report["pages"] < 1):
        return result("blocked", "invalid_inventory")
    if decrypt and route != "structural":
        return result("blocked", "invalid_decrypt_route")
    if allow_raster and route != "pdfwrite":
        return result("blocked", "invalid_raster_route")
    notes = bool(report["notes"] or report["note_popups"])
    remove = notes and not include_notes
    if (route == "copy" and all_pages_in_order and input_unchanged and
            not decrypt and (include_notes or (not remove and not report["issues"]
                and not report["unknown_annotations"]))):
        return result("byte_copy", "verify_source_identity")
    if report["issues"]:
        return result("blocked", "inventory_issues")
    if report["signature_values"] or report["permission_signature"]:
        return result("blocked", "signed_modification_unverified")
    if report["encrypted"]:
        return result("blocked", "encrypted_modification_unverified")
    if decrypt:
        return result("blocked", "not_encrypted")
    if report["has_xfa"]:
        return result("blocked", "xfa_unverified")
    if report["unknown_annotations"]:
        return result("blocked", "unknown_annotations")
    protected = any(report[k] for k in ("widgets", "fields", "signature_fields",
        "links", "ambiguous_annotations", "protected_annotations", "action_objects",
        "named_link_targets", "has_acroform", "has_attachments"))
    if not all_pages_in_order:
        return result("blocked", "page_relationships_unverified")
    if not input_unchanged:
        return result("blocked", "draft_identity_unverified")
    if route in ("pdfwrite", "pdfx", "flatten") and protected:
        return result("blocked", "protected_content_conversion_unverified")
    if route == "flatten":
        return result("validation_required", "explicit_flatten_confirmation",
                      "visual_postflight_required", filter_notes=remove)
    if route in ("pdfwrite", "pdfx", "rich_black"):
        if include_notes and notes and route != "rich_black":
            return result("blocked", "note_appearance_unverified")
        reasons = ["conversion_postflight_required"]
        if allow_raster:
            reasons.append("raster_postflight_required")
        return result("validation_required", *reasons, filter_notes=remove)
    if remove:
        return result("validation_required", "private_note_stage_required",
                      "retained_graph_postflight_required", filter_notes=True)
    return result("validation_required", "structural_postflight_required")


def preflight_print_notes(pdf, request, *, input_unchanged):
    """Read-only gate for the first print/rewrite note-filter route.

    Success is permission to prepare a private test conversion only, never
    publication. Caller must independently verify source identity and output.
    """
    from export_note_filter import NoteFilterError
    if (input_unchanged is not True or request.get("action") != "transform"
            or request.get("preset") != "print" or request.get("include_notes") is not False
            or not isinstance(request.get("view", {}), dict)
            or set(request.get("view", {})) & {"pages", "order", "rotations", "bookmarks"}
            or any(request.get(k) for k in ("gray", "outline", "profile", "decrypt", "allow_raster", "clear_signatures"))
            or request.get("color_mode") not in (None, "", "unchanged")):
        raise NoteFilterError("unsupported_print_options")
    return _preflight_pdfwrite_notes(pdf, route="print")


def preflight_rgb_notes(pdf, request, *, input_unchanged):
    """Isolated read-only gate; not authorization to convert or publish."""
    from export_note_filter import NoteFilterError
    if (input_unchanged is not True or not isinstance(request, dict)
            or request.get("action") != "transform"
            or request.get("preset") not in ("digital-small", "digital-high")
            or request.get("include_notes") is not False
            or not isinstance(request.get("view", {}), dict)
            or request.get("view", {})
            or any(request.get(k) for k in ("gray", "outline", "profile", "decrypt",
                "allow_raster", "clear_signatures", "custom_icc", "gray_custom_icc",
                "k_profile", "gray_profile", "export"))
            or request.get("color_mode") not in (None, "", "unchanged")):
        raise NoteFilterError("unsupported_rgb_options")
    return _preflight_pdfwrite_notes(pdf, route="rgb")


def bounded_icc_bytes(stream):
    """Decode only raw or single Flate ICC streams, with an output byte cap."""
    import zlib
    import pikepdf as p
    from print_profiles import MAX_ICC_BYTES
    from export_note_filter import NoteFilterError
    if (not isinstance(stream, p.Stream)
            or set(map(str, stream.stream_dict.keys())) - {"/Length", "/Filter", "/N", "/Alternate"}
            or stream.get("/Filter") not in (None, p.Name.FlateDecode)):
        raise NoteFilterError("unsupported_rgb_source_profile")
    declared = stream.get("/Length")
    if declared is not None and (type(declared) is not int or not 0 < declared <= MAX_ICC_BYTES):
        raise NoteFilterError("unsupported_rgb_source_profile")
    try:
        raw = stream.read_raw_bytes()
        if not 0 < len(raw) <= MAX_ICC_BYTES:
            raise NoteFilterError("unsupported_rgb_source_profile")
        if stream.get("/Filter") is None:
            return raw
        decoder = zlib.decompressobj()
        data = decoder.decompress(raw, MAX_ICC_BYTES + 1)
        if (not 0 < len(data) <= MAX_ICC_BYTES or not decoder.eof
                or decoder.unconsumed_tail or decoder.unused_data):
            raise NoteFilterError("unsupported_rgb_source_profile")
        return data
    except (zlib.error, p.PdfError, OSError) as exc:
        raise NoteFilterError("unsupported_rgb_source_profile") from exc


def validate_rgb_source_intent(pdf):
    """Allow one embedded, usable RGB/CMYK input profile, not external references."""
    from io import BytesIO
    import pikepdf as p
    from PIL import ImageCms
    from export_note_filter import NoteFilterError
    from print_profiles import icc_matches

    intents = pdf.Root.get("/OutputIntents")
    if not isinstance(intents, p.Array) or len(intents) != 1:
        raise NoteFilterError("unsupported_rgb_catalog")
    intent = intents[0]
    allowed = {"/Type", "/S", "/OutputConditionIdentifier", "/OutputCondition",
               "/RegistryName", "/Info", "/DestOutputProfile"}
    if (not isinstance(intent, p.Dictionary) or set(map(str, intent.keys())) - allowed
            or intent.get("/Type") != p.Name.OutputIntent
            or intent.get("/S") != p.Name.GTS_PDFX
            or not isinstance(intent.get("/OutputConditionIdentifier"), p.String)
            or any(k in intent and not isinstance(intent[k], p.String)
                   for k in ("/OutputCondition", "/RegistryName", "/Info"))):
        raise NoteFilterError("unsupported_rgb_source_intent")
    stream = intent.get("/DestOutputProfile")
    data = bounded_icc_bytes(stream)
    n = stream.get("/N")
    if n not in (3, 4):
        raise NoteFilterError("unsupported_rgb_source_profile")
    space, mode, alternate = ((b"RGB ", "RGB", p.Name.DeviceRGB) if n == 3 else
                              (b"CMYK", "CMYK", p.Name.DeviceCMYK))
    if "/Alternate" in stream and stream.Alternate != alternate:
        raise NoteFilterError("unsupported_rgb_source_profile")
    try:
        if (not icc_matches(data, space) or data[20:24] not in (b"XYZ ", b"Lab ")
                or data[12:16] not in ((b"mntr", b"prtr", b"scnr") if n == 3 else (b"prtr",))):
            raise NoteFilterError("unsupported_rgb_source_profile")
        profile = ImageCms.getOpenProfile(BytesIO(data))
        # Test that LCMS can actually construct an input-to-sRGB transform.
        ImageCms.buildTransformFromOpenProfiles(profile, ImageCms.createProfile("sRGB"),
                                                mode, "RGB")
    except (p.PdfError, OSError, ImageCms.PyCMSError, ValueError) as exc:
        raise NoteFilterError("unsupported_rgb_source_profile") from exc
    return data


def _preflight_pdfwrite_notes(pdf, *, route):
    """Shared graph contract; only RGB has a narrow embedded ICC exception."""
    from export_inventory import inventory_export_content, PikeGraph, MAX_DEPTH, MAX_NODES
    from export_note_filter import NoteFilterError, NotePlan, check_retained_graph, plan_note_filter
    report = inventory_export_content(pdf)
    decision = decide_export(report, route="pdfwrite", include_notes=False,
                             all_pages_in_order=True, input_unchanged=True)
    if decision.status != "validation_required":
        raise NoteFilterError(f"{route}_preflight_blocked")
    # Restrict document-level features until they have independent postflight.
    allowed_catalog = {"/Type", "/Pages", "/Lang"}
    if route == "rgb" and "/OutputIntents" in pdf.Root:
        validate_rgb_source_intent(pdf)
        allowed_catalog.add("/OutputIntents")
    if set(map(str, pdf.Root.keys())) - allowed_catalog:
        raise NoteFilterError(f"unsupported_{route}_catalog")
    g = PikeGraph()
    pages = [page.obj for page in pdf.pages]
    check_retained_graph(pdf.Root, pages, g, NotePlan(frozenset(), (), 0, 0),
                         extra_roots=(pdf.trailer,))
    plan = plan_note_filter(pdf.Root, pages, pdf.is_encrypted, g,
                            include_notes=False, extra_roots=(pdf.trailer,))
    # Reject hidden interactive structures and annotations not registered
    # in the page Annots arrays, including direct annotation dictionaries.
    known = {g.key(a) for page in pages for a in page.get("/Annots", [])}
    todo = [(pdf.trailer, 0), (pdf.Root, 0)]
    seen = set()
    count = 0
    forbidden = {"/A", "/AA", "/OpenAction", "/JS", "/JavaScript", "/Next",
                 "/AcroForm", "/XFA", "/EmbeddedFiles", "/EF", "/AF", "/FS",
                 "/StructTreeRoot", "/StructParent", "/StructParents", "/OC",
                 "/OCProperties", "/Dest", "/Dests", "/Outlines"}
    while todo:
        obj, depth = todo.pop()
        mapping = g.mapping(obj)
        if mapping is None and not g.array(obj):
            continue
        ref = g.key(obj)
        if ref is not None:
            if ref in seen:
                continue
            seen.add(ref)
        count += 1
        if depth > MAX_DEPTH or count > MAX_NODES:
            raise NoteFilterError("inventory_limit")
        if mapping is not None:
            if forbidden.intersection(map(str, mapping.keys())):
                raise NoteFilterError(f"unsupported_{route}_graph")
            if g.name(mapping.get("/Type")) == "/Annot" and (ref is None or ref not in known):
                raise NoteFilterError("unregistered_annotation")
            children = list(mapping.values())
        else:
            children = list(obj)
        if len(todo) + len(children) > MAX_NODES:
            raise NoteFilterError("inventory_limit")
        todo.extend((child, depth + 1) for child in children)
    return decision, plan
