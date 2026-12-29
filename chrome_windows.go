package main

import (
	"path/filepath"
	"slices"
	"strings"
	"unsafe"
)

const (
	idMinimize = 180 + iota
	idMaximize
	idCloseWindow
)

// The header and the Windows shell use the same embedded transparent ICO.
func (a *app) paintBrand(dc uintptr, block rect) {
	if a.logo == 0 {
		return
	}
	size := min(a.scale(36), int(min(block.right-block.left, block.bottom-block.top)))
	if size <= 0 {
		return
	}
	left := int(block.left+block.right)/2 - size/2
	top := int(block.top+block.bottom)/2 - size/2
	user32.NewProc("DrawIconEx").Call(dc, uintptr(left), uintptr(top), a.logo, uintptr(size), uintptr(size), 0, 0, 3)
}

func (a *app) layoutHeader() {
	const windowButtonsWidth = 108
	d := a.scale
	a.headerBrand = 76
	a.windowButtonStart = a.width - d(windowButtonsWidth)
	for i, handle := range a.windowButtons {
		place(handle, a.width-d(windowButtonsWidth-i*36), 0, d(36), d(headerHeight-1))
		invalidate(handle)
	}
}

// Use the same bounds for positioning and non-client hit testing.
func (a *app) headerHistoryBounds(index int) (rect, bool) {
	buttons, _ := headerHistoryLayout(a.headerBrand, headerHeight)
	button := buttons[index]
	bounds := a.area(button.left, button.top, button.right, button.bottom)
	return bounds, !a.full && int(bounds.right) <= a.windowButtonStart-a.scale(4)
}

func (a *app) layoutDocumentTabs() {
	d := a.scale
	_, tabsLeft := headerHistoryLayout(a.headerBrand, headerHeight)
	if a.modeSwitch != 0 {
		r := a.workspaceModeBounds()
		place(a.modeSwitch, int(r.left), int(r.top), int(r.right-r.left), int(r.bottom-r.top))
		showControl(a.modeSwitch, !a.full && int(r.right) < a.windowButtonStart)
		tabsLeft += 131
	}
	left, right := d(tabsLeft), a.windowButtonStart-d(4)
	widths := make([]int, len(a.tabs))
	names := make(map[string]int, len(a.tabs))
	for _, tab := range a.tabs {
		names[strings.ToLower(filepath.Base(a.contentOf(tab).path))]++
	}
	duplicates := false
	total := 0
	for index, tab := range a.tabs {
		path := a.contentOf(tab).path
		caption := filepath.Base(path)
		if names[strings.ToLower(caption)] > 1 {
			caption += " · " + filepath.Base(filepath.Dir(path))
			duplicates = true
		}
		if getText(tab.button) != caption {
			setText(tab.button, caption)
		}
		a.setTooltip(tab.button, path)
		a.updateFavoriteButton(tab)
		a.setTooltip(tab.close, a.uiText(uiClose)+" · "+filepath.Base(path))
		widths[index] = min(d(225), max(d(112), a.captionWidth(caption, a.normalFont)+d(101)))
		total += widths[index] + d(3)
	}
	showList := !a.full && (total > right-left || duplicates) && len(a.tabs) > 1
	if showList {
		right -= d(28)
		place(a.tabList, right, d(8), d(26), d(33))
	}
	showControl(a.tabList, showList)
	a.tabBounds = rect{}
	first := 0
	if current := slices.Index(a.tabs, a.activeTab); current >= 0 {
		throughActive := 0
		for _, width := range widths[:current+1] {
			throughActive += width + d(3)
		}
		for first < current && throughActive > right-left {
			throughActive -= widths[first] + d(3)
			first++
		}
	}
	x := left
	for index, tab := range a.tabs {
		width := min(widths[index], right-x)
		show := !a.full && index >= first && width >= d(84)
		if show {
			place(tab.button, x, d(8), width-d(50), d(33))
			place(tab.pin, x+width-d(50), d(8), d(50)-d(25), d(33))
			place(tab.close, x+width-d(25), d(8), d(25), d(33))
			x += width + d(3)
		}
		showControl(tab.button, show)
		showControl(tab.close, show)
		showControl(tab.pin, show)
		invalidate(tab.pin)
		invalidate(tab.button)
		invalidate(tab.close)
	}
	if x > left || showList {
		end := x
		if showList {
			end = right + d(26)
		}
		a.tabBounds = rect{int32(left), int32(d(8)), int32(end), int32(d(41))}
	}
}

func (a *app) drawDocumentTab(item *buttonDraw) bool {
	id := int(item.controlID)
	if id == idListDocumentTabs {
		fillColor(item.dc, item.bounds, titleColor)
		a.arrow(item.dc, int(item.bounds.left+item.bounds.right)/2, int(item.bounds.top+item.bounds.bottom)/2, textColor)
	} else if id == idSelectDocumentTab || id == idClosePDF {
		for _, tab := range a.tabs {
			if item.handle != tab.button && item.handle != tab.close && item.handle != tab.pin {
				continue
			}
			body, foreground := uiColors["tabIdle"], mutedColor
			if tab == a.activeTab {
				body, foreground = uiColors["tabActive"], textColor
			}
			if a.navigationHot(item) || a.hoveredNavigation == tab.button || a.hoveredNavigation == tab.close || a.hoveredNavigation == tab.pin {
				body, foreground = uiColors["tabHover"], textColor
			}
			r := item.bounds
			fillColor(item.dc, r, body)
			if tab == a.activeTab {
				fillColor(item.dc, rect{r.left, r.top, r.right, r.top + int32(max(1,a.scale(2)))}, uiColors["accentStrong"])
			}
			if item.handle == tab.pin {
				a.drawFavoritePin(item.dc, r, a.contentOf(tab).path, foreground, body)
			} else if item.handle == tab.button {
				d:=a.scale
				dirty:=a.documentTabDirty(tab)
				p:=documentTabLabelLayout(int(r.right-r.left),d(7),d(16),d(5),d(7),d(24),dirty)
				if p.icon {
					drawUIIcon(item.dc,"i-nav_file",int(r.left)+d(7),int(r.top+r.bottom)/2-d(16)/2,d(16),foreground,body)
				}
				if dirty && p.dot>=0 {
					y:=int(r.top+r.bottom)/2-d(7)/2
					x:=int(r.left)+p.dot
					dot:=rect{int32(x),int32(y),int32(x+d(7)),int32(y+d(7))}
					ink:=uiColors["accentStrong"]
					rounded(item.dc,dot,d(7),ink,ink)
				}
				labelBounds:=r
				labelBounds.right=r.left+int32(p.end)
				labelBounds.left=r.left+int32(p.start)
				drawText(item.dc,getText(tab.button),labelBounds,a.normalFont,foreground,0x8000)
			} else {
				closeInk:=mutedColor
				if a.navigationHot(item) { closeInk=foreground }
				drawText(item.dc,"×",r,a.normalFont,closeInk,1)
			}
			break
		}
	} else {
		return false
	}
	if item.state&16 != 0 {
		a.drawFocus(item.dc, item.bounds)
	}
	return true
}

var toolIconSymbols = map[int]string{
	idFileTab:        "i-nav_file",
	idSearchTab:      "i-nav_search_pdf",
	idTextTab:        "i-nav_text",
	idObjectsTab:     "i-nav_objects",
	idOCRTab:         "i-nav_ocr",
	idBrowseTab:      "i-nav_view",
	idPagesTab:       "i-view_pages",
	idPageOrderTool:  "i-nav_page_order",
	idProofTab:       "i-nav_separations",
	idSignTab:        "i-nav_signature",
	idFullscreen:     "i-fullscreen",
	idSplitTab:       "i-nav_split_pdf",
	idMergeTab:       "i-nav_merge_pdf",
}

func (a *app) drawToolIconLabel(item *buttonDraw, color, body paletteColor) bool {
	id := int(item.controlID)
	symbol := toolIconSymbols[id]
	if symbol == "" {
		return false
	}
	bounds := item.bounds
	d:=a.scale
	w,h:=int(bounds.right-bounds.left),int(bounds.bottom-bounds.top)
	g:=toolLabelGeometry(w,h,d(18),d(9),d(7),d(5),d(20),d(2),id==idFileTab || id==idBrowseTab)
	if g.iconSize>0 {
		drawUIIcon(item.dc,symbol,int(bounds.left)+g.iconX,int(bounds.top)+g.iconY,g.iconSize,color,body)
	}
	if g.arrowX>=0 {
		if id==idFileTab && !a.inlineFileOpen || id==idBrowseTab && !a.inlineViewOpen {
			cx,cy:=int32(int(bounds.left)+g.arrowX),int32(int(bounds.top)+h/2)
			r:=int32(max(2,d(3)))
			pen,_,_:=gdiPen.Call(0,uintptr(max(1,d(1))),color.win())
			if pen!=0 {
				old,_,_:=gdiSelect.Call(item.dc,pen)
				drawScreenOutline(item.dc,[]point{{cx-r,cy-r},{cx+r,cy},{cx-r,cy+r}})
				gdiSelect.Call(item.dc,old);gdiDelete.Call(pen)
			}
		} else { a.arrow(item.dc,int(bounds.left)+g.arrowX,int(bounds.top)+h/2,color) }
	}
	if g.textRight>g.textLeft {
		bounds.left += int32(g.textLeft)
		bounds.right = item.bounds.left+int32(g.textRight)
		drawText(item.dc,getText(item.handle),bounds,a.labelFont,color,0x8000)
	}
	return true
}

func drawBitmap(dc uintptr, bitmap *printBitmap, x, y, width, height int) int32 {
	header := bitmapHeader{size: 40, width: int32(bitmap.width), height: -int32(bitmap.height), planes: 1, bits: 32}
	lines, _, _ := gdi32.NewProc("StretchDIBits").Call(dc, uintptr(x), uintptr(y), uintptr(width), uintptr(height), 0, 0,
		uintptr(bitmap.width), uintptr(bitmap.height), uintptr(unsafe.Pointer(&bitmap.pixels[0])),
		uintptr(unsafe.Pointer(&header)), 0, 0x00cc0020)
	return int32(lines)
}

func (a *app) maximized() bool {
	result, _, _ := user32.NewProc("IsZoomed").Call(a.window)
	return result != 0
}

func (a *app) toggleMaximized() {
	if a.maximized() {
		showWindow.Call(a.window, 9)
	} else {
		showWindow.Call(a.window, 3)
	}
	a.layout()
}

func (a *app) drawWindowButton(item *buttonDraw) bool {
	id := int(item.controlID)
	if (id < idMinimize || id > idCloseWindow) && id != idClosePDF {
		return false
	}
	body, color := titleColor, textColor
	if item.state&1 != 0 {
		body = uiColors["hover"]
	}
	fillColor(item.dc, item.bounds, body)
	bounds := item.bounds
	x, y := int((bounds.left+bounds.right)/2), int((bounds.top+bounds.bottom)/2)
	d := a.scale(5)
	if id == idClosePDF {
		d = a.scale(4)
		color = mutedColor
		if item.state&4 != 0 {
			color = disabledColor
		} else if item.state&(1|16) != 0 {
			color = selectionColor
		}
	}
	pen, _, _ := gdiPen.Call(0, uintptr(max(1, a.scale(1))), color.win())
	old, _, _ := gdiSelect.Call(item.dc, pen)
	move := gdi32.NewProc("MoveToEx")
	line := gdi32.NewProc("LineTo")
	segment := func(x1, y1, x2, y2 int) {
		move.Call(item.dc, uintptr(x1), uintptr(y1), 0)
		line.Call(item.dc, uintptr(x2), uintptr(y2))
	}
	square := func(x1, y1, size int) {
		move.Call(item.dc, uintptr(x1), uintptr(y1), 0)
		for _, p := range [][2]int{{x1 + size, y1}, {x1 + size, y1 + size}, {x1, y1 + size}, {x1, y1}} {
			line.Call(item.dc, uintptr(p[0]), uintptr(p[1]))
		}
	}
	switch id {
	case idMinimize:
		segment(x-d, y, x+d+1, y)
	case idMaximize:
		if a.maximized() {
			k := a.scale(3)
			square(x-d, y-d+k, 2*d-k)
			segment(x-d+k, y-d, x+d, y-d)
			segment(x+d, y-d, x+d, y+d-k)
		} else {
			square(x-d, y-d, 2*d)
		}
	case idCloseWindow, idClosePDF:
		segment(x-d, y-d, x+d+1, y+d+1)
		segment(x+d, y-d, x-d-1, y+d+1)
	}
	gdiSelect.Call(item.dc, old)
	gdiDelete.Call(pen)
	if item.state&16 != 0 {
		a.drawFocus(item.dc, bounds)
	}
	return true
}

func (a *app) nonClientSize(h, param uintptr) {
	if a.full || param == 0 {
		return
	}
	maximized, _, _ := user32.NewProc("IsZoomed").Call(h)
	if maximized == 0 {
		return
	}
	var proposed rect
	copyDrawItem.Call(uintptr(unsafe.Pointer(&proposed)), param, unsafe.Sizeof(proposed))
	monitor, _, _ := user32.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&proposed)), 2)
	info := monitorInfo{size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if ok, _, _ := user32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info))); ok != 0 {
		proposed.left = max(proposed.left, info.work.left)
		proposed.top = max(proposed.top, info.work.top)
		proposed.right = min(proposed.right, info.work.right)
		proposed.bottom = min(proposed.bottom, info.work.bottom)
		copyDrawItem.Call(param, uintptr(unsafe.Pointer(&proposed)), unsafe.Sizeof(proposed))
	}
}

func (a *app) hitTest(hwnd, param uintptr) uintptr {
	if a.full {
		return 1
	}
	pos := point{int32(int16(param)), int32(int16(param >> 16))}
	user32.NewProc("ScreenToClient").Call(hwnd, uintptr(unsafe.Pointer(&pos)))
	x, y := int(pos.x), int(pos.y)
	border := a.scale(6)
	if !a.maximized() && a.width > 0 && a.height > 0 {
		left, right := x < border, x >= a.width-border
		top, bottom := y < border, y >= a.height-border
		switch {
		case left && top:
			return 13
		case right && top:
			return 14
		case left && bottom:
			return 16
		case right && bottom:
			return 17
		case left:
			return 10
		case right:
			return 11
		case top:
			return 12
		case bottom:
			return 15
		}
	}
	if y < a.scale(headerHeight) && x < a.windowButtonStart && !contains(a.tabBounds, pos.x, pos.y) {
		if a.modeSwitch != 0 && !a.full && contains(a.workspaceModeBounds(), pos.x, pos.y) { return 1 }
		for index := range a.historyButtons {
			if bounds, show := a.headerHistoryBounds(index); show && contains(bounds, pos.x, pos.y) {
				return 1
			}
		}
		return 2
	}
	return 1
}
