package main

import (
	"slices"
	"syscall"
	"unsafe"
)

var fontPickerCallback uintptr

func init() { fontPickerCallback = syscall.NewCallback(fontPickerProc) }

type fontPicker struct {
	swap *faceCheckSession
	footer int
	hwnd, edit                                      uintptr
	choice                                          *choiceControl
	faces                                           []fontIdentity
	recent, matches                                 []int
	bar                                             *panelScrollbar
	width, height, row, top, visible, active, wheel int
	hotRecent                                       int
}

func (a *app) pickerFaces(c *choiceControl) []fontIdentity {
	faces := make([]fontIdentity, len(c.names))
	for i, label := range c.names {
		faces[i].label = label
		if i < len(a.textTool.fontKeys) {
			faces[i].key = a.textTool.fontKeys[i]
		}
	}
	return faces
}

// Keep the filter inside the main window so the inline editor retains its selection.
func (a *app) showFontPicker(c *choiceControl) bool {
	return a.showFontPickerAt(c,c.handle)
}

func (a *app) showFontPickerAt(c *choiceControl, origin uintptr) bool {
	a.closeFontPicker(-1)
	var bounds, anchor rect
	getClientRect.Call(a.window, uintptr(unsafe.Pointer(&bounds)))
	if ok, _, _ := user32.NewProc("GetWindowRect").Call(origin, uintptr(unsafe.Pointer(&anchor))); ok == 0 {
		return false
	}
	user32.NewProc("MapWindowPoints").Call(0, a.window, uintptr(unsafe.Pointer(&anchor)), 2)
	d := a.scale
	width:=360
	if origin==a.textTool.replaceFace {width=570}
	w, h := min(d(width), int(bounds.right)), min(d(430), int(bounds.bottom))
	if w < d(140) || h < d(110) {
		return false
	}
	x := max(0, min(int(anchor.right)-w, int(bounds.right)-w))
	y := int(anchor.bottom)
	if y+h > int(bounds.bottom) {
		y = max(0, int(anchor.top)-h)
	}
	p := &fontPicker{choice: c, faces: a.pickerFaces(c), width: w, height: h, row: d(25)}
	p.hwnd, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(wideString("STATIC"))), 0, wsChild|0x02000100, uintptr(x), uintptr(y), uintptr(w), uintptr(h), a.window, 0, a.instance, 0)
	if p.hwnd == 0 {
		return false
	}
	if ok, _, _ := comctl32.NewProc("SetWindowSubclass").Call(p.hwnd, fontPickerCallback, 1, 0); ok == 0 {
		destroyWindow.Call(p.hwnd)
		return false
	}
	a.fontPicker = p
	p.edit, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(wideString("EDIT"))), 0, wsChild|wsVisible|esAutoHscroll, uintptr(d(14)), uintptr(d(12)), uintptr(w-d(28)), uintptr(d(22)), p.hwnd, 1, a.instance, 0)
	p.bar = a.addPanelScrollbar(p.hwnd, func(pos int) {
		p.bar.position = pos
		p.active = max(pos, min(p.active, pos+p.visible-1))
		invalidate(p.hwnd)
		invalidate(p.bar.handle)
	})
	if p.edit == 0 || p.bar.handle == 0 {
		a.closeFontPicker(-1)
		return false
	}
	sendMessage.Call(p.edit, wmSetFont, a.normalFont, 1)
	sendMessage.Call(p.edit, 0x1501, 1, uintptr(unsafe.Pointer(wideString(a.uiText("win32.font.filter")))))
	if c.handle == a.textTool.font && a.activeTab != nil && a.view != nil && h >= d(170) {
		p.footer = d(34)
	}
	p.filter(a, "")
	if origin==c.handle {a.requestInlineCatalog(c)}
	user32.NewProc("SetWindowPos").Call(p.hwnd, 0, 0, 0, 0, 0, 0x43)
	setFocus.Call(p.edit)
	return true
}

func (p *fontPicker) filter(a *app, q string) {
	p.recent, p.matches = fontMatches(p.faces, a.recentFonts, q)
	catalog:=&a.textTool.catalog
	if p.swap==nil && len(catalog.faces)>0 {
		slices.SortStableFunc(p.matches,func(i,j int) int {
			_,left:=catalog.faces[p.faces[i].key]
			_,right:=catalog.faces[p.faces[j].key]
			if left==right { return 0 }
			if left { return -1 }
			return 1
		})
	}
	d := a.scale
	p.recent = p.recent[:min(len(p.recent), max(0, (p.height-p.footer-d(94))/p.row-1))]
	p.top = d(44)
	if p.swap != nil {
		p.recent = nil
		p.top += p.row
	}
	if len(p.recent) > 0 {
		p.top += d(26) + len(p.recent)*p.row
	}
	p.visible = max(1, (p.height-p.footer-p.top-d(4))/p.row)
	p.active = 0
	if p.swap==nil && q == "" && p.choice.placeholder == "" {
		p.active = max(0, slices.Index(p.matches, p.choice.index))
	}
	p.hotRecent = -1
	p.wheel = 0
	place(p.bar.handle, p.width-d(18), p.top, d(16), p.visible*p.row)
	start:=p.active-p.visible/2
	if p.swap==nil && len(catalog.faces)>0 && q=="" && p.choice.index>=0 && p.choice.index<len(p.faces) {
		if _,ok:=catalog.faces[p.faces[p.choice.index].key]; !ok { start=0; p.active=0 }
	}
	p.bar.update(len(p.matches), p.visible, start, true)
	invalidate(p.hwnd)
}

func (a *app) closeFontPicker(index int) {
	p := a.fontPicker
	if p == nil {
		return
	}
	if p.swap != nil {
		if index >= 0 {
			a.selectFaceCheck(index)
			return
		}
		p.swap.stop()
	}
	a.fontPicker = nil
	if p.bar != nil {
		delete(a.scrollbars, p.bar.handle)
	}
	destroyWindow.Call(p.hwnd)
	// Invalidate the exposed controls in one deferred, erase-free pass.
	// An immediate erase while RichEdit reflows can leave white child rectangles.
	user32.NewProc("RedrawWindow").Call(a.window,0,0,menuRedrawFlags &^ 0x0100)
	if index < 0 || index >= len(p.faces) || a.busy || !slices.Equal(p.faces, a.pickerFaces(p.choice)) {
		return
	}
	a.applyChoice(p.choice, index)
	if p.choice.index==index { a.recentFonts = rememberFont(a.recentFonts,p.faces[index]) }
	a.focusInlineEditor()
}

func (a *app) routeFontPicker(m *winMessage) bool {
	p := a.fontPicker
	if p == nil {
		return false
	}
	switch m.message {
	case 0x201, 0x204, 0x207, 0xa1, 0xa4:
		if m.window != p.hwnd && m.window != p.edit && m.window != p.bar.handle {
			a.closeFontPicker(-1)
			return m.window == p.choice.handle
		}
	case 0x20a:
		p.wheel += int(int16(m.wParam >> 16))
		p.bar.setPosition(p.bar.position - 3*(p.wheel/120))
		p.wheel %= 120
		return true
	case 0x100, 0x101, 0x102, 0x104, 0x105, 0x106:
		if m.window != p.edit {
			a.closeFontPicker(-1)
			return false
		}
		if m.message == 0x100 {
			if m.wParam == 'R' && keyDown(0x11) && p.footer != 0 {
				a.toggleFaceCheck()
				return true
			}
			switch m.wParam {
			case 27, 9:
				a.closeFontPicker(-1)
				setFocus.Call(p.choice.handle)
				return true
			case 13:
				if p.active < len(p.matches) && p.active >= p.bar.position && p.active < p.bar.position+p.visible {
					a.closeFontPicker(p.matches[p.active])
				}
				return true
			case 38, 40, 33, 34:
				step := 1
				if m.wParam == 33 || m.wParam == 34 {
					step = p.visible
				}
				if m.wParam == 38 || m.wParam == 33 {
					step = -step
				}
				p.active = max(0, min(len(p.matches)-1, p.active+step))
				p.bar.setPosition(min(p.active, max(p.bar.position, p.active-p.visible+1)))
				invalidate(p.hwnd)
				return true
			}
		}
		translateMsg.Call(uintptr(unsafe.Pointer(m)))
		dispatchMsg.Call(uintptr(unsafe.Pointer(m)))
		return true
	}
	return false
}

func fontPickerProc(hwnd uintptr, msg uint32, w, l, id, ref uintptr) uintptr {
	a := window
	if p := a.fontPicker; p != nil && p.hwnd == hwnd {
		switch msg {
		case wmEraseBkgnd:
			return 1
		case wmCtlColorEdit:
			gdiTextColor.Call(w, textColor.win())
			gdiBkColor.Call(w, inputColor.win())
			return a.inputBrush
		case wmCommand:
			if p.bar != nil && l == p.edit && w>>16 == 0x300 {
				p.filter(a, getText(l))
			}
			return 0
		case wmPaint:
			var info paintInfo
			dc, _, _ := user32.NewProc("BeginPaint").Call(hwnd, uintptr(unsafe.Pointer(&info)))
			p.paint(a, dc)
			user32.NewProc("EndPaint").Call(hwnd, uintptr(unsafe.Pointer(&info)))
			return 0
		case 0x200: // Pointer feedback only, never apply a face on hover.
			y := int(int16(l >> 16))
			hot := -1
			if y >= p.top {
				row := (y - p.top) / p.row
				if row < p.visible && p.bar.position+row < len(p.matches) && p.active != p.bar.position+row {
					p.active = p.bar.position + row
					invalidate(hwnd)
				}
			} else if y >= a.scale(66) && len(p.recent) > 0 {
				hot = (y - a.scale(66)) / p.row
			}
			if hot != p.hotRecent {
				p.hotRecent = hot
				trackMouseLeave(hwnd)
				invalidate(hwnd)
			}
			return 0
		case 0x2a3:
			p.hotRecent = -1
			invalidate(hwnd)
			return 0
		case 0x201:
			y := int(int16(l >> 16))
			if p.footer != 0 && y >= p.height-p.footer {
				a.toggleFaceCheck()
				return 0
			}
			if y >= p.top {
				row := (y - p.top) / p.row
				i := p.bar.position + row
				if row < p.visible && i < len(p.matches) {
					a.closeFontPicker(p.matches[i])
				}
			} else if y >= a.scale(66) && len(p.recent) > 0 {
				if i := (y - a.scale(66)) / p.row; i < len(p.recent) {
					a.closeFontPicker(p.recent[i])
				}
			} else {
				setFocus.Call(p.edit)
			}
			return 0
		}
	}
	r, _, _ := defSubclass.Call(hwnd, uintptr(msg), w, l)
	return r
}

func (p *fontPicker) paint(a *app, dc uintptr) {
	d := a.scale
	box := func(x, y, w, h int) rect { return rect{int32(x), int32(y), int32(x + w), int32(y + h)} }
	rounded(dc, box(0, 0, p.width, p.height), d(5), panelColor, divider)
	rounded(dc, box(d(7), d(6), p.width-d(14), d(32)), d(5), inputColor, uiColors["focus"])
	label := func(y int, s string, ink paletteColor) {
		drawText(dc, s, box(d(13), y, p.width-d(34), p.row), a.normalFont, ink, 0x8000)
	}
	if len(p.recent) > 0 {
		label(d(40), a.uiText("win32.font.recent"), mutedColor)
		for i, index := range p.recent {
			if p.hotRecent == i {
				fillColor(dc, box(d(6), d(66)+i*p.row, p.width-d(12), p.row), uiColors["hover"])
			}
			label(d(66)+i*p.row, p.faces[index].label, textColor)
		}
		fillColor(dc, box(d(8), p.top-d(2), p.width-d(16), 1), divider)
	}
	if p.footer != 0 {
		y := p.height-p.footer
		fillColor(dc, box(d(8), y, p.width-d(16), 1), divider)
		key := uiMessage("win32.swap.start")
		if p.swap != nil {
			key = "win32.swap.back"
			label(d(43), p.swap.title(a), textColor)
		}
		label(y+d(4), a.uiText(key), textColor)
	}
	if len(p.matches) == 0 && (p.swap == nil || p.swap.done == nil) {
		label(p.top, a.uiText("win32.font.empty"), mutedColor)
	}
	for i := p.bar.position; i < min(len(p.matches), p.bar.position+p.visible); i++ {
		y := p.top + (i-p.bar.position)*p.row
		if i == p.active {
			fillColor(dc, box(d(6), y, p.width-d(26), p.row), uiColors["hover"])
		}
		face:=p.faces[p.matches[i]]
		ink:=textColor
		if f,ok:=a.textTool.catalog.faces[face.key];ok && len(f.Preview)==0 { ink=mutedColor }
		label(y,face.label,ink)
	}
}
