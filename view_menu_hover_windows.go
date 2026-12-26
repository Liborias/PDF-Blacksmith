package main

import "unsafe"

// A separate child window makes hover non-modal and mouse-only.
// Keyboard/click activation of the header retains TrackPopupMenuEx.
type viewMenuHover struct {
	handle, anchor uintptr
	menuID int
	open bool
	outsideTicks int
	hot, pressed int
	entries []headerMenuItem
	icons []string
	separators, disabled []bool
	offsets []int
	tab *documentTab
	view *documentView
}

func (a *app) buildViewHover(className *uint16) {
	m := &a.viewHover
	m.handle, _, _ = createWindow.Call(0x10000, uintptr(unsafe.Pointer(className)), 0,
		wsChild|0x06000000, 0, 0, 1, 1, a.window, 0, a.instance, 0)
}

func (a *app) previewHeaderMenu(id int, anchor uintptr) {
	m := &a.viewHover
	if m.handle==0 || anchor==0 || m.open || a.full || a.busy || a.fileDialogActive || a.popup!=nil || a.fileMenu.open || a.view==nil {
		return
	}
	entries, icons := a.headerMenuEntries(id)
	if len(entries)==0 { return }
	separators, disabled := make([]bool,len(entries)), make([]bool,len(entries))
	for i, entry := range entries {
		separators[i], disabled[i] = entry.separator, entry.disabled
	}
	var anchorBounds rect
	if ok,_,_:=user32.NewProc("GetWindowRect").Call(anchor,uintptr(unsafe.Pointer(&anchorBounds))); ok==0 { return }
	pos := point{anchorBounds.left,anchorBounds.bottom}
	if ok,_,_:=user32.NewProc("ScreenToClient").Call(a.window,uintptr(unsafe.Pointer(&pos))); ok==0 { return }
	d:=a.scale
	padding:=max(1,d(4))
	offsets, ok:=headerHoverRows(separators,a.height-int(pos.y),d(31),d(9),d(24),d(7),padding)
	width:=d(a.headerMenuWidth(id,entries))
	if !ok || !headerPreviewFits(width,offsets[len(offsets)-1]+padding,a.width,a.height-int(pos.y)) { return }
	height:=offsets[len(offsets)-1]+padding
	left:=max(0,min(int(pos.x),a.width-width))
	m.anchor,m.open,m.outsideTicks=anchor,true,0
	m.menuID=id
	m.hot,m.pressed=-1,-1
	m.entries,m.icons,m.separators,m.disabled,m.offsets=entries,icons,separators,disabled,offsets
	m.tab,m.view=a.activeTab,a.view
	if ok,_,_:=user32.NewProc("SetWindowPos").Call(m.handle,0,uintptr(left),uintptr(pos.y),uintptr(width),uintptr(height),0x0050); ok==0 {
		a.hideViewHover()
		return
	}
	if timer,_,_:=user32.NewProc("SetTimer").Call(a.window,fileMenuHoverTimer,100,0); timer==0 {
		a.hideViewHover()
		return
	}
	invalidate(anchor)
	invalidate(m.handle)
}

func (a *app) hideViewHover() {
	m:=&a.viewHover
	if !m.open { return }
	handle,anchor:=m.handle,m.anchor
	*m=viewMenuHover{handle:handle,hot:-1,pressed:-1}
	user32.NewProc("KillTimer").Call(a.window,fileMenuHoverTimer)
	a.hideFileMenuSurface(handle)
	invalidate(anchor)
}

func (a *app) paintViewHover(dc uintptr,bounds rect) {
	m:=&a.viewHover
	fillColor(dc,bounds,uiColors["popoverBg"])
	if !m.open { return }
	for i,entry:=range m.entries {
		row:=rect{bounds.left+1,int32(m.offsets[i]),bounds.right-1,int32(m.offsets[i+1])}
		icon:=""
		if i<len(m.icons) { icon=m.icons[i] }
		a.paintPopupEntry(dc,row,entry.popupItem,i==m.hot,icon)
	}
	fillColor(dc,rect{bounds.left,bounds.top,bounds.right,bounds.top+1},divider)
	fillColor(dc,rect{bounds.left,bounds.bottom-1,bounds.right,bounds.bottom},divider)
	fillColor(dc,rect{bounds.left,bounds.top,bounds.left+1,bounds.bottom},divider)
	fillColor(dc,rect{bounds.right-1,bounds.top,bounds.right,bounds.bottom},divider)
}

func (a *app) viewHoverRow(x,y int) int {
	m:=&a.viewHover
	var bounds rect
	getClientRect.Call(m.handle,uintptr(unsafe.Pointer(&bounds)))
	if x<int(bounds.left) || x>=int(bounds.right) { return -1 }
	return headerHoverHit(m.offsets,m.separators,m.disabled,y)
}

func (a *app) viewHoverHot(index int) {
	if a.viewHover.hot!=index {
		a.viewHover.hot=index
		invalidate(a.viewHover.handle)
	}
}

func (a *app) tickViewHover() {
	m:=&a.viewHover
	if !m.open { return }
	if a.full || a.busy || m.tab!=a.activeTab || m.view!=a.view || !a.headerVisible(m.menuID) {
		a.hideViewHover()
		return
	}
	var p point
	var anchor,popup rect
	if ok,_,_:=user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p))); ok==0 { a.hideViewHover(); return }
	getRect:=user32.NewProc("GetWindowRect")
	if ok,_,_:=getRect.Call(m.anchor,uintptr(unsafe.Pointer(&anchor))); ok==0 { a.hideViewHover(); return }
	if ok,_,_:=getRect.Call(m.handle,uintptr(unsafe.Pointer(&popup))); ok==0 { a.hideViewHover(); return }
	insidePopup:=contains(popup,p.x,p.y)
	m.outsideTicks=fileMenuOutsideTicks(m.outsideTicks,contains(anchor,p.x,p.y)||insidePopup)
	if !insidePopup {
		m.pressed=-1
		a.viewHoverHot(-1)
	}
	if m.outsideTicks>=2 { a.hideViewHover() }
}

// Re-resolve the command on click. A background change in document readiness,
// mode, toolbar visibility or language must not run a stale row.
func (a *app) chooseViewHover(index int) {
	m:=&a.viewHover
	if !m.open || a.full || a.busy || m.tab!=a.activeTab || m.view!=a.view || index<0 || index>=len(m.entries) {
		a.hideViewHover()
		return
	}
	old:=m.entries[index].popupItem
 if old.magnetMenu{
  var bounds rect
  a.commandBar.magnetRow=rect{}
  if ok,_,_:=user32.NewProc("GetWindowRect").Call(m.handle,uintptr(unsafe.Pointer(&bounds)));ok!=0{
   a.commandBar.magnetRow=rect{bounds.left,bounds.top+int32(m.offsets[index]),bounds.right,bounds.top+int32(m.offsets[index+1])}
  }
 }
	entries,icons:=a.headerMenuEntries(m.menuID)
	same:=len(entries)==len(m.entries) && len(icons)==len(m.icons)
	if same {
		for i,entry:=range entries {
			if entry.popupItem!=m.entries[i].popupItem || icons[i]!=m.icons[i] { same=false; break }
		}
	}
	a.hideViewHover()
	if same && !old.disabled && !old.separator && entries[index].run!=nil {
		entries[index].run()
	}
}

func (a *app) headerHoverInput(msg *winMessage) bool {
	m:=&a.viewHover
	// Switch between previews, but do not steal focus from an explicitly
	// opened File menu or from an existing captured mouse gesture.
	if msg.message==0x0200 && msg.wParam&0x73==0 && a.hoveredNavigation!=msg.window &&
		!a.full && !a.busy && !a.fileDialogActive && a.popup==nil && a.propertyHelp.anchor==0 && (!a.fileMenu.open || a.fileMenu.hoverOnly) {
		capture,_,_:=user32.NewProc("GetCapture").Call()
		if capture==0 {
			switch msg.window {
			case a.headerControl(idHeaderFile):
				if msg.window!=0 {
					a.hideViewHover()
					a.previewFileMenu(msg.window)
				}
			default:
				for _, id := range []int{idHeaderView,idHeaderTools,idHeaderEdit,idHeaderHelp} {
					if msg.window==0 || msg.window!=a.headerControl(id) { continue }
					if m.open && m.anchor==msg.window { break }
					a.hideViewHover()
					a.hideFileMenu(false)
					a.previewHeaderMenu(id,msg.window)
					break
				}
			}
		}
	}
	// Wheel messages can target the focused editor instead of the popup.
	// Test the screen position before the main reader can scroll or zoom.
	if msg.message==0x020a || msg.message==0x020e {
		popup:=uintptr(0)
		if m.open { popup=m.handle } else if a.fileMenu.open { popup=a.fileMenu.handle }
		if popup!=0 {
			var bounds rect
			if ok,_,_:=user32.NewProc("GetWindowRect").Call(popup,uintptr(unsafe.Pointer(&bounds))); ok!=0 && contains(bounds,int32(int16(msg.lParam)),int32(int16(msg.lParam>>16))) {
				m.pressed=-1
				return true
			}
		}
	}
	if !m.open { return false }
	// Keep every key, including Escape and global shortcuts, at its original
	// target. The preview has no focusable child controls.
	if headerPreviewKey(msg.message) {
		a.hideViewHover()
		return false
	}
	if msg.window==m.handle {
		x,y:=int(int16(msg.lParam)),int(int16(msg.lParam>>16))
		switch msg.message {
		case 0x0200: // WM_MOUSEMOVE
			index:=a.viewHoverRow(x,y)
			if index!=m.pressed { m.pressed=-1 }
			a.viewHoverHot(index)
			return true
		case 0x0201: // WM_LBUTTONDOWN
			m.pressed=a.viewHoverRow(x,y)
			return true
		case 0x0202: // WM_LBUTTONUP
			index:=a.viewHoverRow(x,y)
			pressed:=m.pressed
			m.pressed=-1
			if headerHoverClick(pressed,index) { a.chooseViewHover(index) }
			return true
		case 0x0203,0x0204,0x0205,0x0206,0x0207,0x0208,0x0209,0x020a,0x020b,0x020c,0x020d,0x020e:
			// Do not pass wheel or unrelated mouse actions through to the PDF.
			m.pressed=-1
			return true
		}
	}
	switch msg.message {
	case 0x0201,0x0204,0x0207,0x020b,0x00a1:
		a.hideViewHover()
	case 0x0202,0x0205,0x0208,0x020c:
		m.pressed=-1
	}
	return false
}
