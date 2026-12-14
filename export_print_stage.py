"""Private print conversion; publication belongs to the outer transaction."""
from contextlib import contextmanager
from pathlib import Path
from tempfile import TemporaryDirectory
import shutil
import math
import pikepdf as p
from export_inventory import inventory_export_content
from export_note_filter import NoteFilterError, NotePlan, check_retained_graph, file_digest, stage_export_notes
from export_inventory import PikeGraph
from export_preflight import preflight_print_notes

def geometry(pdf):
    result = []
    for page in pdf.pages:
        boxes = tuple(tuple(float(v) for v in getattr(page, k)) for k in
                      ("mediabox", "cropbox", "trimbox", "bleedbox", "artbox"))
        unit = float(page.obj.get("/UserUnit", 1))
        rotation = int(page.obj.get("/Rotate", 0)) % 360
        if not math.isfinite(unit) or unit <= 0 or rotation % 90:
            raise NoteFilterError("invalid_geometry")
        if any(len(b) != 4 or not all(map(math.isfinite,b)) or b[2]<=b[0] or b[3]<=b[1] for b in boxes):
            raise NoteFilterError("invalid_geometry")
        result.append((boxes, unit, rotation))
    return tuple(result)

def postflight_print_notes(output, expected):
    with p.Pdf.open(output, attempt_recovery=False) as pdf:
        report = inventory_export_content(pdf)
        if pdf.check_pdf_syntax() or report["issues"] or pdf.is_encrypted:
            raise NoteFilterError("print_postflight_syntax")
        if any(report[k] for k in ("notes","note_popups","widgets","fields","links",
                 "protected_annotations","ambiguous_annotations","unknown_annotations",
                 "action_objects","has_acroform","has_attachments","permission_signature")):
            raise NoteFilterError("print_postflight_annotations")
        check_retained_graph(pdf.Root, [page.obj for page in pdf.pages], PikeGraph(),
                             NotePlan(frozenset(), (), 0, 0), extra_roots=(pdf.trailer,))
        actual = geometry(pdf)
        if len(actual)!=len(expected):
            raise NoteFilterError("print_postflight_page_count")
        for (ab,au,ar),(eb,eu,er) in zip(actual,expected):
            if ar!=er or abs(au-eu)>0.00001 or any(abs(a-e)>0.01 for x,y in zip(ab,eb) for a,e in zip(x,y)):
                raise NoteFilterError("print_postflight_geometry")

@contextmanager
def stage_print_notes(source, request, *, expected_digest, include_message=False, progress=None):
    """engine.transform runs only on filtered private bytes."""
    from engine import transform

    progress_options = {"progress": progress} if progress is not None else {}
    source = Path(source)
    if type(expected_digest) is not bytes or len(expected_digest)!=32:
        raise NoteFilterError("invalid_source_identity")
    with TemporaryDirectory(prefix="blacksmith-print-") as temp:
        folder = Path(temp)
        snapshot = folder / "source.pdf"
        if file_digest(source)!=expected_digest:
            raise NoteFilterError("source_changed")
        shutil.copyfile(source,snapshot)
        if file_digest(snapshot)!=expected_digest or file_digest(source)!=expected_digest:
            raise NoteFilterError("source_changed")
        with p.Pdf.open(snapshot,password=request.get("pdf_password",""),attempt_recovery=False) as pdf:
            _,plan=preflight_print_notes(pdf,request,input_unchanged=True)
            expected=geometry(pdf)
        with stage_export_notes(snapshot,password=request.get("pdf_password",""),include_notes=False) as (clean,counts):
            if counts != {"notes_removed":plan.notes,"popups_removed":plan.popups}:
                raise NoteFilterError("print_preflight_mismatch")
            output=folder/"converted.pdf"
            # Whitelist the effective print preset; no external output/options.
            message = transform(clean, {"action":"transform","preset":"print","input":str(clean),
                              "output":str(output),"overwrite":False,
                              "ghostscript":request.get("ghostscript")}, **progress_options)
            try:
                postflight_print_notes(output,expected)
            except (p.PdfError, OSError) as exc:
                raise NoteFilterError("print_postflight_invalid_output") from exc
            if file_digest(source)!=expected_digest:
                raise NoteFilterError("source_changed")
            yield (output, counts, message) if include_message else (output, counts)
        if file_digest(source)!=expected_digest:
            raise NoteFilterError("source_changed")
