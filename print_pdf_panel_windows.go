package main

import (
	"encoding/json"
	"unsafe"
)

// These notifications belong only to the modal dialog. Its controls,
// section folds, tooltips and preferences must not enter the workspace.
const (
	printPDFMode = 15000 + iota
	printPDFGray
	printPDFBrowse
	printPDFTargetProfile
	printPDFProof
	printPDFRaster
	printPDFRepair
)

func (a *app) buildPrintPDFPanel(d *printPreviewDialog) bool {
	var profiles []profileChoice
	if json.Unmarshal(printCatalog, &profiles) != nil || len(profiles) == 0 {
		return false
	}
	p := &d.pdf
	host := &app{
		instance: a.instance, window: d.hwnd, sidebar: d.settingsContent,
		dpi: a.dpi, uiLocale: a.uiLocale, uiTheme: a.uiTheme, measurementUnit: a.measurementUnit,
		normalFont: a.normalFont, labelFont: a.labelFont, panelBrush: a.panelBrush, inputBrush: a.inputBrush,
		panelItems: make(map[int][]panelItem), panelLabels: make(map[uintptr]bool), panelButtons: make(map[uintptr]bool),
		choices: make(map[uintptr]*choiceControl), choiceCommands: make(map[int]*choiceControl),
		options: make(map[uintptr]bool), checkedOptions: make(map[uintptr]bool), export: a.export,
	}
	p.host = host
	host.export.ColorMode = ""
	host.beginPanel(idPrintDocument)
	p.colors.temporary = true
	p.colors.build(host, 0, pdfConversionCommands{mode: printPDFMode, gray: printPDFGray, browseGray: printPDFBrowse,
		target: printPDFTargetProfile, proof: printPDFProof, raster: printPDFRaster, repair: printPDFRepair}, true, profiles)
	host.addingTab, host.addingSection = 0, 0
	for _, item := range host.panelItems[idPrintDocument] {
		if item.handle == 0 {
			return false
		}
		showControl(item.handle, false)
	}
	return true
}

// Use the actual rows, visibility, folding and spacing of the common
// component. The surrounding native print controls have their own layout.
func (a *app) placePrintPDFPanel(d *printPreviewDialog) int {
	p := &d.pdf
	host := p.host
	if host == nil {
		return 0
	}
	var rows []panelItem
	all := host.panelItems[idPrintDocument]
	if p.active {
		state := p.colors.state(host)
		p.colors.refresh(host, state)
		for _, item := range all {
			if p.colors.visible(item.handle, state.visible) && (item.section == 0 || !host.propertySections[item.section-1].collapsed) {
				rows = append(rows, item)
			}
		}
		compactPropertyRowsWithHeaders(rows, map[uintptr]bool{p.colors.header: true, p.colors.help: true})
	}
	shown := make(map[uintptr]bool, len(rows))
	height := 0
	width := d.settingsWidth - 24
	for _, r := range rows {
		// Map both edges from property units. Preserve the width of small
		// right-aligned help and browse buttons even in a narrow dialog.
		x, w := 12+r.x-16, r.width
		if r.x+r.width == 314 && r.x > 16 {
			x = 12 + width - w
		} else {
			w += width - 298
		}
		place(r.handle, a.scale(x), p.panelTop+a.scale(r.y), a.scale(w), a.scale(r.height))
		height = max(height, r.y+r.height)
		shown[r.handle] = true
	}
	for _, r := range all {
		showControl(r.handle, shown[r.handle])
	}
	host.refreshPropertyIconHelp()
	if !p.active {
		return 0
	}
	return p.panelTop + a.scale(height+12) - p.rangeTop
}

func (a *app) handlePrintPDFPanel(d *printPreviewDialog, id, code int, handle uintptr) bool {
	p := &d.pdf
	h := p.host
	if h == nil || handle == 0 || !h.panelButtons[handle] {
		return false
	}
	if !p.active || h.fileDialogActive {
		return true
	}
	layout := func() { a.layoutPrintSettings(d) }
	if choice := h.choices[handle]; choice != nil {
		if code == 0 {
			if i := h.pickChoice(choice); i >= 0 && i != choice.index {
				choice.selectIndex(i)
				p.colors.handleCommand(h, choice.notification, 1, layout)
			}
		}
		return true
	}
	if code == 0 && handle == p.colors.header {
		section := &h.propertySections[0]
		section.collapsed = !section.collapsed
		h.updatePropertySectionCaption(section)
		layout()
		return true
	}
	if code == 0 && handle == p.colors.help {
		s := &h.propertySections[0]
		text := h.uiText(s.description)
		if s.detail != nil {
			text += "\r\n\r\n" + s.detail()
		}
		notice(d.hwnd, text, 0x40)
		return true
	}
	if id != 0 {
		p.colors.handleCommand(h, id, code, layout)
	}
	return true
}

// A popup opened from this panel is owned by the print dialog. Route
// only its items to the shared painter. Driver combos remain native.
func (d *printPreviewDialog) drawPrintPDFControl(item *buttonDraw) bool {
	h := d.pdf.host
	return h != nil && (h.drawPopup(item) || h.panelButtons[item.handle] && h.drawButton(item))
}

func (a *app) refreshPrintPDFControls(d *printPreviewDialog) {
	p := &d.pdf
	if !p.active {
		return
	}
	// Keep the installed-printer list retry available when enumeration
	// failed or returned nothing. An empty list still has the PDF target.
	reload := len(d.printers) == 0
	showControl(d.properties, reload)
	setEnabled(d.properties, reload && !d.listLoading)
	if reload {
		title := a.uiText("win32.PrintPDF.Reload")
		if getText(d.properties) != title {
			setText(d.properties, title)
			a.setPrintDialogTooltip(d, d.properties, title)
		}
	}
	status := a.uiText("win32.PrintPDF.Content")
	if d.previewReady() && !d.printPDFPlanReady() {
		status = a.uiText("win32.PrintPDF.PreviewOnly")
	} else if d.listLoading {
		status = a.uiText("win32.PrintDialog.LoadingPrinters")
	}
	if getText(d.capabilityStatus) != status {
		setText(d.capabilityStatus, status)
	}
	if d.paperControls.paper != 0 {
		setEnabled(d.paperControls.paper, true)
		for _, h := range []uintptr{d.paperControls.portrait, d.paperControls.landscape} {
			setEnabled(h, true)
			invalidate(h)
		}
	}
}

func (a *app) setPrintPDFPresentation(d *printPreviewDialog) {
	p := &d.pdf
	top, height := 102, 42
	if p.active {
		height = 68
		if len(d.printers) > 0 {
			top, height = 66, 64
		}
		a.setPrintDialogTooltip(d, d.paperControls.paper, a.uiText("win32.PrintPDF.PaperHelp"))
		a.setPrintDialogTooltip(d, d.printerCombo, a.uiText("win32.PrintPDF.TargetHelp"))
		for _, h := range d.nupControls.buttons {
			a.setPrintDialogTooltip(d, h, getText(h)+" · "+a.uiText("win32.PrintPDF.GridHelp"))
		}
	} else {
		showControl(d.properties, true)
		title := a.uiText("win32.PrintDialog.PrinterProperties")
		setText(d.properties, title)
		a.setPrintDialogTooltip(d, d.properties, a.uiText("win32.PrintHelp.Properties"))
		a.setPrintDialogTooltip(d, d.paperControls.paper, a.uiText("win32.PrintHelp.Paper"))
		a.setPrintDialogTooltip(d, d.printerCombo, a.uiText("win32.PrintPDF.TargetHelp"))
		for _, h := range d.nupControls.buttons {
			a.setPrintDialogTooltip(d, h, getText(h)+" · "+a.uiText("win32.PrintDialog.NUpChoiceHelp"))
		}
	}
	place(d.capabilityStatus, a.scale(12), a.scale(top), a.scale(d.settingsWidth-24), a.scale(height))
	p.panelTop = a.scale(top + height + 4)
	a.layoutPrintSettings(d)
}

// The synthetic row is not a printerChoice. A Windows queue with the same
// display name can never acquire the internal target's behavior.
func (a *app) resetPrintTargetList(d *printPreviewDialog) bool {
	sendMessage.Call(d.printerCombo, 0x014b, 0, 0)
	title := wideString(a.uiText("win32.PrintPDF.Target"))
	row, _, _ := sendMessage.Call(d.printerCombo, 0x0143, 0, uintptr(unsafe.Pointer(title)))
	return int32(row) == 0
}
