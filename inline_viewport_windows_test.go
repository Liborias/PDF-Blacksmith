package main

import (
	"math"
	"testing"
	"unsafe"
)

func TestInlineMouseViewport221(t *testing.T) {
	host := newTestRichEdit(t)
	h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("RICHEDIT50W"))), 0, 0x40000044, 0, 0, 320, 180, host, 0, 0, 0)
	if h == 0 {
		t.Fatal(err)
	}
	a := &app{dpi: 96, mode: idTextTab, window: host}
	v := &documentView{app: a, viewport: rect{0, 40, 320, 180}}
	a.view = v
	p := &a.textTool
	p.mode = textObject
	p.dim = textPoint{200, 100}
	p.fonts = []string{"Arial", "Times New Roman"}
	e := &p.inline
	e.handle = h
	e.pageArea = rect{0, 0, 442, 221}
	old := window
	window = a
	t.Cleanup(func() {
		window = old
		comctl32.NewProc("RemoveWindowSubclass").Call(h, inlinePaintSubclass, 1)
		destroyWindow.Call(h)
	})
	if ok, _, err := comctl32.NewProc("SetWindowSubclass").Call(h, inlinePaintSubclass, 1, 0); ok == 0 {
		t.Fatal(err)
	}
	ref, _, _ := user32.NewProc("GetDC").Call(host)
	defer user32.NewProc("ReleaseDC").Call(host, ref)
	var target viewportSurface
	if ref == 0 || !target.ensure(ref, 320, 180) || !v.canvas.ensure(ref, 320, 140) {
		t.Fatal("GDI surfaces")
	}
	defer target.close()
	defer v.canvas.close()
	paper := paletteColor{89, 89, 89}
	bar := paletteColor{23, 29, 37}
	fillColor(v.canvas.dc, rect{0, 0, 320, 140}, paper)
	pixel := func(x, y int32) uintptr {
		c, _, _ := gdi32.NewProc("GetPixel").Call(target.dc, uintptr(x), uintptr(y))
		return c
	}
	for i := 0; i < 24; i++ {
		word, size, top, font := "Ceník", 26., 10., 0
		if i%2 != 0 {
			word, size, top, font = "Armatury", 11., 50., 1
		}
		run := textRun{Font: p.fonts[font], Size: size, Bold: font == 0, Matrix: [6]float64{1, 0, 0, 1}}
		var line []layoutGlyph
		for j, r := range []rune(word) {
			x := float64(10 + j*12)
			b := searchRect{x, top, x + 12, top + size}
			line = append(line, layoutGlyph{index: j, text: string(r), bounds: b, baseline: top + .8*size, em: size})
		}
		p.model = &textPage{Objects: []textRun{run}}
		frame := inlineTextFrame{flow: layoutText(line), editable: true}
		e.original, e.sourceRuns = a.initialInlineContent(&frame)
		if e.original != word || len(e.sourceRuns) != 1 {
			t.Fatalf("fixture %q %+v", e.original, e.sourceRuns)
		}
		e.loading = true
		a.loadInlineFrameText(word, e.sourceRuns)
		a.setInlineCharacters(0, len(line), e.sourceRuns[0], inlineBaseMask, true)
		a.zoomInlineEditor(2.21)
		e.pristine = true
		e.clickSeries = inlineClickSeries{}
		box := rect{0, int32(math.Round(top*2.21)) - 4, 320, int32(math.Round((top+size)*2.21)) + 5}
		if !v.positionInlineWindow(e, box, e.pageArea) {
			t.Fatal("position", i)
		}
		e.visible = true
		a.canvasTextCursor = i%4 >= 2
		x, y := int32(78), int32(math.Round((top+.6*size)*2.21))
		pt := uintptr(x) | uintptr(y-box.top)<<16
		msg := uintptr(0x0201)
		if !a.canvasTextCursor {
			msg = 0x0203
		}
		sendMessage.Call(h, msg, 1, pt)
		sendMessage.Call(h, 0x0202, 0, pt)
		l, r := inlineSelection(h)
		if !a.canvasTextCursor || l != 2 || r != 2 || e.clickedRun == nil || e.clickedRun.Size != size || e.clickedRun.Font != run.Font {
			t.Fatalf("frame %d selection %d..%d cursor %v style %+v", i, l, r, a.canvasTextCursor, e.clickedRun)
		}
		paint := func() {
			fillColor(target.dc, rect{0, 0, 320, 180}, bar)
			saved, _, _ := gdi32.NewProc("SaveDC").Call(target.dc)
			surfaceOrigin.Call(target.dc, 0, uintptr(box.top), 0)
			a.paintInlineWindow(target.dc)
			gdi32.NewProc("RestoreDC").Call(target.dc, saved)
		}
		paint()
		cx := int32(math.Round(34 * 2.21))
		if pixel(cx, y) != uintptr(selectionColor.win()) || pixel(cx+1, y) != uintptr(paper.win()) {
			t.Fatalf("caret frame %d at %d,%d pixels %x %x", i, cx, y, pixel(cx, y), pixel(cx+1, y))
		}
		// Inspect the whole visible stem, including both ends at the viewport edge.
		first := int32(math.Round(top * 2.21))
		last := first + int32(math.Round(size*2.21))
		for yy := int32(0); yy < 180; yy++ {
			want := yy >= max(first, v.viewport.top) && yy < last
			if (pixel(cx, yy) == selectionColor.win()) != want {
				t.Fatalf("frame %d caret y=%d expected %d..%d", i, yy, first, last)
			}
		}
		e.clickSeries = inlineClickSeries{}
		sendMessage.Call(h, 0x0203, 1, pt)
		sendMessage.Call(h, 0x0202, 0, pt)
		if l, r := inlineSelection(h); l != 0 || r != len(line) {
			t.Fatalf("text double click %d..%d", l, r)
		}
		paint()
		if pixel(x, y) == uintptr(paper.win()) || pixel(x, y) == uintptr(bar.win()) {
			t.Fatal("missing tint", i)
		}
		if i%2 == 0 {
			for yy := int32(0); yy < 40; yy++ {
				for xx := int32(0); xx < 320; xx++ {
					if pixel(xx, yy) != uintptr(bar.win()) {
						t.Fatalf("toolbar changed at %d,%d", xx, yy)
					}
				}
			}
		}
	}
}

func TestInlineCaptionLayerRoundTrip(t *testing.T) {
	host := newTestRichEdit(t)
	list, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("LISTBOX"))), 0, 0x40000000, 0, 0, 240, 160, host, 0, 0, 0)
	if list == 0 {
		t.Fatal(err)
	}
	defer destroyWindow.Call(list)
	a := &app{dpi: 96, mode: idObjectsTab, window: host}
	old := window
	window = a
	defer func() { window = old }()
	v := &documentView{app: a}
	a.view = v
	v.order, v.rotations = []int{1}, []int{0}
	// Hold the asynchronous reader so the test observes the exact request.
	a.thumbnailSwitchDepth = 1
	a.rightAux.panel = auxiliaryLayers
	a.layers.list = list
	a.layers.key.source = 1
	a.layers.model = &pageInventory{}
	normal := &inventoryItem{Kind: "text", Text: 627}
	caption := &inventoryItem{Kind: "text", SelectionGroup: 833}
	a.layers.rows = []layerTreeRow{{id: "627", item: normal}, {id: "833/563/9", item: caption}}
	for i, label := range []string{"Text 5", "Text 9"} {
		if j, _, _ := sendMessage.Call(list, 0x0180, 0, uintptr(unsafe.Pointer(wideString(label)))); int(j) != i {
			t.Fatal("list", j)
		}
	}
	click := func(i uintptr) {
		var box rect
		if r, _, _ := sendMessage.Call(list, 0x0198, i, uintptr(unsafe.Pointer(&box))); int32(r) < 0 {
			t.Fatal("row bounds")
		}
		a.layerMouseAction(40|uintptr((box.top+box.bottom)/2)<<16, false)
	}
	click(0)
	if v.nativeText.next.inventory.text != 627 {
		t.Fatal("wrong standalone text", v.nativeText.next.inventory)
	}
	click(1)
	panel := v.objectProbe.next
	if panel.inventory.object != 833 || v.nativeText.next.source != 0 {
		t.Fatal("wrong group from Layers", panel.inventory)
	}
	v.cancelCanvasSelectionProbe()
	pick := v.canvasPick()
	pick.source, pick.point, pick.mode = 1, textPoint{.15, .85}, textObject
	model := &textPage{Boxes: map[string]searchRect{pick.box: {0, 0, 100, 100}}, Objects: []textRun{{SelectionGroup: 833, Size: 10, Matrix: [6]float64{1, 0, 0, 1}, Glyphs: []textGlyph{{Text: "X", Bounds: searchRect{10, 10, 20, 20}, Origin: textPoint{10, 10}}}}}}
	a.matchTextSelection(v, model, pick)
	canvas := v.objectProbe.next
	if canvas.inventory != panel.inventory {
		t.Fatal("canvas and panel disagree", canvas.inventory, panel.inventory)
	}
	page := objectPage{Boxes: model.Boxes, Objects: []pdfObject{{Token: 833, TextGroup: true, Bounds: searchRect{10, 10, 80, 80}}}}
	a.objects.pick = canvas
	a.objects.items = page.objectsForPick(canvas, 0)
	a.syncLayerSelection()
	if !layerCanvasSelected(caption.selectionObject(), caption.Text, a.layers.objects, a.layers.text) || layerCanvasSelected(normal.selectionObject(), normal.Text, a.layers.objects, a.layers.text) {
		t.Fatal("wrong row highlighted", a.layers.objects, a.layers.text)
	}
}
