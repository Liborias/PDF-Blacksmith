package main

import (
	"runtime"
	"testing"
	"unsafe"
)

func TestSplitSelectionModes(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dir := t.TempDir()
	t.Setenv("LocalAppData", dir)
	a := &app{
		dpi: 96, uiLocale: uiCzech, export: defaults,
		panelItems: make(map[int][]panelItem), panelLabels: make(map[uintptr]bool),
		panelButtons: make(map[uintptr]bool), primaryButtons: make(map[uintptr]bool),
		options: make(map[uintptr]bool), checkedOptions: make(map[uintptr]bool),
		choices: make(map[uintptr]*choiceControl), choiceCommands: make(map[int]*choiceControl),
		readOnlyFields: make(map[uintptr]bool), scrollPanes: make(map[uintptr]*scrollPane),
		scrollbars: make(map[uintptr]*panelScrollbar),
	}
	previous := window
	window = a
	defer func() { window = previous }()
	a.instance, _, _ = kernel32.NewProc("GetModuleHandleW").Call(0)
	h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("STATIC"))), 0, 0x80000000,
		0, 0, 350, 600, 0, 0, a.instance, 0)
	if h == 0 {
		t.Fatal(err)
	}
	a.window, a.sidebar = h, h
	if a.registerScrollTrack(0) {
		defer user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(wideString(trackClassName))), a.instance)
	}
	defer destroyWindow.Call(h)

	a.view = newDocumentView(a)
	a.beginPanel(idSplitTab)
	a.buildSplitPanel()
	setText(a.splitNames, "Alpha;Beta")
	setText(a.splitSeparator, ";")
	chooseCombo(a.splitScope, exportPageRanges)
	setText(a.splitRange, "2, 5")
	for i, combined := range []bool{false, true, false} {
		if i > 0 {
			a.setSplitMode(combined)
		}
		if a.checked(a.splitSeparate) == combined || a.checked(a.splitCombined) != combined {
			t.Fatal("split mode", i)
		}
		for _, h := range []uintptr{a.splitNamesLabel, a.splitNames, a.splitSepLabel, a.splitSeparator, a.splitImport} {
			if _, visible := a.panelItemLayout(idSplitTab, 0, panelItem{handle: h}); visible == combined {
				t.Fatal("names visibility", i, h)
			}
		}
		caption := uiSplitToFolder
		if combined {
			caption = uiSplitSaveOne
		}
		if getText(a.splitButton) != a.uiText(caption) || getText(a.splitNames) != "Alpha;Beta" || getText(a.splitSeparator) != ";" || getText(a.splitRange) != "2, 5" || comboIndex(a.splitScope) != exportPageRanges {
			t.Fatal("split controls", i)
		}
	}
}
