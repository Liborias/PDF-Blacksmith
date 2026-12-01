"""Exercise actual engine subprocess and the existing runtime packager."""
import json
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
                for name in ("engine.py", "export_target_guard.py", "export_target_protocol.py", "export_target_probe.py", "python314._pth"):
                    self.assertIn(name, archive.namelist())
                extracted = root / "extracted"
                archive.extractall(extracted)
            source, target = root / "source.pdf", root / "target.pdf"
            with p.Pdf.new() as pdf:
                pdf.add_blank_page()
                pdf.save(source)
            original = source.read_bytes()
            def call(destination):
                payload = {"action": "export_target_probe", "input": str(source), "output": str(destination)}
                proc = subprocess.run([sys.executable, str(extracted / "engine.py")],
                    input=json.dumps(payload).encode(), capture_output=True, check=True, timeout=30, cwd=extracted)
                return json.loads(proc.stdout)
            answer = call(target)
            self.assertEqual(answer["status"], "ok", answer)
            self.assertIsNone(answer["view"]["export_target"]["state"])
            self.assertFalse(target.exists())
            target.write_bytes(b"existing")
            answer = call(target)
            self.assertEqual(answer["status"], "ok", answer)
            self.assertIsNotNone(answer["view"]["export_target"]["state"])
            self.assertEqual(target.read_bytes(), b"existing")
            self.assertEqual(call(source)["status"], "error")
            self.assertEqual(source.read_bytes(), original)
