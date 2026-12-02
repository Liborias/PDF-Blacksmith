"""Read-only page geometry contract for the reader."""
import io
import unittest
from pathlib import Path
import tempfile

import pikepdf

from proof import describe, describe_page_geometry, page_box, page_size


class PageGeometryTests(unittest.TestCase):
    def test_offsets_units_rotation_and_source_identity(self):
        with tempfile.TemporaryDirectory() as folder:
            source = Path(folder) / "geometry.pdf"
            with pikepdf.Pdf.new() as pdf:
                for angle in (0, 90, 180, 270):
                    page = pdf.add_blank_page(page_size=(600, 800))
                    page.obj.MediaBox = pikepdf.Array([-50, -20, 550, 780])
                    page.obj.CropBox = pikepdf.Array([-30, 45, 500, 700])
                    page.obj.TrimBox = pikepdf.Array([-90, 60, 480, 900])
                    page.obj.UserUnit = 2
                    page.obj.Rotate = angle
                pdf.save(source)
            original = source.read_bytes()
            with pikepdf.Pdf.open(source) as pdf:
                result = describe(pdf)
                for i, page in enumerate(pdf.pages):
                    g = result["page_geometry"][i]
                    self.assertEqual(g["rotation"], i*90)
                    self.assertEqual(g["user_unit"], 2)
                    self.assertEqual(g["boxes"]["media"], (-50., -20., 550., 780.))
                    self.assertEqual(g["boxes"]["crop"], (-30., 45., 500., 700.))
                    self.assertEqual(g["boxes"]["trim"], (-50., 60., 480., 780.))
                    self.assertEqual(g["boxes"]["bleed"], g["boxes"]["crop"])
                    for name, box in g["boxes"].items():
                        self.assertEqual(box, page_box(page, name+"box"))
                        self.assertEqual(result["sizes"][i][name], page_size(page, name+"box"))
                    self.assertEqual(result["sizes"][i]["media"],
                                     (1600., 1200.) if i%2 else (1200., 1600.))
            self.assertEqual(source.read_bytes(), original)

    def test_inherited_geometry_after_reopen(self):
        with pikepdf.Pdf.new() as pdf:
            page = pdf.add_blank_page(page_size=(600, 800))
            parent = page.obj.Parent
            parent.MediaBox = pikepdf.Array([-10, -20, 590, 780])
            parent.CropBox = pikepdf.Array([10, 20, 500, 700])
            parent.Rotate = 90
            del page.obj["/MediaBox"]
            if "/Rotate" in page.obj:
                del page.obj["/Rotate"]
            buf = io.BytesIO()
            pdf.save(buf)
        buf.seek(0)
        with pikepdf.Pdf.open(buf) as pdf:
            g = describe(pdf)["page_geometry"][0]
            self.assertIsNotNone(g)
            self.assertEqual(g["rotation"], 90)
            self.assertEqual(g["boxes"]["media"], (-10., -20., 590., 780.))
            self.assertEqual(g["boxes"]["crop"], (10., 20., 500., 700.))
            self.assertEqual(g["user_unit"], 1)

    def test_unconfirmed_geometry_is_not_invented(self):
        with pikepdf.Pdf.new() as pdf:
            page = pdf.add_blank_page(page_size=(100, 100))
            bounds = {"media": (0., 0., 100., 100.), "crop": (5., 5., 4., 4.)}
            sizes = {"media": (100., 100.), "crop": (1., 1.)}
            g = describe_page_geometry(page, bounds, sizes)
            self.assertEqual(set(g["boxes"]), {"media"})
            self.assertIsNone(describe_page_geometry(page, bounds, {"media": (99., 100.), "crop": (1., 1.)}))
            page.obj.Rotate = 45
            self.assertIsNone(describe_page_geometry(page, bounds, sizes))
            page.obj.Rotate = 0
            page.obj.UserUnit = 0
            self.assertIsNone(describe_page_geometry(page, bounds, sizes))
            page.obj.UserUnit = 1
            self.assertIsNone(describe_page_geometry(page, {"media": (0., 0., float("inf"), 100.)}, sizes))


if __name__ == "__main__":
    unittest.main()
