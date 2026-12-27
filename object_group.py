"""Group graphics at the foremost selected paint slot."""

from itertools import chain
from math import isfinite

import pikepdf as pdf

from object_edit import GROUP_NAME_LIMIT, ObjectError, PAINT, draws, object_form, selected_bounds, selected_draws
from object_order import (apply_state, minimum_graphics_depth, order_plan,
                          remaining_state, remap_content_tokens, reordered_paints)
from text_edit import IDENTITY, TextError, compose, instruction, invert, pikepdf_operators, transform_point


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
        raise ObjectError("Vyberte alespoň dva grafické objekty.")
    first, last = items[0], items[-1]
    index = candidates.index(first)
    span = candidates[index:candidates.index(last)+1]
    if any(item.token in blocked for item in span):
        raise ObjectError("Výběr nelze seskupit přes skryté nebo zamčené objekty.")

    plan = order_plan(operators, span)
    if plan is None:
        # A complete intervening text block needs text-state replay too.
        from text_group import group_span
        content, moved = group_span(document, page, operators, candidates, items, {}, blocked)
        page.obj.Contents = document.make_stream(pdf.unparse_content_stream(content))
        return moved, remap_content_tokens(operators, content, tracked)
    bounds, _ = selected_bounds(page, operators, candidates, items)
    start, end, layers, form_bounds, paints = group_content(operators, first, plan, bounds)
    prefix = operators[:start]
    if len(span) != len(items):
        # Both passes inherit the same CTM, clips and colours. Keep intervening
        # draws on the page, then invoke the Form before any higher artwork.
        chosen = {item.token for item in items}
        others = [item for item in span if item.token not in chosen]

        def without(excluded):
            cursor = start
            for item in excluded:
                yield from operators[cursor:item.first]
                cursor = item.end
            yield from operators[cursor:end]
            for _ in layers[1:]:
                yield instruction("Q")

        prefix.extend([instruction("q"), *without(items), instruction("Q")])
        paints = list(without(others))
    resources = pdf.Dictionary(page.resources)
    form = object_form(document, resources, form_bounds, paints)
    form.PBObjectGroup = True
    form.PBGroupNumber = next_group_number(resources)
    page_resources = pdf.Dictionary(resources)
    page_resources.XObject = pdf.Dictionary(page_resources.get("/XObject", {}))
    page.obj.Resources = page_resources
    name = page.add_resource(form, pdf.Name.XObject, prefix="PBGroup")
    content = [*prefix, instruction("Do", name), *remaining_state(layers), *operators[end:]]
    page.obj.Contents = document.make_stream(pdf.unparse_content_stream(content))
    return {"object_tokens": [len(prefix)+1], "text_tokens": []}, remap_content_tokens(operators, content, tracked)


def group_content(operators, first, plan, bounds):
    start, end, first_state, _, layers = plan
    prelude = IDENTITY
    for op in first_state:
        if str(op.operator) == "cm":
            prelude = compose(prelude, tuple(map(float, op.operands)))
    try:
        # Convert the bounds to the coordinate system of the paint slot.
        to_form = compose(prelude, invert(first.matrix))
    except TextError as exc:
        raise ObjectError("Souřadnice skupiny nelze bezpečně určit.") from exc
    left, bottom, right, top = bounds
    corners = [transform_point(to_form, (x, y))
               for x in (left-1, right+1) for y in (bottom-1, top+1)]
    xs, ys = zip(*corners)
    form_bounds = (min(xs), min(ys), max(xs), max(ys))
    paints = [*operators[start:end], *(instruction("Q") for _ in layers[1:])]
    return start, end, layers, form_bounds, paints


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
    if not isinstance(path, str) or len(path) > 180_000:
        raise ObjectError("Cesta ke skupině je neplatná.")
    parts = path.split("/")
    try:
        tokens = [int(part) for part in parts]
    except ValueError as exc:
        raise ObjectError("Cesta ke skupině je neplatná.") from exc
    if tokens[0] != root or any(token < 1 for token in tokens):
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


def extraction_states(operators, members, tokens=()):
    layers, states = [[]], {}
    tokens = set(tokens)
    cursor = 0
    for member in members:
        if not apply_state(operators[cursor:member.first], layers):
            return None
        if member.token in tokens:
            states[member.token] = [layer[:] for layer in layers]
        cursor = member.end
    if not apply_state(operators[cursor:], layers) or len(layers) != 1:
        return None
    return states


def contiguous_members(candidates, items):
    position = candidates.index(items[0])
    if candidates[position:position+len(items)] != items:
        raise ObjectError("Vyberte souvislý úsek ve stejném pořadí kresby.")
    return position


def member_anchor(edit, items):
    anchor = edit.get("token", items[0].token)
    if type(anchor) is not int or not any(item.token == anchor for item in items):
        raise ObjectError("Výchozí objekt není ve výběru.")
    return anchor


def extracted_member_form(document, form, local_ops, selected, layers, resources):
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

    return standalone


def extract_group_member(document, page, operators, candidates, edit, blocked, tracked):
    frames, local_ops, members = read_group_branch(page, operators, candidates, edit, blocked)
    items = selected_draws(members, edit)
    position = contiguous_members(members, items)
    anchor = member_anchor(edit, items)
    states = extraction_states(local_ops, members, (item.token for item in items))
    if states is None:
        raise ObjectError("Výběr nelze vyjmout se zachováním grafického stavu skupiny.")
    form, parent_ops, slot, parent_resources = frames[-1]
    resources = with_group_xobjects(parent_resources)
    parts = []
    first, last = items[0], items[-1]
    if position > 0:
        first_layers = states[first.token]
        before = [*local_ops[:first.first], *(instruction("Q") for _ in first_layers[1:])]
        prefix = copy_group_contents(document, form, before, form.Resources)
        parts.append(add_group_reference(resources.XObject, prefix))

    tokens = {}
    for item in items:
        tokens[item.token] = slot+len(parts)+1
        standalone = extracted_member_form(document, form, local_ops, item, states[item.token], resources)
        parts.append(add_group_reference(resources.XObject, standalone))

    if position+len(items) < len(members):
        after = [*remaining_state(states[last.token]), *local_ops[last.end:]]
        suffix = copy_group_contents(document, form, after, form.Resources)
        if position > 0:
            suffix.PBGroupNumber = next_group_number(resources)
            if "/PBGroupName" in suffix:
                del suffix["/PBGroupName"]
        parts.append(add_group_reference(resources.XObject, suffix))

    content = [*parent_ops[:slot], *parts, *parent_ops[slot+1:]]
    if len(frames) == 1:
        page.obj.Resources = resources
        page.obj.Contents = document.make_stream(pdf.unparse_content_stream(content))
        return tokens[anchor], list(tokens.values()), remap_content_tokens(parent_ops, content, tracked), True

    parent = copy_group_contents(document, frames[-2][0], content, resources)
    write_group_branch(document, page, frames[:-1], parent)
    return tokens[anchor], list(tokens.values()), {token: token for token in tracked}, False


def form_bounds(form):
    box = form.get("/BBox")
    if not isinstance(box, pdf.Array) or len(box) != 4:
        raise ObjectError("Skupina nemá platný rámeček.")
    left, bottom, right, top = map(float, box)
    if not all(map(isfinite, (left, bottom, right, top))) or left >= right or bottom >= top:
        raise ObjectError("Skupina nemá platný rámeček.")
    return left, bottom, right, top


def group_resources(parent_resources, form):
    resources = pdf.Dictionary(parent_resources)
    for category, entries in form.Resources.items():
        if category == "/ProcSet":  # Obsolete PDF feature with no effect on painting.
            continue
        shared = pdf.Dictionary(resources.get(category, {}))
        for key, value in entries.items():
            if key in shared and shared[key] != value:
                raise ObjectError("Zdroje skupiny mají konflikt s jiným objektem.")
            shared[key] = value
        resources[category] = shared
    return resources


def insert_group_member(document, page, operators, candidates, edit, blocked, tracked):
    target = edit.get("target_group")
    if type(target) is not int or target < 1:
        raise ObjectError("Vyberte sousední cílovou skupinu.")
    parent = edit.get("order_group")
    frames = []
    resources = page.resources
    if parent is not None:
        frames, operators, candidates = read_group_branch(page, operators, candidates, edit, blocked)
        resources = frames[-1][0].Resources
    sources = selected_draws(candidates, edit)
    contiguous_members(candidates, sources)
    anchor = member_anchor(edit, sources)
    source_tokens = [item.token for item in sources]
    if not frames and any(token in blocked for token in (*source_tokens, target)):
        raise ObjectError("Skryté nebo zamčené objekty nelze seskupit.")
    items = selected_draws(candidates, {"tokens": [*source_tokens, target]})
    contiguous_members(candidates, items)
    first, last = items[0], items[-1]
    group = first if first.token == target else last
    if group.kind != "form":
        raise ObjectError("Cíl není skupina vytvořená v PDF Blacksmithu.")
    form = resources.get("/XObject", {}).get(str(operators[group.first].operands[0]))
    if not can_order_members(form):
        raise ObjectError("Cíl není upravitelná skupina vytvořená v PDF Blacksmithu.")
    plan = order_plan(operators, items)
    if plan is None:
        raise ObjectError("Objekt a skupinu odděluje jiná kresba nebo stav vrstvy.")

    children = pikepdf_operators(form)
    members = list(draws(page, children, resources=form.Resources))
    if not members or extraction_states(children, members) is None:
        raise ObjectError("Grafický stav cílové skupiny nelze bezpečně zachovat.")
    # Keep the older Form's clipping rectangle in its original coordinates.
    # The new Form gets a larger box, so it can also display the new member.
    prefix = [instruction("q")]
    if "/Matrix" in form:
        matrix = tuple(map(float, form.Matrix))
        if len(matrix) != 6 or not all(map(isfinite, matrix)):
            raise ObjectError("Skupina nemá platnou transformaci.")
        prefix.append(instruction("cm", *matrix))
    left, bottom, right, top = form_bounds(form)
    prefix.extend((instruction("re", left, bottom, right-left, top-bottom), instruction("W"), instruction("n")))
    if frames:
        bounds = form_bounds(frames[-1][0])
    else:
        bounds, _ = selected_bounds(page, operators, candidates, items)
    start, end, layers, box, paints = group_content(operators, first, plan, bounds)
    slot = group.first - start
    paints = [*paints[:slot], *prefix, *children, instruction("Q"), *paints[slot+1:]]
    tokens = remap_content_tokens(operators, paints, source_tokens)

    new_form = object_form(document, group_resources(resources, form), box, paints)
    new_form.PBObjectGroup = True
    new_form.PBGroupNumber = form.get("/PBGroupNumber", next_group_number(resources))
    if form.get("/PBGroupName") is not None:
        new_form.PBGroupName = form.PBGroupName
    parent_resources = with_group_xobjects(resources)
    paint = add_group_reference(parent_resources.XObject, new_form)
    content = [*operators[:start], paint, *remaining_state(layers), *operators[end:]]
    parent_path = edit.get("order_group_path", "")
    path = f"{parent_path}/{start+1}" if parent_path else str(start+1)
    if not frames:
        page.obj.Resources = parent_resources
        page.obj.Contents = document.make_stream(pdf.unparse_content_stream(content))
        return tokens[anchor], [tokens[token] for token in source_tokens], path, remap_content_tokens(operators, content, tracked)

    parent_form = copy_group_contents(document, frames[-1][0], content, parent_resources)
    write_group_branch(document, page, frames, parent_form)
    return tokens[anchor], [tokens[token] for token in source_tokens], path, {token: token for token in tracked}


def ungroup_objects(document, page, operators, candidates, edit, blocked, tracked):
    content, resources, retained, _ = expanded_group(page, page.resources, operators, candidates, edit, blocked)
    remap = remap_content_tokens(operators, content, tracked)
    page.obj.Resources = resources
    page.obj.Contents = document.make_stream(pdf.unparse_content_stream(content))
    return {"object_tokens": retained, "text_tokens": []}, remap


def expanded_group(page, parent_resources, operators, candidates, edit, blocked, ancestors=()):
    items = selected_draws(candidates, edit)
    if len(items) != 1 or items[0].kind != "form" or items[0].token in blocked:
        raise ObjectError("Vyberte jednu odemčenou skupinu objektů.")
    item = items[0]
    name = operators[item.first].operands[0]
    form = parent_resources.get("/XObject", {}).get(str(name))
    if not can_order_members(form):
        raise ObjectError("Tento formát skupiny nelze bezpečně rozdělit.")

    if form.objgen in ancestors:
        raise ObjectError("Skupina obsahuje cyklický odkaz.")
    resources = group_resources(parent_resources, form)

    children = pikepdf_operators(form)
    paints = list(draws(page, children, resources=resources))
    names = [str(op.operator) for op in children]
    has_text = any(name in ("Tj", "TJ") for name in names)
    if ((not paints and not has_text) or len(paints) != sum(name in PAINT | {"Do", "sh", "INLINE IMAGE"} for name in names)
            or names.count("q") != names.count("Q") or minimum_graphics_depth((children,)) < 0):
        raise ObjectError("Samostatné členy skupiny nelze bezpečně určit.")
    prefix = [instruction("q")]
    if "/Matrix" in form:
        prefix.append(instruction("cm", *form.Matrix))
    # Blacksmith groups use a padded union of their painted bounds, not a crop.
    # The original clips are in children; adding a fixed outer clip would hide
    # members as soon as the user moved them outside their former group.
    content = [*operators[:item.first], *prefix, *children, instruction("Q"), *operators[item.end:]]
    retained = [item.first+len(prefix)+child.token for child in paints]
    return content, resources, retained, has_text


def ungroup_member(document, page, operators, candidates, edit, blocked, tracked):
    frames, local_ops, members = read_group_branch(page, operators, candidates, edit, blocked)
    parent = frames[-1][0]
    content, resources, retained, has_text = expanded_group(
        page, parent.Resources, local_ops, members, edit, (), {frame[0].objgen for frame in frames})
    replacement = copy_group_contents(document, parent, content, resources)
    if has_text:
        replacement.PBTextGroup = True
    write_group_branch(document, page, frames, replacement)
    # Local text tokens are show positions, not graphics candidates.
    if has_text:
        item = selected_draws(members, edit)[0]
        last = len(content) - (len(local_ops) - item.end)
        retained.extend(i+1 for i in range(item.first, last)
                        if str(content[i][1]) in ("Tj", "TJ"))
        retained.sort()
    return retained, {token: token for token in tracked}
