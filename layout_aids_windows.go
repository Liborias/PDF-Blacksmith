package main

const (
	idLayoutAids = 233 + iota
	idToggleLayoutGrid
 // 235 is reserved by idFitOverviewPage; bookmark controls begin at 240.
 idToggleLayoutRulers = 239
)

type layoutAidsPanel struct {
	grid, rulers uintptr
 guides nativeGuidePanel
	temporary bool
	revision  uint64
}

func (a *app) buildLayoutAidsPanel() {
	section:=a.beginPropertySection(uiLayoutGrid, 15, uiLayoutGridHelp)
	section.detail=func()string{return a.uiText(uiMessage("win32.LayoutHelp.GridDetail"))+"\n\n"+a.uiText(uiMessage("win32.LayoutHelp.Planned"))}
	a.layoutAids.grid = a.uiButton(uiShowLayoutGrid, idToggleLayoutGrid, 16, 43, 34, bsAutoCheck)
	a.bindUIHelp(a.layoutAids.grid, layoutGridHelpKey(false))
	a.addPropertyIconHelpRow(81, uiIconHelpGridDefault, []propertyIconHelpItem{
		{a.layoutAids.grid, "i-toggle_grid", uiIconHelpGridToggle},
	})
	a.syncLayoutGridIcon()
 a.beginPropertySection(uiMessage("win32.LayoutHelp.Rulers"), 141, uiMessage("win32.LayoutHelp.RulerDetail"))
 a.layoutAids.rulers=a.uiButton(uiShowRulers,idToggleLayoutRulers,16,169,34,bsAutoCheck)
 a.addPropertyIconHelpRow(207,uiMessage("win32.LayoutHelp.RulerDetail"),[]propertyIconHelpItem{{a.layoutAids.rulers,"i-toggle_rulers",uiMessage("win32.LayoutHelp.RulerDetail")}})
 a.syncActiveRulers()
 a.buildGuidePanel()
}

func layoutGridCaptionKey(checked bool) uiMessage {
	if checked { return uiIconGridHide }
	return uiShowLayoutGrid
}

func layoutGridHelpKey(checked bool) uiMessage {
 if checked{return "win32.LayoutHelp.HideGrid"}
 return "win32.LayoutHelp.ShowGrid"
}

func (a *app) syncLayoutGridIcon() {
	handle := a.layoutAids.grid
	if handle == 0 { return }
	caption, detail := layoutGridCaptionKey(a.checked(handle)), uiIconHelpGridToggle
	if a.checked(handle) { detail = uiIconHelpGridShown }
	a.updatePropertyIconHelpItem(handle, "i-toggle_grid", detail)
	a.syncPropertyIconCaption(handle, caption)
	a.bindUIHelp(handle,layoutGridHelpKey(a.checked(handle)))
	if header:=a.headerControl(idToggleLayoutGrid); header!=0 {
		label:=a.uiText(caption)
		if getText(header)!=label { setText(header,label) }
		help:=a.uiText(layoutGridHelpKey(a.checked(handle)))
		if a.tooltipCaptions[header].label!=help { a.setTooltip(header,help) }
		invalidate(header)
	}
	a.refreshPropertyIconHelp()
}

// Grid visibility belongs to a tab, not a reader role or a native control.
func (v *documentView) layoutGridVisible() bool {
 tab:=v.app.activeTab
 if v.secondary {tab=v.app.comparison.tab}
 return tab!=nil && tab.gridVisible
}
func (a *app) syncActiveGridState() {
 if a.layoutAids.grid==0 {return}
 a.setChecked(a.layoutAids.grid,a.activeTab!=nil && a.activeTab.gridVisible)
 a.syncLayoutGridIcon()
}
func (a *app) toggleReaderGrid(v *documentView) {
 if a.busy || !v.ready() {return}
 tab:=a.activeTab
 if v.secondary {tab=a.comparison.tab}
 if tab==nil {return}
 tab.gridVisible=!tab.gridVisible
 if !v.secondary {a.syncActiveGridState()}
 v.invalidateCanvas()
 a.updateComparisonNavigation()
}
func (a *app) toggleLayoutGrid() {
 if a.busy || !a.view.ready() {return}
 a.toggleReaderGrid(a.view)
 if !a.comparisonVisible() && a.mode!=idLayoutAids {
  a.layoutAids.temporary=true
  a.layoutAids.revision++
  a.layout()
 }
}

func (a *app) effectiveRightDock() dockVisibility {
	if a.comparisonVisible() {return a.comparison.right.visibility(a.docksTemporarilyCollapsed,a.layoutAids.temporary)}
	return layoutAidsDockVisibility(a.rightDock,a.docksTemporarilyCollapsed,a.layoutAids.temporary)
}

func (a *app) layoutAidsOutsideClick(msg *winMessage) uint64 {
	if !a.layoutAids.temporary || (msg.message != 0x0202 && msg.message != 0x0205) {
		return 0 // Only completed left or right mouse clicks can dismiss the context.
	}
	child, _, _ := user32.NewProc("IsChild").Call(a.sidebar, msg.window)
	if child != 0 || msg.window == a.sidebar || msg.window == a.sidebarTitle {
		return 0
	}
	// The section's own floating help belongs to the temporary panel.
	if a.propertyHelp.anchor!=0 && a.propertyHelp.handle!=0 {
		anchorChild,_,_:=user32.NewProc("IsChild").Call(a.sidebar,a.propertyHelp.anchor)
		helpChild,_,_:=user32.NewProc("IsChild").Call(a.propertyHelp.handle,msg.window)
		if anchorChild!=0 && (msg.window==a.propertyHelp.handle || helpChild!=0) { return 0 }
	}
	return a.layoutAids.revision
}

func (a *app) dismissLayoutAids() bool {
	if !a.layoutAids.temporary {
		return false
	}
	a.layoutAids.temporary = false
	a.hidePropertyHelp(false)
	a.layout()
	return true
}

func (v *documentView) paintLayoutGrid(dc uintptr, page rect, size pageSize) {
	visible := rect{
		max(page.left, v.viewport.left), max(page.top, v.viewport.top),
		min(page.right, v.viewport.right), min(page.bottom, v.viewport.bottom),
	}
	if visible.left >= visible.right || visible.top >= visible.bottom {
		return
	}
	mask, _, _ := createSurfaceDC.Call(dc)
	if mask == 0 {
		return
	}
	defer deleteSurfaceDC.Call(mask)
	bitmap, _, _ := createSurfaceBitmap.Call(dc, 1, 1)
	if bitmap == 0 {
		return
	}
	defer gdiDelete.Call(bitmap)
	old, _, _ := gdiSelect.Call(mask, bitmap)
	if old == 0 || old == ^uintptr(0) {
		return
	}
	defer gdiSelect.Call(mask, old)
	fillColor(mask, rect{right: 1, bottom: 1}, paletteColor{83, 127, 153})

	paint := func(x, y, width, height int32, major bool) {
		opacity := uintptr(62)
		if major {
			opacity = 119
		}
		alphaBlend.Call(dc, uintptr(x), uintptr(y), uintptr(width), uintptr(height), mask, 0, 0, 1, 1, opacity<<16)
	}
	gap := float64(v.app.scale(5))
	visitLayoutGridLines(page.left, page.right, visible.left, visible.right, size.width, gap, func(x int32, major bool) {
		paint(x, visible.top, 1, visible.bottom-visible.top, major)
	})
	visitLayoutGridLines(page.top, page.bottom, visible.top, visible.bottom, size.height, gap, func(y int32, major bool) {
		paint(visible.left, y, visible.right-visible.left, 1, major)
	})
}

// Fallback for the existing grid control if no shared icon row is registered.
// Its normal paint path now uses drawTextIcon and the approved grid symbol.
func (a *app) drawLayoutGridOption(item *buttonDraw) bool {
	if item.handle==0 || item.handle!=a.layoutAids.grid || int(item.controlID)!=idToggleLayoutGrid { return false }
	bounds,d:=item.bounds,a.scale
	disabled:=item.state&4!=0
	checked:=a.checked(item.handle)
	style:=uiColors.navigation(panelColor,disabled,checked,a.navigationHot(item))
	fillColor(item.dc,bounds,style.fill)
	if style.accent && bounds.bottom-bounds.top>int32(d(4)) {
		fillColor(item.dc,rect{bounds.left,bounds.top+int32(d(2)),min(bounds.right,bounds.left+int32(max(1,d(2)))),bounds.bottom-int32(d(2))},selectionColor)
	}
	label:=getText(item.handle)
	layout:=layoutGridOption(int(bounds.right-bounds.left),int(bounds.bottom-bounds.top),d(6),d(17),d(14),d(6),a.captionWidth(label,a.normalFont))
	x,y:=int(bounds.left),int(bounds.top)
	if layout.checkSize>0 {
		check:=rect{int32(x+layout.checkLeft),int32(y+layout.checkTop),int32(x+layout.checkLeft+layout.checkSize),int32(y+layout.checkTop+layout.checkSize)}
		edge,ink:=divider,style.ink
		if checked && !disabled { edge,ink=selectionColor,selectionColor }
		rounded(item.dc,check,d(4),inputColor,edge)
		if checked { drawCheck(item.dc,check,ink) }
	}
	if layout.iconLeft>=0 {
		drawUIIcon(item.dc,"i-toggle_grid",x+layout.iconLeft,y+layout.iconTop,layout.iconSize,style.ink,style.fill)
	}
	if layout.textRight>layout.textLeft {
		drawText(item.dc,label,rect{bounds.left+int32(layout.textLeft),bounds.top,bounds.left+int32(layout.textRight),bounds.bottom},a.normalFont,style.ink,0x8000)
	}
	if item.state&16!=0 { a.drawFocus(item.dc,bounds) }
	return true
}
