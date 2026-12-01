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
