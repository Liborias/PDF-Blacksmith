package main

import (
	"slices"
	"strings"
)

// Each host owns its controls. Only preferences for the next session are
// shared. The panel never picks a destination, page range or document tab.
type pdfConversionCommands struct {
	mode, gray, browseGray, target, proof, raster, repair int
	press, browseOutput                                   int // Optional direct CMYK output and PDF/X presets.
}

var exportConversionCommands = pdfConversionCommands{
	mode: idICCProfile, gray: idGrayProfile, browseGray: idGrayICC, target: idKOutputProfile,
	proof: idExportProofDPI, raster: idRaster, repair: idExportRepairDPI,
	press: idPressICC, browseOutput: idICCBrowse,
}

var proofConversionCommands = pdfConversionCommands{
	mode: idProofColorMode, gray: idProofGrayProfile, browseGray: idProofGrayICC, target: idProofKProfile,
	proof: idProofCheckDPI, raster: idProofRaster, repair: idProofRepairDPI,
}

type pdfConversionPanel struct {
	ids                                            pdfConversionCommands
	temporary                                      bool // Keep one-off choices out of shared preferences.
	header, help                                   uintptr
	mode, press, gray, target                      pdfColorChoice
	grayLabel, targetLabel                         uintptr
	outputFile, grayFile                           pdfProfileFile
	proofLabel, proof, raster, repairLabel, repair uintptr
}

type pdfProfileFile struct{ path, browse, help uintptr }

type pdfColorChoice struct {
	handle  uintptr
	keys    []string
	control *choiceControl // Bound to the host, including a temporary modal registry.
}

type pdfColorItem struct {
	key        string
	label      uiMessage
	name, icon string
}

func pdfColorItems(keep bool) []pdfColorItem {
	var items []pdfColorItem
	for _, c := range pdfConversionMenu(keep) {
		item := pdfColorItem{key: c.exportKey}
		switch c.mode {
		case "":
			item.label, item.icon = uiKeepColors, "i-color_profile"
		case "gray":
			item.label, item.icon = uiGrayDevice, "i-convert_gray"
		case "rich_black":
			item.label, item.icon = uiRichBlackK, "i-convert_k"
		case "k_cmyk":
			item.label, item.icon = uiExplicitCMYK, "i-convert_k"
		}
		items = append(items, item)
	}
	return items
}

func (a *app) pdfColorCombo(id, y int, items []pdfColorItem, help uiMessage) pdfColorChoice {
	var keys, names, icons []string
	var messages []uiMessage
	for _, item := range items {
		keys = append(keys, item.key)
		names = append(names, item.name)
		icons = append(icons, item.icon)
		messages = append(messages, item.label)
	}
	h := a.comboWithMessages(id, 16, y, 298, names, messages)
	a.choices[h].icons = icons
	a.bindUIHelp(h, help)
	return pdfColorChoice{handle: h, keys: keys, control: a.choices[h]}
}

func (c pdfColorChoice) key() string {
	if c.control == nil {
		return "invalid"
	}
	i := c.control.index
	if i < 0 || i >= len(c.keys) {
		return "invalid" // An invalid index must not become "preserve colors".
	}
	return c.keys[i]
}

func (c pdfColorChoice) selectKey(key string) {
	c.control.selectIndex(slices.Index(c.keys, key))
}

func (a *app) pdfProfileFileRow(id, y int, help uiMessage) pdfProfileFile {
	path := a.edit(16, y+2, 258, false)
	a.bindUIHelp(path, "win32.ExportHelp.ICCPath")
	browse := a.uiTextIconButton(uiBrowseICC, id, 280, y, 34)
	a.addPropertyIconHelpRow(y+38, help, []propertyIconHelpItem{{browse, "i-open_folder", help}})
	return pdfProfileFile{path, browse, a.propertyIconHelpLabel(browse)}
}

func (a *app) pdfOutputAction(y, id int, caption, help, detail uiMessage) uintptr {
	h := a.uiTextIconButton(caption, id, 16, y, 298)
	a.primaryButtons[h] = true
	a.addPropertyIconHelpRow(y+48, help, []propertyIconHelpItem{{h, "i-export", detail}})
	return h
}

// All dimensions are property-panel units. The host continues at the
// returned Y coordinate. Hidden rows collapse with the standard compactor.
func (p *pdfConversionPanel) build(a *app, y int, ids pdfConversionCommands, keep bool, catalog []profileChoice) int {
	p.ids = ids
	section := a.beginPropertySection("win32.PDFOutput.Title", y, uiOutputColorHelp)
	p.header, p.help = section.header, section.help
	section.detail = func() string { return a.uiText("win32.PDFOutput.ModeHelp") }
	y += 28
	modes := pdfColorItems(keep)
	profiles := make([]pdfColorItem, 0, len(catalog)+1)
	for _, c := range catalog {
		profiles = append(profiles, pdfColorItem{key: c.Key, name: c.Name, icon: "i-color_profile"})
	}
	outputs := append(profiles, pdfColorItem{key: "custom", label: uiCustomOutputICC, icon: "i-color_profile"})
	modeHelp := uiMessage("win32.PDFOutput.ModeHelp")
	if ids.press != 0 {
		modes = append(modes, outputs...)
		modeHelp = "win32.ExportHelp.Color"
		section.detail = func() string { return a.uiText("win32.ExportHelp.ColorDetail") }
	}
	p.mode = a.pdfColorCombo(ids.mode, y, modes, modeHelp)
	if ids.press != 0 {
		p.press = a.pdfColorCombo(ids.press, y, outputs, "win32.ExportHelp.PressICC")
		for _, preset := range a.exportPresets {
			if preset.Profile != "" {
				p.press.selectKey(preset.Profile)
				break
			}
		}
		// Direct CMYK and the grayscale profile rows are mutually exclusive.
		p.outputFile = a.pdfProfileFileRow(ids.browseOutput, y+36, uiIconHelpExportICC)
	}
	y += 36
	label := func(title, help uiMessage) uintptr {
		h := a.uiLabel(title, 16, y, 298, false)
		a.bindUIHelp(h, help)
		return h
	}
	p.grayLabel = label(uiGrayConversionICC, "win32.ExportHelp.GrayICC")
	grayLabels := []uiMessage{uiAutomaticFromDocument, uiGrayGamma22, uiGrayGamma18, uiCustomGrayICC}
	var grays []pdfColorItem
	for i, key := range grayProfiles {
		grays = append(grays, pdfColorItem{key: key, label: grayLabels[i], icon: "i-convert_gray"})
	}
	p.gray = a.pdfColorCombo(ids.gray, y+22, grays, "win32.ExportHelp.GrayICC")
	p.grayFile = a.pdfProfileFileRow(ids.browseGray, y+56, uiIconHelpExportGrayICC)
	y += 152
	p.targetLabel = label(uiKOutputProfile, "win32.ExportHelp.KICC")
	p.target = a.pdfColorCombo(ids.target, y+22, profiles, "win32.ExportHelp.KICC")
	y += 58
	p.proofLabel = label(uiPlateCheck, "win32.ExportHelp.Proof")
	p.proof = a.uiCombo(ids.proof, 16, y+22, 298, []uiMessage{uiResolution75, uiResolution150, uiResolution300})
	a.bindUIHelp(p.proof, "win32.ExportHelp.Proof")
	y += 58
	p.raster = a.button("", ids.raster, 16, y, 298, bsAutoCheck)
	a.bindUIHelp(p.raster, "win32.ExportHelp.Raster")
	y += 36
	p.repairLabel = label(uiKRepair, "win32.ExportHelp.Repair")
	p.repair = a.uiCombo(ids.repair, 16, y+22, 298, []uiMessage{uiResolution300, uiResolution600})
	a.bindUIHelp(p.repair, "win32.ExportHelp.Repair")
	p.restore(a, a.export)
	return y + 60
}

func (p *pdfConversionPanel) restore(a *app, opts exportOptions) {
	if item, ok := pdfConversionForKey(opts.ColorMode); ok {
		p.mode.selectKey(item.exportKey)
	}
	p.gray.selectKey(opts.GrayProfile)
	if !slices.Contains(p.target.keys, opts.KProfile) {
		opts.KProfile = defaults.KProfile
	}
	p.target.selectKey(opts.KProfile)
	a.choices[p.proof].selectIndex(defaultIndex(proofDPIs, opts.ProofDPI, defaults.ProofDPI))
	a.choices[p.repair].selectIndex(defaultIndex(repairDPIs, opts.RepairDPI, defaults.RepairDPI))
	a.setUIMessage(p.raster, uiAllowKRaster, a.pdfSelectedDPI(p.repair, repairDPIs))
	a.setChecked(p.raster, false)
}

// Zero is rejected by resolvePDFConversion for an active DPI field.
func (a *app) pdfSelectedDPI(handle uintptr, values []int) int {
	if c := a.choices[handle]; c != nil && c.index >= 0 && c.index < len(values) {
		return values[c.index]
	}
	return 0
}

func (p *pdfConversionPanel) visible(h uintptr, v exportPanelVisibility) bool {
	switch h {
	case p.header, p.help:
		return v.color
	case p.mode.handle:
		return v.manual
	case p.press.handle:
		return v.press
	case p.outputFile.path, p.outputFile.browse, p.outputFile.help:
		return v.custom
	case p.grayLabel, p.gray.handle:
		return v.gray
	case p.grayFile.path, p.grayFile.browse, p.grayFile.help:
		return v.grayCustom
	case p.targetLabel, p.target.handle:
		return v.explicitK
	case p.proofLabel, p.proof:
		return v.parameters[4]
	case p.raster:
		return v.raster
	case p.repairLabel, p.repair:
		return v.parameters[5]
	}
	return true
}

// The proof simulation and the visibility of individual plates belong only
// to the reader. A host without export presets cannot inherit one.
type pdfConversionState struct {
	preset, key string
	context     exportUIContext
	visible     exportPanelVisibility
}

func (p *pdfConversionPanel) state(a *app) pdfConversionState {
	var preset string
	key := p.mode.key()
	var outline, decrypt bool
	if p.ids.press != 0 {
		selected := a.selectedExportPreset()
		preset = selected.Key
		if preset != "" {
			key = ""
			if selected.Profile != "" {
				key = p.press.key()
			}
		}
		outline, decrypt = a.checked(a.outline), a.checked(a.decrypt)
	}
	ctx := exportContext(preset, key, outline, decrypt, a.checked(p.raster))
	return pdfConversionState{preset, key, ctx, exportPanelVisible(ctx, key, p.gray.key())}
}

func (p *pdfConversionPanel) refresh(a *app, s pdfConversionState) {
	for _, h := range []uintptr{p.mode.handle, p.press.handle, p.outputFile.path, p.outputFile.browse,
		p.gray.handle, p.grayFile.path, p.grayFile.browse, p.target.handle, p.proof, p.raster, p.repair} {
		if h != 0 {
			setEnabled(h, !a.busy && p.visible(h, s.visible))
		}
	}
}

func (p *pdfConversionPanel) clearConsent(a *app) {
	if a.checked(p.raster) {
		a.setChecked(p.raster, false)
	}
}

// Persist just the preference that changed. Never push a selection, ICC
// path or consent into a second open panel.
func (p *pdfConversionPanel) command(a *app, id, notification int) bool {
	return p.handleCommand(a, id, notification, a.layoutPanel)
}

func (p *pdfConversionPanel) handleCommand(a *app, id, notification int, layout func()) bool {
	if id == 0 {
		return false
	}
	c := p.ids
	switch notification {
	case 0:
		switch id {
		case c.browseGray:
			a.chooseInput(p.grayFile.path, a.uiText("win32.PDFOutput.GrayFiles")+"\x00*.icc;*.icm")
		case c.browseOutput:
			a.chooseInput(p.outputFile.path, a.uiText("win32.PDFOutput.ColorFiles")+"\x00*.icc;*.icm")
		case c.raster:
			if p.state(a).context.rasterAllowed && !a.busy {
				a.setChecked(p.raster, !a.checked(p.raster))
				layout()
			}
		default:
			return false
		}
	case 1:
		save := true
		opts := a.export
		switch id {
		case c.mode:
			key := p.mode.key()
			p.clearConsent(a)
			if c.press != 0 && key != "" {
				a.setChecked(a.decrypt, false)
			}
			if item, ok := pdfConversionForKey(key); ok && item.mode != "" {
				opts.ColorMode = item.mode
			} else {
				save = false
			}
		case c.gray:
			opts.GrayProfile = p.gray.key()
		case c.target:
			opts.KProfile = p.target.key()
		case c.proof:
			dpi := a.pdfSelectedDPI(p.proof, proofDPIs)
			if dpi == 0 {
				return true
			}
			opts.ProofDPI = dpi
		case c.repair:
			dpi := a.pdfSelectedDPI(p.repair, repairDPIs)
			if dpi == 0 {
				return true
			}
			opts.RepairDPI = dpi
			a.setUIMessage(p.raster, uiAllowKRaster, dpi)
		case c.press:
			save = false
		default:
			return false
		}
		if save && !p.temporary {
			a.export = opts
			a.savePDFPreferences()
		}
		layout()
	default:
		return false
	}
	return true
}

func (a *app) savePDFPreferences() {
	if err := saveExportOptions(a.export); err != nil {
		a.report(err.Error())
	}
}

func (p *pdfConversionPanel) selection(a *app, s pdfConversionState) (pdfConversion, bool) {
	var in pdfConversion
	if item, ok := pdfConversionForKey(s.key); ok {
		in.mode = item.mode
	} else if !exportCMYKKey(s.key) || p.ids.press == 0 {
		return pdfConversion{}, false
	}
	if s.context.gray {
		in.grayProfile = p.gray.key()
		if in.grayProfile == "custom" {
			in.grayCustomICC = getText(p.grayFile.path)
		}
		if s.context.explicitK {
			in.kProfile = p.target.key()
		}
		in.proofDPI = a.pdfSelectedDPI(p.proof, proofDPIs)
		if s.context.raster {
			in.allowRaster = true
			in.repairDPI = a.pdfSelectedDPI(p.repair, repairDPIs)
		}
	}
	return resolvePDFConversion(s.preset, s.context.outline, in)
}

func (a *app) invalidPDFProfile(handle uintptr, message uiMessage) {
	a.reportUI(message)
	a.revealPropertyControl(handle)
	setFocus.Call(handle)
	a.revealFocusedControl()
}

// Validate before the target dialog. Keep the six processing values valid
// for export_settings even when a hidden DPI is absent from the selection.
func (p *pdfConversionPanel) apply(a *app, s pdfConversionState, req *request) bool {
	conversion, ok := p.selection(a, s)
	if s.context.gray && p.gray.key() == "custom" && (!ok || !validExportICCFile(conversion.grayCustomICC)) {
		a.invalidPDFProfile(p.grayFile.path, "win32.ExportUI.SelectGrayFile")
		return false
	}
	if !s.context.valid || !ok {
		a.reportUI("win32.ExportUI.InvalidSelection")
		return false
	}
	var profile, path string
	if exportCMYKKey(s.key) {
		profile = s.key
		if profile == "custom" {
			path = strings.Trim(strings.TrimSpace(getText(p.outputFile.path)), "\"")
			if !validExportICCFile(path) {
				a.invalidPDFProfile(p.outputFile.path, uiSelectCMYKFile)
				return false
			}
		}
	}
	opts := a.export
	opts.ColorMode, opts.GrayProfile, opts.KProfile = conversion.mode, conversion.grayProfile, conversion.kProfile
	opts.ProofDPI, opts.RepairDPI = defaults.ProofDPI, defaults.RepairDPI
	if conversion.proofDPI != 0 {
		opts.ProofDPI = conversion.proofDPI
	}
	if conversion.repairDPI != 0 {
		opts.RepairDPI = conversion.repairDPI
	}
	req.Export = &opts
	req.Preset, req.Profile, req.CustomICC = s.preset, profile, path
	req.Outline, req.Decrypt = s.context.outline, s.context.decrypt
	req.Gray, req.ColorMode = conversion.mode == "gray", conversion.mode
	req.GrayProfile, req.GrayCustomICC = conversion.grayProfile, conversion.grayCustomICC
	req.KProfile, req.AllowRaster = conversion.kProfile, conversion.allowRaster
	if req.View != nil {
		req.View.ProofProfile, req.View.HidePlates, req.View.ProofDisplay = "", nil, ""
	}
	return true
}

func pdfConversionSuffix(mode string) string {
	switch mode {
	case "gray":
		return "-Gray"
	case "rich_black":
		return "-cista-cerna"
	case "k_cmyk":
		return "-K-CMYK"
	}
	return ""
}
