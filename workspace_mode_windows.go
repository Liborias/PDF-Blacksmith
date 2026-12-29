package main

const (
	idWorkspaceMode = 19400 + iota
	idPageNotes
)

type readingSelection struct {
	pick textSelection
	value string
	bounds []searchRect
	dim textPoint
}

func (v *documentView) hasReadingSelection() bool {
	s := &v.readingSelection
	return v.app.readOnly && s.value != "" && s.pick.generation == v.generation &&
		s.pick.box == v.box() && v.page >= 0 && v.page < len(v.order) && v.order[v.page] == s.pick.source
}

func (v *documentView) setReadingSelection(pick textSelection, flow textFlow, dim textPoint) {
	v.readingSelection = readingSelection{pick, flow.text, flow.selectionHighlightBounds(), dim}
	v.invalidateCanvas()
}

// idLayerTree shares the numeric ID of idToggleLayoutRulers. Both are editor-only.
func readerAllows(id int) bool {
	switch id {
	case idObjectsTab, idTextTab, idOCRTab, idProofTab, idSignTab, idFileSign,
		idSplitTab, idMergeTab, idPageOrderTool, idPagesTab, idLayoutAids, idExportTab,
		idToggleLayers, idToggleHistoryPanel, idHistoryPanelUndo, idHistoryPanelRedo,
		idHeaderUndo, idHeaderRedo, idHeaderGroup, idHeaderUngroup, idHeaderLasso, idHeaderRectangle,
		idMagnet, idToggleLayoutGrid, idToggleLayoutGuides, idToggleLayoutRulers,
		idReaderRotateLeft, idReaderRotateRight, idReaderMoveBack, idReaderMoveAhead,
		idReaderMoveTo, idReaderDeletePages, idReaderUndo, idBookmarkNew, idBookmarkCurrent,
		idBookmarkApply, idBookmarkUndo, idSplitRun, idSplitImport, idSign, idProofApply, idRun, idOCRRun, idOCRUndo, idObjectGroup, idObjectUngroup:
		return false
	}
	return true
}

func readerAllowsDocument(cmd documentCommand) bool {
	switch cmd {
	case docCopy, docSelectAll, docFind, docZoomIn, docZoomOut, docFitPage,
		docPrevious, docNext, docFullscreen, docSave, docPrint:
		return true
	}
	return false
}

func (a *app) workspaceModeBounds() rect {
	buttons, _ := headerHistoryLayout(a.headerBrand, headerHeight)
	left := buttons[1].right + 9
	return a.area(left, 10, left+126, 40)
}

func (a *app) syncWorkspaceMode() {
	if a.modeSwitch == 0 { return }
	label, hint := uiModeEdit, uiModeReadHint
	if a.readOnly { label, hint = uiModeRead, uiModeEditHint }
	if getText(a.modeSwitch) != a.uiText(label) { setText(a.modeSwitch, a.uiText(label)) }
	if a.tooltipCaptions[a.modeSwitch].label != a.uiText(hint) {
		a.setTooltip(a.modeSwitch, a.uiText(hint))
	}
	setEnabled(a.modeSwitch, !a.busy)
	invalidate(a.modeSwitch)
}

func (a *app) drawWorkspaceMode(item *buttonDraw) bool {
	if a.modeSwitch == 0 || item.handle != a.modeSwitch { return false }
	d, r := a.scale, item.bounds
	body, ink := uiColors["tabIdle"], textColor
	if a.navigationHot(item) { body = uiColors["hover"] }
	if item.state&4 != 0 { ink = disabledColor }
	fillColor(item.dc, r, titleColor)
	rounded(item.dc, r, d(7), body, divider)
	y := (r.top+r.bottom)/2
	track := rect{int32(d(8)),y-int32(d(7)),int32(d(34)),y+int32(d(7))}
	fill, left := mutedColor, d(10)
	if !a.readOnly { fill, left = uiColors["accentStrong"], d(22) }
	rounded(item.dc, track, d(14), fill, fill)
	knob := rect{int32(left),y-int32(d(5)),int32(left+d(10)),y+int32(d(5))}
	rounded(item.dc, knob, d(10), titleColor, titleColor)
	label := r
	label.left, label.right = int32(d(38)), r.right-int32(d(4))
	drawText(item.dc, getText(item.handle), label, a.normalFont, ink, 1|0x8000)
	if item.state&16 != 0 { a.drawFocus(item.dc,r) }
	return true
}

func (a *app) switchWorkspaceMode() {
	if a.busy || a.view == nil { return }
	if !a.readOnly && a.saveInlineBeforeToolChange(a.switchWorkspaceMode) { return }
	a.cancelPageDrag()
	a.cancelNativeGuide()
	a.cancelObjectGesture()
	a.cancelCanvasSelections()
	a.cancelCanvasSelectionProbes()
	a.view.cancelCanvasContentMove()
	a.hideFileMenu(false)
	a.hideViewHover()
	a.inlineFileOpen, a.inlineViewOpen = false, false
	a.readOnly = !a.readOnly
	a.readerSelect = a.readOnly
	for _, v := range []*documentView{a.view, a.comparison.view} {
		if v != nil {
			v.readingSelection = readingSelection{}
			v.invalidateCanvas()
		}
	}
	if a.readOnly && (!readerAllows(a.mode) || !readerAllows(a.tool) || a.layoutAids.temporary) {
		a.activate(idBrowseTab)
	}
	a.updateActions()
	a.layout()
	setFocus.Call(a.window)
}

func (a *app) readPageNotes() {
	v := a.focusedDocumentView()
	if a.busy || !v.ready() || v.page < 0 || v.page >= len(v.order) { return }
	if a.saveInlineBefore(a.readPageNotes) { return }
	if !v.sourceUnchanged() { a.report(a.uiText(uiReadNotesFailed)); return }
	req := v.request("reader_notes")
	req.View.Page = v.order[v.page]
	a.run(req)
}
