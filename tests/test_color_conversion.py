"""Regression checks for ICC Gray and K-only PDF transformations.

Run from repository root: python -m unittest discover -s tests -p 'test_color_conversion.py'
"""
import unittest
from io import BytesIO
from zlib import compress

import pikepdf
from PIL import ImageCms

from color_conversion import (
    ColorConversionError, convert_rich_black, gray_gamma_icc,
    gray_to_explicit_k, preserve_solid_black_for_gray, resolve_gray_icc, use_k_form_blending,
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

    def test_colored_pattern_with_masked_photo_keeps_alpha_and_valid_k_samples(self):
        name, dictionary = pikepdf.Name, pikepdf.Dictionary
        with document(b"/TileSpace cs /Tile scn 10 10 80 80 re f") as pdf:
            mask = pdf.make_stream(b"\x10\xf0", Type=name.XObject, Subtype=name.Image,
                                   Width=2, Height=1, ColorSpace=name.DeviceGray, BitsPerComponent=8)
            photo = pdf.make_stream(b"\x40\x80", Type=name.XObject, Subtype=name.Image,
                                    Width=2, Height=1, ColorSpace=name.DeviceGray, BitsPerComponent=8,
                                    SMask=mask, Decode=pikepdf.Array([1, 0]))
            tile = pdf.make_stream(b"0.6 g 0 0 4 4 re f q 4 0 0 4 0 0 cm /Photo Do Q",
                                    Type=name.Pattern, PatternType=1, PaintType=1, TilingType=1,
                                    BBox=pikepdf.Array([0, 0, 4, 4]), XStep=4, YStep=4,
                                    Resources=dictionary(XObject=dictionary(Photo=photo, Alpha=mask)))
            pdf.pages[0].Resources = dictionary(Pattern=dictionary(Tile=tile),
                                                 ColorSpace=dictionary(TileSpace=pikepdf.Array([name.Pattern])))
            self.assertEqual(gray_to_explicit_k(pdf), (1, 1))
            out = BytesIO()
            pdf.save(out)
            with pikepdf.Pdf.open(out) as rendered:
                saved_tile = rendered.pages[0].Resources.Pattern.Tile
                saved = saved_tile.Resources.XObject.Photo
                self.assertEqual(saved.ColorSpace, name.DeviceCMYK)
                self.assertEqual(saved.read_bytes(), b"\0\0\0\x40\0\0\0\x80")
                self.assertEqual(saved.SMask.read_bytes(), b"\x10\xf0")
                self.assertEqual(saved.SMask.ColorSpace, name.DeviceGray)
                self.assertEqual(saved.SMask.objgen, saved_tile.Resources.XObject.Alpha.objgen)
                self.assertEqual(rendered.check_pdf_syntax(), [])

    def test_form_blending_keeps_shared_and_mask_uses_of_original_form(self):
        name, dictionary, array = pikepdf.Name, pikepdf.Dictionary, pikepdf.Array
        page_paint = b"q /Holder Do Q q /Mask gs .6 g 0 0 80 80 re f Q"
        form_paint = b".65 g 0 0 75 75 re f"
        with document(page_paint) as pdf:
            form = pdf.make_stream(compress(form_paint), Filter=name.FlateDecode, Type=name.XObject,
                                   Subtype=name.Form, BBox=array([0, 0, 75, 75]), Resources=dictionary(),
                                   Group=dictionary(S=name.Transparency, CS=name.DeviceRGB, I=True, K=True))
            holder = pdf.make_stream(b"/Child Do", Type=name.XObject, Subtype=name.Form,
                                     BBox=array([0, 0, 90, 90]), Matrix=array([1, 0, 0, 1, 5, 6]),
                                     Resources=dictionary(XObject=dictionary(Child=form)))
            mask_state = dictionary(SMask=dictionary(S=name.Luminosity, G=form))
            shared = pdf.make_indirect(dictionary(XObject=dictionary(Holder=holder, MaskSource=form),
                                                   ExtGState=dictionary(Mask=mask_state)))
            pdf.pages[0].Resources = shared
            other = pdf.add_blank_page(page_size=(120, 120))
            other.Resources = shared
            other.Contents = pdf.make_stream(page_paint)
            self.assertEqual(use_k_form_blending(pdf, [1]), [1])
            self.assertEqual(use_k_form_blending(pdf, [1]), [])
            result = BytesIO()
            pdf.save(result)

        with pikepdf.Pdf.open(result) as pdf:
            first, second = pdf.pages
            changed = first.Resources.XObject.Holder
            original = second.Resources.XObject.Holder
            self.assertNotEqual(changed.objgen, original.objgen)
            self.assertEqual(changed.Matrix, original.Matrix)
            self.assertEqual(changed.read_bytes(), original.read_bytes())
            child = changed.Resources.XObject.Child
            unchanged_child = original.Resources.XObject.Child
            self.assertEqual(child.Group.CS, name.DeviceCMYK)
            self.assertEqual(unchanged_child.Group.CS, name.DeviceRGB)
            self.assertTrue(child.Group.I and child.Group.K)
            self.assertEqual(child.read_bytes(), form_paint)
            self.assertEqual(child.read_raw_bytes(), unchanged_child.read_raw_bytes())
            for page in pdf.pages:
                self.assertEqual(page.Contents.read_bytes(), page_paint)
                self.assertEqual(page.Resources.ExtGState.Mask.SMask.G.objgen, unchanged_child.objgen)
                self.assertEqual(page.Resources.XObject.MaskSource.objgen, unchanged_child.objgen)
            self.assertEqual(pdf.check_pdf_syntax(), [])

    def test_non_gray_paint_is_refused(self):
        with document(b"0.5 0 0 rg") as pdf:
            self.assertRaises(ColorConversionError, gray_to_explicit_k, pdf)


if __name__ == "__main__":
    unittest.main()
