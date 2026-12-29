package main

import "unsafe"

const (
	idPropertyFirst         = 600
	wmPropertyReadoutLayout = 0x801b
)

type propertySection struct {
	header, help       uintptr
	title, description uiMessage
	instructions       uiMessage
	detail             func() string
	collapsed          bool
}

func (a *app) beginPropertySection(title uiMessage, y int, description uiMessage) *propertySection {
	a.addingSection = 0
	id := idPropertyFirst + 2*len(a.propertySections)
	header := a.add("BUTTON", "", id, 16, y, 274, 22, wsTabstop|bsOwnerDraw, 0, a.labelFont)
	help := a.add("BUTTON", "", id+1, 290, y, 24, 22, wsTabstop|bsOwnerDraw, 0, a.normalFont)
	watchNavigationHover(header)
	watchNavigationHover(help)
	a.propertySections = append(a.propertySections, propertySection{header: header, help: help, title: title, description: description})
	a.addingSection = len(a.propertySections)
	section := &a.propertySections[a.addingSection-1]
	a.localizePropertySection(section)
	return section
}

func (a *app) updatePropertySectionCaption(section *propertySection) {
	action := uiCollapseSection
	if section.collapsed {
		action = uiExpandSection
	}
	caption := a.uiText(section.title) + " – " + a.uiText(action)
	setText(section.header, caption)
	a.setTooltip(section.header, caption)
	invalidate(section.header)
}

func (a *app) localizePropertySection(section *propertySection) {
	a.updatePropertySectionCaption(section)
	setText(section.help, a.uiText(uiHelp)+" – "+a.uiText(section.title))
	a.setTooltip(section.help, a.uiText(uiHelp)+" – "+a.uiText(section.title))
}

func (a *app) propertySectionCommand(id int) bool {
	index := (id - idPropertyFirst) / 2
	if id < idPropertyFirst || index >= len(a.propertySections) {
		return false
	}
	section := &a.propertySections[index]
	if (id-idPropertyFirst)%2 == 1 {
		a.togglePropertyHelp(section.help, section)
	} else {
		a.hidePropertyHelp(false)
		section.collapsed = !section.collapsed
		a.updatePropertySectionCaption(section)
		if section.header==a.saveAs.fonts.button && !section.collapsed { a.checkSaveFonts() }
		a.layoutPanel()
		a.revealFocusedControl()
	}
	return true
}

func (a *app) revealPropertyControl(handle uintptr) {
	for _, item := range a.panelItems[a.detailsTab()] {
		if item.handle == handle && item.section > 0 {
			section := &a.propertySections[item.section-1]
			if section.collapsed {
				section.collapsed = false
				a.updatePropertySectionCaption(section)
				a.layoutPanel()
			}
			return
		}
	}
}

func (a *app) drawPropertySectionButton(item *buttonDraw) bool {
	index := (int(item.controlID) - idPropertyFirst) / 2
	if int(item.controlID) < idPropertyFirst || index >= len(a.propertySections) {
		return false
	}
	section := &a.propertySections[index]
	if item.handle != section.header && item.handle != section.help {
		return false
	}
	bounds, d := item.bounds, a.scale
	width, height := bounds.right-bounds.left, bounds.bottom-bounds.top
	if width <= 0 || height <= 0 {
		return true
	}
	disabled, focused := item.state&4 != 0, item.state&16 != 0
	hot := !disabled && a.navigationHot(item)
	ink := textColor
	if disabled {
		ink = mutedColor
	}
	fillColor(item.dc, bounds, panelColor)
	// Reserve the bottom pixel for the section rule, not the glyph.
	body := bounds
	body.bottom--
	if body.bottom <= body.top {
		return true
	}
	if item.handle == section.header {
		if hot {
			fillColor(item.dc, body, uiColors["hover"])
		}
		size := min(int32(d(12)), min(width/2, body.bottom-body.top))
		inset := min(int32(d(4)), max(0, width-size))
		right := body.right - inset
		icon := rect{right - size, body.top + (body.bottom-body.top-size)/2, right, body.top + (body.bottom-body.top-size)/2 + size}
		if size >= 4 {
			// Center an open chevron; scale its stroke as well as its bounds.
			vertices := []point{{2, 4}, {6, 8}, {10, 4}}
			if section.collapsed {
				vertices = []point{{4, 2}, {8, 6}, {4, 10}}
			}
			for i, p := range vertices {
				vertices[i] = point{icon.left + p.x*size/12, icon.top + p.y*size/12}
			}
			chevronInk := mutedColor
			if hot || (focused && !disabled) {
				chevronInk = selectionColor
			}
			pen, _, _ := gdiPen.Call(0, uintptr(max(1, d(1))), chevronInk.win())
			if pen != 0 {
				old, _, _ := gdiSelect.Call(item.dc, pen)
				gdi32.NewProc("Polyline").Call(item.dc, uintptr(unsafe.Pointer(&vertices[0])), uintptr(len(vertices)))
				gdiSelect.Call(item.dc, old)
				gdiDelete.Call(pen)
			}
		}
		caption := body
		caption.left += int32(d(2))
		caption.right = icon.left - int32(d(4))
		if caption.right > caption.left {
			drawText(item.dc, a.uiText(section.title), caption, a.labelFont, ink, 0x8000)
		}
		if focused && !disabled && width > int32(2*d(5)) {
			a.drawFocus(item.dc, bounds)
		}
	} else {
		size := min(int32(d(18)), min(width, body.bottom-body.top))
		if size >= 4 {
			x, y := (body.left+body.right-size)/2, (body.top+body.bottom-size)/2
			circle := rect{x, y, x + size, y + size}
			fill, edge := panelColor, mutedColor
			if !disabled && a.propertyHelp.anchor == section.help {
				fill, edge = uiColors["selected"], selectionColor
			}
			if hot {
				fill, edge = uiColors["hover"], selectionColor
			}
			if focused && !disabled {
				edge = uiColors["focus"]
			}
			rounded(item.dc, circle, int(size), fill, edge)
			drawText(item.dc, "?", circle, a.normalFont, ink, 1)
			if focused && !disabled && width > int32(2*d(5)) {
				a.drawFocus(item.dc, bounds)
			}
		}
	}
	fillColor(item.dc, rect{bounds.left, bounds.bottom - 1, bounds.right, bounds.bottom}, divider)
	return true
}

func (a *app) uiLabel(key uiMessage, x, y, width int, strong bool) uintptr {
	handle := a.label("", x, y, width, strong)
	a.bindUILabel(handle, key)
	return handle
}

func (a *app) uiButton(key uiMessage, id, x, y, width int, style uintptr) uintptr {
	handle := a.button("", id, x, y, width, style)
	a.bindUILabel(handle, key)
	return handle
}

func (a *app) uiTextIconButton(key uiMessage, id, x, y, width int) uintptr {
	handle := a.uiButton(key, id, x, y, width, 0)
	a.bindUIHelp(handle, key)
	return handle
}

func (a *app) bindUICue(handle uintptr, key uiMessage) {
	if a.uiCues == nil {
		a.uiCues = make(map[uintptr]uiMessage)
	}
	a.uiCues[handle] = key
	a.setUICue(handle, key)
}

func (a *app) setUICue(handle uintptr, key uiMessage) {
	sendMessage.Call(handle, 0x1501, 1, uintptr(unsafe.Pointer(wideString(a.uiText(key))))) // EM_SETCUEBANNER
}

func (a *app) bindUIHelp(handle uintptr, key uiMessage) {
	if a.uiHelpKeys == nil {
		a.uiHelpKeys = make(map[uintptr]uiMessage)
	}
	a.uiHelpKeys[handle] = key
	a.setTooltip(handle, a.uiText(key))
}

func (a *app) localizeProperties() {
	for index := range a.propertySections {
		a.localizePropertySection(&a.propertySections[index])
	}
	for _, choice := range a.choices {
		if len(choice.messages) != 0 || choice.placeholder != "" {
			a.uiLocale.applyChoiceMessages(choice.names, choice.messages)
			setText(choice.handle, a.choiceLabel(choice))
			invalidate(choice.handle)
		}
	}
	for handle, key := range a.uiCues {
		a.setUICue(handle, key)
	}
	for handle, key := range a.uiHelpKeys {
		a.setTooltip(handle, a.uiText(key))
	}
	for handle, message := range a.uiMessages {
		writeControlText(handle, multiline(a.uiLocale.formatMessage(message)))
	}
	a.refreshPropertyIconHelp()
}

func (a *app) visiblePropertyItems(tab int) []panelItem {
	items := a.panelItems[tab]
	visible := make([]panelItem, 0, len(items))
	for index, item := range items {
		item, shown := a.panelItemLayout(tab, index, item)
		if !shown {
			continue
		}
		fixedProofReadout := tab == idProofTab && a.view != nil && item.handle == a.view.proofCursorField
		if a.readOnlyFields[item.handle] && !fixedProofReadout {
			// Reports remain outside folding.
			value := getText(item.handle)
			if value == "" {
				continue
			}
			// Compact standalone full-width reports only; keep embedded hints
			// and the special File panel at their authored dimensions.
			if tab != idFileDetails && item.x == 16 && item.width == 298 {
				item.height = a.propertyReadoutHeight(item, value)
			}
		} else if item.section > 0 && a.propertySections[item.section-1].collapsed {
			continue
		}
		visible = append(visible, item)
	}
	if tab != idFileDetails {
		headers := make(map[uintptr]bool,2*len(a.propertySections))
		for _, section := range a.propertySections {
			headers[section.header], headers[section.help] = true,true
		}
		compactPropertyRowsWithHeaders(visible,headers)
	}
	return visible
}

// propertyReadoutHeight uses the same font and conservative gutter allowance
// as contextual help. Never exceed the authored height: longer reports retain
// their native read-only edit, selection and internal scrollbar.
func (a *app) propertyReadoutHeight(item panelItem, value string) int {
	pane := a.scrollPanes[item.handle]
	if pane == nil || pane.list || a.dpi <= 0 {
		return item.height
	}
	width := a.scaleSettingsItem(item).width - a.scale(14) - 2*a.scale(5)
	if width < a.scale(60) {
		return item.height
	}
	dc, _, _ := user32.NewProc("GetDC").Call(item.handle)
	if dc == 0 {
		return item.height
	}
	old, _, _ := gdiSelect.Call(dc, a.normalFont)
	bounds := rect{right: int32(width)}
	measured, _, _ := winDrawText.Call(dc, uintptr(unsafe.Pointer(wideString(value))), ^uintptr(0),
		uintptr(unsafe.Pointer(&bounds)), 0x0450) // DT_CALCRECT | DT_WORDBREAK | DT_NOPREFIX
	gdiSelect.Call(dc, old)
	user32.NewProc("ReleaseDC").Call(item.handle, dc)
	if measured == 0 {
		return item.height
	}
	// A spare line protects against differences between DrawText and the edit
	// control's word wrapping and leaves room for visible keyboard selection.
	pixels := int(bounds.bottom) + max(1, a.textLineHeight(item.handle)) + a.scale(4)
	return compactReadoutHeight(item.height, pixels, a.dpi)
}
