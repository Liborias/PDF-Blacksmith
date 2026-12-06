package main

import "slices"

type movedCanvasSelection struct {
	PagePosition int   `json:"page_position"`
	TextTokens   []int `json:"text_tokens"`
	ObjectTokens []int `json:"object_tokens"`
}

type canvasNudgeState struct {
	pick   textSelection
	queued textPoint // Display-axis displacement in physical PDF points.
}

func (v *documentView) canvasNudgeKey(key uintptr) bool {
	var step textPoint
	switch key {
	case 0x25:
		step[0] = -1
	case 0x26:
		step[1] = -1
	case 0x27:
		step[0] = 1
	case 0x28:
		step[1] = 1
	default:
		return false
	}
	a := v.app
	if v.secondary || a.full || a.canvasTextCursor || a.layoutAids.temporary || !v.ready() ||
		(a.mode != idTextTab && a.mode != idObjectsTab) ||
		keyDown(0x10) || keyDown(0x11) || keyDown(0x12) || keyDown(0x20) {
		return false
	}
	if _, region := v.canvasRegionMode(); region || a.textTool.mode == textFrame && a.mode == idTextTab ||
		a.objects.crop.active || v.selection.active() || v.contentMove.pick.source != 0 || a.objects.pressed {
		return false
	}
	if pending := v.canvasNudge; pending != nil && pending.pick.generation == v.generation &&
		pending.pick.tool == a.mode {
		if _, source := v.textSheetAt(0, 0, pending.pick.source); source != 0 {
			pending.queued[0] += step[0]
			pending.queued[1] += step[1]
			return true
		}
	}
	return v.startCanvasNudge(step)
}

func (v *documentView) startCanvasNudge(step textPoint) bool {
	a := v.app
	if a.busy || step == (textPoint{}) {
		return false
	}
	pick := v.canvasPick()
	for _, selected := range []textSelection{v.mixed.pick, a.textTool.pick, a.objects.pick} {
		pick.source = selected.source
		if !pick.sameCanvasPage(selected) {
			continue
		}
		if _, source := v.textSheetAt(0, 0, pick.source); source == 0 {
			continue
		}
		pick.point = textPoint{.5, .5}
		move := canvasContentMove{pick: pick}
		v.resolveCanvasContentMove(&move)
		if len(move.text) == 0 && len(move.tokens) == 0 {
			continue
		}
		offset, ok := selectionNudgeOffset(step, move.box, move.rotation, move.unit)
		if !ok {
			return false
		}
		target := textPoint{pick.point[0] + offset[0], pick.point[1] + offset[1]}
		edit, area := move.editAt(target)
		edit.Operation, edit.RetainSelection = "move_selection", true
		req := v.request("object_edit")
		req.View.Page, req.View.Rotation = pick.source, v.rotations[pick.source-1]
		req.ObjectEdit, req.TextSelection = &edit, move.text
		v.cancelCanvasSelectionProbe()
		a.runDamagedDraft(req, a.uiText(uiMovingSelection), 0, &pageDamage{pick.source, pick.box, area})
		if a.busy {
			v.canvasNudge = &canvasNudgeState{pick: pick}
		}
		return true
	}
	return false
}

func (v *documentView) restoreEditedCanvasSelection(moved *movedCanvasSelection, queued textPoint) {
	if moved == nil || moved.PagePosition < 0 || moved.PagePosition >= len(v.order) ||
		len(moved.TextTokens)+len(moved.ObjectTokens) == 0 {
		return
	}
	pick := v.canvasPick()
	pick.source, pick.mode, pick.moved = v.order[moved.PagePosition], textBlock, moved
	v.canvasNudge = &canvasNudgeState{pick: pick, queued: queued}
	if len(moved.TextTokens) != 0 {
		v.requestNativeText(pick)
	} else {
		v.requestObjects(pick)
	}
}

func (v *documentView) finishCanvasNudge(pick textSelection, text *textPage, page *objectPage) {
	pending, moved := v.canvasNudge, pick.moved
	v.regionText, v.canvasNudge = nil, nil
	if pending == nil || moved == nil || !pick.sameCanvasPage(pending.pick) {
		return
	}
	var glyphs []layoutGlyph
	var items []pdfObject
	var dim textPoint
	var rotation int
	var foundText, foundObjects int
	if text != nil {
		wanted := make(map[int]bool, len(moved.TextTokens))
		for _, token := range moved.TextTokens {
			wanted[token] = false
		}
		glyphs, dim, rotation = v.nativeTextGeometry(text, pick)
		glyphs = slices.DeleteFunc(glyphs, func(glyph layoutGlyph) bool {
			token := text.Objects[glyph.run].BlockToken
			found, selected := wanted[token]
			if selected && !found {
				wanted[token] = true
				foundText++
			}
			return !selected
		})
	}
	if page != nil {
		wanted := make(map[int]bool, len(moved.ObjectTokens))
		for _, token := range moved.ObjectTokens {
			wanted[token] = true
		}
		for _, item := range page.Objects {
			if wanted[item.Token] {
				items = append(items, item)
			}
		}
		foundObjects = len(items)
	}

	a := v.app
	flow := layoutText(glyphs)
	switch {
	case flow.text != "" && len(items) != 0:
		pick.moved = nil
		v.applyMixedSelection(text, page, pick, glyphs, items, flow, dim)
	case flow.text != "":
		var stored *storedTextBlock
		if block := text.Objects[glyphs[0].run].Block; block != nil {
			if blockFlow, blockState := storedBlockFlow(text, slices.Clone(glyphs), block.ID, rotation); blockState != nil &&
				len(blockFlow.glyphs()) == len(glyphs) {
				flow, stored = blockFlow, blockState
			}
		}
		a.applyTextSelection(v, text, pick, flow, stored, dim, rotation)
		a.textTool.pick.moved = nil
	case len(items) != 0:
		if a.mode != idObjectsTab {
			a.activate(idObjectsTab)
		}
		pick.tool, pick.moved = a.mode, nil
		v.applyObjectSelection(page, pick, items)
	}
	// A buffered key must never move a different or incomplete selection.
	if foundText == len(moved.TextTokens) && foundObjects == len(moved.ObjectTokens) {
		if focus, _, _ := user32.NewProc("GetFocus").Call(); focus == a.window {
			v.startCanvasNudge(pending.queued)
		}
	}
}
