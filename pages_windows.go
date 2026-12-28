package main

import (
	"slices"
	"strconv"
	"strings"
	"unsafe"
)

const (
	lbSetSel         = 0x0185
	lbGetSel         = 0x0187
	lbGetSelCount    = 0x0190
	lbGetSelItems    = 0x0191
	lbSetAnchorIndex = 0x019c
	lbGetAnchorIndex = 0x019d
	lbSetCaretIndex  = 0x019e
	lbGetCaretIndex  = 0x019f
)

func (v *documentView) buildPagePanel() {
	a := v.app
	a.beginPropertySection(uiMovePages, 16, uiMovePagesHelp)
	v.moveLabel = a.label("", 16, 42, 298, false)
	a.setUIMessage(v.moveLabel, uiTargetPosition)
	v.moveTarget = a.edit(16, 68, 76, false)
	a.bindUIHelp(v.moveTarget, uiTargetPosition)
	v.moveButton = a.uiTextIconButton(uiMove, idReaderMoveTo, 100, 66, 34)
	v.back = a.uiTextIconButton(uiMoveBefore, idReaderMoveBack, 140, 66, 34)
	v.ahead = a.uiTextIconButton(uiMoveAfter, idReaderMoveAhead, 180, 66, 34)
	a.addPropertyIconHelpRow(104, uiMovePagesHelp, []propertyIconHelpItem{
		{v.moveButton, "i-nav_page_order", uiIconHelpPagesMove},
		{v.back, "i-move_up", uiIconHelpPagesBack},
		{v.ahead, "i-move_down", uiIconHelpPagesAhead},
	})
	a.beginPropertySection(uiRotateAndDelete, 164, uiRotateAndDeleteHelp)
	v.left = a.uiTextIconButton(uiRotateLeft, idReaderRotateLeft, 16, 190, 34)
	v.right = a.uiTextIconButton(uiRotateRight, idReaderRotateRight, 56, 190, 34)
	v.deleteButton = a.uiTextIconButton(uiDeleteSelection, idReaderDeletePages, 96, 190, 44)
	v.undoButton = a.uiTextIconButton(uiUndoChange, idReaderUndo, 146, 190, 34)
	a.addPropertyIconHelpRow(228, uiRotateAndDeleteHelp, []propertyIconHelpItem{
		{v.left, "i-rotate_left", uiIconHelpPagesRotateLeft},
		{v.right, "i-rotate_right", uiIconHelpPagesRotateRight},
		{v.deleteButton, "i-delete", uiIconHelpPagesDelete},
		{v.undoButton, "i-undo", uiIconHelpPagesUndo},
	})
	a.addingSection = 0
	v.save = a.uiTextIconButton(uiSaveEditedCopy, idReaderSave, 16, 288, 298)
	a.primaryButtons[v.save] = true
	a.addPropertyIconHelpRow(326, uiIconHelpPagesSaveDefault, []propertyIconHelpItem{
		{v.save, "i-save_copy", uiIconHelpPagesSave},
	})
	for _,h:=range []uintptr{v.moveButton,v.back,v.ahead,v.left,v.right,v.deleteButton,v.undoButton,v.save} {watchNavigationHover(h)}
}

func (v *documentView) updatePageEditActions(editing bool) {
	selected := len(v.selectedPagePositions())
	editing = editing && selected > 0
	last := len(v.order) - selected + 1
	a := v.app
	message := localizedMessage{key: uiTargetPosition}
	if last > 1 {
		message = localizedMessage{key: uiTargetPositionRange, args: []any{last}}
	}
	if getText(v.moveLabel) != a.uiLocale.formatMessage(message) {
		a.setUIMessage(v.moveLabel, message.key, message.args...)
	}
	setEnabled(v.moveTarget, editing && last > 1)
	setEnabled(v.moveButton, editing && last > 1)
	setEnabled(v.deleteButton, editing && selected < len(v.order))
}

func (v *documentView) selectedPagePositions() []int {
	if v.overview || len(v.pageSelection) > 0 {
		if !validPagePositions(len(v.order),v.pageSelection) { return nil }
		return v.pageSelection
	}
	if v.page<0 || v.page>=len(v.order) { return nil }
	return []int{v.page}
}

func (v *documentView) selectedSourcePages() []int {
	positions := v.selectedPagePositions()
	numbers := make([]int, len(positions))
	for i, position := range positions {
		numbers[i] = v.order[position]
	}
	return numbers
}

func (v *documentView) inPageSelection(index int) bool {
	_, found := slices.BinarySearch(v.selectedPagePositions(), index)
	return found
}

func (v *documentView) resetPageListSelection(anchorOverride ...int) {
	if len(v.order) == 0 {
		return
	}
	selected := v.selectedPagePositions()
	if len(selected) == len(v.order) {
		sendMessage.Call(v.pageList, lbSetSel, 1, ^uintptr(0))
	} else {
		sendMessage.Call(v.pageList, lbSetSel, 0, ^uintptr(0))
		for _, index := range selected {
			sendMessage.Call(v.pageList, lbSetSel, 1, uintptr(index))
		}
	}
	anchor := v.page
	if v.overview {
		anchor = min(max(v.overviewAnchor, 0), len(v.order)-1)
	}
	if len(anchorOverride)>0 { anchor=validPageAnchor(len(v.order),v.page,anchorOverride[0]) }
	sendMessage.Call(v.pageList, lbSetAnchorIndex, uintptr(anchor), 0)
	sendMessage.Call(v.pageList, lbSetCaretIndex, uintptr(v.page), 1)
	if v.pageFeedbackEnabled() { invalidate(v.pageList) }
}

func (v *documentView) syncPageListSelection() {
	if v.overview || len(v.pageSelection) > 0 {
		return
	}
	count, _, _ := sendMessage.Call(v.pageList, lbGetSelCount, 0, 0)
	state, _, _ := sendMessage.Call(v.pageList, lbGetSel, uintptr(v.page), 0)
	if count != 1 || state != 1 {
		v.resetPageListSelection()
	}
}

func (v *documentView) readPageSelection() {
	if !v.ready() {
		return
	}
	count, _, _ := sendMessage.Call(v.pageList, lbGetSelCount, 0, 0)
	caret, _, _ := sendMessage.Call(v.pageList, lbGetCaretIndex, 0, 0)
	index := min(max(int(int32(caret)), 0), len(v.order)-1)
	if v.overview {
		anchor, _, _ := sendMessage.Call(v.pageList, lbGetAnchorIndex, 0, 0)
		v.overviewAnchor = min(max(int(int32(anchor)), 0), len(v.order)-1)
	}
	if count > uintptr(len(v.order)) {
		v.resetPageListSelection()
		return
	}
	var selection []int
	if count > 0 {
		items := make([]int32, int(count))
		read, _, _ := sendMessage.Call(v.pageList, lbGetSelItems, count, uintptr(unsafe.Pointer(&items[0])))
		if read != count {
			v.resetPageListSelection()
			return
		}
		if read > 0 {
			selected := make([]int, read)
			for i, item := range items[:read] {
				selected[i] = int(item)
			}
			slices.Sort(selected)
			if !validPagePositions(len(v.order),selected) {
				v.resetPageListSelection()
				return
			}
			if _, found := slices.BinarySearch(selected, index); !found && !v.overview {
				index = selected[0]
			}
			selection = selected
		}
	}
	v.pageSelection=selection
	if !v.secondary {
		v.app.applyThumbnailScope()
	}
	if v.overview || index != v.page {
		v.gotoPage(index, false)
	} else if !v.secondary {
		v.updateActions()
	}
	if v.pageFeedbackEnabled() { invalidate(v.pageList) }
}

func (v *documentView) selectOnlyPage(index int) {
	if !v.ready() || index<0 || index>=len(v.order) { return }
	v.pageSelection = []int{index}
	if v.overview {
		v.overviewAnchor = index
	}
	if !v.secondary {
		v.app.applyThumbnailScope()
	}
	v.gotoPage(index, false)
	v.resetPageListSelection()
}

func (v *documentView) rememberOrder() {
	v.app.dropRedo(v.app.activeTab)
	v.history = append(v.history, pageEdit{page: v.page, order: slices.Clone(v.order), selection: slices.Clone(v.pageSelection)})
}

func (v *documentView) changePageOrder(order, selection []int, page int) {
	// In the overview the Shift anchor follows the source page when the
	// order changes, rather than silently becoming a different page.
	if v.overview && v.pageFeedbackEnabled() {
		oldAnchor:=validPageAnchor(len(v.order),v.page,v.overviewAnchor)
		newAnchor:=-1
		if oldAnchor>=0 { newAnchor=slices.Index(order,v.order[oldAnchor]) }
		v.overviewAnchor=validPageAnchor(len(order),page,newAnchor)
	}
	v.generation++
	v.order, v.pageSelection = order, selection
	v.page, v.reference = page, page
	if v.bookmarkPanel.selected >= 0 {
		v.showBookmark(v.bookmarkPanel.selected)
	}
	v.updatePageList()
	if v.search.query != "" {
		v.queueSearch(v.search.query)
	}
	v.rebuild(false)
	setText(v.scanReport, "")
	v.updateDocumentInfo()
	v.changedViewport()
	if scope, _ := v.app.scopeControls(); v.app.thumbnailScopes[scope] {
		v.app.applyThumbnailScope()
	}
}

// Use the final, one-based positions in the question, even for downward drops.
// Keep the dialog bounded for very large disjoint selections.
func pageMovePositions(positions []int) string {
	if len(positions) <= 12 || contiguousPages(positions) {
		return pageRanges(pageNumbers(positions))
	}
	return pageRanges(pageNumbers(positions[:5])) + ", …, " + pageRanges(pageNumbers(positions[len(positions)-5:]))
}

func (v *documentView) confirmPageMove(question string) bool {
	return notice(v.app.window, question, 0x134) == 6 // Yes/No, default No
}

func (v *documentView) applyPageMove(order, positions []int, page int, confirm func(string) bool) bool {
	a := v.app
	if len(order) != len(v.order) || len(positions) == 0 || slices.Equal(order, v.order) {
		return false
	}
	tab, generation := a.activeTab, v.generation
	before, selected, current := slices.Clone(v.order), slices.Clone(v.pageSelection), v.page
	valid := func() bool {
		return tab != nil && a.activeTab == tab && a.view == v && !v.secondary && v.ready() &&
			!a.busy && !v.pageDrag.pressed && !a.objects.crop.active && !a.inlineDirty() && v.generation == generation &&
			v.page == current && slices.Equal(v.order, before) && slices.Equal(v.pageSelection, selected)
	}
	if !valid() { return false }
	question := a.uiLocale.formatMessage(localizedMessage{key: uiConfirmPageMove, args: []any{
		len(positions), pageMovePositions(v.selectedPagePositions()), pageMovePositions(positions),
	}})
	// A modal dialog pumps messages. Never apply a stale move or discard redo
	// if the active tab, revision or selection changed while awaiting the answer.
	if !confirm(question) || !valid() { return false }
	// In text and object tools, the old selection belongs to the previous
	// page layout. Clear it only after confirmation, before changing generation.
	v.leaveSelectionPage()
	a.dropRedo(tab)
	v.history = append(v.history, pageEdit{page: current, order: before, selection: selected})
	if len(selected) == 0 { positions = nil } // implicit current page
	v.changePageOrder(order, positions, page)
	a.updateHistoryButtons()
	return true
}

func (v *documentView) moveSelectedPages(first int) bool {
	return v.movePageBlock(first, v.confirmPageMove)
}

func (v *documentView) movePageBlock(first int, confirm func(string) bool) bool {
	selected := v.selectedPagePositions()
	order := placePages(v.order, selected, first)
	if order == nil {
		return false
	}
	positions := make([]int, len(selected))
	for i := range positions { positions[i] = first + i }
	return v.applyPageMove(order, positions, first, confirm)
}

// Group stepping is limited to the primary page-editing mode; other modes
// retain their previous single-page behavior.
func (v *documentView) canStepSelectedPages(step int) bool {
	selected := v.selectedPagePositions()
	if len(selected) != 1 && (v.secondary || v.app.comparisonVisible() || v.app.mode != idPagesTab) {
		return false
	}
	return canStepPages(len(v.order),selected,step)
}

func (v *documentView) stepSelectedPages(step int) {
	if !v.ready() || v.app.busy || !v.canStepSelectedPages(step) { return }
	if selected:=v.selectedPagePositions(); len(selected)==1 {
		v.moveSelectedPages(selected[0]+step)
		return
	}
	order,selection:=stepPages(v.order,v.selectedPagePositions(),step)
	if order==nil { return }
	page:=selection[0]
	if v.inPageSelection(v.page) { page=v.page+step }
	v.applyPageMove(order, selection, page, v.confirmPageMove)
}

func (v *documentView) moveToPosition() {
	if !v.ready() || v.app.busy {
		return
	}
	selected := len(v.selectedPagePositions())
	if selected == 0 {
		return
	}
	limit := len(v.order) - selected + 1
	if limit <= 1 {
		return
	}
	position, err := strconv.Atoi(strings.TrimSpace(getText(v.moveTarget)))
	if err != nil || position < 1 || position > limit {
		notice(v.app.window, v.app.uiLocale.formatMessage(localizedMessage{key: uiTargetPositionError, args: []any{limit}}), 0x30)
		setFocus.Call(v.moveTarget)
		return
	}
	if positions := v.selectedPagePositions(); positions[0] == position-1 && (len(positions) == 1 || contiguousPages(positions)) {
		v.app.reportStatus(v.app.uiText(uiPageMoveUnchanged))
		return
	}
	if v.moveSelectedPages(position - 1) {
		v.app.reportStatus("")
		setFocus.Call(v.app.window)
	}
}

func (v *documentView) deleteSelectedPages() {
	selected := v.selectedPagePositions()
	if !v.ready() || v.app.busy || len(selected) == 0 || len(selected) >= len(v.order) {
		return
	}
	order := make([]int, 0, len(v.order)-len(selected))
	picked := 0
	for index, number := range v.order {
		if picked < len(selected) && selected[picked] == index {
			v.reading.remove(number)
			v.printPreview.remove(number)
			picked++
		} else {
			order = append(order, number)
		}
	}
	v.rememberOrder()
	v.changePageOrder(order, nil, min(selected[0], len(order)-1))
}

// Symbols of the existing page-panel commands. No command or selection
// behavior belongs in this paint-only mapping.
func (v *documentView) pageActionIcon(id int, handle uintptr) string {
	if v == nil || handle == 0 { return "" }
	switch id {
	case idReaderMoveTo:
		if handle == v.moveButton { return "i-nav_page_order" }
	case idReaderMoveBack:
		if handle == v.back { return "i-move_up" }
	case idReaderMoveAhead:
		if handle == v.ahead { return "i-move_down" }
	case idReaderRotateLeft:
		if handle == v.left { return "i-rotate_left" }
	case idReaderRotateRight:
		if handle == v.right { return "i-rotate_right" }
	case idReaderDeletePages:
		if handle == v.deleteButton { return "i-delete" }
	case idReaderUndo:
		if handle == v.undoButton { return "i-undo" }
	case idReaderSave:
		if handle == v.save { return "i-save_copy" }
	}
	return ""
}

func (a *app) drawPageActionIconLabel(item *buttonDraw, ink, background paletteColor) bool {
	symbol := a.view.pageActionIcon(int(item.controlID), item.handle)
	if symbol == "" { return false }
	return a.drawCompactActionIconLabel(item,symbol,ink,background)
}

func (a *app) drawCompactActionIconLabel(item *buttonDraw,symbol string,ink,background paletteColor) bool {
	bounds := item.bounds
	caption := getText(item.handle)
	d := a.scale
	size, gap, pad := d(14), d(6), d(8)
	textWidth := a.captionWidth(caption, a.labelFont)
	width := int(bounds.right-bounds.left)
	// Never sacrifice label legibility in a narrow or localized panel.
	if textWidth+size+gap+2*pad > width || size+2*d(3) > int(bounds.bottom-bounds.top) {
		return false
	}
	x := int(bounds.left)+(width-textWidth-size-gap)/2
	y := int(bounds.top+bounds.bottom)/2-size/2
	drawUIIcon(item.dc, symbol, x, y, size, ink, background)
	bounds.left = int32(x+size+gap)
	bounds.right = int32(x+size+gap+textWidth+2)
	drawText(item.dc, caption, bounds, a.labelFont, ink, 0x8000)
	return true
}
