"""Generate controlled DeviceGray, CMYK and Separation marks for Ghostscript."""
from io import BytesIO
import unittest

import pikepdf
from pikepdf import Array, Dictionary, Name

from check_plates import check_plates


def sample(missing=0, extra="", count=2):
    out = BytesIO()
    with pikepdf.new() as pdf:
        for i in range(1, count + 1):
            page = pdf.add_blank_page(page_size=(420*72/25.4, 297*72/25.4))
            ops = [] if i == missing else ["0 g 80 80 40 40 re f"]
            if i == 2 and extra:
                if extra == "spot":
                    # K-only alternate keeps this a test of the named plate.
                    tint = Dictionary(FunctionType=2, Domain=[0, 1], N=1,
                                      C0=[0, 0, 0, 0], C1=[0, 0, 0, 1])
                    space = Array([Name.Separation, Name("/PANTONE 185 C"),
                                   Name.DeviceCMYK, tint])
                    page.Resources = Dictionary(ColorSpace=Dictionary(Ink=space))
                    color = "/Ink cs 1 scn"
                else:
                    color = extra + " k"
                ops.append(color + " 200 200 20 20 re f")
            page.Contents = pdf.make_stream("\n".join(ops).encode("ascii"))
        pdf.save(out)
    return out.getvalue()


class PlateTests(unittest.TestCase):
    def test_gray(self):
        check_plates(sample())

    def test_missing_black(self):
        for i in (1, 2):
            with self.subTest(sheet=i), self.assertRaisesRegex(ValueError, f"sheet {i}: empty Black"):
                check_plates(sample(missing=i))

    def test_contamination(self):
        for ink, name in [("1 0 0 0", "Cyan"), ("0 1 0 0", "Magenta"),
                          ("0 0 1 0", "Yellow"), ("spot", "PANTONE 185 C")]:
            with self.subTest(ink=name), self.assertRaisesRegex(ValueError, "sheet 2: unexpected " + name):
                check_plates(sample(extra=ink))

    def test_count(self):
        with self.assertRaisesRegex(ValueError, "two sheets"):
            check_plates(sample(count=3))


if __name__ == "__main__":
    unittest.main()
