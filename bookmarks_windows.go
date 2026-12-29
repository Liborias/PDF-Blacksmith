package main

import (
	"slices"
	"strconv"
	"strings"
	"unsafe"
)

const (
	idToggleBookmarks = 240 + iota
	idBookmarkList
	_
	idBookmarkBranch
	idBookmarkNew
	idBookmarkCurrent
	idBookmarkApply
	idBookmarkUndo
)

type pdfBookmark struct {
	Title string `json:"title"`
	Page  int    `json:"page"`
	Depth int    `json:"depth"`
}

type bookmarkChange struct {
	Index int    `json:"index"`
	Title string `json:"title"`
	Page  int    `json:"page,omitempty"`
}

type bookmarkPanel struct {
	heading, list, branch, add, empty   uintptr
	titleLabel, targetLabel             uintptr
	title, target, current, apply, undo uintptr
	topHelp, editHelp                   uintptr
	rows                                []int
	collapsed                           map[int]bool
	selected                            int
	widest                              int
	creating                            bool
}

func (v *documentView) buildBookmarkPanel() {
	a, panel := v.app, &v.bookmarkPanel
	panel.selected = -1
	panel.heading = a.label(a.uiText(uiBookmarks), 0, 0, 1, true)
	panel.add = a.button(a.uiText(uiBookmarkNew), idBookmarkNew, 0, 0, 1, 0)
	const listStyle = 0x0001 | 0x0010 | 0x0040 | 0x0100
	panel.list = a.add("LISTBOX", a.uiText(uiBookmarkTree), idBookmarkList, 0, 0, 1, 1, wsTabstop|listStyle, 0, a.normalFont)
	sendMessage.Call(panel.list, 0x01a0, 0, uintptr(a.scale(24))) // LB_SETITEMHEIGHT
	a.addScrollPane(panel.list, a.scale(24), true)
	panel.empty = a.label(a.uiText(uiBookmarkEmpty), 0, 0, 1, false)
	panel.branch = a.button(a.uiText(uiBookmarkCollapse), idBookmarkBranch, 0, 0, 1, 0)
	panel.titleLabel = a.label(a.uiText(uiBookmarkName), 0, 0, 1, true)
	panel.title = a.edit(0, 0, 1, false)
	panel.targetLabel = a.label(a.uiText(uiBookmarkTarget), 0, 0, 1, true)
	panel.target = a.edit(0, 0, 1, false)
	panel.current = a.button(a.uiText(uiBookmarkCurrentPage), idBookmarkCurrent, 0, 0, 1, 0)
	panel.apply = a.button(a.uiText(uiBookmarkApply), idBookmarkApply, 0, 0, 1, 0)
	panel.undo = a.button(a.uiText(uiBookmarkUndo), idBookmarkUndo, 0, 0, 1, 0)
	for _, control := range [...]uintptr{panel.heading, panel.empty, panel.titleLabel, panel.targetLabel} {
		a.panelLabels[control] = true
	}
	for _, control := range [...]uintptr{panel.add, panel.branch, panel.current, panel.apply, panel.undo} {
		a.panelButtons[control] = true
	}
	a.primaryButtons[panel.apply] = true
	panel.topHelp=a.addAuxiliaryIconHelpRow(uiIconHelpBookmarkList,[]propertyIconHelpItem{
		{panel.add,"i-nav_bookmarks",uiIconHelpBookmarkNew},
		{panel.branch,"",uiIconHelpBookmarkCollapse},
	})
	panel.editHelp=a.addAuxiliaryIconHelpRow(uiIconHelpBookmarkEdit,[]propertyIconHelpItem{
		{panel.current,"i-view_pages",uiIconHelpBookmarkCurrent},
		{panel.apply,"",uiIconHelpBookmarkApply},
		{panel.undo,"i-undo",uiIconHelpBookmarkUndo},
	})
	v.localizeBookmarkPanel()
}

func (v *documentView) layoutBookmarkPanel() {
	a, panel := v.app, &v.bookmarkPanel
	area := a.rightAuxArea
	width, height := int(area.right-area.left), int(area.bottom-area.top)
	pane := a.scrollPanes[panel.list]
	if width <= 0 || a.visibleRightAuxiliary() != auxiliaryBookmarks {
		pane.arrange(rect{}, false)
		showControl(a.bookmarkSidebar, false)
		return
	}
	place(a.bookmarkSidebar, int(area.left), int(area.top), width, height)
	d := a.scale
	margin := min(d(12), width/10)
	available := width - 2*margin
	// Keep the tree and editable data fields, compact only unambiguous
	// commands. On short windows hide the explanation bands before the tree.
	helpVisible:=height>=d(390)
	helpHeight:=0
	if helpVisible { helpHeight=d(52) }
	formHeight:=d(164)+helpHeight
	listTop:=d(74)+helpHeight
	formTop:=max(listTop+d(30),height-formHeight)
	place(panel.heading,margin,d(8),available,d(22))
	a.setTooltip(panel.heading,a.uiText(uiBookmarks))
	iconWidth:=min(d(34),max(1,available/2))
	gap:=min(d(6),max(0,available-2*iconWidth))
	textWidth:=max(1,available-iconWidth-gap)
	empty:=len(v.bookmarks)==0
	place(panel.add,margin,d(34),iconWidth,d(32))
	place(panel.branch,margin+iconWidth+gap,d(34),textWidth,d(32))
	showControl(panel.branch,!empty)
	place(panel.topHelp,margin,d(70),available,d(48))
	showControl(panel.topHelp,helpVisible)
	emptyHeight:=max(0,min(d(56),formTop-d(7)-listTop))
	place(panel.empty,margin,listTop,available,emptyHeight)
	showControl(panel.empty,empty && emptyHeight>0)
	pane.arrange(rect{int32(margin),int32(listTop),int32(width-margin),int32(max(listTop,formTop-d(7)))},!empty)
	place(panel.titleLabel,margin,formTop,available,d(22))
	place(panel.title,margin,formTop+d(22),available,d(28))
	place(panel.targetLabel,margin,formTop+d(55),available,d(22))
	place(panel.target,margin,formTop+d(77),textWidth,d(28))
	place(panel.current,margin+textWidth+gap,formTop+d(75),iconWidth,d(32))
	place(panel.apply,margin,formTop+d(113),textWidth,d(32))
	place(panel.undo,margin+textWidth+gap,formTop+d(113),iconWidth,d(32))
	place(panel.editHelp,margin,formTop+d(149),available,d(48))
	showControl(panel.editHelp,helpVisible)
	showControl(a.bookmarkSidebar, true)
	a.refreshPropertyIconHelp()
	// Moving siblings during resize can leave copied pixels in the owner-drawn list.
	user32.NewProc("RedrawWindow").Call(a.bookmarkSidebar, 0, 0, 0x0085) // RDW_INVALIDATE | RDW_ERASE | RDW_ALLCHILDREN
}

func (v *documentView) preferredBookmarkWidth() int {
	return v.app.scale(rightAuxiliaryPanelWidth)
}

func (v *documentView) bookmarkChanges() []bookmarkChange {
	var changes []bookmarkChange
	for index, item := range v.bookmarks {
		if index >= len(v.savedBookmarks) {
			changes = append(changes, bookmarkChange{Title: item.Title, Page: item.Page})
		} else if old := v.savedBookmarks[index]; item != old {
			change := bookmarkChange{Index: index + 1, Title: item.Title}
			if item.Page != old.Page {
				change.Page = item.Page
			}
			changes = append(changes, change)
		}
	}
	return changes
}

func (v *documentView) bookmarkHasChildren(index int) bool {
	return index >= 0 && index+1 < len(v.bookmarks) && v.bookmarks[index+1].Depth > v.bookmarks[index].Depth
}

func (v *documentView) updateBookmarkActions() {
	panel := &v.bookmarkPanel
	ready := v.ready() && !v.app.busy && !v.app.readOnly
	selected := panel.selected >= 0 && panel.selected < len(v.bookmarks)
	editing := ready && (selected || panel.creating)
	setEnabled(panel.add, ready)
	setEnabled(panel.list, v.ready())
	setEnabled(panel.branch, selected && v.bookmarkHasChildren(panel.selected))
	for _, control := range []uintptr{panel.title, panel.target, panel.current, panel.apply} {
		setEnabled(control, editing)
	}
	setEnabled(panel.undo, ready && len(v.history) > 0)
}

func (v *documentView) showBookmark(index int) {
	panel := &v.bookmarkPanel
	panel.selected, panel.creating = index, false
	title, target := "", ""
	if index >= 0 && index < len(v.bookmarks) {
		item := v.bookmarks[index]
		title = item.Title
		if position := slices.Index(v.order, item.Page); position >= 0 {
			target = strconv.Itoa(position + 1)
		}
	}
	setText(panel.title, title)
	setText(panel.target, target)
	v.localizeBookmarkBranch()
	v.updateBookmarkActions()
}

func (v *documentView) refreshBookmarks(selected int) {
	panel := &v.bookmarkPanel
	panel.widest = 0
	panel.rows = panel.rows[:0]
	sendMessage.Call(panel.list, 0x000b, 0, 0) // WM_SETREDRAW
	sendMessage.Call(panel.list, 0x0184, 0, 0) // LB_RESETCONTENT
	skippedDepth := -1
	for index, item := range v.bookmarks {
		if skippedDepth >= 0 && item.Depth > skippedDepth {
			continue
		}
		skippedDepth = -1
		if panel.collapsed[index] && v.bookmarkHasChildren(index) {
			skippedDepth = item.Depth
		}
		panel.rows = append(panel.rows, index)
		title := bookmarkDisplayTitle(v.app.uiLocale,item.Title)
		if panel.widest < v.app.scale(286) {
			width := v.app.captionWidth(title, v.app.normalFont) + v.app.scale(min(max(item.Depth, 0), 12)*13+20)
			if item.Page>0 {
				width += v.app.captionWidth(strconv.Itoa(len(v.order)),v.app.normalFont)+v.app.scale(8)
			}
			panel.widest = max(panel.widest, width)
		}
		sendMessage.Call(panel.list, 0x0180, 0, uintptr(unsafe.Pointer(wideString(title))))
	}
	row := slices.Index(panel.rows, selected)
	sendMessage.Call(panel.list, 0x0186, uintptr(row), 0) // LB_SETCURSEL
	sendMessage.Call(panel.list, 0x000b, 1, 0)
	pane := v.app.scrollPanes[panel.list]
	if !pane.shown {
		showControl(panel.list, false)
	}
	pane.reflow()
	invalidate(panel.list)
	if row < 0 {
		selected = -1
	}
	v.showBookmark(selected)
	v.layoutBookmarkPanel()
}

func (v *documentView) drawBookmarkRow(item *buttonDraw) bool {
	panel := &v.bookmarkPanel
	if item.controlType != 2 || item.handle != panel.list {
		return false
	}
	bounds := item.bounds
	fillColor(item.dc, bounds, panelColor)
	if int(item.itemID) >= len(panel.rows) {
		return true
	}
	index := panel.rows[item.itemID]
	if index<0 || index>=len(v.bookmarks) { return true }
	bookmark := v.bookmarks[index]
	d := v.app.scale
	style := v.app.auxiliaryRowStyle(item,item.state&4!=0,item.state&1!=0,false)
	fillColor(item.dc,bounds,style.fill)
	if style.accent && bounds.bottom-bounds.top>int32(d(4)) {
		fillColor(item.dc,rect{bounds.left,bounds.top+int32(d(2)),min(bounds.right,bounds.left+int32(max(1,d(2)))),bounds.bottom-int32(d(2))},selectionColor)
	}
	width:=int(bounds.right-bounds.left)
	indent:=v.bookmarkIndent(bookmark,width)
	pageLabel:=""
	if position:=slices.Index(v.order,bookmark.Page); position>=0 {
		pageLabel=strconv.Itoa(position+1)
	}
	pageWidth:=0
	if pageLabel!="" { pageWidth=v.app.captionWidth(pageLabel,v.app.normalFont) }
	layout:=layoutBookmarkRow(width,indent,d(17),d(14),d(5),d(6),d(24),pageWidth)
	if v.bookmarkHasChildren(index) && layout.branchRight>layout.branchLeft && layout.branchRight-layout.branchLeft>=d(12) {
		drawTreeChevron(item.dc,bounds.left+int32(layout.branchLeft+d(6)),(bounds.top+bounds.bottom)/2,d(4),d(2),style.ink,panel.collapsed[index])
	}
	if layout.iconLeft>=0 && bounds.bottom-bounds.top>=int32(d(14)) {
		drawUIIcon(item.dc,"i-nav_bookmarks",int(bounds.left)+layout.iconLeft,int(bounds.top+bounds.bottom)/2-d(14)/2,d(14),style.ink,style.fill)
	}
	if layout.titleRight>layout.titleLeft {
		titleBounds:=rect{bounds.left+int32(layout.titleLeft),bounds.top,bounds.left+int32(layout.titleRight),bounds.bottom}
		drawText(item.dc,bookmarkDisplayTitle(v.app.uiLocale,bookmark.Title),titleBounds,v.app.normalFont,style.ink,0x8000)
	}
	if layout.pageLeft>=0 {
		pageBounds:=rect{bounds.left+int32(layout.pageLeft),bounds.top,bounds.left+int32(layout.pageRight),bounds.bottom}
		drawText(item.dc,pageLabel,pageBounds,v.app.normalFont,mutedColor,2)
	}
	if item.state&16 != 0 && item.state&4==0 { v.app.drawFocus(item.dc,item.bounds) }
	return true
}

func drawTreeChevron(dc uintptr, x, y int32, length, halfHeight int, ink paletteColor, collapsed bool) {
	long, short := int32(max(2, length)), int32(max(1, halfHeight))
	chevron := [...]point{{x - long, y - short}, {x, y + short}, {x + long, y - short}}
	if collapsed {
		chevron = [...]point{{x - short, y - long}, {x + short, y}, {x - short, y + long}}
	}
	pen, _, _ := gdiPen.Call(0, 1, ink.win())
	old, _, _ := gdiSelect.Call(dc, pen)
	gdi32.NewProc("Polyline").Call(dc, uintptr(unsafe.Pointer(&chevron[0])), uintptr(len(chevron)))
	gdiSelect.Call(dc, old)
	gdiDelete.Call(pen)
}

func (v *documentView) bookmarkIndent(bookmark pdfBookmark, width int) int {
	d := v.app.scale
	return min(d(7+min(max(bookmark.Depth, 0), 12)*13), max(d(7), width-d(66)))
}

func (v *documentView) bookmarkAt(location uintptr) (int, bool) {
	panel := &v.bookmarkPanel
	row, _, _ := sendMessage.Call(panel.list, 0x01a9, 0, location) // LB_ITEMFROMPOINT
	if row>>16 != 0 || row >= uintptr(len(panel.rows)) {
		return -1, false
	}
	var bounds rect
	if result,_,_:=sendMessage.Call(panel.list, 0x0198, row, uintptr(unsafe.Pointer(&bounds))); int32(result)<0 { return -1,false } // LB_GETITEMRECT
	x, y := int32(int16(location)), int32(int16(location>>16))
	if !contains(bounds, x, y) {
		return -1, false
	}
	index := panel.rows[row]
	if index<0 || index>=len(v.bookmarks) { return -1,false }
	width:=int(bounds.right-bounds.left)
	d:=v.app.scale
	layout:=layoutBookmarkRow(width,v.bookmarkIndent(v.bookmarks[index],width),d(17),d(14),d(5),d(6),d(24),0)
	localX:=int(x-bounds.left)
	return index,v.bookmarkHasChildren(index) && layout.branchRight-layout.branchLeft>=d(12) && localX>=layout.branchLeft && localX<layout.branchRight
}

func (v *documentView) toggleBookmarkBranch(index int) {
	panel := &v.bookmarkPanel
	top, _, _ := sendMessage.Call(panel.list, 0x018e, 0, 0) // LB_GETTOPINDEX
	first := index
	if top < uintptr(len(panel.rows)) {
		first = panel.rows[top]
	}
	if panel.collapsed == nil {
		panel.collapsed = make(map[int]bool)
	}
	panel.collapsed[index] = !panel.collapsed[index]
	v.refreshBookmarks(panel.selected)
	if row := slices.Index(panel.rows, first); row >= 0 {
		sendMessage.Call(panel.list, 0x0197, uintptr(row), 0) // LB_SETTOPINDEX
	}
}

func (v *documentView) goToBookmark() {
	index := v.bookmarkPanel.selected
	if index >= 0 && index < len(v.bookmarks) {
		if position := slices.Index(v.order, v.bookmarks[index].Page); position >= 0 {
			v.gotoPage(position, false)
		}
	}
}

func (v *documentView) startBookmark() {
	panel := &v.bookmarkPanel
	sendMessage.Call(panel.list, 0x0186, ^uintptr(0), 0)
	v.showBookmark(-1)
	panel.creating = true
	setText(panel.title, v.app.uiLocale.formatMessage(localizedMessage{uiBookmarkDefaultTitle,[]any{v.page+1}}))
	setText(panel.target, strconv.Itoa(v.page+1))
	v.updateBookmarkActions()
	setFocus.Call(panel.title)
	sendMessage.Call(panel.title, 0x00b1, 0, ^uintptr(0)) // EM_SETSEL
}

func (v *documentView) editBookmark() {
	panel := &v.bookmarkPanel
	index := panel.selected
	if !panel.creating && (index < 0 || index >= len(v.bookmarks)) {
		return
	}
	item := pdfBookmark{Title: getText(panel.title)}
	if strings.TrimSpace(item.Title) == "" {
		notice(v.app.window, v.app.uiText(uiBookmarkNameRequired), 0x30)
		setFocus.Call(panel.title)
		return
	}
	if !panel.creating {
		item.Page, item.Depth = v.bookmarks[index].Page, v.bookmarks[index].Depth
	}
	target := strings.TrimSpace(getText(panel.target))
	if target != "" || panel.creating {
		position, err := strconv.Atoi(target)
		if err != nil || position < 1 || position > len(v.order) {
			notice(v.app.window, v.app.uiLocale.formatMessage(localizedMessage{uiBookmarkTargetError,[]any{len(v.order)}}), 0x30)
			setFocus.Call(panel.target)
			return
		}
		item.Page = v.order[position-1]
	}
	if !panel.creating && item == v.bookmarks[index] {
		return
	}
	previous := v.bookmarks
	if previous == nil {
		previous = []pdfBookmark{}
	}
	v.app.dropRedo(v.app.activeTab)
	v.history = append(v.history, pageEdit{bookmarks: previous, bookmarkSelection: index})
	updated := slices.Clone(v.bookmarks)
	if panel.creating {
		index = len(updated)
		updated = append(updated, item)
	} else {
		updated[index] = item
	}
	v.bookmarks = updated
	v.refreshBookmarks(index)
	v.app.updateActions()
}

func (v *documentView) bookmarkCommand(id, notification int) bool {
	if v.app.readOnly && !readerAllows(id) { return true }
	if id < idBookmarkList || id > idBookmarkUndo {
		return false
	}
	if !v.ready() {
		return true
	}
	panel := &v.bookmarkPanel
	if id == idBookmarkList && notification == 1 { // LBN_SELCHANGE
		row, _, _ := sendMessage.Call(panel.list, 0x0188, 0, 0)
		if row < uintptr(len(panel.rows)) {
			v.showBookmark(panel.rows[row])
		}
		return true
	}
	if notification != 0 || v.app.busy {
		return true
	}
	switch id {
	case idBookmarkBranch:
		if v.bookmarkHasChildren(panel.selected) {
			v.toggleBookmarkBranch(panel.selected)
		}
	case idBookmarkNew:
		v.startBookmark()
	case idBookmarkCurrent:
		setText(panel.target, strconv.Itoa(v.page+1))
	case idBookmarkApply:
		v.editBookmark()
	case idBookmarkUndo:
		v.undo()
	}
	return true
}

// Add only existing, approved symbols to actual bookmark controls.
func (a *app) drawBookmarkActionIconLabel(item *buttonDraw,ink,background paletteColor) bool {
	if a.view==nil { return false }
	panel:=&a.view.bookmarkPanel
	symbol:=""
	switch item.handle {
	case panel.add: symbol="i-nav_bookmarks"
	case panel.current: symbol="i-view_pages"
	case panel.undo: symbol="i-undo"
	}
	if item.handle==0 || symbol=="" { return false }
	return a.drawCompactActionIconLabel(item,symbol,ink,background)
}

func (v *documentView) localizeBookmarkBranch() {
	panel:=&v.bookmarkPanel
	key:=uiBookmarkCollapse
	detail:=uiIconHelpBookmarkCollapse
	if panel.collapsed[panel.selected] { key=uiBookmarkExpand; detail=uiIconHelpBookmarkExpand }
	setText(panel.branch,v.app.uiText(key))
	v.app.setTooltip(panel.branch,v.app.uiText(key))
	v.app.updatePropertyIconHelpItem(panel.branch,"",detail)
	v.app.refreshPropertyIconHelp()
}

func (v *documentView) localizeBookmarkPanel() {
	panel,a:=&v.bookmarkPanel,v.app
	if panel.heading==0 { return }
	for _, control:=range []struct{handle uintptr; key uiMessage}{
		{panel.heading,uiBookmarks},{panel.empty,uiBookmarkEmpty},{panel.titleLabel,uiBookmarkName},
		{panel.targetLabel,uiBookmarkTarget},{panel.current,uiBookmarkCurrentPage},{panel.apply,uiBookmarkApply},
		{panel.undo,uiBookmarkUndo},{panel.add,uiBookmarkNew},
	} {
		a.bindUILabel(control.handle,control.key)
	}
	for _, control:=range []struct{handle uintptr;key uiMessage}{
		{panel.list,uiBookmarkTree},{panel.add,uiBookmarkNew},{panel.current,uiBookmarkCurrentPage},
		{panel.apply,uiBookmarkApply},{panel.undo,uiBookmarkUndo},
	} {
		a.setTooltip(control.handle,a.uiText(control.key))
	}
	v.localizeBookmarkBranch()
	// Update owner-drawn labels and preferred width without rebuilding rows,
	// changing selection/scroll position, or touching editable title/target.
	panel.widest=0
	for _,index:=range panel.rows {
		if index<0 || index>=len(v.bookmarks) { continue }
		item:=v.bookmarks[index]
		width:=a.captionWidth(bookmarkDisplayTitle(a.uiLocale,item.Title),a.normalFont)+a.scale(min(max(item.Depth,0),12)*13+20)
		if item.Page>0 { width+=a.captionWidth(strconv.Itoa(len(v.order)),a.normalFont)+a.scale(8) }
		panel.widest=max(panel.widest,width)
		if panel.widest>=a.scale(286) { break }
	}
	invalidate(panel.list)
}
