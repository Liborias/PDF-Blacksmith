package main

import (
	"math"
	"testing"
)

func TestInlineOrientedTyping(t *testing.T) {
	h := newTestRichEdit(t)
	a := &app{dpi: 96, mode: idTextTab}
	v := &documentView{app: a, viewport: rect{0, 0, 500, 500}}
	a.view = v
	old := window
	window = a
	defer func() { window = old }()
	if ok, _, err := comctl32.NewProc("SetWindowSubclass").Call(h, inlinePaintSubclass, 1, 0); ok == 0 {
		t.Fatal(err)
	}
	defer comctl32.NewProc("RemoveWindowSubclass").Call(h, inlinePaintSubclass, 1)
	p := &a.textTool
	p.dim = textPoint{250, 250}
	p.pick.box = "crop"
	p.model = &textPage{Boxes: map[string]searchRect{"crop": {0, 0, 250, 250}}}
	e := &p.inline
	e.handle = h
	e.pageArea = v.viewport
	e.textPixels = 2
	e.initialStyle = inlineTextStyle{font: "Arial", size: 12, leading: 1.2}
	e.original = "ABC"
	e.sourceRuns = []inlineTextRun{{End: 3, Font: "Arial", Size: 12}}
	ref, _, _ := user32.NewProc("GetDC").Call(h)
	defer user32.NewProc("ReleaseDC").Call(h, ref)
	var target viewportSurface
	defer target.close()
	defer v.canvas.close()
	defer e.composite.close()
	defer e.stopCaretBlink()
	defer e.discardPreview()
	if !target.ensure(ref, 500, 500) || !v.canvas.ensure(ref, 500, 500) {
		t.Fatal("surfaces")
	}
	fillColor(v.canvas.dc, v.viewport, paletteColor{255, 255, 255})
	for _, angle := range []float64{90, 270, 180, 31.75, 327.5} {
		sn, cs := math.Sincos(angle * math.Pi / 180)
		run := textRun{Size: 12, Font: "Arial", Matrix: [6]float64{cs, sn, -sn, cs}}
		line := textLine{em: 12}
		e.glyphPositions = nil
		for i := 0; i < 3; i++ {
			u := float64(8 * i)
			pos := textPoint{125 + cs*u, 125 + sn*u}
			run.Glyphs = append(run.Glyphs, textGlyph{Origin: pos})
			line.glyphs = append(line.glyphs, layoutGlyph{run: 0, index: i, em: 12})
			e.glyphPositions = append(e.glyphPositions, inlineGlyphPosition{start: i, end: i + 1, hasOrigin: true, origin: textPoint{pos[0], 250 - pos[1]}})
		}
		p.model.Objects = []textRun{run}
		frame := inlineTextFrame{editable: true, flow: textFlow{paragraphs: [][]textLine{{line}}}}
		setText(h, e.original)
		e.pristine = true
		if !a.layoutOriented(&frame, e.initialStyle, e.original, 2) {
			t.Fatal(angle)
		}
		o := e.oriented
		if math.Abs(o.stops[2][0]-32) > .001 {
			t.Fatal("origins", angle, o.stops)
		}
		for i := 0; i < 3; i++ {
			x, y := float64(i*16+2), -4.
			at := o.page(x, y)
			if got := a.originalInlinePosition(int32(math.Round(at[0])), int32(math.Round(at[1]))); got != i {
				t.Fatal(angle, i, got)
			}
		}
		setFocus.Call(h)
		selectInline(h, 1, 1)
		// Exercise the real child-window print path on an incomplete surface.
		paint := func() { sendMessage.Call(h, 0x0318, target.dc, 4|8) }
		paint()
		if !e.caretBlink.active || e.caretBlink.off {
			t.Fatal("no blinking insertion point before typing", angle)
		}
		if angle == 90 && e.caretBlink.area.right-e.caretBlink.area.left < 20 {
			t.Fatal("vertical caret before typing")
		}
		sendMessage.Call(h, 0x0113, inlineCaretTimer, 0)
		paint()
		if !e.caretBlink.off {
			t.Fatal("repaint reset the timer")
		}
		sendMessage.Call(h, 0x0113, inlineCaretTimer, 0)
		paint()
		if e.caretBlink.off {
			t.Fatal("caret failed to return")
		}
		sendMessage.Call(h, 0x0102, 'D', 1)
		e.pristine = false
		if e.value() != "ADBC" || !a.layoutOriented(&frame, e.initialStyle, e.value(), 2) {
			t.Fatal(angle, e.value())
		}
		o = e.oriented
		if len(o.stops) != 5 {
			t.Fatal("lost typed character")
		}
		if angle == 90 && e.rect.bottom-e.rect.top <= e.rect.right-e.rect.left {
			t.Fatal("horizontal editor", e.rect)
		}
		paint()
		top, bottom := int32(500), int32(0)
		ink := 0
		for y := int32(0); y < e.rect.bottom-e.rect.top; y++ {
			for x := int32(0); x < e.rect.right-e.rect.left; x++ {
				color, _, _ := gdi32.NewProc("GetPixel").Call(target.dc, uintptr(x), uintptr(y))
				if color == 0 {
					ink++
					top, bottom = min(top, y), max(bottom, y)
				}
			}
		}
		if angle == 90 && bottom-top < 36 {
			t.Fatal("ink does not follow vertical line", top, bottom)
		}
		if ink < 8 {
			t.Fatal("missing rotated text", angle, ink)
		}
		if l, r := inlineSelection(h); l != 2 || r != 2 {
			t.Fatal(l, r)
		}
		if angle == 90 && e.caretBlink.area.right-e.caretBlink.area.left < 20 {
			t.Fatal("wrong caret", e.caretBlink.area)
		}
		selectInline(h, 1, 3)
		a.paintInlineWindow(target.dc)
		if e.caretBlink.active {
			t.Fatal("caret inside range")
		}
	}
}
