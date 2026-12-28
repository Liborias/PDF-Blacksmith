"""Run from the repository root with python tests/check_split_selection.py."""
from pathlib import Path
import sys
import tempfile
import unittest

import pikepdf

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import engine


class SplitSelection(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.root = Path(folder.name)
        self.src = self.root / "vstup.pdf"
        self.dst = self.root / "výběr.pdf"
        self.view = dict(order=[4, 2, 5, 1], rotations=[90, 0, 0, 270, 180], pages=[4, 1, 3])
        self.make_source()

    def make_source(self, password=""):
        with pikepdf.Pdf.new() as pdf:
            for n in range(1, 6):
                page = pdf.add_blank_page(page_size=(300 + n, 500))
                page.obj.Contents = pdf.make_stream(f"0 1 1 0 k {n} 0 20 20 re f".encode())
            pdf.save(self.src, encryption=pikepdf.Encryption(owner="owner", user=password) if password else False)
        self.original = self.src.read_bytes()

    def split(self, **kwargs):
        engine.dispatch(dict(action="split", input=str(self.src), view=self.view, **kwargs))

    def check_pages(self, path, expected, password=""):
        with pikepdf.Pdf.open(path, password=password) as pdf:
            self.assertEqual(pdf.is_encrypted, bool(password))
            self.assertEqual(len(pdf.pages), len(expected))
            for page, (n, rotation) in zip(pdf.pages, expected):
                self.assertEqual(page.MediaBox[2], 300 + n)
                self.assertEqual(page.obj.get("/Rotate", 0), rotation)
                self.assertIn(f"0 1 1 0 k {n} ".encode(), page.Contents.read_bytes())
            self.assertFalse(pdf.check_pdf_syntax())
        self.assertEqual(self.src.read_bytes(), self.original)

    def test_combined(self):
        self.split(output=str(self.dst))
        self.check_pages(self.dst, [(4, 270), (5, 180), (1, 90)])

    def test_separate(self):
        self.split(output_dir=str(self.root), split_names=["A", "B", "C"])
        for name, page in zip("ABC", [(4, 270), (5, 180), (1, 90)]):
            self.check_pages(self.root / f"{name}.pdf", [page])

    def test_encrypted_single_page(self):
        self.make_source("secret")
        self.view["pages"] = [2]
        self.split(output=str(self.dst), pdf_password="secret")
        self.check_pages(self.dst, [(2, 0)], "secret")

    def test_all_remaining(self):
        del self.view["pages"]
        self.split(output=str(self.dst))
        self.check_pages(self.dst, [(4, 270), (2, 0), (5, 180), (1, 90)])

    def test_existing_file_requires_consent(self):
        self.dst.write_bytes(b"existing")
        with self.assertRaises(FileExistsError):
            self.split(output=str(self.dst))
        self.assertEqual(self.dst.read_bytes(), b"existing")
        self.split(output=str(self.dst), overwrite=True)
        self.check_pages(self.dst, [(4, 270), (5, 180), (1, 90)])

    def test_reject_invalid_target_or_selection(self):
        with self.assertRaises(engine.UserError):
            self.split(output=str(self.src), overwrite=True)
        with self.assertRaises(engine.UserError):
            self.split(output=str(self.dst), output_dir=str(self.root))
        for selection in ([], [0], [5]):
            self.view["pages"] = selection
            with self.assertRaises(engine.UserError):
                self.split(output=str(self.dst))
        self.assertFalse(self.dst.exists())
        self.assertEqual(self.src.read_bytes(), self.original)


if __name__ == "__main__":
    unittest.main()
