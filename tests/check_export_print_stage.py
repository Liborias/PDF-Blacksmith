import os
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
import pikepdf as p
import engine
from export_print_stage import stage_print_notes, postflight_print_notes, geometry
from export_note_filter import NoteFilterError, file_digest

class PrintStageTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root=Path(self.temp.name)
        self.source=self.root/"source.pdf"
        self.gs=os.environ["BLACKSMITH_TEST_GS"]
        self.request={"action":"transform","preset":"print","include_notes":False,"ghostscript":self.gs}
        with p.Pdf.new() as pdf:
            for width,height in ((200,300),(300,240)):
                page=pdf.add_blank_page(page_size=(width,height))
                page.obj.Contents=pdf.make_stream(b"0 0 0 rg 10 10 30 30 re f")
                appearance=pdf.make_stream(b"1 0 0 rg 0 0 50 50 re f")
                appearance.Type=p.Name.XObject
                appearance.Subtype=p.Name.Form
                appearance.BBox=p.Array([0,0,50,50])
                appearance.Resources=p.Dictionary()
                page.obj.Annots=p.Array([pdf.make_indirect(p.Dictionary(
                    Type=p.Name.Annot, Subtype=p.Name.Square, Rect=p.Array([70,70,120,120]),
                    F=4, AP=p.Dictionary(N=appearance)))])
            pdf.save(self.source)

    def render(self,path,stem):
        engine.run_ghostscript(self.gs,self.root,["-q","-sDEVICE=ppmraw","-r72",
            "-sOutputFile="+stem+"-%d.ppm","-f",str(path)])
        return [x.read_bytes() for x in sorted(self.root.glob(stem+"-*.ppm"))]

    def test_real_conversion_matches_clean_reference(self):
        digest=file_digest(self.source)
        clean=self.root/"reference.pdf"
        with p.Pdf.open(self.source) as pdf:
            for page in pdf.pages:
                del page.obj.Annots
            pdf.save(clean)
        reference=self.root/"reference-converted.pdf"
        engine.transform(clean,{"action":"transform","preset":"print","input":str(clean),
                                "output":str(reference),"ghostscript":self.gs})
        # Verify the annotation fixture really has visible printed appearance.
        self.assertNotEqual(self.render(self.source,"annotated"),self.render(clean,"clean"))
        with stage_print_notes(self.source,self.request,expected_digest=digest) as (output,counts):
            self.assertEqual(counts["notes_removed"],2)
            self.assertEqual(self.render(output,"actual"),self.render(reference,"expected"))
            self.assertEqual(len(self.render(output,"actual2")),2)
        self.assertFalse(output.exists())
        self.assertEqual(file_digest(self.source),digest)

    def test_postflight_rejects_bad_geometry_and_annotations(self):
        with p.Pdf.open(self.source) as pdf:
            expected=geometry(pdf)
        with self.assertRaises(NoteFilterError):
            postflight_print_notes(self.source,expected)
        bad=self.root/"bad.pdf"
        with p.Pdf.new() as pdf:
            pdf.add_blank_page(page_size=(201,300))
            pdf.add_blank_page(page_size=(300,240))
            pdf.save(bad)
        with self.assertRaises(NoteFilterError):
            postflight_print_notes(bad,expected)

    def test_source_change_and_unsupported_route(self):
        digest=file_digest(self.source)
        with patch.object(engine,"transform") as convert:
            for request,identity in (({**self.request,"include_notes":True},digest),(self.request,b"0"*32)):
                with self.assertRaises(NoteFilterError):
                    with stage_print_notes(self.source,request,expected_digest=identity):
                        self.fail("unexpected output")
            convert.assert_not_called()
        self.assertEqual(file_digest(self.source),digest)


    def test_source_changed_during_conversion(self):
        digest=file_digest(self.source)
        actual=engine.transform
        def convert(src,request):
            result=actual(src,request)
            self.source.write_bytes(b"externally changed")
            return result
        with patch.object(engine,"transform",side_effect=convert):
            with self.assertRaisesRegex(NoteFilterError,"source_changed"):
                with stage_print_notes(self.source,self.request,expected_digest=digest):
                    self.fail("unverified result must not be yielded")
        self.assertEqual(self.source.read_bytes(),b"externally changed")

    def test_corrupt_or_missing_output_is_not_yielded(self):
        digest=file_digest(self.source)
        for payload in (None,b"not a PDF"):
            def convert(src,request):
                if payload is not None:
                    Path(request["output"]).write_bytes(payload)
            with self.subTest(payload=payload), patch.object(engine,"transform",side_effect=convert):
                with self.assertRaisesRegex(NoteFilterError,"print_postflight_invalid_output"):
                    with stage_print_notes(self.source,self.request,expected_digest=digest):
                        self.fail("unverified output")
        self.assertEqual(file_digest(self.source),digest)

    def test_hidden_signature_in_output_rejected(self):
        with p.Pdf.open(self.source) as pdf:
            expected=geometry(pdf)
            for page in pdf.pages:
                del page.obj.Annots
            pdf.pages[0].obj.Custom=p.Dictionary(Type=p.Name.Sig,ByteRange=p.Array([0,1,2,3]))
            output=self.root/"hidden.pdf"
            pdf.save(output)
        with self.assertRaises(NoteFilterError):
            postflight_print_notes(output,expected)


    def transaction(self, target, original=None):
        from export_target_protocol import capture_export_approval, capture_source_approval
        original=original or self.source
        approval=capture_export_approval(target,protected=(self.source,original))
        return {**self.request,"input":str(self.source),"output":str(target),
                "replace_document":str(original),"export_target":approval,
                "overwrite":approval["state"] is not None,
                "export_sources":capture_source_approval(str(self.source),str(original))}

    def test_guarded_print_conversion(self):
        target=self.root/"target.pdf"
        digest=file_digest(self.source)
        for existing in (False,True):
            if existing:
                target.write_bytes(b"old")
            result=engine.dispatch(self.transaction(target))
            self.assertIn("Odstraněné poznámky: 2",result)
            with p.Pdf.open(target) as pdf:
                self.assertEqual(len(pdf.pages),2)
                self.assertTrue(all(not page.obj.get("/Annots",[]) for page in pdf.pages))
        self.assertEqual(file_digest(self.source),digest)

    def test_guarded_print_rejects_draft_and_unsupported_combinations(self):
        target=self.root/"target.pdf"
        target.write_bytes(b"old")
        original=self.root/"original.pdf"
        original.write_bytes(self.source.read_bytes())
        with patch.object(engine,"transform") as convert:
            for request in (self.transaction(target,original),
                            {**self.transaction(target),"include_notes":True},
                            {**self.transaction(target),"view":{"pages":[1]}},
                            {**self.transaction(target),"clear_signatures":True}):
                with self.assertRaises(engine.UserError):
                    engine.dispatch(request)
            convert.assert_not_called()
        self.assertEqual(target.read_bytes(),b"old")

    def test_guarded_print_rejects_target_change_during_conversion(self):
        target=self.root/"target.pdf"
        target.write_bytes(b"old")
        request=self.transaction(target)
        actual=engine.transform
        def convert(src,req):
            result=actual(src,req)
            target.write_bytes(b"external")
            return result
        with patch.object(engine,"transform",side_effect=convert):
            with self.assertRaises(engine.UserError):
                engine.dispatch(request)
        self.assertEqual(target.read_bytes(),b"external")
