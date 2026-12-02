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


def probe_export_transaction(request):
    """Capture source identity before confirmation, then recheck after target probe."""
    from export_target_protocol import capture_source_approval, approved_source_states
    source = request.get("input")
    original = request.get("replace_document") or source
    # Reuse the established request validation before reading source identities.
    target = probe_export_target(request)
    sources = capture_source_approval(source, original)
    approved_source_states(source, original, sources)
    return {"export_target": target, "export_sources": sources}
