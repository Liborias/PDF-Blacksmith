package main

func (a *app) layerOrderKey(msg *winMessage) bool {
	if msg.wParam != 0x21 && msg.wParam != 0x22 {
		return false
	}
	step := layerOrderStep(msg.wParam, keyDown(0x11), keyDown(0x10), keyDown(0x12))
	if step == 0 {
		return false
	}
	source, edit := a.layerOrderSelection(msg.window)
	if source == 0 {
		return false
	}
	if msg.lParam&(1<<30) == 0 && !a.busy && len(edit.Tokens) != 0 {
		edit.OrderStep = step
		a.runObjectEdit(source, edit)
	}
	return true
}

// A positive source with no tokens consumes the chord for a protected selection.
func (a *app) layerOrderSelection(focus uintptr) (int, objectEditRequest) {
	v, p := a.view, &a.layers
	var empty objectEditRequest
	if focus == 0 || (focus != a.window && focus != p.list) || v == nil || !v.ready() ||
		v.page < 0 || v.page >= len(v.order) || a.full || v.overview || a.focusedDocumentView() != v ||
		a.textTool.inline.visible || a.textTool.inline.loading || a.objects.crop.active || a.objects.pressed ||
		v.selection.active() || v.contentMove.pick.source != 0 || v.regionText != nil ||
		p.drag.source.id != "" || p.pressedBranch != "" || v.objectProbe.next.source != 0 ||
		v.objectProbe.flight.source != 0 || v.nativeText.next.source != 0 || v.nativeText.flight.source != 0 {
		return 0, empty
	}
	source := v.order[v.page]
	if source < 1 || source > len(v.rotations) {
		return 0, empty
	}
	edit := objectEditRequest{Operation: "move_layers", RetainSelection: true}
	if focus == p.list {
		if p.key != (layerPageKey{a.activeTab, source, v.generation}) || p.model == nil || p.model.Limited {
			return 0, empty
		}
		row := p.selected()
		if row.dragToken() <= 0 {
			return 0, empty
		}
		rows, ok := a.layerDragRows(row)
		if !ok || len(rows) == 0 {
			return source, empty
		}
		edit.Token, edit.OrderGroup = row.dragToken(), row.rootObject
		edit.OrderGroupPath = parentLayerRowID(row.id)
		edit.RetainSelection = row.rootObject == 0
		for _, r := range rows {
			edit.Tokens = append(edit.Tokens, r.dragToken())
		}
		return source, edit
	}
	if a.canvasTextCursor || a.layoutAids.temporary || a.commandBar.hand ||
		(a.mode != idObjectsTab && a.mode != idTextTab) {
		return 0, empty
	}
	s := v.captureCanvasSelection()
	if s.pick.source != source || s.pick.generation != v.generation || s.pick.box != v.box() {
		return 0, empty
	}
	items, model, glyphs := s.objects, s.text, s.flow.glyphs()
	if s.mixed.pick.source != 0 {
		items, model, glyphs = s.mixed.items, s.mixed.text, s.mixed.glyphs
	} else if len(items) != 0 && (s.page == nil || a.objects.source != source) {
		return 0, empty
	}
	states := v.workingPages[source]
	for _, item := range items {
		if item.Token <= 0 || item.Kind == "widget" || states[inventoryTarget{object: item.Token}] != 0 {
			return source, empty
		}
		edit.Tokens = append(edit.Tokens, item.Token)
	}
	if len(glyphs) != 0 {
		if len(completeGroupText(model, glyphs)) == 0 {
			return 0, empty
		}
		seen := make(map[int]bool)
		for _, glyph := range glyphs {
			run := model.Objects[glyph.run]
			if run.SelectionGroup != 0 || run.GroupOwner != 0 || states[inventoryTarget{text: run.BlockToken}] != 0 {
				return source, empty
			}
			if !seen[run.BlockToken] {
				edit.Tokens = append(edit.Tokens, run.BlockToken)
				seen[run.BlockToken] = true
			}
		}
	}
	if len(edit.Tokens) == 0 {
		return 0, empty
	}
	edit.Token = edit.Tokens[0]
	return source, edit
}
