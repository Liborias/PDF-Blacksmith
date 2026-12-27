package main

import (
	"slices"
	"testing"
	"unsafe"
)

func TestGroupShortcutLayerOrder(t *testing.T) {
	parent := newTestRichEdit(t)
	list, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("LISTBOX"))), 0, wsChild, 0, 0, 160, 140, parent, 0, 0, 0)
	if list == 0 {
		t.Fatal(err)
	}
	a := &app{window: parent, mode: idObjectsTab, view: &documentView{generation: 4}}
	previous := window
	window = a
	defer func() { window = previous }()
	v, p, e := a.view, &a.layers, &a.objects
	v.app = a
	v.order, v.rotations = []int{1}, []int{0}
	p.list = list
	p.key = layerPageKey{a.activeTab, 1, 4}
	p.model = &pageInventory{}
	p.rows = []layerTreeRow{
		{id: "9/7", rootObject: 9, item: &inventoryItem{Kind: "path", MemberOrder: &layerMemberOrder{Token: 7}}},
		{id: "9/2", rootObject: 9, item: &inventoryItem{Kind: "path", MemberOrder: &layerMemberOrder{Token: 2}}},
	}
	for _, r := range p.rows {
		sendMessage.Call(list, 0x0180, 0, uintptr(unsafe.Pointer(wideString(r.id))))
	}
	sendMessage.Call(list, 0x0186, 0, 0)
	p.memberSelection = map[string]bool{"9/2": true, "9/7": true}
	source, edit := a.layerOrderSelection(list)
	if source != 1 || edit.OrderGroup != 9 || edit.OrderGroupPath != "9" || edit.Token != 7 || edit.RetainSelection || !slices.Equal(edit.Tokens, []int{2, 7}) {
		t.Fatal(edit)
	}
	reject := func(h uintptr) {
		t.Helper()
		if _, edit := a.layerOrderSelection(h); len(edit.Tokens) != 0 {
			t.Fatal(edit)
		}
	}
	v.workingPages = map[int]map[inventoryTarget]workingItemState{1: {{object: 9}: workLocked}}
	reject(list)
	p.key.generation--
	v.workingPages = nil
	reject(list)
	reject(parent)
	e.page = &objectPage{}
	e.source = 1
	e.pick = textSelection{source: 1, generation: 4, box: v.box()}
	e.items = []pdfObject{{Token: 11}, {Token: 22}}
	source, edit = a.layerOrderSelection(parent)
	if source != 1 || edit.Token != 11 || !edit.RetainSelection || !slices.Equal(edit.Tokens, []int{11, 22}) {
		t.Fatal(edit)
	}
	reject(0)
	reject(parent + 123)
	a.textTool.inline.visible = true
	reject(parent)
	a.textTool.inline.visible = false
	v.workingPages = map[int]map[inventoryTarget]workingItemState{1: {{object: 22}: workHidden}}
	reject(parent)
	v.workingPages = nil
	e.pick.generation--
	reject(parent)
}
