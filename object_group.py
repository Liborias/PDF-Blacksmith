"""Wrap contiguous graphics as an ordinary Form in their original paint slot."""

from itertools import chain, pairwise

import pikepdf as pdf

from object_edit import ObjectError, object_form, selected_bounds, selected_draws
from object_order import apply_state, close_local_scopes, common_graphics_start, remaining_state, remap_content_tokens
from text_edit import IDENTITY, TextError, compose, instruction, invert, transform_point


def next_group_number(resources):
    highest = 0
    for entry in resources.get("/XObject", {}).values():
        if isinstance(entry, pdf.Stream) and entry.get("/PBObjectGroup") is True:
            number = entry.get("/PBGroupNumber")
            if type(number) is int and 0 < number < 2**63-1:
                highest = max(highest, number)
    return highest+1


def group_objects(document, page, operators, candidates, edit, blocked, tracked):
    items = selected_draws(candidates, edit)
    if len(items) < 2:
        raise ObjectError("Vyberte alespoň dva sousedící grafické objekty.")
    first, last = items[0], items[-1]
    index = candidates.index(first)
    if candidates[index:index+len(items)] != items or any(item.token in blocked for item in items):
        raise ObjectError("Seskupit lze souvislý výběr bez skrytých nebo zamčených objektů.")

    gaps = [operators[a.end:b.first] for a, b in pairwise(items)]
    start = common_graphics_start(operators, first.first, gaps)
    layers = [[]]
    if start is None or not apply_state(operators[start:first.first], layers):
        raise ObjectError("Výběr zasahuje do jiného grafického stavu nebo vrstvy.")
    prelude = IDENTITY
    for op in chain.from_iterable(layers):
        if str(op.operator) == "cm":
            prelude = compose(prelude, tuple(map(float, op.operands)))
    for gap in gaps:
        if not apply_state(gap, layers):
            raise ObjectError("Výběr nelze seskupit přes text, vrstvu nebo jinou samostatnou kresbu.")
    end = close_local_scopes(operators, last.end, layers)

    # The form inherits the graphics state at the insertion point. Convert
    # its bounding box into that coordinate system without moving the paints.
    try:
        to_form = compose(prelude, invert(first.matrix))
    except TextError as exc:
        raise ObjectError("Souřadnice skupiny nelze bezpečně určit.") from exc
    bounds, _ = selected_bounds(page, operators, candidates, items)
    left, bottom, right, top = bounds
    corners = [transform_point(to_form, (x, y))
               for x in (left-1, right+1) for y in (bottom-1, top+1)]
    xs, ys = zip(*corners)
    form_bounds = (min(xs), min(ys), max(xs), max(ys))
    paints = [*operators[start:end], *(instruction("Q") for _ in layers[1:])]

    resources = pdf.Dictionary(page.resources)
    form = object_form(document, resources, form_bounds, paints)
    form.PBObjectGroup = True
    form.PBGroupNumber = next_group_number(resources)
    page_resources = pdf.Dictionary(resources)
    page_resources.XObject = pdf.Dictionary(page_resources.get("/XObject", {}))
    page.obj.Resources = page_resources
    name = page.add_resource(form, pdf.Name.XObject, prefix="PBGroup")
    content = [*operators[:start], instruction("Do", name), *remaining_state(layers), *operators[end:]]
    page.obj.Contents = document.make_stream(pdf.unparse_content_stream(content))
    return {"object_tokens": [start+1], "text_tokens": []}, remap_content_tokens(operators, content, tracked)
