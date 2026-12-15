"""Exercise actual engine subprocess and the existing runtime packager."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from zipfile import ZipFile

ROOT = Path(__file__).resolve().parents[1]


class ExportProbeEngineTests(unittest.TestCase):
    def test_packaged_engine_json(self):
        import pikepdf as p
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            # Copy the repository's tracked packaging inputs, not an EXE build.
            # The packaging script writes runtime.zip next to itself.
            project = root / "project"
            project.mkdir()
            for item in ROOT.iterdir():
                if item.is_file() and (item.suffix in (".py", ".json", ".txt")):
                    shutil.copyfile(item, project / item.name)
            runtime = root / "runtime"
            runtime.mkdir()
            subprocess.run([sys.executable, str(project / "package_runtime.py"), str(runtime)],
                           check=True, capture_output=True, timeout=60)
            with ZipFile(project / "runtime.zip") as archive:
                self.assertIsNone(archive.testzip())
                for name in ("engine.py", "export_target_guard.py", "export_target_protocol.py", "export_target_probe.py", "export_print_stage.py", "export_rgb_stage.py", "python314._pth"):
                    self.assertIn(name, archive.namelist())
                extracted = root / "extracted"
                archive.extractall(extracted)
            source, target = root / "source.pdf", root / "target.pdf"
            with p.Pdf.new() as pdf:
                pdf.add_blank_page()
                pdf.save(source)
            original = source.read_bytes()
            def call(destination, **options):
                payload = {"action": "export_target_probe", "input": str(source), "output": str(destination), **options}
                proc = subprocess.run([sys.executable, str(extracted / "engine.py")],
                    input=json.dumps(payload).encode(), capture_output=True, check=True, timeout=30, cwd=extracted)
                return json.loads(proc.stdout)
            answer = call(target)
            self.assertEqual(answer["status"], "ok", answer)
            self.assertIsNone(answer["view"]["export_target"]["state"])
            self.assertEqual(call(target, save_as_copy=True)["view"]["save_as_check"], "ok")
            self.assertFalse(target.exists())
            target.write_bytes(b"existing")
            answer = call(target)
            self.assertEqual(answer["status"], "ok", answer)
            self.assertIsNotNone(answer["view"]["export_target"]["state"])
            self.assertEqual(target.read_bytes(), b"existing")
            self.assertEqual(call(source)["status"], "error")
            self.assertEqual(source.read_bytes(), original)

            # The packaged engine must accept the explicit print-note route
            # through the actual JSON protocol, with the original approvals.
            with p.Pdf.open(source) as pdf:
                page=pdf.pages[0]
                page.obj.Annots=p.Array([pdf.make_indirect(p.Dictionary(
                    Type=p.Name.Annot,Subtype=p.Name.Text,Rect=p.Array([10,10,20,20])))])
                revised=root/"revised.pdf"
                pdf.save(revised)
            shutil.copyfile(revised,source)
            original=source.read_bytes()
            self.assertEqual(call(target, save_as_copy=True)["view"], {"save_as_check": "protected"})
            self.assertEqual(target.read_bytes(), b"existing")
            target.unlink()
            approval=call(target)["view"]
            payload={"action":"transform","preset":"print","include_notes":False,
                     "input":str(source),"output":str(target),"overwrite":False,
                     "ghostscript":os.environ["BLACKSMITH_TEST_GS"],
                     "export_target":approval["export_target"],
                     "export_sources":approval["export_sources"]}
            proc=subprocess.run([sys.executable,str(extracted/"engine.py")],
                input=json.dumps(payload).encode(),capture_output=True,check=True,timeout=90,cwd=extracted)
            reply=json.loads(proc.stdout)
            self.assertEqual(reply["status"],"ok",reply)
            with p.Pdf.open(target) as pdf:
                self.assertEqual(len(pdf.pages),1)
                self.assertFalse(pdf.pages[0].obj.get("/Annots",[]))
            self.assertEqual(source.read_bytes(),original)


            # Both digital presets through the packaged JSON transaction.
            for preset in ("digital-small", "digital-high"):
                target.unlink()
                approval=call(target)["view"]
                payload.update(preset=preset, export_target=approval["export_target"],
                               export_sources=approval["export_sources"])
                proc=subprocess.run([sys.executable,str(extracted/"engine.py")],
                    input=json.dumps(payload).encode(),capture_output=True,check=True,timeout=90,cwd=extracted)
                reply=json.loads(proc.stdout)
                self.assertEqual(reply["status"],"ok",reply)
                self.assertIn("Odstraněné poznámky: 1",reply["message"])
                with p.Pdf.open(target) as pdf:
                    self.assertEqual(len(pdf.pages),1)
                    self.assertFalse(pdf.pages[0].obj.get("/Annots",[]))
                    self.assertIn("/DefaultRGB",pdf.pages[0].obj.Resources.ColorSpace)
                self.assertEqual(source.read_bytes(),original)
