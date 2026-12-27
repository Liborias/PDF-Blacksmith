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

func TestGroupShortcutDropTargets(t *testing.T) {
	parent := newTestRichEdit(t)
	list, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("LISTBOX"))), 0, wsChild, 0, 0, 200, 170, parent, 0, 0, 0)
	if list == 0 {
		t.Fatal(err)
	}
	a := &app{window: parent, dpi: 96, view: &documentView{}}
	a.view.app = a
	a.view.order = []int{1}
	p := &a.layers
	p.list = list
	p.key.source = 1
	group := layerTreeRow{id: "9", item: &inventoryItem{Object: 9, Kind: "object_group"}, branch: true}
	child := layerTreeRow{id: "9/2", rootObject: 9, item: &inventoryItem{Kind: "path", MemberOrder: &layerMemberOrder{Token: 2}}}
	path := layerTreeRow{id: "5", item: &inventoryItem{Kind: "path", Object: 5}}
	txt := layerTreeRow{id: "3", item: &inventoryItem{Kind: "text", Text: 3}}
	p.rows = []layerTreeRow{group, child, path, txt}
	for _, row := range p.rows {
		sendMessage.Call(list, 0x0180, 0, uintptr(unsafe.Pointer(wideString(row.id))))
	}
	check := func(src layerTreeRow, index, percent, edge int, want bool) {
		t.Helper()
		var b rect
		sendMessage.Call(list, 0x0198, uintptr(index), uintptr(unsafe.Pointer(&b)))
		y := b.top + int32(percent)*(b.bottom-b.top)/100
		rows, ok := a.layerDragRows(src)
		if !ok || len(rows) != 1 {
			t.Fatal("drag", src.id)
		}
		drop, _ := a.layerDropAt(rows, 50|uintptr(y)<<16)
		if (drop.id != "") != want || want && (drop.edge != edge || drop.id != p.rows[index].id) {
			t.Fatalf("drop %s on %d: %+v", src.id, index, drop)
		}
	}
	check(path, 0, 5, -1, true)
	check(path, 0, 50, 0, true)
	check(path, 0, 95, 1, true)
	check(group, 1, 25, 0, false)
	check(group, 2, 70, 1, true)
	check(child, 0, 10, -1, true)
	check(txt, 2, 25, -1, true)
	a.view.workingPages = map[int]map[inventoryTarget]workingItemState{1: {{object: 5}: workLocked}}
	check(txt, 0, 10, 0, false)
}
