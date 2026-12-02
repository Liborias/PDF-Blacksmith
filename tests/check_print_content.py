"""Run from repository root: python tests/check_print_content.py."""
import hashlib
from pathlib import Path
import sys
from tempfile import TemporaryDirectory

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import pikepdf
from proof import (ProofError, print_content_options, stage_print_content)


def annotation(pdf, subtype, **attrs):
    return pdf.make_indirect(pikepdf.Dictionary(
        Type=pikepdf.Name.Annot, Subtype=pikepdf.Name(subtype),
        Rect=pikepdf.Array([10, 10, 40, 40]), F=4, **attrs))


def subtypes(pdf):
    return [str(a.Subtype) for a in pdf.pages[0].obj.Annots]


def test_options():
    assert print_content_options({}) == (True, False)
    assert print_content_options({"print_content": {"forms": False, "notes": True}}) == (False, True)
    for bad in (None, [], {"forms": 1}, {"notes": "true"}):
        try:
            print_content_options({"print_content": bad})
        except ProofError:
            pass
        else:
            raise AssertionError("Invalid options accepted")


def test_stage():
    with TemporaryDirectory() as temp:
        folder = Path(temp)
        src = folder / "original.pdf"
        with pikepdf.Pdf.new() as pdf:
            page = pdf.add_blank_page()
            field = pdf.make_indirect(pikepdf.Dictionary(FT=pikepdf.Name.Tx, T="sample", V="value"))
            widget = annotation(pdf, "/Widget", Parent=field)
            field.Kids = pikepdf.Array([widget])
            signature = annotation(pdf, "/Widget", FT=pikepdf.Name.Sig, T="sig")
            note = annotation(pdf, "/Text")
            popup = annotation(pdf, "/Popup", Parent=note)
            note.Popup = popup
            link = annotation(pdf, "/Link")
            redact = annotation(pdf, "/Redact")
            page.obj.Annots = pikepdf.Array([widget, signature, note, popup, link, redact])
            pdf.Root.AcroForm = pikepdf.Dictionary(Fields=pikepdf.Array([field, signature]))
            pdf.save(src)
        digest = hashlib.sha256(src.read_bytes()).digest()
        expected = ["/Widget", "/Widget", "/Text", "/Popup", "/Link", "/Redact"]
        def no_encrypted_stage(*args):
            raise AssertionError("Unencrypted fallback should not stage")
        for options, keep in [
            ({}, ["/Widget", "/Widget", "/Link", "/Redact"]),
            ({"forms": False, "notes": True}, ["/Widget", "/Text", "/Popup", "/Link", "/Redact"]),
            ({"forms": False, "notes": False}, ["/Widget", "/Link", "/Redact"]),
            ({"forms": True, "notes": True}, expected),
        ]:
            with pikepdf.Pdf.open(src) as pdf:
                name = stage_print_content(pdf, src, folder, no_encrypted_stage, 1, {"print_content": options})
                assert subtypes(pdf) == expected
                with pikepdf.Pdf.open(folder / name) as rendered:
                    assert subtypes(rendered) == keep
                    assert str(rendered.Root.AcroForm.Fields[0].V) == "value"
                    assert any(str(a.get("/FT", "")) == "/Sig" for a in rendered.pages[0].obj.Annots)
            assert hashlib.sha256(src.read_bytes()).digest() == digest


if __name__ == "__main__":
    test_options()
    test_stage()
    print("Print content filtering and original integrity passed.")
