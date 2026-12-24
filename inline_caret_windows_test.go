package main

import "testing"

func TestInlineCellClickAndHeight(t *testing.T) {
	var a app
	p := &a.textTool
	e := &p.inline
	p.dim = textPoint{200, 100}
	for i, x := range []float64{10, 22, 27, 39} {
		e.glyphPositions = append(e.glyphPositions, inlineGlyphPosition{start: i, end: i + 1})
		setInlineCell(e.glyphPositions, x, 40, 20, x+4)
	}
	for _, dpi := range []int{96, 120, 144, 192} {
		a.dpi = dpi
		for _, zoom := range []float64{.5, 1, 1.25, 1.5, 2, 4} {
			e.pageArea = rect{left: -37, top: 11, right: -37 + int32(200*zoom), bottom: 11 + int32(100*zoom)}
			e.rect = rect{left: -40, top: 7}
			for i, g := range e.glyphPositions {
				box := g.cell
				r := a.sourceCaret(box, box[0])
				if r.bottom-r.top != int32(20*zoom) || r.right-r.left != int32(max(1, a.scale(1))) {
					t.Fatal(dpi, zoom, r)
				}
				if got := a.originalInlinePosition(e.rect.left+r.left, e.rect.top+r.top+1); got != i {
					t.Fatalf("zoom %v cell %d got %d", zoom, i, got)
				}
			}
		}
	}
}

func TestInlineTypingCaretNative(t *testing.T) {
	h := newTestRichEdit(t)
	var a app
	a.dpi = 96
	e := &a.textTool.inline
	e.handle = h
	e.clip = rect{right: 640, bottom: 240}
	for _, scale := range []float64{.5, 1, 1.25, 1.5, 2, 4} {
		setText(h, "AB")
		a.setInlineCharacters(0, 2, inlineTextRun{Font: "Arial", Size: 20}, inlineBaseMask, true)
		a.zoomInlineEditor(scale)
		selectInline(h, 0, 0)
		first, ok := a.typingCaret()
		if !ok {
			t.Fatalf("no origin at %v", scale)
		}
		sendMessage.Call(h, 0x0102, 'c', 1)
		next, ok := a.typingCaret()
		if !ok || next.left <= first.left || next.bottom-next.top != int32(20*scale) || next.top != first.top {
			t.Fatalf("scale %v: %v -> %v ok=%v", scale, first, next, ok)
		}
		if start, end := inlineSelection(h); start != 1 || end != 1 {
			t.Fatal("caret measurement moved selection")
		}
		selectInline(h, 3, 3)
		if last, ok := a.typingCaret(); !ok || last.left <= next.left {
			t.Fatalf("end %v", last)
		}
		selectInline(h, 0, 2)
		if _, ok := a.typingCaret(); ok {
			t.Fatal("selection has an insertion caret")
		}
	}
}
