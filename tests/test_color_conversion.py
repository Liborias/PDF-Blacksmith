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
    gray_to_explicit_k, preserve_solid_black_for_gray, resolve_gray_icc, use_k_form_blending, use_k_page_blending,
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

    def test_sampled_device_n_vector_tints_keep_fill_and_stroke_state(self):
        from color_conversion import convert_spot_vectors

        body = b"/Inks cs .25 .5 scn /Inks CS .25 .5 SCN q .1 g Q .5 .25 scn 5 5 80 80 re B"
        with document(body) as pdf:
            array, name, dictionary = pikepdf.Array, pikepdf.Name, pikepdf.Dictionary
            tint = pdf.make_stream(b"\x0f\x48", FunctionType=0, BitsPerSample=4,
                                   Size=array([2, 2]), Domain=array([0, 1, 0, 1]),
                                   Encode=array([1, 0, 0, 1]), Decode=array([.2, .8]), Range=array([0, 1]))
            space = array([name.DeviceN, array([name("/SpotA"), name("/SpotB")]), name.DeviceGray, tint])
            pdf.pages[0].Resources = dictionary(ColorSpace=dictionary(Inks=space))
            self.assertTrue(convert_spot_vectors(pdf))
            self.assertEqual([(op, float(args[0])) for args, op in operations(pdf) if op in ("g", "G")],
                             [("g", .36), ("g", .565), ("G", .36), ("G", .565), ("g", .1), ("g", .485)])
            self.assertEqual(operations(pdf)[-2:], [([5, 5, 80, 80], "re"), ([], "B")])
            self.assertFalse(convert_spot_vectors(pdf))

    def test_device_n_image_keeps_color_key_from_packed_raw_samples(self):
        from color_conversion import convert_device_n_images

        with document(b"q 80 0 0 50 10 5 cm /Photo Do Q") as pdf:
            array, name, dictionary = pikepdf.Array, pikepdf.Name, pikepdf.Dictionary
            tint = pdf.make_stream(bytes((0, 255, 0, 255)), FunctionType=0, BitsPerSample=8,
                                   Size=array([2, 2]), Domain=array([0, 1, 0, 1]), Range=array([0, 1]))
            space = array([name.DeviceN, array([name("/SpotA"), name("/SpotB")]), name.DeviceGray, tint])
            photo = pdf.make_stream(bytes((0x07, 0xEF, 0x9E, 0x3F)), Type=name.XObject, Subtype=name.Image,
                                    ColorSpace=space, Width=3, Height=2, BitsPerComponent=2,
                                    Decode=array([1, 0, 0, 1]), Mask=array([3, 3, 2, 2]))
            pdf.pages[0].Resources = dictionary(XObject=dictionary(Photo=photo))
            self.assertTrue(convert_device_n_images(pdf))
            self.assertFalse(convert_device_n_images(pdf))
            self.assertEqual(photo.ColorSpace, name.DeviceGray)
            self.assertEqual(photo.read_bytes(), bytes((255, 170, 0, 85, 0, 255)))
            self.assertTrue(photo.Mask.ImageMask)
            self.assertEqual(photo.Mask.read_bytes(), bytes((0x20, 0x40)))
            mask_id = photo.Mask.objgen
            self.assertEqual(gray_to_explicit_k(pdf), (0, 1))
            self.assertEqual(photo.ColorSpace, name.DeviceCMYK)
            self.assertEqual(photo.Mask.objgen, mask_id)
            self.assertEqual(photo.Mask.read_bytes(), bytes((0x20, 0x40)))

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

    def test_shading_replaces_only_the_painted_resource(self):
        name, dictionary, array = pikepdf.Name, pikepdf.Dictionary, pikepdf.Array
        with document(b"/Fade sh q /Mask gs .6 g 0 0 80 80 re f Q") as pdf:
            shade = pdf.make_indirect(dictionary(ShadingType=2, ColorSpace=name.DeviceGray,
                                                 Coords=array([2, 10, 90, 12]), Extend=array([False, True]),
                                                 BBox=array([0, 0, 110, 110]), Background=array([.3]),
                                                 Function=dictionary(FunctionType=2, Domain=array([0, 1]),
                                                                     C0=array([.2]), C1=array([.8]), N=2)))
            resources = pdf.make_indirect(dictionary(Shading=dictionary(Fade=shade)))
            mask = pdf.make_stream(b"/Fade sh", Type=name.XObject, Subtype=name.Form,
                                   BBox=array([0, 0, 120, 120]), Resources=resources,
                                   Group=dictionary(S=name.Transparency, CS=name.DeviceGray, I=True))
            resources.ExtGState = dictionary(Mask=dictionary(SMask=dictionary(S=name.Luminosity, G=mask)))
            page = pdf.pages[0]
            page.Resources = resources
            self.assertEqual(gray_to_explicit_k(pdf), (2, 0))

            saved = BytesIO()
            pdf.save(saved, min_version="1.4")
        with pikepdf.Pdf.open(saved) as pdf:
            page = pdf.pages[0]
            converted = page.Resources.Shading.Fade
            original = page.Resources.ExtGState.Mask.SMask.G.Resources.Shading.Fade
            self.assertEqual(original.ColorSpace, name.DeviceGray)
            self.assertEqual(original.Function.C0, array([.2]))
            self.assertEqual(converted.ColorSpace, name.DeviceCMYK)
            self.assertEqual(converted.Background, array([0, 0, 0, .7]))
            for geometry in ("/Coords", "/BBox", "/Extend"):
                self.assertEqual(converted[geometry], original[geometry])
            self.assertEqual([list(function.C0) for function in list(converted.Function)[:3]], [[0]] * 3)
            self.assertEqual(converted.Function[3].C0, array([.8]))
            self.assertEqual(converted.Function[3].C1, array([.2]))
            self.assertIn(([name.Fade], "sh"), operations(pdf))
            self.assertEqual(pdf.check_pdf_syntax(), [])

    def test_sampled_stitched_shading_preserves_bounds_and_sample_stream(self):
        name, dictionary, array = pikepdf.Name, pikepdf.Dictionary, pikepdf.Array
        domain = array([0, 1])
        raw_samples = compress(bytes([25, 82, 91, 220]))
        with document(b"/Pattern cs /Fade scn 10 10 80 80 re f") as pdf:
            sampled = pdf.make_stream(raw_samples, Filter=name.FlateDecode, FunctionType=0,
                                      Domain=domain, Range=array([.15, .55]), Decode=array([.27, .66]),
                                      Size=array([4]), BitsPerSample=8)
            exponential = dictionary(FunctionType=2, Domain=domain, N=2)
            stitched = dictionary(FunctionType=3, Domain=domain, Range=array([.05, .91]),
                                  Bounds=array([.35]), Encode=array([0, 1, 1, 0]),
                                  Functions=array([sampled, exponential]))
            shade = dictionary(ShadingType=3, ColorSpace=name.DeviceGray, Function=array([stitched]),
                               Coords=array([40, 35, 0, 45, 50, 38]))
            matrix = array([.5, 0, 0, .5, 16, 20])
            pattern = dictionary(Type=name.Pattern, PatternType=2, Shading=shade, Matrix=matrix)
            page = pdf.pages[0]
            page.Resources = dictionary(Pattern=dictionary(Fade=pattern))
            self.assertEqual(gray_to_explicit_k(pdf), (1, 0))
            saved = page.Resources.Pattern.Fade
            self.assertEqual(saved.Matrix, matrix)
            self.assertEqual(saved.Shading.ColorSpace, name.DeviceCMYK)
            self.assertEqual(saved.Shading.Coords, shade.Coords)
            black = saved.Shading.Function[3]
            self.assertEqual(black.Bounds, stitched.Bounds)
            self.assertEqual(black.Encode, stitched.Encode)
            self.assertEqual(black.Range, array([.09, .95]))
            self.assertEqual(black.Functions[0].read_raw_bytes(), raw_samples)
            self.assertEqual(black.Functions[0].Decode, array([.73, .34]))
            self.assertEqual(black.Functions[0].Range, array([.45, .85]))
            self.assertEqual(black.Functions[1].C0, array([1]))
            self.assertEqual(black.Functions[1].C1, array([0]))

    def test_shading_in_a_form_also_used_as_a_soft_mask_is_rejected(self):
        name, dictionary, array = pikepdf.Name, pikepdf.Dictionary, pikepdf.Array
        with document(b"/Form Do /Mask gs 10 10 35 35 re f") as pdf:
            shade = dictionary(ShadingType=2, ColorSpace=name.DeviceGray, Coords=array([0, 0, 100, 0]),
                               Function=dictionary(FunctionType=2, Domain=array([0, 1]), N=1))
            form = pdf.make_stream(b"/Fade sh", Type=name.XObject, Subtype=name.Form,
                                   BBox=array([0, 0, 120, 120]), Resources=dictionary(Shading=dictionary(Fade=shade)),
                                   Group=dictionary(S=name.Transparency, I=True, CS=name.DeviceGray))
            pdf.pages[0].Resources = dictionary(XObject=dictionary(Form=form),
                                                ExtGState=dictionary(Mask=dictionary(SMask=dictionary(S=name.Luminosity, G=form))))
            with self.assertRaisesRegex(ColorConversionError, "také v masce průhlednosti"):
                gray_to_explicit_k(pdf)
            self.assertEqual(form.Resources.Shading.Fade.ColorSpace, name.DeviceGray)

    def test_explicit_k_keeps_the_binary_image_mask_and_its_polarity(self):
        name, dictionary, array = pikepdf.Name, pikepdf.Dictionary, pikepdf.Array
        raw_mask = compress(b"\x60")
        with document(b"/Photo Do") as pdf:
            mask = pdf.make_stream(raw_mask, Filter=name.FlateDecode, Type=name.XObject, Subtype=name.Image,
                                   Width=4, Height=1, ImageMask=True, Decode=array([1, 0]))
            photo = pdf.make_stream(b"\x20\x5a\xa0\xe0", Type=name.XObject, Subtype=name.Image,
                                    Width=4, Height=1, ColorSpace=name.DeviceGray, BitsPerComponent=8,
                                    Mask=mask, Decode=array([1, 0]))
            pdf.pages[0].Resources = dictionary(XObject=dictionary(Photo=photo, Stencil=mask))
            self.assertEqual(gray_to_explicit_k(pdf), (0, 1))
            saved = BytesIO()
            pdf.save(saved)
        with pikepdf.Pdf.open(saved) as pdf:
            images = pdf.pages[0].Resources.XObject
            self.assertEqual(images.Photo.ColorSpace, name.DeviceCMYK)
            self.assertEqual(images.Photo.read_bytes()[3::4], b"\x20\x5a\xa0\xe0")
            self.assertEqual(images.Photo.Mask.objgen, images.Stencil.objgen)
            self.assertEqual(images.Photo.Mask.Decode, array([1, 0]))
            self.assertEqual(images.Photo.Mask.read_raw_bytes(), raw_mask)
            self.assertEqual(pdf.check_pdf_syntax(), [])

    def test_color_keys_use_the_raw_samples_before_a_flat_decode(self):
        name, dictionary, array = pikepdf.Name, pikepdf.Dictionary, pikepdf.Array
        cases = ((1, b"\x60", [1, 1]), (2, b"\x1b", [1, 2]), (4, b"\x05\xaf", [5, 10]),
                 (8, b"\x00\x55\xaa\xff", [85, 170]))
        for bits, samples, key in cases:
            with self.subTest(bits=bits), document(b"/Photo Do") as pdf:
                photo = pdf.make_stream(samples, Type=name.XObject, Subtype=name.Image,
                                        Width=4, Height=1, ColorSpace=name.DeviceGray, BitsPerComponent=bits,
                                        Mask=array(key), Decode=array([.4, .4]), Interpolate=True)
                pdf.pages[0].Resources = dictionary(XObject=dictionary(Photo=photo))
                self.assertEqual(gray_to_explicit_k(pdf), (0, 1))
                self.assertEqual(len(set(photo.read_bytes()[3::4])), 1)
                self.assertTrue(photo.Mask.ImageMask and photo.Mask.Interpolate)
                self.assertEqual(photo.Mask.BitsPerComponent, 1)
                self.assertEqual(photo.Mask.read_bytes(), b"\x60")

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
            self.assertEqual(use_k_page_blending(pdf, [1]), [1])
            self.assertEqual(page.Group.CS, pikepdf.Name.DeviceCMYK)
            self.assertTrue(page.Group.I)
            self.assertEqual(second.Group.CS, pikepdf.Name.DeviceRGB)
            self.assertEqual(use_k_form_blending(pdf, [1]), [])
            self.assertEqual(mask.Group.CS, pikepdf.Name.DeviceRGB)
            self.assertEqual(group.CS, pikepdf.Name.DeviceRGB)
            self.assertEqual(use_k_page_blending(pdf, [1]), [])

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
            self.assertEqual(use_k_page_blending(pdf, [1, 2, 16]), [1, 2, 16])
            self.assertEqual(use_k_page_blending(pdf, [1, 2, 16]), [])
            pdf.save(output)
        output.seek(0)
        with pikepdf.Pdf.open(output) as pdf:
            self.assertEqual(len(pdf.pages), 16)
            for index, page in enumerate(pdf.pages):
                self.assertEqual(page.obj.Contents.read_bytes(), before[index])
                if index in (0, 1, 15):
                    self.assertEqual(page.obj.Group.CS, pikepdf.Name.DeviceCMYK)
                else:
                    self.assertNotIn("/Group", page.obj)

    def test_non_gray_paint_is_refused(self):
        with document(b"0.5 0 0 rg") as pdf:
            self.assertRaises(ColorConversionError, gray_to_explicit_k, pdf)


if __name__ == "__main__":
    unittest.main()
