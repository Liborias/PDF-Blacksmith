"""Group complete text and graphics, keeping transparency Forms intact."""
from math import isfinite

import pikepdf as pdf

from object_edit import (ObjectError, PATH, STATE, TEXT, draws, group_backings, object_form, selected_bounds,
                         selected_draws)
from text_edit import (IDENTITY, TextError, compose, describe_text, instruction,
                       invert, pikepdf_operators, show_items, strike_marks, transform_point, underline_marks)

INVALID = "Vyberte celé textové objekty a odemčenou grafiku na jedné stránce."


def text_members(page, operators, selection, blocked):
    if not isinstance(selection, list) or not 1 <= len(selection) <= 4000:
        raise ObjectError(INVALID)
    runs = {run["block_token"]: run for run in describe_text(page)["objects"] if run["editable"]}
    chosen = {}
    for part in selection:
        if not isinstance(part, dict):
            raise ObjectError(INVALID)
        key, glyphs = part.get("token"), part.get("glyphs")
        if (type(key) is not int or not 1 <= key <= len(operators) or key in chosen or
                key in blocked or key not in runs or not isinstance(glyphs, list) or not glyphs or
                any(type(i) is not int for i in glyphs) or
                sorted(glyphs) != list(range(len(runs[key]["glyphs"])))):
            raise ObjectError(INVALID)
        chosen[key] = runs[key]
    return chosen


def paint_span(ops, runs, items):
    # A text object includes BT..ET and, for editor-created frames, the
    # enclosing PBTextBlock metadata and its decoration paints.
    covered = {i for item in items for i in range(item.first, item.end)}
    selected = {token-1 for token in runs}
    marks, saves, pairs = [], [], []
    bt = None
    selected_shows = 0
    for i, op in enumerate(ops):
        name = str(op.operator)
        if name == "q":
            saves.append(i)
        elif name == "Q":
            if not saves:
                raise ObjectError(INVALID)
            pairs.append((saves.pop(), i))
        elif name in ("BDC", "BMC"):
            marks.append((i, selected_shows))
        elif name == "EMC":
            if not marks:
                raise ObjectError(INVALID)
            begin, previous_count = marks.pop()
            pairs.append((begin, i))
            args = ops[begin].operands
            if len(args) == 2 and isinstance(args[1], pdf.Dictionary) and "/PBTextBlock" in args[1]:
                if selected_shows != previous_count:
                    selected.update((begin, i))
        elif i+1 in runs:
            if bt is None or name not in ("Tj", "TJ"):
                raise ObjectError(INVALID)
            selected_shows += 1
        elif name == "BT":
            if bt is not None:
                raise ObjectError(INVALID)
            bt = i
        elif name == "ET":
            if bt is None:
                raise ObjectError(INVALID)
            if any(j+1 in runs for j in range(bt, i)):
                selected.update((bt, i))
            bt = None
    if saves or marks or bt is not None or selected_shows != len(runs):
        raise ObjectError(INVALID)
    for token in runs:
        for decoration in (underline_marks(ops, token), strike_marks(ops, token)):
            covered.update(i-1 for i in decoration)
    indices = covered | selected
    start, stop = min(indices), max(indices)
    # Saves and marked content can cross. Walk only newly included ranges
    # until both stacks balance, even if a tag ends outside a save.
    partners = dict(pairs)
    partners.update((right, left) for left, right in pairs)
    pending = [(start, stop)]
    while pending:
        lo, hi = pending.pop()
        for i in range(lo, hi+1):
            peer = partners.get(i, i)
            if peer < start:
                pending.append((peer, start-1))
                start = peer
            elif peer > stop:
                pending.append((stop+1, peer))
                stop = peer
    return start, stop+1, covered


def is_caption(form):
    if "/Group" not in form or "/Ref" in form or form.get("/Subtype") != pdf.Name.Form:
        return False
    try:
        names = [str(op.operator) for op in pikepdf_operators(form)]
    except (pdf.PdfError, ValueError, TypeError):
        return False
    return (names.count("Tj")+names.count("TJ") >= 1 and
            not (set(names) - STATE - TEXT - {"BMC", "BDC", "EMC"}))


def caption_group(document, page, ops, candidates, edit, selection, blocked):
    # A caption is a complete, text-only transparency Form. Never turn its
    # child into editable page text or move unrelated paints with it.
    items = selected_draws(candidates, edit)
    if len(items) < 2 or any(item.token in blocked for item in items):
        raise ObjectError("Vyberte alespoň dva odemčené objekty.")
    # Match the occurrence-local indices produced by captionMembers. A
    # single visual title can be split across multiple fonts / TJ calls.
    captions = {}
    for run in describe_text(page)["objects"]:
        if owner := run.get("group_owner"):
            captions.setdefault(owner, []).extend(run["glyphs"])
    if not isinstance(selection, list) or not selection:
        raise ObjectError(INVALID)
    members = {item.token: item for item in items}
    for part in selection:
        token = part.get("token") if isinstance(part, dict) else None
        if type(token) is not int or token not in captions or token not in members or members[token].kind != "form":
            raise ObjectError("Titulek není samostatným objektem na této stránce.")
        glyphs = part.get("glyphs")
        if glyphs is not None:
            chars = captions[token]
            if (not isinstance(glyphs, list) or not glyphs or
                    any(type(i) is not int or not 0 <= i < len(chars) for i in glyphs) or
                    len(set(glyphs)) != len(glyphs) or
                    not {i for i, g in enumerate(chars) if not g["text"].isspace()}.issubset(glyphs)):
                raise ObjectError("Pro seskupení vyberte celý titulek.")
        form = page.resources.XObject[ops[token-1].operands[0]]
        if not is_caption(form):
            raise ObjectError("Skupina průhlednosti obsahuje další kresbu. Vyberte ji celou ve Vrstvách.")
    # Also preserve interleaved fills when the caption is the final paint.
    if items[0].kind == "path" and any(items[0].end <= c.first < items[-2].first
                                      and c.token not in members for c in candidates):
        return group_span(document, page, ops, candidates, items, {}, blocked, caption=True)
    if any(str(op.operator) in {"Tj", "TJ", "Do", "sh", "INLINE IMAGE", "S", "s", "f", "F", "f*", "B", "B*", "b", "b*"}
           for op in ops[items[-1].end:]):
        return group_span(document, page, ops, candidates, items, {}, blocked, caption=True)
    return project_group(document, page, ops, candidates, items, {})


def project_group(document, page, ops, candidates, items, runs):
    """Keep the original order inside a group, but allow it to come forward."""
    from object_edit import ObjectDraw, isolated_paint, omit_draws
    paints = list(items)
    boxes = [selected_bounds(page, ops, candidates, items)[0]]
    # Move only self-contained text objects. Leave the state changes in the
    # page for following text, removing just the selected show instructions.
    if runs:
        begin = None
        found = set()
        for i, op in enumerate(ops):
            name = str(op.operator)
            if name == "BT":
                begin = i
            elif name == "ET" and begin is not None:
                chunk = ops[begin:i+1]
                shows = [j+1 for j in range(begin, i) if str(ops[j].operator) in ("Tj", "TJ")]
                if any(k in runs for k in shows):
                    if (not all(k in runs for k in shows) or
                            any(runs[k].get("block") or underline_marks(ops,k) or strike_marks(ops,k) for k in shows) or
                            any(str(o.operator) not in TEXT for o in chunk) or
                            not any(str(o.operator) == "Tf" for o in ops[begin:shows[0]-1]) or
                            any(str(o.operator) == "Tr" and int(o.operands[0]) >= 4 for o in chunk)):
                        raise ObjectError("Vyberte celý samostatný textový blok bez textového ořezu a dekorací.")
                    paints.append(ObjectDraw(begin, i+1, "text", IDENTITY))
                    found.update(shows)
                begin = None
        if found != set(runs):
            raise ObjectError(INVALID)
        boxes.extend(r["bounds"] for r in runs.values())
    bounds = [min(b[0] for b in boxes), min(b[1] for b in boxes),
              max(b[2] for b in boxes), max(b[3] for b in boxes)]
    paints = isolated_paint(ops, sorted(paints, key=lambda item: item.first))
    # Do not duplicate structural tags for unrelated paragraphs.
    cleaned = []
    for op in paints:
        args, name = op
        if str(name) == "BDC" and len(args) == 2 and isinstance(args[1], pdf.Dictionary) and "/MCID" in args[1]:
            op = instruction("BMC", pdf.Name.Artifact)
        cleaned.append(op)
    resources = pdf.Dictionary(page.resources)
    l, b, r, t = bounds
    form = object_form(document, resources, (l-1,b-1,r+1,t+1), cleaned)
    form.PBObjectGroup = form.PBTextGroup = True
    if not runs:
        form.PBCaptionGroup = True
    page.obj.Resources = pdf.Dictionary(resources)
    page.obj.Resources.XObject = pdf.Dictionary(resources.get("/XObject", {}))
    key = page.add_resource(form, pdf.Name.XObject, prefix="PBGroup")
    # Start with a clean graphics state. The group becomes the frontmost paint.
    removed = {id(ops[k-1]) for k in runs}
    remaining = [op for op in omit_draws(ops, items) if id(op) not in removed]
    content = [instruction("q"), *remaining, instruction("Q"), instruction("Do", key)]
    return content, {"object_tokens": [len(content)], "text_tokens": []}


def group_text(document, page, ops, candidates, edit, selection, view):
    blocked = set(view.get("blocked_objects", ())) | set(view.get("blocked_text", ()))
    if edit.get("grouping") == "caption":
        return caption_group(document, page, ops, candidates, edit, selection, blocked)
    runs = text_members(page, ops, selection, blocked)
    has_graphics = "token" in edit or edit.get("tokens", []) != []
    items = selected_draws(candidates, edit) if has_graphics else []
    if len(runs)+len(items) < 2 or any(item.token in blocked for item in items):
        raise ObjectError(INVALID)
    return group_span(document, page, ops, candidates, items, runs, blocked)


def group_span(document, page, ops, candidates, items, runs, blocked, *, caption=False):
    start, end, covered = paint_span(ops, runs, items)
    selected = covered | {k-1 for k in runs}
    if any(i+1 in blocked for i in range(start, end)):
        raise ObjectError(INVALID)
    # Separate complete paints only. Both streams replay the same state,
    # and the page retains its original state for all subsequent paints.
    other = set()
    for item in candidates:
        if start <= item.first and item.end <= end and item.first not in covered:
            other.update(range(item.first, item.end))
    other.update(i for i in range(start, end)
                 if str(ops[i].operator) in ("Tj", "TJ") and i+1 not in runs)
    prefix = ops[:start]
    anchor = max(selected)
    if other:
        if max(other) > max(selected) or other & selected:
            raise ObjectError(INVALID)
        # A partial text object would change the advance of later glyphs.
        shows = set()
        for i in range(start, end):
            name = str(ops[i].operator)
            if name in ("BT", "Tm", "Td", "TD", "T*"):
                # These reset the text position independently of the advance
                # of the preceding show. Keep them in both streams.
                shows.clear()
            elif name in ("Tj", "TJ"):
                shows.add(i in selected)
            elif name == "Tr" and int(ops[i].operands[0]) >= 4:
                raise ObjectError(INVALID)
            if len(shows) > 1:
                raise ObjectError(INVALID)
        if caption:
            # A title may be painted long after its panel, above unrelated
            # cards. Anchor at the last artwork, before later overlays.
            artwork = [item.end-1 for item in items if item.kind != "form" or
                       not is_caption(page.resources.XObject[ops[item.first].operands[0]])]
            if artwork:
                anchor = max(artwork)
    matrix, stack = IDENTITY, []
    for op in ops[:start]:
        name = str(op.operator)
        if name == "q":
            stack.append(matrix)
        elif name == "Q":
            matrix = stack.pop()
        elif name == "cm":
            matrix = compose(matrix, tuple(map(float, op.operands)))
    # Replay persistent state outside the Form, including font changes used
    # by following text. Closed saves need no replay.
    state = [[]]
    marked = []
    page_tags = set()
    # A placed photo often has a local path W n before its Do. Keep the
    # complete path in the Form, including the surrounding save/restore.
    clip_ops = set()
    for i in range(start, end):
        if str(ops[i].operator) in ("W", "W*") and i+1 < end and str(ops[i+1].operator) == "n":
            j = i
            while j > start and str(ops[j-1].operator) in PATH:
                j -= 1
            if j < i and str(ops[j].operator) in ("m", "re"):
                clip_ops.update(range(j, i+2))
    for i in range(start, end):
        op = ops[i]
        name = str(op.operator)
        if i in covered or i in other:
            continue
        if name in ("Tj", "TJ"):
            if i+1 not in runs:
                raise ObjectError(INVALID)
        elif name == "q":
            state.append([])
        elif name == "Q":
            if len(state) == 1:
                raise ObjectError(INVALID)
            state.pop()
        elif i in clip_ops and len(state) > 1:
            continue
        elif name == "BMC" or (name == "BDC" and len(op.operands) == 2 and
                               isinstance(op.operands[1], pdf.Dictionary) and
                               "/ActualText" not in op.operands[1]):
            tagged = name == "BDC" and "/MCID" in op.operands[1]
            marked.append(tagged)
            if tagged:
                page_tags.add(i)
        elif name == "EMC" and marked:
            if marked.pop():
                page_tags.add(i)
        elif name in STATE | TEXT:
            state[-1].append(op)
        else:
            raise ObjectError(INVALID)
    if marked or len(state) != 1:
        raise ObjectError(INVALID)
    boxes = [r["bounds"] for r in runs.values()]
    if items:
        boxes.append(selected_bounds(page, ops, candidates, items)[0])
    inverse = invert(matrix)
    corners = [transform_point(inverse, (x, y)) for l, b, r, t in boxes
               for x in (l-1, r+1) for y in (b-1, t+1)]
    xs, ys = zip(*corners)
    bounds = min(xs), min(ys), max(xs), max(ys)
    if not all(map(isfinite, bounds)):
        raise ObjectError(INVALID)
    resources = pdf.Dictionary(page.resources)
    # MCIDs belong to the page structure tree. Never duplicate those IDs
    # inside a Form or on split. With intervening paints the page replay
    # already contains the original markers.
    before = {i for i in other if i < anchor}
    after = other - before

    def replay(keep, omit_tags=False):
        if not keep:
            return []
        omitted = selected | (other - keep)
        if omit_tags:
            omitted.update(page_tags)
        return [instruction("q"), *(ops[i] for i in range(start, end) if i not in omitted),
                instruction("Q")]

    # A selected fill below an intervening paint cannot be lifted above it
    # without changing the page. Paint it separately but keep one selection.
    rear = None
    lower = set()
    if caption and before:
        boundary = min(before)
        early = [item for item in items if item.end <= boundary]
        if early and all(item.kind == "path" for item in early):
            lower = {i for item in early for i in range(item.first, item.end)}
            back_ops = [ops[i] for i in range(start, end)
                        if i not in page_tags and i not in other and (i not in selected or i in lower)]
            rear = object_form(document, resources, bounds, back_ops)
            rear.PBBacking = True
    prefix.extend(replay(before))
    suffix = replay(after, omit_tags=bool(before))
    if page_tags and not other:
        prefix.extend(ops[i] for i in sorted(page_tags))
    paints = [ops[i] for i in range(start, end) if i not in other and i not in page_tags and i not in lower]
    form = object_form(document, resources, bounds, paints)
    form.PBObjectGroup = True
    if runs or caption:
        form.PBTextGroup = True
    if caption:
        form.PBCaptionGroup = True
    existing = resources.get("/XObject", {})
    numbers = [x.get("/PBGroupNumber") for x in existing.values() if isinstance(x, pdf.Stream)]
    form.PBGroupNumber = 1+max((n for n in numbers if type(n) is int and 0 < n < 2**63-1), default=0)
    page.obj.Resources = pdf.Dictionary(resources)
    page.obj.Resources.XObject = pdf.Dictionary(existing)
    key = page.add_resource(form, pdf.Name.XObject, prefix="PBGroup")
    if rear is not None:
        form.PBBackingForm = rear
        back_key = page.add_resource(rear, pdf.Name.XObject, prefix="PBBack")
        prefix.insert(start, instruction("Do", back_key))
    content = [*prefix, instruction("Do", key), *suffix, *state[0], *ops[end:]]
    return content, {"object_tokens": [len(prefix)+1], "text_tokens": []}


def split_text(page, ops, candidates, edit, view):
    items = selected_draws(candidates, edit)
    item = items[0]
    if (len(items) != 1 or item.kind != "form" or item.token in view.get("blocked_objects", ())
            or not is_text_group(page, ops, edit)):
        raise ObjectError(INVALID)
    form = page.resources.XObject[ops[item.first].operands[0]]
    if (form.get("/PBObjectGroup") is not True or
            any(k in form for k in ("/Group", "/OC", "/StructParent", "/StructParents", "/Ref"))):
        raise ObjectError(INVALID)
    resources = pdf.Dictionary(page.resources)
    for category, entries in form.Resources.items():
        if category == "/ProcSet":
            continue
        merged = pdf.Dictionary(resources.get(category, {}))
        for key, value in entries.items():
            if key in merged and merged[key] != value:
                raise ObjectError("Zdroje skupiny mají konflikt s jiným objektem.")
            merged[key] = value
        resources[category] = merged
    children = pikepdf_operators(form)
    depth = 0
    for op in children:
        name = str(op.operator)
        depth += (name == "q") - (name == "Q")
        if depth < 0:
            raise ObjectError(INVALID)
    if depth:
        raise ObjectError(INVALID)
    if form.get("/PBCaptionGroup") is not True and not any(str(op.operator) in ("Tj", "TJ") for op in children):
        # The last direct text paints may now belong to a nested subgroup.
        if not any(str(op.operator) == "Do" and isinstance(child := resources.get("/XObject", {}).get(
                str(op.operands[0])), pdf.Stream) and child.get("/PBObjectGroup") is True for op in children):
            raise ObjectError(INVALID)
    prefix = [instruction("q")]
    if "/Matrix" in form:
        prefix.append(instruction("cm", *form.Matrix))
    start = item.first + len(prefix)
    page.obj.Resources = resources
    content = [*ops[:item.first], *prefix, *children, instruction("Q"), *ops[item.end:]]
    text = [start+i for i, op in enumerate(children, 1)
            if str(op.operator) in ("Tj", "TJ") and
            any(isinstance(value, pdf.String) and bytes(value) for value in show_items(op))]
    decorations = {index for token in text
                   for marks in (underline_marks(children, token-start), strike_marks(children, token-start))
                   for index in marks}
    graphics = [start+child.token for child in draws(page, children) if child.token not in decorations]
    if "/PBBackingForm" in form:
        back = group_backings(page, ops, candidates).get(item.token)
        if back is None or back.token in view.get("blocked_objects", ()):
            raise ObjectError(INVALID)
        rear = form.PBBackingForm
        body = pikepdf_operators(rear)
        parts = list(draws(page, body, resources=rear.Resources))
        if not parts or any(part.kind != "path" for part in parts) or "/Matrix" in rear:
            raise ObjectError(INVALID)
        content[back.first:back.end] = [instruction("q"), *body, instruction("Q")]
        shift = len(body)+1
        graphics = [back.first+1+part.token for part in parts] + [t+shift for t in graphics]
        text = [t+shift for t in text]
    return content, {"object_tokens": graphics, "text_tokens": text}


def is_text_group(page, ops, edit):
    """Distinguish these Forms from ordinary graphics-only C2 groups."""
    token = edit.get("token")
    if type(token) is not int or not 1 <= token <= len(ops):
        return False
    op = ops[token-1]
    if str(op.operator) != "Do" or len(op.operands) != 1:
        return False
    form = page.resources.get("/XObject", {}).get(str(op.operands[0]))
    return isinstance(form, pdf.Stream) and form.get("/PBTextGroup") is True


def edit_text_group(document, page, ops, edit, selection, view):
    candidates = list(draws(page, ops))
    try:
        if edit["operation"] == "group_objects":
            content, moved = group_text(document, page, ops, candidates, edit, selection, view)
        elif edit["operation"] == "ungroup_objects" and not selection:
            content, moved = split_text(page, ops, candidates, edit, view)
        else:
            raise ObjectError(INVALID)
    except TextError as exc:
        raise ObjectError(INVALID) from exc
    page.obj.Contents = document.make_stream(pdf.unparse_content_stream(content))
    positions = {id(op): i for i, op in enumerate(content, 1)}
    remap = {key: key if key < 0 else positions[id(ops[key-1])]
             for key in view.get("track_working_tokens", ())
             if key < 0 or (0 < key <= len(ops) and id(ops[key-1]) in positions)}
    return moved, remap


def replacement_target(page, ops, sources, roots, tokens):
    """Locate the edited occurrence before text_tree clones the selected Form."""
    owners = {roots.get(t, 0) for t in tokens}
    groups = [i for i in owners if i and is_text_group(page, ops, {"token": i})]
    if not groups:
        return None
    if len(owners) != 1 or len({id(sources[t][0]) for t in tokens}) != 1:
        raise TextError("Upravujte vždy text z jedné skupiny.")
    root = groups[0]
    first = min(tokens, key=lambda t: sources[t][1])
    form = page.resources.XObject[ops[root-1].operands[0]]
    if pdf.unparse_content_stream(sources[first][0]) != pdf.unparse_content_stream(pikepdf_operators(form)):
        raise TextError("Nejprve vyberte text přímo uvnitř skupiny.")
    return root, sources[first][1], sources[first][4]


def write_group_replacement(document, page, original, commands, target, group):
    # Only the cloned occurrence may change. The original resource can still
    # be referenced by other groups or pages.
    root, show, outer = target
    call = original[root-1]
    if not isinstance(call, tuple) or str(call[1]) != "Do":
        raise TextError("Výskyt skupiny se změnil.")
    form = page.resources.XObject[call[0][0]]
    if form.get("/PBTextGroup") is not True:
        raise TextError("Nelze určit cílovou skupinu.")
    children = pikepdf_operators(form)
    matrix, stack, marks = outer, [], 0
    for pos, op in enumerate(children, 1):
        name = str(op.operator)
        if name == "q":
            stack.append(matrix)
        elif name == "Q" and stack:
            matrix = stack.pop()
        elif name == "cm":
            matrix = compose(matrix, tuple(map(float, op.operands)))
        elif name in ("BDC", "BMC"):
            marks += 1
        elif name == "EMC":
            marks -= 1
        if pos >= show and name in ("ET", "EMC") and not marks:
            break
    else:
        raise TextError("Nelze zachovat pořadí textu ve skupině.")
    resources = pdf.Dictionary(form.Resources)
    fonts = pdf.Dictionary(resources.get("/Font", {}))
    for operands, operator in commands:
        if str(operator) == "Tf":
            key = operands[0]
            font = page.resources.Font[key]
            if key in fonts and fonts[key] != font:
                raise TextError("Název písma je ve skupině již obsazen.")
            fonts[key] = font
    resources.Font = fonts
    form.Resources = resources
    local = [instruction("q"), instruction("cm", *invert(matrix)), *commands, instruction("Q")]
    form.write(pdf.unparse_content_stream([*children[:pos], *local, *children[pos:]]))
    page.obj.Contents = document.make_stream(pdf.unparse_content_stream(original))
    # A longer replacement may extend beyond the old Form crop.
    boxes = [r["bounds"] for r in describe_text(page)["objects"]
             if r.get("block") and r["block"]["id"] == group]
    if boxes:
        to_form = invert(outer)
        points = [transform_point(to_form, (x, y)) for l, b, r, t in boxes
                  for x in (l-1, r+1) for y in (b-1, t+1)]
        xs, ys = zip(*points)
        l, b, r, t = map(float, form.BBox)
        form.BBox = pdf.Array([min(l, *xs), min(b, *ys), max(r, *xs), max(t, *ys)])
