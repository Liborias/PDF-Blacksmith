"""Lay out searchable text in a new or existing PDF text frame."""

from decimal import Decimal
from itertools import groupby
from math import hypot, isfinite
import re
from struct import pack
from typing import NamedTuple

import pikepdf as pdf

from document_fonts import editing_program
from block_fonts import embed_face, embed_glyphs, encoded_fragment, fonts_for_block, small_cap_glyphs
from text_edit import (SCRIPT_SCALE, STRIKE, UNDERLINE, TextError, code_size, compose, instruction, orientation_matrix, show_items,
                       strike_fragment, strike_marks)

SCRIPT_RISE = {1: .32, -1: -.20, 0: 0.}


def numeric(value, low, high, message):
    if type(value) not in (float, int) or not low <= value <= high:
        raise TextError(message)
    return float(value)


def wrap_block(content, advances, size, width, tracking):
    missing = next((char for char in content if not char.isspace() and char not in advances), None)
    if missing:
        raise TextError(f"Zvolené písmo neobsahuje znak {missing}.")
    guessed = {char: advance*size + tracking for char, advance in advances.items()}
    if " " not in guessed:
        raise TextError("Zvolené písmo nemá znak mezery.")
    for paragraph_index, paragraph in enumerate(content.split("\n")):
        pieces = re.finditer(r"(\s*)(\S+)", paragraph.expandtabs(4))
        value, extent = "", 0.
        for piece in pieces:
            spaces, word = piece.groups()
            advance = sum(guessed[char] for char in word)
            gap = len(spaces) * guessed[" "]
            if value and extent + gap + advance - tracking <= width:
                value += " " * len(spaces) + word
                extent += gap + advance
                continue
            if value:
                yield value, extent-tracking, True, paragraph_index
                value, extent = "", 0.
            if advance-tracking <= width:
                value, extent = word, advance
                continue
            for char in word:
                cost = guessed[char]
                if cost-tracking > width:
                    raise TextError("Zvětšete šířku bloku nebo zmenšete písmo.")
                if value and extent + cost - tracking > width:
                    yield value, extent-tracking, False, paragraph_index
                    value, extent = "", 0.
                value += char
                extent += cost
        yield value, extent-tracking if value else 0, False, paragraph_index


def rich_lines(glyphs, width, wrap, paragraphs):
    for row, source in enumerate(glyphs):
        layout = paragraphs[row] if paragraphs else ParagraphLayout()
        indent = (layout.left + layout.first)/20
        right = layout.right/20
        available = width - indent - right
        rest = width - layout.left/20 - right
        if min(available, rest) <= 0:
            raise TextError("Odsazení překračuje šířku textového rámečku.")
        line = source
        while wrap and line:
            extent = 0.
            end, gap = len(line), 0
            seen_word = False
            for index, (char, style, advance) in enumerate(line):
                if char == " ":
                    if seen_word:
                        gap = index + 1
                elif seen_word and extent + advance - style.tracking > available + .000001:
                    end = gap or index
                    break
                else:
                    seen_word = True
                extent += advance
            if end == len(line):
                break
            yield line[:end], row, True, indent, available
            line = line[end:]
            indent, available = layout.left/20, rest
        yield line, row, False, indent, available


def justification_gaps(text):
    """Return one expandable space per gap between words."""
    first = len(text) - len(text.lstrip(" "))
    last = len(text.rstrip(" "))
    return {i for i in range(first, last-1) if text[i] == " " and text[i+1] != " "}


class RichStyle(NamedTuple):
    font: tuple[str, bool, bool]
    size: float
    tracking: float
    underline: bool
    strike: bool
    ink: int
    script: int
    small_caps: bool
    baseline_shift: float
    horizontal_scale: float
    word_spacing: float

    @property
    def painted_size(self):
        return self.size*SCRIPT_SCALE if self.script else self.size

    @property
    def script_rise(self):
        return round(self.size*SCRIPT_RISE[self.script]*1000)/1000

    @property
    def rise(self):
        return self.script_rise + self.baseline_shift


class ParagraphLayout(NamedTuple):
    # Distances in twips, shared by RichEdit and the persisted frame.
    before: int = 0
    after: int = 0
    left: int = 0
    right: int = 0
    first: int = 0


def paragraph_layout(items, content):
    if items is None:
        return []
    if not isinstance(items, list) or len(items) != content.count("\n")+1 or len(items) > 256:
        raise TextError("Textový blok obsahuje neplatný počet odstavců.")
    if any(not isinstance(item, dict) for item in items):
        raise TextError("Textový blok obsahuje neplatné nastavení odstavců.")
    result = []
    side, first = (max(mm*72/25.4, round(mm*1440/25.4)/20) for mm in (80, 40))
    for item in items:
        space_error = "Mezery před a za odstavcem musí být mezi 0 a 120 body."
        indent_error = "Odsazení odstavce musí odpovídat rozsahu nastavení."
        result.append(ParagraphLayout(
            round(20*numeric(item.get("before", 0), 0, 120, space_error)),
            round(20*numeric(item.get("after", 0), 0, 120, space_error)),
            round(20*numeric(item.get("left", 0), 0, side, indent_error)),
            round(20*numeric(item.get("right", 0), 0, side, indent_error)),
            round(20*numeric(item.get("first", 0), -first, first, indent_error))))
    return result


def rich_block_commands(document, page, block, content, folder, size, width, height,
                        leading, alignment, origin, angle, color, group, palette, embedded):
    paragraphs = paragraph_layout(block.get("paragraph_spacing"), content)
    geometry_error = "Tvar upraveného textu má neplatnou transformaci."
    stretch = numeric(block.get("geometry_stretch", 1), .00025, 4000, geometry_error)
    shear = numeric(block.get("geometry_shear", 0), -4000, 4000, geometry_error)
    layout_paragraphs = [
        item._replace(left=item.left/stretch, right=item.right/stretch, first=item.first/stretch)
        for item in paragraphs
    ]
    ranges = block.get("runs")
    if not isinstance(ranges, list) or not 1 <= len(ranges) <= len(content):
        raise TextError("Textový blok obsahuje neplatné formátování.")
    style_keys, letters, cursor = {}, {}, 0
    for run in ranges:
        start, end = run.get("start"), run.get("end")
        if type(start) is not int or type(end) is not int or not start == cursor < end <= len(content):
            raise TextError("Textový blok obsahuje neplatný rozsah formátování.")
        family = run.get("font")
        if not isinstance(family, str):
            raise TextError("Vyberte dostupné písmo.")
        key = family, bool(run.get("bold")), bool(run.get("italic"))
        span_size = numeric(run.get("size"), 1, 600, "Zadejte platnou velikost písma.")
        tracking = numeric(run.get("tracking"), -72, 72, "Zadejte platný proklad písmen.")
        ink = int(numeric(run.get("color"), 0, 0xffffff, "Zadejte platnou barvu textu."))
        script = run.get("script", 0)
        if type(script) is not int or script not in (-1, 0, 1):
            raise TextError("Textový úsek obsahuje neplatný horní nebo dolní index.")
        small_caps = run.get("small_caps", False)
        if type(small_caps) is not bool:
            raise TextError("Textový úsek obsahuje neplatné nastavení kapitálek.")
        shift = numeric(run.get("baseline_shift", 0), -20, 20, "Posun účaří musí být mezi −20 a +20 body.")
        scale = numeric(run.get("horizontal_scale", 100), 50, 200, "Šířka znaků musí být mezi 50 a 200 %.")
        word_spacing = numeric(run.get("word_spacing", 0), -5, 40, "Mezery mezi slovy musí být mezi −5 a 40 body.")
        layout_style = RichStyle(key, span_size, tracking/stretch, bool(run.get("underline")),
                                 bool(run.get("strike")), ink, script, small_caps, round(shift, 3), scale,
                                 round(word_spacing, 3)/stretch)
        value = content[start:end].replace("\t", "    ")
        style_keys.setdefault(key, set()).update((" " if char.isspace() else char, small_caps)
                                                 for char in value if char != "\n")
        for index in range(start, end):
            letters[index] = layout_style
        cursor = end
    if cursor != len(content) or len(style_keys) > 128:
        raise TextError("Textový blok obsahuje příliš mnoho různých písem.")

    resources = pdf.Dictionary(page.resources)
    resources.Font = pdf.Dictionary(resources.get("/Font", pdf.Dictionary()))
    page.obj.Resources = resources
    fonts = {}
    style_ids = {key: i for i, key in enumerate(style_keys, 1)}
    for key, variants in style_keys.items():
        family, bold, italic = key
        faces, assigned, _ = fonts_for_block(dict(font=family, bold=bold, italic=italic),
                                             "".join(char for char, _ in variants), folder, embedded.get(family) or editing_program(document, family))
        references, glyphs = {}, {}
        for index, face in enumerate(faces):
            used = sorted((char, caps) for char, caps in variants if assigned.get(char) == index)
            if used:
                capitals = small_cap_glyphs(face, [char for char, caps in used if caps])
                face_glyphs = {(char, caps): capitals[char] if caps else face.glyph(char) for char, caps in used}
                glyphs.update(face_glyphs)
                name, cids = embed_glyphs(document, page, face, face_glyphs.values(), base_cmap=True)
                references[index] = name, {variant: cids[glyph] for variant, glyph in face_glyphs.items()}
        fonts[key] = faces, assigned, glyphs, references

    rows = [[]]
    for index, char in enumerate(content):
        if char == "\n":
            rows.append([])
            continue
        style = letters[index]
        glyphs = fonts[style.font][2]
        painted_size = style.painted_size
        factor = style.horizontal_scale/100
        for letter in ("    " if char == "\t" else char):
            letter = " " if letter.isspace() else letter
            glyph = glyphs[letter, style.small_caps]
            advance = glyph.width*glyph.scale*painted_size*factor/1000+style.tracking
            rows[-1].append((letter, style, advance + (style.word_spacing if letter == " " else 0)))
    lines = list(rich_lines(rows, width/stretch, block.get("wrap", False), layout_paragraphs))
    if len(lines) > 256:
        raise TextError("Zmenšete počet řádků v bloku.")
    ascent = numeric(block.get("baseline_offset", size*.9), 0, 1200, "Vyberte platné umístění textového bloku.")
    original = block.get("original_lines", [])
    if len(original) != len(lines) or block.get("wrap"):
        original = []
    for offset in original:
        if not isinstance(offset, list) or len(offset) != 2:
            raise TextError("Textový blok obsahuje neplatné umístění řádku.")
        numeric(offset[0], -20000, 20000, "Textový blok obsahuje neplatné umístění řádku.")
        numeric(offset[1], 0, 20000, "Textový blok obsahuje neplatné umístění řádku.")

    # PDF TJ adjustments carry kerning and, in tables, entire column gaps.
    # A pure face swap can replay the advances measured in page points.
    steps = block.get("source_steps")
    if steps is not None:
        error = "Neplatné původní pozice znaků."
        if not original or alignment != "left" or not isinstance(steps, list) or len(steps) != len(lines):
            raise TextError(error)
        for offsets, (line, *_) in zip(steps, lines):
            if not isinstance(offsets, list) or len(offsets) != max(0, len(line)-1):
                raise TextError(error)
            for delta in offsets:
                numeric(delta, -20000, 20000, error)

    matrix = compose((*orientation_matrix(angle), 0, 0), (stretch, 0, shear, 1, 0, 0))[:4]
    marked = pdf.Dictionary(PBTextBlock=group, PBWidth=round(width*1000), PBFirstX=round(origin[0]*1000),
                            PBFirstY=round(origin[1]*1000), PBAngle=round(angle)%360,
                            PBAngleMicro=round(angle*1_000_000)%360_000_000,
                            PBAlign=("left", "center", "right", "justify").index(alignment),
                            PBLeading=round(leading*1000), PBFixedWidth=int(bool(block.get("wrap"))))
    if shear:
        marked.PBFrameShear = round(shear*100_000)
    if paragraphs:
        marked.PBParagraphSpacing = pdf.String(b"".join(pack(">HH", p.before, p.after) for p in paragraphs))
        if any(p.left or p.right or p.first for p in paragraphs):
            marked.PBParagraphIndents = pdf.String(b"".join(pack(">HHh", p.left, p.right, p.first) for p in paragraphs))
        marked.PBBaselineOffset = round(ascent*1000)
    result = [instruction("q"), instruction("cm", *matrix, *origin), instruction("BDC", pdf.Name.Div, marked)]
    stroke = {"g": "G", "rg": "RG", "k": "K", "cs": "CS", "sc": "SC", "scn": "SCN"}
    first_ink = ranges[0]["color"]
    natural_baseline, paragraph_spacing = ascent, 0.
    for row, (line, paragraph, wrapped, inset, available) in enumerate(lines):
        line_size = max((style.size for _, style, _ in line), default=size)
        descent = max((style.painted_size*.22-style.rise for _, style, _ in line if style.rise < 0), default=0.)
        indent = 0.
        if original:
            indent, natural_baseline = original[row]
            indent /= stretch
        layout = paragraphs[paragraph] if paragraphs else ParagraphLayout()
        if row == 0 or lines[row-1][1] != paragraph:
            paragraph_spacing += layout.before/20
        baseline = natural_baseline + paragraph_spacing
        if row == len(lines)-1 or lines[row+1][1] != paragraph:
            paragraph_spacing += layout.after/20
        if natural_baseline + paragraph_spacing + max(line_size*.22, descent) > height:
            raise TextError("Text se nevejde na stránku. Zmenšete řádkování nebo písmo.")
        natural_baseline += line_size*leading
        if not line:
            continue
        justified = alignment == "justify" and wrapped
        value = "".join(char for char, _, _ in line)
        painted = len(value.rstrip(" ")) if justified else len(line)
        extent = sum(advance for _, _, advance in line[:painted])
        if painted:
            extent -= line[painted-1][1].tracking
        left = indent + inset
        if alignment == "center":
            left = inset + max(0., (available-extent)/2)
        elif alignment == "right":
            left = inset + max(0., available-extent)
        gaps = justification_gaps(value) if justified else set()
        extra = max(0., available-extent)/len(gaps) if gaps else 0.
        x, start = left, 0
        for style, spans in groupby(line, key=lambda glyph: glyph[1]):
            key, span_size, tracking, ink = style.font, style.painted_size, style.tracking, style.ink
            rise = style.rise
            factor = style.horizontal_scale/100
            _, bold, italic = key
            faces, assigned, glyphs, references = fonts[key]
            span = list(spans)
            paint = palette.get(ink, color if ink == first_ink else (
                pdf.ContentStreamInstruction(*instruction("rg", *((ink >> shift & 255)/255 for shift in (0, 8, 16)))),
            ))
            def placement(glyph):
                char = glyph[0]
                return assigned[char], glyphs[char, style.small_caps].scale

            for (index, cap_scale), letters in groupby(span, key=placement):
                chars = list(letters)
                piece = "".join(glyph[0] for glyph in chars)
                actual_size = span_size * cap_scale
                face = faces[index]
                name, variants = references[index]
                cids = {char: variants[char, style.small_caps] for char in set(piece)}
                row_mark = pdf.Dictionary(PBRow=row, PBParagraph=paragraph, PBWordWrap=int(wrapped),
                                          PBSpaceAfter=int(wrapped and line[-1][0] == " "),
                                          PBBold=int(bold), PBItalic=int(italic), PBTracking=round(tracking*1000))
                # A fallback is a physical PDF font, not a user style change.
                # Keep the association local to this authored block.
                if len(faces) > 1 and 0 in references:
                    row_mark.PBStyleFace = -style_ids[key] if index else style_ids[key]
                if style.script:
                    row_mark.PBScript = style.script
                    row_mark.PBScriptRise = round(style.script_rise*1000)
                if style.baseline_shift:
                    row_mark.PBBaselineShift = round(style.baseline_shift*1000)
                if style.word_spacing:
                    row_mark.PBWordSpacing = round(style.word_spacing*1000)
                if style.small_caps:
                    row_mark.PBSmallCaps = 1
                    row_mark.PBSmallCapsScale = round(cap_scale*1000)
                added = [extra if start+i in gaps else 0. for i in range(len(chars))]
                advances = [glyph[2]+expansion for glyph, expansion in zip(chars, added)]
                adjustments = {i: (style.word_spacing+expansion)/factor
                               for i, (char, expansion) in enumerate(zip(piece, added)) if char == " "}
                if steps is not None:
                    for i in range(min(len(chars), len(steps[row])-start)):
                        target = steps[row][start+i]/stretch
                        adjustments[i] = adjustments.get(i, 0.) + (target-advances[i])/factor
                        advances[i] = target
                length = sum(advances)
                visible = min(len(chars), max(0, painted-start))
                result.extend((instruction("BDC", pdf.Name.Span, row_mark), instruction("q"), *paint))
                if face.fake_bold:
                    result.extend(instruction(stroke[str(op.operator)], *op.operands)
                                  for op in paint if str(op.operator) in stroke)
                    result.append(instruction("w", actual_size*.035))
                result.extend((instruction("BT"), instruction("Tr", 2 if face.fake_bold else 0),
                               instruction("Tz", style.horizontal_scale),
                               instruction("Tc", tracking/factor), instruction("Tw", 0), instruction("Tf", name, actual_size),
                               instruction("Tm", 1, 0, .21 if face.fake_italic else 0, 1, x, -baseline),
                               instruction("Ts", rise),
                               encoded_fragment(piece, cids, adjustments, actual_size),
                               instruction("ET")))
                stroke_x = x + (.21*rise if face.fake_italic else 0)
                ink_baseline = -baseline+rise
                if style.underline:
                    result.extend((instruction("BMC", UNDERLINE),
                                   instruction("re", stroke_x, ink_baseline-actual_size*.13,
                                               max(0., sum(advances[:visible])-tracking) if visible else 0.,
                                               actual_size*.055),
                                   instruction("f"), instruction("EMC")))
                if style.strike:
                    # The rectangles are filled together. Keeping one per character
                    # code lets a later edit remove only its part of the decoration.
                    result.append(instruction("BMC", STRIKE))
                    for offset, advance in enumerate(advances):
                        stroke_width = advance if offset < visible-1 else advance-tracking if offset < visible else 0.
                        result.append(instruction("re", stroke_x, ink_baseline+actual_size*.27,
                                                  max(0., stroke_width), actual_size*.055))
                        stroke_x += advance
                    result.extend((instruction("f"), instruction("EMC")))
                result.extend((instruction("Q"), instruction("EMC")))
                x += length
                start += len(chars)
    return [*result, instruction("EMC"), instruction("Q")]


def block_commands(document, page, block, style, folder, color, group, palette=None, embedded=None):
    content = block.get("text")
    if not isinstance(content, str) or len(content) > 8000 or any(
            ord(char) > 0xffff or (ord(char) < 32 and char not in "\t\n") for char in content):
        raise TextError("Blok může obsahovat nejvýš 8 000 běžných znaků.")
    if not content.strip():
        return []
    size = numeric(style.get("size"), 1, 600, "Zadejte velikost písma od 1 do 600 bodů.")
    width = numeric(block.get("width"), 1, 20000, "Zadejte platnou šířku textového bloku.")
    height = numeric(block.get("height"), 1, 20000, "Vyberte platné umístění textového bloku.")
    line_spacing = numeric(block.get("leading"), .7, 5, "Řádkování musí být v rozsahu 0,7 až 5.")
    tracking = numeric(block.get("tracking"), -72, 72, "Zadejte menší záporný rozestup nebo rozestup nejvýš 72 bodů.")
    alignment, origin, angle = block.get("align"), block.get("origin"), block.get("rotation")
    if (alignment not in ("left", "center", "right", "justify")
            or type(angle) not in (int, float) or not 0 <= angle < 360
            or not isinstance(origin, list) or len(origin) != 2
            or not all(type(value) in (float, int) and isfinite(value) and abs(value) <= 2e6 for value in origin)):
        raise TextError("Vyberte platné umístění a zarovnání textového bloku.")

    if block.get("runs") is not None:
        return rich_block_commands(document, page, block, content, folder, size, width, height,
                                   line_spacing, alignment, origin, angle, color, group, palette or {}, embedded or {})

    faces, assigned, advances = fonts_for_block(style, content, folder,
                                                editing_program(document, style.get("font")))
    ascent = numeric(block.get("baseline_offset", faces[0].ascent*size), 0, 1200,
                     "Vyberte platné umístění textového bloku.")
    lines = list(wrap_block(content, advances, size, width, tracking))
    if ascent + (len(lines)-1)*line_spacing*size + size*.22 > height or len(lines) > 256:
        raise TextError("Text se nevejde na stránku. Zvětšete šířku bloku nebo zmenšete řádkování či písmo.")
    used = {char for value, _, _, _ in lines for char in value}
    matrix = orientation_matrix(angle)
    marked = pdf.Dictionary(PBTextBlock=group, PBWidth=round(width*1000), PBFirstX=round(origin[0]*1000),
                            PBFirstY=round(origin[1]*1000), PBAngle=round(angle)%360,
                            PBAngleMicro=round(angle*1_000_000)%360_000_000,
                            PBAlign=("left", "center", "right", "justify").index(alignment),
                            PBLeading=round(line_spacing*1000), PBTracking=round(tracking*1000),
                            PBBold=int(bool(style.get("bold"))), PBItalic=int(bool(style.get("italic"))))
    result = [instruction("q"), *color, instruction("cm", *matrix, *origin),
              instruction("BDC", pdf.Name.Div, marked)]
    resources = pdf.Dictionary(page.resources)
    resources.Font = pdf.Dictionary(resources.get("/Font", pdf.Dictionary()))
    page.obj.Resources = resources
    references = {}
    for index, face in enumerate(faces):
        chars = sorted(char for char in used if assigned[char] == index)
        if chars:
            references[index] = embed_face(document, page, face, chars)
    stroke_ops = {"g":"G", "rg":"RG", "k":"K", "cs":"CS", "sc":"SC", "scn":"SCN"}
    result.extend(instruction(stroke_ops[str(item.operator)], *item.operands)
                  for item in color if str(item.operator) in stroke_ops)
    result.append(instruction("w", size*.035))
    for row, (value, advance, justification, paragraph) in enumerate(lines):
        if not value:
            continue
        left = 0.
        if alignment == "right":
            left = max(0., width-advance)
        elif alignment == "center":
            left = max(0., (width-advance)/2)
        gaps = justification_gaps(value) if alignment == "justify" and justification else set()
        extra = max(0., width-advance) / len(gaps) if gaps else 0.
        baseline = -(ascent+row*line_spacing*size)
        row_mark = pdf.Dictionary(PBRow=row, PBParagraph=paragraph, PBWordWrap=int(justification))
        result.extend((instruction("BDC", pdf.Name.Span, row_mark), instruction("BT"),
                       instruction("Tc", tracking), instruction("Tw", 0), instruction("Tz", 100), instruction("Ts", 0)))
        x, start = left, 0
        for index, group_chars in groupby(value, key=assigned.__getitem__):
            piece = "".join(group_chars)
            face = faces[index]
            key, cids = references[index]
            adjustments = {i: extra for i in range(len(piece)) if start+i in gaps}
            result.extend((instruction("Tr", 2 if face.fake_bold else 0), instruction("Tf", key, size),
                           instruction("Tm", 1, 0, .21 if face.fake_italic else 0, 1, x, baseline),
                           encoded_fragment(piece, cids, adjustments, size)))
            x += sum(advances[char]*size+tracking for char in piece) + sum(adjustments.values())
            start += len(piece)
        result.append(instruction("ET"))
        if style.get("underline"):
            result.extend((instruction("BMC", UNDERLINE),
                           instruction("re", left, baseline-size*.13, advance+extra*len(gaps), size*.055),
                           instruction("f"), instruction("EMC")))
        result.append(instruction("EMC"))
    return [*result, instruction("EMC"), instruction("Q")]


def remove_glyphs(entry, step, advances, chosen):
    output, count = [], 0
    remaining = bytearray()
    shift = 0.

    def flush():
        nonlocal shift
        if remaining:
            output.append(pdf.String(bytes(remaining)))
            remaining.clear()
        if shift:
            output.append(-shift)
            shift = 0.

    for value in show_items(entry):
        if not isinstance(value, pdf.String):
            flush()
            output.append(value)
            continue
        data = bytes(value)
        for start in range(0, len(data), step):
            if count in chosen:
                if remaining:
                    flush()
                shift += advances[count]
            else:
                if shift:
                    flush()
                remaining.extend(data[start:start+step])
            count += 1
    flush()
    return instruction("TJ", pdf.Array(output))


def strip_selection(document, page, selected, *, recover=False, palette=None, embedded=None, requested=(), group_target=None, extra="", bake=True):
    from embedded_fonts import embedded_truetype, unicode_codes
    from text_edit import source_objects, source_stretch, text_tree

    roots = {} if group_target is not None else None
    page_ops, sources = text_tree(page, form_roots=roots)
    objects = source_objects(page, sources)
    if not isinstance(selected, list) or not 1 <= len(selected) <= 4000:
        raise TextError("Vyberte platnou oblast textu.")
    indexed = {run["block_token"]: run for run in objects if run["block_token"]}
    replacements, strike_edits, discard, examined = {}, {}, set(), set()
    glyph_count = 0
    for item in selected:
        token, glyphs = item.get("token"), item.get("glyphs")
        if type(token) is not int or token in replacements or token not in indexed or not isinstance(glyphs, list):
            raise TextError("Tento úsek nelze upravit bez změny okolní sazby. Vyberte jiný úsek.")
        run = indexed[token]
        operators, index, style, independent, _, root = sources[token]
        source = style[0]
        if embedded is not None and requested and source is not None:
            key = source.objgen, source_stretch(run["matrix"], run.get("horizontal_scale", 100))
            if key not in examined:
                examined.add(key)
                if face := embedded_truetype(source, unicode_codes(source), key[1], extra=extra, bake=bake):
                    alias, _, data = face
                    if alias in requested:
                        embedded[alias] = data
        paint = style[4]
        if not root and any(str(op.operator) == "cs" and op.operands[0] not in (
                pdf.Name.DeviceGray, pdf.Name.DeviceRGB, pdf.Name.DeviceCMYK) for op in paint):
            paint = (pdf.ContentStreamInstruction(*instruction("rg", *(value/255 for value in run["fill"]))),)
        if palette is not None:
            ink = sum(channel << (8 * i) for i, channel in enumerate(run["fill"]))
            palette.setdefault(ink, paint)
        if not replacements:
            first_color = paint
        if recover:
            _recover_advances(run,sources[token])
        advances = run["advances"]
        count = len(run["glyphs"])
        if not glyphs or any(type(index) is not int or not 0 <= index < count for index in glyphs):
            raise TextError("Výběr textu se mezitím změnil. Vyberte jej znovu.")
        chosen = set(glyphs)
        glyph_count += len(chosen)
        if glyph_count > 8000:
            raise TextError("Pro jednu úpravu vyberte nejvýš 8 000 znaků.")
        if advances:
            raw_glyphs = {run["glyph_indices"][glyph] for glyph in chosen}
            if recover and any(i not in chosen and raw in raw_glyphs
                               for i,raw in enumerate(run["glyph_indices"])):
                raise TextError("Vyberte celou ligaturu.")
            if (recover and code_size(source) == 2 and style[1] > 0 and
                    source.DescendantFonts[0].get("/PBBaseCMap") is True):
                # PDFium places these CID glyphs using integer W entries. Keep
                # fractional Tc separate when compensating the removed glyphs.
                from text_edit import source_widths
                chunks = (bytes(chunk) for chunk in show_items(operators[index-1]) if isinstance(chunk, pdf.String))
                codes = [int.from_bytes(chunk[i:i+2], "big") for chunk in chunks for i in range(0, len(chunk), 2)]
                if len(codes) != len(advances):
                    raise TextError("Nelze ověřit šířky vybraných znaků.")
                widths = source_widths(source, 2, set(codes))
                advances = [int(widths[code]) + 1000*style[2]/style[1] for code in codes]
            replacements[token] = remove_glyphs(operators[index-1], code_size(style[0]), advances, raw_glyphs)
        elif independent and len(chosen) == count:
            replacements[token] = instruction("TJ", pdf.Array())
        else:
            raise TextError("U tohoto kódování písma vyberte celý textový objekt.")
        complete = len(chosen) == count
        if complete:
            discard.add(token)
        elif marks := strike_marks(operators, index):
            strike_edits[token] = strike_fragment(
                operators, marks, len(advances), set(range(len(advances)))-raw_glyphs)

    if group_target is not None:
        from text_group import replacement_target
        group_target["target"] = replacement_target(page, page_ops, sources, roots, replacements)
    original, _ = text_tree(page, document, replacements=replacements, discard=discard, strike_edits=strike_edits)
    group = max((run["block"]["id"] for run in objects if run["block"]), default=0) + 1
    return original, first_color, group


def replace_block(document, page, edits, font_dir):
    block = edits["block"]
    palette, embedded = {}, {}
    requested = {run.get("font") for run in block.get("runs", []) if isinstance(run.get("font"), str)
                 and re.fullmatch(r"PB[0-9a-f]{16}", run["font"])}
    target = {}
    original, color, group = strip_selection(document, page, block.get("selection"), palette=palette,
                                             embedded=embedded, requested=requested, group_target=target,
                                             bake=block.get("source_steps") is None,
                                             extra=block.get("text", "") if isinstance(block.get("text"), str) else "")
    if group > 2**31 - 1:
        raise TextError("Na stránce nelze vytvořit další editovatelný blok.")
    commands = block_commands(document, page, block, edits, font_dir, color, group, palette, embedded)
    if commands and target["target"]:
        from text_group import write_group_replacement
        write_group_replacement(document, page, original, commands, target["target"], group)
        return group
    combined = [instruction("q"), *original, instruction("Q"), *commands] if commands else original
    page.obj.Contents = document.make_stream(pdf.unparse_content_stream(combined))
    return group if commands else 0


def insert_block(document, page, edits, font_dir):
    from text_edit import text_page

    block = edits["block"]
    if block.get("selection") not in (None, []):
        raise TextError("Nový rámec nemůže nahradit vybrané znaky.")
    _, _, objects = text_page(page)
    group = max((run["block"]["id"] for run in objects if run["block"]), default=0) + 1
    if group > 2**31 - 1:
        raise TextError("Na stránce nelze vytvořit další editovatelný blok.")
    black = (pdf.ContentStreamInstruction(*instruction("g", 0)),)
    commands = block_commands(document, page, block, edits, font_dir, black, group)
    if not commands:
        raise TextError("Do nového rámce napište text.")
    # Isolate the original graphics state and retain the original content streams.
    page.contents_add(b"q\n", prepend=True)
    page.contents_add(b"Q\n" + pdf.unparse_content_stream(commands) + b"\n")
    return group


def _redaction_inventory(page):
    """Count visible code points at their original PDF coordinates, including duplicates."""
    from collections import Counter
    from contextlib import closing
    from ctypes import byref, c_double
    from pypdfium2 import raw

    result = Counter()
    with closing(page.get_textpage()) as text:
        for i in range(text.count_chars()):
            if raw.FPDFText_IsGenerated(text, i) == 1:
                continue
            char = chr(raw.FPDFText_GetUnicode(text, i))
            if char.isspace():
                continue
            x, y = c_double(), c_double()
            if not raw.FPDFText_GetCharOrigin(text, i, byref(x), byref(y)):
                raise TextError("Nelze ověřit polohu znaku.")
            result[char, round(x.value, 2), round(y.value, 2)] += 1
    return result


def _project_bands(page, bands, angle, width, height, scale):
    from ctypes import byref, c_int
    import pypdfium2 as pdfium
    size = max(1, round(width*scale)), max(1, round(height*scale))

    def point(x, y):
        u, v = c_int(), c_int()
        if not pdfium.raw.FPDF_PageToDevice(page, 0, 0, *size, angle//90, x, y, byref(u), byref(v)):
            raise TextError("Nelze určit polohu výběru.")
        return u.value, v.value

    boxes = []
    for left, bottom, right, top in bands:
        x, y = point(left, bottom)
        u, v = point(right, top)
        boxes.append((min(x, u), min(y, v), max(x, u), max(y, v)))
    return size, boxes


def _redaction_image(doc, page, bands, angle):
    from base64 import b64encode
    import pypdfium2 as pdfium
    from reader_render import paint_screen

    width, height = page.get_size()
    if angle % 180:
        width, height = height, width
    if not (0 < width <= 100000 and 0 < height <= 100000):
        raise TextError("Neplatná velikost stránky.")

    def project(scale):
        return _project_bands(page, bands, angle, width, height, scale)

    _, boxes = project(10)
    left, bottom, right, top = zip(*boxes)
    scale = min(12, 13600/(max(right)-min(left)+480), 7600/(max(top)-min(bottom)+360))
    size, boxes = project(scale)
    left, bottom, right, top = zip(*boxes)
    x, y = min(left)-round(24*scale), min(bottom)-round(18*scale)
    w, h = max(right)-x+round(24*scale), max(top)-y+round(18*scale)
    if not (1 <= w <= 1400 and 1 <= h <= 800):
        raise TextError("Výběr nelze zobrazit.")
    data = bytearray(paint_screen(pdfium, doc, page, (x, y, w, h), size, angle))
    for l, b, r, t in boxes:
        start, end = max(0, l-x-1), min(w, r-x+1)
        for row in range(max(0, b-y-1), min(h, t-y+1)):
            data[4*(row*w+start):4*(row*w+end)] = bytes(4*(end-start))
    return dict(width=w, height=h, image=b64encode(data).decode("ascii"))


def _same_live_glyphs(expected, actual):
    # A rewritten TJ can round a surviving glyph to the adjacent hundredth
    # of a point. Require a one-to-one match, including duplicate glyphs.
    if expected == actual:
        return True
    extra=actual-expected
    for ch,x,y in (expected-actual).elements():
        for dx,dy in ((0,.01),(0,-.01),(.01,0),(-.01,0)):
            key=ch,round(x+dx,2),round(y+dy,2)
            if extra[key]:
                extra[key]-=1
                break
        else:
            return False
    return not any(extra.values())


class _MarkerBands(list):
    """Painted rectangles, plus original ink extents used only for verification."""
    def __init__(self):
        super().__init__()
        self.overhangs = []


def redaction_preview(document, src, request, signed, *, copy=None, masks=None):
    """Caller owns a disposable document. Never publish or return its trial rewrite."""
    from collections import Counter
    from contextlib import closing
    from io import BytesIO
    import pypdfium2 as pdfium
    from text_edit import source_objects, text_tree

    view = request.get("view", {})
    number, angle = view.get("page"), view.get("rotation", 0)
    selection = request.get("text_selection")
    invalid = "Vyberte znovu původní text na jedné stránce."
    if (type(number) is not int or not 1 <= number <= len(document.pages) or
            type(angle) is not int or angle not in (0, 90, 180, 270) or
            not isinstance(selection, list) or not 1 <= len(selection) <= 4000):
        raise TextError(invalid)
    page = document.pages[number-1]
    _, sources = text_tree(page)
    runs = source_objects(page, sources)
    indexed = {r["block_token"]: r for r in runs if r["block_token"]}
    selected = {}
    count = 0
    for part in selection:
        token, indices = part.get("token"), part.get("glyphs")
        if (type(token) is not int or token not in indexed or token in selected or
                not isinstance(indices, list) or not indices or
                any(type(i) is not int or not 0 <= i < len(indexed[token]["glyphs"]) for i in indices)):
            raise TextError(invalid)
        count += len(indices)
        selected[token] = set(indices)
        if count > 8000 or len(selected[token]) != len(indices):
            raise TextError(invalid)

    bands, removed, fragments = _MarkerBands(), Counter(), []
    angled = False
    for run in runs:
        chosen = selected.get(run["block_token"])
        if not chosen:
            continue
        a, b = run["matrix"][:2]
        horizontal = abs(b) < 1e-5 and a > 0
        angled |= not horizontal
        em = run["size"]
        previous = None
        for i in sorted(chosen):
            g = run["glyphs"][i]
            x, y = g["origin"]
            l, bottom, r, top = g["bounds"]
            if previous is None or i != previous+1:
                fragments.append([])
            fragments[-1].append(g["text"])
            if not g["text"].isspace():
                removed[g["text"], round(x, 2), round(y, 2)] += 1
            if horizontal:
                # Italic ink can overhang the next cell. The glyphs themselves
                # are removed below. Trim only the painted marker, and only at
                # the edges next to surviving letters on the same baseline.
                if run.get("italic"):
                    for j in (i-1, i+1):
                        if j in chosen or not 0 <= j < len(run["glyphs"]):
                            continue
                        neighbor = run["glyphs"][j]
                        if neighbor["text"].isspace() or abs(neighbor["origin"][1]-y) > .05*em:
                            continue
                        limit = min(.15*em, (r-l)*.25)
                        left, _, right, _ = neighbor["bounds"]
                        if j < i and 0 < right-l <= limit:
                            bands.overhangs.append((l, bottom, right, top))
                            l = right
                        elif j > i and 0 < r-left <= limit:
                            bands.overhangs.append((left, bottom, r, top))
                            r = left
                bottom, top = min(bottom, y-.22*em), max(top, y+.88*em)
                if (previous is not None and i == previous+1 and abs(y-baseline) < .15*em and
                        bands[-1][0] <= l <= bands[-1][2]+.45*em):
                    old = bands.pop()
                    l, bottom, r, top = old[0], min(bottom, old[1]), max(r, old[2]), max(top, old[3])
            bands.append((l, bottom, r, top))
            previous, baseline = i, y
    if not removed:
        raise TextError(invalid)
    root = document.Root
    protected = signed or document.is_encrypted
    extra = (any(key in root for key in ("/StructTreeRoot", "/AcroForm", "/Names", "/AF", "/OCProperties"))
             or bool(page.obj.get("/Annots")) or b"/ActualText" in pdf.unparse_content_stream(pdf.parse_content_stream(page)))
    complex_source = angled
    verified = False
    with closing(pdfium.PdfDocument(src, password=request.get("pdf_password") or None)) as original, \
            closing(original[number-1]) as before:
        image = {} if masks is not None else _redaction_image(original, before, bands, angle)
        if not protected and not complex_source:
            try:
                inventory = _redaction_inventory(before)
                ops, _, _ = strip_selection(document, page, selection, recover=True)
                page.obj.Contents = document.make_stream(pdf.unparse_content_stream(ops))
                buf = BytesIO()
                document.save(buf)
                with closing(pdfium.PdfDocument(buf.getvalue())) as trial, closing(trial[number-1]) as after:
                    actual = _redaction_inventory(after)
                    verified = (removed <= inventory and _same_live_glyphs(inventory-removed,actual) and not (actual & removed))
            except Exception:
                # A failed rewrite or independent extraction must never imply success.
                verified = False
    blocked, repeated = "", []
    if verified:
        try:
            order = request["view"].get("order", list(range(1, len(document.pages)+1)))
            if masks is None:
                repeated = _check_redaction_pages(buf.getvalue(), document, fragments, order, number, bands)
            else:
                # The entire final revision is checked below, once for all pages.
                _check_redaction_pages(buf.getvalue(), document, fragments, [number], number, bands)
            for run in runs:
                chosen = selected.get(run["block_token"], ())
                for i, g in enumerate(run["glyphs"]):
                    if i in chosen or g["text"].isspace():
                        continue
                    l, b, r, t = g["bounds"]
                    if any(min(r, x1) > max(l, x0) and min(t, y1) > max(b, y0)
                           for x0, y0, x1, y1 in bands):
                        raise TextError(f"Strana {order.index(number)+1} – pás zasahuje do okolního textu.")
        except TextError as exc:
            blocked = str(exc)
    if masks is not None:
        if not verified or blocked:
            raise TextError(blocked or 'Odstranění textu nelze ověřit.')
        masks[number] = bands
    if copy is not None:
        if not verified or blocked:
            raise TextError(blocked or "Odstranění textu nelze ověřit.")
        _redacted_copy(document, buf.getvalue(), src, number, bands, *copy)
    return dict(**image, count=count, bands=len(bands), verified=verified, blocked=blocked, repeated=repeated,
                protected=protected, extra=extra, complex=complex_source)


def _redaction_pixels(doc, page, size, angle, boxes):
    import pypdfium2 as pdfium
    from reader_render import paint_screen

    w, h = size
    pixels = bytearray(paint_screen(pdfium, doc, page, (0, 0, w, h), size, angle))
    for left, top, right, bottom in boxes:
        if not (0 <= left < right <= w and 0 <= top < bottom <= h):
            raise TextError("Část výběru je mimo stránku.")
        start, end = max(0, left-1), min(w, right+1)
        black = bytes(4*(end-start))
        for row in range(max(0, top-1), min(h, bottom+1)):
            pixels[4*(row*w+start):4*(row*w+end)] = black
    rgb = bytearray(3*w*h)
    for channel in range(3):
        rgb[channel::3] = pixels[2-channel::4]
    return bytes(rgb)


# Only resources explicitly referenced by supported page instructions may enter
# the new file. In particular, never import an entire page or its resource tree.
_FONT_KEYS = set("""
Type Subtype Name BaseFont Encoding BaseEncoding Differences FirstChar LastChar Widths
FontDescriptor ToUnicode DescendantFonts CIDSystemInfo CIDToGIDMap DW W DW2 W2
Registry Ordering Supplement FontName FontFamily FontStretch FontWeight Flags FontBBox
ItalicAngle Ascent Descent Leading CapHeight XHeight StemV StemH AvgWidth MaxWidth
MissingWidth FontFile FontFile2 FontFile3 CharSet CIDSet Style Panose Length Length1
Length2 Length3 Filter DecodeParms Predictor Colors Columns BitsPerComponent
CMapName WMode
""".split())


def _check_font_graph(obj, seen, key="", depth=0):
    if depth > 16:
        raise TextError("Příliš složité zdroje písma.")
    if not isinstance(obj, (pdf.Dictionary, pdf.Stream, pdf.Array)):
        return
    if isinstance(obj, pdf.Stream) and key not in (
            "/FontFile", "/FontFile2", "/FontFile3", "/ToUnicode", "/CIDSet", "/CIDToGIDMap", "/Encoding"):
        raise TextError("Neznámý datový proud písma.")
    if obj.is_indirect:
        if obj.objgen in seen:
            return
        seen.add(obj.objgen)
    if isinstance(obj, pdf.Array):
        for item in obj:
            _check_font_graph(item, seen, key, depth+1)
        return
    if obj.get("/Subtype") == pdf.Name.Type3:
        raise TextError("Písmo Type 3 obsahuje kreslicí příkazy.")
    for name, value in obj.items():
        # Our embedded TrueType fallback records this one boolean on the CID face.
        if (name == "/PBBaseCMap" and value is True and key == "/DescendantFonts"
                and obj.get("/Subtype") == pdf.Name.CIDFontType2):
            continue
        if name[1:] not in _FONT_KEYS:
            raise TextError("Znečitelnění zastaveno. Písmo obsahuje údaj, který nelze bezpečně přenést.")
        _check_font_graph(value, seen, name, depth+1)


def _image_hits_selection(matrix, bands):
    # The PDF image occupies the transformed unit square. Test both sets of
    # edge normals so a rotated image's empty bounding-box corners stay clear.
    a, b, c, d, x, y = matrix
    if not all(map(isfinite, matrix)) or abs(a*d-b*c) < 1e-10:
        raise TextError("Neplatná transformace obrázku.")
    for left, bottom, right, top in bands:
        for u, v in ((1, 0), (0, 1), (-b, a), (-d, c)):
            origin = u*x+v*y
            p, q = u*a+v*b, u*c+v*d
            lo = origin+min(0, p)+min(0, q)
            hi = origin+max(0, p)+max(0, q)
            if (hi < min(u*left, u*right)+min(v*bottom, v*top)
                    or lo > max(u*left, u*right)+max(v*bottom, v*top)):
                break
        else:
            return True
    return False


def _image_space(space, out):
    channels = {"/DeviceGray": 1, "/DeviceRGB": 3, "/DeviceCMYK": 4}
    if isinstance(space, pdf.Name) and str(space) in channels:
        return channels[str(space)], pdf.Name(str(space))
    if isinstance(space, pdf.Array) and len(space) == 2 and space[0] == pdf.Name.ICCBased:
        profile = space[1]
        if (isinstance(profile, pdf.Stream) and set(profile.keys()) <= {"/N", "/Length", "/Filter"}
                and profile.get("/N") in (1, 3, 4)):
            data = profile.read_bytes()
            n = int(profile.N)
            if (len(data) >= 128 and int.from_bytes(data[:4], "big") == len(data)
                    and data[16:20] == {1: b"GRAY", 3: b"RGB ", 4: b"CMYK"}[n] and data[36:40] == b"acsp"):
                return n, pdf.Array([pdf.Name.ICCBased, out.make_stream(data, N=n)]) if out is not None else None
    if isinstance(space, pdf.Array) and len(space) == 4 and space[0] == pdf.Name.Indexed:
        base, high, table = space[1:]
        if (isinstance(base, pdf.Name) and str(base) in channels and type(high) is int
                and 0 <= high <= 255 and isinstance(table, (pdf.Stream, pdf.String))):
            data = table.read_bytes() if isinstance(table, pdf.Stream) else bytes(table)
            if len(data) == (high+1)*channels[str(base)]:
                return 1, pdf.Array([pdf.Name.Indexed, pdf.Name(str(base)), high, pdf.String(data)])
    raise TextError("Nepodporovaný barevný prostor obrázku.")


def _redaction_bitmap(obj, out, mask_size=None):
    """Rebuild the image from its samples, not the original object graph."""
    allowed = {"/Type", "/Subtype", "/Length", "/Width", "/Height", "/BitsPerComponent",
               "/Filter", "/ColorSpace", "/SMask", "/Interpolate", "/Metadata", "/Name"}
    if not isinstance(obj, pdf.Stream) or obj.get("/Subtype") != pdf.Name.Image or set(obj.keys()) - allowed:
        raise TextError("Obrázek obsahuje nepodporované vlastnosti nebo masku.")
    w, h, bits = (obj.get(k) for k in ("/Width", "/Height", "/BitsPerComponent"))
    if (any(type(n) is not int for n in (w, h, bits)) or min(w, h) <= 0 or w*h > 25000000
            or bits not in (1, 2, 4, 8) or type(obj.get("/Interpolate", False)) is not bool):
        raise TextError("Obrázek má neplatné rozměry nebo barevnou hloubku.")
    if mask_size and ((w, h) != mask_size or obj.ColorSpace != pdf.Name.DeviceGray
                      or bits != 8 or "/SMask" in obj):
        raise TextError("Maska neodpovídá obrázku.")
    channels, space = _image_space(obj.ColorSpace, out)
    encoding = obj.get("/Filter")
    if encoding == pdf.Name.DCTDecode and not mask_size:
        from io import BytesIO
        from PIL import Image
        data = obj.read_raw_bytes()
        with Image.open(BytesIO(data)) as jpeg:
            if (jpeg.format != "JPEG" or jpeg.size != (w, h) or bits != 8
                    or jpeg.mode != {1: "L", 3: "RGB"}.get(channels)
                    or not data.endswith(b"\xff\xd9") or data.count(b"\xff\xd9") != 1
                    or any(k != "APP0" or len(v) != 14 or not v.startswith(b"JFIF\0") for k, v in jpeg.applist)):
                raise TextError("Obrázek JPEG nelze bezpečně převzít.")
            jpeg.load()
    elif encoding is None or encoding == pdf.Name.FlateDecode:
        data = obj.read_bytes()
        if len(data) != ((w*channels*bits+7)//8)*h:
            raise TextError("Neúplná obrazová data.")
    else:
        raise TextError("Nepodporovaná komprese obrázku.")
    mask = _redaction_bitmap(obj.SMask, out, (w, h)) if "/SMask" in obj else None
    if out is not None:
        image = out.make_stream(data, Type=pdf.Name.XObject, Subtype=pdf.Name.Image, Width=w,
                                Height=h, BitsPerComponent=bits, ColorSpace=space)
        if encoding == pdf.Name.DCTDecode:
            image.Filter = encoding
        if "/Interpolate" in obj:
            image.Interpolate = obj.Interpolate
        if mask is not None:
            image.SMask = mask
        return image


def _redaction_form(form, document, out, parents, budget, ctm=(1, 0, 0, 1, 0, 0), bands=(),
                       stroke=(1., 0, 0, 10.)):
    """Rebuild only the referenced branch. Never copy a Form's original resource graph."""
    if not isinstance(form, pdf.Stream):
        raise TextError("Neplatný vnořený objekt.")
    if form.get("/Subtype") == pdf.Name.Image:
        if _image_hits_selection(ctm, bands):
            raise TextError("Obrázek zasahuje do znečitelnění.")
        return _redaction_bitmap(form, out)
    if form.get("/Subtype") != pdf.Name.Form:
        raise TextError("Neznámý typ vnořeného objektu.")
    if form.objgen in parents:
        raise TextError("Cyklický odkaz mezi objekty.")
    budget[0] -= 1
    if len(parents) >= 8 or budget[0] < 0:
        raise TextError("Příliš složité vnoření objektů.")
    if any(k in form for k in ("/Ref", "/OC", "/F", "/OPI", "/Alternates", "/PS")):
        raise TextError("Externí obsah nebo volitelná vrstva.")
    if not isinstance(form.get("/Resources"), pdf.Dictionary):
        raise TextError("Objekt nemá vlastní zdroje.")
    attrs = pdf.Dictionary(Type=pdf.Name.XObject, Subtype=pdf.Name.Form)
    for key, length in (("/BBox", 4), ("/Matrix", 6)):
        if key == "/Matrix" and key not in form:
            continue
        vector = form.get(key)
        if not isinstance(vector, pdf.Array) or len(vector) != length:
            raise TextError("Neplatné rozměry nebo transformace.")
        attrs[key] = pdf.Array([float(v) for v in vector])
    if "/Group" in form:
        group = form.Group
        if (not isinstance(group, pdf.Dictionary) or group.get("/S") != pdf.Name.Transparency
                or set(group.keys()) - {"/S", "/Type", "/I", "/K", "/CS"}
                or str(group.get("/CS", "/DeviceRGB")) not in ("/DeviceRGB", "/DeviceGray", "/DeviceCMYK")):
            raise TextError("Nepodporovaná skupina průhlednosti.")
        attrs.Group = pdf.Dictionary(S=pdf.Name.Transparency)
        for key in ("/I", "/K"):
            if key in group:
                if type(group[key]) is not bool:
                    raise TextError("Neplatná skupina průhlednosti.")
                attrs.Group[key] = group[key]
        if "/CS" in group:
            attrs.Group.CS = pdf.Name(str(group.CS))
    if "/Matrix" in attrs:
        ctm = compose(ctm, tuple(map(float, attrs.Matrix)))
    content, resources = _redaction_content(form, document, out, (*parents, form.objgen), budget, ctm, bands, stroke)
    if out is not None:
        attrs.Resources = resources
        return out.make_stream(content, attrs)


def _redaction_line_value(key, value):
    if key in ("/LC", "/LJ"):
        if type(value) is not int or value not in (0, 1, 2):
            label = "zakončení čáry" if key == "/LC" else "spojení čar"
            raise TextError(f"Neplatná hodnota pro {label} ({key}).")
    elif type(value) not in (int, Decimal) or not isfinite(value) or value < 1:
        raise TextError("Neplatný limit ostrého spoje (/ML).")
    # Keep the exact decimal. Rounding near the cutoff can change a corner.
    return value


def _redaction_graphics_state(state):
    if not isinstance(state, pdf.Dictionary) or state.get("/Type", pdf.Name.ExtGState) != pdf.Name.ExtGState:
        raise TextError("Neplatný slovník grafického stavu.")
    result = pdf.Dictionary(Type=pdf.Name.ExtGState)
    for key, value in state.items():
        if key == "/Type":
            continue
        if key in ("/LC", "/LJ", "/ML"):
            result[key] = _redaction_line_value(key, value)
        elif key in ("/OP", "/op") and type(value) is bool:
            result[key] = value
        elif key == "/OPM" and type(value) is int and value in (0, 1):
            result[key] = value
        elif key in ("/CA", "/ca", "/SMask"):
            if key == "/SMask" or type(value) not in (int, Decimal) or value != 1:
                raise TextError(f"Nepodporovaná průhlednost ({key}).")
            result[key] = 1
        elif key == "/BM":
            if value != pdf.Name.Normal:
                raise TextError("Nepodporovaný režim prolnutí (/BM).")
            result[key] = pdf.Name.Normal
        else:
            raise TextError(f"Nepodporovaný parametr grafického stavu ({key}).")
    return result


def _editor_layout_tag(tag, props):
    """Recognize only layout fields we write. Never copy them into the clean stream."""
    if not isinstance(props, pdf.Dictionary):
        return False
    if tag == pdf.Name.Div:
        required = {"/PBTextBlock", "/PBWidth", "/PBFirstX", "/PBFirstY", "/PBAngle", "/PBAlign", "/PBLeading"}
        optional = {"/PBAngleMicro", "/PBFixedWidth", "/PBFrameShear", "/PBBaselineOffset",
                    "/PBTracking", "/PBBold", "/PBItalic", "/PBParagraphSpacing", "/PBParagraphIndents"}
    elif tag == pdf.Name.Span:
        required = {"/PBRow", "/PBParagraph", "/PBWordWrap"}
        optional = {"/PBSpaceAfter", "/PBBold", "/PBItalic", "/PBTracking", "/PBStyleFace",
                    "/PBScript", "/PBScriptRise", "/PBBaselineShift", "/PBWordSpacing",
                    "/PBSmallCaps", "/PBSmallCapsScale"}
    else:
        return False
    if not required <= set(props.keys()) <= required | optional:
        return False
    for key, value in props.items():
        if key in ("/PBParagraphSpacing", "/PBParagraphIndents"):
            unit = 4 if key == "/PBParagraphSpacing" else 6
            if not isinstance(value, pdf.String) or len(bytes(value)) not in range(unit, 257*unit, unit):
                return False
        elif type(value) is not int:
            return False
    return True


def _redaction_untag(ops):
    """Keep paint and live text only. MCIDs would refer to the discarded structure tree."""
    clean, ids, depth = [], set(), 0
    for op in ops:
        name = str(op.operator)
        if name not in ("BMC", "BDC", "EMC"):
            clean.append(op)
            continue
        args = op.operands
        if name == "EMC":
            if depth == 0 or len(args):
                raise TextError("Chybné ukončení značky struktury.")
            depth -= 1
            continue
        depth += 1
        if name == "BMC":
            if len(args) != 1 or args[0] not in (pdf.Name.Artifact, UNDERLINE, STRIKE):
                raise TextError("Nepodporovaná značka obsahu.")
            continue
        if len(args) == 2 and _editor_layout_tag(*args):
            continue
        if (len(args) != 2 or args[0] not in (pdf.Name.P, pdf.Name.Figure)
                or not isinstance(args[1], pdf.Dictionary) or set(args[1].keys()) != {"/MCID"}):
            raise TextError("Značka obsahuje další vlastnosti nebo náhradní text.")
        ident = args[1].MCID
        if type(ident) is not int or ident < 0 or ident in ids:
            raise TextError("Neplatný nebo opakovaný identifikátor MCID.")
        ids.add(ident)
    if depth:
        raise TextError("Neuzavřená značka struktury.")
    return clean


def _check_untagged_output(node, seen):
    """Check page and Form streams again after serializing the new PDF."""
    if node.objgen in seen:
        return
    seen.add(node.objgen)
    obj = node.obj if isinstance(node, pdf.Page) else node
    if (any(k in obj for k in ("/StructParents", "/StructParent", "/Metadata", "/ActualText", "/Alt"))
            or "/Properties" in node.Resources
            or any(str(op.operator) in ("BMC", "BDC", "EMC", "DP", "MP")
                   for op in pdf.parse_content_stream(node))):
        raise TextError("V kopii zůstaly neověřené značky obsahu.")
    for _, tile in node.Resources.get("/Pattern", {}).items():
        _redaction_tile(tile, None)
    for _, child in node.Resources.get("/XObject", {}).items():
        if child.get("/Subtype") == pdf.Name.Form:
            _check_untagged_output(child, seen)


def _check_redaction_path(path, paint, ctm, stroke, bands):
    """Enclose each subpath and its fill closure in the box of its transformed control points."""
    width, cap, join, limit = stroke
    a, b, c, d, e, f = ctm
    pad_x = pad_y = 0
    if paint in ("S", "s", "B", "B*", "b", "b*"):
        # Extend for projecting square caps and the maximum permitted miter.
        radius = width/2 * max(2**0.5 if cap == 2 else 1, limit if join == 0 else 1)
        pad_x, pad_y = max(.5, radius*hypot(a, c)), max(.5, radius*hypot(b, d))
    pieces = []
    complex_path = False
    last = None
    lines = 0
    for name, args in path:
        if name in ("W", "W*"):
            continue
        if name in ("m", "re"):
            pieces.append([])
            lines = 0
        elif not pieces:
            raise TextError("Chybí začátek vektorové cesty.")
        if name == "h":
            last = start
            continue
        coords = list(zip(args[::2], args[1::2]))
        if name == "re":
            x, y, w, h = args
            coords = [(x, y), (x+w, y), (x+w, y+h), (x, y+h)]
        if name == "l":
            lines += 1
            if lines > 4 or (last[0] != args[0] and last[1] != args[1]):
                complex_path = True
        if name in ("c", "v", "y"):
            complex_path = True
        for x, y in coords:
            u, v = a*x+c*y+e, b*x+d*y+f
            if not isfinite(u) or not isfinite(v):
                raise TextError("Neplatná poloha vektorové cesty.")
            pieces[-1].append((u, v))
        if name in ("m", "re"):
            start = coords[0]
        last = start if name == "re" else coords[-1]
    if complex_path and bands:
        for piece in pieces:
            xs, ys = zip(*piece)
            left, right = min(xs)-pad_x, max(xs)+pad_x
            bottom, top = min(ys)-pad_y, max(ys)+pad_y
            if any(left <= r and right >= l and bottom <= t and top >= b0 for l, b0, r, t in bands):
                raise TextError("Křivka nebo její tah může zasahovat do znečitelnění.")


def _redaction_tile(tile, out):
    """Rebuild a coloured image tile from verified operands and a single bitmap."""
    if (not isinstance(tile, pdf.Stream)
            or any(type(tile.get(k)) is not int for k in ("/PatternType", "/PaintType", "/TilingType"))
            or tile.PatternType != 1
            or tile.get("/PaintType") != 1 or tile.get("/TilingType") not in (1, 2, 3)
            or any(k in tile for k in ("/F", "/OC", "/Ref"))):
        raise TextError("Nepodporovaný typ vzoru.")

    def numbers(values, count):
        if len(values) != count or any(type(v) not in (int, Decimal) or not isfinite(v) for v in values):
            raise TextError("Neplatná geometrie vzoru.")
        return list(values)

    box = numbers(tile.BBox, 4)
    dx, dy = numbers([tile.XStep, tile.YStep], 2)
    matrix = numbers(tile.get("/Matrix", [1, 0, 0, 1, 0, 0]), 6)
    if (box[0] >= box[2] or box[1] >= box[3] or not dx or not dy
            or matrix[0]*matrix[3] == matrix[1]*matrix[2]):
        raise TextError("Neplatný rozměr, posun nebo transformace vzoru.")
    ops = pdf.parse_content_stream(tile)
    if ([str(op.operator) for op in ops] != ["q", "cm", "Do", "Q"]
            or len(ops[0].operands) or len(ops[3].operands) or len(ops[2].operands) != 1
            or not isinstance(ops[2].operands[0], pdf.Name)):
        raise TextError("Vzor obsahuje další příkazy nebo text.")
    a, b, c, d, _, _ = numbers(ops[1].operands, 6)
    if a*d == b*c:
        raise TextError("Neplatná transformace obrázku ve vzoru.")
    key = str(ops[2].operands[0])
    image = _redaction_bitmap(tile.Resources.XObject[key], out)
    if out is not None:
        resources = pdf.Dictionary(XObject=pdf.Dictionary())
        resources.XObject[key] = image
        return out.make_stream(pdf.unparse_content_stream(ops), Type=pdf.Name.Pattern, PatternType=1,
                               PaintType=1, TilingType=int(tile.TilingType), BBox=box, Matrix=matrix,
                               XStep=dx, YStep=dy, Resources=resources)


def _redaction_content(page, document=None, out=None, parents=(), budget=None, ctm=(1, 0, 0, 1, 0, 0), bands=(),
                       stroke=(1., 0, 0, 10.)):
    if budget is None:
        budget = [256]
    resources = pdf.Dictionary()
    allowed = set("""Do gs q Q cm w J j M d i g G rg RG k K re m l c v y h S s f F f* B B* b b* n W W*
                     BT ET Tf Tc Tw Tz TL Ts Td TD Tm T* Tj TJ ' " Tr""".split())
    names, path = set(), []
    ops = _redaction_untag(pdf.parse_content_stream(page))
    visited, stack = set(), []
    pattern, tiles = None, set()
    arity = {"m": 2, "l": 2, "c": 6, "v": 4, "y": 4, "h": 0, "re": 4, "W": 0, "W*": 0}
    for op in ops:
        name = str(op.operator)
        if name == "INLINE IMAGE":
            raise TextError("Vložený obrázek.")
        args = op.operands
        if name in arity:
            if len(args) != arity[name] or any(type(v) not in (int, Decimal) for v in args):
                raise TextError("Neplatné souřadnice vektorové cesty.")
            path.append((name, tuple(map(float, args))))
            continue
        if path:
            if name not in ("S", "s", "f", "F", "f*", "B", "B*", "b", "b*", "n"):
                raise TextError("Nejednoznačná vektorová cesta.")
            if pattern is not None and name in ("f", "F", "f*", "B", "B*", "b", "b*"):
                if not pattern or len(path) != 1 or path[0][0] != "re":
                    raise TextError("Vzor mimo ověřitelnou obdélníkovou výplň.")
                x, y, w, h = path[0][1]
                if _image_hits_selection(compose(ctm, (w, 0, 0, h, x, y)), bands):
                    raise TextError(f"Vzor {pattern} zasahuje do znečitelnění.")
            _check_redaction_path(path, name, ctm, stroke, bands)
            path.clear()
        if name == "q":
            stack.append((ctm, stroke, pattern))
        elif name == "Q":
            if not stack:
                raise TextError("Neplatný grafický stav.")
            ctm, stroke, pattern = stack.pop()
        elif name == "cm":
            if len(args) != 6 or any(type(v) not in (int, Decimal) for v in args):
                raise TextError("Neplatná transformace.")
            ctm = compose(ctm, tuple(map(float, args)))
        elif name == "w":
            if len(args) != 1 or type(args[0]) not in (int, Decimal) or args[0] < 0:
                raise TextError("Neplatná tloušťka čáry.")
            stroke = (float(args[0]), *stroke[1:])
        if name == "cs" and len(args) == 1 and isinstance(args[0], pdf.Name) and args[0] == pdf.Name.Pattern:
            pattern = ""
            continue
        if name == "scn":
            if pattern is None or len(args) != 1 or not isinstance(args[0], pdf.Name):
                raise TextError("Vzor má nepodporované nastavení barvy.")
            pattern = str(args[0])
            if pattern not in tiles:
                try:
                    tile = _redaction_tile(page.Resources.Pattern[pattern], out)
                except TextError as exc:
                    raise TextError(f"Vzor {pattern} → {exc}") from exc
                except (KeyError, AttributeError, TypeError, ValueError, OSError, pdf.PdfError) as exc:
                    raise TextError(f"Vzor {pattern} → Neplatná definice nebo zdroje.") from exc
                tiles.add(pattern)
                if out is not None:
                    if "/Pattern" not in resources:
                        resources.Pattern = pdf.Dictionary()
                    resources.Pattern[pattern] = tile
            continue
        if name in ("g", "rg", "k"):
            pattern = None
        if pattern is not None and name in ("Do", "BT", "Tj", "TJ", "'", '"'):
            raise TextError("Vzor může ovlivnit vnořený objekt nebo text.")
        if name not in allowed:
            raise TextError("Nepodporovaný obsah nebo skrytá textová vrstva.")
        if name in ("J", "j", "M"):
            if len(args) != 1:
                raise TextError("Neplatný počet parametrů čáry.")
            value = _redaction_line_value({"J": "/LC", "j": "/LJ", "M": "/ML"}[name], args[0])
            stroke = tuple(float(value) if name == k else old for k, old in zip(("w", "J", "j", "M"), stroke))
        if name == "gs":
            if len(args) != 1 or not isinstance(args[0], pdf.Name):
                raise TextError("Neplatný odkaz na grafický stav.")
            key = str(args[0])
            try:
                state = _redaction_graphics_state(page.Resources.ExtGState[key])
            except TextError as exc:
                raise TextError(f"{key} → {exc}") from exc
            except (KeyError, AttributeError, TypeError) as exc:
                raise TextError(f"{key} → Chybí definice grafického stavu.") from exc
            if "/ExtGState" not in resources:
                resources.ExtGState = pdf.Dictionary()
            resources.ExtGState[key] = state
            stroke = (stroke[0], state.get("/LC", stroke[1]), state.get("/LJ", stroke[2]),
                      float(state.get("/ML", stroke[3])))
        if name == "Tf":
            names.add(str(args[0]))
        if name == "Tr" and float(args[0]) not in (0, 1, 2):
            raise TextError("Neviditelný text nebo textová maska.")
        if name != "Do":
            continue
        key = str(args[0])
        if key in visited and not bands:
            continue
        visited.add(key)
        try:
            child = _redaction_form(page.Resources.XObject[key], document, out, parents, budget, ctm, bands, stroke)
        except TextError as exc:
            raise TextError(f"{key} → {exc}") from exc
        except (AttributeError, KeyError, ValueError, TypeError, IndexError, OSError, pdf.PdfError) as exc:
            raise TextError(f"{key} → Neplatné zdroje objektu.") from exc
        if out is not None:
            if "/XObject" not in resources:
                resources.XObject = pdf.Dictionary()
            resources.XObject[key] = child
    if path:
        raise TextError("Neukončená vektorová cesta.")
    if stack:
        raise TextError("Neuzavřený grafický stav.")
    seen = set()
    if names:
        resources.Font = pdf.Dictionary()
    for name in sorted(names):
        font = page.Resources.Font[name]
        _check_font_graph(font, seen)
        if out is not None:
            resources.Font[name] = out.copy_foreign(font if font.is_indirect else document.make_indirect(font))
    return pdf.unparse_content_stream(ops), resources


def _check_redaction_pages(data, document, fragments, order, number, bands):
    from contextlib import closing
    import unicodedata
    import pypdfium2 as pdfium

    def normalized(value):
        return "".join(c for c in unicodedata.normalize("NFKC", value).casefold()
                       if not c.isspace() and unicodedata.category(c) != "Cf")

    needles = {normalized("".join(part)) for part in fragments or ()}
    needles.discard("")
    if fragments is not None and (not needles or len(needles) > 256):
        raise TextError("Výběr nelze spolehlivě ověřit.")
    if "/AcroForm" in document.Root:
        raise TextError("Dokument obsahuje formulář.")
    if "/OCProperties" in document.Root:
        raise TextError("Dokument obsahuje volitelné vrstvy.")
    repeated = []
    with closing(pdfium.PdfDocument(data)) as trial:
        for position, index in enumerate(order, 1):
            try:
                item = document.pages[index-1]
                if item.obj.get("/Annots") or float(item.obj.get("/UserUnit", 1)) != 1:
                    raise TextError("Anotace nebo nestandardní měřítko.")
                _redaction_content(item, bands=bands if index == number else ())
                with closing(trial[index-1]) as page, closing(page.get_textpage()) as text:
                    value = normalized(text.get_text_bounded())
                    codes = [pdfium.raw.FPDFText_GetUnicode(text, i) for i in range(text.count_chars())]
                    if any(c in (0, 0xfffd) or c > 0x10ffff or unicodedata.category(chr(c)) in ("Co", "Cs")
                           for c in codes):
                        raise TextError("Část znaků nelze jednoznačně přečíst.")
                    stream = normalized("".join(map(chr, codes)))
                    if any(part in value or part in stream for part in needles):
                        repeated.append(position)
            except TextError as exc:
                raise TextError(f"Strana {position} – {exc}") from exc
    return repeated


def _matching_redaction_pixels(trial, original, size, boxes=()):
    # PDFium can round antialiased glyph edges differently after splitting a TJ.
    # Limit this exception to sparse, single-level RGB differences. Output always
    # uses the stripped rendering and is checked byte-for-byte after reopening.
    if len(trial) != len(original) or len(trial) != size[0]*size[1]*3:
        return False
    if trial == original:
        return True
    from PIL import Image, ImageChops
    diff = ImageChops.difference(Image.frombytes("RGB", size, trial), Image.frombytes("RGB", size, original))
    # In addition to the one-pixel masked border, a glyph antialias fringe
    # can reach the next pixel. Permit at most 3/255 per channel only along
    # that perimeter. Do not mask the neighbours or relax the page check.
    if boxes:
        from PIL import ImageDraw
        border = Image.new("L", size)
        draw = ImageDraw.Draw(border)
        for l, t, r, b in boxes:
            draw.rectangle((l-2, t-2, r+1, b+1), outline=255)
        fringe = Image.new("RGB",size)
        fringe.paste(diff,mask=border)
        if any(hi>3 for _,hi in fringe.getextrema()):
            return False
        diff = ImageChops.subtract(diff,fringe)
    hist = diff.histogram()
    return (all(hi <= 1 for _, hi in diff.getextrema())
            and sum(hist[i] for i in (1, 257, 513)) <= len(trial)//1000)


def _redacted_copy(document, data, source, number, bands, order, rotations, pending):
    """Keep live text and geometry. Rasters are transient comparison buffers only."""
    from contextlib import closing
    import pypdfium2 as pdfium

    masks = bands if isinstance(bands, dict) else {number: bands}
    with pdf.Pdf.new() as out:
        for index in order:
            page = document.pages[index-1]
            content, resources = _redaction_content(page, document, out, bands=masks.get(index, ()))
            target = out.add_blank_page()
            for box in ("MediaBox", "CropBox", "TrimBox", "BleedBox", "ArtBox"):
                if box == "MediaBox" or "/"+box in page.obj:
                    target.obj["/"+box] = pdf.Array(list(page.obj["/"+box]))
            target.Rotate = (int(page.obj.get("/Rotate", 0))+rotations[index-1]) % 360
            target.Resources = resources
            if index in masks:
                # Restore the initial CTM and clip before painting the independent
                # marker. Removing this marker cannot restore the removed glyphs.
                rects = [f"{l:.6f} {b:.6f} {r-l:.6f} {t-b:.6f} re f" for l, b, r, t in masks[index]]
                content = b"q\n"+content+b"\nn Q\nq 0 g\n"+"\n".join(rects).encode("ascii")+b"\nQ"
            target.Contents = out.make_stream(content)
        out.save(pending, min_version=document.pdf_version)

    remaining = 250_000_000
    with pdf.open(pending) as saved, closing(pdfium.PdfDocument(pending)) as result, \
            closing(pdfium.PdfDocument(data)) as trial, closing(pdfium.PdfDocument(source)) as original:
        if (len(saved.pages) != len(order) or len(result) != len(order)
                or set(saved.Root.keys()) != {"/Type", "/Pages"}
                or any(k in saved.trailer for k in ("/Info", "/Prev", "/Encrypt", "/XRefStm"))
                or saved.check_pdf_syntax()):
            raise TextError("Nelze ověřit strukturu nové kopie.")
        checked = set()
        for pos, index in enumerate(order):
            _check_untagged_output(saved.pages[pos], checked)
            angle = rotations[index-1]
            label = f"Strana {pos+1} – "
            with closing(original[index-1]) as before, closing(trial[index-1]) as expected, \
                    closing(result[pos]) as after:
                width, height = before.get_size()
                if angle % 180:
                    width, height = height, width
                if not (3 <= width <= 14400 and 3 <= height <= 14400):
                    raise TextError(label+"nepodporovaný rozměr.")
                size, boxes = _project_bands(before, masks.get(index, []), angle, width, height, 300/72)
                w, h = size
                remaining -= w*h
                if w*h > 25_000_000 or remaining < 0:
                    raise TextError(label+"překročen limit kontroly obrazu.")
                if (_redaction_inventory(expected) != _redaction_inventory(after)
                        or any(abs(x-y) > .01 for x, y in zip((width, height), after.get_size()))):
                    raise TextError(label+"nesouhlasí poloha znaků nebo rozměry.")
                with closing(expected.get_textpage()) as a, closing(after.get_textpage()) as b:
                    if a.get_text_bounded() != b.get_text_bounded():
                        raise TextError(label+"nesouhlasí čitelný text.")
                def compare(size, boxes):
                    left=_redaction_pixels(result,after,size,0,boxes)
                    right=_redaction_pixels(original,before,size,angle,boxes)
                    if _matching_redaction_pixels(left,right,size,boxes):
                        return None
                    from PIL import Image, ImageChops
                    diff=ImageChops.difference(Image.frombytes("RGB",size,left),Image.frombytes("RGB",size,right))
                    r,g,b=diff.split()
                    return ImageChops.lighter(ImageChops.lighter(r,g),b).point(lambda v:255 if v>1 else 0)

                markers = masks.get(index, [])
                if isinstance(markers, _MarkerBands) and markers.overhangs:
                    # Check all surviving ink outside the narrower painted bands
                    # against the stripped page. Only the comparison with the
                    # original also excludes ink of the deleted italic glyph.
                    clean = _redaction_pixels(trial,expected,size,angle,boxes)
                    painted = _redaction_pixels(result,after,size,0,boxes)
                    if not _matching_redaction_pixels(clean,painted,size,boxes):
                        raise TextError(label+"změnil se obraz mimo pruh.")
                    markers = markers + markers.overhangs
                    size, boxes = _project_bands(before,markers,angle,width,height,300/72)
                delta=compare(size,boxes)
                if delta is not None:
                    # A tiny TJ rounding shift can flip PDFium's subpixel
                    # hinting for a surviving glyph. Only retry on edited
                    # pages if rebuilding the stripped content itself is
                    # pixel-exact outside the masks at the original scale.
                    mismatch=label+"změnil se obraz mimo výběr."
                    if not boxes or not _matching_redaction_pixels(
                            _redaction_pixels(result,after,size,0,boxes),
                            _redaction_pixels(trial,expected,size,angle,boxes),size,boxes):
                        raise TextError(mismatch)
                    from PIL import Image, ImageChops, ImageFilter
                    if not delta.getbbox() or delta.histogram()[255]>min(1024,w*h//10000):
                        raise TextError(mismatch)
                    # Reject any change repeated at the same physical location
                    # at either higher resolution, including a one-pixel halo.
                    matched=False
                    for dpi in (330,360):
                        higher, projected = _project_bands(before,markers,angle,width,height,dpi/72)
                        pixels=higher[0]*higher[1]
                        remaining-=pixels
                        if pixels>25_000_000 or remaining<0:
                            raise TextError(mismatch)
                        other=compare(higher,projected)
                        if other is None:
                            matched=True
                        else:
                            region=delta.resize(higher,Image.Resampling.NEAREST).filter(ImageFilter.MaxFilter(3))
                            if ImageChops.multiply(region,other).getbbox():
                                raise TextError(mismatch)
                    if not matched:
                        raise TextError(mismatch)


def _recover_advances(run, source):
    """Match PDF codes to extracted glyphs when PDFium elides space glyphs."""
    if run["advances"] or not source:
        return
    from embedded_fonts import unicode_codes
    from text_edit import source_widths
    ops, pos, style = source[:3]
    font, size, tracking, word = style[:4]
    if font is None or size<=0 or code_size(font)!=2:
        return
    mapping=unicode_codes(font)
    chunks=[bytes(v) for v in show_items(ops[pos-1]) if isinstance(v,pdf.String)]
    if not mapping or any(len(chunk)%2 for chunk in chunks):
        return
    raw=b"".join(chunks)
    codes=[int.from_bytes(raw[i:i+2],"big") for i in range(0,len(raw),2)]
    widths=source_widths(font,2,set(codes))
    indices=[]
    for i,code in enumerate(codes):
        text=mapping.get(code)
        if code not in widths or not text:
            return
        start=len(indices)
        if text=="".join(g["text"] for g in run["glyphs"][start:start+len(text)]):
            indices.extend([i]*len(text))
        elif text!=" ":
            return
    if len(indices)==len(run["glyphs"]):
        run["advances"]=[widths[code]+1000*tracking/size for code in codes]
        run["glyph_indices"]=indices


_TERM_PATTERN = re.compile(r"\w+(?:[-'’‐‑]\w+)*")


def _font_pages(document, doc, order, name):
    """Match the same subset-stripped PDF names as the embedded face inventory."""
    from contextlib import closing
    from ctypes import byref, c_int, create_string_buffer
    from pypdfium2 import raw
    buffer, flags = create_string_buffer(1024), c_int()
    result = []
    for position, number in enumerate(order, 1):
        with closing(doc[number-1]) as page, closing(page.get_textpage()) as text:
            start, rects = None, []
            count = text.count_chars()
            for i in range(count+1):
                matches = False
                if i < count and not raw.FPDFText_IsGenerated(text, i):
                    length = raw.FPDFText_GetFontInfo(text, i, buffer, len(buffer), byref(flags))
                    if 0 < length <= len(buffer):
                        matches = re.sub(r"^[A-Z]{6}\+", "", buffer.value.decode("utf8", "replace")) == name
                if matches and start is None:
                    start = i
                elif not matches and start is not None:
                    for j in range(text.count_rects(start, i-start)):
                        bounds = text.get_rect(j)
                        if all(map(isfinite, bounds)):
                            rects.append(bounds)
                    start = None
            if rects:
                source = document.pages[number-1]
                result.append(dict(number=number, position=position, hits=[dict(rects=rects)],
                                   rotation=int(source.obj.get("/Rotate", 0)) % 360,
                                   boxes={key: list(map(float, getattr(source, key+"box")))
                                          for key in ("media", "crop", "trim", "bleed")}))
    return result


def _term_pages(document, doc, order, word):
    """Locate only the exact token, preserving PDFium character indices."""
    import pypdfium2 as pdfium
    from contextlib import closing
    pages = []
    for position, number in enumerate(order, 1):
        hits = []
        with closing(doc[number-1]) as page, closing(page.get_textpage()) as text:
            if word not in text.get_text_bounded():
                continue
            values = (pdfium.raw.FPDFText_GetUnicode(text, i) for i in range(text.count_chars()))
            chars = "".join(chr(v) if 0 < v <= 0x10ffff else "\ufffd" for v in values)
            for match in _TERM_PATTERN.finditer(chars):
                if match.group() != word:
                    continue
                if not hits:
                    text.count_rects()
                rects = [text.get_rect(i) for i in range(text.count_rects(match.start(), len(word)))]
                if rects and all(isfinite(x) for rect in rects for x in rect):
                    hits.append(dict(rects=rects))
        if hits:
            source = document.pages[number-1]
            pages.append(dict(number=number, position=position, hits=hits,
                              rotation=int(source.obj.get("/Rotate", 0)) % 360,
                              boxes={key: list(map(float, getattr(source, key+"box")))
                                     for key in ("media", "crop", "trim", "bleed")}))
    return pages


def _term_runs(page):
    from text_edit import source_objects, text_tree
    _, sources = text_tree(page)
    for run in source_objects(page, sources):
        _recover_advances(run, sources.get(run["block_token"]))
        text = "".join(g["text"] for g in run["glyphs"])
        for match in _TERM_PATTERN.finditer(text):
            yield match, run, sources


def _check_term_layout(page, jobs, number, masks, source_page):
    """Measure the rewritten PDF with PDFium, before publishing any page."""
    from text_edit import source_objects, text_tree

    def ink(glyphs):
        return [g for g in glyphs if not g["text"].isspace()]

    def area(a, b):
        return max(0, min(a[2], b[2])-max(a[0], b[0])) * max(0, min(a[3], b[3])-max(a[1], b[1]))

    def blocked(group):
        # Use the original glyphs, not the longer trial string or the first
        # occurrence of the word. No PDF text is persisted in the document.
        token, start, label = group
        old, _, edits = jobs[token]
        span = next(span for span, _ in edits if span.start == start)
        glyphs = old["glyphs"][span.start:span.stop]
        left, bottom, right, top = zip(*(g["bounds"] for g in ink(glyphs)))
        error = TextError(f"Strana {number} – náhrada „{label}“ překrývá okolní text nebo znečitelněnou "
                          "oblast. Zkraťte ji. Žádné změny nebyly provedeny.")
        error.collision = dict(word="".join(g["text"] for g in glyphs), value=label,
                               position=number, source=source_page,
                               bounds=[min(left),min(bottom),max(right),max(top)],
                               rotation=int(page.obj.get("/Rotate",0))%360,
                               boxes={key:list(map(float,getattr(page,key+"box")))
                                      for key in ("media","crop","trim","bleed")})
        raise error

    _, sources = text_tree(page)
    remaining = set(jobs)
    boxes = []
    for run in source_objects(page, sources):
        token = run["block_token"]
        glyphs = ink(run["glyphs"])
        if token not in jobs:
            boxes.extend((g["bounds"], None, [g["bounds"]]) for g in glyphs)
            continue
        remaining.discard(token)
        old, _, edits = jobs[token]
        cursor = 0
        expected = []
        for span, value in edits:
            for g in ink(old["glyphs"][cursor:span.start]):
                expected.append((g["text"], None, [g["bounds"]]))
            previous = [g["bounds"] for g in ink(old["glyphs"][span.start:span.stop])]
            group = (token, span.start, value)
            expected.extend((c, group, previous) for c in value if not c.isspace())
            cursor = span.stop
        for g in ink(old["glyphs"][cursor:]):
            expected.append((g["text"], None, [g["bounds"]]))
        if [g["text"] for g in glyphs] != [item[0] for item in expected]:
            raise TextError(f"Strana {number} – nelze ověřit polohu náhradního textu.")
        for g, (_, group, previous) in zip(glyphs, expected):
            boxes.append((g["bounds"], group, previous))
    if remaining:
        raise TextError(f"Strana {number} – nelze dohledat upravené textové objekty.")

    # Sweep tight boxes across all text objects, including rotated neighbours.
    # Within one replacement, kerning and ligatures may intentionally overlap.
    active = []
    for box, group, prior in sorted(boxes, key=lambda x:x[0][0]):
        if group and any(area(box, mask) > .01 for mask in masks):
            blocked(group)
        active = [item for item in active if item[0][2] > box[0]]
        for other, owner, original in active:
            if owner == group or other[3] <= box[1] or box[3] <= other[1]:
                continue
            overlap = area(box, other)
            if overlap <= .01:
                continue
            # Existing overhangs are harmless only where the two original
            # regions already met, with no increase in their intersection.
            intersection = (max(box[0],other[0]),max(box[1],other[1]),
                            min(box[2],other[2]),min(box[3],other[3]))
            if not any(area(a, intersection) >= overlap-.01 and area(b, intersection) >= overlap-.01
                       for a in prior for b in original):
                # When both terms change, prefer the one whose new glyph
                # extends into the other term's original area.
                if owner and any(area(b,intersection) >= overlap-.01 for b in prior):
                    blocked(owner)
                blocked(group or owner)
        active.append((box, group, prior))


def _replace_terms(document, page, jobs):
    from text_edit import text_tree, rendered_widths
    from embedded_fonts import unicode_codes
    changes = {}
    for token, (run, source, edits) in jobs.items():
        ops, pos, style = source[:3]
        font, size, tracking, word = style[:4]
        step = code_size(font)
        table = {v: k for k, v in unicode_codes(font).items()}
        if not table and step == 1 and str(font.get("/Encoding")) == "/WinAnsiEncoding":
            table = {bytes([i]).decode("cp1252", "ignore"): i for i in range(32, 256)}
        inserts, skip = {}, set()
        for span, value in edits:
            ids = [run["glyph_indices"][i] for i in span]
            if any(c not in table for c in value) or not step or size <= 0:
                raise TextError("Náhradní text obsahuje znaky mimo vložené písmo.")
            codes = [table[c] for c in value]
            widths = rendered_widths(font, step, codes)
            if set(codes) != widths.keys() or ids != list(range(ids[0], ids[0]+len(ids))):
                raise TextError("Nelze ověřit šířky náhradních znaků.")
            width = sum(widths[c]+1000*(tracking+(word if step == 1 and c == 32 else 0))/size for c in codes)
            inserts[ids[0]] = pdf.String(b"".join(c.to_bytes(step,"big") for c in codes)), width
            skip.update(ids)
        output, index = [], 0
        for item in show_items(ops[pos-1]):
            if not isinstance(item, pdf.String):
                output.append(item)
                continue
            raw = bytes(item)
            for i in range(0, len(raw), step):
                if index in inserts:
                    output.extend(inserts[index])
                if index in skip:
                    output.append(-run["advances"][index])
                else:
                    output.append(pdf.String(raw[i:i+step]))
                index += 1
        changes[token] = instruction("TJ", pdf.Array(output))
    ops, _ = text_tree(page, document, replacements=changes)
    page.obj.Contents = document.make_stream(pdf.unparse_content_stream(ops))


def _target_jobs(page, actions):
    """Resolve individual PDFium hits by geometry, never just by their spelling."""
    from text_edit import source_objects, text_tree
    _, sources = text_tree(page)
    jobs, erase, changes = {}, {}, []
    runs = source_objects(page, sources)
    occupied = set()
    for run in runs:
        _recover_advances(run, sources.get(run["block_token"]))
    for action in actions:
        query, rects = action["word"], action.get("rects")
        if not query or not query.strip() or not rects:
            raise TextError("Chybí poloha nálezu.")
        pattern = re.compile(r"\s+".join(map(re.escape, query.split())), re.I)
        candidates = []
        for run in runs:
            glyphs = run["glyphs"]
            text = "".join(g["text"] for g in glyphs)
            if any(len(g["text"]) != 1 for g in glyphs):
                continue
            for match in pattern.finditer(text):
                def covered(g):
                    l,b,r,t = g["bounds"]
                    return any(x-.4 <= (l+r)/2 <= u+.4 and y-.4 <= (b+t)/2 <= v+.4
                               for x,y,u,v in rects)
                if not all(covered(g) for g in glyphs[match.start():match.end()] if not g["text"].isspace()):
                    continue
                start,end = match.span()
                if action.get("whole") and action.get("black"):
                    for token in _TERM_PATTERN.finditer(text):
                        if token.start() < end and start < token.end():
                            start,end = min(start,token.start()), max(end,token.end())
                candidates.append((run,range(start,end),text[start:end]))
        if len(candidates)!=1:
            raise TextError("Nález nelze jednoznačně přiřadit znakům. Upřesněte výběr v dokumentu.")
        run,span,original = candidates[0]
        token = run["block_token"]
        positions = {(token,i) for i in span}
        if positions <= occupied and action.get("black") and set(span)<=set(erase.get(token,())):
            continue
        if not token or positions & occupied:
            raise TextError("Vybrané výrazy se překrývají.")
        occupied.update(positions)
        value = "" if action.get("black") else action.get("value","")
        if action.get("black"):
            erase.setdefault(token,[]).extend(span)
        elif not run["advances"] or not value.strip() or len(value)>512:
            raise TextError("Zkontrolujte náhradní výraz a kódování písma.")
        else:
            jobs.setdefault(token,(run,sources[token],[]))[2].append((span,value))
        changes.append((original,value))
    for _,_,edits in jobs.values():
        edits.sort(key=lambda pair: pair[0].start)
    return jobs,erase,changes


def _target_batch(document,data,request,pending,order):
    from collections import Counter
    from contextlib import closing
    from io import BytesIO
    import pypdfium2 as pdfium
    grouped,changes,masks = {},{},{}
    for item in request["terms"]:
        n=item.get("source")
        if n not in order:
            raise TextError("Strana nálezu se změnila.")
        grouped.setdefault(n,[]).append(item)
    for n,items in grouped.items():
        jobs,erase,changes[n]=_target_jobs(document.pages[n-1],items)
        if erase:
            selections=[dict(token=k,glyphs=sorted(v)) for k,v in erase.items()]
            redaction_preview(document,data,dict(view=dict(page=n),text_selection=selections),False,masks=masks)
    pages=list(range(1,len(document.pages)+1))
    if masks:
        buf=BytesIO()
        document.save(buf)
        untouched=[n for n in pages if n not in masks]
        if untouched:
            _check_redaction_pages(buf.getvalue(),document,None,untouched,0,[])
        _redacted_copy(document,buf.getvalue(),data,0,masks,pages,[0]*len(pages),pending)
    if any(not item.get("black") for item in request["terms"]):
        with pdf.open(pending if masks else BytesIO(data),allow_overwriting_input=bool(masks)) as target:
            for n,items in grouped.items():
                replacements=[v for v in items if not v.get("black")]
                if not replacements:
                    continue
                page=target.pages[n-1]
                jobs,_,_=_target_jobs(page,replacements)
                _replace_terms(target,page,jobs)
                _check_term_layout(page,jobs,order.index(n)+1,masks.get(n,()),n)
            target.save(pending)
    with pdf.open(pending) as check:
        if len(check.pages)!=len(pages) or check.check_pdf_syntax():
            raise TextError("Výsledek úpravy nelze ověřit.")
    def visible(text):
        return Counter(c for c in text if not c.isspace())
    def content(doc,n):
        with closing(doc[n-1]) as page, closing(page.get_textpage()) as layer:
            return visible(layer.get_text_bounded())
    with closing(pdfium.PdfDocument(data)) as original, closing(pdfium.PdfDocument(pending)) as result:
        for n in grouped:
            expected=content(original,n)
            for old,new in changes[n]:
                expected.subtract(visible(old))
                expected.update(visible(new))
            if expected!=content(result,n):
                raise TextError("Po změně nelze ověřit text na straně %d." % n)
    return pages if masks else sorted(grouped)


def text_batch(document, data, request, pending=None):
    """Resolve all terms against one revision. Never publish a partial batch."""
    from collections import Counter
    from io import BytesIO
    from contextlib import closing
    import re
    import pypdfium2 as pdfium
    order = request.get("term_order") or list(range(1, len(document.pages)+1))
    if not set(order) <= set(range(1, len(document.pages)+1)):
        raise TextError("Neplatné pořadí stran.")
    if pending is None:
        with closing(pdfium.PdfDocument(data, password=request.get("pdf_password") or None)) as doc:
            if request.get("font_mark"):
                return _font_pages(document, doc, order, request["font_mark"])
            if request.get("term_word"):
                return _term_pages(document, doc, order, request["term_word"])
            query = request["term_query"].strip().casefold()
            counts = Counter()
            for n in dict.fromkeys(order):
                with closing(doc[n-1]) as page, closing(page.get_textpage()) as text:
                    counts.update(w for w in _TERM_PATTERN.findall(text.get_text_bounded())
                                  if query and query in w.casefold())
        return [dict(word=w, count=counts[w]) for w in sorted(counts, key=str.casefold)]
    if any(item.get("source") or item.get("part") for item in request.get("terms", [])):
        # Resolve unique terms to the same anchored operations as individual hits.
        targets = []
        for item in request["terms"]:
            if item.get("source"):
                targets.append(item)
                continue
            seen = 0
            for n in dict.fromkeys(order):
                for match, run, _ in _term_runs(document.pages[n-1]):
                    if match.group() != item["word"]:
                        continue
                    seen += 1
                    query = item.get("part") or item["word"]
                    for sub in re.finditer(re.escape(query), match.group(), re.I):
                        start = match.start()+sub.start()
                        glyphs = run["glyphs"][start:start+len(sub.group())]
                        targets.append(dict(item,source=n,word=sub.group(),rects=[g["bounds"] for g in glyphs]))
            if seen != item["count"]:
                raise TextError("Počet výskytů výrazu se změnil.")
        if not targets:
            raise TextError("Vyberte text.")
        return _target_batch(document,data,dict(request,terms=targets),pending,order)
    actions = {r["word"]: r for r in request.get("terms", [])}
    masks, changed, selections = {}, set(), {}
    if request.get("text_selection"):
        selections[request["view"]["page"]] = request["text_selection"]
    if actions:
        expected = Counter({k:v["count"] for k,v in actions.items()})
        seen = Counter()
        for n in dict.fromkeys(order):
            page = document.pages[n-1]
            jobs, erase = {}, {}
            for match, run, sources in _term_runs(page):
                w = match.group()
                if w not in actions:
                    continue
                token = run["block_token"]
                if not token or any(len(g["text"]) != 1 for g in run["glyphs"]):
                    raise TextError("Výraz nelze jednoznačně přiřadit znakům PDF.")
                seen[w] += 1
                span = range(*match.span())
                if actions[w].get("black"):
                    erase.setdefault(token, []).extend(span)
                else:
                    value = actions[w].get("value", "")
                    if not run["advances"] or not value.strip() or len(value)>512:
                        raise TextError("Zkontrolujte náhradní výraz a kódování písma.")
                    jobs.setdefault(token, (run, sources[token], []))[2].append((span, value))
            if erase:
                selections[n] = [dict(token=k,glyphs=v) for k,v in erase.items()]
            if jobs:
                changed.add(n)
        if expected != seen:
            raise TextError("Ne všechny výskyty lze bezpečně upravit. Změny nebyly provedeny.")
    displayed = {n:i for i,n in enumerate(order,1)}
    order = list(range(1,len(document.pages)+1))
    for n, selection in selections.items():
        redaction_preview(document, data, dict(view=dict(page=n), text_selection=selection), False, masks=masks)
    if masks:
        buf = BytesIO()
        document.save(buf)
        untouched = [n for n in order if n not in masks]
        if untouched:
            _check_redaction_pages(buf.getvalue(),document,None,untouched,0,[])
        _redacted_copy(document, buf.getvalue(), data, 0, masks, order, [0]*len(order), pending)
    if changed:
        # Resolve again after removal. Never treat a replacement as a new match.
        with pdf.open(pending if masks else BytesIO(data), allow_overwriting_input=bool(masks)) as target:
            applied = Counter()
            for n in sorted(changed, key=displayed.get):
                jobs = {}
                page = target.pages[n-1]
                for match, run, sources in _term_runs(page):
                    key = match.group()
                    if key in actions and not actions[key].get("black"):
                        applied[key] += 1
                        token = run["block_token"]
                        jobs.setdefault(token, (run, sources[token], []))[2].append(
                            (range(*match.span()),actions[key]["value"]))
                _replace_terms(target, page, jobs)
                _check_term_layout(page, jobs, displayed[n], masks.get(n, ()), n)
            if applied != Counter({w:v["count"] for w,v in actions.items() if not v.get("black")}):
                raise TextError("Výskyty se změnily.")
            target.save(pending)
    if not (changed or masks):
        raise TextError("Vyberte text.")
    with pdf.open(pending) as check:
        if len(check.pages) != len(order) or check.check_pdf_syntax():
            raise TextError("Výsledek úpravy nelze ověřit.")
    if actions:
        # Validate per page against the full-text layer, independently of
        # tokenisation in the content streams. Disallow partial-word edits.
        with closing(pdfium.PdfDocument(data)) as original, closing(pdfium.PdfDocument(pending)) as result:
            pattern = re.compile(r"\w+(?:[-'’‐‑]\w+)*")
            def words(doc, n):
                with closing(doc[n-1]) as page, closing(page.get_textpage()) as text:
                    return pattern.findall(text.get_text_bounded())
            for n in changed | set(masks):
                expected = Counter()
                for word in words(original,n):
                    if word not in actions:
                        expected[word]+=1
                    elif not actions[word].get("black"):
                        expected.update(pattern.findall(actions[word]["value"]))
                if expected != Counter(words(result,n)):
                    raise TextError(f"Strana {n} – po změně nelze ověřit čitelnost všech výrazů.")
    return order if masks else sorted(changed)
