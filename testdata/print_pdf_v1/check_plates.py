"""Check rendered separations of the two-sheet C5 gray reference at 150 dpi."""
import argparse
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

import pikepdf
from PIL import Image

sys.path.insert(0, str(Path(__file__).resolve().parents[2]))
from proof import render


def run_gs(exe, folder, args):
    return subprocess.run(
        [exe, "-dSAFER", "-dBATCH", "-dNOPAUSE", *args],
        cwd=folder, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
        text=True, errors="replace", timeout=90, check=True,
    ).stdout


def check_plates(data, exe=None):
    exe = exe or shutil.which("gs") or shutil.which("gswin64c")
    if not exe:
        raise RuntimeError("Ghostscript not found")
    with tempfile.TemporaryDirectory() as tmp:
        folder = Path(tmp)
        source = folder / "input.pdf"
        source.write_bytes(data)
        with pikepdf.open(source) as pdf:
            if len(pdf.pages) != 2:
                raise ValueError("expected two sheets")
        groups = render(exe, folder, run_gs, source.name, [1, 2], 150, [], "plates")
        issues = []
        for number, group in enumerate(groups, 1):
            for name, path in group.items():
                if name is None:  # composite TIFF
                    continue
                with Image.open(path) as plate:
                    if plate.mode != "L":
                        raise ValueError(f"sheet {number}: invalid plate {name}")
                    painted = plate.getextrema()[0] < 255
                if name == "Black" and not painted:
                    issues.append(f"sheet {number}: empty Black")
                elif name != "Black" and painted:
                    issues.append(f"sheet {number}: unexpected {name}")
        if issues:
            raise ValueError(", ".join(issues))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("pdf", type=Path)
    parser.add_argument("--gs", help="absolute path to Ghostscript console executable")
    args = parser.parse_args()
    check_plates(args.pdf.read_bytes(), args.gs)
    print("OK: Black only on both sheets at 150 dpi")
