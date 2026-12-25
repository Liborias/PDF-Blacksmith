package main

import (
	"runtime"
	"testing"
	"unsafe"
)

func TestHeaderToolbarHand(t *testing.T) {
	a := &app{documentTools: true, uiLocale: uiCzech, mode: idObjectsTab}
	v := &documentView{app: a, viewport: rect{10, 10, 410, 310}}
	a.view = v
	a.objects.mode = 2 // lasso
	var hand commandBarButton
	for i, button := range headerButtons {
		if button.id != idHeaderHand {
			continue
		}
		if hand.id != 0 || i < 2 || i+1 == len(headerButtons) ||
			headerButtons[i-2].id != idHeaderPointer || headerButtons[i-1].id != idHeaderTextCursor || headerButtons[i+1].id != idHeaderRectangle ||
			headerToolbarGroup(button.id) != headerToolbarGroup(idHeaderPointer) || button.menu {
			t.Fatal("expected a single hand button between the text cursor and rectangle")
		}
		hand = button
	}
	if hand.symbol != "i-hand" || a.commandBarCaption(hand) != "Dlaň – posouvat dokument tažením" {
		t.Fatal("wrong hand icon or action")
	}
	if a.canUseHeaderSelection() {
		t.Fatal("hand available without a document")
	}
	v.order = []int{1}
	if v.handAt(20, 20) {
		t.Fatal("hand enabled by default")
	}
	a.setHandTool(true)
	if !v.handAt(10, 10) || v.handAt(9, 10) || v.handAt(410, 310) ||
		a.commandBarCaption(hand) != "Vypnout dlaň (Esc)" {
		t.Fatal("wrong viewport hit test or toggle caption")
	}
	for _, flag := range []*bool{&a.busy, &a.full, &v.invalidSource, &v.overview} {
		*flag = true
		if v.handAt(20, 20) || a.canUseHeaderSelection() {
			t.Fatal("hand owns unavailable reader")
		}
		*flag = false
	}
	a.setHandTool(false)
	if mode, area := v.canvasRegionMode(); !area || mode != textLasso || v.handAt(20, 20) {
		t.Fatal("hand changed the previous tool")
	}
}

func TestHeaderToolbarHandPan(t *testing.T) {
	// Use a hidden system window so SetCapture and ReleaseCapture run on
	// the same Windows thread without starting PDFium or opening a file.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("STATIC"))), 0,
		0x80000000, 0, 0, 420, 320, 0, 0, 0, 0)
	if h == 0 {
		t.Fatal(err)
	}
	defer destroyWindow.Call(h)
	a := &app{window: h, documentTools: true, dpi: 144, mode: idTextTab, canvasTextCursor: true}
	v := &documentView{app: a, viewport: rect{20, 20, 420, 320}}
	a.view = v
	v.order, v.path, v.zoom, v.continuous = []int{1, 2}, "test.pdf", 2, true
	v.spread = layoutPages([]pageSize{{400, 300}, {400, 300}}, 0, true, v.zoom, 0)
	v.rulerStrips = rulerStripLayout{visible: true, corner: searchRect{0, 0, 20, 20}}
	v.mixed.pick.source = 1
	a.setHeaderSelection(idHeaderHand)
	pos := uintptr(200 | 180<<16)
	captured := func() bool {
		owner, _, _ := user32.NewProc("GetCapture").Call()
		return owner == h
	}
	if !a.pointer(0x0201, pos) || !a.handDragging() || !captured() {
		t.Fatal("left press did not capture")
	}
	if !a.pointer(0x0202, pos) || a.handDragging() || captured() || v.mixed.pick.source != 1 {
		t.Fatal("click changed selection or kept capture")
	}
	if !a.pointer(0x0203, pos) || !a.handDragging() || v.selection.active() {
		t.Fatal("double click started a selection")
	}
	v.moveViewportDrag(120, 80)
	if v.scrollX != 80 || v.scrollY != 100 || v.page != 0 {
		t.Fatal("pan must follow pointer pixels at any zoom", v.scrollX, v.scrollY)
	}
	v.moveViewportDrag(-700, -1000)
	if v.scrollX != 400 || v.scrollY != 900 || v.page != 1 || v.zoom != 2 {
		t.Fatal("continuous pan or lower clamp failed", v.scrollX, v.scrollY, v.page)
	}
	v.moveViewportDrag(200, 180)
	if v.scrollX != 0 || v.scrollY != 0 || v.page != 0 {
		t.Fatal("upper clamp failed")
	}
	up := winMessage{window: h, message: 0x0202, lParam: 5 | 5<<16}
	a.layoutAids.temporary, a.layoutAids.revision = true, 1
	if a.layoutAidsOutsideClick(&up) != 0 || a.handleInput(&up) || !a.pointer(up.message, up.lParam) || captured() {
		t.Fatal("ruler corner intercepted pan release")
	}
	a.layoutAids.temporary = false
	for _, msg := range []uint32{0x001f, 0x0215} {
		a.pointer(0x0201, pos)
		if msg == 0x0215 {
			user32.NewProc("ReleaseCapture").Call()
		}
		a.pointer(msg, 0)
		if a.handDragging() || captured() || !a.commandBar.hand {
			t.Fatal("cancellation lost tool or retained capture", msg)
		}
	}
	a.pointer(0x0201, pos)
	if !a.handleInput(&winMessage{window: h, message: 0x0100, wParam: 0x1b}) ||
		v.dragging || captured() || a.commandBar.hand || !a.canvasTextCursor || v.mixed.pick.source != 1 {
		t.Fatal("Escape did not restore the previous cursor and selection")
	}
}
