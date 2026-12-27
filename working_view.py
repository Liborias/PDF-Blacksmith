"""Project page-local visibility without writing to the editable PDF."""

from contextlib import contextmanager
from io import BytesIO

import pikepdf as pdf


@contextmanager
def hidden_paints(document, page, tokens):
    if not tokens:
        yield
        return
    from object_edit import draws, group_backings
    from text_edit import instruction, pikepdf_operators

    hidden = set(tokens)
    contents = page.obj.get("/Contents")
    operators = pikepdf_operators(page)
    candidates = list(draws(page, operators))
    hidden.update(back.token for token, back in group_backings(page, operators, candidates).items()
                  if token in hidden)
    for item in candidates:
        if item.token not in hidden:
            continue
        # Preserve normalized operator numbers, clip paths and graphics state.
        if item.kind == "path":
            operators[item.end-1] = instruction("n")
        else:
            paint = item.end-3 if item.mask else item.end-1
            operators[paint] = instruction("MP", pdf.Name.PBHiddenPaint)

    annotations = page.obj.get("/Annots", ())
    flags = []
    try:
        if contents is not None:
            page.obj.Contents = document.make_stream(pdf.unparse_content_stream(operators))
        for number, annot in enumerate(annotations, 1):
            if -number in hidden and isinstance(annot, pdf.Dictionary) and annot.get("/Subtype") == pdf.Name.Widget:
                old = annot.get("/F")
                flags.append((annot, old))
                annot.F = int(old or 0) | 2
        yield
    finally:
        if contents is not None:
            page.obj.Contents = contents
        for annot, old in flags:
            if old is None:
                del annot["/F"]
            else:
                annot.F = old


def copy_view_catalog(document, sample):
    for key in ("/OutputIntents", "/OCProperties"):
        if value := document.Root.get(key):
            sample.Root[key] = sample.copy_foreign(document.make_indirect(value))


def working_page(document, number, tokens):
    data = BytesIO()
    with pdf.Pdf.new() as sample:
        sample.add_pages_from(document, [number-1], forms="preserve", outlines="ignore")
        copy_view_catalog(document, sample)
        with hidden_paints(sample, sample.pages[0], tokens):
            sample.save(data, fix_metadata_version=False)
    return data.getvalue()


def check_text_projection(page, selected, hidden):
    """Nested text IDs depend on the original traversal of Form instances."""
    if selected and hidden:
        from object_edit import ObjectError, draws
        from text_edit import pikepdf_operators

        operators = pikepdf_operators(page)
        if (any(part.get("token", 0) > len(operators) for part in selected)
                and any(item.kind == "form" and item.token in hidden for item in draws(page, operators))):
            raise ObjectError("Pro vnořený text se skrytou skupinou je dostupný obrys přesunu.")


def paint_anchors(page):
    """Identify unchanged, unambiguous paints after an edit shifts operator numbers."""
    from collections import defaultdict
    from object_edit import draws, movable_widgets
    from text_edit import pikepdf_operators, positions

    operators = pikepdf_operators(page)
    anchors = defaultdict(list)
    if len(operators) > 180_000:
        return anchors
    for item in draws(page, operators):
        paint = pdf.unparse_content_stream(operators[item.first:item.end])
        anchors[(item.kind, item.matrix, paint)].append(item.token)
    for index, geometry in positions(operators, page.resources, include_dependent=True).items():
        paint = pdf.unparse_content_stream(operators[index-1:index])
        anchors[("text", geometry, paint)].append(index)
    for token, annot, bounds in movable_widgets(page):
        anchors[("widget", bounds, str(annot.get("/T", "")))].append(token)
    return anchors


def capture_working_targets(page, request):
    view = request.get("view", {})
    tokens = set(view.get("track_working_tokens", ())) if request.get("page_local") else set()
    if not tokens:
        return {}
    try:
        return {anchor: indices[0] for anchor, indices in paint_anchors(page).items()
                if len(indices) == 1 and indices[0] in tokens}
    except (pdf.PdfError, ArithmeticError, TypeError, AttributeError, IndexError, ValueError):
        return {}


def remap_working_targets(page, captured):
    if not captured:
        return {}
    try:
        after = paint_anchors(page)
        return {token: after[anchor][0] for anchor, token in captured.items() if len(after[anchor]) == 1}
    except (pdf.PdfError, ArithmeticError, TypeError, AttributeError, IndexError, ValueError):
        return {}
