package main

import "strings"

type propertyIconHelpItem struct {
	handle uintptr
	symbol string // empty retains the existing dynamic icon renderer
	detail uiMessage
}

type propertyIconHelpRow struct {
	label uintptr
	fallback uiMessage
	items []propertyIconHelpItem
	multipleActive bool
}

// Fixed explanatory space: hover never changes the row's layout or the
// document selection. This also allows wrapping in narrow property panels.
func (a *app) addPropertyIconHelpRow(y int, fallback uiMessage, items []propertyIconHelpItem) {
	label:=a.add("STATIC", "", 0, 16,y,298,48,0,0,a.normalFont)
	a.iconHelpRows=append(a.iconHelpRows,propertyIconHelpRow{label:label,fallback:fallback,items:items})
	a.refreshPropertyIconHelp()
}

// Auxiliary panels have their own parent and layout, but use the very
// same hover/focus explanation registry as the main properties panel.
func (a *app) addAuxiliaryIconHelpRow(fallback uiMessage, items []propertyIconHelpItem) uintptr {
	label:=a.add("STATIC","",0,0,0,1,1,0,0,a.normalFont)
	a.panelLabels[label]=true
	for _,item:=range items { watchNavigationHover(item.handle) }
	a.iconHelpRows=append(a.iconHelpRows,propertyIconHelpRow{label:label,fallback:fallback,items:items})
	a.refreshPropertyIconHelp()
	return label
}

func (a *app) propertyIconSymbol(handle uintptr) string {
	for _,row:=range a.iconHelpRows {
		for _,item:=range row.items { if item.handle==handle { return item.symbol } }
	}
	return ""
}

func (a *app) hasPropertyIconHelp(handle uintptr) bool {
	for _,row:=range a.iconHelpRows {
		for _,item:=range row.items { if item.handle==handle && handle!=0 { return true } }
	}
	return false
}

func (a *app) refreshPropertyIconHelp() {
	for _,row:=range a.iconHelpRows {
		states:=make([]propertyIconHelpState,len(row.items))
		for i,item:=range row.items {
			visible,_,_:=user32.NewProc("IsWindowVisible").Call(item.handle)
			if visible == 0 { continue }
			enabled,_,_:=user32.NewProc("IsWindowEnabled").Call(item.handle)
			states[i]=propertyIconHelpState{a.hoveredNavigation==item.handle,a.checked(item.handle),a.focusedHelpTarget==item.handle,enabled!=0}
		}
		key:=row.fallback
		if i:=propertyIconHelpChoice(states);i>=0 { key=row.items[i].detail }
		caption:=a.uiText(key)
		// Bold, italic and underline are independent toggles. When the
		// pointer leaves, describe every checked style, not just the first.
		if row.multipleActive {
			var active []string
			hover := false
			for i,s := range states {
				hover = hover || s.hovered && s.enabled
				if s.active && s.enabled { active=append(active,a.uiText(row.items[i].detail)) }
			}
			if !hover && len(active)>0 { caption=strings.Join(active," ") }
		}
		if getText(row.label)!=caption { setText(row.label,caption) }
	}
}

// Update the presentation of a two-state icon using its existing handle.
func (a *app) updatePropertyIconHelpItem(handle uintptr, symbol string, detail uiMessage) {
	for i := range a.iconHelpRows {
		for j := range a.iconHelpRows[i].items {
			item := &a.iconHelpRows[i].items[j]
			if item.handle == handle {
				if item.symbol != symbol || item.detail != detail {
					item.symbol, item.detail = symbol, detail
					invalidate(handle)
				}
				return
			}
		}
	}
}

// Keep the accessible button name, localization key and short tooltip in
// sync when a two-state icon changes its next action.
func (a *app) syncPropertyIconCaption(handle uintptr, key uiMessage) {
	if a.uiLabels[handle] != key || getText(handle) != a.uiText(key) {
		a.bindUILabel(handle,key)
	}
	a.bindUIHelp(handle,key)
}

// Allows a conditional icon's explanation to follow the same visibility
// rule as its input and action, without leaving an empty help band.
func (a *app) propertyIconHelpLabel(handle uintptr) uintptr {
	if handle == 0 { return 0 }
	for _, row := range a.iconHelpRows {
		for _, item := range row.items {
			if item.handle == handle { return row.label }
		}
	}
	return 0
}
