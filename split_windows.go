package main

import (
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

func (a *app) buildSplitPanel() {
	a.beginPropertySection(uiSplitPages, 61, uiSplitPagesHelp)
	a.splitScope = a.uiCombo(idSplitScope, 16, 86, 145, pageScopeNames)
	a.splitRange = a.edit(169, 86, 145, false)
	a.bindUICue(a.splitRange, uiRangeExample)
	a.bindUIHelp(a.splitScope, uiSplitPagesHelp)
	a.bindUIHelp(a.splitRange, uiRangeExample)
	a.uiLabel(uiSplitNames, 16, 126, 298, false)
	const multilineInput = wsTabstop | 0x0004 | 0x0040 | 0x1000 // Multiline, auto vertical scrolling, accept Enter.
	a.splitNames = a.add("EDIT", "", 0, 16, 150, 298, 100, multilineInput, 0, a.normalFont)
	margin := a.scale(6)
	sendMessage.Call(a.splitNames, 0x00d3, 3, uintptr(margin)|uintptr(margin)<<16)
	sendMessage.Call(a.splitNames, 0x00c5, 1_100_000, 0) // EM_SETLIMITTEXT
	a.propertyEdits[a.splitNames] = true
	comctl32.NewProc("SetWindowSubclass").Call(a.splitNames, propertyEditSubclass, 1, 0)
	a.addScrollPane(a.splitNames, a.textLineHeight(a.splitNames), false)
	a.bindUIHelp(a.splitNames, uiSplitNamesHelp)
	a.uiLabel(uiSplitSeparator, 16, 264, 145, false)
	a.splitSeparator = a.edit(169, 262, 145, false)
	a.bindUICue(a.splitSeparator, uiSplitSeparatorExample)
	a.bindUIHelp(a.splitSeparator, uiSplitNamesHelp)
	a.splitImport = a.uiTextIconButton(uiSplitImport, idSplitImport, 16, 304, 298)
	a.bindUIHelp(a.splitImport, uiSplitImportHelp)
	a.splitButton = a.uiTextIconButton(uiSplitToFolder, idSplitRun, 16, 347, 298)
	a.primaryButtons[a.splitButton] = true
	a.addPropertyIconHelpRow(385, uiSplitNamesHelp, []propertyIconHelpItem{
		{a.splitButton, "i-nav_split_pdf", uiIconHelpSplitRun},
	})
	a.splitReport = a.readout(16, 439, 298, 170)
}

func (a *app) importSplitNames() {
	if a.busy || !a.view.ready() {
		return
	}
	filter := a.uiText(uiSplitImportFiles) + "\x00*.txt;*.csv;*.xlsx"
	if path := a.fileDialog(filter, "", "", false); path != "" {
		a.run(request{Action: "split_name_import", Input: path})
	}
}

func (a *app) finishSplitNamesImport(result response) {
	if result.Status != "ok" || result.View == nil || result.View.SplitNamesText == "" {
		a.report(result.Message)
		return
	}
	if result.View.SplitNamesLiteral {
		setText(a.splitSeparator, "")
	}
	setText(a.splitNames, multiline(result.View.SplitNamesText))
	a.reportUI(uiSplitImportDone)
	a.revealPropertyControl(a.splitNames)
	setFocus.Call(a.splitNames)
}

func (a *app) splitDocument() {
	if a.busy || !a.view.ready() {
		return
	}
	req := a.view.request("split")
	if !a.selectPages(&req, a.splitScope, a.splitRange) {
		return
	}
	names, parsed := parseSplitNames(getText(a.splitNames), getText(a.splitSeparator))
	count := len(req.View.Pages)
	if count == 0 {
		count = len(a.view.order)
	}
	if !parsed || len(names) != 0 && len(names) != count {
		key := uiSplitNamesCount
		args := []any{len(names), count}
		if !parsed {
			key, args = uiSplitNamesEmptyEntry, nil
		}
		a.reportUI(key, args...)
		a.revealPropertyControl(a.splitNames)
		setFocus.Call(a.splitNames)
		return
	}
	req.SplitNames = names
	req.OutputDir = a.selectFolder(filepath.Dir(a.view.path))
	if req.OutputDir == "" {
		return
	}
	a.view.includeEdits(&req)
	setText(a.splitReport, "")
	a.run(req)
}

type browseInfo struct {
	owner, root, display, title uintptr
	flags                       uint32
	callback, initial           uintptr
	image                       int32
}

var folderCallback = syscall.NewCallback(func(hwnd, message, _ uintptr, initial uintptr) uintptr {
	if message == 1 { // BFFM_INITIALIZED
		sendMessage.Call(hwnd, 0x0467, 1, initial) // BFFM_SETSELECTIONW
	}
	return 0
})

func (a *app) selectFolder(initial string) string {
	com := syscall.NewLazyDLL("ole32.dll")
	result, _, _ := com.NewProc("CoInitializeEx").Call(0, 2) // COINIT_APARTMENTTHREADED
	if int32(result) < 0 {
		a.report("Výběr složky se nepodařilo otevřít.")
		return ""
	}
	defer com.NewProc("CoUninitialize").Call()
	shell := syscall.NewLazyDLL("shell32.dll")
	var display [260]uint16
	title, path := wideString("Vyberte složku pro rozdělené PDF."), wideString(initial)
	info := browseInfo{owner: a.window, display: uintptr(unsafe.Pointer(&display[0])), title: uintptr(unsafe.Pointer(title)),
		flags: 0x41, callback: folderCallback, initial: uintptr(unsafe.Pointer(path))} // BIF_NEWDIALOGSTYLE | BIF_RETURNONLYFSDIRS
	id, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(display)
	runtime.KeepAlive(title)
	runtime.KeepAlive(path)
	if id == 0 {
		return ""
	}
	defer com.NewProc("CoTaskMemFree").Call(id)
	var buffer [32768]uint16
	ok, _, _ := shell.NewProc("SHGetPathFromIDListEx").Call(id, uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)), 0)
	if ok == 0 {
		a.reportUI(uiSelectExistingFolder)
		return ""
	}
	return syscall.UTF16ToString(buffer[:])
}
