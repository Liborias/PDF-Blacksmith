package main

import (
	"path/filepath"
	"strings"
)

// Dedicated command IDs leave existing workspace and reader commands intact.
const (
	idSaveAsMode = 160 + iota
	idSaveAsGray
	idSaveAsGrayICC
	idSaveAsKProfile
	idSaveAsProofDPI
	idSaveAsRaster
	idSaveAsRepairDPI
	idSaveAsSubmit
	idSaveAsCancel
)

type saveAsPanel struct {
	fonts saveFontPanel
	options, summary uintptr
	scope saveEmbedding
	job *subsetJob
	colors                 pdfConversionPanel
	submit, cancel, report uintptr
}

func (p *saveAsPanel) build(a *app, catalog []profileChoice) {
	p.submit = a.pdfOutputAction(17, idSaveAsSubmit, uiSaveAs, "win32.SaveAs.Help", "win32.SaveAs.Working")
	p.colors.temporary = true
	y := p.colors.build(a, 122, pdfConversionCommands{
		mode: idSaveAsMode, gray: idSaveAsGray, browseGray: idSaveAsGrayICC, target: idSaveAsKProfile,
		proof: idSaveAsProofDPI, raster: idSaveAsRaster, repair: idSaveAsRepairDPI,
	}, true, catalog)
	a.addingSection = 0
	p.options = a.uiButton("win32.Options.Open", idSaveOptions, 16, y, 298, 0)
	p.summary = a.readout(16, y+38, 298, 44)
	y += 90
	p.fonts.button = a.uiButton("win32.FontCheck.Check", idSaveFontCheck, 16, y, 298, 0)
	p.fonts.report = a.readout(16, y+40, 298, 232)
	y += 280
	p.cancel = a.uiButton(uiCancel, idSaveAsCancel, 16, y, 298, 0)
	p.report = a.readout(16, y+40, 298, 130)
	p.reset(a)
}

// A new invocation or document always starts on the ordinary working-save
// path. No custom path, raster consent or output mode crosses that boundary.
func (p *saveAsPanel) reset(a *app) {
	p.fonts.clear()
	p.scope = keepEmbedding
	opts := a.export
	opts.ColorMode = ""
	p.colors.restore(a, opts)
	setText(p.colors.grayFile.path, "")
	setText(p.report, "")
	delete(a.panelScroll, idSaveDocumentAs)
}

func (p *saveAsPanel) refresh(a *app) {
	p.fonts.refresh(a)
	state := p.colors.state(a)
	p.colors.refresh(a, state)
	caption, detail := uiSaveAs, uiMessage("win32.SaveAs.Working")
	setEnabled(p.options, !a.busy && a.view.ready())
	if state.key != "" || a.view.password != "" { p.scope = keepEmbedding }
	summary := a.uiText(embeddingChoices[p.scope.index()].label)
	if state.key != "" { summary = a.uiText("win32.Options.Auto") }
	if getText(p.summary) != summary { setText(p.summary, summary) }
	if state.key != "" {
		caption, detail = "win32.SaveAs.Copy", "win32.SaveAs.Converted"
	} else if p.scope.writesCopy() {
		caption, detail = "win32.SaveAs.Copy", embeddingChoices[p.scope.index()].detail
	}
	if a.uiLabels[p.submit] != caption {
		a.syncPropertyIconCaption(p.submit, caption)
	}
	a.updatePropertyIconHelpItem(p.submit, "i-save_copy", detail)
	setEnabled(p.submit, !a.busy && a.view.ready() && state.context.valid)
	setEnabled(p.cancel, !a.busy || p.job != nil)
}

func (a *app) showSaveAs() {
	if a.busy || a.saveInlineBefore(a.showSaveAs) || !a.view.ready() || a.activeTab == nil {
		return
	}
	if a.full {
		a.toggleFullscreen()
	}
	a.saveAs.reset(a)
	a.activateFrom(idSaveDocumentAs, toolExplicit)
	a.revealPropertyControl(a.saveAs.colors.mode.handle)
	setFocus.Call(a.saveAs.submit)
	a.revealFocusedControl()
}

func (a *app) cancelSaveAs() {
	if job := a.saveAs.job; job != nil { job.cancel(); return }
	if a.mode != idSaveDocumentAs || a.busy {
		return
	}
	a.saveAs.reset(a)
	a.mode = idFileDetails
	a.layout()
	setFocus.Call(a.window)
	a.view.schedule()
}

// Use the current working source, even when it is a draft. The common
// target selector attaches edits and snapshots the complete working order.
func (p *saveAsPanel) convertedRequest(a *app) (request, bool) {
	state := p.colors.state(a)
	if state.key == "" {
		return request{}, false
	}
	req := a.view.request("transform")
	if !p.colors.apply(a, state, &req) || req.ColorMode == "" {
		return request{}, false
	}
	req.SaveAsCopy = true
	return req, true
}

func (a *app) submitSaveAs() {
	if a.busy || a.activeTab == nil || !a.view.ready() || a.detailsTab() != idSaveDocumentAs {
		return
	}
	p := &a.saveAs
	if p.colors.mode.key() == "" {
		if p.scope.writesCopy() {
			a.chooseSubsetCopy()
			return
		}
		a.saveDocument(true)
		return
	}
	req, ok := p.convertedRequest(a)
	if !ok {
		return
	}
	// The confirmation and picker can both be cancelled. Consume any
	// one-shot repair permission before either of them opens.
	p.colors.clearConsent(a)
	setText(p.report, "")
	a.layoutPanel()
	summary := filepath.Base(a.view.path) + "\n" + getText(p.colors.mode.handle)
	if notice(a.window, summary+"\n\n"+a.uiText("win32.SaveAs.Confirm"), 0x134) != 6 {
		return
	}
	a.startExportSelection(req, pdfConversionSuffix(req.ColorMode))
}

// The current draft and all older undo/redo drafts live below workDir.
// Never publish a copy there: these directories are pruned on close.
func (a *app) safeSaveAsTarget(path string) bool {
	var protected []printProtectedFile
	for _, tab := range a.tabs {
		c := a.contentOf(tab)
		protected = append(protected, printProtectedFile{c.path, c.original}, printProtectedFile{c.draft, c.draftInfo})
	}
	target, err := inspectPrintOutput(path, protected)
	if err != nil {
		return false
	}
	if a.workDir == "" {
		return true
	}
	root, err := filepath.EvalSymlinks(a.workDir)
	if err != nil {
		return false
	}
	if !strings.EqualFold(filepath.VolumeName(root), filepath.VolumeName(target.path)) {
		return true
	}
	rel, err := filepath.Rel(root, target.path)
	return err == nil && !filepath.IsLocal(rel)
}

func (p *pendingExportProbe) matchesSaveAs(a *app, original, source string) bool {
	if a.activeTab != p.tab || a.view != p.view || !a.view.ready() || a.view.path != original ||
		!p.content.equal(a.view.exportContentSnapshot()) || !unchanged(original, a.view.original) {
		return false
	}
	path, info := a.view.readSource()
	return path == source && unchanged(path, info)
}

// Missing or unfamiliar responses (including an older runtime) must not
// turn an unchecked conversion into an ordinary guarded export.
func saveAsCheckError(check string) uiMessage {
	switch check {
	case "ok":
		return ""
	case "protected":
		return "win32.SaveAs.Protected"
	case "encrypted":
		return "win32.SaveAs.Encrypted"
	default:
		return "win32.SaveAs.Unverified"
	}
}
