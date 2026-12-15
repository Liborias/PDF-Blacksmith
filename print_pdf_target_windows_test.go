package main

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
	"unsafe"
)

// Exercise the actual modal controls with a simulated spooler result.
// No device is opened. A pending worker prevents launching the PDF engine.
func TestPrintNUpPDFTargetWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("LocalAppData", t.TempDir())
	old, previous := window, activePrintPreview
	defer func() { window, activePrintPreview = old, previous }()
	a := &app{export: defaults, scrollbars: make(map[uintptr]*panelScrollbar)}
	window = a
	a.instance, _, _ = kernel32.NewProc("GetModuleHandleW").Call(0)
	if a.registerScrollTrack(0) {
		defer user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(wideString(trackClassName))), a.instance)
	}
	for _, dpi := range []int{96, 144, 192} {
		for _, locale := range []uiLocale{uiCzech, uiEnglish} {
			a.dpi, a.uiLocale = dpi, locale
			a.uiTheme.Mode = "light"
			if locale == uiEnglish {
				a.uiTheme.Mode = "dark"
			}
			testPrintPDFControls(t, a)
		}
	}
}

func testPrintPDFControls(t *testing.T, a *app) {
	t.Helper()
	width := 960
	if a.dpi == 192 {
		width = 590
	}
	hwnd, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("STATIC"))), 0, 0x80000000,
		0, 0, uintptr(a.scale(width)), uintptr(a.scale(690)), 0, 0, a.instance, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	a.window = hwnd
	defer destroyWindow.Call(hwnd)
	opts := printContentOptions{Forms: true}
	d := &printPreviewDialog{hwnd: hwnd, setup: true, running: true, printerIndex: -1, listLoading: true,
		listResult: make(chan printPrinterListResult, 1), result: make(chan printPreviewResult, 1),
		printContent: opts, req: request{Action: "print_page", Input: "input.pdf", View: &viewRequest{
			Box: "crop", PrintContent: &opts, ProofProfile: "fogra51", HidePlates: []string{"K"}}}}
	activePrintPreview = d
	defer a.releasePrintSettingsViewport(d)
	defer a.releasePrintDialogTooltips(d)
	d.pdf.geometry = make([]readerPageGeometry, 5)
	for i, source := range []int{4, 5, 3, 2, 1} {
		page, g := printPDFSample(source, 90, i*90%360, 1.5, [4]float64{-11, 30, 389, 610})
		d.pages = append(d.pages, page)
		d.pdf.geometry[source-1] = g
	}
	if !a.buildPrintPreviewControls(d, width, 690) {
		t.Fatalf("build %d %v", a.dpi, a.uiLocale)
	}
	visible := func(h uintptr) bool {
		style, _, _ := user32.NewProc("GetWindowLongPtrW").Call(h, ^uintptr(15))
		return style&wsVisible != 0
	}
	bounds := func(h uintptr) rect {
		var r rect
		if ok, _, _ := user32.NewProc("GetWindowRect").Call(h, uintptr(unsafe.Pointer(&r))); ok == 0 {
			t.Fatal("bounds")
		}
		return r
	}
	command := func(id, code int, h uintptr) {
		if printPreviewProc(hwnd, wmCommand, uintptr(id|code<<16), h) != 1 {
			t.Fatal("command", id)
		}
	}
	// Empty and failed enumeration both permit PDF. A later successful
	// result with a default printer must not redirect an active PDF target.
	if a.uiLocale == uiEnglish {
		d.listResult <- printPrinterListResult{listErr: fmt.Errorf("offline")}
	} else {
		d.listResult <- printPrinterListResult{}
	}
	a.pollPrintPrinterList(d)
	p, h := &d.pdf.colors, d.pdf.host
	if !d.pdf.active || d.session != nil || d.printerIndex != -1 || d.previewSideCount() != 5 ||
		visible(d.print) || visible(d.copyControls.edit) || visible(d.paperControls.source) || !visible(p.mode.handle) ||
		p.mode.key() != "" || getText(p.mode.handle) != a.uiText(uiKeepColors) || a.export != defaults || len(a.choices) != 0 ||
		!slices.Equal(p.mode.keys, []string{"", "k", "rich_black", "k_cmyk"}) || !slices.Equal(p.mode.control.icons, []string{"i-color_profile", "i-convert_gray", "i-convert_k", "i-convert_k"}) {
		t.Fatal("no-device target", a.dpi, a.uiLocale, d.pdf.active, d.previewSideCount(), p.mode.key(), getText(p.mode.handle))
	}
	if !visible(d.properties) || getText(d.properties) != a.uiText("win32.PrintPDF.Reload") {
		t.Fatal("retry list")
	}
	d.listLoading = true
	d.listResult <- printPrinterListResult{choices: []printerChoice{{"Microsoft Print to PDF", true}}}
	a.pollPrintPrinterList(d)
	if !d.pdf.active || d.session != nil || visible(d.properties) || printComboItemText(d.printerCombo, 0) != a.uiText("win32.PrintPDF.Target") {
		t.Fatal("late printer takeover")
	}
	if printComboItemText(d.printerCombo, 1) == "" {
		t.Fatal("missing system queue")
	}
	start := d.generation
	// The same handlers used by the conversion popup may only affect its own instance.
	change := func(choice pdfColorChoice, key string) {
		choice.selectKey(key)
		if !p.handleCommand(h, choice.control.notification, 1, func() { a.layoutPrintSettings(d) }) {
			t.Fatal("mode")
		}
	}
	change(p.mode, "k")
	change(p.gray, "custom")
	if !visible(p.grayFile.browse) || visible(p.target.handle) || !visible(p.raster) || visible(p.repair) {
		t.Fatal("conditional rows")
	}
	command(printPDFRaster, 0, p.raster)
	if !visible(p.repair) || !h.checked(p.raster) || bounds(p.repair).bottom > bounds(d.scopeButtons[0]).top {
		t.Fatal("repair layout")
	}
	change(p.mode, "k_cmyk")
	if !visible(p.target.handle) || visible(p.repair) || h.checked(p.raster) || a.export != defaults || d.generation != start {
		t.Fatal("leaked preference or consent")
	}
	command(idPropertyFirst, 0, p.header)
	if visible(p.mode.handle) || !visible(p.header) {
		t.Fatal("collapse")
	}
	command(idPropertyFirst, 0, p.header)
	if !visible(p.target.handle) {
		t.Fatal("expand")
	}
	sendMessage.Call(d.paperControls.paper, 0x014e, 1, 0)
	command(previewPrintPaper, 1, d.paperControls.paper)
	command(previewPrintLandscape, 0, d.paperControls.landscape)
	command(previewPrintNUpFirst+2, 0, d.nupControls.buttons[2])
	if d.previewSideCount() != 2 || d.pdf.layout.format != 1 || !d.pdf.layout.landscape || d.nupCount() != 4 {
		t.Fatal("A3 landscape 4-up")
	}
	setText(d.nupControls.gapEdit[0], "900")
	command(previewPrintGapX, 0x300, d.nupControls.gapEdit[0])
	if d.rangeError != errPrintPDFGaps || d.previewSideCount() != 0 {
		t.Fatal("oversized gap", d.rangeError)
	}
	command(previewPrintGapReset, 0, d.nupControls.gapReset)
	command(previewPrintContentNotes, 0, d.contentControls.notes)
	batch, reqs, ok := d.previewRequests()
	if !ok || len(batch) != 4 || len(reqs) != 4 {
		t.Fatal("render batch")
	}
	for i, r := range reqs {
		v := r.View
		if r.Action != "print_page" || r.Output != "" || r.Export != nil || r.ColorMode != "" || v.Page != d.pages[i].number ||
			v.Rotation != d.pages[i].rotation || v.Box != "crop" || !v.PrintContent.Forms || !v.PrintContent.Notes || v.ProofProfile != "" || len(v.HidePlates) != 0 {
			t.Fatal("wrong render request", i)
		}
	}
	command(previewPrintNext, 0, d.next)
	if side, ok := d.previewSide(); !ok || side.cells != 1 || d.index != 1 {
		t.Fatal("last side")
	}
	command(previewPrintZoomIn, 0, d.zoomControls.plus)
	if d.viewport.zoom != 125 {
		t.Fatal("zoom")
	}
	// Inject a complete sample raster. Even a ready PDF never submits.
	d.result <- printPreviewResult{generation: d.generation, bitmaps: []*printBitmap{{width: 1, height: 1, pixels: []byte{0, 0, 0, 255}}}}
	a.pollPrintPreview(d)
	if !d.previewReady() || d.previewCanSubmit() {
		t.Fatal("submission guard")
	}
	command(previewPrintOK, 0, d.print)
	checkPrintPDFCanvas(t, a, d)
	d.running = true
	command(previewPrintScaleActual, 0, d.scaleControls.buttons[printScaleActual])
	if d.nupCount() != 1 || d.scaleSettings.mode != printScaleActual {
		t.Fatal("exit N-up")
	}
	setText(d.rangeEdit, "1,3")
	command(previewPrintRange, 0x300, d.rangeEdit)
	if d.previewSideCount() != 2 {
		t.Fatal("custom range")
	}
	// Simulate a previously prepared queue without constructing a DC.
	system := &printSession{metrics: printPaperMetrics{2550, 3300, 25, 25, 2500, 3250, 300, 300},
		req: request{View: &viewRequest{PrintContent: &opts}}, sidePlan: printNUpPlan{columns: 1, rows: 1}}
	d.pdf.device, d.pdf.deviceIndex = system, 0
	sendMessage.Call(d.printerCombo, 0x014e, 1, 0)
	command(previewPrintPrinter, 1, d.printerCombo)
	if d.pdf.active || d.session != system || d.printerIndex != 0 || !visible(d.print) || getText(d.print) != a.uiText("win32.PrintDialog.SavePDF") ||
		visible(p.mode.handle) || !visible(d.paperControls.source) || !visible(d.copyControls.edit) || d.scope != printScopeAll ||
		d.scaleSettings.mode != printScaleFit || d.printContent.Notes || d.previewSideCount() != 5 {
		t.Fatal("system restore", d.rangeError)
	}
	sendMessage.Call(d.printerCombo, 0x014e, 0, 0)
	command(previewPrintPrinter, 1, d.printerCombo)
	if d.session != nil || d.pdf.device != system || d.previewSideCount() != 2 || d.scaleSettings.mode != printScaleActual ||
		p.mode.key() != "k_cmyk" || !d.printContent.Notes || d.rangeText != "1,3" || d.previewCanSubmit() {
		t.Fatal("PDF restore")
	}
	d.pdf.geometry[2] = readerPageGeometry{}
	a.applyPrintRange(d)
	if d.rangeError != errPrintPDFGeometry || d.previewSideCount() != 0 || d.previewReady() {
		t.Fatal("missing source geometry")
	}
}

func checkPrintPDFCanvas(t *testing.T, a *app, d *printPreviewDialog) {
	t.Helper()
	screen, _, _ := user32.NewProc("GetDC").Call(0)
	defer user32.NewProc("ReleaseDC").Call(0, screen)
	dc, _, _ := gdi32.NewProc("CreateCompatibleDC").Call(screen)
	defer gdi32.NewProc("DeleteDC").Call(dc)
	bmp, _, _ := gdi32.NewProc("CreateCompatibleBitmap").Call(screen, uintptr(d.canvas.right), uintptr(d.canvas.bottom))
	if bmp == 0 || dc == 0 {
		t.Fatal("off-screen canvas")
	}
	defer gdiDelete.Call(bmp)
	old, _, _ := gdiSelect.Call(dc, bmp)
	defer gdiSelect.Call(dc, old)
	a.paintPrintPreview(dc, d)
	tr, ok := d.viewport.transform(d.previewMetrics(), d.previewCanvasRect(), float64(a.scale(12)))
	if !ok {
		t.Fatal("transform")
	}
	// The last 4-up sheet has only its top left slot filled. Read the
	// centers of adjacent cells, independent of the screen projection code.
	pixel := func(frac float64) uintptr {
		value, _, _ := gdi32.NewProc("GetPixel").Call(dc, uintptr(tr.left+tr.width*frac), uintptr(tr.top+tr.height/4))
		return value
	}
	if pixel(.25) != 0 || pixel(.75) != 0xffffff {
		t.Fatalf("PDF sheet paint %x / %x", pixel(.25), pixel(.75))
	}
}
