"""Experimental private export staging; not yet connected to transform.

Only ordinary markup candidates are removed. A retained reference, unknown
relationship, signature or encryption blocks a modifying operation. Never
publish to a caller-supplied output path or modify the source document.
"""
from contextlib import contextmanager
from dataclasses import dataclass
from hashlib import sha256
from pathlib import Path
from tempfile import TemporaryDirectory
import shutil

from export_inventory import (PikeGraph, classify_annotation, inventory_graph,
                              MAX_DEPTH, MAX_NODES)


class NoteFilterError(Exception):
    """Fixed error codes, without PDF content or private paths."""


# Restrict outgoing data as well as incoming references. A markup annotation
# with an attachment, action, structure-tree binding or unknown extension is
# not safe to silently discard. Common visual/comment properties only.
NOTE_KEYS = frozenset({
    "/Type", "/Subtype", "/Rect", "/Contents", "/P", "/NM", "/M", "/F",
    "/AP", "/AS", "/Border", "/C", "/T", "/Popup", "/CA", "/RC", "/CreationDate",
    "/IRT", "/Subj", "/RT", "/IT", "/Open", "/Name", "/State",
    "/StateModel", "/DA", "/Q", "/DS", "/CL", "/LE", "/RD", "/BS", "/BE",
    "/IC", "/L", "/LL", "/LLE", "/Cap", "/LLO", "/CP", "/CO",
    "/Vertices", "/QuadPoints", "/InkList", "/Parent",
})


@dataclass(frozen=True)
class NotePlan:
    # Full-document page indices; internal only. Retained indices preserve order.
    removed: frozenset
    keep: tuple
    notes: int
    popups: int


def plan_note_filter(root, pages, encrypted, g, *, include_notes=False, extra_roots=()):
    if type(include_notes) is not bool:
        raise NoteFilterError("invalid_note_option")
    if include_notes:
        return NotePlan(frozenset(), (), 0, 0)
    report = inventory_graph(root, pages, encrypted, g)
    if report["issues"]:
        raise NoteFilterError("inventory_not_safe")
    if not (report["notes"] or report["note_popups"]):
        return NotePlan(frozenset(), (), 0, 0)
    if report["encrypted"] or report["signature_values"] or report["permission_signature"]:
        raise NoteFilterError("protected_document")
    if report["has_xfa"]:
        raise NoteFilterError("xfa_not_supported")
    remove = set()
    keep = []
    for page in pages:
        annots = page.get("/Annots", [])
        retained = []
        for i, annot in enumerate(annots):
            kind = classify_annotation(g.name(annot.get("/Subtype")))
            if kind == "popup":
                parent = annot.get("/Parent")
                kind = ("note" if g.dictionary(parent) and
                        classify_annotation(g.name(parent.get("/Subtype"))) == "note" else "protected")
            if kind != "note":
                retained.append(i)
                continue
            if set(str(k) for k in annot.keys()) - NOTE_KEYS:
                raise NoteFilterError("unsupported_note_properties")
            if "/Parent" in annot and g.name(annot.get("/Subtype")) != "/Popup":
                raise NoteFilterError("unsupported_note_parent")
            if "/P" in annot and g.key(annot.get("/P")) != g.key(page):
                raise NoteFilterError("invalid_note_page")
            check_note_payload(annot, g)
            remove.add(g.key(annot))
        keep.append(tuple(retained))
    if None in remove or len(remove) != report["notes"] + report["note_popups"]:
        raise NoteFilterError("inconsistent_note_plan")
    plan = NotePlan(frozenset(remove), tuple(keep), report["notes"], report["note_popups"])
    # Full graph signature scan before excluding any note subgraph.
    check_retained_graph(root, pages, g, NotePlan(frozenset(), (), 0, 0),
                         extra_roots=extra_roots)
    check_retained_graph(root, pages, g, plan, extra_roots=extra_roots)
    return plan


def check_note_payload(annot, g):
    # Do not follow known annotation/page back-links; relationships are
    # independently checked by the inventory and retained-graph scan.
    pending = [(v, 0) for k, v in annot.items()
               if str(k) not in ("/P", "/Parent", "/IRT", "/Popup")]
    seen = set()
    count = 0
    while pending:
        obj, depth = pending.pop()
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
            if (g.name(mapping.get("/Type")) in ("/Annot", "/Page", "/Pages", "/Catalog", "/Filespec", "/EmbeddedFile", "/Sig", "/DocTimeStamp") or
                    any(k in mapping for k in ("/A", "/AA", "/JS", "/JavaScript", "/EF", "/AF", "/EmbeddedFiles", "/FS", "/ByteRange", "/StructParent", "/StructParents", "/AcroForm"))):
                raise NoteFilterError("protected_note_payload")
            children = list(mapping.values())
        else:
            children = obj
        if len(children) + len(pending) > MAX_NODES:
            raise NoteFilterError("inventory_limit")
        pending.extend((child, depth + 1) for child in children)


def projected_children(mapping, ref, page_keep):
    for name, value in mapping.items():
        if str(name) == "/Annots" and ref in page_keep:
            # Replace only the page's own edge. Any other retained reference
            # to its original array is still traversed, and can block removal.
            yield str(name), [value[i] for i in page_keep[ref]]
        else:
            yield str(name), value


def check_retained_graph(root, pages, g, plan, *, extra_roots=()):
    page_keep = {g.key(page): indices for page, indices in zip(pages, plan.keep)}
    pending = [(obj, 0) for obj in (root, *pages, *extra_roots)]
    seen = set()
    count = 0
    while pending:
        obj, depth = pending.pop()
        ref = g.key(obj)
        if ref in plan.removed:
            raise NoteFilterError("retained_reference_to_note")
        mapping = g.mapping(obj)
        if mapping is None and not g.array(obj) and not isinstance(obj, list):
            continue
        if ref is not None:
            if ref in seen:
                continue
            seen.add(ref)
        count += 1
        if depth > MAX_DEPTH or count > MAX_NODES:
            raise NoteFilterError("inventory_limit")
        if mapping is not None:
            # Also reject a signature found outside the regular field tree.
            if (g.name(mapping.get("/Type")) in ("/Sig", "/DocTimeStamp") or
                    "/ByteRange" in mapping):
                raise NoteFilterError("protected_document")
            children = [v for _, v in projected_children(mapping, ref, page_keep)]
        else:
            children = obj
        if len(children) + len(pending) > MAX_NODES:
            raise NoteFilterError("inventory_limit")
        pending.extend((child, depth + 1) for child in children)


def retained_digest(pdf, g, plan=None):
    """Strict comparison of reachable Root/Info content across object renumbering.

    This is not a PDF validity or visual-equivalence test. Even harmless stream
    or metadata rewrites can cause refusal, intentionally. Do not log the hash.
    """
    from decimal import Decimal
    p = g.p
    page_keep = ({g.key(page.obj): indices for page, indices in zip(pdf.pages, plan.keep)}
                 if plan is not None else {})
    page_refs = {g.key(page.obj) for page in pdf.pages}
    digest = sha256()
    seen = {}
    count = 0
    stream_total = 0

    def emit(tag, value=b""):
        digest.update(tag + len(value).to_bytes(8, "big") + value)

    def walk(obj, depth=0, projected=False):
        nonlocal count, stream_total
        count += 1
        if count > MAX_NODES or depth > MAX_DEPTH:
            raise NoteFilterError("inventory_limit")
        ref = None if projected else g.key(obj)
        if ref is not None:
            if ref in seen:
                emit(b"R", str(seen[ref]).encode())
                return
            seen[ref] = len(seen)
            emit(b"I", str(seen[ref]).encode())
        mapping = g.mapping(obj)
        if mapping is not None:
            stream = isinstance(obj, p.Stream)
            emit(b"S" if stream else b"D")
            raw = None
            empty_flate = False
            if stream:
                length = int(mapping.get("/Length", 0))
                if length < 0 or length > 64 * 1024 * 1024:
                    raise NoteFilterError("stream_limit")
                raw = obj.read_raw_bytes()
                stream_total += len(raw)
                if len(raw) > 64 * 1024 * 1024 or stream_total > 256 * 1024 * 1024:
                    raise NoteFilterError("stream_limit")
                # QPDF drops a redundant FlateDecode on a zero-byte plain
                # stream when saving. Normalize exactly that case only:
                # no payload, no DecodeParms, no external data, no other
                # dictionary attributes. Nonempty streams remain strict.
                empty_flate = (not raw and
                               set(map(str, mapping.keys())) <= {"/Length", "/Filter"} and
                               g.name(mapping.get("/Filter")) == "/FlateDecode")
            for k, v in sorted(mapping.items(), key=lambda pair: str(pair[0])):
                k = str(k)
                if stream and (k == "/Length" or empty_flate and k == "/Filter"):
                    continue
                emit(b"K", k.encode())
                if k == "/Annots" and ref in page_keep:
                    walk([v[i] for i in page_keep[ref]], depth + 1, True)
                elif k == "/Annots" and ref in page_refs:
                    # Compare page annotation arrays by ordered contents rather
                    # than their direct/indirect wrapper representation.
                    walk(v, depth + 1, True)
                else:
                    walk(v, depth + 1)
            if stream:
                emit(b"B", sha256(raw).digest())
            emit(b"E")
        elif g.array(obj) or isinstance(obj, list):
            emit(b"[")
            for value in obj:
                walk(value, depth + 1)
            emit(b"]")
        elif obj is None:
            emit(b"0")
        elif isinstance(obj, bool):
            emit(b"T" if obj else b"F")
        elif isinstance(obj, (int, float, Decimal)):
            emit(b"N", str(Decimal(str(obj)).normalize()).encode())
        elif isinstance(obj, (p.Name, p.String)):
            emit(b"V", obj.unparse())
        else:
            raise NoteFilterError("unsupported_pdf_scalar")

    walk(pdf.Root)
    walk(pdf.trailer.get("/Info"))
    return digest.digest()


def file_digest(path):
    with path.open("rb") as f:
        return sha256_file(f)


def sha256_file(f):
    result = sha256()
    for block in iter(lambda: f.read(1024 * 1024), b""):
        result.update(block)
    return result.digest()


@contextmanager
def stage_export_notes(source, *, password="", include_notes=False):
    """Yield a verified private PDF path and counts; automatically clean up.

    No public destination argument. An unchanged byte copy preserves source
    security properties. Modifying signed/encrypted PDFs is not supported here.
    Caller must not retain this path after the context exits.
    """
    import pikepdf as p
    source = Path(source)
    g = PikeGraph()
    before = file_digest(source)
    with TemporaryDirectory(prefix="blacksmith-notes-") as temp:
        snapshot = Path(temp) / "snapshot.pdf"
        shutil.copyfile(source, snapshot)
        if file_digest(snapshot) != before or file_digest(source) != before:
            raise NoteFilterError("source_changed")
        output = snapshot
        with p.Pdf.open(snapshot, password=password, attempt_recovery=False) as pdf:
            pages = [page.obj for page in pdf.pages]
            plan = plan_note_filter(pdf.Root, pages, pdf.is_encrypted, g,
                                    include_notes=include_notes, extra_roots=(pdf.trailer,))
            if plan.removed:
                if set(str(k) for k in pdf.trailer.keys()) - {
                        "/Root", "/Info", "/Size", "/ID", "/Prev", "/XRefStm",
                        "/Type", "/W", "/Index", "/Length", "/Filter", "/DecodeParms"}:
                    raise NoteFilterError("unsupported_trailer")
                expected = retained_digest(pdf, g, plan)
                for page, indices in zip(pages, plan.keep):
                    if "/Annots" in page and len(indices) != len(page.Annots):
                        page.Annots = p.Array([page.Annots[i] for i in indices])
                output = Path(temp) / "filtered.pdf"
                # Preserve the input's existing compressed streams. A
                # forced uncompressed save can change their raw bytes and
                # filters even when the annotation removal is correct.
                pdf.save(output, compress_streams=True, recompress_flate=False,
                         fix_metadata_version=False)
        if plan.removed:
            with p.Pdf.open(output, attempt_recovery=False) as saved:
                report = inventory_graph(saved.Root, [page.obj for page in saved.pages],
                                         saved.is_encrypted, g)
                if saved.check_pdf_syntax():
                    raise NoteFilterError("postflight_syntax")
                if report["issues"] or report["notes"] or report["note_popups"]:
                    raise NoteFilterError("postflight_inventory")
                if retained_digest(saved, g) != expected:
                    raise NoteFilterError("postflight_retained_graph")
        if file_digest(source) != before:
            raise NoteFilterError("source_changed")
        yield output, {"notes_removed": plan.notes, "popups_removed": plan.popups}
