"""Compare the four output protocols on one mixed-colour, two-page PDF.

Run with --c5 ../<Codex worktree> before integration. Use the actual cached
FOGRA51 profile (or the application's normal verified profile download).
The Win32 tests cover panel choices and the nontrivial 4-up preview plan.
"""
import argparse
from hashlib import sha256
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

import pikepdf as p
from PIL import Image

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "testdata" / "print_pdf_v1"))
from check_plates import render, run_gs


def call(root, request, progress=False):
    args = [sys.executable, "-B", str(root / "engine.py")]
    if progress:
        args.append("--export-progress")
    process = subprocess.run(args, cwd=root, input=json.dumps(request).encode(),
                             capture_output=True, check=True, timeout=120)
    result = json.loads(process.stdout)
    if result["status"] != "ok":
        raise RuntimeError(result["message"])
    if progress:
        stages = [json.loads(line.split(b" ", 1)[1])["stage"] for line in process.stderr.splitlines()
                  if line.startswith(b"export-progress ")]
        assert stages[0] == "prepare" and stages[-1] == "save"
        assert ("verify" in stages) == (request["print_plan"]["conversion"]["mode"] in ("gray", "k_cmyk"))
    return result.get("view")


def plan(digest, conversion):
    # Letter at 100% makes the four sets of rendered plates directly comparable.
    box = [0, 0, 612, 792]
    slot = dict(rotation=0, crop=box, bounds_pt=box, destination_pt=box, clip_pt=box,
                scale=1, matrix=[1, 0, 0, 1, 0, 0])
    return dict(version=1, source_sha256=digest, paper_pt=box[2:], grid=[1, 1],
                forms=True, notes=False, conversion=conversion,
                sheets=[[dict(slot, page=i)] for i in (1, 2)])


def inspect(path, gs, mode):
    with p.open(path, attempt_recovery=False) as doc:
        assert len(doc.pages) == 2 and not doc.check_pdf_syntax()
        assert all(list(pg.mediabox) == [0, 0, 612, 792] and not pg.obj.get("/Rotate", 0) for pg in doc.pages)
        assert not any(isinstance(o, p.Stream) and o.get("/Subtype") == p.Name.Image for o in doc.objects)
        profiles = []
        for intent in doc.Root.get("/OutputIntents", ()):
            stream = intent.DestOutputProfile
            data = stream.read_bytes()
            # LCMS records creation time in its generated Gamma 2.2 header.
            if stream.N == 1:
                data = data[:24] + data[36:]
            profiles.append((stream.N, sha256(data).hexdigest()))
        assert [n for n, _ in profiles] == {"gray": [1], "k_cmyk": [4]}.get(mode, [])
        if mode == "k_cmyk":
            catalog = json.loads((ROOT / "profiles.json").read_text(encoding="utf-8"))
            assert profiles[0][1] == next(item["sha256"] for item in catalog if item["key"] == "fogra51")
    pages = []
    with tempfile.TemporaryDirectory() as tmp:
        folder = Path(tmp)
        (folder / "input.pdf").write_bytes(path.read_bytes())
        groups = render(gs, folder, run_gs, "input.pdf", [1, 2], 150, [], "plates")
        for group in groups:
            samples = {}
            for name, file in group.items():
                if name is None:
                    continue
                with Image.open(file) as plane:
                    assert plane.mode == "L"
                    if plane.getextrema()[0] < 255:
                        samples[name] = sha256(plane.tobytes()).hexdigest()
                    if mode == "rich_black":
                        # Inside the originally rich-black swatch.
                        assert plane.getpixel((100, 1540)) == (0 if name == "Black" else 255)
            if mode in ("gray", "k_cmyk"):
                assert set(samples) == {"Black"}
            else:
                assert "Black" in samples and "Magenta" in samples
            pages.append(samples)
    assert len(pages) == 2 and pages[0] != pages[1]
    return profiles, pages


def check(c5, gs, folder):
    src = folder / "mixed.pdf"
    with p.Pdf.new() as pdf:
        for x in (100, 260):
            page = pdf.add_blank_page(page_size=(612, 792))
            marks = (f"0.4 0.3 0.2 1 k 20 20 60 60 re f 1 0 0 rg {x} 155 115 95 re f "
                     "0.5 g 210 345 45 45 re f 0.9 0.4 0 0 k 300 500 60 60 re f")
            page.obj.Contents = pdf.make_stream(marks.encode())
        pdf.save(src)
    original = src.read_bytes()
    for mode in ("unchanged", "rich_black", "gray", "k_cmyk"):
        conversion = dict(mode=mode, allow_raster=False)
        if mode in ("gray", "k_cmyk"):
            conversion.update(gray_profile="gamma22", proof_dpi=150)
        if mode == "k_cmyk":
            conversion["k_profile"] = "fogra51"
        results = {}
        for route in ("separations", "export", "save_as", "print"):
            if mode == "unchanged" and route == "separations":
                continue  # Separations offers only the three conversions.
            out = folder / f"{mode}-{route}.pdf"
            paths = dict(input=str(src), output=str(out), replace_document=str(src))
            if route == "save_as" and mode == "unchanged":
                call(ROOT, dict(action="save_document", input=str(src), output=str(out)))
                assert out.read_bytes() == original
            else:
                engine = c5 if route == "print" else ROOT
                probe = dict(action="export_target_probe", **paths)
                if route == "save_as":
                    probe["save_as_copy"] = True
                approval = call(engine, probe)
                if route == "save_as":
                    assert approval.pop("save_as_check") == "ok"
                req = dict(paths, **approval, ghostscript=gs)
                if route == "print":
                    req.update(action="print_pdf", print_plan=plan(sha256(original).hexdigest(), conversion))
                elif mode == "unchanged":
                    req.update(action="transform", preset="export", include_notes=False)
                else:
                    req.update(action="transform", color_mode=mode, gray=mode == "gray",
                               open_result=route == "separations", save_as_copy=route == "save_as",
                               export={"proof_dpi": 150, "repair_dpi": 600})
                    req.update({k: conversion[k] for k in ("gray_profile", "k_profile") if k in conversion})
                call(engine, req, route == "print")
            assert src.read_bytes() == original
            results[route] = inspect(out, gs, mode)
            assert results[route] == next(iter(results.values())), (mode, route, results)
        if mode == "unchanged":
            assert results["print"] == inspect(src, gs, mode)
        print(mode, "identical ICC and plates at 150 dpi:", ", ".join(results), flush=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--c5", type=Path, default=ROOT)
    parser.add_argument("--gs", type=Path, default=os.environ.get("BLACKSMITH_TEST_GS"), required="BLACKSMITH_TEST_GS" not in os.environ)
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as tmp:
        check(args.c5.resolve(), str(args.gs.resolve()), Path(tmp))
