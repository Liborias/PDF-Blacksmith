package main

import (
	"strings"
	"unsafe"
)

type propertyHelpPopup struct {
	handle, text, anchor uintptr
	body                 string
}

func (a *app) togglePropertyHelp(anchor uintptr, section *propertySection) {
	help := &a.propertyHelp
	if help.anchor == anchor {
		a.hidePropertyHelp(true)
		return
	}
	a.hidePropertyHelp(false)
	if help.handle == 0 {
		help.handle, _, _ = createWindow.Call(wsExPanelComposited, uintptr(unsafe.Pointer(wideString("PDFBlaksmithSidebar"))), 0,
			wsChild|0x06000000, 0, 0, 1, 1, a.window, 0, a.instance, 0)
		if help.handle == 0 {
			return
		}
		a.controlParent = help.handle
		help.text = a.readout(0, 0, 1, 1)
		a.controlParent = 0
	}
	body := a.propertyHelpText(section)
	help.anchor, help.body = anchor, body
	pane := a.scrollPanes[help.text]
	if pane == nil || pane.bar == nil {
		a.hidePropertyHelp(false)
		return
	}
	pane.arrange(rect{}, false)
	setText(help.text, multiline(body))
	a.updatePropertyHelp()
	if help.anchor == 0 {
		return
	}
	if a.tooltip != 0 {
		sendMessage.Call(a.tooltip, 0x0401, 0, 0) // TTM_ACTIVATE
	}
	setFocus.Call(help.text)
	sendMessage.Call(help.text, 0x00b1, 0, 0) // EM_SETSEL
	pane.bar.setPosition(0)
	invalidate(anchor)
}

func (a *app) hidePropertyHelp(restoreFocus bool) {
	help := &a.propertyHelp
	anchor := help.anchor
	if anchor == 0 {
		return
	}
	help.anchor = 0
	a.hideFileMenuSurface(help.handle)
	if a.tooltip != 0 {
		sendMessage.Call(a.tooltip, 0x0401, 1, 0)
	}
	invalidate(anchor)
	if restoreFocus {
		visible, _, _ := user32.NewProc("IsWindowVisible").Call(anchor)
		enabled, _, _ := user32.NewProc("IsWindowEnabled").Call(anchor)
		if visible != 0 && enabled != 0 {
			setFocus.Call(anchor)
		}
	}
}

func (a *app) updatePropertyHelp() {
	help := &a.propertyHelp
	if help.anchor == 0 {
		return
	}
	visible, _, _ := user32.NewProc("IsWindowVisible").Call(help.anchor)
	pane := a.scrollPanes[help.text]
	if visible == 0 || pane == nil || pane.bar == nil {
		a.hidePropertyHelp(false)
		return
	}
	d := a.scale
	var anchor rect
	if ok, _, _ := user32.NewProc("GetWindowRect").Call(help.anchor, uintptr(unsafe.Pointer(&anchor))); ok == 0 {
		a.hidePropertyHelp(false)
		return
	}
	user32.NewProc("MapWindowPoints").Call(0, a.window, uintptr(unsafe.Pointer(&anchor)), 2)
	parent, _, _ := user32.NewProc("GetParent").Call(help.anchor)
	work := tooltipBox{d(6), d(headerHeight), a.width-d(6), a.height-d(24)}
	width := d(346)
	if parent == a.sidebar {
		if a.full || a.settingsWidth == 0 || anchor.bottom <= a.detailsArea.top || anchor.top >= a.detailsArea.bottom ||
			anchor.right <= a.detailsArea.left || anchor.left >= a.detailsArea.right {
			a.hidePropertyHelp(false)
			return
		}
		width = a.settingsWidth - d(28)
		work = tooltipBox{
			max(work.left, int(a.detailsArea.left)+d(8)),
			max(0, int(a.detailsArea.top)),
			min(work.right, int(a.detailsArea.right)-d(8)),
			min(work.bottom, int(a.detailsArea.bottom)),
		}
	}
	// The text Help menu is left-aligned; the question marks are right-aligned.
	alignLeft := help.anchor == a.headerControl(idHeaderHelp)
	source := tooltipBox{int(anchor.left), int(anchor.top), int(anchor.right), int(anchor.bottom)}
	pad, gap := d(8), d(4)
	minHeight := max(d(30), 2*pad+pane.lineHeight)
	minWidth := max(d(120), 2*pad+d(24)+1)
	box, ok := propertyHelpPosition(source, work, width, d(272), minWidth, minHeight, gap, alignLeft)
	if !ok {
		a.hidePropertyHelp(false)
		return
	}
	width = box.right-box.left
	// Measure conservatively with both edit margins and the custom scrollbar
	// gutter reserved. The actual pane reflows and hides the gutter if it fits.
	measure := rect{right: int32(max(1, width-2*pad-d(14)-2*d(5)))}
	height := d(272)
	dc, _, _ := user32.NewProc("GetDC").Call(help.text)
	if dc != 0 {
		old, _, _ := gdiSelect.Call(dc, a.normalFont)
		measured, _, _ := winDrawText.Call(dc, uintptr(unsafe.Pointer(wideString(help.body))), ^uintptr(0),
			uintptr(unsafe.Pointer(&measure)), 0x0450) // DT_CALCRECT | DT_WORDBREAK | DT_NOPREFIX
		gdiSelect.Call(dc, old)
		user32.NewProc("ReleaseDC").Call(help.text, dc)
		if measured != 0 {
			height = max(minHeight, min(height, int(measure.bottom)+2*pad+pane.lineHeight))
		}
	}
	box, ok = propertyHelpPosition(source, work, width, height, minWidth, minHeight, gap, alignLeft)
	if !ok {
		a.hidePropertyHelp(false)
		return
	}
	height = box.bottom-box.top
	// Arrange the text and scroll bar before exposing the new popup.
	pane.arrange(rect{int32(pad), int32(pad), int32(width-pad), int32(height-pad)}, true)
	if shown, _, _ := user32.NewProc("SetWindowPos").Call(help.handle, 0, uintptr(box.left), uintptr(box.top), uintptr(width), uintptr(height), 0x0050); shown == 0 {
		a.hidePropertyHelp(false)
		return
	}
	user32.NewProc("RedrawWindow").Call(help.handle, 0, 0, menuRedrawFlags)
}

func (a *app) propertyHelpInput(msg *winMessage) bool {
	help := &a.propertyHelp
	if help.anchor == 0 {
		return false
	}
	pane := a.scrollPanes[help.text]
	if pane == nil || pane.bar == nil {
		a.hidePropertyHelp(false)
		return false
	}
	switch msg.message {
	case 0x0201, 0x0204, 0x0207, 0x00a1, 0x00a4, 0x00a7:
		switch msg.window {
		case help.anchor, help.handle, help.text, pane.bar.handle:
		default:
			a.hidePropertyHelp(false)
		}
	case 0x020a:
		screen := point{int32(int16(msg.lParam)), int32(int16(msg.lParam >> 16))}
		var bounds rect
		user32.NewProc("GetWindowRect").Call(help.handle, uintptr(unsafe.Pointer(&bounds)))
		if contains(bounds, screen.x, screen.y) {
			delta := int(int16(msg.wParam >> 16))
			rows := max(1, absTextDrag(int32(delta/40)))
			if delta < 0 {
				rows = -rows
			}
			if delta != 0 {
				pane.bar.setPosition(pane.bar.position - int(rows))
			}
			return true
		}
		a.hidePropertyHelp(false)
	case 0x0100:
		switch msg.wParam {
		case 0x1b:
			a.hidePropertyHelp(true)
			return true
		case 9:
			if msg.window == help.text {
				msg.window = help.anchor
				a.hidePropertyHelp(true)
			}
		case 0x0d:
			if msg.window == help.anchor {
				a.hidePropertyHelp(true)
				return true
			}
		}
	}
	return false
}

type propertyShortcut struct {
	key    string
	action uiMessage
}

func (a *app) propertyHelpText(section *propertySection) string {
	var body []string
	title := uiMessage("")
	if section != nil {
		title = section.title
		body = append(body, a.uiText(section.description))
		if section.detail != nil {
			if detail := section.detail(); detail != "" {
				body = append(body, detail)
			}
		}
	}
	legend := []string{a.uiText(uiShortcuts)}
	if section != nil && section.instructions != "" {
		legend = append(legend, a.uiText(section.instructions))
	}
	for _, shortcut := range propertyShortcuts(title) {
		line := a.uiText(shortcut.action)
		if shortcut.key != "" {
			line = shortcut.key + "  ·  " + line
		}
		legend = append(legend, line)
	}
	if len(legend) == 1 {
		legend = append(legend, a.uiText(uiPropertyNoShortcut))
	} else if title != "" {
		legend = append(legend, "Tab / Shift+Tab  ·  "+a.uiText(uiPropertyTab))
	}
	return strings.Join(append(body, strings.Join(legend, "\n")), "\n\n")
}

func propertyShortcuts(title uiMessage) []propertyShortcut {
	switch title {
	case "":
		return []propertyShortcut{
			{"Ctrl+O", uiOpenPDF}, {"Ctrl+S", uiSave}, {"Ctrl+Shift+S", uiSaveAs}, {"Ctrl+P", uiPrint},
			{"Ctrl+W", uiPropertyCloseTab}, {"Ctrl+Tab / Ctrl+Shift+Tab", uiPropertySwitchTab},
			{"Ctrl+F", uiFind}, {"F3 / Shift+F3", uiPropertySearchResults},
			{"Ctrl+Z", uiUndo}, {"Ctrl+Y / Ctrl+Shift+Z", uiRedo},
			{"Ctrl++ / Ctrl+−", uiPropertyZoom}, {"Ctrl+0", uiFitPage}, {"", uiWheelZoom},
			{"F11 / Esc", uiPropertyFullscreen},
		}
	case uiViewMode:
		return []propertyShortcut{
			{"← / →", uiPropertyPageOrder}, {"↑ / ↓", uiPropertyScroll}, {"PgUp / PgDn", uiPropertyScroll},
			{"Home / End", uiPropertyPageEnds}, {"Ctrl++ / Ctrl+−", uiPropertyZoom}, {"Ctrl+0", uiFitPage},
			{"", uiWheelZoom}, {"F11 / Esc", uiPropertyFullscreen},
		}
	case uiDocumentText:
		return []propertyShortcut{
			{"Ctrl+F", uiFind}, {"Enter", uiPropertySearchEnter}, {"F3 / Shift+F3", uiPropertySearchResults},
		}
	case uiTextSelection:
		return []propertyShortcut{{"", uiPropertySkewDrag}, {"Ctrl+Z", uiUndo}, {"Ctrl+Y / Ctrl+Shift+Z", uiRedo}}
	case uiTextFormat:
		return []propertyShortcut{
			{"Ctrl+B", uiBold}, {"Ctrl+I", uiItalic}, {"Ctrl+U", uiUnderline},
			{"Ctrl+L", uiAlignLeft}, {"Ctrl+E", uiAlignCenter}, {"Ctrl+R", uiAlignRight}, {"Ctrl+J", uiJustify},
			{"Ctrl+X", uiCut}, {"Ctrl+C", uiCopy}, {"Ctrl+V", uiPaste}, {"Ctrl+A", uiSelectAll},
			{"Ctrl+Z", uiUndo}, {"Ctrl+Y / Ctrl+Shift+Z", uiRedo}, {"Ctrl+Enter", uiPropertyApplyText},
		}
	case uiObjectSelection:
		return []propertyShortcut{
			{"V", uiPropertyPointSelect}, {"M", uiPropertyRectSelect}, {"L → L", uiPropertyLasso},
			{"Enter", uiPropertyFinishLasso}, {"", uiPropertySelectModifiers}, {"", uiPropertyAltDrag}, {"", uiPropertySkewDrag},
			{"Ctrl+Z", uiUndo}, {"Ctrl+Y / Ctrl+Shift+Z", uiRedo},
		}
	case uiObjectActions:
		return []propertyShortcut{
			{"Ctrl+C", uiCopy}, {"Ctrl+V", uiPaste}, {"Ctrl+D", uiPropertyDuplicate}, {"Delete", uiDelete},
			{"Enter", uiConfirmImageCrop}, {"Esc", uiCancelImageCrop}, {"", uiPropertyCropWheel},
			{"Ctrl+Z", uiUndo}, {"Ctrl+Y / Ctrl+Shift+Z", uiRedo},
		}
	case uiMovePages, uiOCRPages, uiExportPages, uiSplitPages:
		return []propertyShortcut{{"", uiPropertySelectPages}}
	case uiRotateAndDelete:
		return []propertyShortcut{{"Delete", uiPropertyDeletePages}, {"", uiPropertySelectPages}}
	default:
		return nil
	}
}
