package main

import (
	"math"
	"syscall"
	"testing"
)

// Two headings share the same margin and are close enough for paragraph
// inference. Exercise the hit test before creating the editing frame.
func TestInlinePointEditKeepsClickedBaseline(t *testing.T) {
	var a app
	p := &a.textTool
	p.dim = textPoint{600, 850}
	p.fonts = []string{"Arial", "Times New Roman"}
	p.pick.box = "crop"
	p.model = &textPage{Boxes: map[string]searchRect{"crop": {0, 0, 600, 850}}}
	var glyphs []layoutGlyph
	for i, word := range []string{"Ceník", "Armatury", "od firmy"} {
		x, y, size := 69., 61.68, 26.
		if i != 0 {
			y, size = 99.948, 23.72
		}
		if i == 2 {
			x = 174
		}
		run := textRun{Font: p.fonts[i%2], Size: size, Bold: i != 1, Matrix: [6]float64{1, 0, 0, 1}, Editable: true, BlockToken: i + 10}
		for j, r := range []rune(word) {
			glyphs = append(glyphs, layoutGlyph{run: i, index: j, text: string(r), bounds: searchRect{x, y - .8*size, x + 12, y + .2*size}, baseline: y, em: size})
			run.Glyphs = append(run.Glyphs, textGlyph{Text: string(r), Origin: textPoint{x, 850 - y}})
			x += 12
		}
		p.model.Objects = append(p.model.Objects, run)
	}
	for _, i := range []int{1, 0, 1, 2, 0, 1} {
		x, y := 83., 99.948
		if i == 0 {
			y = 61.68
		}
		if i == 2 {
			x = 188
		}
		pick := textSelection{automatic: true, caretGesture: true, mode: textObject, point: textPoint{x / 600, (y - 4) / 850}}
		for _, arrow := range []bool{false, true} {
			pick.caretGesture = !arrow
			if arrow {
				pick.mode = textBlock
			}
			flow, _ := textAtPoint(p.model, glyphs, p.dim, 0, pick)
			if len(flow.paragraphs) != 1 || len(flow.paragraphs[0]) != 1 || flow.paragraphs[0][0].baseline != y {
				t.Fatalf("wrong row for %d arrow=%t: %q", i, arrow, flow.text)
			}
			for _, g := range flow.glyphs() {
				if (i == 0) != (g.run == 0) {
					t.Fatal("unrelated line included", g)
				}
			}
			if i != 0 && len(flow.glyphs()) != 16 {
				t.Fatal("mixed style row truncated", flow.text)
			}
			e := &p.inline
			e.original, e.sourceRuns = a.initialInlineContent(&inlineTextFrame{flow: flow})
			e.pageArea = rect{right: 1326, bottom: 1879}
			pos := a.originalInlinePosition(int32(math.Round(x*2.21)), int32(math.Round((y-4)*2.21)))
			if pos < 1 || e.clickedRun == nil || e.clickedRun.Font != p.fonts[i%2] || e.clickedRun.Bold != (i != 1) {
				t.Fatalf("wrong style at %d: %+v", pos, e.clickedRun)
			}
		}
		pick.paragraphRequested = true
		full, _ := textAtPoint(p.model, glyphs, p.dim, 0, pick)
		if len(full.paragraphs) != 1 || len(full.paragraphs[0]) != 2 {
			t.Fatal("explicit paragraph lost", full.text)
		}
	}
}

func TestInlinePDFStyleAfterMovingInsertion(t *testing.T) {
	var a app
	e := &a.textTool.inline
	e.handle = newTestRichEdit(t)
	e.original = "Ceník text"
	first := inlineTextRun{Start: 0, End: 6, Font: "Arial", Bold: true, Size: 26}
	second := inlineTextRun{Start: 6, End: 10, Font: "Times New Roman", Size: 23.7}
	e.sourceRuns = []inlineTextRun{first, second}
	a.loadInlineFrameText(e.original, e.sourceRuns)
	e.pristine = true
	e.clickedRun, e.clickedOffset = &first, 2
	for i, step := range []struct {
		at    int
		style inlineTextRun
	}{{2, first}, {9, second}, {1, first}, {2, first}} {
		selectInline(e.handle, step.at, step.at)
		// Simulate native font substitution before the next character arrives.
		a.setInlineCharacters(0, 0, inlineTextRun{Font: "Calibri", Size: 11}, inlineBaseMask, false)
		e.replaceTypedCharacter('a', func() uintptr { sendMessage.Call(e.handle, 0x0102, 'a', 1); return 0 })
		e.pristine = false
		content := a.inlineValue()
		runs := a.inlineRuns(content)
		if len(runs) != 2 || runs[0].Font != first.Font || !runs[0].Bold || runs[1].Font != second.Font || runs[1].Bold {
			t.Fatalf("edit %d %q %+v", i, content, runs)
		}
		selectInline(e.handle, step.at, step.at+1)
		got := readInlineFormat(e.handle)
		if syscall.UTF16ToString(got.face[:]) != step.style.Font || got.height != int32(step.style.Size*20) {
			t.Fatalf("native edit %d %q %d", i, syscall.UTF16ToString(got.face[:]), got.height)
		}
	}
}
