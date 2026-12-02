"""Read-only, conservative export inventory. No PDF changes or action execution.

Counts describe the whole opened document, not a selected page range. An
ordinary markup subtype is a note *candidate*, not proof of authorship.
The result is intentionally limited to counts, flags and fixed issue codes.
"""
from collections import Counter

NOTE_TYPES = frozenset({
    "/Text", "/FreeText", "/Line", "/Square", "/Circle", "/Polygon",
    "/PolyLine", "/Highlight", "/Underline", "/Squiggly", "/StrikeOut",
    "/Caret", "/Ink",
})
AMBIGUOUS_TYPES = frozenset({"/Stamp", "/FileAttachment", "/Sound"})
PROTECTED_TYPES = frozenset({
    "/Widget", "/Link", "/Redact", "/Screen", "/Movie", "/3D",
    "/RichMedia", "/Projection", "/PrinterMark", "/TrapNet", "/Watermark",
})
FIELD_TYPES = frozenset({"/Tx", "/Btn", "/Ch", "/Sig"})
ACTION_TYPES = frozenset({
    "/JavaScript", "/Launch", "/URI", "/GoTo", "/GoToR", "/GoToE",
    "/SubmitForm", "/ResetForm", "/ImportData", "/Hide", "/Named",
    "/Sound", "/Movie", "/Rendition", "/SetOCGState",
})
MAX_NODES = 200000
MAX_DEPTH = 64


class PikeGraph:
    """Small adapter; importing this module does not require the PDF runtime."""
    def __init__(self):
        import pikepdf
        self.p = pikepdf

    def dictionary(self, obj):
        return isinstance(obj, self.p.Dictionary)

    def array(self, obj):
        return isinstance(obj, self.p.Array)

    def mapping(self, obj):
        if isinstance(obj, self.p.Stream):
            return obj.stream_dict
        return obj if self.dictionary(obj) else None

    def name(self, obj):
        return str(obj) if isinstance(obj, self.p.Name) else None

    def key(self, obj):
        return tuple(obj.objgen) if getattr(obj, "is_indirect", False) else None


def classify_annotation(subtype):
    if subtype in NOTE_TYPES:
        return "note"
    if subtype == "/Popup":
        return "popup"
    if subtype in AMBIGUOUS_TYPES:
        return "ambiguous"
    if subtype in PROTECTED_TYPES:
        return "protected"
    return "unknown"


def inventory_export_content(pdf):
    """Inspect an already opened pikepdf.Pdf; never save or mutate it."""
    return inventory_graph(pdf.Root, [page.obj for page in pdf.pages],
                           pdf.is_encrypted, PikeGraph())


def inventory_graph(root, pages, encrypted, g):
    counts = Counter(dict(pages=len(pages), notes=0, note_popups=0,
                          widgets=0, fields=0, signature_fields=0,
                          signature_values=0, links=0, ambiguous_annotations=0,
                          unknown_annotations=0, protected_annotations=0,
                          missing_widget_appearances=0, action_objects=0,
                          named_link_targets=0))
    issues = set()
    annotations = {}
    classes = {}
    field_widgets = set()
    page_keys = {g.key(page) for page in pages}
    page_keys.discard(None)

    def key(obj, issue):
        ref = g.key(obj)
        if ref is None:
            issues.add(issue)
        return ref

    def items(obj, issue):
        if not g.array(obj):
            issues.add(issue)
            return ()
        if len(obj) > MAX_NODES:
            issues.add("inventory_limit")
            return ()
        return obj

    def subtype(obj):
        return g.name(obj.get("/Subtype"))

    # Collect page-level annotations before checking cross-references.
    for page in pages:
        if "/Annots" not in page:
            continue
        for annot in items(page.get("/Annots"), "invalid_annots"):
            if not g.dictionary(annot):
                issues.add("invalid_annotation")
                continue
            ref = key(annot, "direct_annotation")
            if ref is None:
                counts["unknown_annotations"] += 1
                continue
            if ref in annotations:
                issues.add("duplicate_annotation")
                continue
            annotations[ref] = annot
            classes[ref] = classify_annotation(subtype(annot))
            if len(annotations) >= MAX_NODES:
                issues.add("inventory_limit")
                break
        if "inventory_limit" in issues:
            break

    def related(annot, relation):
        obj = annot.get(relation)
        ref = g.key(obj) if g.dictionary(obj) else None
        if ref is None or ref not in annotations:
            issues.add("dangling_annotation_relation")
            return None
        return ref

    replies = {}
    for ref, annot in annotations.items():
        kind = classes[ref]
        if kind == "popup":
            parent = related(annot, "/Parent")
            if parent is not None and classes[parent] == "note":
                counts["note_popups"] += 1
            else:
                counts["protected_annotations"] += 1
                issues.add("ambiguous_popup_parent")
            if parent is not None and g.key(annotations[parent].get("/Popup")) != ref:
                issues.add("inconsistent_popup_relation")
        elif kind == "note":
            counts["notes"] += 1
        elif kind == "ambiguous":
            counts["ambiguous_annotations"] += 1
        elif kind == "unknown":
            counts["unknown_annotations"] += 1
        else:
            counts["protected_annotations"] += 1
        if "/Popup" in annot:
            target = related(annot, "/Popup")
            if target is not None and (classes[target] != "popup" or
                                       g.key(annotations[target].get("/Parent")) != ref):
                issues.add("inconsistent_popup_relation")
        if "/IRT" in annot:
            target = related(annot, "/IRT")
            if target is not None:
                replies[ref] = target
                if kind != "note" or classes[target] != "note":
                    issues.add("mixed_note_relationship")
        if subtype(annot) == "/Widget":
            counts["widgets"] += 1
            ap = annot.get("/AP")
            if not g.dictionary(ap) or ap.get("/N") is None:
                counts["missing_widget_appearances"] += 1
        if subtype(annot) == "/Link":
            counts["links"] += 1
            action = annot.get("/A")
            dest = annot.get("/Dest")
            if g.dictionary(action) and g.name(action.get("/S")) == "/GoTo":
                dest = action.get("/D")
                if dest is None:
                    issues.add("missing_link_target")
            if dest is not None:
                if g.array(dest):
                    if not len(dest) or g.key(dest[0]) not in page_keys:
                        issues.add("missing_link_target")
                elif not g.dictionary(dest):
                    # Named destinations are deliberately not resolved here.
                    counts["named_link_targets"] += 1
                else:
                    issues.add("invalid_link_target")

    # Directed reply chains only. Popup <-> Parent is normally reciprocal.
    checked = set()
    for ref in replies:
        chain = set()
        while ref in replies and ref not in checked:
            if ref in chain:
                issues.add("cyclic_note_reply")
                break
            chain.add(ref)
            ref = replies[ref]
        checked.update(chain)

    acro = root.get("/AcroForm")
    has_acroform = acro is not None
    xfa = False
    if has_acroform and not g.dictionary(acro):
        issues.add("invalid_acroform")
    elif g.dictionary(acro):
        xfa = "/XFA" in acro
        fields = items(acro.get("/Fields"), "invalid_fields")
        stack = [(field, None, None, 0) for field in fields]
        seen = set()
        while stack:
            field, parent, inherited, depth = stack.pop()
            if depth > MAX_DEPTH or len(seen) >= MAX_NODES:
                issues.add("inventory_limit")
                break
            if not g.dictionary(field):
                issues.add("invalid_field")
                continue
            ref = key(field, "direct_field")
            if ref is None:
                continue
            if ref in seen:
                issues.add("duplicate_or_cyclic_field")
                continue
            seen.add(ref)
            if (parent is None and "/Parent" in field or
                    parent is not None and g.key(field.get("/Parent")) != parent):
                issues.add("inconsistent_field_parent")
            ft = g.name(field.get("/FT")) if "/FT" in field else inherited
            widget = subtype(field) == "/Widget"
            if widget:
                field_widgets.add(ref)
            kids = items(field.get("/Kids"), "invalid_field_kids") if "/Kids" in field else ()
            subfields = []
            for child in kids:
                # A widget-only child inherits the field; a merged widget
                # with its own field name/type is walked as a field node.
                if (g.dictionary(child) and subtype(child) == "/Widget"
                        and not any(k in child for k in ("/T", "/FT", "/Kids"))):
                    child_ref = key(child, "direct_widget")
                    if child_ref is None:
                        continue
                    if child_ref in seen:
                        issues.add("duplicate_or_cyclic_field")
                    seen.add(child_ref)
                    field_widgets.add(child_ref)
                    if g.key(child.get("/Parent")) != ref:
                        issues.add("inconsistent_field_parent")
                else:
                    subfields.append(child)
            if subfields:
                if widget or len(subfields) != len(kids):
                    issues.add("mixed_field_children")
                if ft == "/Sig" and "/V" in field:
                    issues.add("nonterminal_signature_value")
                stack.extend((child, ref, ft, depth + 1) for child in subfields)
            else:
                counts["fields"] += 1
                if ft not in FIELD_TYPES:
                    issues.add("unknown_field_type")
                if ft == "/Sig":
                    counts["signature_fields"] += 1
                    value = field.get("/V")
                    if g.dictionary(value):
                        counts["signature_values"] += 1
                    elif value is not None:
                        issues.add("invalid_signature_value")
    page_widgets = {ref for ref, annot in annotations.items() if subtype(annot) == "/Widget"}
    if page_widgets - field_widgets:
        issues.add("orphan_widget")
    if field_widgets - page_widgets:
        issues.add("widget_without_page")

    perms = root.get("/Perms")
    permission_signature = False
    if perms is not None:
        if not g.dictionary(perms):
            issues.add("invalid_permissions")
        else:
            permission_signature = any(k in perms for k in ("/DocMDP", "/UR", "/UR3"))

    # Scan reachable dictionaries and array references, including stream
    # dictionaries, but never read stream bytes, execute actions or open links.
    # Normal PDF graph cycles are allowed; field/reply cycles are checked above.
    pending = [(root, 0)]
    visited = set()
    nodes = 0
    attachments = False
    while pending:
        obj, depth = pending.pop()
        mapping = g.mapping(obj)
        array = g.array(obj)
        if mapping is None and not array:
            continue
        ref = g.key(obj)
        if ref is not None:
            if ref in visited:
                continue
            visited.add(ref)
        nodes += 1
        if depth > MAX_DEPTH or nodes > MAX_NODES:
            issues.add("inventory_limit")
            break
        if mapping is not None:
            if (any(k in mapping for k in ("/A", "/AA", "/OpenAction", "/JavaScript"))
                    or g.name(mapping.get("/S")) in ACTION_TYPES):
                counts["action_objects"] += 1
            attachments |= any(k in mapping for k in ("/EmbeddedFiles", "/EF", "/AF"))
            children = mapping.values()
        else:
            children = obj
        # Bound queued work as well as visited nodes.
        if len(children) > MAX_NODES or len(pending) + len(children) > MAX_NODES:
            issues.add("inventory_limit")
            break
        pending.extend((child, depth + 1) for child in children)

    return {**counts, "has_acroform": has_acroform, "has_xfa": xfa,
            "permission_signature": permission_signature, "encrypted": bool(encrypted),
            "has_attachments": attachments, "issues": sorted(issues)}
