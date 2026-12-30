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
	variant, variantHint uintptr
	fonts saveFontPanel
	faces faceEmbeddingPanel
	fontLabel uintptr
	options, summary, policy, families, familyHint uintptr
	familyNames []string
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
	options:=a.beginPropertySection("win32.Options.Open",y,"win32.Options.Help")
	options.collapsed=true
	a.updatePropertySectionCaption(options)
	y+=30
	a.uiLabel("win32.Variant.Title",16,y,298,false)
	p.variant=a.uiCombo(idSaveVariant,16,y+23,298,[]uiMessage{"win32.Variant.Standard","win32.Variant.Extended"})
	p.variantHint=a.readout(16,y+61,298,100)
	p.fontLabel=a.uiLabel("win32.Variant.Fonts",16,y+169,298,false)
	y+=192
	p.summary=a.uiCombo(idSaveOptions,16,y,298,[]uiMessage{embeddingChoices[0].label,embeddingChoices[1].label,embeddingChoices[2].label,embeddingChoices[3].label})
	p.options=options.header
	p.policy=a.uiCombo(idFontPolicy,16,y+38,298,[]uiMessage{"win32.Font.All","win32.Font.Available","win32.Font.Selected"})
	p.familyHint=a.uiLabel("win32.Font.Pick",16,y+78,298,false)
	p.families=a.add("LISTBOX","",idFontFamilies,16,y+104,298,112,wsTabstop|0x00800000|0x00200000|0x109,0,a.normalFont)
	y+=228
	check:=a.beginPropertySection("win32.FontCheck.Panel",y,"win32.FontCheck.Scope")
	check.collapsed=false
	a.updatePropertySectionCaption(check)
	p.fonts.button=a.uiButton("win32.FontCheck.Check",idSaveFontCheck,16,y+30,298,0)
	p.faces.build(a,y+68)
	p.fonts.report=a.readout(16,y+336,298,250)
	y+=598
	a.addingSection=0
	p.cancel = a.uiButton(uiCancel, idSaveAsCancel, 16, y, 298, 0)
	p.report = a.readout(16, y+40, 298, 130)
	p.reset(a)
}

// A new invocation or document always starts on the ordinary working-save
// path. No custom path, raster consent or output mode crosses that boundary.
func (p *saveAsPanel) reset(a *app) {
	p.fonts.clear()
	p.faces.reset()
	p.scope = keepEmbedding
	a.choices[p.variant].selectIndex(0)
	a.choices[p.policy].selectIndex(0)
	p.setFamilyList(nil)
	opts := a.export
	opts.ColorMode = ""
	p.colors.restore(a, opts)
	setText(p.colors.grayFile.path, "")
	setText(p.report, "")
	delete(a.panelScroll, idSaveDocumentAs)
}

func (p *saveAsPanel) refresh(a *app) {
	p.fonts.refresh(a)
	p.refreshFaces(a)
	state := p.colors.state(a)
	p.colors.refresh(a, state)
	p.refreshVariant(a,state.key!="")
	caption, detail := uiSaveAs, uiMessage("win32.SaveAs.Working")
	setEnabled(p.options, !a.busy && a.view.ready())
	if state.key != "" || a.view.password != "" { p.scope = keepEmbedding }
	if a.choices[p.summary].index!=p.scope.index() { a.choices[p.summary].selectIndex(p.scope.index()) }
	captionScope:=a.uiText(embeddingChoices[p.scope.index()].label)
	if state.key!="" { captionScope=a.uiText("win32.Options.Auto") }
	if getText(p.summary)!=captionScope {setText(p.summary,captionScope)}
	setEnabled(p.summary,!a.busy && state.key=="" && a.view.password=="")
	setEnabled(p.policy,!a.busy)
	setEnabled(p.families,!a.busy)
	a.setTooltip(p.summary,a.uiText(embeddingChoices[p.scope.index()].detail))
	if state.key != "" {
		caption, detail = "win32.SaveAs.Copy", "win32.SaveAs.Converted"
	} else if p.scope.writesCopy() {
		caption, detail = "win32.SaveAs.Copy", embeddingChoices[p.scope.index()].detail
	}
	if a.uiLabels[p.submit] != caption {
		a.syncPropertyIconCaption(p.submit, caption)
	}
	a.updatePropertyIconHelpItem(p.submit, "i-save_copy", detail)
	setEnabled(p.submit, !a.busy && p.fonts.done==nil && a.view.ready() && state.context.valid)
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
	if p.fonts.done!=nil {return}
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
