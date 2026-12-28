package main

import (
	"slices"
	"strings"
	"testing"
)

func newPageMoveTestView(t *testing.T) *documentView {
	t.Helper()
	h := newTestRichEdit(t)
	previous := window
	t.Cleanup(func() { window = previous })
	tab := &documentTab{button: h, redo: []documentContent{{page: 9}}}
	a := &app{dpi: 96, displayDPI: 96, window: h, activeTab: tab, thumbnailSwitchDepth: 1, mode: idPagesTab, documentTools: true, uiLocale: uiCzech}
	window = a
	v := newDocumentView(a)
	v.overviewBar = &panelScrollbar{}
	a.checkedOptions = make(map[uintptr]bool)
	a.view = v
	a.comparison.view = newDocumentView(a)
	a.scrollPanes = map[uintptr]*scrollPane{0: {bar: &panelScrollbar{}}}
	v.bookmarkPanel.selected = -1
	v.path = "source.pdf"
	v.order = []int{6, 3, 4, 1, 2, 5}
	v.savedOrder = slices.Clone(v.order)
	v.rotations = make([]int, 6)
	v.savedRotations = make([]int, 6)
	for range v.order {
		v.sizes = append(v.sizes, map[string][2]float64{"crop": {200, 200}})
	}
	v.pageSelection = []int{1, 3, 4}
	v.page = 3
	return v
}

func TestPageMoveHistory(t *testing.T) {
	v := newPageMoveTestView(t)
	a, tab := v.app, v.app.activeTab
	calls := 0
	cancel := func(q string) bool {
		calls++
		for _, part := range []string{"Počet stran: 3", "Nynější pozice: 2, 4–5", "Výsledné pozice: 4–6"} {
			if !strings.Contains(q, part) {
				t.Fatal(q)
			}
		}
		return false
	}
	if v.movePageBlock(3, cancel) || calls != 1 || len(tab.redo) != 1 || len(v.history) != 0 || !slices.Equal(v.order, v.savedOrder) {
		t.Fatal("cancel")
	}
	if v.movePageBlock(3, func(string) bool { v.generation++; return true }) || len(tab.redo) != 1 || len(v.history) != 0 {
		t.Fatal("revision changed")
	}
	if v.movePageBlock(3, func(string) bool { a.activeTab = &documentTab{}; return true }) || len(tab.redo) != 1 || len(v.history) != 0 {
		t.Fatal("tab changed")
	}
	a.activeTab = tab
	if !v.movePageBlock(3, func(string) bool { return true }) {
		t.Fatal("move")
	}
	check := func() {
		t.Helper()
		if len(v.history) != 1 || len(tab.redo) != 0 || !slices.Equal(v.order, []int{6, 4, 5, 3, 1, 2}) || !slices.Equal(v.pageSelection, []int{3, 4, 5}) || v.page != 3 {
			t.Fatalf("move %v / %v / %d", v.order, v.pageSelection, v.page)
		}
	}
	check()
	if v.movePageBlock(3, func(string) bool { t.Fatal("unchanged prompt"); return true }) {
		t.Fatal("unchanged")
	}
	a.doDocumentCommand(v, docUndo, false)
	if len(v.history) != 0 || len(tab.redo) != 1 || !slices.Equal(v.order, v.savedOrder) || !slices.Equal(v.pageSelection, []int{1, 3, 4}) || v.page != 3 {
		t.Fatal("undo")
	}
	a.doDocumentCommand(v, docRedo, false)
	check()
}

func TestPageMovePositionSummary(t *testing.T) {
	positions := make([]int, 10000)
	for i := range positions {
		positions[i] = 2 * i
	}
	if got := pageMovePositions(positions); len(got) > 90 || !strings.Contains(got, "…") || !strings.HasSuffix(got, "19999") {
		t.Fatal(got)
	}
	for i := range positions {
		positions[i] = i
	}
	if got := pageMovePositions(positions); got != "1–10000" {
		t.Fatal(got)
	}
}
