package main

import (
	"slices"
	"testing"
	"unsafe"
)

// Exercise the actual list capture, insertion boundary, timer and cancellation
// without a PDF renderer or interactive message box.
func TestPageMoveThumbnailTools(t *testing.T) {
	h := newTestRichEdit(t)
	previous := window
	defer func() { window = previous }()
	a := &app{dpi: 96, displayDPI: 96, window: h, activeTab: &documentTab{}, thumbnailSwitchDepth: 1, scrollPanes: map[uintptr]*scrollPane{}}
	window = a
	makeView := func(x int, secondary bool) *documentView {
		v := newDocumentView(a)
		v.secondary = secondary
		list, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("LISTBOX"))), 0, 0x90000000|0x0800|0x0100|0x10|0x2000, uintptr(x), 100, 150, 160, 0, 0, 0, 0)
		if list == 0 {
			t.Fatal(err)
		}
		t.Cleanup(func() { destroyWindow.Call(list) })
		v.pageList, v.thumbnailSidebar = list, list
		v.order = []int{1, 2, 3, 4, 5, 6, 7, 8}
		v.pageSelection = []int{1, 3}
		v.page = 1
		v.rotations = make([]int, 8)
		v.sizes = make([]map[string][2]float64, 8)
		sendMessage.Call(list, 0x01a0, 0, 40)
		sendMessage.Call(list, 0x01a7, 8, 0)
		bar := &panelScrollbar{total: 8, visible: 4}
		bar.apply = func(pos int) { sendMessage.Call(list, 0x0197, uintptr(pos), 0); bar.position = pos }
		a.scrollPanes[list] = &scrollPane{handle: list, list: true, lineHeight: 40, frame: rect{0, 0, 150, 160}, bar: bar}
		return v
	}
	v := makeView(100, false)
	a.view = v
	defer v.endPageDrag()
	pt := func(x, y int) uintptr { return uintptr(uint16(x)) | uintptr(uint16(y))<<16 }
	start := func() {
		t.Helper()
		if !v.pageListMouse(0x0201, 1, pt(20, 50)) || !v.pageDrag.pressed {
			t.Fatal("no capture", a.mode)
		}
		v.pageListMouse(0x0200, 1, pt(20, 53))
		if v.pageDrag.moving {
			t.Fatal("drag below threshold")
		}
	}
	for _, mode := range []int{idPagesTab, idBrowseTab, idTextTab, idObjectsTab, idOCRTab, idProofTab, idSplitTab, idSignTab, idSearchTab, idLayoutAids, idMergeTab, idExportTab, idSaveDocumentAs, idFileDetails} {
		a.mode = mode
		for _, mod := range []uintptr{4, 8, 12} {
			if v.pageListMouse(0x0201, 1|mod, pt(20, 50)) || v.pageDrag.pressed {
				t.Fatal("modifier intercepted", mode)
			}
		}
		start()
		v.pageListMouse(0x0200, 1, pt(20, 150))
		if !v.pageDrag.moving || v.pageDrag.target != v || v.thumbnailDropBoundary() != 4 || !slices.Equal(v.pageDrag.primarySelection, []int{1, 3}) {
			t.Fatal("drop", mode, v.pageDrag.boundary)
		}
		v.pageListMouse(0x0113, thumbnailDragTimer, 0)
		if v.thumbnailDropBoundary() != 5 {
			t.Fatal("edge scroll", mode, v.thumbnailDropBoundary())
		}
		if !a.cancelPageDrag() || v.pageDrag.pressed || v.thumbnailDropBoundary() != -1 || len(v.history) != 0 {
			t.Fatal("cancel", mode)
		}
		a.scrollPanes[v.pageList].bar.apply(0)
	}
	a.mode = idTextTab
	start()
	a.mode = idObjectsTab
	v.pageListMouse(0x0200, 1, pt(20, 110))
	if v.pageDrag.pressed {
		t.Fatal("tool switch")
	}
	a.objects.crop.active = true
	start()
	v.pageListMouse(0x0200, 1, pt(20, 110))
	if v.pageDrag.pressed || !a.objects.crop.active {
		t.Fatal("pending crop")
	}
	a.objects.crop.active = false
	a.mode = idTextTab
	e := &a.textTool.inline
	e.handle = h
	e.frames = []inlineTextFrame{{editable: true, newBounds: &searchRect{}}}
	setText(h, "Draft")
	start()
	v.pageListMouse(0x0200, 1, pt(20, 110))
	if v.pageDrag.pressed || a.inlineValue() != "Draft" {
		t.Fatal("pending edit")
	}
	e.frames = nil
	other := makeView(350, true)
	a.comparison.view = other
	a.comparison.tab = &documentTab{}
	a.comparison.tabs = [2]*documentTab{a.activeTab, a.comparison.tab}
	start()
	v.pageListMouse(0x0200, 1, pt(270, 110))
	if v.pageDrag.target != other || v.pageDrag.boundary != 3 || other.canReorderThumbnails() {
		t.Fatal("comparison copy target")
	}
	v.pageListMouse(0x0200, 1, pt(20, 110))
	if v.pageDrag.target != v {
		t.Fatal("active side reorder")
	}
	v.pageSelection = []int{1}
	v.pageListMouse(0x0202, 0, pt(20, 110))
	if v.pageDrag.pressed || len(v.history) != 0 {
		t.Fatal("stale selection")
	}
}
