package main

import (
	"math"
	"testing"
)

func TestInlineFaceGeometry(t *testing.T) {
	a := &app{}
	p, e := &a.textTool, &a.textTool.inline
	src := textRun{Face:"PBSource", Size:6.49, Bold:true, FaceStretch:.73,
		Matrix:[6]float64{.73,0,.12,1,0,0}, Geometry:&textPoint{.73,.12}}
	line := textLine{}
	for i, x := range []float64{57, 91, 94} {
		src.Glyphs = append(src.Glyphs, textGlyph{Text:"A", Origin:textPoint{x,771}})
		g := layoutGlyph{index:i, text:"A"}
		line.glyphs = append(line.glyphs, g)
		e.glyphPositions = append(e.glyphPositions, inlineGlyphPosition{start:i,end:i+1,glyph:g,original:true})
	}
	p.model = &textPage{Objects:[]textRun{src}}
	p.dim = textPoint{612,792}
	e.original = "AAA"
	e.initialStyle.leading = 1.2
	e.sourceRuns = []inlineTextRun{{End:3, Font:src.Face, Bold:true, Size:6.5}}
	frame := inlineTextFrame{flow:textFlow{paragraphs:[][]textLine{{line}}}}
	b := textBlockEdit{Text:e.original, Align:"left", Leading:1.2, Lines:[]textPoint{{}},
		Runs:patchInlineRuns(e.sourceRuns,1,2,inlineFace,inlineTextRun{Font:"Demo"})}
	a.anchorFaceChange(&b)
	a.preserveInlineGeometry(&frame,&b)
	if len(b.SourceSteps)!=1 || len(b.SourceSteps[0])!=2 || b.SourceSteps[0][0]!=34 || b.SourceSteps[0][1]!=3 ||
		b.GeometryStretch!=.73 || b.GeometryShear!=.12 || math.Abs(b.Origin[0]-.12*(*b.Baseline)-57)>.00001 ||
		b.Runs[1].Size!=6.49 || !b.Runs[1].Bold || e.sourceRuns[0].Size!=6.5 {
		t.Fatalf("face geometry: %+v",b)
	}
	b.SourceSteps = nil
	b.Runs = patchInlineRuns(e.sourceRuns,0,3,inlineFace,inlineTextRun{Font:"Demo"})
	b.Runs[0].Tracking = 1
	a.anchorFaceChange(&b)
	if b.SourceSteps != nil { t.Fatal("tracking must reflow") }
}
