package main

import (
	"unsafe"
)

const (
	sidebarRailWidth      = 28
	minimumWorkspaceWidth = 980
	minimumDocumentWidth  = 176
	idToggleThumbnails    = 230
	idToggleLeftPanels    = 231
	idToggleRightPanels   = 232
)

func showControl(handle uintptr, visible bool) {
	show := uintptr(0)
	if visible {
		show = 5
	}
	showWindow.Call(handle, show)
}

func (a *app) addDetailButton(id int, label uiMessage) {
	handle := a.shellButton(label, id, 145, 0)
	a.detailButtons[id] = handle
	a.panelButtons[handle] = true
}

func (a *app) detailsTab() int {
	if a.layoutAids.temporary {
		return idLayoutAids
	}
	if a.tool == idFileTab {
		switch a.mode {
		case idExportTab, idSignTab, idSaveDocumentAs:
		default:
			return idFileDetails
		}
	}
	return a.mode
}

func (a *app) sidebarRails() (rect, rect) {
	// The viewport and dockThumbnailArea are outer-shell geometry.
	// thumbnailArea belongs to the active reader and may move or disappear
	// when either comparison pane changes its thumbnails.
	left, right := a.viewport.left, a.viewport.right
	top, bottom := a.viewport.top, a.viewport.bottom
	if a.full {
		return rect{}, rect{}
	}
	return rect{a.dockThumbnailArea.right, top, left, bottom},
		rect{right, top, a.rightAuxArea.left, bottom}
}

func (a *app) selectedRightAuxiliary() auxiliaryPanel {
 if a.comparisonVisible() {return a.visibleRightAuxiliary()}
 return a.rightAux.panel
}

func (a *app) visibleRightAuxiliary() auxiliaryPanel {
	if a.readOnly {
		panel := a.rightAux.panel
		if a.comparisonVisible() { panel = a.comparison.right.visible(a.docksTemporarilyCollapsed,a.layoutAids.temporary) }
		if panel == auxiliaryLayers || panel == auxiliaryHistory { return auxiliaryNone }
	}
	if a.full || a.effectiveRightDock().collapsed || !a.view.ready() {
		return auxiliaryNone
	}
	if a.comparisonVisible() {
		p:=a.comparison.right.visible(a.docksTemporarilyCollapsed,a.layoutAids.temporary)
		if p==auxiliaryProperties {return auxiliaryNone};return p
	}
	return a.rightAux.panel
}

func (a *app) toggleComparisonRightPanel(panel auxiliaryPanel) {
 wasHidden:=a.comparison.right.visible(a.docksTemporarilyCollapsed,a.layoutAids.temporary)!=panel
 a.endTemporaryDocks()
 a.layoutAids.temporary=false
 a.comparison.right.toggle(panel,wasHidden)
 a.layout()
 a.view.schedule()
 if a.comparisonVisible() {a.comparison.view.schedule()}
}

func (a *app) toggleRightAuxiliary(panel auxiliaryPanel) {
 if a.comparisonVisible() {a.toggleComparisonRightPanel(panel);return}
	// Use what the user actually sees, not the underlying collapsed
	// snapshot while Layout Aids temporarily reveals the right dock.
	collapsed := a.effectiveRightDock().collapsed
	wasTemporary := a.docksTemporarilyCollapsed
	a.endTemporaryDocks()
	a.layoutAids.temporary = false
	if collapsed || a.rightDock.collapsed || wasTemporary {
		a.rightAux.setGroupCollapsed(&a.rightDock, false)
	}
	if !collapsed || a.rightAux.panel != panel {
		a.rightAux.togglePanel(panel)
	}
	a.layout()
	a.view.invalidateCanvas()
	a.view.schedule()
}

func (a *app) layoutDocumentPanels() {
	d := a.scale
	var minimum, preferred dockWidths
	if a.effectiveLeftDock().showsPrimary() {
		minimum[dockTools] = d(168)
		preferred[dockTools] = a.preferredToolsWidth
	}
	if a.effectiveRightDock().showsPrimary() {
		minimum[dockProperties] = a.preferredSettingsWidth()
		preferred[dockProperties] = minimum[dockProperties]
	}
	ready, compare := a.view.ready(), a.comparisonVisible()
	if a.effectiveLeftDock().showsAuxiliary(ready && !compare) {
		minimum[dockThumbnails] = d(70)
		preferred[dockThumbnails] = a.preferredThumbnailsWidth()
	}
	if a.visibleRightAuxiliary() != auxiliaryNone {
		// All right auxiliary panels share one content-independent slot.
		minimum[dockRightAuxiliary] = d(rightAuxiliaryPanelWidth)
		preferred[dockRightAuxiliary] = minimum[dockRightAuxiliary]
	}
	if compare {
		// Use one stable width for the selected slot, whichever panel owns it.
		minimum[dockProperties],minimum[dockRightAuxiliary]=0,0
		preferred[dockProperties],preferred[dockRightAuxiliary]=0,0
		if a.comparison.right.visible(a.docksTemporarilyCollapsed,a.layoutAids.temporary)!=auxiliaryNone {
			minimum[dockProperties]=max(a.preferredSettingsWidth(),d(rightAuxiliaryPanelWidth))
			preferred[dockProperties]=minimum[dockProperties]
		}
	}
	preferredDocument := d(265)
	if compare {
		preferredDocument = d(420)
	}
	railCount := dockRailCount(minimum)
	rail := min(d(sidebarRailWidth), a.width/railCount)
	widths := fitDockWidths(a.width-railCount*rail, d(minimumDocumentWidth), preferredDocument, minimum, preferred)
	if compare {widths=comparisonRightWidths(widths,a.comparison.right.visible(a.docksTemporarilyCollapsed,a.layoutAids.temporary))}
	a.toolsWidth, a.settingsWidth = widths[dockTools], widths[dockProperties]
	top, bottom := int32(d(workspaceTop)), int32(max(d(workspaceTop+1), a.height-d(footerHeight)))
	edges := dockDocumentEdges(a.width, rail, widths)
	a.dockThumbnailArea = rect{int32(edges.leftAuxStart), top, int32(edges.leftAuxEnd), bottom}
	a.thumbnailArea = a.dockThumbnailArea
	a.rightAuxArea = rect{int32(edges.rightAuxStart), top, int32(edges.rightAuxEnd), bottom}
	a.viewport = rect{int32(edges.documentStart), top, int32(edges.documentEnd), bottom}
}

func (a *app) preferredThumbnailsWidth() int {
	// The panel follows the client width instead of switching to a fixed
	// wider rail for landscape pages; the thumbnails already fit page aspect.
	return preferredThumbnailDockWidth(a.width, a.scale(98))
}

func (a *app) preferredSettingsWidth() int {
 // File details has five existing 34-pixel buttons on a 40-pixel pitch.
 // Other property tools still require their authored 298-pixel input rows.
 if a.detailsTab()==idFileDetails {return a.scale(compactFilePanelWidth())}
 return a.scale(panelWidth)
}

func (a *app) scaleSettingsItem(item panelItem) panelItem {
 if a.detailsTab()==idFileDetails {
  // Preserve the five square buttons, clipping only if the physical
  // window is too narrow. The remaining controls fit the available panel.
  for _,h:=range a.filePropertyIcons {if item.handle==h {
   item.x=a.scale(item.x)
   item.width=max(1,min(a.scale(item.width),a.settingsWidth-item.x))
   return item
  }}
  if item.handle==a.recent.more {
   item.x=max(a.scale(16),a.settingsWidth-a.scale(16+78))
   item.width=max(1,min(a.scale(78),a.settingsWidth-item.x-a.scale(16)))
   return item
  }
  item.x=a.scale(item.x)
  item.width=max(1,min(a.scale(item.width),a.settingsWidth-item.x-a.scale(16)))
  if item.handle==a.recent.heading && len(a.recent.files)>recentFilePreview {
   item.width=max(1,min(item.width,a.settingsWidth-item.x-a.scale(16+78+6)))
  }
  return item
 }
 extra := a.settingsWidth - a.scale(panelWidth)
 item.x = a.scale(item.x) + (item.x-16)*extra/298
 item.width = max(1, a.scale(item.width)+item.width*extra/298)
 return item
}

func (a *app) comparisonLeftGroupOnRail(rail rect) bool {
 d:=a.scale
 return a.comparisonVisible() && comparisonGroupEarFits(int(rail.right-rail.left),int(rail.bottom-rail.top),d(12),d(10),d(36),d(40))
}

func (a *app) layoutSidebars() {
	d := a.scale
	toolsVisible := !a.full && a.toolsWidth > 0
	plan, ids := a.toolNavigationLayout()
	for _, tab := range workspaceTabs {
		button := a.toolButtons[tab.id]
		show := false
		if toolsVisible {
			for i, id := range ids {
				if id == tab.id && plan.rows[i].height > 0 {
					row := plan.rows[i]
					inset:=min(d(10),max(0,(a.toolsWidth-1)/2))
					place(button, inset, int(a.viewport.top)+row.top, max(1, a.toolsWidth-2*inset), row.height)
					show = true
					break
				}
			}
		}
		showControl(button, show)
		invalidate(button)
	}
	a.layoutInlineFileMenu(plan,ids,toolsVisible)
	a.layoutInlineViewMenu(plan,ids,toolsVisible)
	leftRail, rightRail := a.sidebarRails()
	// Keep the legacy command handles hidden; the menu still exposes their actions.
	showControl(a.toolsToggle, false)
	if !a.comparisonVisible() {showControl(a.detailsToggle, false)}
	ready := a.view.ready()
	// In dual view the first local thumbnail rail owns both ear positions;
	// outer dock geometry and the group command itself remain unchanged.
	if rail:=a.comparison.panes[0].rail; a.comparisonLeftGroupOnRail(rail) { leftRail=rail }
	a.layoutRail(leftRail, a.leftPanelsToggle, a.effectiveLeftDock(), ready && !a.comparisonVisible(), uiCollapseLeft, uiExpandLeft, a.thumbnailsToggle)
	if a.comparisonVisible() {
		a.layoutRail(rightRail,a.rightPanelsToggle,a.effectiveRightDock(),ready,uiCollapseRight,uiExpandRight,a.detailsToggle,a.resultsToggle,a.bookmarksToggle,a.layers.toggle,a.historyPanel.toggle)
	} else {
		a.layoutRail(rightRail, a.rightPanelsToggle, a.effectiveRightDock(), ready, uiCollapseRight, uiExpandRight, a.resultsToggle, a.bookmarksToggle, a.layers.toggle, a.historyPanel.toggle)
	}

	a.layoutPropertiesSidebar()
	thumb := a.thumbnailArea
	show := thumb.right > thumb.left && !a.full
	if show {
		width, height := int(thumb.right-thumb.left), int(thumb.bottom-thumb.top)
		place(a.thumbnailSidebar, int(thumb.left), int(thumb.top), width, height)
		a.view.layoutThumbnails(width, height)
	}
	showControl(a.thumbnailSidebar, show)
	if show {
		user32.NewProc("RedrawWindow").Call(a.thumbnailSidebar, 0, 0, 0x0085) // RDW_INVALIDATE | RDW_ERASE | RDW_ALLCHILDREN
	}
	a.view.layoutBookmarkPanel()
	a.view.layoutSearchResults()
	a.layoutLayers()
	a.layoutHistoryPanel()
	a.syncLayerSelection()
	a.layoutPanel()
}

// Reflow only the already allocated properties slot. Guide capture may
// change its contents without changing document bounds or raster geometry.
func (a *app) layoutPropertiesSidebar() {
	d := a.scale
	detailsVisible := !a.full && a.settingsWidth > 0
	x, top := a.width-a.settingsWidth, int(a.viewport.top)
	gridWidth := max(1, d(145)+(a.settingsWidth-d(panelWidth))/2)
	tab := a.detailsTab()
	textOptionsVisible := detailsVisible && a.tool == idTextTab && tab == idTextTab && !a.readOnly
 for i:=0;i<3;i++ {
    h:=a.detailButtons[txType+i]
    if textOptionsVisible {
      w:=(a.settingsWidth-d(40))/3
      place(h,x+d(16)+i*(w+d(4)),top+d(39),w,d(30))
    }
    showControl(h,textOptionsVisible)
    invalidate(h)
 }
 viewOptionsVisible := detailsVisible && a.tool == idBrowseTab && tab != idLayoutAids
	for index, id := range [...]int{idBrowseTab, idPagesTab} {
		button := a.detailButtons[id]
		if viewOptionsVisible {
			place(button, x+d(16)+index*(gridWidth+d(8)), top+d(39), gridWidth, d(30))
		}
		showControl(button, viewOptionsVisible && (!a.readOnly || readerAllows(id)))
		invalidate(button)
	}
	if detailsVisible {
		if tab == idSaveDocumentAs {
			setText(a.sidebarTitle, a.uiText(uiSaveAs))
		} else if tab == idLayoutAids {
			setText(a.sidebarTitle, a.uiText(uiLayoutAids))
		} else {
			for _, tool := range workspaceTabs {
				if tool.id == a.tool {
					setText(a.sidebarTitle, a.uiText(tool.name))
					break
				}
			}
		}
		place(a.sidebarTitle, x+d(16), top+d(9), max(1, a.settingsWidth-d(52)), d(22))
		detailY := top + d(38)
		switch {
		case tab == idFileDetails:
			detailY = top
		case viewOptionsVisible || textOptionsVisible:
			detailY = top + d(76)
		}
		a.detailsArea = rect{int32(x), int32(detailY), int32(a.width), a.viewport.bottom}
	}
	showControl(a.sidebarTitle, detailsVisible && tab != idFileDetails)
	showControl(a.sidebar, detailsVisible)
}

func (a *app) layoutRail(rail rect, group uintptr, dock dockVisibility, auxiliaryAvailable bool, collapse, expand uiMessage, auxiliary ...uintptr) {
	d := a.scale
	x, y, width := int(rail.left), int(rail.top)+d(10), int(rail.right-rail.left)
	visible := !a.full && width > 0
	if visible {
		label := a.uiText(collapse)
		if dock.collapsed { label = a.uiText(expand) }
		if getText(group) != label {
			setText(group, label)
			a.setTooltip(group, label)
		}
		place(group, x, y, width, d(30))
	}
	showControl(group, visible)
	invalidate(group)
	y += d(36)
	for index, handle := range auxiliary {
		if a.readOnly && (handle == a.layers.toggle || handle == a.historyPanel.toggle) {
			showControl(handle, false)
			continue
		}
		show := visible && !dock.collapsed && auxiliaryAvailable
		if show {
			height := max(d(71), a.captionWidth(getText(handle), a.labelFont)+d(28))
			if a.comparisonVisible() && group==a.rightPanelsToggle {
				remaining:=len(auxiliary)-index
				height=min(height,max(0,(int(rail.bottom)-y-(remaining-1)*d(6))/remaining))
				show=height>=d(24)
			}
			if show {place(handle, x, y, width, height);y += height+d(6)}
		}
		showControl(handle, show)
		invalidate(handle)
	}
}

func (a *app) paintSidebars(dc uintptr) {
	leftRail, rightRail := a.sidebarRails()
	fillColor(dc, rect{0, leftRail.top, leftRail.left, leftRail.bottom}, panelColor)
	fillColor(dc, rect{rightRail.right, rightRail.top, int32(a.width), rightRail.bottom}, panelColor)
	if a.toolsWidth > 0 {
		d := a.scale
		plan, _ := a.toolNavigationLayout()
		if plan.heading > 0 {
			drawText(dc, a.uiText(uiTools), rect{int32(d(12)), leftRail.top+int32(d(5)),
				int32(max(d(12),a.toolsWidth-d(10))), leftRail.top+int32(plan.heading)}, a.normalFont, mutedColor, 0x8000)
		}
		for _, y := range plan.separators {
			top := leftRail.top+int32(y)
			fillColor(dc, rect{int32(d(10)), top, int32(max(d(10),a.toolsWidth-d(10))), top+int32(max(1,d(1)))}, divider)
		}
	}
	// The one shared rail on each side stays outside the PDF page.
	for _, gutter := range [...]rect{leftRail, rightRail} {
		fillColor(dc, gutter, editorColor)
	}
	// Keep the outer boundaries and the direct seams between open panels.
	// The seam takes no layout space and does not create another ear rail.
	drawSeam:=func(rail rect,onLeft bool) {
		if rail.right<=rail.left || rail.bottom<=rail.top { return }
		x:=rail.left
		if !onLeft { x=rail.right-1 }
		fillColor(dc,rect{x,rail.top,x+1,rail.bottom},divider)
	}
	leftAux:=a.dockThumbnailArea.right>a.dockThumbnailArea.left
	rightAux:=a.rightAuxArea.right>a.rightAuxArea.left
	if a.toolsWidth>0 || leftAux { drawSeam(leftRail,true) }
	if a.settingsWidth>0 || rightAux { drawSeam(rightRail,false) }
	if a.toolsWidth>0 && leftAux {
		x:=a.dockThumbnailArea.left-1
		fillColor(dc,rect{x,leftRail.top,x+1,leftRail.bottom},divider)
	}
	if a.settingsWidth>0 && rightAux {
		x:=a.rightAuxArea.right-1
		fillColor(dc,rect{x,rightRail.top,x+1,rightRail.bottom},divider)
	}
}

func (a *app) drawPanelToggle(item *buttonDraw) bool {
	var collapsed, onLeft, group bool
	switch item.handle {
	case a.leftPanelsToggle:
		collapsed, onLeft, group = a.effectiveLeftDock().collapsed, true, true
	case a.rightPanelsToggle:
		collapsed, group = a.effectiveRightDock().collapsed, true
	case a.toolsToggle:
		collapsed, onLeft = a.leftDock.primaryCollapsed, true
	case a.detailsToggle:
		collapsed = !a.effectiveRightDock().showsPrimary() || a.settingsWidth<=0
	case a.thumbnailsToggle:
		collapsed, onLeft = a.dockThumbnailArea.right<=a.dockThumbnailArea.left, true
	case a.comparison.panes[0].thumbs:
		collapsed,onLeft=!a.comparison.panes[0].thumbsVisible,true
	case a.comparison.panes[1].thumbs:
		collapsed,onLeft=!a.comparison.panes[1].thumbsVisible,true
	case a.bookmarksToggle:
		collapsed = a.visibleRightAuxiliary()!=auxiliaryBookmarks || a.rightAuxArea.right<=a.rightAuxArea.left
	case a.resultsToggle:
		collapsed = a.visibleRightAuxiliary()!=auxiliaryResults || a.rightAuxArea.right<=a.rightAuxArea.left
	case a.layers.toggle:
		collapsed = a.visibleRightAuxiliary()!=auxiliaryLayers || a.rightAuxArea.right<=a.rightAuxArea.left
	case a.historyPanel.toggle:
		collapsed = a.visibleRightAuxiliary()!=auxiliaryHistory || a.rightAuxArea.right<=a.rightAuxArea.left
	default:
		return false
	}
	arrow := "›"
	if onLeft != collapsed {
		arrow = "‹"
	}
	fillColor(item.dc, item.bounds, editorColor)
	d := a.scale
	shape:=panelEarShape(int(item.bounds.right-item.bounds.left),int(item.bounds.bottom-item.bounds.top),d(3),d(5),onLeft)
	bounds:=rect{item.bounds.left+int32(shape.left),item.bounds.top,item.bounds.left+int32(shape.right),item.bounds.bottom}
	if bounds.right<=bounds.left || bounds.bottom<=bounds.top { return true }
	// The active ear is literally the same palette surface as its panel.
	// Inactive/collapsed ears remain identifiable, not falsely active.
	buttonColor,foreground:=panelColor,textColor
	if collapsed { buttonColor,foreground=uiColors["panelTabIdle"],mutedColor }
	if a.navigationHot(item) { buttonColor=uiColors["panelTabHover"] }
	// Extend the rounded outline beyond the attached side, then clip to
	// the child. Only the free end is rounded, with no border at the root.
	a.drawAttachedPanelEar(item.dc,bounds,shape,onLeft,buttonColor)
	if panelEarRootClosed(group,!collapsed) {
		root:=bounds.left
		if !onLeft { root=bounds.right-1 }
		fillColor(item.dc,rect{root,bounds.top,root+1,bounds.bottom},divider)
	}
	// Preserve the physical attachment and add a high-contrast accent
	// at the free end only when its panel/group is open.
	if !collapsed && bounds.bottom-bounds.top>int32(d(6)) && bounds.right-bounds.left>int32(d(5)) {
		stripe:=rect{bounds.left+int32(d(2)),bounds.top+int32(d(4)),bounds.left+int32(d(4)),bounds.bottom-int32(d(4))}
		if onLeft {
			stripe.left,stripe.right=bounds.right-int32(d(4)),bounds.right-int32(d(2))
		}
		fillColor(item.dc,stripe,selectionColor)
	}
	if group {
		drawText(item.dc, arrow+arrow, bounds, a.normalFont, foreground, 1)
		if item.state&16 != 0 {
			a.drawFocus(item.dc, bounds)
		}
		return true
	}
	// Auxiliary ears use captions only, centered vertically in the rail.
	caption := wideString(getText(item.handle))
	length, _, _ := getTextLen.Call(item.handle)
	font, _, _ := gdiSelect.Call(item.dc, a.railFont)
	align := gdi32.NewProc("SetTextAlign")
	previous, _, _ := align.Call(item.dc, 30) // TA_CENTER | TA_BASELINE
	gdiTextColor.Call(item.dc, foreground.win())
	gdiBkMode.Call(item.dc, 1)
	x := (bounds.left+bounds.right)/2 + int32(d(5))
	y := (bounds.top + bounds.bottom) / 2
	gdi32.NewProc("TextOutW").Call(item.dc, uintptr(x), uintptr(y), uintptr(unsafe.Pointer(caption)), length)
	align.Call(item.dc, previous)
	gdiSelect.Call(item.dc, font)
	if item.state&16 != 0 {
		a.drawFocus(item.dc, bounds)
	}
	return true
}

func (a *app) togglePanelSide(left bool) {
	// Manual interaction wins over the temporary overlay. Use the visible
	// state, so clicking a collapsed group's ear opens that group.
	hiddenLeft, hiddenRight := !a.effectiveLeftDock().collapsed, !a.effectiveRightDock().collapsed
	a.endTemporaryDocks()
	if left {
		a.leftDock.collapsed = hiddenLeft
		if !a.comparisonVisible() {
			a.view.endPageDrag()
		}
	} else {
		a.layoutAids.temporary = false
		if a.comparisonVisible() {a.comparison.right.collapsed=hiddenRight} else {a.rightAux.setGroupCollapsed(&a.rightDock, hiddenRight)}
	}
	a.layout()
	a.view.schedule()
}

func (a *app) effectiveLeftDock() dockVisibility {
	return temporaryDockVisibility(a.leftDock, a.docksTemporarilyCollapsed)
}

func (a *app) docksShouldExpand() bool {
	ready:=a.view!=nil && a.view.ready()
	if a.comparisonVisible() {return a.docksTemporarilyCollapsed || !a.leftDock.showsPrimary() || a.comparison.right.needsExpansion() || comparisonNeedsExpansion(a.comparisonManualThumbs(),a.comparisonThumbAvailability())}
	return docksNeedExpansion(a.leftDock,a.rightDock,a.rightAux.panel,ready && !a.comparisonVisible(),ready,a.docksTemporarilyCollapsed) ||
		comparisonNeedsExpansion(a.comparisonManualThumbs(),a.comparisonThumbAvailability())
}

func (a *app) dockCollapseCaption() string {
	if a.docksShouldExpand() {
		return a.uiText(uiRestoreBothDocks)
	}
	return a.uiText(uiCollapseBothDocks)
}

func (a *app) refreshTemporaryDocksButton() {
	if handle := a.headerControl(idHeaderCollapseDocks); handle != 0 {
		caption := a.dockCollapseCaption()
		if getText(handle)!=caption {
			setText(handle, caption)
			a.setTooltip(handle, caption)
		}
		invalidate(handle)
	}
}

// Caller performs its normal layout after ending the overlay.
func (a *app) endTemporaryDocks() bool {
	if !a.docksTemporarilyCollapsed {
		return false
	}
	a.docksTemporarilyCollapsed = false
	a.refreshTemporaryDocksButton()
	return true
}

func (a *app) toggleTemporaryDocks() {
	if a.busy || a.full {
		return
	}
	if a.saveInlineBefore(a.toggleTemporaryDocks) {
		return
	}
	// Explicit group-wide visibility always wins over a temporary panel.
	a.layoutAids.temporary = false
	if a.docksShouldExpand() {
		a.endTemporaryDocks()
		ready:=a.view.ready()
		if a.comparisonVisible() {
			a.leftDock.revealPrimary()
			a.comparison.right.reveal(a.comparison.right.panel)
			a.expandComparisonThumbnailPanels()
		} else {expandAvailableDocks(&a.leftDock,&a.rightDock,&a.rightAux,ready,ready,a.mode==idSearchTab)}
	} else {
		a.docksTemporarilyCollapsed = true
		a.cancelPageDrag()
	}
	a.layout()
	a.view.schedule()
	if a.comparisonVisible() { a.comparison.view.schedule() }
}

// The native panels stay on their existing sides. Layers has no dedicated
// approved symbol yet, so use the existing Objects icon with its own caption.
func (a *app) auxiliaryEarIcon(handle uintptr) string {
	switch handle {
	case a.thumbnailsToggle:
		return "i-nav_thumbnails"
	case a.resultsToggle:
		return "i-nav_search_pdf"
	case a.bookmarksToggle:
		return "i-nav_bookmarks"
	case a.layers.toggle:
		return "i-nav_objects"
	case a.historyPanel.toggle:
		return "i-history"
	}
	return ""
}


// Preserve existing tool order and availability. Only the groups that
// actually contain visible tools receive a separator.
func (a *app) toolNavigationLayout() (toolNavigationPlan, []int) {
	var ids, groups []int
	for _, tab := range workspaceTabs {
		if a.readOnly && !readerAllows(tab.id) || tab.needsPDF && !a.documentTools {
			continue
		}
		ids = append(ids,tab.id)
		group := 2
		switch tab.id {
		case idFileTab,idBrowseTab:
			group = 1
		case idSplitTab,idMergeTab,idPageOrderTool:
			group = 3
		}
		groups = append(groups,group)
		if tab.id==idFileTab && a.inlineFileOpen {
			for i:=range a.inlineFileButtons {ids=append(ids,idInlineFileFirst+i);groups=append(groups,group)}
		}
		if tab.id==idBrowseTab && a.inlineViewOpen {
			for i:=range a.inlineViewButtons {ids=append(ids,idInlineViewFirst+i);groups=append(groups,group)}
		}
	}
	d := a.scale
	plan := planToolNavigation(int(a.viewport.bottom-a.viewport.top), groups, d(10),d(5),d(39),d(27),d(25),d(7))
	return plan,ids
}

func (a *app) drawAttachedPanelEar(dc uintptr,bounds rect,shape panelEarGeometry,onLeft bool,body paletteColor) {
	outline:=bounds
	if onLeft { outline.left-=int32(shape.extension) } else { outline.right+=int32(shape.extension) }
	saved,_,_:=gdi32.NewProc("SaveDC").Call(dc)
	if saved!=0 {
		clipped,_,_:=gdi32.NewProc("IntersectClipRect").Call(dc,uintptr(bounds.left),uintptr(bounds.top),uintptr(bounds.right),uintptr(bounds.bottom))
		if clipped!=0 {
			rounded(dc,outline,shape.radius,body,divider)
			gdi32.NewProc("RestoreDC").Call(dc,saved)
			return
		}
		gdi32.NewProc("RestoreDC").Call(dc,saved)
	}
	// Safe square-ended fallback, still no closing stroke at the root.
	fillColor(dc,bounds,body)
	fillColor(dc,rect{bounds.left,bounds.top,bounds.right,bounds.top+1},divider)
	fillColor(dc,rect{bounds.left,bounds.bottom-1,bounds.right,bounds.bottom},divider)
	tip:=bounds.left
	if onLeft { tip=bounds.right-1 }
	fillColor(dc,rect{tip,bounds.top,tip+1,bounds.bottom},divider)
}
