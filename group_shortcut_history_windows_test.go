package main

import "testing"

func TestGroupShortcutMoveAndHistory(t *testing.T) {
	move := canvasContentMove{tokens: []int{17}, box: searchRect{0, 0, 96, 64}, pick: textSelection{point: textPoint{.5, .5}}, bounds: []searchRect{{.25, .25, .75, .75}}}
	for rotation, want := range map[int]textPoint{0: {12, 8}, 90: {-12, 8}, 180: {-12, -8}, 270: {12, -8}} {
		move.rotation = rotation
		edit, _ := move.editAt(textPoint{.625, .375})
		if edit.Operation != "move" || len(edit.Tokens) != 1 || edit.Tokens[0] != 17 || edit.Delta != want {
			t.Fatalf("rotation %d: %+v", rotation, edit)
		}
	}
	// Each page-local draft has its own one-entry history pointing at the prior version.
	versions := []documentContent{{path: "source.pdf", order: []int{1}, rotations: []int{0}}}
	for _, name := range []string{"group.pdf", "moved.pdf", "split.pdf"} {
		previous := &versions[len(versions)-1]
		next := *previous
		next.draft = name
		next.history = []pageEdit{{draftBase: previous, draftAction: "object_edit", changedPages: []int{1}}}
		versions = append(versions, next)
	}
	a := &app{view: &documentView{}, activeTab: &documentTab{}}
	for current := range versions {
		a.view.documentContent = versions[current]
		a.activeTab.redo = nil
		for i := len(versions) - 1; i > current; i-- {
			a.activeTab.redo = append(a.activeTab.redo, versions[i])
		}
		rows := a.documentHistoryRows()
		if len(rows) != 4 || rows[current].state != historyCurrent {
			t.Fatalf("cursor %d: %+v", current, rows)
		}
		for i, row := range rows {
			if i > 0 && row.step != (historyStep{kind: historyObjectEdit, affectedPages: 1}) || (row.state == historyRedoable) != (i > current) {
				t.Fatalf("row %d: %+v", i, row)
			}
		}
		if current < 3 && !a.view.isVersion(*a.activeTab.redo[len(a.activeTab.redo)-1].history[0].draftBase) {
			t.Fatal("redo base", current)
		}
	}
}
