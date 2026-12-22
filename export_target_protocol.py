"""Versioned JSON bridge for Python-owned target snapshots.

Go transports the opaque snapshot unchanged. No conversion of NTFS file IDs
or nanosecond timestamps through floating point. No publication here.
"""
import re
from export_target_guard import TargetSnapshot, TargetChanged, capture_target, verify_target


def snapshot_payload(snapshot):
    return {"version": 1, "path": snapshot.path,
            "parent": [str(v) for v in snapshot.parent_identity],
            "state": None if snapshot.file_state is None else [str(v) for v in snapshot.file_state],
            "sha256": None if snapshot.digest is None else snapshot.digest.hex()}


def parse_snapshot(payload):
    def invalid():
        raise TargetChanged("invalid_target_snapshot")

    def integers(values, count):
        if not isinstance(values, list) or len(values) != count:
            invalid()
        if any(not isinstance(v, str) or not re.fullmatch(r"-?(0|[1-9][0-9]{0,39})", v)
               or v == "-0" for v in values):
            invalid()
        return tuple(int(v) for v in values)

    if (not isinstance(payload, dict) or set(payload) != {"version", "path", "parent", "state", "sha256"}
            or type(payload["version"]) is not int or payload["version"] != 1
            or not isinstance(payload["path"], str) or not payload["path"]
            or "\x00" in payload["path"]):
        invalid()
    parent = integers(payload["parent"], 2)
    if parent[0] < 0 or parent[1] <= 0:
        invalid()
    if payload["state"] is None:
        if payload["sha256"] is not None:
            invalid()
        state = digest = None
    else:
        state = integers(payload["state"], 6)
        value = payload["sha256"]
        if (state[0] < 0 or state[1] <= 0 or state[2] < 0 or state[3] < 0
                or not isinstance(value, str) or not re.fullmatch(r"[0-9a-f]{64}", value)):
            invalid()
        digest = bytes.fromhex(value)
    return TargetSnapshot(payload["path"], parent, state, digest)


def capture_export_approval(destination, *, protected=()):
    snapshot = capture_target(destination)
    verify_target(destination, snapshot, protected=protected)
    return snapshot_payload(snapshot)


def verify_export_approval(request, *, protected=()):
    if request.get("action") not in ("transform", "print_pdf"):
        raise TargetChanged("invalid_target_action")
    snapshot = parse_snapshot(request.get("export_target"))
    overwrite = request.get("overwrite", False)
    if type(overwrite) is not bool or overwrite != (snapshot.file_state is not None):
        raise TargetChanged("target_approval_mismatch")
    output = request.get("output")
    if not isinstance(output, str) or not output or request.get("replace_source"):
        raise TargetChanged("invalid_target_action")
    return verify_target(output, snapshot, protected=protected)


def capture_source_approval(source, original):
    paths = tuple(dict.fromkeys((source, original)))
    snapshots = [capture_target(path) for path in paths]
    if any(s.file_state is None for s in snapshots):
        raise TargetChanged("source_unavailable")
    return [snapshot_payload(s) for s in snapshots]


def approved_source_states(source, original, payload):
    paths = tuple(dict.fromkeys((source, original)))
    if not isinstance(payload, list) or len(payload) != len(paths):
        raise TargetChanged("invalid_source_snapshot")
    states = tuple(parse_snapshot(item) for item in payload)
    for path, state in zip(paths, states):
        if state.file_state is None:
            raise TargetChanged("invalid_source_snapshot")
        verify_target(path, state)
    return states
