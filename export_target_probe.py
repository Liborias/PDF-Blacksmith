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
