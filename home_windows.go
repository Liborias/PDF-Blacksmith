package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"unsafe"
)

const (
	wmHomePreview = 0x8000 + 328
	idHomeSurface = 19328
	homeCards = 12
)

type homePreview struct {
	index int
	image *printBitmap
	missing bool
}

type homeScreen struct {
	visible bool
	back uintptr
	actions [5]uintptr
	cards, pins [homeCards]uintptr
	page, capacity int
	paths []string
	images [homeCards]homePreview
	answered [homeCards]bool
	engine *readerEngine
	results chan homePreview
	serial uintptr
}

func (a *app) buildHome() {
	h := &a.home
	h.back = a.add("BUTTON", "", idHomeSurface, 0, 0, 1, 1, bsOwnerDraw|0x04000000, 0, a.normalFont)
	if h.back == 0 { return }
	for i := range h.actions {
		h.actions[i] = a.button("", idHomeSurface+1+i, 0, 0, 1, 0x04000000)
		watchNavigationHover(h.actions[i])
	}
	for i := range h.cards {
		h.cards[i] = a.button("", idHomeSurface+10+i, 0, 0, 1, 0x04000000)
		watchNavigationHover(h.cards[i])
		h.pins[i]=a.button("",idHomeSurface+24+i,0,0,1,0x04000000)
		watchNavigationHover(h.pins[i])
	}
	h.visible = len(a.tabs) == 0
}

func (a *app) showHome() {
	if a.busy || a.home.back == 0 { return }
	if a.saveInlineBefore(a.showHome) { return }
	a.endReaderPan()
	a.cancelPageDrag()
	a.hideFileMenu(false)
	a.home.visible = true
	a.layout()
	setFocus.Call(a.home.actions[0])
}

func (a *app) leaveHome() {
	if !a.home.visible { return }
	a.home.visible = false
	a.layoutHome()
	invalidate(a.headerControl(idHeaderHome))
	setFocus.Call(a.window)
	invalidate(a.window)
}

func (h *homeScreen) stop() {
	h.serial++
	if h.engine != nil {
		h.engine.close()
		h.engine = nil
	}
	h.results, h.paths = nil, nil
	h.images = [homeCards]homePreview{}
	h.answered = [homeCards]bool{}
}

func renderHomePreview(engine *readerEngine, index int, path string) homePreview {
	out := homePreview{index: index}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		out.missing = true
		return out
	}
	result := engine.run(request{Action: "thumbnail", Input: path,
		View: &viewRequest{Page: 1, Pixels: 256, Box: "crop"}})
	if result.Status != "ok" || result.View == nil { return out }
	v := result.View
	if v.RasterWidth == 0 {
		out.image, _ = decodePrintBitmap(v.Image)
	} else if v.RasterWidth > 0 && v.RasterHeight > 0 && len(v.Image) == 4*v.RasterWidth*v.RasterHeight {
		out.image = &printBitmap{width: v.RasterWidth, height: v.RasterHeight, pixels: v.Image}
	}
	return out
}

func (h *homeScreen) load(hwnd uintptr, paths []string) {
	if slices.Equal(h.paths, paths) { return }
	h.stop()
	if len(paths) == 0 { return }
	h.paths = slices.Clone(paths)
	h.results = make(chan homePreview, len(paths))
	h.engine = &readerEngine{background: true}
	engine, batch, results, serial := h.engine, h.paths, h.results, h.serial
	go func() {
		defer engine.close()
		for i, path := range batch {
			engine.mu.Lock()
			closed := engine.closed
			engine.mu.Unlock()
			if closed { return }
			results <- renderHomePreview(engine, i, path)
			postMessage.Call(hwnd, wmHomePreview, serial, 0)
		}
	}()
}

func (a *app) receiveHomePreview(serial uintptr) {
	h := &a.home
	if !h.visible || serial != h.serial { return }
	select {
	case r := <-h.results:
		h.images[r.index], h.answered[r.index] = r, true
		invalidate(h.cards[r.index])
	default:
	}
}

func homePageRange(count, capacity, page int) (int, int, int) {
	capacity = max(1, capacity)
	page = min(max(0, page), max(0, count-1)/capacity)
	start := page*capacity
	return page, start, min(start+capacity, count)
}

func (a *app) layoutHome() {
	h, d := &a.home, a.scale
	if h.back == 0 { return }
	if !h.visible || a.full {
		h.stop()
		showControl(h.back, false)
		for _, handle := range h.actions { showControl(handle, false) }
		for i, handle := range h.cards { showControl(handle, false); showControl(h.pins[i],false) }
		return
	}
	top := d(workspaceTop)
	height := a.height-top
	width := min(a.width-d(48), d(1080))
	left := (a.width-width)/2
	gap := d(12)
	cols := min(6, max(1, (width+gap)/d(172)))
	rows := min(2, max(1, (height-d(154))/d(190)))
	h.capacity = cols*rows
	var start, end int
	h.page, start, end = homePageRange(len(a.recent.favorites), h.capacity, h.page)
	h.load(a.window, a.recent.favorites[start:end])
	raise := func(handle uintptr, x, y, w, height int) {
		user32.NewProc("SetWindowPos").Call(handle, 0, uintptr(x), uintptr(y), uintptr(max(1,w)), uintptr(max(1,height)), 0x0050)
		invalidate(handle)
	}
	raise(h.back, 0, top, a.width, height)
	keys := []uiMessage{uiHomeOpen, uiHomeRecent, uiHomeImport, uiHomePrevious, uiHomeNext}
	actionWidth := min(d(215), (width-2*gap)/3)
	for i, handle := range h.actions {
		label := a.uiText(keys[i])
		if getText(handle) != label { setText(handle, label) }
		setEnabled(handle, !a.busy && i != 2 && (i != 3 || start > 0) && (i != 4 || end < len(a.recent.favorites)))
		if i < 3 {
			raise(handle, (a.width-3*actionWidth-2*gap)/2+i*(actionWidth+gap), top+d(26), actionWidth, d(44))
		} else if len(a.recent.favorites) > h.capacity {
			a.setTooltip(handle, label)
			raise(handle, left+width-d(36)*(5-i), top+d(90), d(32), d(32))
		} else {
			showControl(handle, false)
		}
	}
	cardWidth := (width-(cols-1)*gap)/cols
	cardHeight := min(d(240), (height-d(152)-(rows-1)*gap)/rows)
	for i, handle := range h.cards {
		if i >= len(h.paths) {
			showControl(h.pins[i],false)
			showControl(handle, false)
			continue
		}
		path := h.paths[i]
		if getText(handle) != path { setText(handle, path) }
		a.setTooltip(handle, path)
		setEnabled(handle, !a.busy)
		rowCount:=min(cols,len(h.paths)-(i/cols)*cols)
		rowLeft:=(a.width-rowCount*cardWidth-(rowCount-1)*gap)/2
		raise(handle, rowLeft+(i%cols)*(cardWidth+gap), top+d(134)+(i/cols)*(cardHeight+gap), cardWidth, cardHeight)
		pin:=h.pins[i]
		setEnabled(pin,!a.busy)
		setText(pin,a.favoriteCaption(path))
		a.setTooltip(pin,a.favoriteCaption(path)+" · "+filepath.Base(path))
		raise(pin,rowLeft+(i%cols)*(cardWidth+gap)+cardWidth-d(34),top+d(134)+(i/cols)*(cardHeight+gap)+d(5),d(28),d(28))
	}
}

func (a *app) homePage(delta int) {
	h := &a.home
	page, _, _ := homePageRange(len(a.recent.favorites), h.capacity, h.page+delta)
	if page != h.page {
		h.page = page
		a.layoutHome()
		setFocus.Call(h.cards[0])
	}
}

func (a *app) homeCommand(handle uintptr) bool {
	h := &a.home
	if handle == 0 { return false }
	if handle == h.back { return true }
	if i := slices.Index(h.actions[:], handle); i >= 0 {
		if a.busy { return true }
		switch i {
		case 0: a.openDialog()
		case 1: a.chooseFileMenuOption(idRecentFiles)
		case 3: a.homePage(-1)
		case 4: a.homePage(1)
		}
		return true
	}
	if i:=slices.Index(h.pins[:],handle); i>=0 {
		if i<len(h.paths) { a.toggleFavorite(h.paths[i]) }
		return true
	}
	if i := slices.Index(h.cards[:], handle); i >= 0 {
		if !a.busy && i < len(h.paths) {
			path := h.paths[i]
			if h.images[i].missing {
				notice(a.window, a.uiText(uiHomeMissing)+"\r\n"+path, 0x30)
				h.stop()
				a.layoutHome()
			} else {
				a.openDocument(path, "")
			}
		}
		return true
	}
	for _, control := range a.commandBar.controls {
		if control.handle == handle {
			switch control.id {
			case idHeaderHome, idHeaderThemeMode, idHeaderSettings, idHeaderFile:
			default: a.leaveHome()
			}
			break
		}
	}
	return false
}

func (a *app) homeInput(msg *winMessage) bool {
	h := &a.home
	if !h.visible || a.fileMenu.open { return false }
	if !a.busy && (msg.message==0x0205 || msg.message==0x0100 && (msg.wParam==0x5d || msg.wParam==0x79 && keyDown(0x10))) {
		i:=slices.Index(h.cards[:],msg.window)
		if i<0 { i=slices.Index(h.pins[:],msg.window) }
		if i>=0 && i<len(h.paths) {
			pos:=point{int32(a.scale(10)),int32(a.scale(20))}
			if msg.message==0x0205 { pos=point{int32(int16(msg.lParam)),int32(int16(msg.lParam>>16))} }
			user32.NewProc("ClientToScreen").Call(msg.window,uintptr(unsafe.Pointer(&pos)))
			a.filePathMenu(h.paths[i],pos)
			return true
		}
	}
	if msg.message == 0x020a {
		if int16(msg.wParam>>16) < 0 { a.homePage(1) } else { a.homePage(-1) }
		return true
	}
	if msg.message != 0x0100 { return false }
	// Preserve application shortcuts by first returning to the document.
	if keyDown(0x11) && msg.wParam != 'O' {
		if a.activeTab != nil { a.leaveHome() }
		return false
	}
	switch msg.wParam {
	case 0x1b:
		if a.activeTab != nil { a.leaveHome() }
	case 'O':
		if keyDown(0x11) { a.openDialog() }
	case 0x21: a.homePage(-1)
	case 0x22: a.homePage(1)
	case 9, 13, 32:
		items := []uintptr{h.actions[0], h.actions[1]}
		items = append(items, h.cards[:len(h.paths)]...)
		i := slices.Index(items, msg.window)
		if msg.wParam == 9 {
			step := 1
			if keyDown(0x10) { step = -1 }
			setFocus.Call(items[(i+step+len(items))%len(items)])
		} else if i >= 0 || slices.Contains(h.actions[:], msg.window) {
			a.homeCommand(msg.window)
		} else if msg.window == a.window {
			a.openDialog()
		} else {
			return false
		}
	default:
		if msg.window != h.back && !slices.Contains(h.actions[:], msg.window) && !slices.Contains(h.cards[:], msg.window) && msg.window != a.window {
			return false
		}
	}
	return true
}

func (a *app) drawHome(item *buttonDraw) bool {
	h, d := &a.home, a.scale
	if !h.visible || item.handle == 0 { return false }
	r, dc := item.bounds, item.dc
	if i:=slices.Index(h.pins[:],item.handle); i>=0 {
		body:=panelColor
		if a.navigationHot(item) { body=uiColors["hover"] }
		fillColor(dc,r,body)
		if i<len(h.paths) { a.drawFavoritePin(dc,r,h.paths[i],selectionColor,body) }
		if item.state&16!=0 { a.drawFocus(dc,r) }
		return true
	}
	if item.handle == h.back {
		fillColor(dc, r, panelColor)
		left := int32((a.width-min(a.width-d(48),d(1080)))/2)
		label := a.uiText(uiHomeFavorites)
		if len(a.recent.favorites) > h.capacity && h.capacity > 0 {
			label += fmt.Sprintf("   %d / %d", h.page+1, 1+(len(a.recent.favorites)-1)/h.capacity)
		}
		drawText(dc, label, rect{left,int32(d(90)),r.right-left,int32(d(122))}, a.titleFont, textColor, 1)
		if len(a.recent.favorites) == 0 {
			drawText(dc, a.uiText(uiHomeEmpty), rect{left,int32(d(134)),r.right-left,int32(d(168))}, a.normalFont, mutedColor, 1|0x8000)
		}
		return true
	}
	action := slices.Index(h.actions[:], item.handle)
	card := slices.Index(h.cards[:], item.handle)
	if action < 0 && card < 0 { return false }
	fillColor(dc, r, panelColor)
	body, border, ink := inputColor, divider, textColor
	if item.state&4 != 0 {
		ink = disabledColor
	} else if a.navigationHot(item) || item.state&1 != 0 {
		body, border = uiColors["hover"], uiColors["accentStrong"]
	}
	rounded(dc, r, d(8), body, border)
	if action >= 0 {
		label := getText(item.handle)
		switch action {
		case 3: label = "‹"
		case 4: label = "›"
		}
		if action == 0 || action == 1 {
			symbol := "i-open_document"
			if action == 1 { symbol = "i-open_folder" }
			drawUIIcon(dc, symbol, d(12), (int(r.bottom)-d(20))/2, d(20), ink, body)
			r.left += int32(d(38))
			r.right -= int32(d(6))
		}
		drawText(dc, label, r, a.labelFont, ink, 1|0x8000)
	} else if card < len(h.paths) {
		path := h.paths[card]
		preview := h.images[card]
		w, height := int(r.right)-d(24), int(r.bottom)-d(68)
		if image := preview.image; image != nil && image.width > 0 && image.height > 0 && height > 0 {
			fit := min(float64(w)/float64(image.width), float64(height)/float64(image.height))
			pw, ph := max(1,int(float64(image.width)*fit)), max(1,int(float64(image.height)*fit))
			x, y := (int(r.right)-pw)/2, d(10)+(height-ph)/2
			fillColor(dc, rect{int32(x-1),int32(y-1),int32(x+pw+1),int32(y+ph+1)}, divider)
			gdi32.NewProc("SetStretchBltMode").Call(dc, 4)
			drawBitmap(dc, image, x, y, pw, ph)
		} else if h.answered[card] {
			key := uiHomeFailed
			if preview.missing { key = uiHomeMissing }
			drawText(dc, a.uiText(key), rect{int32(d(5)),0,r.right-int32(d(5)),int32(height+d(20))}, a.normalFont, mutedColor, 1|0x8000)
		} else {
			drawUIIcon(dc, "i-pdf_document", (int(r.right)-d(32))/2, (height-d(12))/2, d(32), mutedColor, body)
		}
		x := int32(d(10))
		drawText(dc, filepath.Base(path), rect{x,r.bottom-int32(d(52)),r.right-x,r.bottom-int32(d(29))}, a.labelFont, ink, 0x8000)
		drawText(dc, filepath.Dir(path), rect{x,r.bottom-int32(d(29)),r.right-x,r.bottom-int32(d(6))}, a.normalFont, mutedColor, 0x4000)
	}
	if item.state&16 != 0 { a.drawFocus(dc, item.bounds) }
	return true
}
