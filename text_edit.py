"""Read text with PDFium and replace positioned runs in PDF content streams."""

from base64 import b64encode
from collections import Counter
from contextlib import closing
from ctypes import byref, c_double, c_float, c_int, c_ubyte, c_uint, c_ulong, c_ushort, c_void_p, cast
from io import BytesIO
from math import atan2, cos, degrees, hypot, isfinite, radians, sin
from pathlib import Path
import re
from struct import iter_unpack, pack

import pikepdf as pdf
import pypdfium2 as pdfium

from proof import BOXES, page_box
from embedded_fonts import embedded_truetype, unicode_codes


raw = pdfium.raw
IDENTITY = (1, 0, 0, 1, 0, 0)
PAINT = {"Tj", "TJ", "'", '"'}
POSITION = {"Tm", "Td", "TD", "T*", "'", '"', "ET"}
FAMILIES = ("LiberationSans", "LiberationSerif", "LiberationMono")
UNDERLINE = pdf.Name.PBUnderline
STRIKE = pdf.Name.PBStrike
SCALE_RESTORE = pdf.Name.PBSelectionScaleRestore
SCRIPT_SCALE = .75


class TextError(ValueError):
    pass


def instruction(name, *operands):
    return list(operands), pdf.Operator(name)


def compose(outer, inner):
    a, b, c, d, e, f = outer
    g, h, i, j, k, l = inner
    return a*g+c*h, b*g+d*h, a*i+c*j, b*i+d*j, a*k+c*l+e, b*k+d*l+f


def orientation_matrix(degrees):
    quarter = {0: IDENTITY[:4], 90: (0, 1, -1, 0), 180: (-1, 0, 0, -1), 270: (0, -1, 1, 0)}
    if degrees % 360 in quarter:
        return quarter[degrees % 360]
    angle = radians(degrees)
    c, s = cos(angle), sin(angle)
    return c, s, -s, c


def transform_point(matrix, point):
    a, b, c, d, x, y = matrix
    u, v = point
    return a*u+c*v+x, b*u+d*v+y


def invert(matrix):
    a, b, c, d, e, f = matrix
    det = a*d-b*c
    if abs(det) < 1e-12:
        raise TextError("Tento text má neplatnou transformaci.")
    return d/det, -b/det, -c/det, a/det, (c*f-d*e)/det, (b*e-a*f)/det


def positions(operators, resources, *, include_dependent=False, paint_parameters=None, inherited=(100., 0.)):
    ctm, line, leading, mode, saved = IDENTITY, IDENTITY, 0, 0, []
    scale, rise = inherited
    independent, in_text = True, False
    usable = set()
    for index in range(len(operators)-1, -1, -1):
        name = str(operators[index].operator)
        if name in PAINT:
            if independent and name in ("Tj", "TJ"):
                usable.add(index)
            independent = name in ("'", '"')
        elif name in POSITION:
            independent = True
    states, text_tokens, marked = {}, [], []
    clipping = False
    properties = resources.get("/Properties", pdf.Dictionary())
    for index, entry in enumerate(operators):
        name = str(entry.operator)
        operands = entry.operands
        if name == "q":
            saved.append((ctm, leading, mode, scale, rise))
        elif name == "Q" and saved:
            ctm, leading, mode, scale, rise = saved.pop()
        elif name == "Tr":
            mode = int(operands[0])
        elif name == "Tz":
            scale = float(operands[0])
        elif name == "Ts":
            rise = float(operands[0])
        elif name in ("BMC", "BDC"):
            value = operands[1] if name == "BDC" else None
            if isinstance(value, pdf.Name):
                value = properties.get(value)
            marked.append(isinstance(value, pdf.Dictionary) and "/ActualText" in value)
        elif name == "EMC" and marked:
            marked.pop()
        elif name == "cm":
            ctm = compose(ctm, tuple(map(float, operands)))
        elif name == "BT":
            in_text, line, clipping = True, IDENTITY, False
            text_tokens.clear()
        elif name == "ET":
            in_text = False
            if clipping:
                for token in text_tokens:
                    states.pop(token, None)
        elif name == "TL":
            leading = float(operands[0])
        elif name == "Tm":
            line = tuple(map(float, operands))
        elif name in ("Td", "TD"):
            x, y = map(float, operands)
            if name == "TD":
                leading = -y
            line = compose(line, (1, 0, 0, 1, x, y))
        elif name in ("T*", "'", '"'):
            line = compose(line, (1, 0, 0, 1, 0, -leading))
        if paint_parameters is not None and name in PAINT | {"Do"}:
            paint_parameters[index+1] = scale, rise
        if in_text and name in PAINT:
            clipping |= mode >= 4
            if (mode in (0, 2) and (index in usable or include_dependent and name in ('Tj', 'TJ'))
                    and not any(marked)):
                token = index + 1
                states[token] = ctm, line
                text_tokens.append(token)
    return states


def object_key(obj):
    return cast(obj.raw, c_void_p).value


def union(first, second):
    if first is None:
        return second
    return min(first[0], second[0]), min(first[1], second[1]), max(first[2], second[2]), max(first[3], second[3])


def after_text_paint(operators, token):
    after = token
    while after < len(operators):
        entry = operators[after]
        if str(entry.operator) == "Ts":
            after += 1
        elif (str(entry.operator) == "MP" and list(entry.operands) == [SCALE_RESTORE]
              and after+1 < len(operators) and str(operators[after+1].operator) == "cm"):
            after += 2
        else:
            break
    return after


def underline_marks(operators, token):
    after = after_text_paint(operators, token)
    following = operators[after:after+2]
    if ([str(entry.operator) for entry in following] == ["ET", "BMC"]
            and tuple(following[1].operands) == (UNDERLINE,)):
        rectangles, stop = decoration_rects(operators, after+1)
        if len(rectangles) == 1:
            return range(after+2, stop+1)
    return range(0)


def has_underline(operators, token):
    return bool(underline_marks(operators, token))


def decoration_rects(operators, start):
    """Return zero-based rectangle indices and the end of one marked decoration."""
    transformed = [str(op.operator) for op in operators[start+1:start+3]] == ["q", "cm"]
    first = start + (3 if transformed else 1)
    cursor = first
    while cursor < len(operators) and str(operators[cursor].operator) == "re" and len(operators[cursor].operands) == 4:
        cursor += 1
    tail = ["f", "Q", "EMC"] if transformed else ["f", "EMC"]
    if cursor > first and [str(op.operator) for op in operators[cursor:cursor+len(tail)]] == tail:
        return range(first, cursor), cursor+len(tail)
    return range(0), start


def strike_end(operators, start):
    return decoration_rects(operators, start)[1]


def strike_marks(operators, token):
    if token == 0:
        return range(0)
    underline = underline_marks(operators, token)
    start = underline.stop-1 if underline else token
    if not underline:
        start = after_text_paint(operators, start)
        if start >= len(operators) or str(operators[start].operator) != "ET":
            return range(0)
        start += 1
    if (start < len(operators) and str(operators[start].operator) == "BMC"
            and tuple(operators[start].operands) == (STRIKE,)):
        return range(start+1, strike_end(operators, start)+1)
    return range(0)


def strike_fragment(operators, marks, code_count, keep):
    """Keep rectangles for retained PDF character codes in the original coordinates."""
    indices, end = decoration_rects(operators, marks.start-1)
    rectangles = operators[indices.start:indices.stop]
    if len(rectangles) != code_count:
        raise TextError("Část tohoto přeškrtnutého úseku nelze bezpečně upravit.")
    retained = [rect for index, rect in enumerate(rectangles) if index in keep]
    return [*operators[marks.start-1:indices.start], *retained, *operators[indices.stop:end]] if retained else []


def transformed_decoration(operators, marks, matrix):
    start = marks.start-1
    indices, end = decoration_rects(operators, start)
    rectangles = operators[indices.start:indices.stop]
    if indices.start == start+3:
        old = tuple(map(float, operators[start+2].operands))
        matrix = compose(matrix, old)
    a, b, c, d, x, y = matrix
    if abs(b) < 1e-12 and abs(c) < 1e-12 and a > 0 and d > 0:
        changed = []
        for rectangle in rectangles:
            left, bottom, width, height = map(float, rectangle.operands)
            changed.append(instruction("re", a*left+x, d*bottom+y, a*width, d*height))
        return [operators[start], *changed, instruction("f"), operators[end-1]]
    return [operators[start], instruction("q"), instruction("cm", *matrix), *rectangles,
            instruction("f"), instruction("Q"), operators[end-1]]


def source_styles(operators, resources, marked, initial_color=(), initial_spacing=0.):
    fonts = resources.get("/Font", pdf.Dictionary())
    font, size, tracking, spacing, color = None, 0, 0, initial_spacing, initial_color
    stack, output = [], {}
    for token, entry in enumerate(operators, 1):
        name, args = str(entry.operator), entry.operands
        if name == "q":
            stack.append((font, size, tracking, spacing, color))
        elif name == "Q" and stack:
            font, size, tracking, spacing, color = stack.pop()
        elif name == "Tf":
            font, size = fonts.get(args[0]), float(args[1])
        elif name == "Tc":
            tracking = float(args[0])
        elif name == "Tw":
            spacing = float(args[0])
        elif name == '"':
            spacing, tracking = map(float, args[:2])
        elif name in ("g", "rg", "k", "cs"):
            color = (entry,)
        elif name in ("sc", "scn"):
            color = (*[item for item in color if str(item.operator) == "cs"], entry)
        if token in marked:
            output[token] = font, size, tracking, spacing, color
    return output


def show_items(entry):
    return [entry.operands[0]] if str(entry.operator) == "Tj" else entry.operands[0]


def code_size(font):
    if font is None:
        return 0
    if font.Subtype == pdf.Name.Type0:
        return 2 if font.get("/Encoding") == pdf.Name("/Identity-H") else 0
    return 1 if font.Subtype in (pdf.Name.Type1, pdf.Name.TrueType, pdf.Name.MMType1) else 0


def source_widths(font, step, codes):
    """Get advances from PDF character codes, even when they differ from Unicode."""
    if step == 1:
        widths = font.get("/Widths", [])
        first = int(font.get("/FirstChar", 0))
        return {code: float(widths[code-first]) for code in codes if 0 <= code-first < len(widths)}
    descendant = font.DescendantFonts[0]
    widths = {code: float(descendant.get("/DW", 1000)) for code in codes}
    rules = iter(descendant.get("/W", []))
    for first, values in zip(rules, rules):
        first = int(first)
        if isinstance(values, pdf.Array):
            for code in codes:
                if 0 <= code-first < len(values):
                    widths[code] = float(values[code-first])
        else:
            last, width = int(values), float(next(rules))
            for code in codes:
                if first <= code <= last:
                    widths[code] = width
    return widths


def rendered_widths(font, step, codes):
    """Match PDFium's TrueType advances without changing the saved font metrics.

    PDFium truncates fractional Widths/W entries before applying text spacing
    and TJ adjustments. Accumulated fractions can otherwise make an editable
    replaced line fail the origin check, particularly in dependent text runs.
    """
    widths = source_widths(font, step, codes)
    face = font if step == 1 else font.DescendantFonts[0]
    if str(face.get("/Subtype")) in ("/TrueType", "/CIDFontType2"):
        return {code: int(value) for code, value in widths.items()}
    return widths


def glyph_advances(entry, style, font, glyphs, matrix, code_text, *, restore_spaces=False):
    source, size, tracking, spacing, *_ = style
    step = code_size(source)
    if not step or not glyphs or size <= 0:
        return None
    strings = [bytes(item) for item in show_items(entry) if isinstance(item, pdf.String)]
    if any(len(value) % step for value in strings):
        return None
    try:
        inverse = invert(matrix)
        codes = {int.from_bytes(value[offset:offset+step], "big") for value in strings
                 for offset in range(0, len(value), step)}
        widths = rendered_widths(source, step, codes)
    except (TextError, AttributeError, IndexError, TypeError, ValueError, StopIteration):
        return None
    advances, indices, count, position, start = [], [], 0, 0.0, None
    missing = {}
    for value in show_items(entry):
        if not isinstance(value, pdf.String):
            position -= float(value)
            continue
        data = bytes(value)
        for offset in range(0, len(data), step):
            code = int.from_bytes(data[offset:offset+step], "big")
            width = widths.get(code)
            text = code_text.get(code, "")
            glyph = glyphs[count] if count < len(glyphs) else None
            matches_text = glyph and (not restore_spaces or (text == " ") == (glyph["text"] == " "))
            x, y = glyph["origin"] if glyph else (0, 0)
            origin = inverse[0]*x + inverse[2]*y + inverse[4]
            if start is None and matches_text:
                start = origin-position*size/1000
            delta = origin-start-position*size/1000 if start is not None else 0
            tolerance = max(.08, size*.012)
            if matches_text and abs(delta) <= tolerance:
                indices.append(len(advances))
                count += 1
            elif not (text.isspace() or step == 1 and code == 32) or glyph and delta < -tolerance:
                return None
            elif restore_spaces and text == " " and width is not None:
                missing[len(advances)] = position, width
            if width is None:
                if glyph is None:
                    return None
                measured = c_float()
                if not raw.FPDFFont_GetGlyphWidth(font, ord(glyph["text"]), 1000, byref(measured)):
                    return None
                width = measured.value
            advance = width + 1000 * (tracking + (spacing if step == 1 and code == 32 else 0)) / size
            if not isfinite(advance):
                return None
            advances.append(advance)
            position += advance
    if count != len(glyphs):
        return None
    if missing and len(advances) == count + len(missing):
        original = iter(glyphs)
        glyphs = [space_glyph(matrix, size, start+missing[i][0]*size/1000, missing[i][1]*size/1000)
                  if i in missing else next(original) for i in range(len(advances))]
        indices = list(range(len(advances)))
    return advances, indices, glyphs


def space_glyph(matrix, size, x, advance):
    corners = [compose(matrix, (1, 0, 0, 1, cx, cy))[4:]
               for cx in (x, x+max(.01, advance)) for cy in (-.22*size, .78*size)]
    xs, ys = zip(*corners)
    origin = compose(matrix, (1, 0, 0, 1, x, 0))[4:]
    return dict(text=" ", origin=origin, bounds=(min(xs), min(ys), max(xs), max(ys)))


def authored_space_glyphs(entry, style, size, matrix, code_maps):
    """Keep editable whitespace-only spans that PDFium omits from the text layer."""
    font, _, tracking, *_ = style
    step = code_size(font)
    if step != 2 or "/ToUnicode" not in font:
        return []
    key = font.objgen
    if key not in code_maps:
        code_maps[key] = unicode_codes(font)
    codes = code_maps[key]
    items = show_items(entry)
    spaces = {code for code, text in codes.items() if text == " "}
    if not spaces:
        return []
    widths = rendered_widths(font, step, spaces)
    result, x = [], 0.
    for item in items:
        if not isinstance(item, pdf.String):
            x -= float(item)*size/1000
            continue
        data = bytes(item)
        if len(data) % step:
            return []
        for offset in range(0, len(data), step):
            code = int.from_bytes(data[offset:offset+step], "big")
            if code not in widths:
                return []
            advance = widths[code]*size/1000
            result.append(space_glyph(matrix, size, x, advance))
            x += advance + tracking
    return result


def integer_marks(text, names):
    result = {}
    for mark_index in range(raw.FPDFPageObj_CountMarks(text)):
        handle = raw.FPDFPageObj_GetMark(text, mark_index)
        for name in names:
            value = c_int()
            if raw.FPDFPageObjMark_GetParamIntValue(handle, name.encode("ascii"), value):
                if name in result:
                    return {}
                result[name] = value.value
    return result


def stored_block(text, group):
    if group <= 0:
        return None
    block = integer_marks(text, ("PBWidth", "PBFirstX", "PBFirstY", "PBAngle", "PBAlign",
                                 "PBLeading", "PBTracking", "PBRow", "PBParagraph", "PBWordWrap", "PBBold", "PBItalic",
                                 "PBFixedWidth", "PBSpaceAfter", "PBAngleMicro", "PBFrameShear"))
    required = ("PBWidth", "PBFirstX", "PBFirstY", "PBAngle", "PBAlign", "PBLeading", "PBTracking",
                "PBRow", "PBParagraph", "PBWordWrap")
    if not all(name in block for name in required):
        return None
    return dict(id=group, width=block["PBWidth"]/1000,
                origin=(block["PBFirstX"]/1000, block["PBFirstY"]/1000),
                rotation=block.get("PBAngleMicro", block["PBAngle"]*1_000_000)/1_000_000,
                shear=block.get("PBFrameShear", 0)/100_000,
                alignment=block["PBAlign"], leading=block["PBLeading"]/1000, tracking=block["PBTracking"]/1000,
                row=block["PBRow"], paragraph=block["PBParagraph"], word_wrap=bool(block["PBWordWrap"]),
                fixed_width=bool(block.get("PBFixedWidth")), space_after=bool(block.get("PBSpaceAfter")),
                bold=block.get("PBBold"), italic=block.get("PBItalic"))


def mark_blob(handle, key, limit):
    length = c_ulong()
    if not raw.FPDFPageObjMark_GetParamBlobValue(handle, key, None, 0, byref(length)) or not 0 < length.value <= limit:
        return b""
    data = (c_ubyte*length.value)()
    if not raw.FPDFPageObjMark_GetParamBlobValue(handle, key, data, len(data), byref(length)):
        return b""
    return bytes(data)


def stored_paragraph_spacing(text):
    for index in range(raw.FPDFPageObj_CountMarks(text)):
        handle = raw.FPDFPageObj_GetMark(text, index)
        data = mark_blob(handle, b"PBParagraphSpacing", 256*4)
        if not data:
            continue
        if len(data) % 4:
            return {}
        pairs = list(iter_unpack(">HH", data))
        baseline = integer_marks(text, ("PBBaselineOffset",)).get("PBBaselineOffset", -1)
        if not 0 <= baseline <= 1200000 or any(max(pair) > 2400 for pair in pairs):
            return {}
        paragraphs = [dict(before=before/20, after=after/20) for before, after in pairs]
        indents = mark_blob(handle, b"PBParagraphIndents", len(pairs)*6)
        if len(indents) == len(pairs)*6:
            values = list(iter_unpack(">HHh", indents))
            side_limit, first_limit = (round(mm*1440/25.4) for mm in (80, 40))
            if all(max(left, right) <= side_limit and abs(first) <= first_limit for left, right, first in values):
                for paragraph, (left, right, first) in zip(paragraphs, values):
                    paragraph.update(left=left/20, right=right/20, first=first/20)
        return dict(baseline_offset=baseline/1000, paragraph_spacing=paragraphs)
    return {}


def transform_block_properties(properties, transform):
    properties = pdf.Dictionary(properties)
    if transform is None:
        del properties["/PBTextBlock"]
        return properties
    x, y = transform_point(transform, (float(properties.PBFirstX)/1000, float(properties.PBFirstY)/1000))
    properties.PBFirstX, properties.PBFirstY = round(x*1000), round(y*1000)
    if transform[:4] == IDENTITY[:4]:
        return properties

    prior = int(properties.get("/PBAngleMicro", int(properties.PBAngle)*1_000_000))/1_000_000
    shear = int(properties.get("/PBFrameShear", 0))/100_000
    basis = compose((*orientation_matrix(prior), 0, 0), (1, 0, shear, 1, 0, 0))
    a, b, c, d, _, _ = compose(transform, basis)
    # Keep layout widths along the baseline and heights perpendicular to it.
    scale_x = hypot(a, b)
    scale_y = (a*d - b*c)/scale_x
    new_shear = (a*c + b*d)/(scale_x*scale_y)
    properties.PBAngleMicro = round(degrees(atan2(b, a))*1_000_000) % 360_000_000
    properties.PBAngle = round(int(properties.PBAngleMicro)/1_000_000) % 360
    shear_units = round(new_shear*100_000)
    if abs(shear_units) > 400_000_000:
        raise TextError("Tvar upraveného textu má neplatnou transformaci.")
    if shear_units or "/PBFrameShear" in properties:
        properties.PBFrameShear = shear_units
    if abs(scale_x-1) < 1e-10 and abs(scale_y-1) < 1e-10:
        return properties

    for key, scale in (("/PBWidth", scale_x), ("/PBBaselineOffset", scale_y)):
        if key in properties:
            properties[key] = round(int(properties[key])*scale)
    for key, layout, limits, scale in (
            ("/PBParagraphSpacing", ">HH", (2400, 2400), scale_y),
            ("/PBParagraphIndents", ">HHh", (4535, 4535, 2268), scale_x)):
        value = properties.get(key)
        stride = len(limits)*2
        if not isinstance(value, pdf.String) or len(bytes(value)) % stride:
            continue
        data = bytearray()
        for row in iter_unpack(layout, bytes(value)):
            scaled = [round(field*scale) for field in row]
            if any(abs(field) > limit for field, limit in zip(scaled, limits)):
                raise TextError("Zmenšete měřítko, aby rozestupy a odsazení odstavce zůstaly upravitelné.")
            data.extend(pack(layout, *scaled))
        properties[key] = pdf.String(bytes(data))
    return properties


def text_tree(page, document=None, *, probe=False, replacements=None, discard=(),
              move_context=None, translations=None, graphics=None, blocks=None, decorations=None,
              strike_edits=None, form_roots=None, moved_shows=None, show_paths=None):
    """Assign each show an ID in page paint order, including instances of shared Forms."""
    root_operators = pikepdf_operators(page)
    sources, serial, forms = {}, len(root_operators), 0

    def visit(operators, resources, parents, outer, initial_color, root_form=0,
              inherited=(100., 0.), initial_spacing=0., call_path=()):
        nonlocal serial, forms
        states = positions(operators, resources)
        parameters = {}
        block_states = positions(operators, resources, include_dependent=True,
                                 paint_parameters=parameters, inherited=inherited)
        form_calls = {i for i, op in enumerate(operators, 1) if str(op.operator) == "Do"}
        styles = source_styles(operators, resources, block_states.keys() | form_calls, initial_color, initial_spacing)
        mapping = {}
        for index in block_states:
            if parents:
                serial += 1
                token = serial
            else:
                token = index
            mapping[index] = token
            if show_paths is not None and (path := (*call_path, index)) in show_paths:
                show_paths[path] = token
            sources[token] = (operators, index, (*styles[index], parameters[index][0]), index in states, outer, not parents)
            if form_roots is not None:
                form_roots[token] = root_form
            if move_context is not None:
                ctm, line = block_states[index]
                move_context[token] = compose(outer, compose(ctm, line)), parameters[index], root_form, compose(outer, ctm)
        edited_strikes, strike_skip, changed_decorations, decoration_skip, skip = {}, set(), {}, set(), set()
        output, new_resources, changed = [], None, False
        for index, token in mapping.items():
            if token not in discard and not (
                    decorations and token in decorations or strike_edits and token in strike_edits):
                continue
            underline, strike = underline_marks(operators, index), strike_marks(operators, index)
            if token in discard:
                skip.update(underline)
                skip.update(strike)
            if strike and strike_edits and token in strike_edits:
                edited_strikes[strike.start] = strike_edits[token]
                strike_skip.update(strike)
            if decorations and token in decorations:
                matrix, include_underline = decorations[token]
                for marks in (underline if include_underline else (), strike):
                    if marks:
                        changed_decorations[marks.start] = transformed_decoration(operators, marks, matrix)
                        decoration_skip.update(marks)
        xobjects = resources.get("/XObject", {})
        ctm, matrices = outer, []
        for index, op in enumerate(operators, 1):
            name, operands = str(op.operator), op.operands
            if name == "q":
                matrices.append(ctm)
            elif name == "Q" and matrices:
                ctm = matrices.pop()
            elif name == "cm":
                ctm = compose(ctm, tuple(map(float, operands)))
            if name == "Do" and len(parents) < 8 and forms < 256 and hasattr(xobjects, "get"):
                form = xobjects.get(operands[0])
                if (isinstance(form, pdf.Stream) and form.get("/Subtype") == pdf.Name.Form
                        and form.objgen not in parents and "/Ref" not in form
                        and "/Group" not in form):
                    matrix = form.get("/Matrix", IDENTITY)
                    try:
                        child_ops = pikepdf_operators(form)
                        child_matrix = compose(ctm, tuple(map(float, matrix)))
                    except (pdf.PdfError, ValueError, TypeError):
                        child_ops = []
                    if child_ops:
                        forms += 1
                        child_resources = form.get("/Resources")
                        if not isinstance(child_resources, pdf.Dictionary):
                            child_resources = resources
                        child, child_resources, update = visit(
                            child_ops, child_resources, (*parents, form.objgen),
                            child_matrix, styles[index][4], root_form or index,
                            parameters[index], styles[index][3],
                            (*call_path, len(output)+1) if moved_shows is not None or show_paths is not None else ())
                        if update:
                            clone = document.make_stream(pdf.unparse_content_stream(child))
                            for key, value in form.stream_dict.items():
                                if key not in ("/Length", "/Filter", "/DecodeParms", "/Resources"):
                                    clone[key] = value
                            clone.Resources = child_resources
                            if new_resources is None:
                                new_resources = pdf.Dictionary(resources)
                                new_resources.XObject = pdf.Dictionary(xobjects)
                            key_index = index
                            key = pdf.Name(f"/PBTextForm{key_index}")
                            while key in new_resources.XObject:
                                key_index += 1
                                key = pdf.Name(f"/PBTextForm{key_index}")
                            new_resources.XObject[key] = clone
                            op = instruction("Do", key)
                            changed = True
            token = mapping.get(index)
            if index in strike_skip:
                output.extend(edited_strikes.get(index, ()))
                changed = True
                continue
            if graphics is not None and not parents and index in graphics:
                output.extend(graphics[index])
                changed = True
            elif index in decoration_skip:
                output.extend(changed_decorations.get(index, ()))
                changed = True
            elif translations is not None and token in translations:
                replacement = translations[token]
                if moved_shows is not None:
                    tracked, paths = moved_shows
                    paths.update((*call_path, position) for position, entry in enumerate(replacement, len(output)+1)
                                 if id(entry) in tracked)
                output.extend(replacement)
                changed = True
            elif blocks and name == "BDC" and isinstance(operands[1], pdf.Dictionary) and "/PBTextBlock" in operands[1] and (
                    group := (root_form, int(operands[1].PBTextBlock))) in blocks:
                properties = transform_block_properties(operands[1], blocks[group])
                output.append(instruction("BDC", operands[0], properties))
                changed = True
            elif probe and not parents and name == "Do" and isinstance(xobjects, pdf.Dictionary):
                # The containing transparency Form is selectable as one object.
                # Tag the occurrence only in the private PDFium probe.
                container = xobjects.get(str(operands[0]))
                if isinstance(container, pdf.Stream) and container.get("/PBTextGroup") is True:
                    output.extend((instruction("BDC", pdf.Name.Span, pdf.Dictionary(PBSelectionGroup=index)),
                                   op, instruction("EMC")))
                    changed = True
                elif isinstance(container, pdf.Stream) and "/Group" in container:
                    output.extend((instruction("BDC", pdf.Name.Span, pdf.Dictionary(PBCaptionOwner=index)),
                                   op, instruction("EMC")))
                else:
                    output.append(op)
            elif probe and token is not None:
                output.extend((instruction("BDC", pdf.Name.Span, pdf.Dictionary(PBTextToken=token)),
                               op, instruction("EMC")))
                changed = True
            elif replacements is not None and token in replacements:
                output.append(replacements[token])
                changed = True
            elif index in skip:
                changed = True
            else:
                output.append(op)
        return output, new_resources if new_resources is not None else resources, changed

    output, resources, changed = visit(root_operators, page.resources, (), IDENTITY, ())
    if changed:
        page.obj.Resources = resources
    return output, sources


def source_stretch(matrix, horizontal_scale=100.):
    vertical = hypot(matrix[2], matrix[3])
    horizontal = hypot(matrix[0], matrix[1]) * 100/horizontal_scale
    return round(max(.25, min(4., horizontal/vertical)), 4) if vertical > .0001 else 1.


def source_objects(page, sources, *, font_catalog=None, excluded=()):
    """Tag a private one-page probe so text objects map to exact operators."""
    primary_faces, fallback_pieces = {}, []
    buffer = BytesIO()
    with pdf.Pdf.new() as probe:
        probe.pages.append(page)
        sample = probe.pages[0]
        marked, _ = text_tree(sample, probe, probe=True)
        sample.obj.Contents = probe.make_stream(pdf.unparse_content_stream(marked))
        # Probe every text object on the sheet, even outside the displayed crop.
        sample.obj.CropBox = sample.mediabox
        if "/Annots" in probe.pages[0].obj:
            del probe.pages[0].obj["/Annots"]
        probe.save(buffer)
    objects, code_maps, embedded = [], {}, {}
    seen_blocks = set()
    with pdfium.PdfDocument(buffer.getvalue()) as probe, closing(probe[0]) as native, closing(native.get_textpage()) as layer:
        native_objects = list(native.get_objects(filter=[raw.FPDF_PAGEOBJ_TEXT], textpage=layer))
        glyphs = {}
        for index in range(layer.count_chars()):
            handle = raw.FPDFText_GetTextObject(layer, index)
            if not handle or raw.FPDFText_IsGenerated(layer, index) != 0:
                continue
            code = raw.FPDFText_GetUnicode(layer, index)
            if code == 2:  # PDFium uses STX for a discretionary hyphen at a line break.
                code = ord("-")
            if not 0 < code <= 0x10ffff or 0xd800 <= code <= 0xdfff:
                continue
            x, y = c_double(), c_double()
            if not raw.FPDFText_GetCharOrigin(layer, index, byref(x), byref(y)):
                continue
            bounds = layer.get_charbox(index)
            if bounds[0] >= bounds[2] or bounds[1] >= bounds[3]:
                bounds = layer.get_charbox(index, loose=True)
            if all(map(isfinite, (*bounds, x.value, y.value))):
                glyphs.setdefault(cast(handle, c_void_p).value, []).append(
                    dict(text=chr(code), bounds=bounds, origin=(x.value, y.value)))
        for text in native_objects:
            mode = raw.FPDFTextObj_GetTextRenderMode(text)
            number = integer_marks(text, ("PBTextToken",)).get("PBTextToken", 0) if excluded or mode in (0, 2) else 0
            if number in excluded:
                continue
            token = number if mode in (0, 2) and number in sources else 0
            metadata = integer_marks(text, ("PBTextBlock", "PBScript", "PBScriptRise", "PBSmallCaps",
                                            "PBSmallCapsScale", "PBBaselineShift", "PBWordSpacing", "PBStyleFace"))
            characters = glyphs.get(object_key(text), [])
            bounds = text.get_bounds() if not text.level else None
            if text.level:
                for character in characters:
                    bounds = union(bounds, character["bounds"])
            try:
                value = text.extract().strip()
            except (UnicodeError, pdfium.PdfiumError):
                continue
            size = text.get_font_size()
            matrix = text.get_matrix().get()
            if token and not sources[token][-1]:
                matrix = compose(sources[token][4], matrix)
            if not value:
                if not token or not metadata.get("PBTextBlock"):
                    continue
                operators, index, style, *_ = sources[token]
                characters = authored_space_glyphs(operators[index-1], style, size, matrix, code_maps)
                bounds = None
                for character in characters:
                    bounds = union(bounds, character["bounds"])
            if not bounds or not all(map(isfinite, bounds)) or bounds[0] >= bounds[2] or bounds[1] >= bounds[3]:
                continue
            font = text.get_font()
            name = font.get_family_name() or font.get_base_name()
            generic = name.casefold()
            base_name = font.get_base_name().casefold()
            family = 2 if any(word in generic for word in ("courier", "mono", "consolas")) else 1 if any(
                word in generic for word in ("times", "serif", "georgia")) and "sans" not in generic else 0
            advance, glyph_indices, whole, root = [], [], False, False
            face = ""
            tracking = 0.0
            word_spacing = 0.0
            horizontal_scale = 100.0
            operator_list, index = (), 0
            if token:
                operator_list, index, style, whole, _, root = sources[token]
                if 50 <= style[5] <= 200:
                    horizontal_scale = style[5]
                horizontal = hypot(*matrix[:2])
                spacing = style[2] * horizontal
                if -72 <= spacing <= 72:
                    tracking = spacing
                source = style[0]
                if source is not None:
                    if "PBWordSpacing" not in metadata and code_size(source) == 1:
                        word_spacing = round(style[3] * horizontal, 3)
                    base_name = str(source.get("/BaseFont", base_name)).casefold()
                    if re.fullmatch(r"PB[0-9a-f]{16}", name):
                        name = str(source.get("/BaseFont", name)).lstrip("/")
                    key = source.objgen
                    if key not in code_maps:
                        code_maps[key] = unicode_codes(source) if "/ToUnicode" in source else {}
                    codes = code_maps[key]
                    restore_spaces = bool(metadata.get("PBTextBlock")) and code_size(source) == 2
                    metrics = glyph_advances(operator_list[index-1], style, font, characters, matrix, codes,
                                             restore_spaces=restore_spaces)
                    if metrics is not None:
                        advance, glyph_indices, recovered = metrics
                        if recovered is not characters:
                            characters = recovered
                            for character in characters:
                                bounds = union(bounds, character["bounds"])
                    if font_catalog is not None and len(font_catalog) < 16:
                        stretch = source_stretch(matrix, horizontal_scale)
                        font_key = key, stretch
                        if font_key not in embedded:
                            embedded[font_key] = embedded_truetype(source, codes, stretch, screen=True)
                        if embedded[font_key] is not None:
                            face, display, data = embedded[font_key]
                            font_catalog.setdefault(face, {"name": display, "data": b64encode(data).decode("ascii")})
            a, b, c, d, _, _ = matrix
            horizontal = hypot(a, b)
            stretch_y = abs(a*d-b*c)/horizontal if horizontal else 1
            block = stored_block(text, metadata.get("PBTextBlock", 0))
            scale_x = horizontal*100/horizontal_scale
            if "PBWordSpacing" in metadata:
                word_spacing = metadata["PBWordSpacing"]*scale_x/1000
            aspect, shear = 1., 0.
            if stretch_y > 1e-8 and horizontal > 1e-8 and a*d-b*c > 0:
                aspect = scale_x/stretch_y
                shear = block["shear"] if block else (a*c+b*d)/(horizontal*stretch_y)
            bold = font.get_weight() >= 600 or "bold" in generic or "bold" in base_name
            italic = any(word in base_name for word in ("italic", "oblique"))
            if block:
                block["tracking"] *= scale_x
                bold = bold if block["bold"] is None else bool(block["bold"])
                italic = italic if block["italic"] is None else bool(block["italic"])
                if block["id"] not in seen_blocks:
                    block.update(stored_paragraph_spacing(text))
                    seen_blocks.add(block["id"])
            red, green, blue, alpha = c_uint(), c_uint(), c_uint(), c_uint()
            raw.FPDFPageObj_GetFillColor(text, byref(red), byref(green), byref(blue), byref(alpha))
            objects.append(dict(token=token if whole and root else 0, block_token=token, advances=advance, glyph_indices=glyph_indices,
                                face=face, whole=whole,
                                glyphs=characters, block=block, text=value, bounds=bounds, matrix=matrix, font=name, family=family,
                                fill=[red.value, green.value, blue.value],
                                size=size, tracking=tracking, bold=bold, italic=italic,
                                underline=bool(token and has_underline(operator_list, index)),
                                strike=bool(token and strike_marks(operator_list, index))))
            slot = metadata.get("PBStyleFace", 0)
            if block and font_catalog is not None and 0 < abs(slot) <= 128:
                key = block["id"], abs(slot), bold, italic
                if slot > 0 and face:
                    primary_faces.setdefault(key, set()).add(face)
                elif slot < 0:
                    fallback_pieces.append((key, objects[-1]))
            # Bind nested glyphs to this occurrence, never to a sibling's operator index.
            ancestor = text.container
            for _ in range(text.level):
                if ancestor is None:
                    break
                group = integer_marks(ancestor, ("PBSelectionGroup",)).get("PBSelectionGroup")
                if group:
                    objects[-1]["selection_group"] = group
                    break
                ancestor = ancestor.container
            if not token and text.level == 1 and text.container is not None:
                owner = integer_marks(text.container, ("PBCaptionOwner",)).get("PBCaptionOwner")
                if owner:
                    objects[-1]["group_owner"] = owner
            if abs(aspect-1) > .0001 or abs(shear) > .0001:
                objects[-1]["geometry"] = aspect, shear
                if face:
                    objects[-1]["face_stretch"] = source_stretch(matrix, horizontal_scale)
            if horizontal_scale != 100:
                objects[-1]["horizontal_scale"] = horizontal_scale
            if -5 <= word_spacing <= 40 and word_spacing:
                objects[-1]["word_spacing"] = word_spacing
            script, rise = metadata.get("PBScript"), metadata.get("PBScriptRise", 0)/1000
            shift = metadata.get("PBBaselineShift", 0)/1000
            if 0 < abs(shift) <= 20:
                objects[-1]["baseline_shift"] = shift
            caps = metadata.get("PBSmallCaps") == 1
            cap_scale = metadata.get("PBSmallCapsScale", 1000)
            if caps and cap_scale in (800, 1000):
                objects[-1]["small_caps"] = True
            else:
                cap_scale = 1000
            has_script = script in (-1, 1) and 0 < script*rise <= 200
            if has_script or cap_scale != 1000:
                base_size = size/(cap_scale/1000)/(SCRIPT_SCALE if has_script else 1.)
                if 1-1e-6 <= base_size <= 600+1e-6:
                    objects[-1]["base_size"] = base_size
                    if has_script:
                        objects[-1].update(script=script, script_rise=rise)
    # Resolve after scanning: a question mark may precede the first
    # primary glyph. Keep physical glyph bounds, font and operator tokens.
    for key, piece in fallback_pieces:
        candidates = primary_faces.get(key, ())
        if len(candidates) == 1:
            piece["face"] = next(iter(candidates))
    counts = Counter(item["block_token"] for item in objects)
    for item in objects:
        if counts[item["block_token"]] != 1 or item["size"] <= 0 or not all(map(isfinite, item["matrix"])):
            item["token"] = item["block_token"] = 0
            item["whole"] = False
            item["advances"] = []
            item["glyph_indices"] = []
    return objects


def text_page(page):
    operators, sources = text_tree(page)
    states = positions(operators, page.resources)
    return operators, states, source_objects(page, sources)


def pikepdf_operators(page):
    if isinstance(page, pdf.Page) and "/Contents" not in page.obj:
        return []
    operators = []
    for entry in pdf.parse_content_stream(page):
        name = str(entry.operator)
        if name not in ("'", '"'):
            operators.append(entry)
            continue
        if name == '"':
            operators.extend((instruction("Tw", entry.operands[0]), instruction("Tc", entry.operands[1])))
        operators.extend((instruction("T*"), instruction("Tj", entry.operands[-1])))
    # Keep one representation for entries parsed from the PDF and expanded shorthand.
    return [pdf.ContentStreamInstruction(*entry) if isinstance(entry, tuple) else entry for entry in operators]


def describe_text(page, blocked=(), blocked_forms=()):
    roots = {} if blocked_forms else None
    _, sources = text_tree(page, form_roots=roots)
    excluded = set(blocked)
    if roots is not None:
        excluded.update(token for token, form in roots.items() if form in blocked_forms)
    fonts = {}
    objects = source_objects(page, sources, font_catalog=fonts, excluded=excluded)
    for item in objects:
        item.pop("glyph_indices", None)
        partial = bool(item.pop("advances"))
        item["editable"] = item.pop("whole") or partial
        item["whole_run_only"] = not partial
    return dict(objects=objects, fonts=fonts, rotation=int(page.obj.get("/Rotate", 0)) % 360,
                boxes={key: page_box(page, attribute) for key, (attribute, _) in BOXES.items()},
                unit=float(page.obj.get("/UserUnit", 1)))


def encoded_runs(values, style, folder, font_data=None):
    family, size = style.get("family"), style.get("size")
    if type(family) is not int or not 0 <= family < len(FAMILIES) or type(size) not in (int, float) or not 1 <= size <= 600:
        raise TextError("Zvolte písmo a velikost od 1 do 600 bodů.")
    face = ("Bold" if style.get("bold") else "") + ("Italic" if style.get("italic") else "") or "Regular"
    font_path = Path(folder) / f"{FAMILIES[family]}-{face}.ttf"
    if font_data is None and not font_path.is_file():
        raise TextError("V instalaci chybí písma nástroje Text.")
    data = font_path.read_bytes() if font_data is None else font_data
    font_buffer = (c_ubyte*len(data)).from_buffer_copy(data)
    encoded = BytesIO()
    widths = []
    with pdfium.PdfDocument.new() as document:
        font = raw.FPDFText_LoadFont(document, font_buffer, len(data), raw.FPDF_FONT_TRUETYPE, True)
        if not font:
            raise TextError("Zvolené písmo se nepodařilo načíst.")
        try:
            for value in values:
                with closing(document.new_page(20000, 1000)) as page:
                    handle = raw.FPDFPageObj_CreateTextObj(document, font, size)
                    if not handle:
                        raise TextError("Textový objekt se nepodařilo vytvořit.")
                    units = (c_ushort*(len(value.encode("utf-16-le"))//2+1)).from_buffer_copy((value+"\0").encode("utf-16-le"))
                    if not raw.FPDFText_SetText(handle, units) or not raw.FPDFPage_InsertObject(page, handle):
                        raw.FPDFPageObj_Destroy(handle)
                        raise TextError("Text nelze zapsat zvoleným písmem.")
                    width = pdfium.PdfObject(handle, page=page, pdf=document).get_bounds()[2]
                    if not isfinite(width) or width > 19000:
                        raise TextError("Zadaný text je pro jeden textový objekt příliš dlouhý.")
                    widths.append(width)
                    page.gen_content()
            document.save(encoded)
        finally:
            raw.FPDFFont_Close(font)
    with pdfium.PdfDocument(encoded.getvalue()) as document:
        for index, value in enumerate(values):
            with closing(document[index]) as page, closing(page.get_textpage()) as layer:
                objects = list(page.get_objects(filter=[raw.FPDF_PAGEOBJ_TEXT], textpage=layer))
                if len(objects) != 1 or objects[0].extract().strip() != value:
                    raise TextError("Zadaný text nelze zapsat zvoleným písmem.")
    return encoded.getvalue(), widths


def replace_runs(document, page, edits, font_dir):
    operators, states, objects = text_page(page)
    indexed = {item["token"]: item for item in objects if item["token"]}
    changes = edits.get("runs")
    if not isinstance(changes, list) or not 1 <= len(changes) <= 64:
        raise TextError("Vyberte jeden až 64 upravitelných textových objektů.")
    replacements = {}
    for change in changes:
        token, content = change.get("token"), change.get("text")
        if type(token) is not int or token not in indexed or token in replacements or not isinstance(content, str):
            raise TextError("Výběr textu se mezitím změnil. Vyberte jej znovu.")
        if len(content) > 1400 or any(ord(char) < 32 or ord(char) > 0xffff for char in content):
            raise TextError("Každý textový objekt může mít nejvýše 1 400 znaků v jednom řádku.")
        replacements[token] = content.strip()
    values = [value for value in replacements.values() if value]
    drawing = {}
    if values:
        encoded, widths = encoded_runs(values, edits, font_dir)
        resources = pdf.Dictionary(page.resources)
        resources.Font = pdf.Dictionary(resources.get("/Font", pdf.Dictionary()))
        page.obj.Resources = resources
        size = edits["size"]
        with pdf.Pdf.open(BytesIO(encoded)) as templates:
            pages = iter(zip(templates.pages, widths))
            for token, content in replacements.items():
                if not content:
                    continue
                template, width = next(pages)
                show = next((item for item in pikepdf_operators(template) if str(item.operator) in ("Tj", "TJ")), None)
                if show is None:
                    raise TextError("Zadaný text se nepodařilo zakódovat.")
                source_font = next(iter(template.resources.Font.items()))[1]
                font = document.copy_foreign(templates.make_indirect(source_font))
                key = page.add_resource(font, pdf.Name.Font, prefix="Text")
                commands = [instruction("BT"), instruction("Tc", 0), instruction("Tw", 0), instruction("Tz", 100),
                            instruction("Ts", 0), instruction("Tr", 0), instruction("Tf", key, size), show, instruction("ET")]
                if edits.get("underline"):
                    commands.extend((instruction("BMC", UNDERLINE), instruction("re", 0, -size*0.13, width, size*0.055),
                                     instruction("f"), instruction("EMC")))
                drawing[token] = commands
    updated = []
    discard = set()
    for token, entry in enumerate(operators, 1):
        if token in discard:
            continue
        if token not in replacements:
            updated.append(entry)
            continue
        discard.update(underline_marks(operators, token))
        discard.update(strike_marks(operators, token))
        if token in drawing:
            ctm, line = states[token]
            local = compose(invert(ctm), indexed[token]["matrix"])
            updated.extend((instruction("ET"), instruction("q"), instruction("cm", *local), *drawing[token],
                            instruction("Q"), instruction("BT"), instruction("Tm", *line)))
    page.obj.Contents = document.make_stream(pdf.unparse_content_stream(updated))
