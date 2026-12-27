package main

import (
	"testing"
	"unsafe"
)

// Exercise the actual LISTBOX selection used by group shortcuts after a
// disclosure click. Only tree visibility should change.
func TestGroupShortcutScrolledLayerSelection(t *testing.T) {
	parent := newTestRichEdit(t)
	list, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("LISTBOX"))), 0, wsChild, 0, 0, 200, 120, parent, 0, 0, 0)
	if list == 0 {
		t.Fatal(err)
	}
	a := &app{window: parent, dpi: 96, view: &documentView{}}
	old := window
	window = a
	defer func() { window = old }()
	a.view.app = a
	a.scrollPanes = map[uintptr]*scrollPane{list: {handle: list, list: true, lineHeight: 24}}
	p := &a.layers
	p.list = list
	p.horizontal = &panelScrollbar{}
	p.folded = map[string]bool{}
	node := inventoryItem{ID: "selected", Kind: "path"}
	for depth := 16; depth >= 1; depth-- {
		id := "branch" + string(rune('A'+depth))
		node = inventoryItem{ID: id, Kind: "object_group", Children: []inventoryItem{node}, MemberOrder: &layerMemberOrder{Token: depth}}
		p.folded[id] = false
	}
	node.Object = 1
	p.model = &pageInventory{Items: []inventoryItem{node}}
	p.memberSelection = map[string]bool{"selected": true}
	a.rebuildLayerRows(false)
	if len(p.rows) != 18 || p.extent < layerInset(17) {
		t.Fatal(len(p.rows), p.extent)
	}
	sendMessage.Call(list, 0x0186, 17, 0)
	p.horizontal.position = 170
	row := p.rows[16]
	bounds := rect{0, 0, 200, 24}
	if !a.layerBranchHit(row, bounds, 30) || a.layerBranchHit(row, bounds, 48) {
		t.Fatal("shifted hit")
	}
	a.foldLayerRow(row, true)
	if len(p.rows) != 17 || !p.memberSelection["selected"] {
		t.Fatal("fold")
	}
	a.foldLayerRow(row, false)
	if p.selected().id != "selected" || !p.memberSelection["selected"] || p.horizontal.position != 170 {
		t.Fatal("restore", p.selected().id)
	}
}
