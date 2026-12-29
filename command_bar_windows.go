package main

import (
 "fmt"
 "unsafe"
)

const (
	commandBarHeight = 38
	workspaceTop     = headerHeight + commandBarHeight
)

const (
	idHeaderFile = 570 + iota
	idHeaderView
	idHeaderTools
	idHeaderEdit
	idHeaderForms
	idHeaderHelp
	idHeaderHelpIcon
	idHeaderFlow
	idHeaderFitPage
	idHeaderFitWidth
	idHeaderSave
	idHeaderSettings
	idHeaderThemeMode
	idHeaderActualSize
	idHeaderOverview
	idHeaderPointer
	idHeaderRectangle
	idHeaderLasso
	idHeaderZoomPercent
	idHeaderPreviousPage
	idHeaderPageCount
	idHeaderNextPage
	idHeaderCollapseDocks
	idHeaderHand
	idHeaderTextCursor
	idHeaderGroup
	idHeaderUngroup
	idHeaderHome
)

type commandBarButton struct {
	id               int
	label            uiMessage
	symbol, shortcut string
	menu             bool
}

type commandBarControl struct {
	commandBarButton
	handle uintptr
}

type commandBar struct {
	controls   []commandBarControl
	openMenu   int
	fitMode    readingZoomMode
	overview   bool
	areaMode   int
	hand       bool
	searchEdit uintptr
	searchSync bool
	separators []rect
}

var headerButtons = []commandBarButton{
	{id: idHeaderFile, label: uiFile, menu: true},
	{id: idHeaderView, label: uiView, menu: true},
	{id: idHeaderTools, label: uiTools, menu: true},
	{id: idHeaderEdit, label: uiEdit, menu: true},
	{id: idHeaderForms, label: uiForms, menu: true},
	{id: idHeaderHelp, label: uiHelpMenu, menu: true},
	{id: idHeaderPointer, label: uiSwitchToCanvasArrow, symbol: "i-cursor"},
	{id: idHeaderTextCursor, label: uiSwitchToCanvasText, symbol: "i-text_caret"},
	{id: idHeaderHand, label: uiHandTool, symbol: "i-hand"},
	{id: idHeaderRectangle, label: uiCanvasRectangle, symbol: "i-rect_select"},
	{id: idHeaderLasso, label: uiCanvasLasso, symbol: "i-lasso"},
	{id: idHeaderGroup, label: uiGroupObjects, symbol: groupSymbol, shortcut: "Ctrl+G"},
	{id: idHeaderUngroup, label: uiUngroupObjects, symbol: ungroupSymbol, shortcut: "Ctrl+U"},
	{id: idToggleLayoutGrid, label: uiShowLayoutGrid, symbol: "i-toggle_grid"},
	{id: idToggleLayoutRulers, label: uiShowRulers, symbol: "i-toggle_rulers"},
	{id: idToggleLayoutGuides, label: uiShowGuides, symbol: "i-toggle_guides"},
	{id: idMagnet, label: uiMagnetToggle, symbol: "i-snap_magnet"},
	{id: idHeaderUndo, label: uiUndo, symbol: "i-undo", shortcut: "Ctrl+Z"},
	{id: idHeaderRedo, label: uiRedo, symbol: "i-redo", shortcut: "Ctrl+Y"},
	{id: idHeaderFlow, label: uiSwitchToContinuous, symbol: "i-view_pages"},
	{id: idHeaderOverview, label: uiPageOverview, symbol: "i-nav_thumbnails"},
	{id: idReaderZoomOut, label: uiZoomOut, symbol: "i-zoom_out"},
	{id: idHeaderZoomPercent, label: uiMessage("ui.priblizeni.e4a6a87be9")},
	{id: idReaderZoomIn, label: uiZoomIn, symbol: "i-zoom_in"},
	{id: idHeaderActualSize, label: uiActualSize, symbol: "i-zoom_1_1"},
	{id: idHeaderFitPage, label: uiFitPage, symbol: "i-fit_page"},
	{id: idHeaderFitWidth, label: uiFitWidth, symbol: "i-fit_width"},
	{id: idSearchTab, label: uiFind, symbol: "i-search", shortcut: "Ctrl+F"},
	{id: idHeaderPreviousPage, label: uiPreviousPage, symbol: "i-page_previous"},
	{id: idHeaderPageCount, label: uiGoToPage},
	{id: idHeaderNextPage, label: uiNextPage, symbol: "i-page_next"},
	{id: idCompareOpen, label: uiSideBySide, symbol: "i-side_by_side"},
	{id: idHeaderCollapseDocks, label: uiCollapseBothDocks, symbol: "i-collapse_both_docks"},
	{id: idHeaderThemeMode, label: uiSwitchToLight, symbol: themeToggleIcon},
	{id: idHeaderSettings, label: uiSettings, symbol: "i-nav_settings"},
	{id: idHeaderHelpIcon, label: uiHelp, symbol: "?"},
	{id: idHeaderSave, label: uiSave, symbol: "i-save", shortcut: "Ctrl+S"},
	{id: idHeaderHome, label: uiHomeStart, symbol: "i-home"},
}

func (a *app) commandBarCaption(button commandBarButton) string {
	key := button.label
	if button.id == idHeaderHand && a.commandBar.hand {
		key = uiHandToolOff
	}
	if button.id == idHeaderLasso && a.commandBar.areaMode == textCrossing {
		key = uiCrossingSelection
	}
	if button.id == idHeaderFlow && a.view.continuous {
		key = uiSwitchToPages
	}
	if button.id == idHeaderThemeMode && a.uiTheme.Mode == "light" {
		key = uiSwitchToDark
	}
	if button.id == idHeaderFitPage && a.view.overview {
		key = uiOverviewFit
	}
	if button.id == idHeaderCollapseDocks && a.docksShouldExpand() {
		key = uiRestoreBothDocks
	}
	if button.id == idToggleLayoutGrid {
		key=layoutGridCaptionKey(a.checked(a.layoutAids.grid))
	}
	if button.id == idToggleLayoutGuides {key = guideVisibilityCaption(a.view)}
	if button.id == idToggleLayoutRulers {
		key = rulerCaption(a.activeRulersRequested())
	}
	caption := a.uiText(key)
	if button.shortcut != "" {
		caption += " (" + button.shortcut + ")"
	}
	return caption
}

func (a *app) updateThemeToggleCaption() {
	for _, control := range a.commandBar.controls {
		if control.id == idHeaderThemeMode {
			caption := a.commandBarCaption(control.commandBarButton)
			setText(control.handle, caption)
			a.setTooltip(control.handle, caption)
			return
		}
	}
}

func (a *app) localizeCommandBar() {
	a.syncWorkspaceMode()
	a.localizeHeaderSearch()
	for _, control := range a.commandBar.controls {
		if control.id == idHeaderPageCount {
			a.setTooltip(control.handle, a.uiText(uiGoToPage))
			continue
		}
		caption := a.commandBarCaption(control.commandBarButton)
		setText(control.handle, caption)
		if !control.menu {
			help:=caption
			if control.id==idToggleLayoutGrid{help=a.uiText(layoutGridHelpKey(a.checked(a.layoutAids.grid)))}
			a.setTooltip(control.handle, help)
		}
	}
	a.syncHeaderZoomLabel()
	a.syncHeaderPageNavigation()
}

func (a *app) buildCommandBar() {
	a.modeSwitch = a.button(a.uiText(uiModeRead), idWorkspaceMode, 0, 0, 1, 0x04000000)
	a.editModeButton = a.button(a.uiText(uiModeEdit), idWorkspaceEdit, 0, 0, 1, 0x04000000)
	watchNavigationHover(a.editModeButton)
	watchNavigationHover(a.modeSwitch)
	for _, button := range headerButtons {
		caption := a.commandBarCaption(button)
		var handle uintptr
		if button.id == idHeaderPageCount {
			handle = a.button("— / —", button.id, 0, 0, 1, 0x04000000)
			watchNavigationHover(handle)
			setEnabled(handle, false)
			a.setTooltip(handle, a.uiText(uiGoToPage))
		} else {
			handle = a.button(caption, button.id, 0, 0, 1, 0x04000000)
			watchNavigationHover(handle)
		}
		if !button.menu && button.id != idHeaderPageCount {
			help:=caption
			if button.id==idToggleLayoutGrid{help=a.uiText(layoutGridHelpKey(a.checked(a.layoutAids.grid)))}
			a.setTooltip(handle, help)
		}
		a.commandBar.controls = append(a.commandBar.controls, commandBarControl{button, handle})
		switch button.id {
		case idHeaderUndo:
			a.historyButtons[0] = handle
		case idHeaderRedo:
			a.historyButtons[1] = handle
		case idHeaderForms:
			setEnabled(handle, false)
		}
	}
	a.commandBar.searchEdit = a.edit(0, 0, 1, false)
	sendMessage.Call(a.commandBar.searchEdit, 0x00c5, 256, 0) // EM_LIMITTEXT
	a.localizeHeaderSearch()
	setEnabled(a.commandBar.searchEdit, false)
}

func (a *app) layoutCommandBar() {
	d := a.scale
	a.commandBar.separators = a.commandBar.separators[:0]
	x := d(42)
	menuWidth := 0
	local := a.comparisonLocalAvailable()
	hideLocal := func(id int) bool {
		if a.readOnly && !readerAllows(id) { return true }
		if a.comparisonVisible() && (id==idSearchTab || id==idToggleLayoutGrid || id==idToggleLayoutRulers || id==idToggleLayoutGuides) {return true}
		if !local {return false}
		for _,action:=range comparisonLocalActions {if id==action {return true}}
		return isHeaderPageNavigation(id)
	}
	var icons []int
	for _, control := range a.commandBar.controls {
		if control.id == idHeaderHome || control.id == idHeaderSave || hideLocal(control.id) || control.id == idHeaderUndo || control.id == idHeaderRedo || control.id == idHeaderZoomPercent || isHeaderPageNavigation(control.id) {
			continue
		}
		if control.menu {
			menuWidth += a.captionWidth(a.uiText(control.label), a.normalFont) + d(20) + d(1)
		} else {
			icons = append(icons, control.id)
		}
	}
	// The HTML's optional order, omitting commands not implemented in the
	// native bar yet. The emergency order is used only if icons alone overflow.
	optional := []int{idHeaderHelpIcon, idHeaderSettings, idHeaderGroup, idHeaderUngroup, idHeaderCollapseDocks, idHeaderFitWidth, idHeaderFitPage, idToggleLayoutRulers, idToggleLayoutGrid, idToggleLayoutGuides, idMagnet}
	emergency := []int{idCompareOpen, idHeaderOverview, idHeaderActualSize, idHeaderFlow,
		idHeaderThemeMode, idHeaderLasso, idHeaderRectangle, idHeaderHand, idReaderZoomOut, idReaderZoomIn,
		idSearchTab, idHeaderTextCursor, idHeaderPointer}
	rightEdge := a.width - d(8)
	available := rightEdge-menuWidth-d(54)
	separatorWidth := d(5)
	makePlan := func(space int, pages bool) headerToolbarPlan {
		return reserveHeaderSeparators(space, separatorWidth, 5, func(budget int) headerToolbarPlan {
			zoomSize:=d(76)
			if local {zoomSize=0}
			small,minimum,maximum:=d(78),d(112),d(145)
   if a.comparisonVisible() {small,minimum,maximum=0,0,0}
   p:=planHeaderToolbar(budget, icons, optional, emergency,
				d(30), d(4), d(27), d(2), small, minimum, maximum, zoomSize)
			p.keepGroupPairTogether()
			return p
		}, func(plan headerToolbarPlan) int {
			var groups []int
			for _, control := range a.commandBar.controls {
				group := headerToolbarGroup(control.id)
				if control.id == idHeaderHome || control.id == idHeaderSave || hideLocal(control.id) || group == 0 || plan.hidden[control.id] ||
					control.id == idHeaderZoomPercent && plan.zoom == 0 ||
					isHeaderPageNavigation(control.id) && !pages {
					continue
				}
				groups = append(groups, group)
			}
			return headerGroupTransitions(groups)
		})
	}
	plan := makePlan(available, false)
	// Keep the navigation together, without evicting any existing icon.
	pageArrow, pageCount := d(27), d(90)
	pageCost := 2*pageArrow + pageCount + 3*d(4)
	showPages := false
	if !local && available >= pageCost {
		candidate := makePlan(available-pageCost, true)
		if headerPageNavigationFits(plan, candidate, d(78)) {
			plan, showPages = candidate, true
			plan.used += 2*pageArrow + pageCount + 3*plan.gap
		}
	}
	iconStart := rightEdge - d(4) - plan.used
	showSearchEdit := false
	lastGroup := 0
	for _, control := range a.commandBar.controls {
		if control.id == idHeaderHome || control.id == idHeaderSave {
			if control.id == idHeaderHome {
				place(control.handle,d(8),d(4),d(48),d(headerHeight-8))
			} else {
				place(control.handle,d(8),d(headerHeight+4),d(30),d(30))
			}
			showControl(control.handle, !a.full)
			invalidate(control.handle)
			continue
		}
		if control.id == idHeaderUndo || control.id == idHeaderRedo {
			bounds, show := a.headerHistoryBounds(control.id - idHeaderUndo)
			if show {
				place(control.handle, int(bounds.left), int(bounds.top), int(bounds.right-bounds.left), int(bounds.bottom-bounds.top))
				invalidate(control.handle)
			}
			showControl(control.handle, show)
			continue
		}
		if hideLocal(control.id) || plan.hidden[control.id] || control.id == idHeaderZoomPercent && plan.zoom == 0 || isHeaderPageNavigation(control.id) && !showPages {
			showControl(control.handle, false)
			continue
		}
		width, gap := plan.iconWidth, plan.gap
		if control.id == idHeaderZoomPercent {
			width = plan.zoom
		} else if control.id == idHeaderPageCount {
			width = pageCount
		} else if isHeaderPageNavigation(control.id) {
			width = pageArrow
		}
		if control.menu {
			width, gap = a.captionWidth(a.uiText(control.label), a.normalFont)+d(20), d(1)
		} else {
			x = max(x, iconStart)
		}
		group := headerToolbarGroup(control.id)
		separate := group != 0 && lastGroup != 0 && group != lastGroup
		if separate {
			x += separatorWidth
		}
		show := !a.full && x+width+d(2) <= rightEdge
		if show {
			if separate {
				// Center a thin line in the reserved slot, leaving both controls untouched.
				line := max(1, d(1))
				left := x-separatorWidth+(separatorWidth-line)/2
				top := d(headerHeight+8)
				a.commandBar.separators = append(a.commandBar.separators,
					rect{int32(left), int32(top), int32(left+line), int32(top+d(22))})
			}
			if group != 0 {
				lastGroup = group
			}
			place(control.handle, x, d(headerHeight+4), width, d(30))
			invalidate(control.handle)
		}
		showControl(control.handle, show)
		x += width + gap
		if control.id == idSearchTab && plan.search > 0 {
			showSearchEdit = show && x+plan.search+d(2) <= rightEdge
			if showSearchEdit {
				place(a.commandBar.searchEdit, x, d(headerHeight+5), plan.search, d(28))
				invalidate(a.commandBar.searchEdit)
			}
			x += plan.search + plan.gap
		}
	}
	showControl(a.commandBar.searchEdit, showSearchEdit)
 // Moving or hiding child controls can leave only a partial update
 // region. Refresh the whole affected band (including children) after
 // all positions and separators are final; do not invalidate the PDF.
 a.redrawCommandBarBand()
}

func (a *app) redrawCommandBarBand() {
 if a.window==0{return}
 left,top,right,bottom,ok:=headerBandDamage(a.width,a.height,a.scale(headerHeight),a.scale(workspaceTop))
 if !ok{return}
 bounds:=rect{int32(left),int32(top),int32(right),int32(bottom)}
 user32.NewProc("RedrawWindow").Call(a.window,uintptr(unsafe.Pointer(&bounds)),0,0x00a1) // INVALIDATE | NOERASE | ALLCHILDREN
}

func (a *app) updateCommandBar() {
	a.syncWorkspaceMode()
	a.syncGroupButtons()
	a.syncGuideVisibilityButton()
	v := a.view
	ready := v.ready() && !a.busy
	if a.layoutAids.grid!=0 { setEnabled(a.layoutAids.grid,ready) }
	fitChanged := a.commandBar.fitMode != v.fitMode || a.commandBar.overview != v.overview
	a.commandBar.fitMode = v.fitMode
	a.commandBar.overview = v.overview
	areaMode, selectingArea := v.canvasRegionMode()
	if !selectingArea {
		areaMode = 0
	}
	selectionChanged := a.commandBar.areaMode != areaMode
	a.commandBar.areaMode = areaMode
	canSelect := a.canUseHeaderSelection()
	a.syncHeaderPageNavigation()
	a.refreshFooterInfo()
	a.syncFilePropertyIcons()
	a.syncViewPropertyIcons()
	for _, control := range a.commandBar.controls {
		switch control.id {
		case idHeaderHome, idHeaderCollapseDocks:
			setEnabled(control.handle, !a.busy)
		case idHeaderSave:
			setEnabled(control.handle, a.canDocumentCommand(v, docSave, false))
		case idCompareOpen:
			setEnabled(control.handle, !a.busy && (a.comparisonVisible() || ready && len(a.tabs) > 1))
		case idHeaderFitPage:
			setEnabled(control.handle, ready && (!v.overview || len(v.pageSelection)>0))
		case idHeaderFlow, idHeaderOverview, idReaderZoomOut, idReaderZoomIn, idHeaderFitWidth, idHeaderActualSize, idSearchTab, idToggleLayoutGrid, idToggleLayoutRulers, idToggleLayoutGuides, idMagnet, idHeaderZoomPercent:
			setEnabled(control.handle, ready)
		case idHeaderEdit:
			setEnabled(control.handle, ready)
		case idHeaderPointer, idHeaderTextCursor, idHeaderHand, idHeaderRectangle, idHeaderLasso:
			setEnabled(control.handle, canSelect)
			if selectionChanged || control.id == idHeaderPointer || control.id == idHeaderTextCursor {
				invalidate(control.handle)
			}
		}
		if fitChanged && (control.id == idHeaderFitPage || control.id == idHeaderFitWidth || control.id == idHeaderActualSize || control.id == idHeaderOverview || control.id == idHeaderFlow) {
			invalidate(control.handle)
		}
		if control.id == idHeaderFlow || control.id == idHeaderPointer || control.id == idHeaderHand || control.id == idHeaderLasso || control.id == idHeaderFitPage {
			label := a.commandBarCaption(control.commandBarButton)
			if getText(control.handle) != label {
				setText(control.handle, label)
				a.setTooltip(control.handle, label)
				invalidate(control.handle)
			}
		}
	}
}

func (a *app) drawCommandBarButton(item *buttonDraw) bool {
	if item.controlType != 4 {
		return false
	}
	for _, control := range a.commandBar.controls {
		if control.handle != item.handle {
			continue
		}
		body, ink := titleColor, textColor
		hovered, disabled := a.navigationHot(item), item.state&4 != 0
		if control.id == idHeaderHome {
			if hovered { body=uiColors["hover"] }
			fillColor(item.dc,item.bounds,body)
			a.paintBrand(item.dc,item.bounds)
			if item.state&16!=0 { a.drawFocus(item.dc,item.bounds) }
			return true
		}
		if control.id == idHeaderPageCount {
			if disabled { ink = mutedColor } else if hovered { body = uiColors["hover"] }
			fillColor(item.dc, item.bounds, body)
			drawText(item.dc, getText(control.handle), item.bounds, a.normalFont, ink, 1|0x8000)
			if item.state&16 != 0 && !disabled { a.drawFocus(item.dc,item.bounds) }
			return true
		}
		if control.id == idHeaderZoomPercent {
			fillColor(item.dc, item.bounds, titleColor)
			body = inputColor
			if hovered && !disabled {
				body = uiColors["hover"]
			}
			if disabled {
				ink = disabledColor
			}
			rounded(item.dc, item.bounds, a.scale(5), body, divider)
			bounds := item.bounds
			a.arrow(item.dc, int(bounds.right)-a.scale(12), int(bounds.top+bounds.bottom)/2, ink)
			bounds.left += int32(a.scale(6))
			bounds.right -= int32(a.scale(22))
			drawText(item.dc, getText(control.handle), bounds, a.normalFont, ink, 0x8000)
			if item.state&16 != 0 {
				a.drawFocus(item.dc, item.bounds)
			}
			return true
		}
		active := control.id == idHeaderHome && a.home.visible || control.id == a.commandBar.openMenu ||
			control.id == idHeaderFile && a.fileMenu.open && a.fileMenu.anchor == control.handle ||
			a.viewHover.open && a.viewHover.anchor == control.handle
		symbol := control.symbol
		switch control.id {
		case idHeaderHand:
			active = a.commandBar.hand
		case idHeaderPointer, idHeaderTextCursor:
			active = a.pointToolActive(control.id)
			if a.readOnly { active = !a.commandBar.hand && (control.id == idHeaderTextCursor && a.readerSelect || control.id == idHeaderPointer && !a.readerSelect) }
		case idHeaderRectangle:
			active = !a.commandBar.hand && a.commandBar.areaMode == textRectangle
		case idHeaderLasso:
			active = !a.commandBar.hand && polygonSelectionMode(a.commandBar.areaMode)
			if a.commandBar.areaMode == textCrossing {
				symbol = "i-crossing_selection"
			}
		case idHeaderFlow:
			if a.view.continuous {
				symbol = "i-view_continuous"
			}
			active = !a.view.overview
		case idHeaderOverview:
			active = a.view.overview
		case idCompareOpen:
			active = a.comparisonVisible()
		case idHeaderCollapseDocks:
			active = a.docksShouldExpand()
			symbol = dockToggleIcon(active)
		case idHeaderFitPage:
			active = !a.view.overview && a.view.fitMode == readingZoomFitPage
		case idHeaderFitWidth:
			active = !a.view.overview && a.view.fitMode == readingZoomFitWidth
		case idHeaderActualSize:
			active = !a.view.overview && a.view.fitMode == readingZoomActual
		case idMagnet:
			active = active || a.activeTab != nil && a.activeTab.snap.enabled
		case idToggleLayoutGuides:
			active = a.view.ready() && !a.view.guides.hidden
		case idToggleLayoutGrid:
			active = a.checked(a.layoutAids.grid)
		case idToggleLayoutRulers:
			active = a.activeRulersRequested()
		case idSearchTab:
			active = a.mode == idSearchTab && a.settingsWidth > 0
		case idHeaderHelp, idHeaderHelpIcon:
			active = active || a.propertyHelp.anchor != 0 && a.propertyHelp.anchor == control.handle
		}
		if disabled {
			ink, hovered, active = disabledColor, false, false
		}
		// Keep the plain help question mark unframed, even while open.
		activeIcon := active && !control.menu && control.id != idHeaderHelpIcon
		switch {
		case activeIcon && hovered:
			body = uiColors["toolbarActiveHover"]
		case activeIcon:
			body = uiColors["toolbarActive"]
		case active || hovered:
			body = uiColors["hover"]
		}
		if activeIcon {
			fillColor(item.dc, item.bounds, titleColor)
			bounds := item.bounds
			rounded(item.dc, bounds, a.scale(5), body, uiColors["accentStrong"])
			inset, thickness := int32(a.scale(3)), int32(a.scale(2))
			bottom := bounds.bottom - int32(a.scale(1))
			fillColor(item.dc, rect{bounds.left + inset, bottom - thickness, bounds.right - inset, bottom}, selectionColor)
		} else {
			fillColor(item.dc, item.bounds, body)
		}
		if control.menu || symbol == "?" {
			caption, font := a.uiText(control.label), a.normalFont
			if symbol == "?" {
				caption, font = symbol, a.titleFont
			}
			drawText(item.dc, caption, item.bounds, font, ink, 1)
		} else {
			size := a.scale(18)
			x, y := int(item.bounds.left+item.bounds.right)/2-size/2, int(item.bounds.top+item.bounds.bottom)/2-size/2
			drawUIIcon(item.dc, symbol, x, y, size, ink, body)
		}
		if item.state&16 != 0 {
			focus := item.bounds
			if activeIcon {
				focus.bottom -= int32(a.scale(2))
			}
			a.drawFocus(item.dc, focus)
		}
		return true
	}
	return false
}

type headerMenuItem struct {
	popupItem
	run func()
}

func (a *app) headerMenuCommand(id int, label string, enabled, checked bool) headerMenuItem {
	if a.readOnly && !readerAllows(id) { enabled = false }
	return headerMenuItem{popupItem{label: label, disabled: !enabled, checked: checked}, func() {
		if !enabled { return }
		switch id {
		case idSearchTab,idBrowseTab,idPagesTab,idLayoutAids,idPageOrderTool,idProofTab,idSignTab,idSplitTab,idMergeTab,idOCRTab,idTextTab,idObjectsTab:
			a.selectTool(id,toolHeaderMenu)
		default:
			a.command(id,0)
		}
	}}
}

// Build the same command snapshot for explicit native menus and mouse previews.
// This function does not change focus, tools, or document state.
func (a *app) headerMenuEntries(id int) ([]headerMenuItem, []string) {
	v := a.view
	ready := v.ready() && !a.busy
	var entries []headerMenuItem
	var icons []string
	run := a.headerMenuCommand
	add := func(entry headerMenuItem, icon string) {
		entries = append(entries, entry)
		icons = append(icons, icon)
	}
	sep := func() { add(headerMenuItem{popupItem: popupItem{separator: true}}, "") }
	switch id {
	case idHeaderView:
		navigationStart := len(entries)
		if !a.headerVisible(idHeaderPreviousPage) {
			add(run(idHeaderPreviousPage,a.uiText(uiPreviousPage),ready && v.page>0,false),"i-page_previous")
		}
		if !a.headerVisible(idHeaderPageCount) {
			add(run(idHeaderPageCount,a.uiText(uiGoToPage),ready,false),"")
		}
		if !a.headerVisible(idHeaderNextPage) {
			add(run(idHeaderNextPage,a.uiText(uiNextPage),ready && v.page+1<len(v.order),false),"i-page_next")
		}
		if len(entries)>navigationStart { sep() }
		if v.overview {
			add(run(idFitOverviewPage,a.uiText(uiOverviewFit),ready && len(v.pageSelection)>0,false),"i-fit_page")
		}
		add(headerMenuItem{popupItem{label: a.uiText(uiPageByPage), checked: ready && !v.overview && !v.continuous, disabled: !ready}, func() { a.setHeaderFlow(false) }}, "i-fit_page")
		add(headerMenuItem{popupItem{label: a.uiText(uiContinuous), checked: ready && !v.overview && v.continuous, disabled: !ready}, func() { a.setHeaderFlow(true) }}, "i-nav_view")
		add(run(idHeaderOverview, a.uiText(uiPageOverview), ready, ready && v.overview), "i-nav_thumbnails")
		sep()
		add(headerMenuItem{popupItem{label:a.uiText(uiFitPage),checked:ready && !v.overview && v.fitMode==readingZoomFitPage,disabled:!ready},func(){v.setZoomMode(readingZoomFitPage)}},"i-fit_page")
		add(run(idHeaderFitWidth, a.uiText(uiFitWidth), ready, ready && !v.overview && v.fitMode == readingZoomFitWidth), "i-fit_width")
		add(run(idHeaderActualSize, a.uiText(uiActualSize), ready, ready && !v.overview && v.fitMode == readingZoomActual), "i-zoom_1_1")
		add(headerMenuItem{popupItem{label:a.uiText(uiCustomZoom),checked:ready && !v.overview && v.fitMode==readingZoomManual,disabled:!ready},func(){v.setZoomMode(readingZoomManual)}},"")
		// Retain the existing direct zoom fallback when the native toolbar
		// control is hidden. Keep all percentages together.
		if !a.headerVisible(idHeaderZoomPercent) {
			for _, percent := range headerZoomPresets {
				add(headerMenuItem{
					popupItem{label: fmt.Sprintf("%d %%", percent), disabled: !ready,
						checked: ready && !v.overview && fmt.Sprintf("%.0f", v.zoomPercent()) == fmt.Sprint(percent)},
					func() { v.setZoomPercent(percent) },
				}, "")
			}
		}
		for _, id := range []int{idReaderZoomOut, idReaderZoomIn} {
			if !a.headerVisible(id) {
				key, icon := uiZoomOut, "i-zoom_out"
				if id == idReaderZoomIn {
					key, icon = uiZoomIn, "i-zoom_in"
				}
				add(run(id, a.uiText(key), ready, false), icon)
			}
		}
		sep()
		add(run(idCompareOpen, getText(a.comparison.button), !a.busy && (a.comparisonVisible() || ready && len(a.tabs) > 1), a.comparisonVisible()), "i-side_by_side")
		add(run(idFullscreen, a.uiText(uiFullscreen), !a.busy, false), "i-fullscreen")
		add(run(idHeaderCollapseDocks, a.dockCollapseCaption(), !a.busy, a.docksShouldExpand()), dockToggleIcon(a.docksShouldExpand()))
		add(run(idToggleTools, a.uiText(uiTools), !a.busy, a.effectiveLeftDock().showsPrimary()), "")
		add(run(idToggleDetails, a.uiText(uiProperties), !a.busy, a.effectiveRightDock().showsPrimary()), "")
		sep()
		if a.readOnly { break }
		add(run(idLayoutAids, a.uiText(uiLayoutAids), ready, ready && a.detailsTab() == idLayoutAids && a.effectiveRightDock().showsPrimary()), "i-toggle_guides")
		add(headerMenuItem{popupItem{label:a.uiText("win32.snap.expand"),magnetMenu:true,disabled:!ready||a.activeTab==nil||v.contentMove.pick.source!=0},func(){a.trackHeaderMenu(idHeaderView,true)}},"i-snap_magnet")
		add(run(idToggleLayoutGrid, a.uiText(layoutGridCaptionKey(a.checked(a.layoutAids.grid))), ready, ready && a.checked(a.layoutAids.grid)), "i-toggle_grid")
		rulers := a.activeRulersRequested()
		add(run(idToggleLayoutRulers, a.uiText(rulerCaption(rulers)), ready, ready && rulers), "i-toggle_rulers")
        add(run(idToggleLayoutGuides, a.uiText(guideVisibilityCaption(v)), ready, ready && !v.guides.hidden), "i-toggle_guides")
	case idHeaderTools:
		add(run(idPageNotes, a.uiText(uiReadPageNotes), ready, false), "")
		// Keep the existing native tool list and its enabled-state rules.
		// File and View already have their own header menus.
		for _, tab := range workspaceTabs {
			if tab.id == idFileTab || tab.id == idBrowseTab || a.readOnly && !readerAllows(tab.id) {
				continue
			}
			if tab.id == idSplitTab {
				// The page operations follow the document-editing tools.
				add(run(idToggleLayers, a.uiText(uiLayersAndObjects), ready, a.selectedRightAuxiliary() == auxiliaryLayers), a.auxiliaryEarIcon(a.layers.toggle))
				sep()
			}
			add(run(tab.id, a.uiText(tab.name), !a.busy && (!tab.needsPDF || ready), tab.id == a.tool), headerToolMenuIcon(tab.id))
		}
		// Keep hidden toolbar commands accessible, grouped without empty
		// separators. Preserve their original actions and availability.
		for _, group := range [][]int{
			{idHeaderPointer, idHeaderTextCursor, idHeaderHand, idHeaderRectangle, idHeaderLasso},
			{idHeaderThemeMode, idHeaderSettings},
		} {
			start := len(entries)
			for _, id := range group {
				if a.headerVisible(id) || a.readOnly && !readerAllows(id) {
					continue
				}
				for _, control := range a.commandBar.controls {
					if control.id != id {
						continue
					}
					if len(entries) == start {
						sep()
					}
					icon, enabled := control.symbol, true
					switch id {
					case idHeaderPointer, idHeaderTextCursor, idHeaderHand, idHeaderRectangle, idHeaderLasso:
						enabled = a.canUseHeaderSelection()
						if id == idHeaderLasso && a.commandBar.areaMode == textCrossing {
							icon = "i-crossing_selection"
						}
					}
					add(run(id, a.commandBarCaption(control.commandBarButton), enabled, a.pointToolActive(id) || id == idHeaderHand && a.commandBar.hand), icon)
					break
				}
			}
		}
	case idHeaderEdit:
		editing := a.inlineCurrent() != nil
		groups := [][]documentCommand{
			{docUndo, docRedo},
			{docCut, docCopy, docPaste},
			{docDelete, docSelectAll},
		}
		if a.readOnly { groups = [][]documentCommand{{docCopy,docSelectAll}}; v = a.focusedDocumentView() }
		for index, group := range groups {
			if index > 0 {
				sep()
			}
			for _, action := range group {
				item := documentActions[action]
				add(headerMenuItem{
					popupItem{label: a.documentActionLabel(action), shortcut: item.shortcut, disabled: !a.canDocumentCommand(v, action, editing)},
					func() { a.doDocumentCommand(v, action, editing) },
				}, documentCommandIcon(action))
			}
		}
		if a.readOnly { break }
		sep()
		add(run(idToggleHistoryPanel,a.uiText(uiHistoryPanelTitle),ready && !a.busy,a.selectedRightAuxiliary()==auxiliaryHistory),"i-history")
	case idHeaderHelp:
		// Hover offers the existing help action; only selecting it may
		// open the focusable, scrollable help panel.
		add(run(idHeaderHelp, a.uiText(uiHelp), !a.busy, false), "i-nav_help")
	}
	return entries, icons
}

func headerToolMenuIcon(id int) string {
	switch id {
	case idSearchTab:
		return "i-nav_search_pdf"
	case idObjectsTab:
		return "i-nav_objects"
	case idTextTab:
		return "i-nav_text"
	case idOCRTab:
		return "i-nav_ocr"
	case idProofTab:
		return "i-nav_separations"
	case idSignTab:
		return "i-nav_signature"
	case idSplitTab:
		return "i-nav_split_pdf"
	case idMergeTab:
		return "i-nav_merge_pdf"
	case idPageOrderTool:
		return "i-nav_page_order"
	}
	return ""
}

func (a *app) headerMenuWidth(id int, entries []headerMenuItem) int {
	width := 286
	if id == idHeaderView || id == idHeaderTools || id == idHeaderEdit || id == idHeaderHelp {
		for _, entry := range entries {
			if entry.separator {
				continue
			}
			reserve := 64
			if entry.shortcut != "" {
				// paintPopupEntry reserves a 112 logical px shortcut column.
				reserve += 112
			}
			width = max(width, (a.captionWidth(entry.label, a.normalFont)*96+a.dpi-1)/a.dpi+reserve)
		}
	}
	return width
}

func (a *app) showHeaderMenu(id int) {
	a.hideViewHover()
	a.hideFileMenu(false)
	a.trackHeaderMenu(id,false)
}

func (a *app) headerVisible(id int) bool {
	handle := a.headerControl(id)
	visible, _, _ := user32.NewProc("IsWindowVisible").Call(handle)
	return visible != 0
}

func (a *app) headerControl(id int) uintptr {
	for _, control := range a.commandBar.controls {
		if control.id == id {
			return control.handle
		}
	}
	return 0
}

func (a *app) setHeaderFlow(continuous bool) {
	if !a.view.ready() || a.busy {
		return
	}
	a.view.setPageOverview(false)
	if a.view.continuous == continuous {
		return
	}
	index := 1
	if continuous {
		index = 0
	}
	chooseCombo(a.view.flow, index)
	a.command(idReaderFlow, 1)
}

func (a *app) commandBarCommand(id, notification int) bool {
	if notification != 0 {
		return false
	}
	switch id {
	case idHeaderHome:
		a.showHome()
	case idHeaderGroup:
		return a.objectCommand(idObjectGroup, 0)
	case idHeaderUngroup:
		return a.objectCommand(idObjectUngroup, 0)
	case idHeaderFile:
		a.showFileMenuAt(a.headerControl(id))
	case idHeaderSettings:
		a.showInterfaceSettings()
	case idHeaderThemeMode:
		a.toggleThemeMode()
	case idHeaderView, idHeaderTools, idHeaderEdit:
		a.showHeaderMenu(id)
	case idHeaderHelp, idHeaderHelpIcon:
		a.hideViewHover()
		if a.fileMenu.open && a.fileMenu.hoverOnly {
			a.hideFileMenu(false)
		}
		a.togglePropertyHelp(a.headerControl(id), nil)
	case idHeaderPointer, idHeaderTextCursor, idHeaderHand, idHeaderRectangle, idHeaderLasso:
		a.setHeaderSelection(id)
	case idHeaderFlow:
		a.setHeaderFlow(!a.view.continuous)
	case idHeaderOverview:
		a.togglePageOverview()
	case idHeaderFitPage:
		if a.view.overview { a.view.fitOverviewSelection() } else { a.view.setZoomMode(readingZoomFitPage) }
	case idHeaderFitWidth:
		a.view.setZoomMode(readingZoomFitWidth)
	case idHeaderActualSize:
		a.view.setZoomMode(readingZoomActual)
	case idHeaderZoomPercent:
		a.showHeaderZoom()
	case idHeaderCollapseDocks:
		a.toggleTemporaryDocks()
	case idHeaderPreviousPage, idHeaderNextPage:
		if a.busy || !a.view.ready() {
			return true
		}
		if id == idHeaderPreviousPage {
			a.command(idReaderPrevious, 0)
		} else {
			a.command(idReaderNext, 0)
		}
	case idHeaderPageCount:
		a.showPageJumpDialog()
	case idHeaderSave:
		a.doDocumentCommand(a.view, docSave, false)
	default:
		return false
	}
	return true
}

func (a *app) canUseHeaderSelection() bool {
	if a.full || a.busy || !a.documentTools || !a.view.ready() {
		return false
	}
	v := a.focusedDocumentView()
	return v.ready() && !v.overview
}

func (a *app) setHeaderSelection(id int) {
	if a.readOnly {
		if !a.canUseHeaderSelection() || !readerAllows(id) { return }
		a.readerSelect = id == idHeaderTextCursor
		a.setHandTool(id == idHeaderHand && !a.commandBar.hand)
		setFocus.Call(a.window)
		a.updateCommandBar()
		return
	}
	if !a.canUseHeaderSelection() || a.pointToolActive(id) && (a.mode == idObjectsTab || a.mode == idTextTab && a.textTool.mode == textObject) {
		return
	}
	if a.saveInlineBeforeToolChange(func() { a.setHeaderSelection(id) }) {
		return
	}
	setFocus.Call(a.window)
	wasHand := a.commandBar.hand
	a.setHandTool(id == idHeaderHand && !wasHand)
	if id == idHeaderHand {
		return
	}
	if id == idHeaderTextCursor {
		a.activate(idTextTab)
		a.textCommand(idTextSelectObject, 0)
		return
	}
	if id == idHeaderPointer {
		_, area := a.view.canvasRegionMode()
		if p := &a.textTool; a.mode == idTextTab && (area || p.flow.text != "" || a.view.mixed.pick.source != 0) {
			// Keep the selection in the Text panel when switching to the arrow.
			a.cancelCanvasSelections()
			a.cancelCanvasSelectionProbes()
			a.canvasTextCursor = false
			p.mode, p.explicitParagraph = textObject, false
			a.syncTextSelectionModes()
		} else {
			a.activate(idObjectsTab)
			a.objectCommand(idObjectPoint, 0)
		}
		return
	}
	if a.mode == idTextTab {
		a.textCommand(idTextSelectRectangle+id-idHeaderRectangle, 0)
		return
	}
	if a.mode == idOCRTab {
		a.cancelCanvasSelections()
		a.cancelCanvasSelectionProbes()
		mode := textRectangle + id - idHeaderRectangle
		if mode == textLasso && a.ocr.areaMode == textLasso {
			mode = textCrossing
		}
		a.ocr.areaMode = mode
		a.updateCommandBar()
		return
	}
	a.activate(idObjectsTab)
	a.objectCommand(idObjectRectangle+id-idHeaderRectangle, 0)
}

// Use the reader's displayed value, including fit modes and overview scale.
func (a *app) syncHeaderZoomLabel() {
	handle := a.headerControl(idHeaderZoomPercent)
	if handle == 0 || a.view == nil {
		return
	}
	label := "—"
	if a.view.ready() {
		label = fmt.Sprintf("%.0f %%", a.view.displayedZoomPercent())
	}
	if getText(handle) != label {
		setText(handle, label)
		invalidate(handle)
	}
}

func (a *app) showHeaderZoom() { a.showZoomAt(a.headerControl(idHeaderZoomPercent)) }

func (a *app) showZoomAt(anchor uintptr) {
	a.showReaderZoomAt(a.view,anchor)
}

func (a *app) showReaderZoomAt(v *documentView,anchor uintptr) {
	if a.busy || v==nil || !v.ready() {return}
	presets := headerZoomPresets
	items := make([]popupItem, len(presets))
	for i, percent := range presets {
		items[i] = popupItem{label: fmt.Sprintf("%d %%", percent),
			checked: !v.overview && fmt.Sprintf("%.0f", v.zoomPercent()) == fmt.Sprint(percent)}
	}
	tab:=a.activeTab
	if v.secondary {tab=a.comparison.tab}
	index:=a.trackPopup(anchor,100,items)
	if index<0 || index>=len(presets) || a.busy {return}
	if (!v.secondary && a.activeTab==tab) || (v.secondary && a.comparisonVisible() && a.comparison.tab==tab) {v.setZoomPercent(presets[index])}
}

func isHeaderPageNavigation(id int) bool {
	return id == idHeaderPreviousPage || id == idHeaderPageCount || id == idHeaderNextPage
}

func (a *app) syncHeaderPageNavigation() {
	if a.view == nil {
		return
	}
	v := a.view
	count, previous, next := headerPageNavigationState(v.ready(), a.busy, v.page, len(v.order))
	if handle := a.headerControl(idHeaderPageCount); handle != 0 {
		setEnabled(handle, v.ready() && !a.busy)
		if getText(handle) != count {
			setText(handle, count)
			invalidate(handle)
		}
	}
	if handle := a.headerControl(idHeaderPreviousPage); handle != 0 {
		setEnabled(handle, previous)
	}
	if handle := a.headerControl(idHeaderNextPage); handle != 0 {
		setEnabled(handle, next)
	}
}

// Group boundaries follow the final HTML v3.26 toolbar. History and text
// menus belong to different bands and do not receive these separators.
func headerToolbarGroup(id int) int {
	switch id {
	case idHeaderPointer, idHeaderTextCursor, idHeaderHand, idHeaderRectangle, idHeaderLasso, idHeaderGroup, idHeaderUngroup:
		return 1
	case idToggleLayoutGrid, idToggleLayoutRulers, idToggleLayoutGuides, idMagnet:
		return 2
	case idHeaderFlow:
		return 3
	case idHeaderOverview, idReaderZoomOut, idHeaderZoomPercent, idReaderZoomIn,
		idHeaderActualSize, idHeaderFitPage, idHeaderFitWidth:
		return 4
	case idSearchTab:
		return 5
	case idHeaderPreviousPage, idHeaderPageCount, idHeaderNextPage, idCompareOpen,
		idHeaderCollapseDocks, idHeaderSave, idHeaderThemeMode, idHeaderSettings, idHeaderHelpIcon:
		return 6
	}
	return 0
}
