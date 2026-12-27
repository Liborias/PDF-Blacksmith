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

func TestGroupShortcutWholeObjects(t *testing.T) {
	t.Run("MultipartCaption", checkMultipartCaptionSelection)
	parent := newTestRichEdit(t)
	a := &app{window: parent, mode: idTextTab, view: &documentView{generation: 3}}
	old := window
	window = a
	t.Cleanup(func() { window = old })
	v := a.view
	v.app = a
	v.order, v.rotations = []int{1}, []int{0}
	pick := textSelection{source: 1, generation: 3, box: "crop"}
	model := &textPage{Objects: []textRun{{BlockToken: 11, Editable: true, Glyphs: make([]textGlyph, 2)}, {BlockToken: 22, Editable: true, Glyphs: make([]textGlyph, 1)}}}
	gs := []layoutGlyph{{}, {index: 1}, {run: 1}}
	a.textTool.pick, a.textTool.model = pick, model
	a.textTool.flow = textFlow{text: "abc", paragraphs: [][]textLine{{{glyphs: gs}}}}
	if p := a.textGroupAction(false); p == nil || len(p.selection) != 2 || p.edit.Operation != "group_objects" {
		t.Fatal("text group")
	}
	for _, bad := range [][]layoutGlyph{gs[1:], {gs[0], gs[0], gs[2]}, {{run: 4}}, {{index: -1}}} {
		if completeGroupText(model, bad) != nil {
			t.Fatal("invalid glyphs accepted")
		}
	}
	v.mixed = mixedCanvasSelection{pick: pick, text: model, glyphs: gs[:2], items: []pdfObject{{Token: 33}}}
	if p := a.textGroupAction(false); p == nil || len(p.selection) != 1 || len(p.edit.Tokens) != 1 || p.edit.Tokens[0] != 33 {
		t.Fatal("mixed group")
	}
	model.Objects[0].Block = &storedTextBlock{ID: 1}
	model.Objects[1].Block = model.Objects[0].Block
	if a.textGroupAction(false) != nil {
		t.Fatal("partial stored block")
	}
	model.Objects[1].Block = nil
	v.workingPages = map[int]map[inventoryTarget]workingItemState{1: {{text: 11}: workLocked}}
	if a.textGroupAction(false) != nil {
		t.Fatal("locked text")
	}
	v.workingPages = nil
	list, _, _ := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("LISTBOX"))), 0, wsChild, 0, 0, 100, 100, parent, 903, 0, 0)
	a.layers.list = list
	a.layers.key = layerPageKey{a.activeTab, 1, 3}
	row := &inventoryItem{Object: 33}
	a.layers.rows = []layerTreeRow{{item: row}}
	sendMessage.Call(list, 0x0180, 0, uintptr(unsafe.Pointer(wideString("shape"))))
	sendMessage.Call(list, 0x0186, 0, 0)
	if a.textGroupAction(true) == nil {
		t.Fatal("mixed layer")
	}
	// A transparency caption can be selected as glyphs, via the parent
	// layer, or by a rectangle containing both representations.
	a.mode = idObjectsTab
	caption := &textPage{Objects: []textRun{{GroupOwner: 71, Glyphs: make([]textGlyph, 2)}}}
	for _, withForm := range []bool{false, true} {
		v.mixed.text = caption
		v.mixed.items = []pdfObject{{Token: 33}}
		if withForm {
			v.mixed.items = append(v.mixed.items, pdfObject{Token: 71, Caption: true})
		}
		for _, target := range []int{33, 71} {
			row.Object = target
			for _, layer := range []bool{false, true} {
				plan := a.textGroupAction(layer)
				if !plan.matchesGroupCommand(idObjectGroup) || plan.matchesGroupCommand(idObjectUngroup) || plan.edit.Grouping != "caption" || len(plan.edit.Tokens) != 2 || len(plan.selection) != 1 || plan.selection[0].Token != 71 || (withForm && plan.selection[0].Glyphs != nil || !withForm && len(plan.selection[0].Glyphs) != 2) {
					t.Fatalf("caption plan %+v", plan)
				}
			}
		}
	}
	v.workingPages = map[int]map[inventoryTarget]workingItemState{1: {{object: 71}: workLocked}}
	if a.textGroupAction(false) != nil || a.textGroupAction(true) != nil {
		t.Fatal("locked caption")
	}
	v.workingPages = nil
	v.mixed = mixedCanvasSelection{}
	a.objects.page = &objectPage{}
	a.objects.pick = pick
	a.objects.items = []pdfObject{{Token: 33}, {Token: 71, Caption: true}}
	if plan := a.textGroupAction(true); !plan.matchesGroupCommand(idObjectGroup) || plan.selection[0].Glyphs != nil {
		t.Fatal("form selected from layers")
	}
	a.objects.page = nil
	row.Object = 44
	if a.textGroupAction(true) != nil {
		t.Fatal("unrelated layer")
	}
	v.mixed = mixedCanvasSelection{}
	a.mode = idObjectsTab
	a.objects.pick = pick
	a.objects.items = []pdfObject{{Token: 44, TextGroup: true}}
	row.TextGroup = true
	if a.textGroupAction(false) != nil {
		t.Fatal("object selection without a loaded page")
	}
	a.objects.page = &objectPage{}
	for _, layer := range []bool{false, true} {
		if p := a.textGroupAction(layer); p == nil || p.edit.Operation != "ungroup_objects" || p.edit.Token != 44 {
			t.Fatal("split", layer)
		}
	}
	v.generation++
	if a.textGroupAction(false) != nil || a.textGroupAction(true) != nil {
		t.Fatal("stale revision")
	}
}

func checkMultipartCaptionSelection(t *testing.T) {
	model := &textPage{Objects: []textRun{
		{GroupOwner: 71, Glyphs: make([]textGlyph, 2)},
		{GroupOwner: 72, Glyphs: make([]textGlyph, 5)},
		{GroupOwner: 71, Glyphs: make([]textGlyph, 1)},
	}}
	gs := []layoutGlyph{{run: 2, index: 0}, {run: 0, index: 1}, {run: 0, index: 0}}
	parts, ok := captionMembers(model, gs, nil)
	if !ok || len(parts) != 1 || len(parts[0].Glyphs) != 3 || parts[0].Glyphs[0] != 2 || parts[0].Glyphs[2] != 0 {
		t.Fatalf("caption indices %+v", parts)
	}
	parts, ok = captionMembers(model, gs[:1], []pdfObject{{Token: 71, Caption: true}})
	if !ok || len(parts) != 1 || parts[0].Glyphs != nil {
		t.Fatalf("whole parent %+v", parts)
	}
}
