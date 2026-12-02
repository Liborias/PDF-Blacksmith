"""Translate native PDF text using the existing font and text state."""

from itertools import groupby
from math import isfinite

import pikepdf as pdf

from object_edit import ObjectError, clip_point, isolated_move_span, move_widgets, selected_page_items, translated_draw
from text_block import remove_glyphs
from text_edit import (TextError, code_size, instruction, invert, show_items, source_objects,
                       strike_fragment, strike_marks, text_tree, underline_marks)


def moved_show(entry, selected_codes, step, x_adjustment, rise, vertical):
    """Apply and compensate the displacement without changing the text advance."""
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

    commands = []
    for selected, group in groupby(pieces(), key=lambda item: item[0]):
        values = [value for _, value in group]
        if selected:
            if vertical:
                commands.append(instruction("Ts", rise+vertical))
            values = [-x_adjustment, *values, x_adjustment]
        commands.append(instruction("TJ", pdf.Array(values)))
        if selected and vertical:
            commands.append(instruction("Ts", rise))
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


def selected_text_paint(page, items, selected):
    """Generate opposite text selections while preserving each show operation's advance."""
    _, choices, sources, context = selected_text_runs(page, selected)
    shapes = {index for item in items for index in range(item.first+1, item.end+1)}
    show, remove, keep, discard, clean_strikes, selected_strikes = set(), {}, {}, set(), {}, {}
    for token, (run, chosen) in choices.items():
        if context[token][2] in shapes:
            continue  # The selected Form already includes this text and its appearance.
        operators, index, style, independent, _, _ = sources[token]
        advances = run["advances"]
        complete = len(chosen) == len(run["glyphs"])
        if advances:
            codes = {run["glyph_indices"][glyph] for glyph in chosen}
            step, entry = code_size(style[0]), operators[index-1]
            remove[token] = remove_glyphs(entry, step, advances, codes)
            if not complete:
                others = set(range(len(advances)))-codes
                keep[token] = remove_glyphs(entry, step, advances, others)
                if marks := strike_marks(operators, index):
                    clean_strikes[token] = strike_fragment(operators, marks, len(advances), others)
                    selected_strikes[token] = strike_fragment(operators, marks, len(advances), codes)
        elif complete and independent:
            remove[token] = instruction("TJ", pdf.Array())
        else:
            raise ObjectError("Náhled části tohoto písma nelze sestavit.")
        if complete:
            discard.add(token)
        show.add(token)
    return (shapes, show), remove, keep, discard, clean_strikes, selected_strikes


def move_selection(document, page, operators, candidates, edit, selected):
    delta = clip_point(edit.get("delta"), "posun")
    items, widgets, indexed = selected_page_items(document, page, candidates, edit) if edit.get("tokens") else ([], [], {})
    move_widgets((indexed[token] for token in widgets), delta)
    graphics = {}
    for item in items:
        item = isolated_move_span(operators, item)
        for index in range(item.first+1, item.end+1):
            graphics[index] = []
        graphics[item.first+1] = translated_draw(operators, item, delta)

    runs, chosen_runs, sources, context = selected_text_runs(page, selected)
    translations, moved_glyphs, blocks, decoration_offsets = {}, {}, {}, {}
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
            underline = underline_marks(source, index)
            strike = strike_marks(source, index)
            if strike or underline and (root or underline.start+1 not in graphics):
                if len(chosen) != count:
                    if strike:
                        raise ObjectError("Pro přesun vyberte celý přeškrtnutý úsek textu.")
                    raise ObjectError("Pro přesun vyberte celý podtržený úsek textu.")
                a, b, c, d, _, _ = invert(graphic_matrix)
                decoration_offsets[token] = a*delta[0]+c*delta[1], b*delta[0]+d*delta[1]
            a, b, c, d, _, _ = invert(matrix)
        except TextError as exc:
            raise ObjectError(str(exc)) from exc
        horizontal, vertical = a*delta[0]+c*delta[1], b*delta[0]+d*delta[1]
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
            blocks.setdefault(key, delta)
    for run in runs:
        token, block = run["block_token"], run["block"]
        if block and token and (key := (context[token][2], block["id"])) in blocks:
            if moved_glyphs.get(token, 0) != len(run["glyphs"]):
                blocks[key] = None  # A split block will be inferred from its new layout.

    content, _ = text_tree(page, document, translations=translations, graphics=graphics, blocks=blocks,
                           decoration_offsets=decoration_offsets)
    page.obj.Contents = document.make_stream(pdf.unparse_content_stream(content))
