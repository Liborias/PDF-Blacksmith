"""Wrap contiguous graphics as an ordinary Form in their original paint slot."""

from itertools import chain, pairwise

import pikepdf as pdf

from object_edit import GROUP_NAME_LIMIT, ObjectError, PAINT, draws, object_form, selected_bounds, selected_draws
from object_order import (apply_state, close_local_scopes, common_graphics_start, minimum_graphics_depth,
                          remaining_state, remap_content_tokens, reordered_paints)
from text_edit import IDENTITY, TextError, compose, instruction, invert, pikepdf_operators, transform_point


MAX_FORM_DEPTH = 8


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


def rename_object_group(document, page, operators, candidates, edit, blocked, tracked):
    items = selected_draws(candidates, edit)
    if len(items) != 1 or items[0].kind != "form" or items[0].token in blocked:
        raise ObjectError("Vyberte jednu odemčenou skupinu objektů.")
    group = items[0]
    resource = operators[group.first].operands[0]
    form = page.resources.get("/XObject", {}).get(str(resource))
    if not isinstance(form, pdf.Stream) or form.get("/PBObjectGroup") is not True:
        raise ObjectError("Přejmenovat lze skupinu vytvořenou v PDF Blacksmithu.")
    value = edit.get("group_name")
    if not isinstance(value, str) or any(ord(char) < 32 or ord(char) == 127 for char in value):
        raise ObjectError("Zadejte název skupiny na jeden řádek.")
    name = " ".join(value.split())
    if len(name) > GROUP_NAME_LIMIT:
        raise ObjectError(f"Název skupiny může mít nejvýše {GROUP_NAME_LIMIT} znaků.")

    # A Form can be invoked repeatedly or shared by multiple pages.
    # Keep the original stream bytes and replace only this paint occurrence.
    renamed = document.make_stream(form.read_raw_bytes())
    for key, entry in form.items():
        if key not in ("/Length", "/PBGroupName"):
            renamed[key] = entry
    if name:
        renamed.PBGroupName = pdf.String(name)

    replace_group_occurrence(document, page, operators, group.first, renamed)
    return {"object_tokens": [group.token], "text_tokens": []}, {token: token for token in tracked}


def replace_group_occurrence(document, page, operators, index, replacement):
    resources, content = replace_group_reference(page.resources, operators, index, replacement)
    page.obj.Resources = resources
    page.obj.Contents = document.make_stream(pdf.unparse_content_stream(content))


def replace_group_reference(resources, operators, index, replacement):
    # A caller's Form or resources can also be shared, so copy the resource
    # table and change just one Do instruction at this level.
    resources = with_group_xobjects(resources)
    paint = add_group_reference(resources.XObject, replacement)
    content = [*operators[:index], paint, *operators[index+1:]]
    return resources, content


def with_group_xobjects(resources):
    copied = pdf.Dictionary(resources)
    copied.XObject = pdf.Dictionary(resources.XObject)
    return copied


def add_group_reference(xobjects, form):
    name = pdf.Name.random(prefix="PBGroup")
    while name in xobjects:
        name = pdf.Name.random(prefix="PBGroup")
    xobjects[name] = form
    return instruction("Do", name)


def copy_group_contents(document, form, content, resources):
    replacement = document.make_stream(pdf.unparse_content_stream(content))
    for key, value in form.items():
        if key not in ("/Length", "/Filter", "/DecodeParms", "/DL", "/Resources"):
            replacement[key] = value
    replacement.Resources = resources
    return replacement


def can_order_members(form):
    return (isinstance(form, pdf.Stream) and form.get("/Subtype") == pdf.Name.Form
            and form.get("/PBObjectGroup") is True and isinstance(form.get("/Resources"), pdf.Dictionary)
            and not any(key in form for key in ("/Group", "/OC", "/StructParent", "/StructParents", "/Ref")))


def read_group_branch(page, operators, candidates, edit, blocked):
    root = edit["order_group"]
    if type(root) is not int or root in blocked:
        raise ObjectError("Vyberte člena odemčené a viditelné skupiny.")
    path = edit.get("order_group_path", str(root))
    if not isinstance(path, str):
        raise ObjectError("Cesta ke skupině je neplatná.")
    parts = path.split("/", MAX_FORM_DEPTH)
    try:
        tokens = [int(part) for part in parts]
    except ValueError as exc:
        raise ObjectError("Cesta ke skupině je neplatná.") from exc
    if len(tokens) > MAX_FORM_DEPTH or tokens[0] != root or any(token < 1 for token in tokens):
        raise ObjectError("Cesta ke skupině je neplatná.")

    frames = []
    visited = set()
    resources = page.resources
    for token in tokens:
        group = next((item for item in candidates if item.token == token and item.kind == "form"), None)
        if group is None:
            raise ObjectError("Vybraná skupina se mezitím změnila.")
        name = operators[group.first].operands[0]
        form = resources.get("/XObject", {}).get(str(name))
        if not can_order_members(form) or form.objgen in visited:
            raise ObjectError("Změna pořadí vyžaduje upravitelnou skupinu vytvořenou v PDF Blacksmithu.")
        visited.add(form.objgen)
        frames.append((form, operators, group.first, resources))
        resources = form.Resources
        operators = pikepdf_operators(form)
        candidates = list(draws(page, operators, resources=resources))

    return frames, operators, candidates


def reorder_group_member(document, page, operators, candidates, edit, blocked, tracked):
    frames, operators, members = read_group_branch(page, operators, candidates, edit, blocked)
    form = frames[-1][0]
    if sum((str(op.operator) == "q") - (str(op.operator) == "Q") for op in operators) != 0 or minimum_graphics_depth((operators,)) < 0:
        raise ObjectError("Stav grafiky ve skupině nelze bezpečně zachovat.")
    content = reordered_paints(operators, members, edit, (), separate_members=True)
    member = edit["token"]
    new_token = remap_content_tokens(operators, content, (member,))[member]
    replacement = copy_group_contents(document, form, content, form.Resources)
    write_group_branch(document, page, frames, replacement)
    return new_token, {token: token for token in tracked}


def write_group_branch(document, page, frames, replacement):
    for index in range(len(frames)-1, 0, -1):
        parent = frames[index-1][0]
        _, parent_ops, slot, parent_resources = frames[index]
        new_resources, new_ops = replace_group_reference(parent_resources, parent_ops, slot, replacement)
        replacement = copy_group_contents(document, parent, new_ops, new_resources)

    _, page_ops, slot, _ = frames[0]
    replace_group_occurrence(document, page, page_ops, slot, replacement)


def extraction_state(operators, members, selected):
    layers, state = [[]], None
    cursor = 0
    for member in members:
        if not apply_state(operators[cursor:member.first], layers):
            return None
        if member == selected:
            state = [layer[:] for layer in layers]
        cursor = member.end
    if not apply_state(operators[cursor:], layers) or len(layers) != 1:
        return None
    return state


def extract_group_member(document, page, operators, candidates, edit, blocked, tracked):
    frames, local_ops, members = read_group_branch(page, operators, candidates, edit, blocked)
    selected, = selected_draws(members, {"token": edit.get("token")})
    layers = extraction_state(local_ops, members, selected)
    if layers is None:
        raise ObjectError("Člena nelze vyjmout se zachováním grafického stavu skupiny.")
    form, parent_ops, slot, parent_resources = frames[-1]
    resources = with_group_xobjects(parent_resources)
    parts = []
    position = members.index(selected)
    if position > 0:
        before = [*local_ops[:selected.first], *(instruction("Q") for _ in layers[1:])]
        first = copy_group_contents(document, form, before, form.Resources)
        parts.append(add_group_reference(resources.XObject, first))

    # Keep the original Form coordinate system and clipping box attached to
    # the isolated paint, so they also travel with it in later transforms.
    member = [*chain.from_iterable(layers), *local_ops[selected.first:selected.end]]
    standalone = copy_group_contents(document, form, member, form.Resources)
    for key in ("/PBObjectGroup", "/PBGroupName", "/PBGroupNumber"):
        if key in standalone:
            del standalone[key]
    if selected.kind == "form":
        name = local_ops[selected.first].operands[0]
        child = form.Resources.XObject[str(name)]
        if can_order_members(child):
            standalone.PBObjectGroup = True
            standalone.PBGroupNumber = next_group_number(resources)
            if child.get("/PBGroupName") is not None:
                standalone.PBGroupName = child.PBGroupName

    token = slot+len(parts)+1
    parts.append(add_group_reference(resources.XObject, standalone))
    if position < len(members)-1:
        after = [*remaining_state(layers), *local_ops[selected.end:]]
        last = copy_group_contents(document, form, after, form.Resources)
        if position > 0:
            last.PBGroupNumber = next_group_number(resources)
            if "/PBGroupName" in last:
                del last["/PBGroupName"]
        parts.append(add_group_reference(resources.XObject, last))

    content = [*parent_ops[:slot], *parts, *parent_ops[slot+1:]]
    if len(frames) == 1:
        page.obj.Resources = resources
        page.obj.Contents = document.make_stream(pdf.unparse_content_stream(content))
        return token, remap_content_tokens(parent_ops, content, tracked), True

    parent = copy_group_contents(document, frames[-2][0], content, resources)
    write_group_branch(document, page, frames[:-1], parent)
    return token, {token: token for token in tracked}, False


def ungroup_objects(document, page, operators, candidates, edit, blocked, tracked):
    items = selected_draws(candidates, edit)
    if len(items) != 1 or items[0].kind != "form" or items[0].token in blocked:
        raise ObjectError("Vyberte jednu odemčenou skupinu objektů.")
    item = items[0]
    name = operators[item.first].operands[0]
    form = page.resources.get("/XObject", {}).get(str(name))
    if (not isinstance(form, pdf.Stream) or form.get("/PBObjectGroup") is not True or
            any(key in form for key in ("/Group", "/OC", "/StructParent", "/StructParents", "/Ref"))):
        raise ObjectError("Tento formát skupiny nelze bezpečně rozdělit.")

    resources = pdf.Dictionary(page.resources)
    for category, entries in form.Resources.items():
        if category == "/ProcSet":  # Obsolete PDF feature with no effect on painting.
            continue
        shared = pdf.Dictionary(resources.get(category, {}))
        for key, value in entries.items():
            if key in shared and shared[key] != value:
                raise ObjectError("Zdroje skupiny mají konflikt s jiným objektem na stránce.")
            shared[key] = value
        resources[category] = shared

    children = pikepdf_operators(form)
    paints = list(draws(page, children, resources=resources))
    names = [str(op.operator) for op in children]
    if (not paints or len(paints) != sum(name in PAINT | {"Do", "sh", "INLINE IMAGE"} for name in names)
            or names.count("q") != names.count("Q") or minimum_graphics_depth((children,)) < 0):
        raise ObjectError("Samostatné členy skupiny nelze bezpečně určit.")
    prefix = [instruction("q")]
    if "/Matrix" in form:
        prefix.append(instruction("cm", *form.Matrix))
    # Blacksmith groups use a padded union of their painted bounds, not a crop.
    # The original clips are in children; adding a fixed outer clip would hide
    # members as soon as the user moved them outside their former group.
    content = [*operators[:item.first], *prefix, *children, instruction("Q"), *operators[item.end:]]
    remap = remap_content_tokens(operators, content, tracked)
    page.obj.Resources = resources
    page.obj.Contents = document.make_stream(pdf.unparse_content_stream(content))
    retained = [item.first+len(prefix)+child.token for child in paints]
    return {"object_tokens": retained, "text_tokens": []}, remap
