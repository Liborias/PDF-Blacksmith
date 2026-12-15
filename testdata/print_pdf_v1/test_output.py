"""Synthetic output controls. No C5 or on-disk output involved."""
import json
import unittest

import fitz

from check_output import ROOT, check


def sample(fault):
    plan = json.loads((ROOT / "request.json").read_text(encoding="utf-8"))
    w, h = plan["paper_pt"]
    with fitz.open() as doc:
        for index, slots in enumerate(plan["sheets"]):
            if index and fault == "count":
                break
            page = doc.new_page(width=w, height=h + (fault == "size"))
            page.insert_font(fontname="helv")
            commands = []
            for slot in slots:
                n = slot["page"]
                x, y, u, v = slot["clip_pt"]
                matrix = slot["matrix"].copy()
                if n == 1 and fault == "shift":
                    matrix[4] += 10
                if n == 5 and fault == "rotation":
                    a, b, c, d, e, f = matrix
                    matrix = [-a, -b, -c, -d, x+u-e, y+v-f]
                commands.append("q")
                if fault != "crop":
                    commands.append(f"{x} {y} {u-x} {v-y} re W n")
                commands.append(" ".join(map(str, matrix)) + " cm")
                if fault != "marker":
                    commands.append(".45 g 10 580 40 40 re f")
                commands.append("0 g 4 200 5 50 re f")
                digit = 2 if n == 5 and fault == "digit" else n
                commands.append(f"BT /helv 84 Tf 180 300 Td ({digit}) Tj ET")
                if n == 1:
                    if fault != "widget":
                        commands.append("180 80 m 220 80 l 200 120 l h f")
                    if fault == "note":
                        commands.append("80 80 40 40 re f")
                commands.append("Q")
            if index and fault == "extra":
                commands.append("0 g 900 600 20 20 re f")
            stream = doc.get_new_xref()
            doc.update_object(stream, "<<>>")
            doc.update_stream(stream, "\n".join(commands).encode("ascii"))
            page.set_contents(stream)
        return doc.tobytes()


class OutputTests(unittest.TestCase):
    def test_correct(self):
        with fitz.open(stream=sample(None), filetype="pdf") as doc:
            check(doc)

    def test_reject(self):
        for fault, reason in {"count": "sheet count", "size": "geometry",
                              "shift": "digit", "rotation": "digit|marker",
                              "digit": "digit", "marker": "marker",
                              "widget": "widget", "note": "unexpected ink",
                              "extra": "occupied", "crop": "unexpected ink"}.items():
            with self.subTest(fault=fault), fitz.open(stream=sample(fault), filetype="pdf") as doc:
                with self.assertRaisesRegex(ValueError, reason):
                    check(doc)


if __name__ == "__main__":
    unittest.main()
