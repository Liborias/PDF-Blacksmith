package main

import (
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

// Document names and controls have moved to the footer. Retain the
// existing per-document HWNDs and command IDs for safe close dispatch.
func (a *app) layoutDocumentTabs() {
	a.tabBounds=rect{}
	for _,tab:=range a.tabs {
		showControl(tab.button,false)
		if a.full || tab!=a.activeTab { showControl(tab.close,false) }
	}
}

func (a *app) drawDocumentTab(item *buttonDraw) bool {
	id:=int(item.controlID)
	if id!=idListDocumentTabs && id!=idClosePDF { return false }
	// Only the active document close button and list are visible here.
	// Use a neutral footer surface instead of the former tab background.
	fillColor(item.dc,item.bounds,canvasColor)
	ink:=textColor
	if item.state&4!=0 {
		ink=disabledColor
	} else if a.navigationHot(item) || item.state&1!=0 {
		fillColor(item.dc,item.bounds,uiColors["hover"])
	}
	if id==idListDocumentTabs {
		a.arrow(item.dc,int(item.bounds.left+item.bounds.right)/2,int(item.bounds.top+item.bounds.bottom)/2,ink)
	} else {
		drawText(item.dc,"×",item.bounds,a.normalFont,ink,1)
	}
	if item.state&16!=0 { a.drawFocus(item.dc,item.bounds) }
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
	g:=toolLabelGeometry(w,h,d(18),d(9),d(7),d(5),d(20),d(2),id==idFileTab)
	if g.iconSize>0 {
		drawUIIcon(item.dc,symbol,int(bounds.left)+g.iconX,int(bounds.top)+g.iconY,g.iconSize,color,body)
	}
	if g.arrowX>=0 {
		a.arrow(item.dc,int(bounds.left)+g.arrowX,int(bounds.top)+h/2,color)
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
		for index := range a.historyButtons {
			if bounds, show := a.headerHistoryBounds(index); show && contains(bounds, pos.x, pos.y) {
				return 1
			}
		}
		return 2
	}
	return 1
}
