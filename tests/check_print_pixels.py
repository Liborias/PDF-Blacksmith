"""Run from repo root: python tests/check_print_pixels.py [ghostscript]."""
from base64 import b64decode
import hashlib
from io import BytesIO
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory


def fixture(path):
    # Deliberately explicit /AP streams, inherited /FT, separate pages,
    # and a visible-on-screen-only annotation. No real signature or data.
    objects = []

    def obj(value):
        objects.append(value.encode("ascii") if isinstance(value, str) else value)
        return len(objects)

    def stream(data, attrs=""):
        return obj(f"<< /Length {len(data)} {attrs} >>\nstream\n{data}\nendstream")

    def appearance(color):
        return stream(f"{color} rg 0 0 40 40 re f", "/Type /XObject /Subtype /Form /BBox [0 0 40 40] /Resources << >>")

    obj("<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R 7 0 R] /NeedAppearances false >> >>")
    obj("<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>")
    obj("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 240 160] /Resources << >> /Contents 12 0 R /Annots [6 0 R 7 0 R 8 0 R 9 0 R 10 0 R] >>")
    obj("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 240 160] /Resources << >> /Contents 12 0 R /Annots [11 0 R] >>")
    obj("<< /FT /Tx /T (sample) /V (value) /Kids [6 0 R] >>")
    obj("<< /Type /Annot /Subtype /Widget /Parent 5 0 R /P 3 0 R /Rect [20 100 60 140] /F 4 /AP << /N 13 0 R >> >>")
    obj("<< /Type /Annot /Subtype /Widget /FT /Sig /T (sig) /P 3 0 R /Rect [140 100 180 140] /F 4 /AP << /N 15 0 R >> >>")
    obj("<< /Type /Annot /Subtype /Square /Rect [80 100 120 140] /F 4 /AP << /N 14 0 R >> >>")
    obj("<< /Type /Annot /Subtype /Square /Rect [20 20 60 60] /F 0 /AP << /N 16 0 R >> >>")
    obj("<< /Type /Annot /Subtype /Link /Rect [80 20 120 60] /F 4 /Border [0 0 0] /Dest [4 0 R /Fit] >>")
    obj("<< /Type /Annot /Subtype /Square /Rect [80 100 120 140] /F 4 /AP << /N 14 0 R >> >>")
    stream("")
    appearance("1 0 0")
    appearance("0 1 0")
    appearance("0 0 1")
    appearance("1 0 1")
    data = bytearray(b"%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
    offsets = [0]
    for i, body in enumerate(objects, 1):
        offsets.append(len(data))
        data.extend(f"{i} 0 obj\n".encode("ascii") + body + b"\nendobj\n")
    xref = len(data)
    data.extend(f"xref\n0 {len(offsets)}\n0000000000 65535 f \n".encode("ascii"))
    for offset in offsets[1:]:
        data.extend(f"{offset:010} 00000 n \n".encode("ascii"))
    data.extend(f"trailer\n<< /Size {len(offsets)} /Root 1 0 R >>\nstartxref\n{xref}\n%%EOF\n".encode("ascii"))
    path.write_bytes(data)


def sample(image, x, y):
    return image.convert("RGB").getpixel((int(x * image.width / 240), int((160-y) * image.height / 160)))


def is_color(rgb, color):
    return all(v > 200 if expected else v < 80 for v, expected in zip(rgb, color))


def check_pixels(image, forms, notes, *, page=1):
    white = (1, 1, 1)
    expected = [(40, 120, (1, 0, 0) if forms and page == 1 else white),
                (100, 120, (0, 1, 0) if notes else white),
                (160, 120, (0, 0, 1) if page == 1 else white),
                (40, 40, white)]
    for x, y, color in expected:
        rgb = sample(image, x, y)
        assert is_color(rgb, color), (page, forms, notes, (x, y), rgb, color)


def run_test(exe):
    # Use the same backend rendering path as preview/spool, not a mock.
    sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
    import pikepdf
    from PIL import Image
    from proof import screen_page

    def gs(exe, folder, args):
        return subprocess.run([exe, "-dBATCH", "-dNOPAUSE", *args], cwd=folder,
                              check=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                              text=True, timeout=30).stdout

    def stage(pdf, src, dest):
        pdf.save(dest, encryption=False, fix_metadata_version=False)

    with TemporaryDirectory() as temp:
        src = Path(temp) / "fixture.pdf"
        fixture(src)
        encrypted = src.with_name("encrypted.pdf")
        with pikepdf.Pdf.open(src) as pdf:
            pdf.save(encrypted, encryption=pikepdf.Encryption(owner="owner", user="test"))
        for path, password in [(src, ""), (encrypted, "test")]:
            digest = hashlib.sha256(path.read_bytes()).digest()
            for page in (1, 2):
                for forms in (False, True):
                    for notes in (False, True):
                        with pikepdf.Pdf.open(path, password=password) as pdf:
                            result = screen_page(pdf, path, {"page": page, "pixels": 720, "box": "media", "print_content": {"forms": forms, "notes": notes}}, exe, gs, stage, printed=True)
                        with Image.open(BytesIO(b64decode(result["image"]))) as image:
                            check_pixels(image, forms, notes, page=page)
                        assert hashlib.sha256(path.read_bytes()).digest() == digest
            print(f"Pixel checks and original SHA256 passed: {path.name}")


if __name__ == "__main__":
    run_test(sys.argv[1] if len(sys.argv) > 1 else "gs")
