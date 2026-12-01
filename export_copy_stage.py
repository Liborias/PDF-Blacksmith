"""Experimental adapter for full-document copy export; no public destination.

Not connected to dispatch: callers must prove the original source identity,
effective route and absence of draft edits, and own the final publication.
"""
from contextlib import contextmanager
from pathlib import Path
from tempfile import TemporaryDirectory
import shutil

from export_inventory import inventory_export_content
from export_preflight import decide_export
from export_note_filter import NoteFilterError, file_digest, stage_export_notes


@contextmanager
def stage_full_copy(source, *, expected_digest, include_notes, password=""):
    import pikepdf as p
    if type(expected_digest) is not bytes or len(expected_digest) != 32:
        raise NoteFilterError("invalid_source_identity")
    if type(include_notes) is not bool:
        raise NoteFilterError("invalid_note_option")
    source = Path(source)
    with TemporaryDirectory(prefix="blacksmith-copy-") as temp:
        snapshot = Path(temp) / "source.pdf"
        if file_digest(source) != expected_digest:
            raise NoteFilterError("source_changed")
        shutil.copyfile(source, snapshot)
        if file_digest(snapshot) != expected_digest or file_digest(source) != expected_digest:
            raise NoteFilterError("source_changed")
        with p.Pdf.open(snapshot, password=password, attempt_recovery=False) as pdf:
            report = inventory_export_content(pdf)
            decision = decide_export(report, route="copy", include_notes=include_notes,
                                     input_unchanged=True, all_pages_in_order=True)
        if decision.status == "blocked":
            raise NoteFilterError("preflight_blocked")
        if decision.status == "byte_copy":
            if file_digest(source) != expected_digest:
                raise NoteFilterError("source_changed")
            yield snapshot, {"notes_removed": 0, "popups_removed": 0}
        elif decision.status == "validation_required" and decision.filter_notes:
            with stage_export_notes(snapshot, password=password, include_notes=False) as (output, counts):
                if (counts["notes_removed"] != report["notes"] or
                        counts["popups_removed"] != report["note_popups"]):
                    raise NoteFilterError("preflight_postflight_mismatch")
                if file_digest(source) != expected_digest:
                    raise NoteFilterError("source_changed")
                yield output, counts
        else:
            raise NoteFilterError("unsupported_copy_route")
        # A caller must finish its private preparation before context exit,
        # and must not publish until this final check succeeds.
        if file_digest(source) != expected_digest:
            raise NoteFilterError("source_changed")
