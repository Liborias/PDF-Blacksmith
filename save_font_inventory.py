"""Read-only font inventory for Save As. Never authorize a write here."""
from collections import defaultdict
from io import BytesIO
import os
from pathlib import Path
import re

import pikepdf as pdf
from fontTools.ttLib import TTCollection, TTFont


def restrictions(version, flags, *, subset, editable):
    """Report metadata conflicts for new outline embedding, not legal clearance."""
    if version not in range(6) or type(flags) is not int or not 0 <= flags <= 65535:
        return ["unknown"]
    if version < 2:
        flags &= 15
    rights = flags & 14
    reasons = []
    if flags & ~0x30E or version >= 3 and rights not in (0, 2, 4, 8):
        reasons.append("unknown")
    elif rights == 2:
        reasons.append("restricted")
    elif editable and rights & 4 and not rights & 8:
        reasons.append("preview_print_only")
    if subset and flags & 256:
        reasons.append("no_subsetting")
    if flags & 512:
        reasons.append("bitmap_only")
    return reasons


def metadata(tt):
    names = tt.get("name")
    os2 = tt.get("OS/2")
    return dict(postscript=(names.getDebugName(6) if names else None) or "",
                family=(names.getBestFamilyName() if names else None) or "",
                face=(names.getBestSubFamilyName() if names else None) or "",
                revision=tt["head"].fontRevision if "head" in tt else None,
                version=os2.version if os2 else None, flags=os2.fsType if os2 else None,
                glyphs=tt["maxp"].numGlyphs if "maxp" in tt else 0,
                truetype=all(k in tt for k in ("glyf", "loca", "head", "maxp", "hmtx")))


def local_fonts(warnings, *, sources=False):
    # Enumerate physical faces, including collections. Do not let GDI synthesize a style.
    if os.name != "nt":
        warnings.add("local_scan_unavailable")
        return
    for key, suffix in (("WINDIR", "Fonts"), ("LOCALAPPDATA", "Microsoft/Windows/Fonts")):
        if not os.getenv(key):
            continue
        folder = Path(os.environ[key]) / suffix
        try:
            files = sorted(folder.iterdir()) if folder.is_dir() else []
        except OSError:
            warnings.add("local_scan_incomplete")
            continue
        for path in files:
            ext = path.suffix.lower()
            if ext not in (".ttf", ".otf", ".ttc", ".otc"):
                continue
            try:
                if path.stat().st_size > 64 << 20:
                    warnings.add("local_scan_incomplete")
                    continue
                if ext in (".ttc", ".otc"):
                    with TTCollection(path, lazy=True) as collection:
                        for index, font in enumerate(collection.fonts):
                            yield (metadata(font), path, index) if sources else metadata(font)
                else:
                    with TTFont(path, lazy=True) as font:
                        yield (metadata(font), path, -1) if sources else metadata(font)
            except Exception:
                # A damaged font must not suppress all other candidates.
                warnings.add("local_scan_incomplete")


def describe(font, warnings):
    child = font.get("/DescendantFonts")
    face = child[0] if child else font
    desc = face.get("/FontDescriptor", pdf.Dictionary())
    raw = str(face.get("/BaseFont") or font.get("/BaseFont") or desc.get("/FontName") or "").lstrip("/")
    name = re.sub(r"^[A-Z]{6}\+", "", raw)
    key = next((k for k in ("/FontFile2", "/FontFile3", "/FontFile") if k in desc), None)
    info = None
    if key:
        try:
            data = desc[key].read_bytes()
            if len(data) > 64 << 20:
                raise ValueError("font size")
            with TTFont(BytesIO(data), lazy=True) as tt:
                info = metadata(tt)
        except Exception:
            warnings.add("unreadable_or_unsupported_font")
    return dict(name=name, subtype=str(face.get("/Subtype", "")).lstrip("/"),
                subset_hint=raw != name or "/CharSet" in desc or "/CIDSet" in desc,
                embedded=bool(key), original=info, used=False, pages=set())


def scan_fonts(document, on_show=None, *, occurrence=None, order=None):
    rows, warnings = {}, set()
    budget = 10000

    def scan(stream, inherited, page, active, rendered=True, inside_pattern=False, path=()):
        nonlocal budget
        obj = stream.obj if isinstance(stream, pdf.Page) else stream
        budget -= 1
        if budget < 0 or len(active) >= 48 or obj.objgen in active:
            warnings.add("incomplete_graph")
            return
        resources = obj.get("/Resources", inherited)
        # A writer must not discard glyphs used outside the supported graph.
        if on_show is not None:
            for _, pattern in resources.get("/Pattern", pdf.Dictionary()).items():
                if isinstance(pattern, pdf.Stream) and pattern.get("/PatternType") == 1 and "/Resources" in pattern:
                    scan(pattern, resources, page, active | {obj.objgen})
                elif pattern.get("/PatternType") != 2:
                    warnings.add("unverified_pattern")
            for _, state in resources.get("/ExtGState", pdf.Dictionary()).items():
                if isinstance(state.get("/SMask"), pdf.Dictionary):
                    warnings.add("unverified_soft_mask")
        fonts = resources.get("/Font", pdf.Dictionary())
        entries = {}
        for tag, font in fonts.items():
            ref = font.objgen if font.is_indirect else (obj.objgen, tag)
            if ref not in rows:
                rows[ref] = describe(font, warnings)
            rows[ref]["pages"].add(page)
            entries[tag] = (rows[ref], font)
        current, stack, invoked = None, [], set()
        try:
            for args, op in pdf.parse_content_stream(stream):
                op = str(op)
                if op == "Tf":
                    current = (entries.get(str(args[0])), str(args[0])) if str(args[0]) in entries else None
                elif op == "q":
                    stack.append(current)
                elif op == "Q":
                    current = stack.pop()
                elif op == "Do":
                    invoked.add(str(args[0]))
                    if occurrence is not None:
                        form = resources.get("/XObject", pdf.Dictionary()).get(str(args[0]))
                        if form is None:
                            warnings.add("unresolved_form")
                        elif form.get("/Subtype") == pdf.Name.Form:
                            scan(form, resources, page, active | {obj.objgen}, inside_pattern=inside_pattern,
                                 path=path+(str(args[0]),))
                elif occurrence is not None and op == "gs":
                    state = resources.get("/ExtGState", pdf.Dictionary()).get(str(args[0]))
                    if state is None or "/Font" in state or isinstance(state.get("/SMask"), pdf.Dictionary):
                        warnings.add("unverified_state")
                elif occurrence is not None and op in ("scn", "SCN") and any(isinstance(v, pdf.Name) for v in args):
                    tile = resources.get("/Pattern", pdf.Dictionary()).get(str(args[-1]))
                    if isinstance(tile, pdf.Stream) and tile.get("/PatternType") == 1:
                        scan(tile, resources, page, active | {obj.objgen}, inside_pattern=True)
                    elif tile is None or tile.get("/PatternType") != 2:
                        warnings.add("unverified_pattern")
                elif rendered and op in ("Tj", "TJ", "'", '"'):
                    if inside_pattern:
                        warnings.add("unverified_pattern")
                    elif current is None:
                        warnings.add("unresolved_text")
                    else:
                        (row, font), tag = current
                        row["used"] = True
                        if on_show is not None:
                            on_show(row, font, args[-1])
                        if occurrence is not None:
                            occurrence(row, font, args[-1], page, path, tag)
        except Exception:
            warnings.add("incomplete_content")
        if occurrence is not None:
            return
        for tag, form in resources.get("/XObject", pdf.Dictionary()).items():
            if form.get("/Subtype") == pdf.Name.Form and (tag in invoked or "/Resources" in obj):
                scan(form, resources, page, active | {obj.objgen}, rendered and tag in invoked)

    if on_show is not None and document.Root.get("/AcroForm", pdf.Dictionary()).get("/Fields"):
        warnings.add("dynamic_form_fields")
    pages = document.pages if order is None else (document.pages[i-1] for i in order)
    for number, page in enumerate(pages, 1):
        scan(page, pdf.Dictionary(), number, set())
        if occurrence is not None:
            continue
        for annot in page.obj.get("/Annots", []):
            for mode, value in annot.get("/AP", pdf.Dictionary()).items():
                states = [("", value)] if isinstance(value, pdf.Stream) else value.items()
                for state, appearance in states:
                    selected = not state or state == str(annot.get("/AS", ""))
                    scan(appearance, page.obj.get("/Resources", pdf.Dictionary()), number,
                         set(), on_show is not None or (mode == "/N" and selected))

    return rows, warnings


def inventory(document, *, editable=True, catalog=None):
    rows, warnings = scan_fonts(document)
    by_name = defaultdict(list)
    by_family = defaultdict(list)
    if rows:
        for item in local_fonts(warnings) if catalog is None else catalog:
            if item["postscript"]:
                by_name[item["postscript"]].append(item)
            if item["family"]:
                by_family[item["family"]].append(item)

    def evaluate(source, subset):
        if not source or not source["truetype"] or not source["glyphs"]:
            return dict(status="unavailable", reasons=["missing_or_unsupported"])
        reasons = restrictions(source["version"], source["flags"], subset=subset, editable=editable)
        return dict(status="confirm" if reasons else "candidate", reasons=reasons)

    families = {}
    for row in rows.values():
        row["pages"] = sorted(row["pages"])
        original = row["original"]
        matches = by_name.get(row["name"], [])
        if original:
            ps = re.sub(r"^[A-Z]{6}\+", "", original["postscript"])
            matches = [m for m in matches if (not ps or ps == m["postscript"])
                       and original["revision"] == m["revision"] and original["glyphs"] <= m["glyphs"]]
        local = matches[0] if len(matches) == 1 else None
        family = (local or original or {}).get("family", "")
        if family and family not in families:
            families[family] = [dict(face=m, full=evaluate(m, False)) for m in by_family.get(family, [])]
        # An embedded stream alone cannot prove completeness, even without a prefix.
        row.update(local=local, ambiguous=len(matches) > 1, family=family,
                   preserve=dict(status="unchanged", reasons=[]),
                   subset=evaluate(original or local, True), full=evaluate(local, False))
    return dict(fonts=list(rows.values()), families=families, warnings=sorted(warnings))
