"""Translate individual paints out of the viewport of an Adobe placed PDF."""

from dataclasses import dataclass
from math import isfinite

import pikepdf as pdf

from object_edit import PAINT, draw_transform, transformed_draw
from object_order import apply_state, remaining_state
from text_edit import IDENTITY, TextError, compose, instruction, invert


@dataclass(frozen=True)
class PlacedClip:
    rectangle: tuple
    replay: tuple
    depth: int


def graphics_context(operators):
    for op in operators:
        name = str(op.operator)
        if name in PAINT:
            # Keep clipping paths and clear paths as their original paint did.
            yield pdf.ContentStreamInstruction([], pdf.Operator("n"))
        elif name not in {"Do", "sh", "INLINE IMAGE", "BX", "EX"}:
            yield op


def placed_clips(operators, spans):
    """Find active rectangular viewport clips and the state at each move."""
    positions = {span.first for span in spans}
    if not positions:
        return {}
    result = {}
    marks, depth = [], 0
    layers, rectangle = None, None
    frame_depth = cursor = 0
    for index, op in enumerate(operators[:max(positions)+1]):
        if index in positions and layers is not None and index >= cursor:
            if apply_state(graphics_context(operators[cursor:index]), layers):
                result[index] = PlacedClip(rectangle, tuple(remaining_state(layers)), len(layers))
                cursor = index
            else:
                # Replaying text or an unfamiliar graphics construct is unsafe.
                layers = None
        name = str(op.operator)
        if name in {"BMC", "BDC"}:
            placed = name == "BDC" and len(op.operands) == 2 and op.operands[0] == pdf.Name.PlacedPDF
            marks.append(depth if placed else -1)
        elif name == "EMC" and marks:
            marks.pop()
        elif name == "q":
            if layers is None and marks and marks[-1] == depth:
                frame = operators[index+1:index+4]
                if [str(entry.operator) for entry in frame] in (["re", "W", "n"], ["re", "W*", "n"]):
                    try:
                        numbers = tuple(map(float, frame[0].operands))
                    except (TypeError, ValueError, OverflowError):
                        numbers = ()
                    if len(numbers) == 4 and all(map(isfinite, numbers)) and numbers[2] and numbers[3]:
                        layers, rectangle = [[]], numbers
                        frame_depth, cursor = depth+1, index+4
            depth += 1
        elif name == "Q":
            depth -= 1
            if depth < frame_depth:
                layers = None
    return result


def translated_placed_draw(operators, span, transform, clip):
    paint = transformed_draw(operators, span, transform)
    if clip is None or transform[4:] == (0, 0):
        return paint
    matrix = IDENTITY
    for op in clip.replay:
        if str(getattr(op, "operator", "")) == "cm":
            matrix = compose(matrix, tuple(map(float, op.operands)))
    try:
        outer = compose(span.matrix, invert(matrix))
        dx, dy = draw_transform(outer, transform)[4:]
    except TextError:
        return paint
    x, y, width, height = clip.rectangle
    reopen = instruction("q")
    clip_path = instruction("W"), instruction("n")
    close = [instruction("Q") for _ in range(clip.depth)]
    # Close only the placement's active saves, paint in a translated copy of
    # its viewport, then resume at the exact original paint slot and state.
    return [*close, reopen, instruction("re", x+dx, y+dy, width, height), *clip_path, *clip.replay,
            *paint, *close, reopen, instruction("re", *clip.rectangle), *clip_path, *clip.replay]
