package main

import (
	"slices"
	"testing"
)

func TestOverviewDragBlock(t *testing.T) {
	v := newPageMoveTestView(t)
	a := v.app
	a.mode = idBrowseTab
	v.readerArea = rect{40, 60, 654, 670}
	v.viewport = v.readerArea
	v.overview = true
	v.overviewAnchor = 1
	v.rebuildOverview()
	defer v.endPageDrag()
	if v.overviewGrid.columns != 3 {
		t.Fatal(v.overviewGrid)
	}
	b := v.overviewBounds()
	pt := func(i int, after bool) point {
		x, y := v.overviewGrid.card(i)
		if after {
			x += v.overviewGrid.cardWidth - 4
		} else {
			x += 4
		}
		return point{b.left + int32(x), b.top + int32(y+10-v.overviewScroll)}
	}
	start := func(i int) {
		t.Helper()
		pos := pt(i, false)
		if !v.overviewPointer(0x201, pos.x, pos.y) || !v.pageDrag.overview {
			t.Fatal("press", i)
		}
	}
	calls := 0
	accept := false
	confirm := func(q string) bool {
		calls++
		if v.pageDrag.pressed {
			t.Fatal("capture still active")
		}
		return accept
	}
	send := func(msg uint32, pos point) {
		t.Helper()
		param := uintptr(uint16(pos.x)) | uintptr(uint16(pos.y))<<16
		if !v.overviewDragMessage(msg, 0, param, confirm) {
			t.Fatal("uncaught pointer", msg)
		}
	}
	start(1)
	send(0x200, pt(2, true))
	endLine := v.pageDrag.overviewLine
	if v.pageDrag.boundary != 3 || endLine.right <= endLine.left || !slices.Equal(v.pageSelection, []int{1, 3, 4}) {
		t.Fatal("row end")
	}
	send(0x200, pt(3, false))
	if v.pageDrag.boundary != 3 || v.pageDrag.overviewLine.top <= endLine.top {
		t.Fatal("row start")
	}
	if !a.handleInput(&winMessage{window: a.window, message: 0x100, wParam: 0x1b}) || v.pageDrag.pressed || calls != 0 {
		t.Fatal("escape")
	}
	start(1)
	send(0x200, pt(5, true))
	send(0x202, point{-1, -2})
	if v.pageDrag.pressed || calls != 0 {
		t.Fatal("outside")
	}
	start(1)
	send(0x200, pt(5, true))
	v.overviewDragMessage(0x215, 0, 0, confirm)
	if v.pageDrag.pressed || calls != 0 {
		t.Fatal("lost capture")
	}
	start(1)
	send(0x200, pt(5, true))
	send(0x202, pt(5, true))
	if calls != 1 || len(v.history) != 0 || !slices.Equal(v.order, v.savedOrder) || len(a.activeTab.redo) != 1 {
		t.Fatal("decline")
	}
	accept = true
	start(1)
	send(0x200, pt(5, true))
	send(0x202, pt(5, true))
	if calls != 2 || len(v.history) != 1 || !slices.Equal(v.order, []int{6, 4, 5, 3, 1, 2}) || !slices.Equal(v.pageSelection, []int{3, 4, 5}) || !v.overview {
		t.Fatal("move", v.order, v.pageSelection)
	}
	a.doDocumentCommand(v, docUndo, false)
	if !slices.Equal(v.order, v.savedOrder) || !slices.Equal(v.pageSelection, []int{1, 3, 4}) || !v.overview {
		t.Fatal("undo")
	}
	a.doDocumentCommand(v, docRedo, false)
	if !slices.Equal(v.order, []int{6, 4, 5, 3, 1, 2}) || !v.overview {
		t.Fatal("redo")
	}
	start(4)
	send(0x202, pt(4, false))
	if calls != 2 || !slices.Equal(v.pageSelection, []int{4}) {
		t.Fatal("single click")
	}
	start(2)
	send(0x200, pt(0, false))
	send(0x202, pt(0, false))
	if calls != 3 || !slices.Equal(v.pageSelection, []int{0}) || v.order[0] != 5 {
		t.Fatal("single drag")
	}
}

func TestOverviewDragScroll(t *testing.T) {
	v := newPageMoveTestView(t)
	v.viewport = rect{30, 60, 460, 410}
	v.overview = true
	v.rebuildOverview()
	defer v.endPageDrag()
	b := v.overviewBounds()
	pos := point{b.left + 220, b.top + 40}
	v.beginOverviewDrag(1, pos)
	move := func(y int32) {
		param := uintptr(uint16(pos.x)) | uintptr(uint16(y))<<16
		v.overviewDragMessage(0x200, 0, param, nil)
		for range 30 {
			v.overviewDragMessage(0x113, overviewDragTimer, 0, nil)
		}
	}
	move(b.bottom - 1)
	if v.overviewScroll <= 0 || v.overviewScroll != v.overviewGrid.height-int(b.bottom-b.top) || v.pageDrag.boundary < 4 {
		t.Fatal("scroll down", v.overviewScroll, v.pageDrag.boundary)
	}
	move(b.top)
	if v.overviewScroll != 0 || v.pageDrag.boundary > 2 {
		t.Fatal("scroll up")
	}
}
