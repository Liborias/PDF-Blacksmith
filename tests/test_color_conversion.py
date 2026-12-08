"""Regression checks for ICC Gray and K-only PDF transformations.

Run from repository root: python -m unittest discover -s tests -p 'test_color_conversion.py'
"""
import unittest
from io import BytesIO

import pikepdf
from PIL import ImageCms

from color_conversion import (
    ColorConversionError, convert_rich_black, gray_gamma_icc,
    gray_to_explicit_k, preserve_solid_black_for_gray, resolve_gray_icc,
    normalize_gray_transparency_groups,
)


def document(content):
    pdf = pikepdf.Pdf.new()
    page = pdf.add_blank_page(page_size=(120, 120))
    page.obj.Contents = pdf.make_stream(content)
    return pdf


def operations(pdf):
    return [(list(args), str(operator)) for args, operator
            in pikepdf.parse_content_stream(pdf.pages[0].obj)]


class ColorConversionTests(unittest.TestCase):
    def test_gamma_profiles_are_real_gray_icc(self):
        for gamma in (1.8, 2.2):
            data = gray_gamma_icc(gamma)
            self.assertEqual(int.from_bytes(data[:4], "big"), len(data))
            self.assertEqual(data[16:20], b"GRAY")
            profile = ImageCms.ImageCmsProfile(BytesIO(data))
            self.assertIn("Gray", ImageCms.getProfileName(profile))
        self.assertNotEqual(gray_gamma_icc(1.8), gray_gamma_icc(2.2))

    def test_custom_gray_profile_validation(self):
        self.assertRaises(ColorConversionError, resolve_gray_icc, "other")
        self.assertEqual(resolve_gray_icc("automatic"), (None, "Automaticky"))

    def test_rich_black_preserves_colored_objects(self):
        with document(b"0.4 0.3 0.2 1 k  0.4 0.3 0.2 0.5 K  0.2 0.7 0.3 0 k") as pdf:
            count = convert_rich_black(pdf)
            ops = operations(pdf)
            self.assertEqual(count, 1)
            self.assertEqual(ops[0], ([0, 0, 0, 1], "k"))
            self.assertEqual(tuple(float(x) for x in ops[1][0]), (0.4, 0.3, 0.2, 0.5))
            self.assertEqual(tuple(float(x) for x in ops[2][0]), (0.2, 0.7, 0.3, 0.0))

    def test_preserve_source_k100(self):
        with document(b"0.2 0.3 0.1 1 k  0 0 0 0.5 K") as pdf:
            self.assertEqual(preserve_solid_black_for_gray(pdf), 1)
            self.assertEqual(operations(pdf)[0], ([0], "g"))
            self.assertEqual(operations(pdf)[1][1], "K")

    def test_gray_vectors_to_explicit_k(self):
        with document(b"0 g 0.5 G") as pdf:
            vectors, images = gray_to_explicit_k(pdf)
            self.assertEqual((vectors, images), (2, 0))
            ops = operations(pdf)
            self.assertEqual(ops[0], ([0, 0, 0, 1], "k"))  # explicit initial fill
            self.assertEqual(ops[1], ([0, 0, 0, 1], "K"))  # explicit initial stroke
            self.assertEqual(ops[-2], ([0, 0, 0, 1], "k"))
            self.assertEqual(ops[-1], ([0, 0, 0, 0.5], "K"))

    def test_gray_transparency_shared_group_and_soft_mask(self):
        with document(b"0.5 g 0 0 50 50 re f") as pdf:
            group = pdf.make_indirect(pikepdf.Dictionary(
                S=pikepdf.Name.Transparency, CS=pikepdf.Name.DeviceRGB, I=True))
            page = pdf.pages[0].obj
            page.Group = group
            second = pdf.add_blank_page(page_size=(120, 120)).obj
            second.Group = group
            mask = pdf.make_stream(b"0.5 g 0 0 50 50 re f",
                Type=pikepdf.Name.XObject, Subtype=pikepdf.Name.Form,
                BBox=pikepdf.Array([0, 0, 50, 50]), Group=group)
            page.Resources = pikepdf.Dictionary(
                XObject=pikepdf.Dictionary(MaskForm=mask),
                ExtGState=pikepdf.Dictionary(GS=pikepdf.Dictionary(
                    SMask=pikepdf.Dictionary(S=pikepdf.Name.Luminosity, G=mask))))
            self.assertEqual(normalize_gray_transparency_groups(pdf), 2)
            self.assertEqual(page.Group.CS, pikepdf.Name.DeviceGray)
            self.assertEqual(second.Group.CS, pikepdf.Name.DeviceGray)
            self.assertEqual(mask.Group.CS, pikepdf.Name.DeviceRGB)
            self.assertEqual(group.CS, pikepdf.Name.DeviceRGB)
            self.assertEqual(normalize_gray_transparency_groups(pdf), 0)

    def test_catalogue_like_serialized_shared_page_groups(self):
        # Synthetic 16-page reproduction: no catalogue content or metadata.
        buffer = BytesIO()
        with pikepdf.Pdf.new() as pdf:
            group = pdf.make_indirect(pikepdf.Dictionary(
                S=pikepdf.Name.Transparency, CS=pikepdf.Name.DeviceRGB))
            for index in range(16):
                page = pdf.add_blank_page(page_size=(120, 120)).obj
                page.Contents = pdf.make_stream(b"0.5 g 10 10 80 80 re f")
                if index in (0, 1, 15):
                    page.Group = group
            pdf.save(buffer)
        buffer.seek(0)
        output = BytesIO()
        with pikepdf.Pdf.open(buffer) as pdf:
            before = [page.obj.Contents.read_bytes() for page in pdf.pages]
            self.assertEqual(normalize_gray_transparency_groups(pdf), 3)
            self.assertEqual(normalize_gray_transparency_groups(pdf), 0)
            pdf.save(output)
        output.seek(0)
        with pikepdf.Pdf.open(output) as pdf:
            self.assertEqual(len(pdf.pages), 16)
            for index, page in enumerate(pdf.pages):
                self.assertEqual(page.obj.Contents.read_bytes(), before[index])
                if index in (0, 1, 15):
                    self.assertEqual(page.obj.Group.CS, pikepdf.Name.DeviceGray)
                else:
                    self.assertNotIn("/Group", page.obj)

    def test_non_gray_paint_is_refused(self):
        with document(b"0.5 0 0 rg") as pdf:
            self.assertRaises(ColorConversionError, gray_to_explicit_k, pdf)


if __name__ == "__main__":
    unittest.main()
