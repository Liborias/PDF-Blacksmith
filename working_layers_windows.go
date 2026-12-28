package main

import (
	"maps"
	"slices"
	"unsafe"
)

type workingItemState uint8

const (
	workHidden workingItemState = 1 << iota
	workLocked
)

func (node *inventoryItem) workingActions() workingItemState {
	if node == nil {
		return 0
	}
	if node.Object != 0 {
		return workHidden | workLocked
	}
	if node.Text != 0 {
		return workLocked
	}
	return 0
}

func (node *inventoryItem) workingTarget() inventoryTarget {
	return inventoryTarget{node.Object, node.Text}
}

func (v *documentView) applyWorkingView(req *request) {
	if req.View == nil {
		return
	}
	states := v.workingPages[req.View.Page]
	switch req.Action {
	case "screen", "thumbnail", "object_drag_preview", "object_crop_motion_preview", "text_background":
		for target, state := range states {
			if state&workHidden != 0 {
				req.View.HiddenObjects = append(req.View.HiddenObjects, target.object)
			}
		}
		slices.Sort(req.View.HiddenObjects)
	case "object_probe", "text_probe":
		for target := range states {
			if target.object != 0 {
				req.View.BlockedObjects = append(req.View.BlockedObjects, target.object)
			}
			if target.text != 0 {
				req.View.BlockedText = append(req.View.BlockedText, target.text)
			}
		}
	}
}

func (a *app) workingRowState(row layerTreeRow) workingItemState {
	if row.item == nil {
		return 0
	}
	return a.view.workingPages[a.layers.key.source][row.item.workingTarget()]
}

func (a *app) layerWorkMenu(row layerTreeRow, at point) {
	var commands []func()
	var items []popupItem
	var icons []string
	state := a.workingRowState(row)
	for _, option := range []struct {
		action   workingItemState
		on, off  uiMessage
		disabled bool
	}{{workHidden, uiWorkingHideItem, uiWorkingShowItem, a.view.proofMode()},
		{workLocked, uiWorkingLockItem, uiWorkingUnlockItem, false}} {
		if row.item.workingActions()&option.action == 0 {
			continue
		}
		label := option.on
		if state&option.action != 0 {
			label = option.off
		}
		commands = append(commands, func() { a.toggleWorkingLayer(row, option.action) })
		items = append(items, popupItem{label: a.uiText(label), disabled: option.disabled || a.busy})
	}
	if member := row.orderMember(); member != nil {
		blocked := !a.canOrderLayerMember(row)
		if row.item.Kind == "object_group" && a.layerSubgroupPlan(row) == nil {
			items = append(items, popupItem{label: a.uiText(uiUngroupObjects), disabled: blocked})
			commands = append(commands, func() { a.editLayerMember(row, idObjectUngroup) })
		}
		for _, option := range []struct {
			id int
			label uiMessage
		}{
			{idObjectOrderFront, uiObjectOrderFront}, {idObjectOrderBack, uiObjectOrderBack},
			{idObjectToFront, uiObjectToFront}, {idObjectToBack, uiObjectToBack},
		} {
			canStep := a.memberCanStep(row, memberOrderStep(option.id))
			items = append(items, popupItem{label: a.uiText(option.label), disabled: blocked || !canStep})
			commands = append(commands, func() { a.editLayerMember(row, option.id) })
		}
		items = append(items, popupItem{separator: true},
			popupItem{label: a.uiText(uiExtractGroupMember), disabled: blocked || !member.Extractable})
		commands = append(commands, nil, func() { a.editLayerMember(row, idObjectExtractGroupMember) })
	}
	for _, target := range a.layerInsertionTargets(row) {
		label := uiInsertIntoGroupAbove
		if target.paintToken() < row.paintToken() {
			label = uiInsertIntoGroupBelow
		}
		items = append(items, popupItem{label: a.uiText(label), disabled: !a.canInsertLayerMember(row, target)})
		commands = append(commands, func() { a.insertLayerMember(row, target) })
	}
	if node := row.item; node != nil && node.Object != 0 && node.Kind != "widget" {
		if len(items) > 0 {
			items = append(items, popupItem{separator: true})
			commands = append(commands, nil)
		}
		e := &a.objects
		selectedHere := a.mode == idObjectsTab && e.source == a.layers.key.source && e.pick.generation == a.view.generation
		inSelection := selectedHere && slices.ContainsFunc(e.items, func(item pdfObject) bool { return item.Token == node.Object })
		blocked := state != 0 || a.busy || a.full || a.view.overview || e.crop.active
		for _, option := range []struct {
			id int
			label uiMessage
			disabled bool
		}{
			{idObjectOrderFront, uiObjectOrderFront, inSelection && len(e.items) == 1 && e.selected.FrontNeighbor == 0},
			{idObjectOrderBack, uiObjectOrderBack, inSelection && len(e.items) == 1 && e.selected.BackNeighbor == 0},
			{idObjectToFront, uiObjectToFront, inSelection && len(e.items) == 1 && e.selected.FrontNeighbor == 0},
			{idObjectToBack, uiObjectToBack, inSelection && len(e.items) == 1 && e.selected.BackNeighbor == 0},
			{idObjectGroup, uiGroupObjects, !inSelection || !e.canGroup()},
			{idObjectUngroup, uiUngroupObjects, node.Kind != "object_group"},
		} {
            if (option.id==idObjectGroup || option.id==idObjectUngroup) && a.textGroupAction(true)!=nil {continue}
			items = append(items, popupItem{label: a.uiText(option.label), disabled: blocked || option.disabled})
			commands = append(commands, func() { a.layerObjectCommand(row, option.id) })
		}
		if node.Kind == "object_group" {
			items = append(items, popupItem{label: a.uiText(uiRenameObjectGroup), disabled: blocked},
				popupItem{label: a.uiText(uiDeleteObjectGroup), disabled: blocked})
			commands = append(commands, func() { a.layerObjectCommand(row, idObjectRenameGroup) },
				func() { a.layerObjectCommand(row, idObjectDeleteGroup) })
			icons = make([]string, len(items))
			icons[len(icons)-1] = "i-delete"
		}
	}
	if len(items) > 0 {
		user32.NewProc("ClientToScreen").Call(a.layers.list, uintptr(unsafe.Pointer(&at)))
		width := 205
		for _, item := range items {
			width = max(width, (96*a.captionWidth(item.label, a.normalFont)+a.dpi-1)/a.dpi+36)
		}
		if index := a.groupPopup(a.view, true, at, width, items, icons...); index >= 0 && commands[index] != nil {
			commands[index]()
		}
	}
}

func (a *app) layerObjectCommand(row layerTreeRow, action int) {
	v := a.view
	key := a.layers.key
	if a.busy || a.full || v.overview || !v.ready() || a.objects.crop.active ||
		key.tab != a.activeTab || key.generation != v.generation || key.source != v.order[v.page] ||
		row.item == nil || row.item.Object == 0 || a.workingRowState(row) != 0 {
		return
	}
	if action == idObjectGroup {
		a.editObjectGroup(action)
		return
	}
	pick := v.canvasPick()
	pick.source, pick.mode, pick.inventory = key.source, textObject, inventoryTarget{object: row.item.Object}
	pick.automatic, pick.change, pick.layerObjectAction = true, replaceSelection, action
	v.dispatchCanvasSelection(pick)
}

func (a *app) toggleWorkingLayer(row layerTreeRow, action workingItemState) {
	v, key := a.view, a.layers.key
	if a.busy || !v.ready() || key.tab != a.activeTab || key.generation != v.generation ||
		v.order[v.page] != key.source || row.item.workingActions()&action == 0 || (action == workHidden && v.proofMode()) {
		return
	}
	if a.saveInlineBefore(func() {
		if a.layers.key == key {
			a.toggleWorkingLayer(row, action)
		}
	}) {
		return
	}

	pages := maps.Clone(v.workingPages)
	if pages == nil {
		pages = make(map[int]map[inventoryTarget]workingItemState)
	}
	items := maps.Clone(pages[key.source])
	if items == nil {
		items = make(map[inventoryTarget]workingItemState)
	}
	target := row.item.workingTarget()
	if state := items[target] ^ action; state != 0 {
		items[target] = state
	} else {
		delete(items, target)
	}
	if len(items) == 0 {
		delete(pages, key.source)
	} else {
		pages[key.source] = items
	}
	v.workingPages = pages

	// A queued hit or a selection-history step must not resurrect protected items.
	v.cancelCanvasContentMove()
	v.cancelCanvasSelection()
	v.clearCanvasContent()
	a.clearTextSelection()
	a.clearObjectSelection()
	v.nativeText, v.objectProbe = textProbeState{}, objectProbeState{}
	v.selectionHistory = canvasSelectionHistory{}
	v.generation++
	a.layers.key.generation = v.generation
	if action == workHidden {
		v.thumbnails.remove(key.source)
		v.invalidateReadingPage(key.source, nil)
		invalidate(v.pageList)
	}
	a.rebuildLayerRows(true)
	a.updateHistoryButtons()
	v.changedViewport()
}

func (v *documentView) workingTokens(page int) []int {
	var tokens []int
	for target := range v.workingPages[page] {
		if target.object != 0 {
			tokens = append(tokens, target.object)
		} else {
			tokens = append(tokens, target.text)
		}
	}
	return tokens
}

func (v *documentView) remapWorkingPages(changed []int, remap map[int]int) map[int]map[inventoryTarget]workingItemState {
	pages := maps.Clone(v.workingPages)
	for _, page := range changed {
		items := make(map[inventoryTarget]workingItemState)
		for target, state := range pages[page] {
			mapped := inventoryTarget{remap[target.object], remap[target.text]}
			if mapped != (inventoryTarget{}) {
				items[mapped] = state
			}
		}
		if len(items) == 0 {
			delete(pages, page)
		} else {
			pages[page] = items
		}
	}
	return pages
}

func (v *documentView) restoreWorkingPages(next map[int]map[inventoryTarget]workingItemState, changed []int) {
	if len(v.workingPages) == 0 && len(next) == 0 {
		return
	}
	pages := maps.Clone(v.workingPages)
	if pages == nil {
		pages = make(map[int]map[inventoryTarget]workingItemState)
	}
	for _, page := range changed {
		if !maps.Equal(pages[page], next[page]) {
			v.thumbnails.remove(page)
			v.invalidateReadingPage(page, nil)
		}
		if len(next[page]) == 0 {
			delete(pages, page)
		} else {
			pages[page] = next[page]
		}
	}
	v.workingPages = pages
}
