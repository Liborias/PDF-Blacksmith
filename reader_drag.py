"""Render a bounded region of an in-memory PDF move."""

from io import BytesIO
import math

import pikepdf as pdf

from object_edit import ObjectError, modify_page
from proof import box_options, page_size
from reader_render import render_screen
from text_move import transform_selection
from working_view import copy_view_catalog


def preview_region(page, view):
    bounds, zoom = view.get("drag_bounds"), view.get("drag_zoom")
    if (not isinstance(bounds, list) or len(bounds) != 4
            or not all(type(x) in (int, float) and 0 <= x <= 1 for x in bounds)
            or bounds[0] >= bounds[2] or bounds[1] >= bounds[3]
            or type(zoom) not in (int, float) or not 0 < zoom <= 64):
        raise ObjectError("Náhled přesunu nemá platné rozměry.")
    box, _ = box_options(view)
    wide, high = page_size(page, box)
    if view.get("rotation", 0) % 180:
        wide, high = high, wide
    # Use the screen scale where possible and bound large visible regions.
    width, height = (bounds[2]-bounds[0])*wide, (bounds[3]-bounds[1])*high
    zoom = min(zoom, 1520/max(width, height), math.sqrt(1_400_000/(width*height)))
    full_w, full_h = max(1, math.floor(wide*zoom+0.5)), max(1, math.floor(high*zoom+0.5))
    x, y = min(full_w-1, math.floor(bounds[0]*full_w)), min(full_h-1, math.floor(bounds[1]*full_h))
    r, b = max(x+1, math.ceil(bounds[2]*full_w)), max(y+1, math.ceil(bounds[3]*full_h))
    return dict(zoom=zoom, x=x, y=y, width=r-x, height=b-y), (x/full_w, y/full_h, r/full_w, b/full_h)


def drag_preview(document, page, number, operators, candidates, edit, selected, view):
    if not edit.get("tokens") and not selected:
        raise ObjectError("Vyberte obsah k přesunu.")
    region, display = preview_region(page, view)
    # Match the edit's drawing order and blend against the real backdrop.
    # This document is private to the preview request and is never saved.
    if selected or edit.get("operation") in {"scale_selection", "rotate_selection", "skew_selection"}:
        transform_selection(document, page, operators, candidates, edit, selected)
    else:
        modify_page(document, page, operators, candidates, {**edit, "operation": "move"})
    with pdf.Pdf.new() as sample:
        sample.add_pages_from(document, [number-1], forms="preserve", outlines="ignore")
        copy_view_catalog(document, sample)
        sample.remove_unreferenced_resources()
        buffer = BytesIO()
        sample.save(buffer, fix_metadata_version=False)
        rendered = render_screen(sample, buffer.getvalue(), {**view, "page": 1, "region": region}, "")
    if rendered is None:
        raise ObjectError("Náhled přesunu se nepodařilo vykreslit.")
    return {**rendered, "drag_bounds": display}
