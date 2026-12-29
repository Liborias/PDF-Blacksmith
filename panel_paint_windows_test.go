package main

import (
	"runtime"
	"testing"
	"unsafe"
)

// Run in a separate process: create registers the native window classes.
func TestWin32PanelPaint(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)
	t.Setenv("APPDATA", dir)
	instance, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	old := window
	defer func(){window = old}()
	a := newWorkspaceApp(instance, 96, 96)
	window = a
	if !a.create() { t.Fatal("cannot create Win32 workspace") }
	defer destroyWindow.Call(a.window)
	a.leaveHome()
	moveWindow.Call(a.window, 0, 0, 1260, 860, 1)
	showWindow.Call(a.window, 4) // SW_SHOWNOACTIVATE
	a.rightDock.revealPrimary()

	dc, _, _ := user32.NewProc("GetDC").Call(a.window)
	if dc == 0 { t.Fatal("missing device context") }
	defer user32.NewProc("ReleaseDC").Call(a.window,dc)
	check := func(parent, child uintptr, message uint32, want paletteColor) {
		t.Helper()
		if child == 0 { t.Fatal("missing control") }
		gdiBkColor.Call(dc, 0x00ff00ff)
		brush, _, _ := sendMessage.Call(parent, uintptr(message), dc, child)
		bk, _, _ := gdi32.NewProc("GetBkColor").Call(dc)
		var data struct {
			style, color uint32
			hatch uintptr
		}
		n, _, _ := gdi32.NewProc("GetObjectW").Call(brush, unsafe.Sizeof(data), uintptr(unsafe.Pointer(&data)))
		if n == 0 || data.style != 0 || uintptr(data.color) != want.win() || bk != want.win() {
			t.Fatalf("%v: message %#x control %d, brush %#x background %#x want %#x", a.uiTheme, message, child, data.color, bk, want.win())
		}
	}
	visible := func(hwnd uintptr) bool {
		ok, _, _ := user32.NewProc("IsWindowVisible").Call(hwnd)
		return ok != 0
	}
	for _, theme := range []uiTheme{{"wine","light"},{"wine","dark"},{"gray","light"},{"gray","dark"}} {
		a.setUITheme(theme)
		a.activate(idFileTab)
		a.activate(idBrowseTab)
		user32.NewProc("UpdateWindow").Call(a.window)
		check(a.window,a.headerControl(idHeaderHelp),wmCtlColorButton,titleColor)
		check(a.window,a.toolButtons[idBrowseTab],wmCtlColorButton,panelColor)
		check(a.window,a.sidebarTitle,wmCtlColorText,panelColor)
		check(a.sidebar,a.password,wmCtlColorEdit,inputColor)
		var anchor uintptr
		for i := range a.propertySections {
			section := &a.propertySections[i]
			if section.title != uiDocumentPassword || !visible(section.help) { continue }
			anchor = section.help
			check(a.sidebar,anchor,wmCtlColorButton,panelColor)
			check(a.sidebar,section.header,wmCtlColorButton,panelColor)
			a.propertySectionCommand(idPropertyFirst+2*i+1)
			break
		}
		if anchor == 0 || a.propertyHelp.anchor != anchor || !visible(a.propertyHelp.text) {
			t.Fatalf("%v: help did not open on the view panel", theme)
		}
		check(a.propertyHelp.handle,a.propertyHelp.text,wmCtlColorText,panelColor)
		a.hidePropertyHelp(true)
		if a.propertyHelp.anchor != 0 || visible(a.propertyHelp.handle) { t.Fatal("help remained visible") }
		a.togglePropertyHelp(a.headerControl(idHeaderHelp),nil)
		if !visible(a.propertyHelp.text) { t.Fatal("header help did not open") }
		a.hidePropertyHelp(false)
		t.Logf("%s/%s: File, View, section and header help passed",theme.Palette,theme.Mode)
	}
}
