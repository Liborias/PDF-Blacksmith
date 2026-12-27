package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unsafe"
)

const (
	idCompareOpen = 455 + iota
	idCompareTitleLeft
	idCompareTitleRight
	idCompareThumbsLeft
	idCompareThumbsRight
	idComparePrevLeft
	idComparePrevRight
	idCompareNextLeft
	idCompareNextRight
)

const idCompareLocalBase = 2400

var comparisonLocalActions = [...]int{idHeaderFlow, idHeaderOverview, idReaderZoomOut, idHeaderZoomPercent, idReaderZoomIn, idHeaderActualSize, idHeaderFitPage, idHeaderFitWidth, idToggleLayoutGrid, idToggleLayoutRulers, idToggleLayoutGuides}

type comparisonPane struct {
	title, thumbs, previous, next, location, pageInput, selection uintptr
	local [len(comparisonLocalActions)]uintptr
	localMenu uintptr
	searchInput, searchClear, searchCount, searchPrevious, searchNext uintptr
 searchGlyph rect
 footerPlan [10]comparisonFooterSlot
 footerSelection comparisonFooterSlot
 footerInitialized bool
	localMode int
	hiddenThumbs                            bool
	rail, footer                            rect
	thumbsVisible                           bool
}

type documentComparison struct {
	surfaces [2]comparisonSurfaceTransfer
	right comparisonRightDock
	tabs          [2]*documentTab
	panes         [2]comparisonPane
	view          *documentView
	tab           *documentTab
	button        uintptr
	thumbnailArea rect
	canvasFocused bool
}

func (a *app) buildComparison(className *uint16) bool {
	c := &a.comparison
	v := newDocumentView(a)
	v.secondary = true
	v.thumbnailSidebar, _, _ = createWindow.Call(0x10000, uintptr(unsafe.Pointer(className)), 0,
		wsChild|0x02000000|0x04000000, 0, 0, 1, 1, a.window, 0, a.instance, 0)
	if v.thumbnailSidebar == 0 {
		return false
	}
	c.view = v
	v.search.events=make(chan searchUpdate,8)
	v.overviewBar = a.addPanelScrollbar(a.window, v.scrollOverview)
	a.controlParent = v.thumbnailSidebar
	v.buildThumbnails()
	a.controlParent = 0
	for i := range c.panes {
		p := &c.panes[i]
		// A passive status label, not a document-switch button.
		p.title = a.add("STATIC","",0,0,0,1,22,0x4000|0x100,0,a.normalFont)
		p.thumbs = a.shellButton(uiThumbnails, idCompareThumbsLeft+i, sidebarRailWidth, 0x04000000)
		watchNavigationHover(p.thumbs)
		p.previous = a.button("‹", idComparePrevLeft+i, 0, 0, 1, 0)
		p.next = a.button("›", idCompareNextLeft+i, 0, 0, 1, 0)
		p.location = a.add("STATIC","",0,0,0,1,22,0x4000|0x100,0,a.normalFont)
		p.pageInput=a.edit(0,0,48,false)
		p.selection=a.label("",0,0,120,false)
		p.searchInput=a.edit(0,0,1,false)
		sendMessage.Call(p.searchInput,0x00c5,256,0)
		a.bindUICue(p.searchInput,uiSearchPrompt)
		p.searchClear=a.button("×",idCompareLocalBase+2*len(comparisonLocalActions)+2+i,0,0,1,0)
		watchNavigationHover(p.searchClear)
		a.bindUIHelp(p.searchClear,uiClear)
		p.searchCount=a.label("",0,0,1,false)
		p.searchPrevious=a.button("↑",idCompareLocalBase+2*len(comparisonLocalActions)+4+i*2,0,0,1,0)
		p.searchNext=a.button("↓",idCompareLocalBase+2*len(comparisonLocalActions)+5+i*2,0,0,1,0)
		watchNavigationHover(p.searchPrevious);watchNavigationHover(p.searchNext)
		a.bindUIHelp(p.searchPrevious,uiPreviousMatch);a.bindUIHelp(p.searchNext,uiNextMatch)
		a.setTooltip(p.pageInput,a.uiText(uiGoToPage))
		p.localMenu = a.button("…", idCompareLocalBase+2*len(comparisonLocalActions)+i, 0, 0, 1, 0)
		watchNavigationHover(p.localMenu)
		for j := range p.local {
			p.local[j] = a.button("", idCompareLocalBase+i*len(p.local)+j, 0, 0, 1, 0)
			watchNavigationHover(p.local[j])
		}
	}
	return true
}

func (a *app) comparisonVisible() bool {
	return !a.full && a.comparison.tabs[0] != nil
}

func (a *app) chooseComparison() {
	if a.busy {
		return
	}
	c := &a.comparison
	if c.tabs[0] != nil {
		a.endComparison()
		a.layout()
		a.updateActions()
		return
	}
	if !a.view.ready() {
		return
	}
	var tabs []*documentTab
	var paths []string
	for _, tab := range a.tabs {
		if tab != a.activeTab {
			tabs = append(tabs, tab)
			paths = append(paths, a.contentOf(tab).path)
		}
	}
	var items []popupItem
	for _, label := range comparisonDocumentLabels(paths) {
		items = append(items, popupItem{label: label})
	}
	if len(tabs) == 0 {
		return
	}
	selected := 0
	if len(tabs) > 1 {
		selected = a.trackPopup(c.button, 300, items)
	}
	if selected >= 0 && selected < len(tabs) {
		c.right = newComparisonRightDock(a.rightDock,a.rightAux.panel)
		if a.mode==idSearchTab && !c.right.collapsed {c.right.reveal(auxiliaryResults)}
		c.tabs = [2]*documentTab{a.activeTab, tabs[selected]}
		a.layout()
		a.updateActions()
	}
}

func (a *app) endComparison() {
	a.setComparisonTab(nil)
	c := &a.comparison
	c.tabs = [2]*documentTab{}
	c.right = comparisonRightDock{}
	a.syncSearchAuxiliary()
	c.canvasFocused = false
	for i := range c.panes {
		c.panes[i].hiddenThumbs = false
	}
}

func (a *app) setComparisonTab(tab *documentTab) {
	c := &a.comparison
	if c.tab == tab {
		return
	}
	v := c.view
	a.cancelPageDrag()
	if c.tab != nil {
		v.storeReadingPosition(c.tab)
		v.parkThumbnails(c.tab)
		v.parkReading(c.tab)
		v.parkSearch(c.tab)
		// The secondary reader has no shared edit control.
		// Local input changes keep the document's raw query on its tab.
		c.tab.content = v.documentContent
		if v.readerError != "" {
			c.tab.status, c.tab.documentInfo = v.readerError, v.readerError
		}
	}
	c.tab = tab
	c.canvasFocused = false
	v.resetSearch()
	v.resetRendering()
	v.documentContent = emptyDocument()
	v.scrollX, v.scrollY = 0, 0
	if tab != nil {
		v.documentContent = tab.content
		v.secondaryBox = max(0, tab.screenBox)
		if !v.sourceUnchanged() {
			v.invalidSource = true
		}
		v.restoreParkedThumbnails(tab)
		v.restoreParkedReading(tab)
		v.restoreParkedSearch(tab)
		v.resumeReader()
	}
	if tab!=nil {
		v.updatePageListForSwitch(tab.thumbnailTop)
	} else if a.thumbnailSwitchDepth>0 {
		// During an A/B role exchange, the secondary reader is briefly
		// detached. Publish its final count only after reattachment.
		a.secondaryThumbnailListPending=true
	} else {
		v.updatePageList()
	}
	v.rebuild(false)
}

func (v *documentView) storeReadingPosition(tab *documentTab) {
	w, h := v.viewportSize()
	tab.anchor, tab.hasAnchor = v.spread.anchor(v.scrollX+w/2, v.scrollY+h/2)
	pane := v.app.scrollPanes[v.pageList]
	_, _, tab.thumbnailTop = pane.lines()
}

func (v *documentView) restoreReadingPosition(tab *documentTab) {
	if tab == nil || !v.ready() {
		return
	}
	if tab.hasAnchor {
		w, h := v.viewportSize()
		v.restore(tab.anchor, w/2, h/2)
	}
	v.restoreThumbnailTop(tab.thumbnailTop)
}

func (a *app) layoutComparison() rect {
	c := &a.comparison
	show := a.comparisonVisible()
	for i := range c.panes {
		p:=&c.panes[i]
		p.rail,p.footer,p.thumbsVisible=rect{},rect{},false
 p.footerInitialized=false
		for _, handle := range []uintptr{p.title, p.previous, p.next, p.location,p.pageInput,p.selection} {
			if !show {showControl(handle,false)}
		}
		if !show { showControl(p.thumbs,false) }
		if !show {
			for _, h := range p.local { showControl(h,false) }
			for _,h:=range []uintptr{p.localMenu,p.searchInput,p.searchClear,p.searchCount,p.searchPrevious,p.searchNext}{showControl(h,false)}
		}
		p.localMode=0
	}
	c.thumbnailArea = rect{}
	if !show {
		showControl(c.view.thumbnailSidebar, false)
		showControl(c.view.overviewBar.handle, false)
		return a.viewport
	}

	other := c.tabs[0]
	if other == a.activeTab {
		other = c.tabs[1]
	}
	attached := c.tab != other
	a.setComparisonTab(other)
	activeArea := a.viewport
	d := a.scale
	// Split only the document viewport. The outer dock rectangles remain
	// owned by layoutDocumentPanels even when active readers switch.
	hidden:=comparisonHiddenThumbs(a.comparisonManualThumbs(),a.comparisonThumbAvailability(),a.docksTemporarilyCollapsed)
	columns := comparisonColumns(int(a.viewport.left),int(a.viewport.right),d(51),d(115),d(sidebarRailWidth),hidden)
	for i, column := range columns {
		pane:=rect{int32(column.left),a.viewport.top,int32(column.right),a.viewport.bottom}
		p, tab := &c.panes[i], c.tabs[i]
		// Reclaim the former title band. The bottom strip belongs to the
		// whole local document column, not just its raster viewport.
		pane.bottom=max(pane.top,pane.bottom-int32(d(32)))
		p.footer=rect{pane.left,pane.bottom,pane.right,a.viewport.bottom}
		var thumbs rect
		if column.railLeft>column.left {
			thumbs = rect{pane.left, pane.top, int32(column.railLeft), pane.bottom}
		}
		p.thumbsVisible=thumbs.right>thumbs.left && thumbs.bottom>thumbs.top
		p.rail=rect{int32(column.railLeft),pane.top,int32(column.documentLeft),pane.bottom}
		pane.left=int32(column.documentLeft)
		// Full row, compact menu, or global fallback.
		p.localMode=comparisonLocalMode(int(pane.right-pane.left),int(pane.bottom-pane.top),d(4),d(26),d(54),d(3),d(32),d(80))
		for _,h:=range p.local {showControl(h,p.localMode==2)}
		showControl(p.localMenu,p.localMode==1)
		if p.localMode==2 {
			left := int(pane.left)+d(4)
			for j,h := range p.local {
				width := d(26)
				if comparisonLocalActions[j]==idHeaderZoomPercent { width=d(54) }
				place(h,left,int(pane.top)+d(3),width,d(26))
				showControl(h,true)
				left+=width+d(3)
			}
			pane.top+=int32(d(32))
		} else if p.localMode==1 {
			place(p.localMenu,int(pane.left)+d(4),int(pane.top)+d(3),min(d(100),int(pane.right-pane.left)-2*d(4)),d(26))
			showControl(p.localMenu,true)
			pane.top+=int32(d(32))
		}
		earWidth:=int(p.rail.right-p.rail.left)
		earTop:=d(10)
		if i==0 && a.comparisonLeftGroupOnRail(p.rail) { earTop+=d(36) }
		earHeight:=min(max(d(71),a.captionWidth(a.uiText(uiThumbnails),a.labelFont)+d(28)),max(0,int(p.rail.bottom-p.rail.top)-earTop))
		earShown:=earWidth>=d(12) && earHeight>=d(40)
		if earShown {
			place(p.thumbs,int(p.rail.left),int(p.rail.top)+earTop,earWidth,earHeight)
			a.setTooltip(p.thumbs,a.uiText(uiThumbnails)+" — "+filepath.Base(a.contentOf(tab).path))
		}
		showControl(p.thumbs,earShown)
		invalidate(p.thumbs)
		if tab == a.activeTab {
			a.thumbnailArea, activeArea = thumbs, pane
		} else {
			c.thumbnailArea = thumbs
			a.layoutComparisonThumbnails(thumbs)
			c.view.resize(pane)
			c.view.updateOverviewBar()
			if attached {
				c.view.restoreReadingPosition(tab)
				c.view.changedViewport()
			}
		}
	}
	a.updateComparisonNavigation()
	return activeArea
}

func (a *app) comparisonManualThumbs() [2]bool {
	return [2]bool{a.comparison.panes[0].hiddenThumbs,a.comparison.panes[1].hiddenThumbs}
}

func (a *app) comparisonThumbAvailability() (available [2]bool) {
	if !a.comparisonVisible() { return available }
	for i,tab:=range a.comparison.tabs {
		if tab==a.activeTab { available[i]=a.view.ready() } else if a.comparison.tab==tab && a.comparison.view!=nil {
			available[i]=a.comparison.view.ready()
		}
	}
	return available
}

func (a *app) expandComparisonThumbnailPanels() {
	manual:=expandComparisonThumbs(a.comparisonManualThumbs(),a.comparisonThumbAvailability())
	for i:=range manual { a.comparison.panes[i].hiddenThumbs=manual[i] }
}

func (a *app) paintComparisonRails(dc uintptr) {
	if !a.comparisonVisible() { return }
	for i,p:=range a.comparison.panes {
		r:=p.rail
		if r.right>r.left && r.bottom>r.top {
			fillColor(dc,r,editorColor)
			fillColor(dc,rect{r.left,r.top,r.left+1,r.bottom},divider)
		}
		r=p.footer
		if r.right>r.left && r.bottom>r.top {
			fillColor(dc,r,canvasColor)
			ink:=divider
			thickness:=int32(1)
			if a.comparison.tabs[i]==a.activeTab { ink=selectionColor; thickness=int32(max(2,a.scale(3))) }
			fillColor(dc,rect{r.left,r.top,r.right,min(r.bottom,r.top+thickness)},ink)
   if g:=p.searchGlyph;g.right>g.left {fillColor(dc,g,inputColor);size:=min(a.scale(13),int(g.bottom-g.top)-2);if size>0 {drawUIIcon(dc,"i-search",int(g.left)+(int(g.right-g.left)-size)/2,int(g.top)+(int(g.bottom-g.top)-size)/2,size,mutedColor,inputColor)}}
		}
	}
}

func (a *app) layoutComparisonThumbnails(bounds rect) {
	v := a.comparison.view
	show := bounds.right > bounds.left && v.ready()
	if show {
		w, h := int(bounds.right-bounds.left), int(bounds.bottom-bounds.top)
		place(v.thumbnailSidebar, int(bounds.left), int(bounds.top), w, h)
		v.layoutThumbnails(w, h)
	}
	showControl(v.thumbnailSidebar, show)
}

func (a *app) setComparisonLabel(handle uintptr, value string) {
	if getText(handle) != value {
		setText(handle, value)
	}
}

func (a *app) updateComparisonNavigation() {
	c := &a.comparison
	if c.view == nil {
		return
	}
	label := a.uiText(uiStartSideBySide)
	if c.tabs[0] != nil {
		label = a.uiText(uiStopSideBySide)
	}
	a.setComparisonLabel(c.button, label)
	setEnabled(c.button, !a.busy && (c.tabs[0] != nil || a.view.ready() && len(a.tabs) > 1))
	if !a.comparisonVisible() || c.tab == nil {
		return
	}
	for i, tab := range c.tabs {
		v, p := c.view, &c.panes[i]
		if tab == a.activeTab {
			v = a.view
		}
		path:=a.contentOf(tab).path
		name:=filepath.Base(path)
		for _,other:=range c.tabs {
			if other!=nil && other!=tab && strings.EqualFold(name,filepath.Base(a.contentOf(other).path)) {
				name+=" · "+filepath.Dir(path)
				break
			}
		}
		if a.documentTabDirty(tab) { name+=" *" }
		if tab==a.activeTab { name="● "+name }
		a.setComparisonLabel(p.title,name)
		for _,handle:=range []uintptr{p.title,p.location} {
			if a.tooltipCaptions[handle].label!=path { a.setTooltip(handle,path) }
		}
		setEnabled(p.previous, v.ready() && v.page > 0)
		setEnabled(p.next, v.ready() && v.page+1 < len(v.order))
		setEnabled(p.thumbs, v.ready())
		setEnabled(v.pageList, v.ready())
		location := ""
		if v.ready() {
			location = fmt.Sprintf("/ %d · %.0f%%",len(v.order),v.displayedZoomPercent())
		}
		a.setComparisonLabel(p.location, location)
		focus,_,_:=user32.NewProc("GetFocus").Call()
		if focus!=p.pageInput {a.setComparisonLabel(p.pageInput,pageNumberText(v))}
		setEnabled(p.pageInput,v.ready()&&!a.busy)
		setEnabled(p.searchInput,v.ready()&&!a.busy)
		setEnabled(p.searchClear,v.ready()&&!a.busy)
		search:=&v.search
		count:=""
		if search.query!="" {count=fmt.Sprintf("%d / %d",max(0,search.selected()+1),max(search.total,len(search.rows)));if search.task!=nil || search.pending!="" {count+="…"}}
		a.setComparisonLabel(p.searchCount,count)
		for _,h:=range []uintptr{p.searchPrevious,p.searchNext}{setEnabled(h,v.ready()&&!a.busy&&len(search.rows)>0)}
		a.syncComparisonSearchInput(i,tab.query)
		a.setComparisonLabel(p.selection,a.pageSelectionCaption(v))
  a.layoutComparisonFooter(p,tab.query!="",v.ready()&&!a.busy&&len(search.rows)>0)
		a.setComparisonLabel(p.localMenu,a.uiText(uiView)+" …")
		if a.tooltipCaptions[p.localMenu].label!=a.uiText(uiView) {a.setTooltip(p.localMenu,a.uiText(uiView))}
		setEnabled(p.localMenu,v.ready()&&!a.busy)
		for j,h := range p.local {
			key, _, _ := comparisonLocalVisual(v,comparisonLocalActions[j])
			caption := a.uiText(key)
			if comparisonLocalActions[j]==idHeaderZoomPercent { caption=fmt.Sprintf("%.0f %%",v.displayedZoomPercent()) }
			a.setComparisonLabel(h,caption)
			if a.tooltipCaptions[h].label!=a.uiText(key) { a.setTooltip(h,a.uiText(key)) }
			setEnabled(h,v.ready()&&!a.busy)
			invalidate(h)
		}
	}
}

func (a *app) comparisonCommand(id, notification int) bool {
	if notification != 0 {
		return false
	}
	if id>=idCompareLocalBase+2*len(comparisonLocalActions)+4 && id<idCompareLocalBase+2*len(comparisonLocalActions)+8 {
		index:=id-idCompareLocalBase-2*len(comparisonLocalActions)-4
		if a.comparisonVisible() && !a.busy {
			tab:=a.comparison.tabs[index/2];v:=a.comparison.view
			if tab==a.activeTab {v=a.view} else if tab!=a.comparison.tab {return true}
			step:=-1;if index%2!=0 {step=1};v.stepSearch(step)
		}
		return true
	}
	if id>=idCompareLocalBase+2*len(comparisonLocalActions)+2 && id<idCompareLocalBase+2*len(comparisonLocalActions)+4 {
		i:=id-idCompareLocalBase-2*len(comparisonLocalActions)-2
		if a.comparisonVisible() && !a.busy {setText(a.comparison.panes[i].searchInput,"");a.comparisonSearchChanged(a.comparison.panes[i].searchInput)}
		return true
	}
	if id>=idCompareLocalBase+2*len(comparisonLocalActions) && id<idCompareLocalBase+2*len(comparisonLocalActions)+2 {
		a.showComparisonLocalMenu(id-idCompareLocalBase-2*len(comparisonLocalActions))
		return true
	}
	if id >= idCompareLocalBase && id < idCompareLocalBase+2*len(comparisonLocalActions) {
		a.runComparisonLocal(id-idCompareLocalBase)
		return true
	}
	if id == idCompareOpen {
		a.chooseComparison()
		return true
	}
	if id < idCompareThumbsLeft || id > idCompareNextRight || !a.comparisonVisible() {
		return false
	}
	c := &a.comparison
	i := (id - idCompareTitleLeft) % 2
	tab := c.tabs[i]
	v := c.view
	if tab == a.activeTab {
		v = a.view
	}
	switch id {
	case idCompareThumbsLeft, idCompareThumbsRight:
		if !v.ready() || a.busy { return true }
		// A click on a temporarily hidden strip reveals it. Manual
		// interaction wins over the global overlay, not the saved state.
		temporary:=a.endTemporaryDocks()
		if temporary { c.panes[i].hiddenThumbs=false } else {
			c.panes[i].hiddenThumbs = !c.panes[i].hiddenThumbs
		}
		a.layout()
		a.view.schedule()
		c.view.schedule()
	case idComparePrevLeft, idComparePrevRight:
		v.gotoPage(v.page-1, false)
	case idCompareNextLeft, idCompareNextRight:
		v.gotoPage(v.page+1, false)
	}
	return true
}

func (a *app) thumbnailView(handle uintptr) *documentView {
	if v := a.view; v != nil && v.pageList == handle {
		return v
	}
	if v := a.comparison.view; v != nil && v.pageList == handle {
		return v
	}
	return nil
}

func (a *app) pointer(msg uint32, param uintptr) bool {
	if a.guidePointer(msg, param) {
		return true
	}
	a.view.proofPointer(msg, param)
	if a.comparisonVisible() {
		v := a.comparison.view
		if a.view.selection.active() || a.view.contentMove.pick.source != 0 || a.objects.pressed || a.objects.crop.dragging || a.view.dragging {
			if a.view.pointer(msg, param) {
				return true
			}
			return v.pointer(msg, param)
		}
		if msg == 0x0201 || msg == 0x0207 {
			x, y := int32(int16(param)), int32(int16(param>>16))
			inOther:=contains(v.viewport,x,y)
			// A first left click activates the other document only. The
			// existing selectDocumentTab transaction guards unsaved inline
			// work and may defer the switch until that edit has completed.
			if comparisonClickActivates(msg==0x0201,inOther,v.ready() && a.comparison.tab!=nil,a.busy,v.dragging || v.selection.active()) {
				target:=a.comparison.tab
				continueGesture := !v.overview && !a.inlineDirty() && (v.handAt(x, y) ||
					a.mode == idBrowseTab || a.mode == idTextTab && a.canvasTextCursor && a.textTool.mode == textObject)
				a.selectDocumentTab(target)
				if continueGesture && a.activeTab==target && !a.busy && contains(a.view.viewport,x,y) {
					return a.view.pointer(msg,param)
				}
				return true
			}
			a.comparison.canvasFocused = inOther
		}
		if v.pointer(msg, param) {
			return true
		}
	}
	return a.view.pointer(msg, param)
}

// A wheel over the secondary canvas belongs to that document, not to
// the old active reader. Never replay a queued gesture into a different tab.
func (a *app) comparisonWheelBlocked() bool {
	v := a.view
	other := a.comparison.view
	return v.selection.active() || v.contentMove.pick.source != 0 ||
		a.objects.pressed || a.objects.crop.dragging || v.dragging ||
		v.pageDrag.pressed || (other != nil && (other.dragging || other.selection.active() || other.pageDrag.pressed))
}

func (a *app) activateComparisonWheel(delta int, control bool, pos point, tick uint32) {
	source, target := a.activeTab, a.comparison.tab
	if delta == 0 || source == nil || target == nil || !a.comparisonVisible() ||
		!comparisonClickActivates(true, contains(a.comparison.view.viewport, pos.x, pos.y),
			a.comparison.view.ready(), a.busy, a.comparisonWheelBlocked()) {
		return
	}
	screen := pos
	if ok, _, _ := user32.NewProc("ClientToScreen").Call(a.window, uintptr(unsafe.Pointer(&screen))); ok == 0 {
		return
	}
	apply := func(deferred bool) {
		if a.busy || !a.comparisonVisible() || a.activeTab != source ||
			a.comparison.tab != target || !a.comparison.view.ready() || a.comparisonWheelBlocked() {
			return
		}
		if deferred {
			var current point
			ok, _, _ := user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&current)))
			if ok == 0 || !comparisonWheelReplayAllowed(deferred, current == screen) {
				return
			}
		}
		client := screen
		if ok, _, _ := user32.NewProc("ScreenToClient").Call(a.window, uintptr(unsafe.Pointer(&client))); ok == 0 ||
			!contains(a.comparison.view.viewport, client.x, client.y) {
			return
		}
		a.selectDocumentTab(target)
		if a.activeTab != target || a.busy || !a.comparisonVisible() || !a.view.ready() {
			return
		}
		client = screen
		if ok, _, _ := user32.NewProc("ScreenToClient").Call(a.window, uintptr(unsafe.Pointer(&client))); ok == 0 ||
			!contains(a.view.viewport, client.x, client.y) {
			return
		}
		a.view.wheel(delta, control, client, tick)
	}
	if a.saveInlineBefore(func() { apply(true) }) {
		return
	}
	apply(false)
}

func (a *app) comparisonKeeps(tab *documentTab) bool {
	return a.comparison.tabs[0] != nil && slices.Contains(a.comparison.tabs[:], tab)
}

func (v *documentView) showComparisonReaderError(message string) {
	v.readerError = message
	v.canvas.close()
	v.app.layoutComparisonThumbnails(v.app.comparison.thumbnailArea)
	v.app.updateComparisonNavigation()
	v.invalidateCanvas()
}

func comparisonLocalVisual(v *documentView, id int) (uiMessage,string,bool) {
	switch id {
 case idToggleLayoutGuides: return guideVisibilityCaption(v),"i-toggle_guides",v.ready() && !v.guides.hidden
 case idToggleLayoutRulers: return rulerCaption(v.rulersRequested()),"i-toggle_rulers",v.rulersRequested()
 case idToggleLayoutGrid: return layoutGridCaptionKey(v.layoutGridVisible()),"i-toggle_grid",v.layoutGridVisible()
	case idHeaderFlow:
		if v.continuous { return uiSwitchToPages,"i-view_continuous",!v.overview }
		return uiSwitchToContinuous,"i-view_pages",!v.overview
	case idHeaderOverview: return uiPageOverview,"i-nav_thumbnails",v.overview
	case idReaderZoomOut: return uiZoomOut,"i-zoom_out",false
	case idReaderZoomIn: return uiZoomIn,"i-zoom_in",false
	case idHeaderActualSize: return uiActualSize,"i-zoom_1_1",!v.overview && v.fitMode==readingZoomActual
	case idHeaderFitPage:
		if v.overview { return uiOverviewFit,"i-fit_page",false }
		return uiFitPage,"i-fit_page",v.fitMode==readingZoomFitPage
	case idHeaderFitWidth: return uiFitWidth,"i-fit_width",!v.overview && v.fitMode==readingZoomFitWidth
	}
	return uiMessage("ui.priblizeni.e4a6a87be9"),"",false
}

func (a *app) drawComparisonLocal(item *buttonDraw) bool {
	id:=int(item.controlID)-idCompareLocalBase
	if id<0 || id>=2*len(comparisonLocalActions) || !a.comparisonVisible() { return false }
	i,j:=id/len(comparisonLocalActions),id%len(comparisonLocalActions)
	p:=&a.comparison.panes[i]
	if item.handle!=p.local[j] { return false }
	v:=a.comparison.view
	if a.comparison.tabs[i]==a.activeTab { v=a.view }
	_,symbol,active:=comparisonLocalVisual(v,comparisonLocalActions[j])
	disabled:=item.state&4!=0
	body,ink,edge:=titleColor,textColor,divider
	hot:=!disabled && a.navigationHot(item)
	if disabled { ink=disabledColor } else if active { body,edge=uiColors["toolbarActive"],uiColors["accentStrong"]; if hot {body=uiColors["toolbarActiveHover"]} } else if hot { body=uiColors["hover"] }
	fillColor(item.dc,item.bounds,titleColor)
	rounded(item.dc,item.bounds,a.scale(5),body,edge)
	b:=item.bounds
	if symbol=="" { drawText(item.dc,getText(item.handle),b,a.normalFont,ink,1|0x8000) } else {
		size:=min(a.scale(18),min(int(b.right-b.left),int(b.bottom-b.top))-a.scale(6))
		if size>0 {drawUIIcon(item.dc,symbol,int(b.left)+(int(b.right-b.left)-size)/2,int(b.top)+(int(b.bottom-b.top)-size)/2,size,ink,body)}
	}
	if item.state&16!=0 && !disabled {a.drawFocus(item.dc,b)}
	return true
}

func (a *app) runComparisonLocal(index int) {
	if !a.comparisonVisible() || a.busy || a.comparisonWheelBlocked() {return}
	i,j:=index/len(comparisonLocalActions),index%len(comparisonLocalActions)
	target:=a.comparison.tabs[i]
	source:=a.activeTab
	if target==nil {return}
	run:=func() {
		if a.busy || !a.comparisonVisible() || a.activeTab!=source || a.comparison.tabs[i]!=target || a.comparisonWheelBlocked() {return}
		v:=a.view
		if target!=a.activeTab {if a.comparison.tab!=target {return};v=a.comparison.view}
		if a.busy || !v.ready() {return}
		id:=comparisonLocalActions[j]
		switch id {
  case idToggleLayoutGrid: a.toggleReaderGrid(v)
 case idToggleLayoutGuides: a.toggleReaderGuides(v)
 case idToggleLayoutRulers: a.toggleReaderRulers(v)
		case idHeaderZoomPercent:
			p:=&a.comparison.panes[i]
			anchor:=p.local[j]
			if p.localMode==1 {anchor=p.localMenu}
			if p.localMode==0 {return}
			a.showReaderZoomAt(v,anchor)
		case idReaderZoomOut,idReaderZoomIn:
			w,h:=v.viewportSize();step:=1.0;if id==idReaderZoomOut {step=-1};v.zoomAt(step,w/2,h/2)
		case idHeaderFlow: v.setReaderFlow(!v.continuous)
		case idHeaderOverview: if v.secondary {v.setPageOverview(!v.overview)} else {a.togglePageOverview()}
		case idHeaderFitPage: if v.overview {v.fitOverviewSelection()} else {v.setZoomMode(readingZoomFitPage)}
		case idHeaderFitWidth: v.setZoomMode(readingZoomFitWidth)
		case idHeaderActualSize: v.setZoomMode(readingZoomActual)
		}
	}
	if target==a.activeTab && a.saveInlineBefore(run) {return}
	run()
}

func (a *app) comparisonLocalAvailable() bool {
	return a.comparisonVisible() && a.comparison.panes[0].localMode!=0 && a.comparison.panes[1].localMode!=0
}

func (a *app) showComparisonLocalMenu(i int) {
	if !a.comparisonVisible() || a.busy || i<0 || i>=2 {return}
	tab:=a.comparison.tabs[i]
	v:=a.comparison.view
	if tab==a.activeTab {v=a.view}
	if tab==nil || !v.ready() {return}
	items:=make([]popupItem,0,len(comparisonLocalActions))
	for _,id:=range comparisonLocalActions {
		key,_,checked:=comparisonLocalVisual(v,id)
		label:=a.uiText(key)
		if id==idHeaderZoomPercent {label+=fmt.Sprintf(" (%.0f %%)",v.displayedZoomPercent())}
		items=append(items,popupItem{label:label,checked:checked})
	}
	source:=a.activeTab
	j:=a.trackPopup(a.comparison.panes[i].localMenu,240,items)
	if j>=0 && j<len(comparisonLocalActions) && a.comparisonVisible() && a.activeTab==source && a.comparison.tabs[i]==tab {
		a.runComparisonLocal(i*len(comparisonLocalActions)+j)
	}
}

func (a *app) syncComparisonSearchInput(i int, query string) {
	h:=a.comparison.panes[i].searchInput
	if h==0 || getText(h)==query {return}
	old:=a.commandBar.searchSync
	a.commandBar.searchSync=true
	defer func(){a.commandBar.searchSync=old}()
	setText(h,query)
}

func (a *app) comparisonSearchChanged(handle uintptr) bool {
	for i,p:=range a.comparison.panes {
		if handle==0 || handle!=p.searchInput {continue}
		if a.commandBar.searchSync || !a.comparisonVisible() || a.busy {return true}
		tab:=a.comparison.tabs[i]
		if tab==nil {return true}
		query:=getText(handle)
		run:=func(){
			if !a.comparisonVisible() || a.busy || a.comparison.tabs[i]!=tab || getText(handle)!=query {return}
			v:=a.view
			if tab!=a.activeTab {
				if a.comparison.tab!=tab {return}
				v=a.comparison.view
			}
			if !v.ready() {return}
			tab.query=query
			v.setSearchInputs(query)
			normalized:=strings.Join(strings.Fields(query)," ")
			if normalized!=v.search.query || (normalized!="" && v.search.completed==nil && v.search.task==nil && v.search.pending=="") {v.queueSearch(query)}
		}
		if tab==a.activeTab && a.saveInlineBefore(run) {return true}
		run()
		return true
	}
	return false
}

// Change only footer HWND geometry, not the document viewport or reader cache.
func (a *app) layoutComparisonFooter(p *comparisonPane,hasQuery,hasMatches bool) {
 d:=a.scale
 f:=p.footer
 if f.right<=f.left || f.bottom-f.top<int32(d(28)) {return}
 slots,selection:=comparisonSearchFooter(int(f.right-f.left),d(4),d(3),d(23),d(54),d(112),d(38),d(84),d(78),hasQuery,hasMatches)
 if p.footerInitialized && p.footerPlan==slots && p.footerSelection==selection {return}
 p.footerInitialized=true;p.footerPlan=slots;p.footerSelection=selection
 x,y:=int(f.left),int(f.top)+d(3)
 handles:=[10]uintptr{p.title,p.searchInput,p.searchCount,p.searchPrevious,p.searchNext,p.searchClear,p.previous,p.pageInput,p.location,p.next}
 p.searchGlyph=rect{}
 // The edit and clear button share a single allocated search-field slot.
 // Reserve a small leading icon inside that slot; use native edit/caret.
 for i,h:=range handles {
  slot:=slots[i]
  left,w:=x+slot.left,slot.width
  if i==1 && w>d(20) {
   g:=d(19)
   p.searchGlyph=rect{int32(left),int32(y),int32(left+g),int32(y+d(25))}
   left+=g;w-=g
  }
  show:=w>0
  if show {place(h,left,y,w,d(25));invalidate(h)}
  showControl(h,show)
 }
 if selection.width>0 {place(p.selection,x+selection.left,y,selection.width,d(25));invalidate(p.selection)}
 showControl(p.selection,selection.width>0)
 winInvalidate.Call(a.window,uintptr(unsafe.Pointer(&f)),0)
}
