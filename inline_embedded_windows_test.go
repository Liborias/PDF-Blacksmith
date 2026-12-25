package main

import (
	"testing"
	"unsafe"
)

func TestInlineRecreatedCaret(t *testing.T) {
	h := newTestRichEdit(t)
	e := inlineTextEditor{handle: h}
	defer user32.NewProc("DestroyCaret").Call()
	visible := func() bool {
		var info struct {
			size, flags uint32
			windows     [6]uintptr
			bounds      rect
		}
		info.size = uint32(unsafe.Sizeof(info))
		id, _, _ := kernel32.NewProc("GetCurrentThreadId").Call()
		if ok, _, err := user32.NewProc("GetGUIThreadInfo").Call(id, uintptr(unsafe.Pointer(&info))); ok == 0 || info.windows[5] != h {
			t.Fatal("caret owner", info, err)
		}
		return info.flags&1 != 0
	}
	for i := 0; i < 4; i++ {
		sendMessage.Call(h, 0x0102, 'A', 1)
		user32.NewProc("CreateCaret").Call(h, 0, 1, uintptr(10+i))
		user32.NewProc("ShowCaret").Call(h)
		if !visible() {
			t.Fatal("fixture", i)
		}
		e.suppressNativeCaret()
		e.suppressNativeCaret()
		if visible() || !e.caretHidden {
			t.Fatal("extra native caret", i)
		}
	}
	user32.NewProc("ShowCaret").Call(h)
	if !visible() {
		t.Fatal("unbalanced HideCaret")
	}
}

func TestInlineNarrowRowCaret(t *testing.T) {
	h := newTestRichEdit(t)
	a := &app{dpi: 96}
	a.view = &documentView{app: a, viewport: rect{0, 0, 640, 240}}
	p := &a.textTool
	p.dim = textPoint{200, 100}
	e := &p.inline
	e.handle = h
	e.pageArea = rect{0, 0, 442, 221}
	e.rect = e.pageArea
	e.clip = e.rect
	e.firstBaseline = 40
	e.textPixels = 2.21
	run := textRun{Size: 5.69056, Matrix: [6]float64{.833837, 0, 0, 1.14224}}
	style := inlineTextRun{Font: "Arial", Size: 6.5, End: 4}
	e.original = "ABCZ"
	e.sourceRuns = []inlineTextRun{style}
	e.sourceInsert = &inlineInsertion{at: 2, style: style}
	e.fontHandles = map[string]uintptr{"Arial": 1}
	e.glyphPositions = []inlineGlyphPosition{{}}
	setInlineCell(e.glyphPositions, 10, 40, run.nominalSize(), 13)
	setText(h, "ABSCZ")
	selectInline(h, 3, 3)
	ref, _, _ := user32.NewProc("GetDC").Call(h)
	defer user32.NewProc("ReleaseDC").Call(h, ref)
	var target viewportSurface
	defer target.close()
	defer a.view.canvas.close()
	if !target.ensure(ref, 640, 240) || !a.view.canvas.ensure(ref, 640, 240) {
		t.Fatal("surfaces")
	}
	if !a.paintEmbeddedRow(target.dc, 0, 0) || len(e.rowStops) != 6 {
		t.Fatal("missing row", len(e.rowStops))
	}
	for i, r := range e.rowStops {
		if r.bottom-r.top != 14 || a.inlineMouseOffset(r.left, r.top) != i {
			t.Fatal(i, r)
		}
	}
	if e.rowStops[0].left != 22 || e.rowStops[5].left < 63 || e.rowStops[5].left > 76 {
		t.Fatal(e.rowStops)
	}
	if l, r := inlineSelection(h); l != 3 || r != 3 {
		t.Fatal(l, r)
	}

	// Distinct pixels identify the PDF frame even with a range selected.
	setFocus.Call(h)
	selectInline(h, 1, 3)
	b := &printBitmap{width: 442, height: 221, pixels: make([]byte, 442*221*4)}
	for i := range b.pixels {
		b.pixels[i] = 193
	}
	e.live.image = b
	if !a.paintEmbeddedRow(target.dc, 0, 0) {
		t.Fatal("range lost PDF preview")
	}
	pixel := func(x, y int32) uintptr {
		col, _, _ := gdi32.NewProc("GetPixel").Call(target.dc, uintptr(x), uintptr(y))
		return col
	}
	x0, y0 := e.rowStops[1].left, e.rowStops[1].top+1
	if pixel(x0-1, y0) != 0xc1c1c1 || pixel(x0+1, y0) == 0xc1c1c1 || pixel(e.rowStops[3].left, y0) != 0xc1c1c1 {
		t.Fatal("selection changed pixels outside its range or disappeared")
	}
	if l, r := inlineSelection(h); l != 1 || r != 3 {
		t.Fatal("selection moved", l, r)
	}
	e.discardPreview()
	fillColor(a.view.canvas.dc, e.clip, paletteColor{255, 255, 255})
	selectInline(h, 2, 2)
	if !a.paintEmbeddedRow(target.dc, 0, 0) || pixel(0, 0) != 0xffffff {
		t.Fatal("stale PDF frame")
	}
	ink := false
	for y := e.rowStops[0].top; y < e.rowStops[0].bottom; y++ {
		for x := e.rowStops[0].left; x < e.rowStops[5].left; x++ {
			if pixel(x, y) != 0xffffff {
				ink = true
			}
		}
	}
	if !ink {
		t.Fatal("missing typing raster")
	}
}
