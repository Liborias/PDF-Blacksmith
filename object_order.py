"""Reorder adjacent page paints in their original graphics and marked-content context."""

from itertools import chain, pairwise

import pikepdf as pdf

from object_edit import ObjectError, PATH, STATE
from text_edit import instruction


def apply_state(operators, layers):
    """Retain the graphics state and any complete clip, discarding closed saves."""
    path = []
    clip = False
    for op in operators:
        name = str(op.operator)
        if name in PATH and not clip:
            path.append(op)
        elif name in {"W", "W*"} and path and not clip:
            path.append(op)
            clip = True
        elif name == "n":
            if clip:
                layers[-1].extend((*path, op))
            path, clip = [], False
        elif path:
            return False
        elif name == "q":
            layers.append([])
        elif name == "Q":
            if len(layers) == 1:
                return False
            layers.pop()
        elif name in STATE:
            layers[-1].append(op)
        else:
            return False  # Text, shadings, and marked-content boundaries stay in order.
    return not path


def minimum_graphics_depth(gaps):
    depth = minimum = 0
    for gap in gaps:
        for op in gap:
            name = str(op.operator)
            depth += (name == "q") - (name == "Q")
            minimum = min(minimum, depth)
    return minimum


def common_graphics_start(operators, start, gaps):
    # Rewind only through state-setting operators when a gap restores an
    # earlier graphics save. A prior unselected paint is a boundary.
    required = -minimum_graphics_depth(gaps)
    while required:
        if start == 0:
            return None
        start -= 1
        name = str(operators[start].operator)
        if name not in STATE | PATH | {"W", "W*", "n"}:
            return None
        required += (name == "Q") - (name == "q")
    return start


def close_local_scopes(operators, end, layers):
    while len(layers) > 1 and end < len(operators) and str(operators[end].operator) == "Q":
        end += 1
        layers.pop()
    return end


def remaining_state(layers):
    yield from layers[0]
    for layer in layers[1:]:
        yield instruction("q")
        yield from layer


def order_plan(operators, first, second):
    between = operators[first.end:second.first]
    start = common_graphics_start(operators, first.first, (between,))
    if start is None:
        return None
    layers = [[]]
    if not apply_state(operators[start:first.first], layers):
        return None
    first_state = list(chain.from_iterable(layers))
    if not apply_state(between, layers):
        return None
    second_state = list(chain.from_iterable(layers))

    # Consume immediate restores of scopes local to this pair. No state from
    # either isolated paint leaks into the following original content.
    end = close_local_scopes(operators, second.end, layers)
    return start, end, first_state, second_state, layers


def describe_order_neighbors(operators, candidates, objects):
    visible = {item["token"]: item for item in objects}
    for first, second in pairwise(candidates):
        if first.token not in visible or second.token not in visible:
            continue
        if order_plan(operators, first, second) is not None:
            visible[first.token]["front_neighbor"] = second.token
            visible[second.token]["back_neighbor"] = first.token
            visible[first.token]["group_neighbor"] = second.token
        else:
            # Grouping a longer sequence may share an earlier saved state
            # that a pair cannot reach without crossing another member.
            gap = operators[first.end:second.first]
            if apply_state(gap, [[] for _ in range(1-minimum_graphics_depth((gap,)))]):
                visible[first.token]["group_neighbor"] = second.token


def reorder_object(document, page, operators, candidates, edit, blocked, tracked):
    token, expected = edit.get("token"), edit.get("order_neighbor")
    if type(token) is not int or type(expected) is not int:
        raise ObjectError("Vyberte jeden grafický objekt.")
    index = next((i for i, item in enumerate(candidates) if item.token == token), -1)
    neighbor = index + (1 if edit["operation"] == "raise_object" else -1)
    if index < 0 or not 0 <= neighbor < len(candidates):
        raise ObjectError("Objekt už je na kraji pořadí kresby.")
    if candidates[neighbor].token != expected or {token, expected}.intersection(blocked):
        raise ObjectError("Sousední objekt se mezitím změnil, je skrytý nebo zamčený.")
    first, second = sorted((candidates[index], candidates[neighbor]), key=lambda item: item.first)
    plan = order_plan(operators, first, second)
    if plan is None:
        raise ObjectError("Mezi těmito objekty nelze bezpečně změnit pořadí kresby.")

    start, end, first_state, second_state, layers = plan
    content = [*operators[:start],
               instruction("q"), *second_state, *operators[second.first:second.end], instruction("Q"),
               instruction("q"), *first_state, *operators[first.first:first.end], instruction("Q"),
               *remaining_state(layers), *operators[end:]]
    positions = remap_content_tokens(operators, content, (*tracked, token))
    retained = {"object_tokens": [positions[token]], "text_tokens": []}
    page.obj.Contents = document.make_stream(pdf.unparse_content_stream(content))
    return retained, {key: positions[key] for key in tracked if key in positions}


def remap_content_tokens(operators, content, tokens):
    # Surviving original paint commands retain identity even when their
    # geometry and operands are identical.
    positions = {id(op): i for i, op in enumerate(content, 1)}
    return {key: key if key < 0 else positions[id(operators[key-1])]
            for key in tokens if key < 0 or (0 < key <= len(operators) and id(operators[key-1]) in positions)}
