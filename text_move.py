"""Transform native PDF paint using the existing font and graphics state."""

from decimal import Decimal
from itertools import groupby
from math import isfinite

import pikepdf as pdf

from object_edit import ObjectError, clip_point, draw_transform, isolated_move_span, selected_page_items, transformed_draw
from text_edit import (SCALE_RESTORE, TextError, code_size, instruction, invert, show_items, source_objects,
                       strike_marks, text_tree, underline_marks)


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


def moved_show(entry, selected_codes, step, x_adjustment, rise, vertical):
    """Apply and compensate the displacement without changing the text advance."""
    commands = []
    for selected, values in show_groups(entry, selected_codes, step):
        if selected:
            if vertical:
                commands.append(instruction("Ts", rise+vertical))
            values = [-x_adjustment, *values, x_adjustment]
        commands.append(instruction("TJ", pdf.Array(values)))
        if selected and vertical:
            commands.append(instruction("Ts", rise))
    return commands


def scaled_show(entry, selected_codes, step, local):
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
    if edit.get("operation") != "scale_selection":
        return 1, clip_point(edit.get("delta"), "posun")
    factor = edit.get("selection_scale")
    if type(factor) not in (int, float) or not .05 <= factor <= 20:
        raise ObjectError("Měřítko výběru musí být v rozsahu 5 až 2 000 %.")
    anchor = clip_point(edit.get("anchor"), "kotva")
    return factor, tuple((1-factor)*value for value in anchor)


def transform_selection(document, page, operators, candidates, edit, selected):
    factor, offset = selection_transform(edit)
    scaling = edit.get("operation") == "scale_selection"
    items, widgets, indexed = selected_page_items(document, page, candidates, edit) if edit.get("tokens") else ([], [], {})
    for token in widgets:
        widget = indexed[token]
        widget.Rect = pdf.Array([factor*float(value)+offset[i%2] for i, value in enumerate(widget.Rect)])
    graphics = {}
    for item in items:
        item = isolated_move_span(operators, item)
        for index in range(item.first+1, item.end+1):
            graphics[index] = []
        graphics[item.first+1] = transformed_draw(operators, item, factor, offset)

    runs, chosen_runs, sources, context = selected_text_runs(page, selected)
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
            local = draw_transform(graphic_matrix, factor, offset)
            underline = underline_marks(source, index)
            strike = strike_marks(source, index)
            if strike or underline and (root or underline.start+1 not in graphics):
                if len(chosen) != count:
                    if strike:
                        raise ObjectError("Vyberte celý přeškrtnutý úsek textu.")
                    raise ObjectError("Vyberte celý podtržený úsek textu.")
                decorations[token] = factor, local[4], local[5]
            if scaling:
                translations[token] = scaled_show(source[index-1], raw_codes, step, local)
                continue
            a, b, c, d, _, _ = invert(matrix)
        except TextError as exc:
            raise ObjectError(str(exc)) from exc
        horizontal, vertical = a*offset[0]+c*offset[1], b*offset[0]+d*offset[1]
        size = style[1]*scale/100
        if not size or not all(map(isfinite, (size, rise, horizontal, vertical))):
            raise ObjectError("Text má neplatnou transformaci.")
        translations[token] = moved_show(source[index-1], raw_codes, step, horizontal*1000/size, rise, vertical)

    for run in runs:
        token, block = run["block_token"], run["block"]
        if not block or not token:
            continue
        root = context[token][2]
        key = root, block["id"]
        if root in graphics:
            continue
        if token in translations:
            blocks.setdefault(key, (factor, *offset))
    for run in runs:
        token, block = run["block_token"], run["block"]
        if block and token and (key := (context[token][2], block["id"])) in blocks:
            if moved_glyphs.get(token, 0) != len(run["glyphs"]):
                blocks[key] = None  # A split block will be inferred from its new layout.

    try:
        content, _ = text_tree(page, document, translations=translations, graphics=graphics, blocks=blocks,
                               decorations=decorations)
    except TextError as exc:
        raise ObjectError(str(exc)) from exc
    page.obj.Contents = document.make_stream(pdf.unparse_content_stream(content))
