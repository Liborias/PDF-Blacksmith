package main

import "unsafe"

type choiceControl struct {
	handle       uintptr
	notification int
	names        []string
	messages     []uiMessage
	icons        []string // Optional, in the same order as names.
	placeholder  uiMessage
	index        int
}

func (a *app) choiceLabel(choice *choiceControl) string {
	if choice.placeholder != "" {
		return a.uiText(choice.placeholder)
	}
	return choice.names[choice.index]
}

type menuMeasure struct {
	controlType, controlID, itemID, width, height uint32
	data                                          uintptr
}

type menuInfo struct {
	size, mask, style, maxHeight uint32
	background                   uintptr
	contextHelpID                uint32
	data                         uintptr
}

type popupItem struct {
 magnetMenu,checkbox,expanded bool
	label, shortcut              string
	checked, disabled, separator bool
}

func (a *app) combo(id, x, y, width int, names []string) uintptr {
	command := 2000 + len(a.choices)
	handle := a.add("BUTTON", names[0], command, x, y, width, 28, wsTabstop|bsOwnerDraw, 0, a.normalFont)
	choice := &choiceControl{handle: handle, notification: id, names: names}
	a.choices[handle], a.choiceCommands[command] = choice, choice
	if a.addingTab != 0 && a.controlParent == a.sidebar {
		watchNavigationHover(handle)
	}
	return handle
}

func (a *app) uiCombo(id, x, y, width int, messages []uiMessage) uintptr {
	return a.comboWithMessages(id, x, y, width, make([]string, len(messages)), messages)
}

// An empty message keeps the supplied display name, for example an ICC profile name.
func (a *app) comboWithMessages(id, x, y, width int, names []string, messages []uiMessage) uintptr {
	a.uiLocale.applyChoiceMessages(names, messages)
	handle := a.combo(id, x, y, width, names)
	a.choices[handle].messages = messages
	return handle
}

func comboIndex(handle uintptr) int {
	if choice := window.choices[handle]; choice != nil {
		return choice.index
	}
	return -1
}

func chooseCombo(handle uintptr, index int) {
	window.choices[handle].selectIndex(index)
}

func (choice *choiceControl) selectIndex(index int) {
	if choice == nil || index < 0 || index >= len(choice.names) || index == choice.index && choice.placeholder == "" {
		return
	}
	choice.placeholder = ""
	choice.index = index
	setText(choice.handle, choice.names[index])
	invalidate(choice.handle)
}

func (a *app) drawChoice(item *buttonDraw) bool {
	choice := a.choices[item.handle]
	if choice == nil {
		return false
	}
	bounds, d := item.bounds, a.scale
	width, height := int(bounds.right-bounds.left), int(bounds.bottom-bounds.top)
	if width <= 0 || height <= 0 {
		return true
	}
	disabled, focused := item.state&4 != 0, item.state&16 != 0
	hot := !disabled && a.navigationHot(item)
	color, edge, ink := inputColor, divider, textColor
	if disabled {
		ink = mutedColor
	} else if hot {
		color, edge = uiColors["hover"], selectionColor
	}
	if focused && !disabled {
		edge = uiColors["focus"]
	}
	fillColor(item.dc, bounds, a.background(item.handle))
	rounded(item.dc, bounds, d(5), color, edge)
	if width >= d(26) && height >= d(12) {
		x, y := int(bounds.right)-d(13), int(bounds.top+bounds.bottom)/2
		a.arrow(item.dc, x, y, ink)
		bounds.right -= int32(d(24))
	} else {
		bounds.right -= int32(d(4))
	}
	bounds.left += int32(d(8))
	if choice.placeholder == "" && choice.index >= 0 && choice.index < len(choice.icons) {
		if icon := choice.icons[choice.index]; icon != "" && width >= d(64) && height >= d(18) {
			size := d(16)
			drawUIIcon(item.dc, icon, int(bounds.left), int(bounds.top+bounds.bottom)/2-size/2, size, ink, color)
			bounds.left += int32(size + d(6))
		}
	}
	if bounds.right > bounds.left {
		drawText(item.dc, a.choiceLabel(choice), bounds, a.normalFont, ink, 0x8000)
	}
	if focused && !disabled && width > 2*d(5) {
		a.drawFocus(item.dc, item.bounds)
	}
	return true
}

func (a *app) background(handle uintptr) paletteColor {
	if a.panelButtons[handle] {
		return panelColor
	}
	return canvasColor
}

func (a *app) arrow(dc uintptr, x, y int, color paletteColor) {
	pen, _, _ := gdiPen.Call(0, 1, color.win())
	old, _, _ := gdiSelect.Call(dc, pen)
	size := max(3, a.scale(4))
	gdi32.NewProc("MoveToEx").Call(dc, uintptr(x-size), uintptr(y-2), 0)
	gdi32.NewProc("LineTo").Call(dc, uintptr(x), uintptr(y+2))
	gdi32.NewProc("LineTo").Call(dc, uintptr(x+size+1), uintptr(y-2))
	gdiSelect.Call(dc, old)
	gdiDelete.Call(pen)
}

func (a *app) pickChoice(choice *choiceControl) int {
	items := make([]popupItem, len(choice.names))
	for index, name := range choice.names {
		items[index] = popupItem{label: name, checked: index == choice.index && choice.placeholder == ""}
	}
	return a.trackChoicePopup(choice.handle, a.choicePopupWidth(choice), items, choice.icons...)
}

func (a *app) openChoice(choice *choiceControl) {
	if choice.notification == idTextFont && a.showFontPicker(choice) {
		return
	}
	a.applyChoice(choice, a.pickChoice(choice))
}

func (a *app) applyChoice(choice *choiceControl, index int) {
	if index >= 0 && (index != choice.index || choice.placeholder != "") {
		if choice.notification==idTextFont && index<len(a.textTool.fontKeys) && !a.activateCatalogFace(a.textTool.fontKeys[index]) { return }
		width := a.preferredSettingsWidth()
		chooseCombo(choice.handle, index)
		a.command(choice.notification, 1)
		if width != a.preferredSettingsWidth() {
			a.layout()
		}
	}
}

// Use the measured localized labels rather than a fixed menu width. Only
// choices use this width; other menus retain their authored geometry.
func (a *app) choicePopupWidth(choice *choiceControl) int {
	if a.dpi <= 0 {
		return 302
	}
	wanted := 302
	for i, name := range choice.names {
		pixels := a.captionWidth(name, a.normalFont)
		padding := 48
		if i < len(choice.icons) && choice.icons[i] != "" {
			padding += 24 // The check mark moves to the right of an illustrated row.
		}
		wanted = max(wanted, (pixels*96+a.dpi-1)/a.dpi+padding)
	}
	var anchor rect
	if ok, _, _ := user32.NewProc("GetWindowRect").Call(choice.handle, uintptr(unsafe.Pointer(&anchor))); ok != 0 {
		wanted = max(wanted, int(anchor.right-anchor.left)*96/a.dpi)
		monitor, _, _ := user32.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&anchor)), 2)
		info := monitorInfo{size: uint32(unsafe.Sizeof(monitorInfo{}))}
		if ok, _, _ := user32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info))); ok != 0 {
			available := int(info.work.right-info.work.left)*96/a.dpi-24
			if available > 0 {
				return min(wanted, available)
			}
		}
	}
	return min(wanted, 600)
}

func (a *app) trackPopup(anchorHandle uintptr, width int, items []popupItem, icons ...string) int {
	anchor := rect{}
	user32.NewProc("GetWindowRect").Call(anchorHandle, uintptr(unsafe.Pointer(&anchor)))
	return a.trackPopupAt(point{anchor.left, anchor.bottom + 2}, width, items, icons...)
}

func (a *app) trackPopupAt(pos point, width int, items []popupItem, icons ...string) int {
	return a.trackPopupAtForChoice(pos,width,items,nil,icons...)
}

func (a *app) trackPopupAtForChoice(pos point, width int, items []popupItem, choice *choiceMenuSession, icons ...string) int {
	// Explicit native popups supersede any mouse-only header preview.
	a.hideViewHover()
	if a.fileMenu.open && a.fileMenu.hoverOnly { a.hideFileMenu(false) }
	menu, _, _ := user32.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return -1
	}
	brush := makeBrush(uiColors["popoverBg"])
	defer gdiDelete.Call(brush)
	defer user32.NewProc("DestroyMenu").Call(menu)
	info := menuInfo{mask: 2, background: brush} // MIM_BACKGROUND
	info.size = uint32(unsafe.Sizeof(info))
	user32.NewProc("SetMenuInfo").Call(menu, uintptr(unsafe.Pointer(&info)))
	appendItem := user32.NewProc("AppendMenuW")
	for index, entry := range items {
		item := uintptr(index + 1)
		flags := uintptr(0x100) // MF_OWNERDRAW
		if entry.disabled || entry.separator {
			flags |= 1 // MF_GRAYED
		}
		appendItem.Call(menu, flags, item, item)
	}
	a.popup, a.popupWidth, a.popupIcons = items, width, icons
	selected := a.runPopupMenu(menu,pos,choice)
	a.popup, a.popupIcons = nil, nil
	if index := int(selected) - 1; index >= 0 && index < len(items) && !items[index].disabled && !items[index].separator {
		return index
	}
	return -1
}

func (a *app) measurePopup(param uintptr) bool {
	if param == 0 || a.popup == nil {
		return false
	}
	var item menuMeasure
	copyDrawItem.Call(uintptr(unsafe.Pointer(&item)), param, unsafe.Sizeof(item))
	if item.controlType != 1 || item.data == 0 || item.data > uintptr(len(a.popup)) {
		return false
	}
	item.width = uint32(a.scale(a.popupWidth))
	item.height = uint32(a.scale(31))
	if a.popup[item.data-1].separator {
		item.height = uint32(a.scale(9))
	}
	copyDrawItem.Call(param, uintptr(unsafe.Pointer(&item)), unsafe.Sizeof(item))
	return true
}

func (a *app) drawPopup(item *buttonDraw) bool {
	if item.controlType != 1 || item.itemData == 0 || item.itemData > uintptr(len(a.popup)) {
		return false
	}
	icon := ""
	if int(item.itemData) <= len(a.popupIcons) {
		icon = a.popupIcons[item.itemData-1]
	}
 a.paintPopupEntry(item.dc, item.bounds, a.popup[item.itemData-1], item.state&1 != 0, icon)
	return true
}

func (a *app) paintPopupEntry(dc uintptr, bounds rect, entry popupItem, highlighted bool, icons ...string) {
	base := uiColors["popoverBg"]
	if entry.separator {
		fillColor(dc, bounds, base)
		y := (bounds.top + bounds.bottom) / 2
		fillColor(dc, rect{bounds.left + int32(a.scale(10)), y, bounds.right - int32(a.scale(10)), y + 1}, divider)
		return
	}
	style := a.paintNavigation(dc, bounds, base, entry.disabled, entry.checked, highlighted)
	d := a.scale
	icon := ""
	if len(icons) > 0 {
		icon = icons[0]
	}
	if icon != "" {
		size := d(14)
		drawUIIcon(dc, icon, int(bounds.left)+d(10), int(bounds.top+bounds.bottom)/2-size/2, size, style.ink, style.fill)
	}
	if entry.magnetMenu {
  if entry.expanded {
    x,y:=int(bounds.right)-d(15),int(bounds.top+bounds.bottom)/2
    for i:=0;i<=d(4);i++{fillColor(dc,rect{int32(x-i),int32(y+i-2),int32(x+i+1),int32(y+i-1)},style.ink)}
  }else{a.arrow(dc,int(bounds.right)-d(15),int(bounds.top+bounds.bottom)/2,style.ink)}
  bounds.right-=int32(d(22))
 }
 if entry.checkbox{
  x,y,n:=bounds.left+int32(d(7)),(bounds.top+bounds.bottom)/2,int32(d(7))
  for _,r:=range []rect{{x,y-n,x+2*n,y-n+1},{x,y+n-1,x+2*n,y+n},{x,y-n,x+1,y+n},{x+2*n-1,y-n,x+2*n,y+n}}{fillColor(dc,r,style.ink)}
 }
 if entry.checked {
  box := rect{bounds.left + int32(d(5)), bounds.top + int32(d(5)), bounds.left + int32(d(23)), bounds.bottom - int32(d(5))}
		if icon != "" {
			box.left, box.right = bounds.right-int32(d(25)), bounds.right-int32(d(7))
			bounds.right -= int32(d(24))
		}
		drawCheck(dc, box, style.ink)
	}
	bounds.left += int32(a.scale(30))
	bounds.right -= int32(a.scale(7))
	if entry.shortcut != "" {
		drawText(dc, entry.shortcut, bounds, a.normalFont, mutedColor, 2)
		bounds.right -= int32(a.scale(112))
	}
	drawText(dc, entry.label, bounds, a.normalFont, style.ink, 0x8000)
}
