"""Decode the v1 print preview contract. No public file operations here."""

import json
import math
from pathlib import Path

from export_settings import export_settings
from proof import ProofError, page_box


VERSION = 1
MAX_CELLS = 20_000
MAX_COORD = 100_000_000
PLAN_KEYS = {"version", "source_sha256", "paper_pt", "grid", "sheets", "forms", "notes", "conversion"}
CELL_KEYS = {"page", "rotation", "crop", "bounds_pt", "destination_pt", "clip_pt", "scale", "matrix"}
GEOMETRY = "Geometrie tiskového plánu neodpovídá dokumentu nebo rozložení listu."
COLORS = "Volby převodu tiskového plánu nejsou platné."


def check(ok, message=GEOMETRY):
    if not ok:
        raise ProofError(message)


def validate_request(request):
    """Only print_plan defines the effective page content and colour options."""
    paths = ("input", "output", "replace_document", "ghostscript", "cancel_file")
    allowed = {*paths, "action", "print_plan", "pdf_password", "overwrite", "export_sources", "export_target"}
    check(set(request) <= allowed and "input" in request and "output" in request
          and all(isinstance(request[k], str) and request[k] and "\0" not in request[k]
                  for k in paths if k in request)
          and Path(request["output"]).suffix.lower() == ".pdf"
          and isinstance(request.get("pdf_password", ""), str)
          and type(request.get("overwrite", False)) is bool,
          "Neplatný požadavek tisku do PDF.")
    plan = request.get("print_plan")
    check(isinstance(plan, dict) and type(plan.get("version")) is int and plan["version"] == VERSION,
          "Chybí tiskový plán nebo jeho verze není podporována.")
    check(set(plan) == PLAN_KEYS and type(plan["forms"]) is bool and type(plan["notes"]) is bool,
          "Tiskový plán není platný.")


def profile_entry(key):
    catalog = json.loads(Path(__file__).with_name("profiles.json").read_text(encoding="utf-8"))
    return next((entry for entry in catalog if key == entry["key"]), None)


def conversion_options(raw):
    """Accept only the active fields emitted by printPDFColorsContext."""
    check(isinstance(raw, dict) and type(raw.get("allow_raster")) is bool, COLORS)
    mode = raw.get("mode")
    check(mode in ("unchanged", "rich_black", "gray", "k_cmyk"), COLORS)
    keys = {"mode", "allow_raster"}
    if mode in ("gray", "k_cmyk"):
        keys.update(("gray_profile", "proof_dpi"))
        check(raw.get("gray_profile") in ("automatic", "gamma18", "gamma22", "custom"), COLORS)
        if raw["gray_profile"] == "custom":
            keys.update(("gray_custom_icc", "icc_sha256"))
            path = raw.get("gray_custom_icc")
            check(isinstance(path, str) and "\0" not in path and Path(path).suffix.lower() in (".icc", ".icm")
                  and isinstance(raw.get("icc_sha256"), str) and len(raw["icc_sha256"]) == 64, COLORS)
    if mode == "k_cmyk":
        keys.add("k_profile")
        check(profile_entry(raw.get("k_profile")) is not None, COLORS)
    if raw["allow_raster"]:
        check(mode == "gray", COLORS)
        keys.add("repair_dpi")
    check(set(raw) == keys, COLORS)
    options = {k: raw[k] for k in ("allow_raster", "gray_profile", "gray_custom_icc", "k_profile") if k in raw}
    try:
        # Inactive rates are omitted by the UI. Keep the engine defaults.
        options["export"] = export_settings({k: raw[k] for k in ("proof_dpi", "repair_dpi") if k in raw})
    except ValueError as exc:
        raise ProofError(COLORS) from exc
    return dict(options, color_mode=mode)


def number(n):
    return type(n) in (float, int) and -MAX_COORD <= n <= MAX_COORD and math.isfinite(n)


def vector(raw, length):
    check(isinstance(raw, list) and len(raw) == length and all(map(number, raw)))
    return tuple(raw)


def rect(raw):
    left, bottom, right, top = vector(raw, 4)
    check(right > left and top > bottom)
    return left, bottom, right, top


def matches(actual, expected):
    return all(math.isclose(a, b, rel_tol=1e-12, abs_tol=1e-7)
               for a, b in zip(actual, expected, strict=True))


def check_grid(plan):
    """Infer uniform spacing from occupied cells, including a partial first sheet."""
    w, h = vector(plan["paper_pt"], 2)
    check(3 <= min(w, h) and max(w, h) <= 14400)
    cols, rows = vector(plan["grid"], 2)
    check(type(cols) is int and type(rows) is int)
    portrait = (rows, cols) if w > h else (cols, rows)
    check(portrait in ((1, 1), (1, 2), (2, 2), (2, 3), (3, 3), (4, 4)))
    sheets = plan["sheets"]
    capacity = cols * rows
    check(isinstance(sheets, list) and 1 <= len(sheets) <= MAX_CELLS)
    check(all(isinstance(side, list) and 1 <= len(side) <= capacity
              and (i == len(sheets) - 1 or len(side) == capacity)
              for i, side in enumerate(sheets)))
    check(sum(map(len, sheets)) <= MAX_CELLS)
    first = sheets[0]
    check(all(isinstance(cell, dict) and set(cell) == CELL_KEYS for cell in first))
    x, bottom, right, y = rect(first[0]["bounds_pt"])
    width, height = right - x, y - bottom
    dx = rect(first[1]["bounds_pt"])[0] - x if cols > 1 and len(first) > 1 else width
    dy = y - rect(first[cols]["bounds_pt"])[3] if len(first) > cols else height
    check(x >= 0 and y <= h and dx >= width - 1e-8 and dy >= height - 1e-8
          and right + (cols - 1) * dx <= w + 1e-8 and bottom - (rows - 1) * dy >= -1e-8)
    return [(x + i % cols * dx, bottom - i // cols * dy, right + i % cols * dx, y - i // cols * dy)
            for i in range(capacity)]


def check_placement(page, cell, bounds):
    check(matches(rect(cell["bounds_pt"]), bounds))
    angle, scale = cell["rotation"], cell["scale"]
    check(type(angle) is int and angle in (0, 90, 180, 270) and number(scale) and scale > 0)
    unit = page.obj.get("/UserUnit", 1)
    intrinsic = page.obj.get("/Rotate", 0)
    check(not isinstance(unit, bool) and 0 < float(unit) <= 75000
          and not isinstance(intrinsic, bool) and float(intrinsic) % 90 == 0)
    # See proof.describe_page_geometry. The draft turn is already part of angle.
    crop = page_box(page, "cropbox")
    check(matches(rect(cell["crop"]), crop))
    x0, y0, x_end, y_end = crop
    width, height = (x_end - x0) * float(unit), (y_end - y0) * float(unit)
    check(min(width, height) >= 1)
    if angle % 180:
        width, height = height, width
    left, bottom, right, top = bounds
    bw, bh = right - left, top - bottom
    dx, dy = (bw - width * scale) / 2, (bh - height * scale) / 2
    destination = rect(cell["destination_pt"])
    check(matches(destination, (left + dx, bottom + dy, right - dx, top - dy)))
    x, y, x1, y1 = destination
    check(matches(rect(cell["clip_pt"]), (max(left, x), max(bottom, y), min(right, x1), min(top, y1))))

    s = scale * float(unit)
    expected = {
        0: (s, 0, 0, s, x - s*x0, y - s*y0),
        90: (0, -s, s, 0, x - s*y0, y + s*x_end),
        180: (-s, 0, 0, -s, x + s*x_end, y + s*y_end),
        270: (0, s, -s, 0, x + s*y_end, y - s*x0),
    }[angle]
    matrix = vector(cell["matrix"], 6)
    check(matches(matrix, expected)
          and all(math.isclose(a, b, rel_tol=1e-10) for a, b in zip(matrix[:4], expected[:4])))
    # A tiny coefficient error can be large on a distant CropBox.
    a, b, c, d, e, f = matrix
    raw = [(x0, y0), (x_end, y0), (x_end, y_end), (x0, y_end)]
    corners = [(a*u + c*v + e, b*u + d*v + f) for u, v in raw]
    target = [(x, y), (x1, y), (x1, y1), (x, y1)]
    check(all(matches(point, target[(i - angle // 90) % 4]) for i, point in enumerate(corners)))
    return math.isclose(scale, min(bw / width, bh / height), rel_tol=1e-10)


def validate_sheets(pdf, plan):
    grid = check_grid(plan)
    if "proof_dpi" in plan["conversion"]:
        width, height = plan["paper_pt"]
        dpi = plan["conversion"]["proof_dpi"]
        check(width * height * (dpi / 72) ** 2 <= 80_000_000,
              "Pro tento formát zvolte nižší rozlišení kontroly separací.")
    seen = set()
    fits, scales = True, set()
    for side in plan["sheets"]:
        for slot, cell in enumerate(side):
            check(isinstance(cell, dict) and set(cell) == CELL_KEYS)
            page = cell["page"]
            # The working order can differ from the original page numbers.
            check(type(page) is int and 1 <= page <= len(pdf.pages) and page not in seen,
                  "Neplatná nebo opakovaná zdrojová strana v tiskovém plánu.")
            seen.add(page)
            fits &= check_placement(pdf.pages[page - 1], cell, grid[slot])
            scales.add(cell["scale"])
    check(fits or (len(grid) == 1 and len(scales) == 1 and 0.01 <= next(iter(scales)) <= 10))
