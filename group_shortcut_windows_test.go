package main

import (
	"testing"
	"unsafe"
)

func TestGroupShortcutContext(t *testing.T) {
	parent := newTestRichEdit(t)
	child := func(kind string, id uintptr) uintptr {
		h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString(kind))), 0, wsChild, 0, 0, 100, 100, parent, id, 0, 0)
		if h == 0 {
			t.Fatal(err)
		}
		return h
	}
	group, ungroup, list := child("BUTTON", 901), child("BUTTON", 902), child("LISTBOX", 903)
	a := &app{window: parent, mode: idObjectsTab, view: &documentView{generation: 3}}
	old := window
	window = a
	t.Cleanup(func() { window = old })
	v, e := a.view, &a.objects
	v.app = a
	v.order, v.rotations = []int{1}, []int{0}
	e.page = &objectPage{}
	e.source = 1
	e.pick = textSelection{source: 1, generation: 3, box: "crop"}
	e.items = []pdfObject{{Token: 11}, {Token: 22}}
	e.selected = e.items[0]
	a.layers.list = list
	a.layers.key = layerPageKey{a.activeTab, 1, 3}
	a.layers.rows = []layerTreeRow{{item: &inventoryItem{Object: 22}}}
	sendMessage.Call(list, 0x0180, 0, uintptr(unsafe.Pointer(wideString("shape"))))
	sendMessage.Call(list, 0x0186, 0, 0)
	msg := winMessage{window: parent, wParam: 'G'}
	check := func(want int) {
		t.Helper()
		if got := a.groupShortcutID(&msg); got != want {
			t.Fatalf("got %d, want %d", got, want)
		}
	}
	check(0)
	a.panelItems = map[int][]panelItem{idObjectsTab: {{handle: group}, {handle: ungroup}}}
	a.uiLabels = map[uintptr]uiMessage{group: groupButtonKey, ungroup: ungroupButtonKey}
	check(901)
	setEnabled(group, false)
	check(0)
	setEnabled(group, true)
	msg.lParam = 1 << 30
	check(0)
	msg.lParam = 0
	msg.window = list
	check(901)
	a.layers.rows[0].item.Object = 33
	check(0)
	a.layers.rows[0].item.Object = 11
	a.layers.key.generation++
	check(0)
	a.layers.key.generation--
	v.mixed.pick.source = 1
	check(0)
	v.mixed.pick.source = 0
	v.workingPages = map[int]map[inventoryTarget]workingItemState{1: {{object: 22}: workLocked}}
	check(0)
	v.workingPages[1][inventoryTarget{object: 22}] = workHidden
	check(0)
	v.workingPages = nil
	e.items[1].Kind = "widget"
	check(0)
	e.items = e.items[:1]
	check(0)
	msg.wParam = 'U'
	check(902)
	msg.window = parent
	check(902)
	msg.window = child("EDIT", 904)
	check(0)
	msg.window = parent
	a.textTool.inline.visible = true
	check(0)
	a.textTool.inline.visible = false
	a.mode = idTextTab
	check(0)
	if inlineShortcuts[documentShortcut{'U', false}] != docUnderline {
		t.Fatal("Ctrl+U lost underline")
	}
}
