"""Transform native PDF paint using the existing font and graphics state."""

from decimal import Decimal
from itertools import groupby
from math import isfinite

import pikepdf as pdf

from object_edit import ObjectError, clip_point, draw_transform, isolated_move_span, selected_page_items, transformed_draw
from object_placement import placed_clips, translated_placed_draw
from text_edit import (IDENTITY, SCALE_RESTORE, TextError, code_size, decoration_rects,
                       instruction, invert, orientation_matrix, show_items, source_objects,
                       strike_marks, text_tree, transform_point, underline_marks)


def show_groups(entry, selected_codes, step):
    def pieces():
        index = 0
        for value in show_items(entry):
            if selected_codes is None:
                yield True, value
            elif isinstance(value, pdf.String):
                data = bytes(value)
                size = len(data) // step
                for selected, indices in groupby(range(size), lambda i: index+i in selected_codes):
                    indices = list(indices)
                    yield selected, pdf.String(data[step*indices[0]:step*(indices[-1]+1)])
                index += size
            else:
                yield False, value

    for selected, group in groupby(pieces(), key=lambda item: item[0]):
        yield selected, [value for _, value in group]


def moved_show(entry, selected_codes, step, x_adjustment, rise, vertical, tracked=None):
    """Apply and compensate the displacement without changing the text advance."""
    commands = []
    for selected, values in show_groups(entry, selected_codes, step):
        if selected:
            if vertical:
                commands.append(instruction("Ts", rise+vertical))
            values = [-x_adjustment, *values, x_adjustment]
        paint = instruction("TJ", pdf.Array(values))
        commands.append(paint)
        if selected and tracked is not None:
            tracked.add(id(paint))
        if selected and vertical:
            commands.append(instruction("Ts", rise))
    return commands


def transformed_show(entry, selected_codes, step, local):
    # cm leaves the text matrix and its advances alone. Undo the graphics
    # transform explicitly: restoring q/Q inside BT can reset PDFium's advance.
    # Keep extra precision so rounding a reciprocal does not shift later text.
    apply = instruction("cm", *(Decimal(str(value)) for value in local))
    restore = instruction("cm", *(Decimal(str(value)) for value in invert(local)))
    commands = []
    for selected, values in show_groups(entry, selected_codes, step):
        if selected:
            commands.append(apply)
        commands.append(instruction("TJ", pdf.Array(values)))
        if selected:
            commands.extend((instruction("MP", SCALE_RESTORE), restore))
    return commands


def selected_text_runs(page, selected):
    if not isinstance(selected, list) or not 1 <= len(selected) <= 4000:
        raise ObjectError("Vyberte platný text k přesunu.")
    context = {}
    _, sources = text_tree(page, move_context=context)
    runs = source_objects(page, sources)
    indexed = {run["block_token"]: run for run in runs if run["block_token"]}
    chosen_runs = {}
    for item in selected:
        if not isinstance(item, dict):
            raise ObjectError("Neplatný výběr textu.")
        token, glyphs = item.get("token"), item.get("glyphs")
        if type(token) is not int or token not in indexed or token in chosen_runs or not isinstance(glyphs, list):
            raise ObjectError("Tento text nelze bezpečně přesunout. Výběr zůstal na původním místě.")
        run = indexed[token]
        count = len(run["glyphs"])
        if not glyphs or any(type(index) is not int or not 0 <= index < count for index in glyphs):
            raise ObjectError("Výběr textu se mezitím změnil. Vyberte jej znovu.")
        chosen_runs[token] = run, set(glyphs)
    return runs, chosen_runs, sources, context


def selection_transform(edit):
    operation = edit.get("operation")
    if operation not in {"scale_selection", "rotate_selection", "skew_selection", "flip_selection"}:
        return (*IDENTITY[:4], *clip_point(edit.get("delta"), "posun")), 0
    anchor = clip_point(edit.get("anchor"), "kotva")
    if operation == "flip_selection":
        axis = edit.get("selection_axis")
        if axis not in ("x", "y"):
            raise ObjectError("Osa zrcadlení výběru je neplatná.")
        angle, linear = 0, (-1, 0, 0, 1) if axis == "x" else (1, 0, 0, -1)
    elif operation == "rotate_selection":
        angle = edit.get("selection_angle", 0)
        if type(angle) not in (int, float) or not -180 <= angle <= 180:
            raise ObjectError("Úhel otočení výběru je neplatný.")
        linear = orientation_matrix(angle)
    elif operation == "skew_selection":
        shear = edit.get("selection_shear")
        if (not isinstance(shear, list) or len(shear) != 2 or
                any(type(value) not in (int, float) or not -2 <= value <= 2 for value in shear) or
                shear[0] and shear[1]):
            raise ObjectError("Zkosení výběru musí mít jednu platnou osu.")
        angle, linear = 0, (1, shear[1], shear[0], 1)
    else:
        factors = edit.get("selection_scales", [edit.get("selection_scale")]*2)
        if (not isinstance(factors, list) or len(factors) != 2 or
                any(type(value) not in (int, float) or not .05 <= value <= 20 for value in factors)):
            raise ObjectError("Měřítko výběru musí být v rozsahu 5 až 2 000 %.")
        angle, linear = 0, (factors[0], 0, 0, factors[1])
    unshifted = (*linear, 0, 0)
    x, y = transform_point(unshifted, anchor)
    return (*linear, anchor[0]-x, anchor[1]-y), angle


def transform_selection(document, page, operators, candidates, edit, selected):
    transform, angle = selection_transform(edit)
    operation = edit.get("operation")
    moving = operation == "move_selection"
    reflecting = operation == "flip_selection"
    items, widgets, indexed = selected_page_items(document, page, candidates, edit) if edit.get("tokens") else ([], [], {})
    if not (items or widgets or selected):
        raise ObjectError("Vyberte platný obsah k přesunu.")
    retain = (moving or reflecting) and edit.get("retain_selection") is True
    if reflecting and (widgets or selected):
        raise ObjectError("Pro zrcadlení vyberte pouze grafické objekty.")
    if widgets and operation == "skew_selection":
        raise ObjectError("Pro zkosení vyberte obsah bez formulářových polí.")
    if widgets and angle:
        raise ObjectError("Pro otočení vyberte obsah bez formulářových polí.")
    for token in widgets:
        widget = indexed[token]
        x, y, right, top = map(float, widget.Rect)
        widget.Rect = pdf.Array((*transform_point(transform, (x, y)), *transform_point(transform, (right, top))))
    spans = [isolated_move_span(operators, item) for item in items]
    clips = placed_clips(operators, spans) if moving else {}
    graphics, object_anchors = {}, set()
    for item, span in zip(items, spans, strict=True):
        if retain:
            # The original paint instruction remains the selection anchor.
            object_anchors.add(id(operators[item.end-1]))
        for index in range(span.first+1, span.end+1):
            graphics[index] = []
        clip = clips.get(span.first)
        graphics[span.first+1] = (translated_placed_draw(operators, span, transform, clip) if clip else
                                  transformed_draw(operators, span, transform))

    if selected:
        runs, chosen_runs, sources, context = selected_text_runs(page, selected)
    else:
        runs, chosen_runs, sources, context = (), {}, {}, {}
    moved_shows = (set(), set()) if retain else None
    translations, moved_glyphs, blocks, decorations = {}, {}, {}, {}
    for token, (run, chosen) in chosen_runs.items():
        count = len(run["glyphs"])
        matrix, (scale, rise), root, graphic_matrix = context[token]
        moved_glyphs[token] = len(chosen)
        if root in graphics:
            continue  # The containing Form is already translated as a whole.
        source, index, style, _, _, _ = sources[token]
        font = style[0]
        if font is None:
            raise ObjectError("Původní písmo textu se nepodařilo najít.")
        if font.get("/Subtype") == pdf.Name.Type0:
            encoding = font.get("/Encoding")
            if str(encoding).endswith("-V") or isinstance(encoding, pdf.Stream) and encoding.get("/WMode", 0) != 0:
                raise ObjectError("Tento svisle sázený text nelze bezpečně přesunout.")
        step = code_size(font)
        raw_codes = None
        if len(chosen) != count:
            if not step or not run["glyph_indices"]:
                raise ObjectError("U tohoto kódování písma vyberte celý textový objekt.")
            raw_codes = {run["glyph_indices"][i] for i in chosen}
        try:
            local = draw_transform(graphic_matrix, transform)
            underline = underline_marks(source, index)
            strike = strike_marks(source, index)
            underline_selected = underline and not root and decoration_rects(source, underline.start-1)[0].start+1 in graphics
            if strike or underline and not underline_selected:
                if len(chosen) != count:
                    if strike:
                        raise ObjectError("Vyberte celý přeškrtnutý úsek textu.")
                    raise ObjectError("Vyberte celý podtržený úsek textu.")
                decorations[token] = local, not underline_selected
            if not moving:
                translations[token] = transformed_show(source[index-1], raw_codes, step, local)
                continue
            a, b, c, d, _, _ = invert(matrix)
        except TextError as exc:
            raise ObjectError(str(exc)) from exc
        dx, dy = transform[4:]
        horizontal, vertical = a*dx+c*dy, b*dx+d*dy
        size = style[1]*scale/100
        if not size or not all(map(isfinite, (size, rise, horizontal, vertical))):
            raise ObjectError("Text má neplatnou transformaci.")
        translations[token] = moved_show(source[index-1], raw_codes, step, horizontal*1000/size, rise, vertical,
                                         moved_shows[0] if moved_shows is not None else None)

    for run in runs:
        token, block = run["block_token"], run["block"]
        if not block or not token:
            continue
        root = context[token][2]
        key = root, block["id"]
        if root in graphics:
            continue
        if token in translations:
            blocks.setdefault(key, transform)
    for run in runs:
        token, block = run["block_token"], run["block"]
        if block and token and (key := (context[token][2], block["id"])) in blocks:
            if moved_glyphs.get(token, 0) != len(run["glyphs"]):
                blocks[key] = None  # A split block will be inferred from its new layout.

    try:
        content, _ = text_tree(page, document, translations=translations, graphics=graphics, blocks=blocks,
                               decorations=decorations, moved_shows=moved_shows)
    except TextError as exc:
        raise ObjectError(str(exc)) from exc
    page.obj.Contents = document.make_stream(pdf.unparse_content_stream(content))
    if retain:
        # Relocate by operator position in the rewritten streams. Content and
        # geometry can legitimately be identical for several different paints.
        paths = dict.fromkeys(moved_shows[1])
        if paths:
            text_tree(page, show_paths=paths)
        return {
            "text_tokens": sorted(token for token in paths.values() if token is not None),
            "object_tokens": [*widgets, *(position for position, entry in enumerate(content, 1)
                                         if id(entry) in object_anchors)],
        }
