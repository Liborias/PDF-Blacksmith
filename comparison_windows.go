package main

import (
	"fmt"
	"path/filepath"
	"slices"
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

type comparisonPane struct {
	title, thumbs, previous, next, location uintptr
	hiddenThumbs                            bool
	rail                                    rect
	thumbsVisible                           bool
}

type documentComparison struct {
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
	v.overviewBar = a.addPanelScrollbar(a.window, v.scrollOverview)
	a.controlParent = v.thumbnailSidebar
	v.buildThumbnails()
	a.controlParent = 0
	for i := range c.panes {
		p := &c.panes[i]
		p.title = a.button("", idCompareTitleLeft+i, 0, 0, 1, 0)
		p.thumbs = a.shellButton(uiThumbnails, idCompareThumbsLeft+i, sidebarRailWidth, 0x04000000)
		watchNavigationHover(p.thumbs)
		p.previous = a.button("‹", idComparePrevLeft+i, 0, 0, 1, 0)
		p.next = a.button("›", idCompareNextLeft+i, 0, 0, 1, 0)
		p.location = a.label("", 0, 0, 1, false)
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
	var items []popupItem
	for _, tab := range a.tabs {
		if tab != a.activeTab {
			tabs = append(tabs, tab)
			items = append(items, popupItem{label: a.contentOf(tab).path})
		}
	}
	if len(tabs) == 0 {
		return
	}
	selected := 0
	if len(tabs) > 1 {
		selected = a.trackPopup(c.button, 480, items)
	}
	if selected >= 0 {
		c.tabs = [2]*documentTab{a.activeTab, tabs[selected]}
		a.layout()
		a.updateActions()
	}
}

func (a *app) endComparison() {
	a.setComparisonTab(nil)
	c := &a.comparison
	c.tabs = [2]*documentTab{}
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
		c.tab.content = v.documentContent
		if v.readerError != "" {
			c.tab.status, c.tab.documentInfo = v.readerError, v.readerError
		}
	}
	c.tab = tab
	c.canvasFocused = false
	v.resetRendering()
	v.documentContent = emptyDocument()
	v.scrollX, v.scrollY = 0, 0
	if tab != nil {
		v.documentContent = tab.content
		v.secondaryBox = max(0, tab.screenBox)
		if !v.sourceUnchanged() {
			v.invalidSource = true
		}
		v.resumeReader()
	}
	v.updatePageList()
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
	pane := v.app.scrollPanes[v.pageList]
	pane.scrollTo(tab.thumbnailTop)
	pane.syncScrollbar()
}

func (a *app) layoutComparison() rect {
	c := &a.comparison
	show := a.comparisonVisible()
	for i := range c.panes {
		p:=&c.panes[i]
		p.rail,p.thumbsVisible=rect{},false
		for _, handle := range []uintptr{p.title, p.previous, p.next, p.location} {
			showControl(handle, show)
		}
		if !show { showControl(p.thumbs,false) }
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
		x, y, w := int(pane.left), int(pane.top), int(pane.right-pane.left)
		a.setComparisonLabel(p.title, filepath.Base(a.contentOf(tab).path))
		a.primaryButtons[p.title] = tab == a.activeTab
		place(p.title, x+d(4), y+d(3), max(1, w-d(8)), d(26))
		pane.top += int32(d(33))
		pane.bottom -= int32(d(32))
		bottom := int(pane.bottom) + d(3)
		place(p.previous, x+d(4), bottom, d(29), d(25))
		place(p.next, int(pane.right)-d(33), bottom, d(29), d(25))
		place(p.location, x+d(39), bottom+d(3), max(1, w-d(78)), d(22))
		var thumbs rect
		if column.railLeft>column.left {
			thumbs = rect{pane.left, pane.top, int32(column.railLeft), pane.bottom}
		}
		p.thumbsVisible=thumbs.right>thumbs.left && thumbs.bottom>thumbs.top
		p.rail=rect{int32(column.railLeft),pane.top,int32(column.documentLeft),pane.bottom}
		pane.left=int32(column.documentLeft)
		earHeight:=min(max(d(71),a.captionWidth(a.uiText(uiThumbnails),a.labelFont)+d(28)),max(0,int(p.rail.bottom-p.rail.top)-d(10)))
		earWidth:=int(p.rail.right-p.rail.left)
		earShown:=earWidth>=d(12) && earHeight>=d(40)
		if earShown {
			place(p.thumbs,int(p.rail.left),int(p.rail.top)+d(10),earWidth,earHeight)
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
	for _,p:=range a.comparison.panes {
		r:=p.rail
		if r.right<=r.left || r.bottom<=r.top { continue }
		fillColor(dc,r,editorColor)
		fillColor(dc,rect{r.left,r.top,r.left+1,r.bottom},divider)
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
		setEnabled(p.title, !a.busy)
		setEnabled(p.previous, v.ready() && v.page > 0)
		setEnabled(p.next, v.ready() && v.page+1 < len(v.order))
		setEnabled(p.thumbs, v.ready())
		setEnabled(v.pageList, v.ready())
		location := ""
		if v.ready() {
			location = fmt.Sprintf("%d / %d   ·   %.0f %%", v.page+1, len(v.order), v.zoomPercent())
		}
		a.setComparisonLabel(p.location, location)
	}
}

func (a *app) comparisonCommand(id, notification int) bool {
	if notification != 0 {
		return false
	}
	if id == idCompareOpen {
		a.chooseComparison()
		return true
	}
	if id < idCompareTitleLeft || id > idCompareNextRight || !a.comparisonVisible() {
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
	case idCompareTitleLeft, idCompareTitleRight:
		a.selectDocumentTab(tab)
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
			a.comparison.canvasFocused = contains(v.viewport, x, y)
		}
		if v.pointer(msg, param) {
			return true
		}
	}
	return a.view.pointer(msg, param)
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
