package main

const (
	idWorkspaceMode = 19400
	idPageNotes = idDividerSnap + 1
	idWorkspaceEdit = idPageNotes + 1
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
	right:=int32(a.windowButtonStart-a.scale(22))
	return rect{right-int32(a.scale(194)),int32(a.scale(10)),right,int32(a.scale(40))}
}

func (a *app) syncWorkspaceMode() {
	for i,h:=range []uintptr{a.modeSwitch,a.editModeButton} {
		if h==0 { continue }
		label,hint:=uiModeRead,uiModeReadHint
		if i==1 { label,hint=uiModeEdit,uiModeEditHint }
		if getText(h)!=a.uiText(label) { setText(h,a.uiText(label)) }
		if a.tooltipCaptions[h].label!=a.uiText(hint) { a.setTooltip(h,a.uiText(hint)) }
		setEnabled(h,!a.busy)
		invalidate(h)
	}
}

func (a *app) drawWorkspaceMode(item *buttonDraw) bool {
	if item.handle==0 || item.handle!=a.modeSwitch && item.handle!=a.editModeButton { return false }
	r:=item.bounds
	body,ink,edge:=uiColors["tabIdle"],textColor,divider
	if a.navigationHot(item) { body=uiColors["hover"] }
	if (item.handle==a.modeSwitch)==a.readOnly { body,ink,edge=uiColors["selected"],selectionColor,selectionColor }
	if item.state&4!=0 { ink=disabledColor }
	fillColor(item.dc,r,titleColor)
	rounded(item.dc,r,a.scale(6),body,edge)
	drawText(item.dc,getText(item.handle),r,a.normalFont,ink,1|0x8000)
	if item.state&16!=0 { a.drawFocus(item.dc,r) }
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
	a.dismissLayoutAids()
	a.readOnly = !a.readOnly
	a.readerSelect = a.readOnly
	for _, v := range []*documentView{a.view, a.comparison.view} {
		if v != nil {
			v.readingSelection = readingSelection{}
			if v.ready() && v.rulerReservationChanged() { v.resize(v.readerArea) }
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
