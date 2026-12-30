package main

import "slices"

const (
	idLayoutAids = 233 + iota
	idToggleLayoutGrid
 // 235 is reserved by idFitOverviewPage; bookmark controls begin at 240.
 idToggleLayoutRulers = 239
)

type layoutAidsPanel struct {
	grid, rulers uintptr
 magnet [idDividerSnap-idMagnet+1]uintptr
 guides nativeGuidePanel
 guideTab *documentTab
 guideScope guideInspectorScope
 guideTemporary bool
 guideClickRelease bool // a consumed down without capture (locked guide or reader activation)
	temporary bool
	revision  uint64
}

func (a *app) buildLayoutAidsPanel() {
	section:=a.beginPropertySection(uiLayoutGrid, 15, uiLayoutGridHelp)
	section.detail=func()string{return a.uiText(uiMessage("win32.LayoutHelp.GridDetail"))+"\n\n"+a.uiText(uiMessage("win32.snap.gridHelp"))}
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
 a.buildMagnetPanel()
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

// Unit changes must refresh cached tooltips and the visible explanatory
// row, even when the grid is hidden. Do not change grid state or layout.
func (a *app) refreshLayoutGridMeasurementHelp() {
 a.syncLayoutGridIcon()
 if a.propertyHelp.anchor == 0 {return}
 for i := range a.propertySections {
  section := &a.propertySections[i]
  if section.title != uiLayoutGrid || section.help != a.propertyHelp.anchor {continue}
  body := a.propertyHelpText(section)
  if body != a.propertyHelp.body {
   a.propertyHelp.body = body
   setText(a.propertyHelp.text, multiline(body))
   a.updatePropertyHelp()
  }
  break
 }
}

// Grid visibility belongs to a tab, not a reader role or a native control.
func (v *documentView) layoutGridVisible() bool {
 tab:=v.app.activeTab
 if v.secondary {tab=v.app.comparison.tab}
 return !v.app.readOnly && tab!=nil && tab.gridVisible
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
  a.layoutAids.guideTemporary=false
  a.layoutAids.revision++
  a.layout()
 }
}

func (a *app) effectiveRightDock() dockVisibility {
	if a.comparisonVisible() {return a.comparison.right.visibility(a.docksTemporarilyCollapsed,a.layoutAids.temporary)}
	return layoutAidsDockVisibility(a.rightDock,a.docksTemporarilyCollapsed,a.layoutAids.temporary)
}

func (a *app) layoutAidsOutsideClick(msg *winMessage) uint64 {
 if msg.message!=0x0202&&msg.message!=0x0205{return 0}
 if msg.message==0x0202&&a.handDragging(){return 0}
 p:=&a.layoutAids
 selected:=a.guideInspectorValid()
 if !p.temporary&&!selected{return 0}
 if a.guideGesture.view!=nil||p.guideClickRelease&&msg.message==0x0202{return 0}
 // The ruler corner and creation strips do not count as a click outside
 // a guide. In an explicit inspector only a canvas left release clears.
 canvasLeft:=false
 if msg.window==a.window&&a.view!=nil{
  x,y:=int32(int16(msg.lParam)),int32(int16(msg.lParam>>16))
  readers:=[]*documentView{a.view}
  if a.comparisonVisible(){readers=append(readers,a.comparison.view)}
  for _,v:=range readers{
   if v==nil{continue}
   strips:=v.rulerStrips
   if strips.visible&&(contains(nativeRulerRect(strips.corner),x,y)||contains(nativeRulerRect(strips.horizontal),x,y)||contains(nativeRulerRect(strips.vertical),x,y)){return 0}
   canvasLeft=canvasLeft||msg.message==0x0202&&contains(v.viewport,x,y)
  }
 }
 if guideInspectorOutside(p.temporary,selected,canvasLeft,false)==guideInspectorKeep{return 0}
	child, _, _ := user32.NewProc("IsChild").Call(a.sidebar, msg.window)
	if child != 0 || msg.window == a.sidebar || msg.window == a.sidebarTitle {
		return 0
	}
	// The context strip belongs to the same guide; its clicks must not dismiss the inspector.
	if p:=a.guideContextStrip; p.session.view!=nil && (msg.window==p.handle || slicesContainsGuideButton(p.buttons,msg.window)){return 0}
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
	if a.layoutAids.guideTab!=nil{a.clearGuideInspectorSelection()}
	a.layoutAids.temporary = false
	a.layoutAids.guideTemporary=false
	a.hidePropertyHelp(false)
	a.syncGuidePanel()
	a.layout()
	return true
}

func (v *documentView) paintLayoutGrid(dc uintptr, page rect, size pageSize) {
	if v.app.readOnly { return }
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

	paint := func(x, y, width, height int32, tier layoutGridTier) {
		opacity := uintptr(62)
		switch tier {case gridPrimary: opacity=119;case gridSecondary: opacity=88}
		alphaBlend.Call(dc, uintptr(x), uintptr(y), uintptr(width), uintptr(height), mask, 0, 0, 1, 1, opacity<<16)
	}
	gap := float64(v.app.scale(5))
	visitAdaptiveLayoutGridLines(page.left, page.right, visible.left, visible.right, size.width, gap, v.app.measurementUnit, func(x int32, tier layoutGridTier) {
		paint(x, visible.top, 1, visible.bottom-visible.top, tier)
	})
	visitAdaptiveLayoutGridLines(page.top, page.bottom, visible.top, visible.bottom, size.height, gap, v.app.measurementUnit, func(y int32, tier layoutGridTier) {
		paint(visible.left, y, visible.right-visible.left, 1, tier)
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

func slicesContainsGuideButton(buttons [4]uintptr,h uintptr)bool{
 for _,b:=range buttons{if b!=0&&b==h{return true}}
 return false
}
func (a *app) clearGuideInspectorSelection(){
 p:=&a.layoutAids
 if a.view!=nil&&p.guideTab!=nil&&a.activeTab==p.guideTab&&a.view.generation==p.guideScope.generation{
  a.view.guideSelection.clear()
  a.view.invalidateOverlay(a.view.viewport)
 }
 if p.guideTab!=nil{p.revision++}
 p.guideTab=nil;p.guideScope=guideInspectorScope{}
 p.guideTemporary=false
}
func (a *app) guideInspectorValid()bool{
 p,v:=&a.layoutAids,a.view
 if v==nil||p.guideTab==nil||a.activeTab!=p.guideTab||!v.ready()||v.overview||!slices.Contains(v.order,p.guideScope.source){return false}
 return p.guideScope.valid(v.guideSelection.source,v.page,v.generation,v.guideSelection)
}
// Called before layout or when viewport/page changes. Do not recursively
// lay out inside this function; the caller owns the layout transaction.
func (a *app) refreshGuideInspector()bool{
 p:=&a.layoutAids
 if p.guideTab==nil{return false}
 if v:=a.view;v!=nil&&a.activeTab==p.guideTab&&v.generation==p.guideScope.generation{v.guideSelection.reconcile(&v.guides,p.guideScope.source)}
 if a.guideInspectorValid()&&(!p.guideTemporary||p.temporary){return false}
 wasTemporary:=p.guideTemporary&&p.temporary
 a.clearGuideInspectorSelection()
 if wasTemporary{p.temporary=false;a.hidePropertyHelp(false)}
 return wasTemporary
}
// The saved dock state, ignoring the temporary Layout Aids override.
func (a *app) guideInspectorBaseVisible()bool{
 if a.comparisonVisible(){return a.comparison.right.visibility(a.docksTemporarilyCollapsed,false).showsPrimary()}
 return layoutAidsDockVisibility(a.rightDock,a.docksTemporarilyCollapsed,false).showsPrimary()
}

// A capture may switch the contents of an existing right properties slot
// but must not resize the reader or trigger layout(), which cancels capture
// and invalidates the pinned page transform. Otherwise reveal on release.
func (a *app) previewGuideInspector(g *nativeGuideGesture){
 p:=&a.layoutAids
 if g==nil||g.view==nil{return}
 if !guideInspectorCanPreview(g.view==a.view&&!g.view.secondary,a.guideInspectorBaseVisible()&&a.settingsWidth>0,a.preferredSettingsWidth()==a.scale(panelWidth),p.temporary,a.full,a.busy)||a.mode==idLayoutAids{return}
 p.temporary=true
 p.revision++
 g.inspectorRevision=p.revision
 a.hidePropertyHelp(false)
 a.syncGuidePanel()
 a.layoutPropertiesSidebar()
 a.layoutPanel()
 a.layoutFooterInfo()
}
func (a *app) cancelGuideInspectorPreview(revision uint64){
 p:=&a.layoutAids
 if revision==0||revision!=p.revision||!p.temporary{return}
 p.temporary=false
 p.revision++
 a.hidePropertyHelp(false)
 a.layoutPropertiesSidebar()
 a.layoutPanel()
 a.layoutFooterInfo()
}

// The secondary reader can finish a valid guide gesture in its original
// geometry. Transfer only the resulting visible IDs after activating
// that exact document, not the old cursor or generation.
func (a *app) guideCanvasSelectionChanged(v *documentView){
 if v==nil{return}
 if v.secondary{
  tab:=v.rulerTab()
  if tab==nil||!a.comparisonVisible()||v!=a.comparison.view{return}
  selection:=layoutGuideSelection{source:v.guideSelection.source,ids:slices.Clone(v.guideSelection.ids)}
  a.selectDocumentTab(tab)
  if a.activeTab!=tab||!a.view.ready(){return}
  v=a.view
  if !slices.Contains(v.order,selection.source){return}
  v.guideSelection=restoreGuideCanvasSelection(&v.guides,selection)
 }
 a.guideSelectionChanged(v)
}

func (a *app) guideSelectionChanged(v *documentView){
 if v==nil{return}
 v.invalidateOverlay(v.viewport)
 // The shared properties dock always belongs to the active document.
 if v!=a.view||v.secondary||a.activeTab==nil{return}
 p:=&a.layoutAids
 if len(v.guideSelection.ids)==0{
  if p.guideTemporary&&p.temporary{a.dismissLayoutAids();return}
  a.clearGuideInspectorSelection()
  a.syncGuidePanel()
  return
 }
 p.guideTab=a.activeTab
 p.guideScope=guideInspectorScope{v.guideSelection.source,v.page,v.generation}
 p.revision++
 if guideInspectorNeedsTemporary(a.mode==idLayoutAids,a.guideInspectorBaseVisible())&&!a.full&&!a.busy{
  wasOpen:=p.temporary
  p.temporary=true;p.guideTemporary=true
  a.syncGuidePanel()
  if !wasOpen{a.layout()}
 }else{
  p.guideTemporary=false
  a.syncGuidePanel()
 }
}

func (a *app) finishLayoutAidsOutsideClick(revision uint64){
 if revision==0||a.layoutAids.revision!=revision{return}
 if a.dismissLayoutAids(){return}
 if a.guideInspectorValid(){a.clearGuideInspectorSelection();a.syncGuidePanel()}
}
func (a *app) guideInspectorEscape(msg *winMessage)bool{
 if msg.message!=0x0100||msg.wParam!=0x1b||a.busy||a.inlineDirty()||a.inlineCurrent()!=nil||a.comparisonWheelBlocked()||!a.guideInspectorValid(){return false}
 if msg.window!=a.window&&msg.window!=a.sidebar&&msg.window!=a.sidebarTitle{
  child,_,_:=user32.NewProc("IsChild").Call(a.sidebar,msg.window)
  if child==0{return false}
 }
 if a.layoutAids.temporary{a.dismissLayoutAids()}else{a.clearGuideInspectorSelection();a.syncGuidePanel()}
 setFocus.Call(a.window)
 return true
}
