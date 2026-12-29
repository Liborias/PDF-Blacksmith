package main

import (
	"syscall"
	"unsafe"
)

var navigationSubclass = syscall.NewCallback(navigationButtonProc)

func watchNavigationHover(handle uintptr) {
	comctl32.NewProc("SetWindowSubclass").Call(handle, navigationSubclass, 1, 0)
}

func trackMouseLeave(hwnd uintptr) bool {
	track := struct {
		size, flags uint32
		window      uintptr
		hover       uint32
	}{flags: 2, window: hwnd} // TME_LEAVE
	track.size = uint32(unsafe.Sizeof(track))
	ok, _, _ := user32.NewProc("TrackMouseEvent").Call(uintptr(unsafe.Pointer(&track)))
	return ok != 0
}

func navigationButtonProc(hwnd uintptr, message uint32, wParam, lParam, id, data uintptr) uintptr {
	a := window
	if d:=activePrintPreview; d!=nil && d.pdf.host!=nil && d.pdf.host.panelButtons[hwnd] {
		a = d.pdf.host
	}
	switch message {
	case 0x0200: // WM_MOUSEMOVE
		if a.hoveredNavigation != hwnd && trackMouseLeave(hwnd) {
			a.setNavigationHover(hwnd)
		}
	case 0x0018, 0x000a: // WM_SHOWWINDOW, WM_ENABLE
		if wParam == 0 && a.hoveredNavigation == hwnd {
			a.setNavigationHover(0)
		}
	case 0x02a3, 0x0082: // WM_MOUSELEAVE, WM_NCDESTROY
		if a.hoveredNavigation == hwnd {
			a.setNavigationHover(0)
		}
	}
	result, _, _ := defSubclass.Call(hwnd, uintptr(message), wParam, lParam)
	return result
}

func (a *app) setNavigationHover(handle uintptr) {
	previous := a.hoveredNavigation
	a.hoveredNavigation = handle
	if a.hasPropertyIconHelp(previous) || a.hasPropertyIconHelp(handle) {
		a.refreshPropertyIconHelp()
	}
	if previous != 0 {
		invalidate(previous)
	}
	if handle != 0 {
		invalidate(handle)
	}
	// Title, pin and close share the tab hover state.
	for _, tab := range a.tabs {
		if previous == tab.button || previous == tab.close || handle == tab.button || handle == tab.close || handle == tab.pin || previous == tab.pin {
			invalidate(tab.pin)
			invalidate(tab.button)
			invalidate(tab.close)
		}
	}
}

func (a *app) navigationHot(item *buttonDraw) bool {
	return item.state&(1|64) != 0 || a.hoveredNavigation == item.handle
}

func (a *app) paintNavigation(dc uintptr, bounds rect, base paletteColor, disabled, selected, hovered bool) navigationStyle {
	style := uiColors.navigation(base, disabled, selected, hovered)
	fillColor(dc, bounds, style.fill)
	if style.accent {
		edge := bounds
		edge.right = min(edge.right, edge.left+int32(a.scale(2)))
		fillColor(dc, edge, selectionColor)
	}
	return style
}

func (a *app) drawToolNavigation(item *buttonDraw) {
	disabled := item.state&4 != 0
	selected := int(item.controlID) == a.tool
	hot := !disabled && a.navigationHot(item)
	// Selection remains identifiable while the pointer visits another row.
	style := uiColors.navigation(panelColor, disabled, selected, hot && !selected)
	if hot && !selected { style.accent = false }
	if disabled && selected { style.accent = true }
	fillColor(item.dc, item.bounds, style.fill)
	if style.accent {
		edge := item.bounds
		edge.right = min(edge.right, edge.left+int32(a.scale(3)))
		fillColor(item.dc, edge, selectionColor)
	}
	if hot && selected {
		b := item.bounds
		fillColor(item.dc, rect{b.left+int32(a.scale(3)),b.bottom-1,b.right,b.bottom}, selectionColor)
	}
	if !a.drawToolIconLabel(item, style.ink, style.fill) {
		drawText(item.dc, getText(item.handle), item.bounds, a.labelFont, style.ink, 1|0x8000)
	}
	if !disabled && item.state&16 != 0 {
		a.drawFocus(item.dc, item.bounds)
	}
}
