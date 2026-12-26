package main

import (
	"math"
	"testing"
)

func TestInlineReaderPan(t *testing.T) {
	h := newTestRichEdit(t)
	a := &app{window: h, dpi: 144, displayDPI: 192, mode: idTextTab, canvasTextCursor: true, documentTools: true}
	v := &documentView{app: a, viewport: rect{20, 20, 820, 620}}
	a.view = v
	v.order = []int{1}
	v.zoom = readingPresetScale(3200, a.displayDPI)
	v.spread = layoutPage(pageSize{595, 842}, 0, v.zoom, 27)
	v.mixed.pick.source = 1
	space := winMessage{window: h, message: 0x100, wParam: 32}
	field := space
	field.window = h + 1
	if a.readerPanInput(&field) {
		t.Fatal("intercepted space in text field")
	}
	if !a.readerPanInput(&space) || !a.readerPanInput(&space) || !a.readerPanPointer(0x201, 300|250<<16) || a.pan.owner != v {
		t.Fatal("capture")
	}
	a.pan.move(160, 150)
	space.message = 0x101
	if !a.readerPanInput(&space) || !a.readerPanInput(&winMessage{window: h, message: 0x202}) || a.pan.owner != nil || v.scrollX != 140 || v.scrollY != 100 || v.mixed.pick.source != 1 || a.commandBar.hand || !a.canvasTextCursor {
		t.Fatal("temporary hand changed previous mode or scrolled twice")
	}
	v2 := &documentView{app: a, secondary: true, viewport: rect{830, 20, 1630, 620}}
	v2.order = []int{1}
	v2.zoom, v2.spread = v.zoom, v.spread
	a.comparison.tabs[0] = &documentTab{}
	a.comparison.view = v2
	for _, target := range []*documentView{v, v2} {
		target.scrollX, target.scrollY = 0, 0
		for _, track := range target.readerTracks() {
			if track.travel <= 0 {
				t.Fatal("missing thumb")
			}
			x, y := track.thumb.left+1, track.thumb.top+1
			if !a.readerPanPointer(0x201, uintptr(x)|uintptr(y)<<16) || a.pan.owner != target {
				t.Fatal("wrong owner")
			}
			a.pan.move(x+track.travel, y+track.travel)
			got := target.scrollX
			if track.vertical {
				got = target.scrollY
			}
			if math.Abs(got-track.end) > .001 {
				t.Fatal("end", got, track.end)
			}
			a.pan.move(x, y)
			a.readerPanPointer(0x202, 0)
			if target.scrollX != 0 || target.scrollY != 0 || a.pan.owner != nil {
				t.Fatal("start")
			}
		}
		target.spread = layoutPage(pageSize{200, 200}, 0, 1, 16)
		if target.readerTracks() != ([2]readerTrack{}) {
			t.Fatal("bars on small page")
		}
	}
}
