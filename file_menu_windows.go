package main

import (
	"os"
	"unsafe"
)

const idFileMenuFirst = 410
const fileMenuHoverTimer = 0x4f21

type fileMenu struct {
	handle  uintptr
	anchor  uintptr
	buttons []uintptr
	open    bool
	hoverOnly bool
	outsideTicks int
}

type fileOption struct {
	id    int
	label uiMessage
	shortcut string
	symbol string
}

var fileOptions = []fileOption{
	{idOpen, uiOpenFile, "Ctrl+O", "i-open_document"},
	{idRecentFiles, uiRecent, "", "i-history"},
	{idShowOutput, uiOpenOutput, "", "i-open_document"},
	{idSaveDocument, uiSave, "Ctrl+S", "i-save"},
	{idSaveDocumentAs, uiSaveAs, "Ctrl+Shift+S", "i-save_copy"},
	{idExportTab, uiExport, "", "i-export"},
	{idFileSign, uiSignedCopy, "", "i-nav_signature"},
	{idPrintDocument, uiPrint, "Ctrl+P", "i-print"},
}

func (a *app) fileOptionEnabled(option int) bool {
	if a.readOnly && !readerAllows(option) { return false }
	if a.busy {
		return false
	}
	switch option {
	case idOpen, idRecentFiles:
		return true
	case idShowOutput:
		return a.lastOutput != ""
	case idSaveDocument:
		return a.view.ready() && (a.view.changed() || a.inlineDirty())
	default:
		return a.view.ready()
	}
}

func (a *app) activeFileOption() int {
	if a.mode == idSignTab {
		return idFileSign
	}
	return a.mode
}

func (a *app) buildFileMenu(className *uint16) bool {
	m := &a.fileMenu
	m.handle, _, _ = createWindow.Call(0x10000, uintptr(unsafe.Pointer(className)), 0,
		wsChild|0x06000000, 0, 0, 1, 1, a.window, 0, a.instance, 0)
	if m.handle == 0 {
		return false
	}
	a.controlParent = m.handle
	for index, option := range fileOptions {
		handle := a.button("", idFileMenuFirst+index, 0, 0, 1, 0)
		a.bindUILabel(handle, option.label)
		watchNavigationHover(handle)
		m.buttons = append(m.buttons, handle)
	}
	a.controlParent = 0
	return true
}

func (a *app) showFileMenu() {
	a.showFileMenuAt(a.toolButtons[idFileTab])
}

func (a *app) showFileMenuAt(anchor uintptr) {
	a.hideViewHover()
	if a.fileDialogActive || anchor == 0 || a.saveInlineBefore(func() { a.showFileMenuAt(anchor) }) {
		return
	}
	m := &a.fileMenu
	if m.open {
		same, preview := anchor == m.anchor, m.hoverOnly
		a.hideFileMenu(same && !preview)
		if same && !preview {
			return
		}
	}
	source:=toolInternal
	if anchor==a.toolButtons[idFileTab] { source=toolExplicit }
	a.activateFrom(idFileTab,source)
	a.openFileMenuAt(anchor,false)
}

// Hover only reveals commands. It must not activate another tool, commit
// an inline edit, change focus, or cancel the pending opening of a PDF.
func (a *app) previewFileMenu(anchor uintptr) {
	if anchor==0 || a.busy || a.full || a.fileDialogActive || a.fileMenu.open {
		return
	}
	a.openFileMenuAt(anchor,true)
}

func (a *app) openFileMenuAt(anchor uintptr, hover bool) {
	m:=&a.fileMenu
	if m.handle==0 || a.busy || a.full || a.fileDialogActive || (a.toolsWidth==0 && anchor==a.toolButtons[idFileTab]) {
		return
	}
	d := a.scale
	rowHeight := 31
	height := d(24+len(m.buttons)*rowHeight+8)
	width := max(a.toolsWidth,d(168))
	for index, option := range fileOptions {
		reserve:=d(42)
		if option.shortcut!="" { reserve+=d(112) }
		width = max(width, a.captionWidth(a.uiText(option.label), a.normalFont)+reserve)
		setEnabled(m.buttons[index], a.fileOptionEnabled(option.id))
	}
	width=max(width,a.captionWidth(a.uiText(uiFileCommands),a.normalFont)+d(20))
	var anchorBounds rect
	if ok,_,_:=user32.NewProc("GetWindowRect").Call(anchor, uintptr(unsafe.Pointer(&anchorBounds))); ok==0 { return }
	pos := point{anchorBounds.left, anchorBounds.bottom}
	if ok,_,_:=user32.NewProc("ScreenToClient").Call(a.window, uintptr(unsafe.Pointer(&pos))); ok==0 { return }
	if hover && !headerPreviewFits(width,height,a.width,a.height-int(pos.y)) {
		rowHeight=24
		height=d(24+len(m.buttons)*rowHeight+8)
		if !headerPreviewFits(width,height,a.width,a.height-int(pos.y)) { return }
	}
	width = min(width, a.width)
	for index, button := range m.buttons {
		place(button, 1, d(24+index*rowHeight)+1, width-2, d((index+1)*rowHeight)-d(index*rowHeight))
	}
	radius := max(2, d(9))
	region, _, _ := gdi32.NewProc("CreateRoundRectRgn").Call(0, uintptr(-radius), uintptr(width+1), uintptr(height+1), uintptr(radius), uintptr(radius))
	if region != 0 {
		if ok, _, _ := user32.NewProc("SetWindowRgn").Call(m.handle, region, 0); ok == 0 {
			gdiDelete.Call(region)
		}
	}
	left := 0
	if anchor != a.toolButtons[idFileTab] {
		left = max(0, min(int(pos.x), a.width-width))
	}
	m.open, m.anchor, m.hoverOnly, m.outsideTicks = true, anchor, hover, 0
	if ok,_,_:=user32.NewProc("SetWindowPos").Call(m.handle, 0, uintptr(left), uintptr(pos.y), uintptr(width), uintptr(height), 0x0050); ok==0 {
		a.hideFileMenu(false)
		return
	} // SWP_SHOWWINDOW | SWP_NOACTIVATE
	invalidate(anchor)
	if hover {
		if timer,_,_:=user32.NewProc("SetTimer").Call(a.window,fileMenuHoverTimer,100,0); timer==0 {
			a.hideFileMenu(false)
			return
		}
	} else {
		a.focusFileMenu(-1, 1)
	}
	user32.NewProc("RedrawWindow").Call(m.handle, 0, 0, menuRedrawFlags) // paint palette, no erase
}

func (a *app) hideFileMenu(restoreFocus bool) {
	m := &a.fileMenu
	if !m.open {
		return
	}
	m.open, m.hoverOnly, m.outsideTicks = false,false,0
	user32.NewProc("KillTimer").Call(a.window,fileMenuHoverTimer)
	a.hideFileMenuSurface(m.handle)
	invalidate(m.anchor)
	if restoreFocus {
		setFocus.Call(m.anchor)
	}
	m.anchor = 0
}

func (a *app) focusFileMenu(from, step int) {
	buttons := a.fileMenu.buttons
	for i := 1; i <= len(buttons); i++ {
		index := (from + i*step + len(buttons)) % len(buttons)
		if a.fileOptionEnabled(fileOptions[index].id) {
			setFocus.Call(buttons[index])
			return
		}
	}
}

func (a *app) fileMenuInput(msg *winMessage) bool {
	m := &a.fileMenu
	if !m.open {
		return false
	}
	// A mouse preview does not take keyboard focus. Let the original
	// target receive keys normally (including global shortcuts).
	if m.hoverOnly && headerPreviewKey(msg.message) {
		a.hideFileMenu(false)
		return false
	}
	switch msg.message {
	case 0x0201, 0x0204, 0x0207, 0x00a1: // Mouse down, including the title bar.
		parent, _, _ := user32.NewProc("GetParent").Call(msg.window)
		if msg.window != m.handle && parent != m.handle && msg.window != m.anchor {
			a.hideFileMenu(false)
		}
	case 0x0100: // WM_KEYDOWN
		switch msg.wParam {
		case 0x1b:
			a.hideFileMenu(true)
			return true
		case 9:
			anchor := m.anchor
			a.hideFileMenu(true)
			msg.window = anchor
		case 0x0d, 0x26, 0x28: // Enter, up and down.
			for index, button := range m.buttons {
				if msg.window == button {
					if msg.wParam == 0x0d {
						a.command(idFileMenuFirst+index, 0)
						return true
					}
					step := 1
					if msg.wParam == 0x26 {
						step = -1
					}
					a.focusFileMenu(index, step)
					return true
				}
			}
		}
	}
	return false
}

func (a *app) drawFileMenuButton(item *buttonDraw) bool {
	index := int(item.controlID) - idFileMenuFirst
	if item.controlType != 4 || index < 0 || index >= len(a.fileMenu.buttons) || item.handle != a.fileMenu.buttons[index] {
		return false
	}
	option := fileOptions[index]
	selected := a.tool==idFileTab && (option.id == a.activeFileOption() || (option.id == idRecentFiles && a.mode == idFileDetails))
	d:=a.scale
	bounds:=item.bounds
	style:=a.paintNavigation(item.dc,bounds,uiColors["popoverBg"],!a.fileOptionEnabled(option.id),selected,a.navigationHot(item))
	size:=d(14)
	drawUIIcon(item.dc,option.symbol,int(bounds.left)+d(10),int(bounds.top+bounds.bottom)/2-size/2,size,style.ink,style.fill)
	bounds.left+=int32(d(30))
	bounds.right-=int32(d(7))
	if option.shortcut!="" {
		drawText(item.dc,option.shortcut,bounds,a.normalFont,mutedColor,2)
		bounds.right-=int32(d(112))
	}
	drawText(item.dc,a.uiText(option.label),bounds,a.normalFont,style.ink,0x8000)
	if item.state&16 != 0 {
		a.drawFocus(item.dc, item.bounds)
	}
	return true
}

func (a *app) runFileOption(option int) {
	a.runFileOptionFrom(option,toolInternal)
}

func (a *app) runFileOptionFrom(option int,source toolActivationSource) {
	if a.tool != idFileTab || !a.fileOptionEnabled(option) {
		return
	}
	switch option {
	case idOpen:
		a.openDialog()
	case idShowOutput:
		a.openDocument(a.lastOutput, a.lastPassword)
	case idSaveDocument:
		a.saveDocument(false)
	case idSaveDocumentAs:
		a.showSaveAs()
	case idPrintDocument:
		a.printDocument()
	case idRecentFiles:
		a.cancelPendingOpenView()
		a.mode = idFileDetails
		if a.comparisonVisible() {a.comparison.right.reveal(auxiliaryProperties)} else {a.rightDock.revealPrimary()}
		a.revealToolDocks(option,source)
		a.layout()
		if a.recent.visibleCount() > 0 {
			setFocus.Call(a.recent.list)
			a.revealFocusedControl()
		}
	case idExportTab, idFileSign:
		a.activateFrom(option,source)
	}
}

var chooseDocumentCopy = (*app).chooseOutput

func (a *app) saveDocument(saveAs bool) {
	if a.saveInlineBefore(func() { a.saveDocument(saveAs) }) {
		return
	}
	v := a.view
	if a.busy || !v.ready() {
		return
	}
	req := v.request("save_document")
	changed := v.changed()
	if v.hasPageEdits() {
		v.includeEdits(&req)
	}
	if saveAs {
		if a.mode == idSaveDocumentAs && a.saveAs.extended(a) {
			req.GuideData = v.guideSnapshot()
		}
		// Native working saves never inherit a conversion from Export.
		req.Export = nil
		suffix := "-kopie"
		if changed {
			suffix = "-upraveno"
		}
		if !chooseDocumentCopy(a, &req, suffix) {
			return
		}
	} else {
		if !changed || !v.redacted && notice(a.window, "Uložit změny a přepsat původní PDF?\n\n"+v.path, 0x134) != 6 {
			return
		}
		a.saveOriginal()
		return
	}
	a.run(req)
}

var notifyOriginalConflict = func(a *app) {
	notice(a.window, "Původní PDF se mezitím změnilo. Změny můžete uložit do nového souboru, pokud je pracovní PDF dostupné.", 0x30)
}

func (a *app) saveOriginal() bool {
 v := a.view
 if v.redacted {
    switch a.confirmRedactedSave() {
    case 11:
    case 12: a.closing=nil; a.saveDocument(true);return false
    default: return false
    }
 }
	if !unchanged(v.path, v.original) {
		notifyOriginalConflict(a)
		return false
	}
	req := v.request("save_document")
	if v.hasPageEdits() {
		v.includeEdits(&req)
	}
	req.Output, req.Overwrite, req.ReplaceSource = v.path, true, true
	req.ReplaceDocument = v.path
	req.SourceSize, req.SourceMtime = v.original.Size(), v.original.ModTime().UnixNano()
	return a.run(req)
}

func (a *app) reopenSaved(req request) bool {
	info, err := os.Stat(req.Output)
	if err != nil {
		return false
	}
	v := a.view
	page, continuous, fit, zoom := v.page, v.continuous, v.fitMode, v.zoom
 guides:=remapLayoutGuides(v.guides,len(v.sizes),v.order,len(v.order),0,len(v.order))
	history:=v.fontHistory
 a.loadDocument(req.Output, req.PDFPassword, info)
 v.fontHistory=history
 v.guides=guides
	v.page, v.reference = page, page
	v.continuous, v.fitMode, v.zoom = continuous, fit, zoom
	v.syncReadingControls()
	return true
}


// Short leave grace permits moving diagonally from the title into the popup.
func (a *app) tickFileMenuHover() {
	m:=&a.fileMenu
	if !m.open || !m.hoverOnly {
		user32.NewProc("KillTimer").Call(a.window,fileMenuHoverTimer)
		return
	}
	if a.busy || a.full { a.hideFileMenu(false); return }
	if visible,_,_:=user32.NewProc("IsWindowVisible").Call(m.anchor); visible==0 { a.hideFileMenu(false); return }
	var p point
	var anchor,popup rect
	if ok,_,_:=user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p))); ok==0 { a.hideFileMenu(false); return }
	getRect:=user32.NewProc("GetWindowRect")
	if ok,_,_:=getRect.Call(m.anchor,uintptr(unsafe.Pointer(&anchor))); ok==0 { a.hideFileMenu(false); return }
	if ok,_,_:=getRect.Call(m.handle,uintptr(unsafe.Pointer(&popup))); ok==0 { a.hideFileMenu(false); return }
	m.outsideTicks=fileMenuOutsideTicks(m.outsideTicks,contains(anchor,p.x,p.y)||contains(popup,p.x,p.y))
	if m.outsideTicks>=2 { a.hideFileMenu(false) }
}

func (a *app) chooseFileMenuOption(option int) {
	a.chooseFileMenuOptionFrom(option,toolInternal)
}

func (a *app) chooseFileMenuOptionFrom(option int,source toolActivationSource) {
	if !a.fileOptionEnabled(option) { return }
	if a.saveInlineBefore(func(){ a.chooseFileMenuOptionFrom(option,source) }) { return }
	if option != idOpen && a.home.visible { a.leaveHome() }
	if a.tool!=idFileTab { a.activate(idFileTab) }
	a.runFileOptionFrom(option,source)
}


// Repaint the exposed client area without a background erase between
// hiding the child menu and painting the underlying owner/child controls.
const menuRedrawFlags = 0x0001 | 0x0020 | 0x0080 | 0x0100 // INVALIDATE | NOERASE | ALLCHILDREN | UPDATENOW

func (a *app) hideFileMenuSurface(handle uintptr) {
	if handle==0 { return }
	var screen rect
	var dirty rect
	hasDirty:=false
	if ok,_,_:=user32.NewProc("GetWindowRect").Call(handle,uintptr(unsafe.Pointer(&screen)));ok!=0 {
		topLeft,bottomRight:=point{screen.left,screen.top},point{screen.right,screen.bottom}
		convert:=user32.NewProc("ScreenToClient")
		first,_,_:=convert.Call(a.window,uintptr(unsafe.Pointer(&topLeft)))
		last,_,_:=convert.Call(a.window,uintptr(unsafe.Pointer(&bottomRight)))
		if first!=0 && last!=0 {
			dirty=rect{max(0,topLeft.x),max(0,topLeft.y),min(int32(a.width),bottomRight.x),min(int32(a.height),bottomRight.y)}
			if dirty.right>dirty.left && dirty.bottom>dirty.top { hasDirty=true }
		}
	}
	// Hide the complete menu in one operation. NOREDRAW avoids a native
	// intermediate erase of the child button rectangles.
	if ok,_,_:=user32.NewProc("SetWindowPos").Call(handle,0,0,0,0,0,0x009f);ok==0 {
		showControl(handle,false)
	} // NOSIZE | NOMOVE | NOZORDER | NOREDRAW | NOACTIVATE | HIDEWINDOW
	// Keep the pointer as a syscall argument, not across a later call.
	if hasDirty {
		user32.NewProc("RedrawWindow").Call(a.window,uintptr(unsafe.Pointer(&dirty)),0,menuRedrawFlags)
	} else {
		user32.NewProc("RedrawWindow").Call(a.window,0,0,menuRedrawFlags)
	}
}

// All custom header menus are child surfaces. Reassert their sibling
// z-order after layout without moving, resizing or stealing keyboard focus.
func (a *app) raiseHeaderMenuSurface() {
	var handle uintptr
	if a.fileMenu.open {
		handle = a.fileMenu.handle
	} else if a.viewHover.open {
		handle = a.viewHover.handle
	}
	if handle != 0 {
		user32.NewProc("SetWindowPos").Call(handle, 0, 0, 0, 0, 0, 0x0013) // NOSIZE | NOMOVE | NOACTIVATE
	}
}
