"""Visual acceptance check for the five-page C5 fixture only."""
import argparse
import hashlib
import json
from pathlib import Path

import fitz
from PIL import Image, ImageDraw, ImageChops

ROOT = Path(__file__).resolve().parent
W, H = (mm * 72 / 25.4 for mm in (420, 297))
Z = 2


def mask(page, annotations=True):
    pix = page.get_pixmap(matrix=fitz.Matrix(Z, Z), colorspace=fitz.csGRAY,
                          alpha=False, annots=annotations)
    return Image.frombytes("L", (pix.width, pix.height), pix.samples).point(
        lambda value: 255 if value < 235 else 0)


def expected():
    # Build the oracle from the original crops, independent of the slot matrices.
    source = (ROOT / "source.pdf").read_bytes()
    plan = json.loads((ROOT / "request.json").read_text(encoding="utf-8"))
    if hashlib.sha256(source).hexdigest() != plan["source_sha256"]:
        raise ValueError("source digest")
    with fitz.open(stream=source, filetype="pdf") as doc:
        for index, page in enumerate(doc):
            img = mask(page, False)
            if index == 0:
                # Widget appearance in CropBox coordinates, top-left image origin.
                ImageDraw.Draw(img).polygon([(170*Z, 540*Z), (210*Z, 540*Z),
                                             (190*Z, 500*Z)], fill=255)
            if index == 4:
                img = img.transpose(Image.Transpose.ROTATE_270)
            factor = min(W*Z/2/img.width, H*Z/2/img.height)
            yield img.resize((round(img.width*factor), round(img.height*factor)),
                             Image.Resampling.NEAREST)


def check(doc):
    if doc.page_count != 2:
        raise ValueError("sheet count")
    originals = list(expected())
    for i, page in enumerate(doc):
        for rect in (page.mediabox, page.cropbox, page.rect):
            if page.rotation or any(abs(a-b) > .01 for a, b in zip(rect, (0, 0, W, H))):
                raise ValueError(f"sheet {i+1}: A3 geometry")
        img = mask(page)
        for j in range(4):
            n = 4*i+j
            x, y = j % 2, j // 2
            # Assign the shared antialiased pixel to the touching marker.
            seam = int(W) if i == 0 else round(W)
            left, top = x*seam, round(y*H)
            right = img.width if x else seam
            bottom = img.height if y else round(H)
            cell = img.crop((left, top, right, bottom))
            label = f"sheet {i+1}, cell {j+1}"
            if n >= 5:
                if cell.getbbox():
                    raise ValueError(label + ": occupied")
                continue
            ref = originals[n]
            px = round((x+.5)*W-ref.width/2)-left
            py = round((y+.5)*H-ref.height/2)-top
            target = Image.new("L", cell.size)
            target.paste(ref, (px, py))
            # Compare individual shapes so a missing widget cannot be hidden
            # by the much larger total ink area of the cell.
            regions = {"digit": (.35, .35, .65, .65)}
            corner = [(0, 0), (1, 0), (1, 1), (0, 1), (1, 0)][n]
            cx, cy = corner
            regions["marker"] = (.8*cx, .8*cy, .8*cx+.2, .8*cy+.2)
            if n == 0:
                regions["widget"] = (.39, .80, .56, .94)
            for name, box in regions.items():
                area = tuple(round(v*size)+offset for v, size, offset in
                             zip(box, ref.size*2, (px, py)*2))
                area = tuple(v+pad for v, pad in zip(area, (-2, -2, 2, 2)))
                a, b = target.crop(area), cell.crop(area)
                count = a.histogram()[255]
                if not count or ImageChops.difference(a, b).histogram()[255] > count*.16:
                    raise ValueError(label + ": " + name)
                cell.paste(0, area)
            if cell.getbbox():
                raise ValueError(label + ": unexpected ink " + str(cell.getbbox()))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("pdf", type=Path)
    args = parser.parse_args()
    with fitz.open(args.pdf) as output:
        check(output)
    print("OK: 4 + 1")
