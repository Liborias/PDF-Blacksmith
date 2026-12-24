package main

import "testing"

func TestInlineWordPDFStyle(t *testing.T) {
	bold := inlineTextRun{Start: 2, End: 4, Font: "PBMyriad", Size: 26, Bold: true}
	fallback := inlineTextRun{Start: 4, End: 5, Font: "Calibri", Size: 11}
	last := bold
	last.Start, last.End = 5, 7
	e := inlineTextEditor{original: "😀Ceník", sourceRuns: []inlineTextRun{{Start: 0, End: 2, Font: "Symbol", Size: 12}, bold, fallback, last}}
	for i := 2; i < 7; i++ {
		s := e.wordStyle(i, &fallback)
		if s.Font != bold.Font || !s.Bold || s.Size != 26 {
			t.Fatal(i, s)
		}
		e.sourceInsert = &inlineInsertion{at: i, style: *s}
	}
	e.sourceInsert.at = 4
	runs := e.sourceInsertionRuns("😀Cečín ík")
	if runs != nil {
		t.Fatal("unrelated change inherited insertion")
	}
	runs = e.sourceInsertionRuns("😀Cečěník")
	if len(runs) != 4 || runs[1].Font != "PBMyriad" || runs[1].End != 6 || runs[2].Start != 6 || runs[3].End != 9 {
		t.Fatal(runs)
	}
	if e.sourceInsertionRuns(e.original) != nil {
		t.Fatal("undo")
	}
}

func TestInlineGroupedTextIdentity(t *testing.T) {
	m := textPage{Objects: []textRun{{SelectionGroup: 831, BlockToken: 5}, {BlockToken: 5}}}
	glyphs := []layoutGlyph{{run: 0, bounds: searchRect{10, 10, 20, 20}}, {run: 1, bounds: searchRect{50, 50, 60, 60}}}
	if m.hitGroup(glyphs, textPoint{100, 100}, textSelection{point: textPoint{.15, .15}}) != 831 {
		t.Fatal("missed caption")
	}
	if got := m.glyphsForInventory(glyphs, 5); len(got) != 1 || got[0].run != 1 {
		t.Fatal(got)
	}
}

func TestInlineWordAfterNativeFallback(t *testing.T) {
	var a app
	e := &a.textTool.inline
	e.handle = newTestRichEdit(t)
	e.original = "Ceník"
	e.pristine = true
	e.sourceRuns = []inlineTextRun{{Start: 0, End: 5, Font: "PBEmbeddedMyriad", Bold: true, Size: 26}}
	setText(e.handle, e.original)
	selectInline(e.handle, 2, 2)
	e.clickedRun = e.wordStyle(2, &e.sourceRuns[0])
	e.clickedOffset = 2
	for _, ch := range []uintptr{'a', 'b'} {
		e.replaceTypedCharacter(ch, func() uintptr { sendMessage.Call(e.handle, 0x0102, ch, 1); return 0 })
	}
	if got := a.inlineValue(); got != "Ceabník" {
		t.Fatal(got)
	}
	a.setInlineCharacters(2, 4, inlineTextRun{Font: "Calibri", Size: 11}, inlineBaseMask, true)
	runs := a.inlineRuns(a.inlineValue())
	if len(runs) != 1 || runs[0].Font != "PBEmbeddedMyriad" || !runs[0].Bold || runs[0].Size != 26 || runs[0].End != 7 {
		t.Fatal(runs)
	}
}
