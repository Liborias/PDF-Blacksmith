"""Read-only Save As preflight. A plan is never a grant to write or embed."""
from collections import defaultdict
from hashlib import sha256
from io import BytesIO
import json
import re

import pikepdf as pdf
from fontTools.pens.recordingPen import DecomposingRecordingPen
from fontTools.ttLib import TTFont

from embedded_fonts import unicode_codes
from save_font_inventory import local_fonts, metadata, restrictions, scan_fonts
from text_edit import code_size, source_widths


class Blocked(ValueError):
    pass


def require(condition, reason):
    if not condition:
        raise Blocked(reason)


def collect(document):
    """Retain PDF codes, not text strings. Repeated shows share one resource."""
    used = {}

    def show(row, font, value):
        step = code_size(font)
        entry = used.setdefault(id(row), (font, set()))
        if not step:
            return
        for part in value if isinstance(value, pdf.Array) else [value]:
            if isinstance(part, pdf.String):
                data = bytes(part)
                if len(data) % step:
                    row["broken"] = True
                elif step == 1:
                    entry[1].update(data)
                else:
                    entry[1].update(int.from_bytes(data[i:i+2], "big") for i in range(0, len(data), 2))

    rows, warnings = scan_fonts(document, show)
    return [(row, *used[id(row)]) for row in rows.values() if id(row) in used], warnings


def load_face(data, index=-1):
    require(0 < len(data) <= 64 << 20, "invalid_size")
    tt = TTFont(BytesIO(data), fontNumber=index)
    info = metadata(tt)
    require(info["truetype"] and info["glyphs"] and "fvar" not in tt, "unsupported_face")
    return tt, info, dict(sha256=sha256(data).hexdigest(), index=index,
                          name=info["postscript"], revision=info["revision"])


def physical(candidate):
    expected, path, index = candidate
    with path.open("rb") as stream:
        data = stream.read((64 << 20) + 1)
    tt, info, identity = load_face(data, index)
    require(info == expected, "source_changed")
    require(info["postscript"] and info["family"] and info["face"] and tt.getBestCmap(),
            "incomplete_face")
    require(not re.match(r"^[A-Z]{6}\+", info["postscript"]), "subset_source")
    return tt, info, identity


def resolve(font, codes, tt):
    step = code_size(font)
    require(step and codes, "unsupported_encoding")
    widths = source_widths(font, step, codes)
    mapping = unicode_codes(font)
    cmap = tt.getBestCmap() or {}
    if step == 1:
        require(font.get("/Encoding") == pdf.Name.WinAnsiEncoding, "unsupported_encoding")
    else:
        child = font.DescendantFonts[0]
        require(child.Subtype == pdf.Name.CIDFontType2, "unsupported_encoding")
        gids = child.get("/CIDToGIDMap", pdf.Name.Identity)
        if isinstance(gids, pdf.Stream):
            gids = gids.read_bytes()
        else:
            require(gids == pdf.Name.Identity, "unsupported_mapping")
            gids = None
    result = []
    for code in sorted(codes):
        text = mapping.get(code)
        if step == 1:
            win = bytes([code]).decode("cp1252", "replace")
            require(win.isprintable() and win != "\ufffd" and code not in (160, 173), "unsupported_code")
            require("/ToUnicode" not in font or win == text, "unicode_mismatch")
            text = win
            glyph = cmap.get(ord(text))
            require(glyph, "missing_glyph")
            gid = tt.getGlyphID(glyph)
        else:
            require(text and (len(text) == 1 or text in ("fi", "fl")), "missing_unicode")
            require(gids is None or 2*code+2 <= len(gids), "missing_gid")
            gid = code if gids is None else int.from_bytes(gids[2*code:2*code+2], "big")
            if len(text) > 1:
                # A CID can represent a ligature. Keep ToUnicode intact and require
                # its actual physical glyph, including legacy Myriad private codes.
                slots = (0xFB01, 0xF001) if text == "fi" else (0xFB02, 0xF002)
                slot = next((u for u in slots if u in cmap and tt.getGlyphID(cmap[u]) == gid), None)
                require(slot is not None, "unicode_mismatch")
                text = chr(slot)
            if ord(text) in cmap:
                require(tt.getGlyphID(cmap[ord(text)]) == gid, "unicode_mismatch")
        require(0 < gid < tt["maxp"].numGlyphs, "missing_glyph")
        glyph = tt.getGlyphName(gid)
        advance = tt["hmtx"][glyph][0] * 1000 / tt["head"].unitsPerEm
        require(code in widths and abs(widths[code] - advance) <= 0.501, "pdf_width_mismatch")
        result.append(dict(code=code, unicode=ord(text), embedded_gid=gid, source_gid=gid,
                           width=widths[code]))
    return result


def outline(glyphs, name):
    pen = DecomposingRecordingPen(glyphs)
    glyphs[name].draw(pen)
    return pen.value


def compare(original, replacement, mapping):
    require(original["head"].unitsPerEm == replacement["head"].unitsPerEm, "units_mismatch")
    src, dst = original.getGlyphSet(), replacement.getGlyphSet()
    cmap = replacement.getBestCmap() or {}
    for pair in mapping:
        before = original.getGlyphName(pair["embedded_gid"])
        after = cmap.get(pair["unicode"])
        require(after and replacement.getGlyphID(after) > 0, "missing_glyph")
        require(original["hmtx"][before] == replacement["hmtx"][after], "metrics_mismatch")
        require(outline(src, before) == outline(dst, after), "outline_mismatch")
        pair["source_gid"] = replacement.getGlyphID(after)


def dependencies(tt, mapping):
    glyf = tt["glyf"]
    ids = {0} | {pair["source_gid"] for pair in mapping}
    pending = list(ids)
    while pending:
        name = tt.getGlyphName(pending.pop())
        for component in glyf[name].getComponentNames(glyf):
            gid = tt.getGlyphID(component)
            if gid not in ids:
                ids.add(gid)
                pending.append(gid)
    return sorted(ids)


def verify(row, font, codes, scope, candidates, editable, sources=None):
    require(not row.get("broken"), "invalid_code_length")
    require(code_size(font), "unsupported_encoding")
    face = font.DescendantFonts[0] if code_size(font) == 2 else font
    stream = face.get("/FontDescriptor", pdf.Dictionary()).get("/FontFile2")
    require(isinstance(stream, pdf.Stream), "missing_reference")
    original, info, identity = load_face(stream.read_bytes())
    name = re.sub(r"^[A-Z]{6}\+", "", info["postscript"])
    require(not name or name == row["name"], "name_mismatch")
    mapping = resolve(font, codes, original)
    flags = restrictions(info["version"], info["flags"], subset=scope == "subset", editable=editable)
    result = dict(embedded=identity, mapping=mapping, family=info["family"])
    if scope == "subset":
        result.update(source=identity, glyphs=dependencies(original, mapping))
    else:
        name = name or row["name"]
        require(name and info["revision"] is not None, "unknown_identity")
        matches = candidates[name]
        require(matches, "missing_face")
        same = [c for c in matches if c[0]["revision"] == info["revision"]]
        require(same, "version_mismatch")
        require(len(same) == 1, "ambiguous_face")
        local, meta, source = physical(same[0])
        for key in ("family", "face"):
            require(not info[key] or meta[key] == info[key], "style_mismatch")
        require(meta["glyphs"] >= info["glyphs"], "incomplete_face")
        compare(original, local, mapping)
        flags += restrictions(meta["version"], meta["flags"], subset=False, editable=editable)
        if sources is not None:
            # Keep filesystem locations private to the writing process.
            sources[(source["sha256"], source["index"])] = same[0][1]
        result.update(source=source, family=meta["family"])
    return dict(result, status="confirm" if flags else "ready", reasons=sorted(set(flags)))


def file_choice(candidate):
    _, path, index = candidate
    _, info, identity = physical(candidate)
    # Keep paths local. Bind the choice to the file, its bytes and collection index.
    token = sha256(json.dumps([str(path), identity], sort_keys=True).encode()).hexdigest()
    label = path.name + (f" #{index + 1}" if index >= 0 else "")
    if info["revision"] is not None:
        label += f" · v{info['revision']:.4f}"
    return dict(key=token, label=label + " · " + identity["sha256"][:10])


def matching_files(used, catalog, editable):
    by_name = defaultdict(list)
    families = set()
    for row, font, codes in used:
        name = row["name"]
        by_name[name].append((row, font, codes))
        families.update(c[0]["family"] for c in catalog.get(name, ()))
    choices = {}
    for name, candidates in catalog.items():
        if not name or len(candidates) < 2:
            continue
        for candidate in candidates:
            if name not in by_name and candidate[0]["family"] not in families:
                continue
            try:
                option = file_choice(candidate)
                for row, font, codes in by_name.get(name, ()):
                    verify(row, font, codes, "full", {name: [candidate]}, editable)
            except Exception:
                continue
            choices.setdefault(name, []).append(option)
    return choices


def plan(document, scope, *, editable=True, family_faces=None, sources=None, selection=None, modes=None,
         picks=None, discover=False):
    """family_faces is the explicit list reviewed by the user, never inferred completeness."""
    entries, warnings = [], set()
    catalog = defaultdict(list)
    choices = {}
    if modes is not None:
        require(selection is None and isinstance(modes, dict) and 0 < len(modes) <= 4096
                and all(isinstance(k, str) and 0 < len(k) <= 255 and v in ("subset", "full", "family")
                        for k, v in modes.items()), "invalid_selection")
        require(scope == ("family" if "family" in modes.values() else
                          "full" if "full" in modes.values() else "subset"), "invalid_scope")
    if scope != "preserve":
        used, warnings = collect(document)
        if modes is not None:
            require(set(modes) == {row["name"] for row, _, _ in used}, "stale_selection")
        if scope in ("full", "family") and used:
            for candidate in local_fonts(warnings, sources=True):
                catalog[candidate[0]["postscript"]].append(candidate)
        if discover:
            choices = matching_files(used, catalog, editable)
        if picks is not None:
            require(scope in ("full", "family") and modes is not None and
                    isinstance(picks, dict) and 0 < len(picks) <= 4096, "invalid_selection")
            for name, key in picks.items():
                require(isinstance(key, str) and re.fullmatch("[0-9a-f]{64}", key)
                        and name in catalog, "invalid_selection")
                matches = []
                for candidate in catalog[name]:
                    try:
                        if file_choice(candidate)["key"] == key:
                            matches.append(candidate)
                    except Exception:
                        continue
                require(len(matches) == 1, "source_changed")
                catalog[name] = matches
        for index, (row, font, codes) in enumerate(used):
            result = dict(name=row["name"], pages=sorted(row["pages"]), resource=index,
                          objgen=list(font.objgen))
            choice = scope if modes is None else modes[row["name"]]
            if modes is not None:
                result["mode"] = choice
            try:
                result.update(verify(row, font, codes, choice, catalog, editable, sources))
            except Blocked as exc:
                result.update(status="blocked", reasons=[str(exc)])
            except Exception:
                result.update(status="blocked", reasons=["unreadable_source"])
            entries.append(result)
    skipped = []
    if selection is not None:
        require(scope in ("full", "family") and isinstance(selection, list) and len(selection) <= 4096
                and all(isinstance(s, str) and 0 < len(s) <= 255 for s in selection), "invalid_selection")
        # An explicit empty selection means all technically available faces.
        keep = []
        for entry in entries:
            if entry["status"] == "blocked" or selection and entry["family"] not in selection:
                skipped.append(entry)
            else:
                keep.append(entry)
        entries = keep
        if not entries or set(selection) - {e["family"] for e in entries}:
            warnings.add("empty_selection")
    if scope == "family":
        family_entries = [r for r in entries if r.get("mode", scope) == "family"]
        families = {r["family"] for r in family_entries if r.get("family")}
        names = {r["name"] for r in family_entries}
        requested = set(family_faces or ())
        available = {name for name, faces in catalog.items()
                     if any(info["family"] in families for info, _, _ in faces)}
        if selection is not None:
            available -= {e["name"] for e in skipped}
        if not requested or available - requested or names - requested:
            warnings.add("review_family_faces")
        for name in sorted((requested | available) - names):
            result = dict(name=name, unused=True)
            try:
                require(catalog[name], "missing_face")
                require(len(catalog[name]) == 1, "ambiguous_face")
                _, info, identity = physical(catalog[name][0])
                require(info["family"] in families, "unrelated_family")
                flags = restrictions(info["version"], info["flags"], subset=False, editable=editable)
                if sources is not None:
                    sources[(identity["sha256"], identity["index"])] = catalog[name][0][1]
                result.update(source=identity, family=info["family"], reasons=flags,
                              status="confirm" if flags else "ready")
            except Blocked as exc:
                result.update(status="blocked", reasons=[str(exc)])
            except Exception:
                result.update(status="blocked", reasons=["unreadable_source"])
            if selection is not None and result["status"] == "blocked" and name in available:
                skipped.append(result)
                available.remove(name)
            else:
                entries.append(result)
    states = {r["status"] for r in entries}
    blockers = warnings - {"local_scan_incomplete"} if scope != "family" or selection is not None or modes is not None else warnings
    status = "blocked" if blockers or "blocked" in states else "confirm" if "confirm" in states else "ready"
    result = dict(scope=scope, editable=editable, status=status, entries=entries, warnings=sorted(warnings))
    if discover:
        result["candidates"] = choices
    if picks is not None:
        result["font_picks"] = picks
    if modes is not None:
        result["font_modes"] = modes
    if selection is not None:
        result.update(font_selection=selection, skipped=skipped)
    if scope == "family":
        result["available_faces"] = sorted((available | names) - {""})
    return result


def bind_plan(result, digest):
    result["document"] = digest
    payload = json.dumps(result, sort_keys=True, separators=(",", ":"), allow_nan=False)
    result["plan_id"] = sha256(payload.encode()).hexdigest()
    return result


def glyph_metrics(tt, glyph):
    shape = tt["glyf"][glyph]
    height = (shape.yMax - shape.yMin) if shape.numberOfContours else 0
    units = tt["head"].unitsPerEm
    return tt["hmtx"][glyph][0] / units, height / units


def face_style(tt):
    os2 = tt.get("OS/2")
    return (getattr(os2, "usWeightClass", 400), getattr(os2, "usWidthClass", 5),
            bool(tt["head"].macStyle & 2 or getattr(os2, "fsSelection", 0) & 1))


def source_metrics(samples):
    result = []
    for font, counts in samples.values():
        face = font.DescendantFonts[0] if code_size(font) == 2 else font
        tt, _, _ = load_face(face.FontDescriptor.FontFile2.read_bytes())
        style = face_style(tt)
        for pair in resolve(font, set(counts), tt):
            _, height = glyph_metrics(tt, tt.getGlyphName(pair["embedded_gid"]))
            result.append((pair["unicode"], pair["width"]/1000, height, counts[pair["code"]], style))
    require(result, "no_metrics")
    return result


def distance(tt, samples, priority, details=None):
    cmap = tt.getBestCmap() or {}
    weight, width, italic = face_style(tt)
    dw = dh = style = total = heights = 0
    old_height = new_height = 0
    identical = True
    for code, w, h, count, (old_weight, old_width, old_italic) in samples:
        require(code in cmap and tt.getGlyphID(cmap[code]) > 0, "missing_glyph")
        advance, height = glyph_metrics(tt, cmap[code])
        dw += count * abs(advance-w) / max(w, .1)
        if h > 0 and height > 0:
            old_height += count*h
            new_height += count*height
        if h or height:
            dh += count * abs(height-h) / max(h, .1)
            heights += count
            identical &= abs(height-h) < 1e-8
        style += count * (abs(old_weight-weight)/2000 + abs(width-old_width)/20 + .15*(italic!=old_italic))
        total += count
    dw, dh = dw/total, dh/max(1, heights)
    score = (.8*dw+.2*dh if priority == "width" else .2*dw+.8*dh) + style/total
    if details is not None:
        details.update(heightScore=round(max(0,100*(1-.2*dw-.8*dh-style/total)),1),
                       heightRatio=old_height/new_height if new_height else 0,
                       exact=identical and bool(heights), widthDiff=round(dw*100,1), heightDiff=round(dh*100,1))
    return score, round(dw*100, 1), round(dh*100, 1), identical and bool(heights)


def ranked_faces(targets, samples, priority):
    rows = []
    for key, (info, path, index) in targets.items():
        name = f"{info['family']} · {info['face']} ({info['postscript']})"
        category, similarity = 7, 0
        metrics = {}
        try:
            with TTFont(path, fontNumber=index, lazy=True) as tt:
                category = font_category(tt)
                score, w, h, same = distance(tt, samples, priority, metrics) if samples else (1,0,0,False)
                similarity = round(max(0,100*(1-score)),1)
            restricted = bool(restrictions(info["version"], info["flags"], subset=False, editable=True))
            rank = (int(restricted or (priority == "exact" and not same)), score, name.casefold())
            label = (f"↔ {w:g}%  ↕ {h:g}%  ·  " if samples else "") + name
        except Exception:
            rank = (2, 0, name.casefold())
            label = name
        rows.append((rank, dict(key=key, name=label, file=path.name, category=category, score=similarity, family=info["family"], style=info["face"], **metrics)))
    return [entry for _, entry in sorted(rows, key=lambda x: x[0])]


def replacement_check(document, source="", target="", order=None, *, write_data=None, priority=""):
    """Page content only. No font or PDF objects are modified by this check."""
    if order is not None:
        require(isinstance(order, list) and 0 < len(order) <= 100000 and
                all(type(n) is int and 1 <= n <= len(document.pages) for n in order), "invalid_pages")
    require(priority in ("", "width", "height", "exact"), "priority")
    samples = {}
    sources, decoders, chars = {}, {}, set()
    unknown = False

    locations = {}
    def occurrence(row, font, value, page, path, tag):
        nonlocal unknown
        parts = [bytes(x) for x in (value if isinstance(value, pdf.Array) else [value])
                 if isinstance(x, pdf.String) and len(bytes(x))]
        if not parts:
            return
        name = row["name"]
        require(name and len(name) <= 255, "invalid_face")
        item = sources.setdefault(name, dict(name=name, count=0, pages=set()))
        item["count"] += 1
        item["pages"].add(page)
        if name != source:
            return
        step = code_size(font)
        if not step:
            unknown = True
            return
        if step == 1 and (font.Subtype != pdf.Name.TrueType or
                          font.get("/Encoding") != pdf.Name.WinAnsiEncoding):
            unknown = True
        if id(row) not in decoders:
            decoders[id(row)] = unicode_codes(font)
        mapping = decoders[id(row)]
        win = step == 1 and font.get("/Encoding") == pdf.Name.WinAnsiEncoding and "/ToUnicode" not in font
        for data in parts:
            if len(data) % step:
                unknown = True
                continue
            for i in range(0, len(data), step):
                code = data[i:i+step]
                if priority:
                    counts = samples.setdefault(id(row), (font, defaultdict(int)))[1]
                    counts[int.from_bytes(code, "big")] += 1
                text = code.decode("cp1252", "replace") if win else mapping.get(int.from_bytes(code, "big"))
                if not text or "\ufffd" in text or not text.isprintable() and text != "\xa0":
                    unknown = True
                else:
                    if step == 1 and code.decode("cp1252", "replace") != text:
                        unknown = True
                    chars.add(text)
                    if write_data is not None:
                        physical_page = order[page-1] if order else page
                        codes = locations.setdefault((physical_page, path, tag), {})
                        codes[int.from_bytes(code, "big")] = text

    _, warnings = scan_fonts(document, occurrence=occurrence, order=order)
    for item in sources.values():
        item["pages"] = sorted(item["pages"])
    targets = {}
    local_warnings = set()
    for candidate in local_fonts(local_warnings, sources=True):
        info, path, index = candidate
        if not info["postscript"] or not info["truetype"]:
            continue
        key = sha256(str((str(path), index, info["postscript"])).encode()).hexdigest()
        targets[key] = candidate
    incomplete = bool(warnings - {"unreadable_or_unsupported_font"})
    if not source and not target:
        labels = [dict(key=k, name=f"{m['family']} · {m['face']} ({m['postscript']})",
                       file=path.name) for k, (m, path, _) in targets.items()]
        return dict(sources=sorted(sources.values(), key=lambda item: item["name"].casefold()),
                    targets=sorted(labels, key=lambda item: item["name"].casefold()),
                    incomplete=incomplete, partial=bool(local_warnings))
    if source and priority and not target:
        require(source in sources, "stale_selection")
        try:
            measurements = source_metrics(samples)
        except Exception:
            measurements = []
        return dict(targets=ranked_faces(targets, measurements, priority), original=original_sample(samples),
                    measured=bool(measurements), partial=bool(local_warnings))
    require(source in sources and target in targets, "stale_selection")
    tt, info, identity = physical(targets[target])
    cmap = tt.getBestCmap() or {}

    def glyph_id(value):
        # One encoded PDF character needs one actual glyph, even for ligatures.
        slots = [ord(value)] if len(value) == 1 else {"fi": [0xfb01], "fl": [0xfb02]}.get(value, [])
        return next((tt.getGlyphID(cmap[slot]) for slot in slots
                     if slot in cmap and 0 < tt.getGlyphID(cmap[slot]) < info["glyphs"]), 0)

    missing = sorted(x for x in chars if not glyph_id(x))
    if write_data is not None:
        metrics = {}
        try:
            distance(tt, source_metrics(samples), priority, metrics)
        except Exception:
            pass
        write_data.update(height_ratio=metrics.get("heightRatio", 0), locations=locations, gids={x: glyph_id(x) for x in chars},
                          identity=identity, path=targets[target][1])
    reasons = restrictions(info["version"], info["flags"], subset=False, editable=True)
    mismatch = False
    if priority == "exact":
        try:
            mismatch = unknown or not distance(tt, source_metrics(samples), priority)[3]
        except Exception:
            mismatch = True
    return dict(selected=sources[source], required=len(chars), missing=missing, unknown=unknown,
                height_mismatch=mismatch,
                incomplete=incomplete, reasons=reasons, digest=identity["sha256"],
                ready=bool(chars) and not (missing or unknown or incomplete or reasons or mismatch))


def swap_plan(document, digest, request, *, write_data=None):
    source, target, order = (request.get(k) for k in ("swap_source", "swap_target", "swap_order"))
    require(isinstance(source, str) and 0 < len(source) <= 255 and
            isinstance(target, str) and len(target) == 64, "selection")
    priority = request.get("swap_priority", "")
    result = replacement_check(document, source, target, order, write_data=write_data, priority=priority)
    result["priority"] = priority
    result["target"] = target
    result["order"] = order
    return bind_plan(result, digest)


def font_category(tt):
    if getattr(tt.get("post"),"isFixedPitch",False):
        return 5
    os2 = tt.get("OS/2")
    family = (getattr(os2,"sFamilyClass",0) >> 8) & 255
    panose = getattr(os2,"panose",None)
    kind = getattr(panose,"bFamilyType",0)
    serif = getattr(panose,"bSerifStyle",0)
    if kind in (3,4,5):
        return {3:4,4:3,5:6}[kind]
    if family in (8,9,10,12):
        return {8:2,9:3,10:4,12:6}[family]
    if family in (1,2,3,4,5,7) or 2<=serif<=10:
        return 1
    return 2 if 11<=serif<=15 else 7


def original_sample(samples):
    from base64 import b64encode
    from embedded_fonts import embedded_truetype
    from fontTools.fontBuilder import FontBuilder
    for font, counts in samples.values():
        try:
            if code_size(font)==2:
                alias, family, data = embedded_truetype(font, unicode_codes(font), screen=True)
                return dict(alias=alias,preview=b64encode(data).decode())
            data = font.FontDescriptor.FontFile2.read_bytes()
            tt, info, _ = load_face(data)
            if restrictions(info["version"],info["flags"],subset=False,editable=True):
                continue
            alias="PB-"+sha256(data).hexdigest()[:28]
            FontBuilder(font=tt).setupNameTable(dict(familyName=alias,styleName="Regular",
                    uniqueFontIdentifier=alias,fullName=alias,psName=alias,version="Version 1.0"))
            output=BytesIO()
            tt.save(output)
            if output.tell()<=8<<20:
                return dict(alias=alias,preview=b64encode(output.getvalue()).decode())
        except Exception:
            continue
