package main

type propertyIconHelpItem struct {
	handle uintptr
	symbol string // empty retains the existing dynamic icon renderer
	detail uiMessage
}

type propertyIconHelpRow struct {
	label uintptr
	fallback uiMessage
	items []propertyIconHelpItem
}

// Fixed explanatory space: hover never changes the row's layout or the
// document selection. This also allows wrapping in narrow property panels.
func (a *app) addPropertyIconHelpRow(y int, fallback uiMessage, items []propertyIconHelpItem) {
	label:=a.add("STATIC", "", 0, 16,y,298,48,0,0,a.normalFont)
	a.iconHelpRows=append(a.iconHelpRows,propertyIconHelpRow{label,fallback,items})
	a.refreshPropertyIconHelp()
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
