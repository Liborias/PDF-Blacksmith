package main

import (
	"testing"
	"unsafe"
)

func TestInlineStepPointerBoundary(t *testing.T) {
	for _, dpi := range []int{96, 120, 144, 192} {
		a := app{dpi: dpi}
		b := rect{0, 0, 180, 40}
		r := a.stepArea(b)
		for _, y := range []int32{3, 32} {
			if !contains(r, r.left, y) || contains(r, r.left-1, y) || !contains(r, 179, y) || contains(r, 180, y) {
				t.Fatal(dpi, r)
			}
		}
	}
}

func TestInlinePanAcrossTools(t *testing.T) {
	host := newTestRichEdit(t)
	child, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("EDIT"))), 0, wsChild, 0, 0, 200, 40, host, 0, 0, 0)
	if child == 0 {
		t.Fatal(err)
	}
	a := &app{window: host, dpi: 96}
	v := &documentView{app: a, viewport: rect{10, 10, 510, 410}}
	v.order = []int{1}
	a.view = v
	a.textTool.inline.handle = child
	pt := point{140, 110}
	user32.NewProc("ClientToScreen").Call(host, uintptr(unsafe.Pointer(&pt)))
	for _, mode := range []int{idBrowseTab, idTextTab, idObjectsTab, idOCRTab} {
		a.mode = mode
		key := winMessage{window: child, message: 0x100, wParam: 32, x: pt.x, y: pt.y}
		if !a.readerPanInput(&key) || a.pan.pendingEdit != child {
			t.Fatal("arm", mode)
		}
		if !a.readerPanInput(&winMessage{window: child, message: 0x201, x: pt.x, y: pt.y}) || a.pan.owner != v || a.pan.pendingEdit != 0 {
			t.Fatal("capture", mode)
		}
		if !a.readerPanInput(&winMessage{window: host, message: 0x202}) {
			t.Fatal("release")
		}
		key.message = 0x101
		if !a.readerPanInput(&key) || a.pan.space != nil || a.pan.owner != nil || a.mode != mode {
			t.Fatal("restore", mode)
		}
	}
}

func TestGroupShortcutRevealLayer(t *testing.T) {
	host := newTestRichEdit(t)
	list, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("LISTBOX"))), 0, wsChild, 0, 0, 230, 110, host, 0, 0, 0)
	if list == 0 {
		t.Fatal(err)
	}
	a := &app{window: host, dpi: 96, view: &documentView{}}
	old := window
	window = a
	defer func() { window = old }()
	p := &a.layers
	p.list = list
	pane := &scrollPane{handle: list, list: true, shown: true, lineHeight: 24, frame: rect{0, 0, 230, 110}, bar: &panelScrollbar{handle: host}}
	a.scrollPanes = map[uintptr]*scrollPane{list: pane}
	for i := 1; i <= 80; i++ {
		p.rows = append(p.rows, layerTreeRow{item: &inventoryItem{Object: i, TextGroup: i == 64}})
		sendMessage.Call(list, 0x180, 0, uintptr(unsafe.Pointer(wideString("row"))))
	}
	p.objects = map[int]bool{64: true}
	a.revealCanvasLayer(nil, nil)
	_, n, top := pane.lines()
	if top > 63 || top+n <= 63 {
		t.Fatal("group", top, n)
	}
	before := p.objects
	p.objects = map[int]bool{64: true, 65: true}
	a.revealCanvasLayer(before, nil)
	if _, _, next := pane.lines(); next != top {
		t.Fatal("unnecessary jump", top, next)
	}
	p.objects[3] = true
	a.revealCanvasLayer(map[int]bool{64: true, 65: true}, nil)
	if _, _, next := pane.lines(); next > 2 || next+n <= 2 {
		t.Fatal("new member", next)
	}
}
