package main

import (
	"math"
	"testing"
)

// Preview and commit both build this request. A click or drag on blank
// paper has no source paragraph, glyph, font matrix or selection.
func TestInlineInsertOnBlankPaper(t *testing.T) {
	h := newTestRichEdit(t)
	a := app{dpi: 96, view: &documentView{}}
	p := &a.textTool
	p.model = &textPage{Boxes: map[string]searchRect{"crop": {0, 0, 400, 400}}}
	p.dim = textPoint{400, 400}
	p.pick.box = "crop"
	e := &p.inline
	e.handle = h
	e.initialStyle = inlineTextStyle{font: "Arial", size: 12, leading: 1.2}
	for _, rotation := range []int{0, 90, 180, 270} {
		p.rotation = rotation
		for _, pointText := range []bool{true, false} {
			p.pick.insertPoint = pointText
			e.fixedWidth = !pointText
			bounds := searchRect{40, 80, 150, 140}
			e.bounds = bounds
			if pointText {
				bounds[2], bounds[3] = bounds[0], bounds[1]
			}
			frame := inlineTextFrame{newBounds: &bounds, editable: true}
			a.loadInlineFrameText("", nil)
			a.formatEmptyTextFrame(inlineTextRun{Font: "Arial", Size: 12}, inlineBaseMask|inlineExtraMask)
			value := ""
			for _, ch := range "Čaj" {
				sendMessage.Call(h, 0x0102, uintptr(ch), 1)
				value += string(ch)
				req := a.inlineBlockRequest(&frame, e.initialStyle)
				b := req.Block
				want := textPointToPDF(textPoint{.1, .2}, p.model.Boxes["crop"], rotation)
				if !req.Insert || b.Text != value || len(b.Runs) == 0 || len(b.Selection) != 0 || len(b.Lines) != 0 ||
					b.Wrap != e.fixedWidth || b.Rotation != float64(rotation) || b.Origin != want ||
					b.Baseline == nil || math.Abs(*b.Baseline-10.8) > .0001 {
					t.Fatalf("point=%t rotation=%d insert=%+v", pointText, rotation, req)
				}
			}
		}
	}
}
