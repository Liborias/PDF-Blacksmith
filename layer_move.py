"""Move paint occurrences in the Layers tree, preserving their page coordinates."""

from dataclasses import dataclass
from itertools import chain
from math import isfinite

import pikepdf as pdf

from object_edit import ObjectError, TEXT, draws, group_backings, object_form, selected_bounds
from object_group import (add_group_reference, can_order_members, copy_group_contents, form_bounds,
                          read_group_branch, write_group_branch)
from object_order import apply_state, remaining_state, remap_content_tokens
from text_edit import IDENTITY, compose, describe_text, instruction, pikepdf_operators, transform_point


INVALID = "Cíl přesunu není dostupný nebo se změnil výběr."
UNSAFE = "Přes tuto kresbu, text nebo hranici vrstvy nelze bezpečně změnit pořadí."


def path_tokens(value):
    if not isinstance(value, str) or len(value) > 180_000:
        raise ObjectError(INVALID)
    if not value:
        return ()
    parts = value.split("/")
    if any(not p.isascii() or not p.isdecimal() or len(p) > 9 or int(p) < 1 for p in parts):
        raise ObjectError(INVALID)
    return tuple(map(int, parts))


@dataclass
class Paint:
    token: int
    first: int
    end: int
    kind: str
    fixed_shows: tuple = ()


def paints(page, ops, resources, *, include_fixed=False):
    result = list(draws(page, ops, resources=resources))
    # A row referencing a single show must not separate glyphs that share
    # a text cursor. Only a complete, self-contained BT..ET can travel.
    begin = None
    for i, op in enumerate(ops):
        name = str(op.operator)
        if name == "BT":
            begin = i
        elif name == "ET" and begin is not None:
            names = [str(x.operator) for x in ops[begin:i+1]]
            shows = [j for j, n in enumerate(names) if n in ("Tj", "TJ")]
            if (shows and set(names) <= TEXT
                    and not any(n == "Tr" and int(ops[begin+j].operands[0]) >= 4
                                for j, n in enumerate(names))):
                if len(shows) == 1 and "Tf" in names[:shows[0]]:
                    result.append(Paint(begin+shows[0]+1, begin, i+1, "text"))
                elif include_fixed:
                    # An indivisible text object still occupies a stacking position.
                    # Its last show is the upper edge in the front-to-back tree.
                    tokens = tuple(begin+j+1 for j in shows)
                    result.append(Paint(tokens[-1], begin, i+1, "text", tokens))
            begin = None
    return sorted(result, key=lambda x: x.first)


@dataclass(eq=False)
class Slot:
    paint: object
    state: list
    body: list
    children: list | None = None
    form: object = None
    box: tuple | None = None
    position: int = 0
    marks: tuple = ()


def replay_state(ops, layers):
    # Earlier text edits can leave a BT..ET containing only font/state
    # updates. Pass it through without treating it as another text row.
    cursor = 0
    begin = None
    for i, op in enumerate(ops):
        name = str(op.operator)
        if name == "BT":
            if begin is not None or not apply_state(ops[cursor:i], layers):
                return False
            begin = i
        elif begin is not None:
            if name == "ET":
                layers[-1].extend(ops[begin:i+1])
                begin, cursor = None, i+1
            elif name not in TEXT or name in ("Tj", "TJ"):
                return False
    return begin is None and apply_state(ops[cursor:], layers)


def scoped(ops, items, start, inherited, budget, ignored=()):
    layers, slots = [[]], []
    cursor = start
    for item in items:
        if not replay_state([ops[i] for i in range(cursor, item.first) if i not in ignored], layers):
            raise ObjectError(UNSAFE)
        budget[0] -= len(inherited) + sum(map(len, layers)) + item.end-item.first + 2
        if budget[0] < 0:
            raise ObjectError(UNSAFE)
        body = ops[item.first:item.end]
        slots.append(Slot(item, [*inherited, *chain.from_iterable(layers)], body))
        if item.kind == "text":
            # Keep persistent text settings (e.g. the font for later runs).
            layers[-1].extend(op for op in body if str(op.operator) not in ("Tj", "TJ"))
        cursor = item.end
    return slots, layers


def balanced_slots(ops, items, first, last, budget, inherited=None):
    """Expand crossed scopes, keeping outer scopes common to all paints intact."""
    start, end = items[first].first, items[last].end
    if inherited is not None:
        start, end = 0, len(ops)
    saves, marks, partners = [], [], {}
    for i, op in enumerate(ops):
        name = str(op.operator)
        if name in ("q", "BMC", "BDC"):
            (saves if name == "q" else marks).append(i)
        elif name in ("Q", "EMC"):
            stack = saves if name == "Q" else marks
            if not stack:
                raise ObjectError(UNSAFE)
            j = stack.pop()
            partners[j], partners[i] = i, j
    if saves or marks:
        raise ObjectError(UNSAFE)
    pending = [(start, end)]
    while pending:
        lo, hi = pending.pop()
        for i in range(lo, hi):
            j = partners.get(i, i)
            if j < start:
                pending.append((j, start))
                start = j
            elif j >= end:
                pending.append((end, j+1))
                end = j+1
    span = [item for item in items if start <= item.first and item.end <= end]
    # Marked content is independent of the graphics stack. Keep a tag on
    # its paint, never replicate MCIDs or cross optional-content layers.
    active, annotations, empty, ignored = [], {}, [], set()
    cursor = start
    for item in [*span, None]:
        stop = item.first if item else end
        for i in range(cursor, stop):
            name = str(ops[i].operator)
            if name in ("BMC", "BDC"):
                args = ops[i].operands
                if not args or str(args[0]) == "/OC" or (name == "BDC" and
                        (len(args) != 2 or not isinstance(args[1], pdf.Dictionary)
                         or any(k in args[1] for k in ("/PBTextBlock", "/PBRow", "/ActualText")))):
                    raise ObjectError(UNSAFE)
                active.append([ops[i], 0])
                ignored.add(i)
            elif name == "EMC":
                if not active:
                    raise ObjectError(UNSAFE)
                tag, count = active.pop()
                if not count:
                    empty.extend((tag, ops[i]))
                ignored.add(i)
        if item:
            for entry in active:
                entry[1] += 1
                if entry[1] > 1 and str(entry[0].operator) == "BDC":
                    raise ObjectError(UNSAFE)
            annotations[item.token] = tuple(tag for tag, _ in active)
            cursor = item.end
    if active:
        raise ObjectError(UNSAFE)
    # Indexes must remain page-relative for selection and Undo.
    slots, layers = scoped(ops, span, start, inherited or [], budget, ignored)
    tail = [ops[i] for i in range(span[-1].end, end) if i not in ignored]
    if not replay_state(tail, layers) or len(layers) != 1:
        raise ObjectError(UNSAFE)
    for slot in slots:
        slot.marks = annotations[slot.paint.token]
    left = span.index(items[first])
    right = left + last-first+1
    return (start, end, slots[:left], slots[left:right], slots[right:],
            [*remaining_state(layers), *empty])


def subgroup(document, page, ops, edit, view):
    """Create one nested Form without changing any other occurrence."""
    blocked = set(view.get("blocked_objects", ()))
    frames, local, _ = read_group_branch(page, ops, list(draws(page, ops)), edit, blocked)
    parent = frames[-1][0]
    resources = pdf.Dictionary(parent.Resources)
    items = paints(page, local, resources)
    tokens = edit.get("tokens")
    if (not isinstance(tokens, list) or len(tokens) < 2 or any(type(t) is not int for t in tokens)
            or len(set(tokens)) != len(tokens) or edit.get("token") not in tokens):
        raise ObjectError(INVALID)
    chosen = set(tokens)
    indices = [i for i, item in enumerate(items) if item.token in chosen]
    if len(indices) != len(tokens):
        raise ObjectError(INVALID)
    start, end, left, rows, right, tail = balanced_slots(
        local, items, indices[0], indices[-1], [max(180_000, 4*len(local))])
    picked = [s for s in rows if s.paint.token in chosen]
    rest = [s for s in rows if s.paint.token not in chosen]
    body = emit(picked)
    nested = object_form(document, resources, form_bounds(parent), body)
    nested.PBObjectGroup = True
    if any(s.paint.kind == "text" for s in picked):
        nested.PBTextGroup = True
    outer = pdf.Dictionary(resources)
    outer.XObject = pdf.Dictionary(resources.get("/XObject", {}))
    call = add_group_reference(outer.XObject, nested)
    prefix = [*local[:start], *emit(left+rest)]
    content = [*prefix, call, *emit(right), *tail, *local[end:]]
    replacement = copy_group_contents(document, parent, content, outer)
    write_group_branch(document, page, frames, replacement)
    return len(prefix)+1, {t:t for t in view.get("track_working_tokens", ())}


def transformed_box(state, box):
    matrix = IDENTITY
    for args, operator in state:
        if str(operator) == "cm":
            matrix = compose(matrix, tuple(map(float, args)))
    l, b, r, t = box
    points = [transform_point(matrix, (x, y)) for x in (l, r) for y in (b, t)]
    xs, ys = zip(*points)
    if not all(map(isfinite, (*xs, *ys))):
        raise ObjectError(UNSAFE)
    return min(xs), min(ys), max(xs), max(ys)


def emit(slots, offset=0):
    content = []
    for slot in slots:
        content.extend([instruction("q"), *slot.state, *slot.marks])
        slot.position = offset + len(content) + slot.paint.token-slot.paint.first
        if slot.children is not None:
            slot.position = offset + len(content) + 1
        content.extend(slot.body)
        content.extend(instruction("EMC") for _ in slot.marks)
        content.append(instruction("Q"))
    return content


def import_contents(resources, form):
    # Resource names are local to a Form. In particular /Original can mean
    # a different XObject at every level of the same branch.
    aliases = {}
    for category, entries in form.Resources.items():
        if category == "/ProcSet":
            continue
        merged = pdf.Dictionary(resources.get(category, {}))
        for key, value in entries.items():
            if key in merged and merged[key] != value:
                if category != "/XObject":
                    raise ObjectError(UNSAFE)
                alias = pdf.Name.random(prefix="PBMove")
                while alias in merged or alias in entries:
                    alias = pdf.Name.random(prefix="PBMove")
                aliases[str(key)] = alias
                merged[alias] = value
            else:
                merged[key] = value
        resources[category] = merged
    ops = pikepdf_operators(form)
    for i, op in enumerate(ops):
        if str(op.operator) == "Do" and str(op.operands[0]) in aliases:
            ops[i] = pdf.ContentStreamInstruction([aliases[str(op.operands[0])]], pdf.Operator("Do"))
    return ops


def drop_boundary(items, target, edge):
    # Only the two outside edges of an indivisible text object are valid.
    for item in items:
        if isinstance(item, Paint) and target in item.fixed_shows:
            if edge and target == item.fixed_shows[-1 if edge < 0 else 0]:
                return item.token
            raise ObjectError(UNSAFE)
    return target


def move_layers(document, page, ops, edit, view):
    source = path_tokens(edit.get("order_group_path", ""))
    dest = path_tokens(edit.get("drop_parent", ""))
    anchor, target, edge = edit.get("token"), edit.get("order_neighbor"), edit.get("drop_edge", 0)
    tokens = edit.get("tokens", [anchor])
    # Positive steps move towards the front (later in the PDF stream).
    step = edit.get("order_step", 0)
    if type(step) is not int or step not in (-2, -1, 0, 1, 2):
        raise ObjectError(INVALID)
    if step:
        if target is not None or dest or edge:
            raise ObjectError(INVALID)
        dest = source
    if (not isinstance(tokens, list) or not tokens or any(type(t) is not int or t <= 0 for t in tokens)
            or len(set(tokens)) != len(tokens) or type(anchor) is not int or anchor not in tokens
            or (not step and (type(target) is not int or target < 1))
            or type(edge) is not int or edge not in (-1, 0, 1)
            or edit.get("order_group", 0) != (source[0] if source else 0)):
        raise ObjectError(INVALID)
    if not step and not edge:
        dest += (target,)
    if (dest[:len(source)] == source and len(dest) > len(source) and dest[len(source)] in tokens
            or not step and dest == source and (not edge or target in tokens)):
        raise ObjectError("Skupinu nelze přesunout do sebe ani do vlastní podskupiny.")

    blocked = set(view.get("blocked_objects", ())) | set(view.get("blocked_text", ()))
    tracked = view.get("track_working_tokens", ())
    common = 0
    while common < min(len(source), len(dest)) and source[common] == dest[common]:
        common += 1
    base = source[:common]
    source, dest = source[common:], dest[common:]
    frames = []
    resources = pdf.Dictionary(page.resources)
    if base:
        branch = dict(order_group=base[0], order_group_path="/".join(map(str, base)))
        frames, ops, _ = read_group_branch(page, ops, list(draws(page, ops)), branch, blocked)
        resources = pdf.Dictionary(frames[-1][0].Resources)

    # Work in the smallest common parent. Only the affected paint interval
    # is rewritten. Each intervening paint keeps its own graphics state.
    required = {source[0]} if source else set(tokens)
    items = paints(page, ops, resources, include_fixed=True)
    if edge and not dest:
        target = drop_boundary(items, target, edge)
    if dest or edge:
        required.add(dest[0] if dest else target)
    # Both occurrences of a linked fill must travel together. Reordering
    # explicitly places them adjacent at the requested destination.
    paired = {}
    if not frames and not source:
        links = group_backings(page, ops, items)
        paired = {t: links[t].token for t in tokens if t in links}
        if paired and dest:
            raise ObjectError("Pro vložení prokládané skupiny do jiné skupiny ji nejprve rozeskupte.")
        required.update(paired.values())
    indices = [i for i, draw in enumerate(items) if draw.token in required]
    if len(indices) != len(required):
        raise ObjectError(INVALID)
    first, last = indices[0], indices[-1]
    if step > 0:
        last = len(items)-1 if step == 2 else min(last+1, len(items)-1)
    elif step < 0:
        first = 0 if step == -2 else max(0, first-1)
    span = items[first:last+1]
    if not frames and any(span[0].first < k <= span[-1].end for k in blocked):
        raise ObjectError("Přesun přes skrytý nebo zamčený objekt není možný.")
    budget = [max(180_000, 4*len(ops))]
    start, end, left, roots, right, tail = balanced_slots(ops, items, first, last, budget)
    resources.XObject = pdf.Dictionary(resources.get("/XObject", {}))
    opened = []

    def descend(path):
        rows, branch = roots, []
        seen = {frame[0].objgen for frame in frames}
        for token in path:
            slot = next((s for s in rows if s.paint.token == token), None)
            if slot is None or slot.paint.kind != "form":
                raise ObjectError(INVALID)
            form = resources.XObject.get(str(slot.body[0].operands[0]))
            if not can_order_members(form) or form.objgen in seen:
                raise ObjectError(INVALID)
            seen.add(form.objgen)
            inner = import_contents(resources, form)
            members = paints(page, inner, resources, include_fixed=True)
            if not members:
                raise ObjectError(UNSAFE)
            state = slot.state.copy()
            if "/Matrix" in form:
                if len(form.Matrix) != 6:
                    raise ObjectError(UNSAFE)
                state.append(instruction("cm", *form.Matrix))
            box = form_bounds(form)
            slot.box = transformed_box(state, box)
            l, b, r, t = box
            state.extend([instruction("re", l, b, r-l, t-b), instruction("W"), instruction("n")])
            _, _, _, children, _, _ = balanced_slots(inner, members, 0, len(members)-1, budget, state)
            slot.form, slot.children = form, children
            opened.append((rows, slot))
            branch.append(slot)
            rows = children
        return rows, branch

    src, _ = descend(source)
    dst, destination = descend(dest)
    if edge and dest:
        target = drop_boundary((s.paint for s in dst), target, edge)
    chosen = set(tokens)
    if any(isinstance(s.paint, Paint) and s.paint.fixed_shows and s.paint.token in chosen for s in src):
        raise ObjectError(UNSAFE)
    back_slots = {}
    if paired:
        by_token = {s.paint.token: s for s in src}
        back_slots = {t: by_token[b] for t, b in paired.items()}
        src[:] = [s for s in src if s not in back_slots.values()]
    moving = [s for s in src if s.paint.token in chosen]
    if len(moving) != len(chosen):
        raise ObjectError(INVALID)
    original = src[:]
    if abs(step) == 1:
        # Visit the leading edge first so a contiguous run moves as one
        # while disjoint runs keep their gaps unless pinned at the edge.
        scan = range(len(src)-2, -1, -1) if step > 0 else range(1, len(src))
        for i in scan:
            if src[i].paint.token in chosen and src[i+step].paint.token not in chosen:
                src[i], src[i+step] = src[i+step], src[i]
    else:
        src[:] = [s for s in src if s.paint.token not in chosen]
        if edge:
            index = next((i for i, s in enumerate(dst) if s.paint.token == target), None)
            if index is None:
                raise ObjectError(INVALID)
            # PDF paints back to front. The panel lists the frontmost row first.
            index += int(edge < 0)
        else:
            index = 0 if step == -2 else len(dst)
        dst[index:index] = moving
    if src == original:
        raise ObjectError("Výběr už je na tomto místě.")

    if paired:
        for unit in moving:
            if unit.paint.token in back_slots:
                src.insert(src.index(unit), back_slots[unit.paint.token])

    # Project the transferred paints into the common coordinate system to
    # extend only the destination boxes. Original clips stay with each child.
    if destination:
        sample = emit(moving)
        with pdf.Pdf.new() as probe:
            probe.pages.append(page)
            temp = probe.pages[0]
            temp.Contents = probe.make_stream(pdf.unparse_content_stream(sample))
            temp.Resources = probe.copy_foreign(document.make_indirect(resources))
            local = pikepdf_operators(temp)
            graphics = list(draws(temp, local))
            boxes = [selected_bounds(temp, local, graphics, graphics)[0]] if graphics else []
            if any(s.paint.kind == "text" for s in moving):
                boxes.extend(r["bounds"] for r in describe_text(temp)["objects"])
            if len(graphics) != sum(s.paint.kind != "text" for s in moving) or not boxes:
                raise ObjectError(UNSAFE)
        for slot in destination:
            l, b, r, t = slot.box
            for x0, y0, x1, y1 in boxes:
                l, b, r, t = min(l, x0-1), min(b, y0-1), max(r, x1+1), max(t, y1+1)
            slot.box = (l, b, r, t)

    # Replace occurrences bottom-up. Never change a shared PDF Form in place.
    for siblings, slot in reversed(opened):
        if not slot.children:
            siblings.remove(slot)
            continue
        local_resources = pdf.Dictionary(resources)
        body = emit(slot.children)
        # Keep unrelated ancestors and sibling copies out of the new Form.
        refs = {str(args[0]) for args, op in body if str(op) == "Do"}
        local_resources.XObject = pdf.Dictionary({k: resources.XObject[k] for k in refs})
        form = copy_group_contents(document, slot.form, body, local_resources)
        form.BBox = pdf.Array(slot.box)
        if "/Matrix" in form:
            del form["/Matrix"]
        if any(s.paint.kind == "text" for s in slot.children):
            form.PBTextGroup = True
        elif "/PBTextGroup" in form and "/PBCaptionGroup" not in form:
            del form["/PBTextGroup"]
        slot.state = []
        slot.body = [add_group_reference(resources.XObject, form)]

    content = [*ops[:start], *emit(left+roots+right, start), *tail, *ops[end:]]
    if frames:
        new_form = copy_group_contents(document, frames[-1][0], content, resources)
        if any(s.paint.kind == "text" for s in moving):
            if any(str(op) in ("Tj", "TJ") for _, op in content):
                new_form.PBTextGroup = True
            elif "/PBTextGroup" in new_form and "/PBCaptionGroup" not in new_form:
                del new_form["/PBTextGroup"]
        write_group_branch(document, page, frames, new_form)
        remap = {k: k for k in tracked}
    else:
        remap = remap_content_tokens(ops, content, tracked)
        page.obj.Resources = resources
        page.obj.Contents = document.make_stream(pdf.unparse_content_stream(content))
    path = "/".join(map(str, (*base, *(s.position for s in destination))))
    focus = next(s.position for s in moving if s.paint.token == anchor)
    moved = None if path else dict(object_tokens=[s.position for s in moving if s.paint.kind != "text"],
                                   text_tokens=[s.position for s in moving if s.paint.kind == "text"])
    return focus, [s.position for s in moving], path, remap, moved
