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

func TestLayerOrderFrontDivider(t *testing.T) {
	parent := newTestRichEdit(t)
	list, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("LISTBOX"))), 0, wsChild, 0, 0, 200, 140, parent, 0, 0, 0)
	if list == 0 {
		t.Fatal(err)
	}
	a := &app{window: parent, dpi: 96, mode: idObjectsTab, view: &documentView{generation: 4}, activeTab: &documentTab{}}
	old := window
	window = a
	defer func() { window = old }()
	v, p := a.view, &a.layers
	v.app = a
	v.order, v.rotations = []int{1}, []int{0}
	a.scrollPanes = map[uintptr]*scrollPane{list: {handle: list, list: true, lineHeight: 24}}
	a.rightAux.panel = auxiliaryLayers
	p.list, p.horizontal = list, &panelScrollbar{}
	p.key = layerPageKey{a.activeTab, 1, 4}
	p.folded = map[string]bool{}
	before := []inventoryItem{{ID: "2", Kind: "object_group", Object: 2}, {ID: "6", Kind: "text", Text: 6}, {ID: "7", Kind: "text", Text: 7}}
	after := []inventoryItem{{ID: "3", Kind: "text", Text: 3}, {ID: "4", Kind: "text", Text: 4}, {ID: "10", Kind: "object_group", Object: 10}}
	p.model = &pageInventory{Items: before}
	a.rebuildLayerRows(false)
	sendMessage.Call(list, 0x0186, 3, 0)
	rows := []layerTreeRow{p.selected()}
	if source, edit := a.layerOrderSelection(list); source != 1 || edit.Token != 2 || layerOrderStep(0x21, false, true, false) != 2 {
		t.Fatal(source, edit)
	}
	var header rect
	sendMessage.Call(list, 0x0198, 0, uintptr(unsafe.Pointer(&header)))
	for _, y := range []int32{header.bottom - 1, header.bottom} {
		location := uintptr(y)<<16 | 20
		if drop, _ := a.layerDropAt(rows, location); drop != (layerGroupDrop{"7", -1}) {
			t.Fatal(y, drop)
		}
		v.workingPages = map[int]map[inventoryTarget]workingItemState{1: {{text: 7}: workLocked}}
		if drop, _ := a.layerDropAt(rows, location); drop.id != "" {
			t.Fatal(drop)
		}
		v.workingPages = nil
	}
	history := &layerMemberEdit{before: layerMemberLocation{token: 2}, after: layerMemberLocation{token: 10}}
	for _, forward := range []bool{true, false, true} {
		p.model.Items = before
		first, selected := "7", "2"
		if forward {
			p.model.Items = after
			first, selected = "10", "10"
		}
		a.restoreOrderedLayerMember(history, forward)
		if p.rows[1].id != first || p.selected().id != selected {
			t.Fatal(forward, p.rows[1].id, p.selected().id)
		}
	}
}
