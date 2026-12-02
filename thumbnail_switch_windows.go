package main

// Nestable, UI-thread-only transaction. No render jobs are launched and
// no parked caches are evicted until all reader roles and scroll positions
// have reached their final state. Existing generation checks are unchanged.
func (a *app) beginThumbnailSwitch() func() {
	a.thumbnailSwitchDepth++
	return func() {
		a.thumbnailSwitchDepth--
		if a.thumbnailSwitchDepth!=0 { return }
		if a.secondaryThumbnailListPending {
			a.comparison.view.updatePageListForSwitch(0)
		}
		a.view.updateCacheLimit()
		if a.comparisonVisible() { a.comparison.view.updateCacheLimit() }
		a.view.schedule()
		if a.comparisonVisible() { a.comparison.view.schedule() }
	}
}

func (v *documentView) restoreThumbnailTop(saved int) {
	pane:=v.app.scrollPanes[v.pageList]
	count,visible,current:=pane.lines()
	top:=thumbnailRestoredTop(saved,count,visible)
	if top!=current && count>0 { pane.scrollTo(top) }
	pane.syncScrollbar()
}

func (v *documentView) updatePageListForSwitch(savedTop int) {
	if v.secondary { v.app.secondaryThumbnailListPending=false }
	handle:=v.pageList
	// WM_SETREDRAW(TRUE) can set WS_VISIBLE on an originally hidden HWND.
	// Only suspend redraw when this control itself has the visible style.
	style,_,_:=user32.NewProc("GetWindowLongW").Call(handle,uintptr(^uint32(15))) // GWL_STYLE (-16)
	redraw:=style&wsVisible!=0
	if redraw { sendMessage.Call(handle,0x000b,0,0) }
	count,_,_:=sendMessage.Call(handle,0x018b,0,0) // LB_GETCOUNT
	target:=len(v.order)
	if thumbnailCountNeedsUpdate(int(int32(count)),target) {
		result,_,_:=sendMessage.Call(handle,0x01a7,uintptr(target),0) // LB_SETCOUNT
		if int32(result)<0 {
			// Rare allocation failure: retain the original native recovery
			// path, still within this single redraw interval.
			sendMessage.Call(handle,0x0184,0,0)
			sendMessage.Call(handle,0x01a7,uintptr(target),0)
		}
	}
	v.resetPageListSelection()
	v.app.scrollPanes[handle].reflow()
	v.restoreThumbnailTop(savedTop)
	if redraw { sendMessage.Call(handle,0x000b,1,0) }
	invalidate(handle)
	if !v.secondary && v.bookmarkPanel.list!=0 { invalidate(v.bookmarkPanel.list) }
}
