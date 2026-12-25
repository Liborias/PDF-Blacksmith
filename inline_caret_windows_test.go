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

func TestInlineCaretAcrossFrameEdits(t *testing.T) {
	h := newTestRichEdit(t)
	var a app
	a.dpi = 96
	e := &a.textTool.inline
	e.handle = h
	e.clip = rect{right: 640, bottom: 240}
	var first rect
	for i := 0; i < 24; i++ {
		run := inlineTextRun{Font: "Arial", Size: 26, Bold: true, End: 4}
		zoom := 2.
		if i%2 != 0 {
			run.Font, run.Size, run.Bold = "Times New Roman", 9, false
			if i%4 == 1 {
				zoom = 1
			}
		}
		e.loading = true
		a.loadInlineFrameText("Text", []inlineTextRun{run})
		a.setInlineCharacters(0, 4, run, inlineBaseMask|inlineExtraMask, true)
		selectInline(h, 0, 0)
		sendMessage.Call(h, 0x00cd, 0, 0)
		e.loading = false
		a.zoomInlineEditor(zoom)
		sendMessage.Call(h, 0x0102, 'c', 1)
		r, ok := a.typingCaret()
		if !ok || r.bottom-r.top != int32(zoom*run.Size) {
			t.Fatalf("frame %d: %+v ok=%v format=%+v", i, r, ok, readInlineFormat(h))
		}
		if i == 0 {
			first = r
		}
		if i%2 == 0 && r != first {
			t.Fatalf("caret drift after frame %d: %+v -> %+v", i, first, r)
		}
		sendMessage.Call(h, 0x00c7, 0, 0)
		if a.inlineValue() != "Text" {
			t.Fatal("undo crossed frames")
		}
		sendMessage.Call(h, 0x0454, 0, 0)
		if a.inlineValue() != "cText" {
			t.Fatal("redo lost input")
		}
		selectInline(h, 5, 5)
		if end, ok := a.typingCaret(); !ok || end.top != r.top {
			t.Fatalf("frame %d end %+v vs %+v", i, end, r)
		}
		// Leave a raised, small insertion format at the end of the old frame.
		a.setInlineCharacters(5, 5, inlineTextRun{Font: "Arial", Size: 7, Script: scriptSuper, BaselineShift: 4}, inlineBaseMask, true)
		sendMessage.Call(h, 0x0102, '2', 1)
	}
}

func TestInlineCaretRejectsPreviousFrameLayout(t *testing.T) {
	var a app
	a.busy = true
	e := &a.textTool.inline
	e.serial, e.layoutPosted = 42, true
	a.receiveInlineLayout(a.textTool.baselineShift, 41)
	if !e.layoutPosted {
		t.Fatal("late baseline update consumed new frame layout")
	}
	a.receiveInlineLayout(e.handle, 42)
	if e.layoutPosted {
		t.Fatal("current frame layout ignored")
	}
}

func TestInlineOriginalBlink(t *testing.T) {
	h := newTestRichEdit(t)
	a := &app{dpi: 96}
	a.view = &documentView{app: a, viewport: rect{0, 0, 100, 100}}
	p := &a.textTool
	p.dim = textPoint{100, 100}
	e := &p.inline
	e.handle, e.visible, e.pristine = h, true, true
	e.rect, e.pageArea, e.clip = a.view.viewport, a.view.viewport, a.view.viewport
	e.glyphPositions = []inlineGlyphPosition{{start: 0, end: 1, cell: searchRect{10, 10, 26, 30}}}
	setText(h, "X")
	setFocus.Call(h)
	selectInline(h, 0, 0)
	dc, _, _ := user32.NewProc("GetDC").Call(h)
	defer user32.NewProc("ReleaseDC").Call(h, dc)
	defer e.stopCaretBlink()
	defer a.view.canvas.close()
	if !a.view.canvas.ensure(dc, 100, 100) {
		t.Fatal("surface")
	}
	a.paintInlineWindow(dc)
	if !e.caretBlink.active {
		t.Fatal("timer not started")
	}
	e.caretBlink.off = true
	a.paintInlineWindow(dc)
	if !e.caretBlink.off {
		t.Fatal("timer reset by redraw")
	}
	selectInline(h, 1, 1)
	a.paintInlineWindow(dc)
	if e.caretBlink.off || e.caretBlink.offset != 1 {
		t.Fatal("caret did not follow insertion point")
	}
}
