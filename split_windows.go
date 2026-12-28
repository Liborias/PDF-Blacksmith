package main

import "path/filepath"

func (a *app) buildSplitPanel() {
	a.beginPropertySection(uiSplitPages, 61, uiSplitPagesHelp)
	a.splitScope = a.uiCombo(idSplitScope, 16, 86, 145, pageScopeNames)
	a.splitRange = a.edit(169, 86, 145, false)
	a.bindUICue(a.splitRange, uiRangeExample)
	a.bindUIHelp(a.splitScope, uiSplitPagesHelp)
	a.bindUIHelp(a.splitRange, uiRangeExample)
	a.splitSeparate = a.uiButton(uiSplitSeparate, idSplitSeparate, 16, 124, 298, bsAutoCheck)
	a.splitCombined = a.uiButton(uiSplitCombined, idSplitCombined, 16, 154, 298, bsAutoCheck)
	a.bindUIHelp(a.splitSeparate, uiIconHelpSplitRun)
	a.bindUIHelp(a.splitCombined, uiSplitCombinedHelp)
	a.setChecked(a.splitSeparate, true)
	a.splitNamesLabel = a.uiLabel(uiSplitNames, 16, 192, 298, false)
	const multilineInput = wsTabstop | 0x0004 | 0x0040 | 0x1000 // Multiline, auto vertical scrolling, accept Enter.
	a.splitNames = a.add("EDIT", "", 0, 16, 216, 298, 100, multilineInput, 0, a.normalFont)
	margin := a.scale(6)
	sendMessage.Call(a.splitNames, 0x00d3, 3, uintptr(margin)|uintptr(margin)<<16)
	sendMessage.Call(a.splitNames, 0x00c5, 1_100_000, 0) // EM_SETLIMITTEXT
	a.propertyEdits[a.splitNames] = true
	comctl32.NewProc("SetWindowSubclass").Call(a.splitNames, propertyEditSubclass, 1, 0)
	a.addScrollPane(a.splitNames, a.textLineHeight(a.splitNames), false)
	a.bindUIHelp(a.splitNames, uiSplitNamesHelp)
	a.splitSepLabel = a.uiLabel(uiSplitSeparator, 16, 330, 145, false)
	a.splitSeparator = a.edit(169, 328, 145, false)
	a.bindUICue(a.splitSeparator, uiSplitSeparatorExample)
	a.bindUIHelp(a.splitSeparator, uiSplitNamesHelp)
	a.splitImport = a.uiTextIconButton(uiSplitImport, idSplitImport, 16, 370, 298)
	a.bindUIHelp(a.splitImport, uiSplitImportHelp)
	a.splitButton = a.uiTextIconButton(uiSplitToFolder, idSplitRun, 16, 413, 298)
	a.primaryButtons[a.splitButton] = true
	a.addPropertyIconHelpRow(451, uiSplitPagesHelp, []propertyIconHelpItem{
		{a.splitButton, "i-nav_split_pdf", uiIconHelpSplitRun},
	})
	a.splitReport = a.readout(16, 505, 298, 170)
}

func (a *app) setSplitMode(combined bool) {
	a.setChecked(a.splitSeparate, !combined)
	a.setChecked(a.splitCombined, combined)
	caption, help, icon := uiSplitToFolder, uiIconHelpSplitRun, "i-nav_split_pdf"
	if combined {
		caption, help, icon = uiSplitSaveOne, uiSplitCombinedHelp, "i-save_copy"
	}
	a.bindUILabel(a.splitButton, caption)
	a.bindUIHelp(a.splitButton, help)
	a.updatePropertyIconHelpItem(a.splitButton, icon, help)
	setText(a.splitReport, "")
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
	if a.checked(a.splitCombined) {
		if !a.chooseOutput(&req, "-vyber", a.view.path) {
			return
		}
	} else if !a.chooseSplitFolder(&req) {
		return
	}
	a.view.includeEdits(&req)
	setText(a.splitReport, "")
	a.run(req)
}

func (a *app) chooseSplitFolder(req *request) bool {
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
		return false
	}
	req.SplitNames = names
	req.OutputDir = a.selectSplitFolder(filepath.Dir(a.view.path))
	return req.OutputDir != ""
}

// Let outstanding readers finish before the split worker opens the source.
// A transient sharing failure during a render must not invalidate the open tab.
func (a *app) startSplit() {
	if !a.waitingSplit || a.view.hasRenderJobs() || a.comparison.view.hasRenderJobs() {
		return
	}
	a.waitingSplit = false
	if !a.view.ready() || !a.view.sourceUnchanged() {
		a.finish(operationError("Vstupní PDF se změnilo. Otevřete je znovu."))
		return
	}
	req := a.pending
	a.launchJob(func() response { return runOperation(req) })
}
