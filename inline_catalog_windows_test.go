package main

import "testing"

func TestInlineCatalogColumnGap(t *testing.T) {
	// Wide bold digits leave a jump slightly smaller than 1.4 em.
	for _, end := range []float64{82.645, 81.032} {
		glyphs := []layoutGlyph{
			{0, 8, "9", searchRect{end - 3.5, 50, end - 1, 54}, 54, 6.5},
			{0, 9, " ", searchRect{end - 1, 50, end, 54}, 54, 6.5},
			{0, 10, "S", searchRect{91.67, 50, 94, 54}, 54, 6.5},
			{0, 11, "C", searchRect{94, 50, 97, 54}, 54, 6.5},
			{0, 12, " ", searchRect{97, 50, 98, 54}, 54, 6.5},
			{0, 13, "A", searchRect{98.2, 50, 101, 54}, 54, 6.5},
		}
		f := textLineAt(glyphs, glyphs[2])
		if f.text != "SC A" || f.bounds[0] != 91.67 || len(f.glyphs()) != 4 {
			t.Fatal(f)
		}
	}
}

func TestInlineCatalogQuestionMark(t *testing.T) {
	a := &app{dpi: 96}
	e := &a.textTool.inline
	e.handle = newTestRichEdit(t)
	e.visible, e.pristine = true, true
	e.original = "SCHELL"
	style := inlineTextRun{Font: "Arial", Size: 6.5, End: 6, Bold: true}
	e.sourceRuns = []inlineTextRun{style}
	a.loadInlineFrameText(e.original, e.sourceRuns)
	e.clickedRun, e.clickedOffset = &style, 1
	selectInline(e.handle, 1, 1)
	e.replaceTypedCharacter('?', func() uintptr { r, _, _ := sendMessage.Call(e.handle, 0x0102, '?', 1); return r })
	e.pristine = false
	if e.value() != "S?CHELL" {
		t.Fatal(e.value())
	}
	runs := a.inlineRuns(e.value())
	if len(runs) != 1 || runs[0].End != 7 || !runs[0].Bold {
		t.Fatal(runs)
	}
	e.pageArea = rect{0, 0, 500, 200}
	e.rect, e.clip = e.pageArea, e.pageArea
	a.textTool.dim = textPoint{100, 40}
	e.firstBaseline, e.textPixels = 20, 5
	e.glyphPositions = []inlineGlyphPosition{{}}
	setInlineCell(e.glyphPositions, 10, 20, 6.5, 13)
	e.fontHandles = map[string]uintptr{"Arial": 1}
	e.live.image = &printBitmap{width: 500, height: 200, pixels: make([]byte, 500*200*4)}
	dc, _, _ := user32.NewProc("GetDC").Call(e.handle)
	defer user32.NewProc("ReleaseDC").Call(e.handle, dc)
	var out viewportSurface
	defer out.close()
	if !out.ensure(dc, 500, 200) || !a.paintEmbeddedRow(out.dc, 0, 0) || len(e.rowStops) != 8 {
		t.Fatal("missing row stops")
	}
	l, r := a.inlineMouseOffset(e.rowStops[1].left, 90), a.inlineMouseOffset(e.rowStops[2].left, 90)
	if l != 1 || r != 2 {
		t.Fatal(l, r)
	}
	selectInline(e.handle, l, r)
	e.replaceTypedCharacter('G', func() uintptr { t.Fatal("replacement bypassed"); return 0 })
	if e.value() != "SGCHELL" || len(a.inlineRuns(e.value())) != 1 {
		t.Fatal(e.value())
	}
}
