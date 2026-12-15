"""Read-only target probe for export; no overwrite authorization or writes."""
from pathlib import Path
from export_target_guard import TargetChanged
from export_target_protocol import capture_export_approval


def probe_export_target(request):
    if request.get("action") != "export_target_probe":
        raise TargetChanged("invalid_target_action")
    source, output = request.get("input"), request.get("output")
    original = request.get("replace_document") or source
    if (any(not isinstance(v, str) or not v or "\x00" in v
            for v in (source, output, original)) or
            request.get("overwrite") or request.get("replace_source") or
            request.get("export_target") is not None):
        raise TargetChanged("invalid_target_action")
    if Path(output).suffix.lower() != ".pdf":
        raise TargetChanged("invalid_target_action")
    if not Path(source).is_file() or not Path(original).is_file():
        raise TargetChanged("source_unavailable")
    return capture_export_approval(output, protected=(source, original))


def _save_as_check(source):
    """Read-only Save As eligibility, never permission to remove content."""
    import pikepdf
    from export_inventory import PikeGraph, inventory_export_content
    from export_note_filter import NoteFilterError, NotePlan, check_retained_graph

    try:
        # A conversion must not decrypt a working document, even if it
        # opens with an empty password. No password is sent to this probe.
        with pikepdf.Pdf.open(source, attempt_recovery=False) as pdf:
            if pdf.is_encrypted:
                return "encrypted"
            report = inventory_export_content(pdf)
            if any(report[k] for k in (
                    "notes", "note_popups", "widgets", "fields", "signature_fields",
                    "signature_values", "links", "ambiguous_annotations",
                    "unknown_annotations", "protected_annotations", "has_acroform",
                    "has_xfa", "permission_signature", "has_attachments", "action_objects")):
                return "protected"
            if not report["pages"] or report["issues"]:
                return "unverified"
            # Include the trailer and signatures outside the field tree.
            check_retained_graph(pdf.Root, [page.obj for page in pdf.pages], PikeGraph(),
                                 NotePlan(frozenset(), (), 0, 0), extra_roots=(pdf.trailer,))
            return "ok"
    except pikepdf.PasswordError:
        return "encrypted"
    except NoteFilterError as exc:
        return "protected" if str(exc) == "protected_document" else "unverified"
    except (pikepdf.PdfError, OSError, ValueError, RuntimeError):
        return "unverified"


def probe_export_transaction(request):
    """Capture source identity before confirmation, then recheck after target probe."""
    from export_target_protocol import capture_source_approval, approved_source_states
    source = request.get("input")
    original = request.get("replace_document") or source
    # Reuse the established request validation before reading source identities.
    target = probe_export_target(request)
    sources = capture_source_approval(source, original)
    result = {}
    if request.get("save_as_copy") is True:
        # Check the draft AND original between the two identity checks.
        # Never return a usable approval if either check fails.
        for path in dict.fromkeys((source, original)):
            check = _save_as_check(path)
            if check != "ok":
                return {"save_as_check": check}
        result["save_as_check"] = "ok"
    approved_source_states(source, original, sources)
    return {**result, "export_target": target, "export_sources": sources}
