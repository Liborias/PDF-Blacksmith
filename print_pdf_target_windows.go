package main

// Only the selected target edits the native range, scale and gap controls.
// Preserve uncommitted text, including invalid input, across a switch.
type printTargetOptions struct {
	scope           printScope
	parity          printParity
	rangeText       string
	content         printContentOptions
	scale           printScaleSettings
	percent         string
	lastPercent     float64
	gaps            printNUpGaps
	gapText         [2]string
	linked, invalid bool
}

type printPDFTarget struct {
	saving   *printPDFSave
	active   bool
	geometry []readerPageGeometry
	layout   printPDFLayout
	preview  printPDFPreview
	other    printTargetOptions
	// While PDF is active the physical device belongs to the dialog but
	// is inaccessible to the preview, driver commands and submit path.
	device                                                               *printSession
	deviceIndex                                                          int
	originalMode                                                         []byte
	host                                                                 *app
	colors                                                               pdfConversionPanel
	rangeTop, panelTop, sourceTop, orientationTop, driverTop, contentTop int
}

func (d *printPreviewDialog) swapPrintTargetOptions() {
	c, s := &d.nupControls, &d.scaleControls
	next := d.pdf.other
	d.pdf.other = printTargetOptions{
		scope: d.scope, parity: d.parity, rangeText: d.rangeText, content: d.printContent,
		scale: d.scaleSettings, percent: getText(s.percentEdit), lastPercent: s.lastValidPercent,
		gaps: c.gaps, gapText: [2]string{getText(c.gapEdit[0]), getText(c.gapEdit[1])}, linked: c.linked, invalid: c.gapInvalid,
	}
	// EN_CHANGE may arrive synchronously from SetWindowText.
	ready := d.rangeReady
	d.rangeReady = false
	d.scope, d.parity, d.rangeText = next.scope, next.parity, next.rangeText
	setText(d.rangeEdit, d.rangeText)
	sendMessage.Call(d.parityCombo, 0x014e, uintptr(d.parity), 0)
	d.rangeReady = ready
	d.printContent = next.content
	view := *d.req.View
	opts := d.printContent
	view.PrintContent = &opts
	d.req.View = &view
	d.scaleSettings, s.lastValidPercent = next.scale, next.lastPercent
	s.setPercentText(next.percent)
	c.gaps, c.linked, c.gapInvalid = next.gaps, next.linked, next.invalid
	c.gapUpdating = true
	for i, h := range c.gapEdit {
		setText(h, next.gapText[i])
	}
	c.gapUpdating = false
	d.viewport.reset()
	d.nupPending = printNUpPending{}
	d.nupErr = nil
	d.clippedPages = 0
	d.rangeError = nil
	d.failed = false
	d.bitmaps = nil
	d.index = 0
	d.generation++
	d.previewGeneration.Store(d.generation)
}

// Row zero belongs to PDF, installed printers start at row one. Keeping
// the old device alive also preserves confirmed driver-specific settings.
func (a *app) choosePrintTarget(d *printPreviewDialog, row int) {
	if !d.setup || d.opening || row < 0 || row > len(d.printers) || row > 0 && d.listLoading {
		return
	}
	p := &d.pdf
	if row == 0 && p.active {
		return
	}
	if row > 0 && !p.active {
		a.selectPrintPrinter(d, row-1)
		return
	}
	a.stopPrintPreviewDrag(d)
	d.opening = true
	if row == 0 {
		if len(a.fillPrintMediaCombo(d.paperControls.paper, printPDFFormats, p.layout.format, true)) != len(printPDFFormats) {
			sendMessage.Call(d.printerCombo, 0x014e, uintptr(d.printerIndex+1), 0)
			d.paperControls.populated = false
			d.opening = false
			a.refreshPrintPreview(d)
			return
		}
		p.active = true
		p.device, p.deviceIndex, p.originalMode = d.session, d.printerIndex, d.nupOriginalMode
		d.session, d.printerIndex, d.nupOriginalMode = nil, -1, nil
	} else {
		p.active = false
		p.preview = printPDFPreview{}
		d.session, d.printerIndex, d.nupOriginalMode = p.device, p.deviceIndex, p.originalMode
		p.device, p.originalMode = nil, nil
		// Force the paper combo to bind to the device even if its query is
		// still outstanding or failed. No PDF format row can be used as a mode.
		d.paperControls.populated = !(d.capabilityQueue.ready && d.session != nil)
	}
	d.swapPrintTargetOptions()
	a.setPrintPDFPresentation(d)
	d.opening = false
	if row > 0 && (row-1 != d.printerIndex || d.session == nil) {
		a.selectPrintPrinter(d, row-1)
		return
	}
	a.applyPrintRange(d)
}

func (a *app) handlePrintPDFPaper(d *printPreviewDialog, id int, code uintptr) bool {
	p := &d.pdf
	switch {
	case id == previewPrintPaper && code == 1:
		i, _, _ := sendMessage.Call(d.paperControls.paper, 0x0147, 0, 0)
		if i >= uintptr(len(printPDFFormats)) {
			return true
		}
		p.layout.format = int(i)
	case id == previewPrintPortrait && code == 0, id == previewPrintLandscape && code == 0:
		p.layout.landscape = id == previewPrintLandscape
	default:
		return false
	}
	a.stopPrintPreviewDrag(d)
	d.viewport.reset()
	a.applyPrintRange(d)
	return true
}

func (a *app) setPrintPDFGrid(d *printPreviewDialog, n int) {
	l := &d.pdf.layout
	if n == 1 {
		if l.perSide != 1 {
			d.scaleSettings = l.oneUp
		}
		a.restoreConfirmedPrintGapText(d)
	} else {
		if d.nupControls.gapInvalid {
			return
		}
		if l.perSide == 1 {
			l.oneUp = d.scaleSettings
		}
		d.scaleSettings = printScaleSettings{mode: printScaleFit}
	}
	l.perSide = n
	a.applyPrintRange(d)
}

func (a *app) applyPrintPDFRange(d *printPreviewDialog, positions []int) {
	p := &d.pdf
	if d.rangeError == nil && !p.layout.gapsFit(d.nupControls.gaps) {
		d.rangeError = errPrintPDFGaps
	}
	if d.rangeError == nil {
		var ok bool
		if !d.nupControls.gapInvalid {
			p.preview, ok = p.layout.preview(d.pages, positions, p.geometry, d.scaleSettings, d.nupControls.gaps)
		}
		if !ok {
			d.rangeError = errPrintPDFGeometry
		}
	}
	if d.rangeError != nil {
		a.refreshPrintPreview(d)
		return
	}
	d.clippedPages = p.preview.clipped
	a.updatePrintPreview(d)
}

func (d *printPreviewDialog) previewMetrics() printPaperMetrics {
	if d.pdf.active {
		return d.pdf.layout.viewportMetrics()
	}
	if d.session != nil {
		return d.session.metrics
	}
	return printPaperMetrics{}
}
func (d *printPreviewDialog) previewSideCount() int {
	if d.pdf.active {
		return len(d.pdf.preview.plan.sides)
	}
	if d.session != nil {
		return len(d.session.sidePlan.sides)
	}
	return 0
}
func (d *printPreviewDialog) previewPageCount() int {
	if d.pdf.active {
		return len(d.pdf.preview.pages)
	}
	if d.session != nil {
		return len(d.session.pages)
	}
	return 0
}

type printSideSummary struct {
	cells   int
	scale   float64
	clipped bool
}

func (d *printPreviewDialog) previewSide() (printSideSummary, bool) {
	if d.pdf.active {
		if d.index < 0 || d.index >= d.previewSideCount() {
			return printSideSummary{}, false
		}
		cells := d.pdf.preview.plan.sides[d.index].cells
		if len(cells) == 0 || len(cells) > 16 {
			return printSideSummary{}, false
		}
		c := cells[0]
		return printSideSummary{len(cells), c.scale, c.destination != c.clip}, true
	}
	side, ok := d.currentSide()
	if !ok {
		return printSideSummary{}, false
	}
	p := side.cells[0].placement
	return printSideSummary{len(side.cells), p.scale, printPlacementClipped(d.session.metrics, p)}, true
}

func (d *printPreviewDialog) previewRequests() ([]printPreviewCellRequest, []request, bool) {
	if !d.pdf.active {
		if d.session == nil {
			return nil, nil, false
		}
		return d.session.previewSideRequests(d.index)
	}
	pdf := &d.pdf.preview
	cells, ok := pdf.batch(d.index)
	if !ok || d.req.View == nil || d.req.View.PrintContent == nil {
		return nil, nil, false
	}
	reqs := make([]request, len(cells))
	for i, cell := range cells {
		page := pdf.pages[cell.index]
		content := *d.req.View.PrintContent
		// Never send a conversion, plate selection, screen-only layer state,
		// destination or printer configuration to the preview worker.
		reqs[i] = request{Action: "print_page", Input: d.req.Input, PDFPassword: d.req.PDFPassword,
			View: &viewRequest{Page: page.number, Rotation: page.rotation, Box: "crop", Pixels: cell.pixels, PrintContent: &content}}
	}
	return cells, reqs, true
}

func (a *app) paintPrintPDFSide(dc uintptr, d *printPreviewDialog, canvas rect, tr printPreviewTransform) {
	ready := d.previewReady()
	screen := func(r printLayoutRect) rect { return rect{int32(r.x), int32(r.y), int32(r.x + r.w), int32(r.y + r.h)} }
	for slot, c := range d.pdf.preview.plan.sides[d.index].cells {
		dst, ok := tr.pdfScreenRect(c.destination)
		clip, visible := tr.pdfScreenRect(c.clip)
		if !ok || !visible || clip.w < 1 || clip.h < 1 {
			continue
		}
		var image *printBitmap
		if ready {
			image = d.bitmaps[slot]
		}
		a.paintPrintBitmap(dc, d, image, canvas, screen(dst), screen(clip))
	}
}
