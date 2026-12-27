package main

import (
	"testing"
	"unsafe"
)

func TestGroupShortcutToolbarPair(t *testing.T) {
	parent := newTestRichEdit(t)
	button := func() uintptr {
		h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("BUTTON"))), 0, wsChild, 0, 0, 34, 32, parent, 0, 0, 0)
		if h == 0 {
			t.Fatal(err)
		}
		return h
	}
	a := &app{window: parent, mode: idObjectsTab, view: &documentView{generation: 3}}
	previous := window
	window = a
	defer func() { window = previous }()
	v, e := a.view, &a.objects
	v.app = a
	v.order, v.rotations = []int{1}, []int{0}
	e.group, e.ungroup = button(), button()
	for i, b := range headerButtons {
		if b.id != idHeaderGroup && b.id != idHeaderUngroup {
			continue
		}
		if b.menu || headerToolbarGroup(b.id) != headerToolbarGroup(idHeaderLasso) {
			t.Fatal(b)
		}
		if b.id == idHeaderGroup && (b.symbol != groupSymbol || b.shortcut != "Ctrl+G" || headerButtons[i+1].id != idHeaderUngroup) {
			t.Fatal(b)
		}
		if b.id == idHeaderUngroup && (b.symbol != ungroupSymbol || b.shortcut != "Ctrl+U") {
			t.Fatal(b)
		}
		a.commandBar.controls = append(a.commandBar.controls, commandBarControl{b, button()})
	}
	if len(a.commandBar.controls) != 2 {
		t.Fatal("group pair")
	}
	check := func(want int) {
		t.Helper()
		a.syncGroupButtons()
		for id, handles := range map[int][]uintptr{
			idObjectGroup:   {e.group, a.headerControl(idHeaderGroup)},
			idObjectUngroup: {e.ungroup, a.headerControl(idHeaderUngroup)},
		} {
			for _, h := range handles {
				enabled, _, _ := user32.NewProc("IsWindowEnabled").Call(h)
				if h == 0 || (enabled != 0) != (id == want) {
					t.Fatalf("id %d enabled %d want command %d", id, enabled, want)
				}
			}
		}
	}
	check(0)
	e.page = &objectPage{}
	e.source = 1
	e.pick = textSelection{source: 1, generation: 3, box: v.box()}
	e.items = []pdfObject{{Token: 11}, {Token: 22}}
	e.selected = e.items[0]
	check(idObjectGroup)
	a.busy = true
	check(0)
	a.busy = false
	e.crop.active = true
	check(0)
	e.crop.active = false
	v.workingPages = map[int]map[inventoryTarget]workingItemState{1: {{object: 22}: workLocked}}
	check(0)
	v.workingPages = nil
	e.items[1].Kind = "widget"
	check(0)
	e.items = e.items[:1]
	check(0)
	e.items[0].ObjectGroup = true
	e.selected = e.items[0]
	check(idObjectUngroup)
	e.pick.generation--
	check(0)
	for width := 0; width < 700; width++ {
		ids := []int{idHeaderGroup, idHeaderUngroup, idHeaderPointer}
		p := planHeaderToolbar(width, ids, ids[:2], ids[2:], 30, 4, 27, 2, 78, 112, 145, 76)
		p.keepGroupPairTogether()
		if p.hidden[idHeaderGroup] != p.hidden[idHeaderUngroup] || p.used < 0 || p.used > width {
			t.Fatal(width, p)
		}
	}
}
