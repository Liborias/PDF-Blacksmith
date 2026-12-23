package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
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
	d.req.Input = filepath.Join(t.TempDir(), "working.pdf")
	if err := os.WriteFile(d.req.Input, []byte("working snapshot for digest"), 0600); err != nil {
		t.Fatal(err)
	}
	d.original, err = os.Stat(d.req.Input)
	if err != nil {
		t.Fatal(err)
	}
	v := &documentView{}
	v.draft, v.draftInfo = d.req.Input, d.original
	a.view = v
	defer a.releasePrintSettingsViewport(d)
	defer a.releasePrintDialogTooltips(d)
	d.pdf.geometry = make([]readerPageGeometry, 5)
	for i, source := range []int{4, 5, 3, 2, 1} {
		page, g := printPDFSample(source, 90, i*90%360, 1.5, [4]float64{-11, 30, 389, 610})
		v.order = append(v.order, source)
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
		!visible(d.print) || printPDFEnabled(d.print) || visible(d.copyControls.edit) || visible(d.paperControls.source) || !visible(p.mode.handle) ||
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
	reject := func(reason string) {
		t.Helper()
		if _, _, err := a.capturePrintPDF(d); err == nil {
			t.Fatal("accepted", reason)
		}
	}
	startJob := func() *printPDFPreparation {
		t.Helper()
		job, err := a.preparePrintPDF(d)
		if err != nil {
			t.Fatal("prepare", err)
		}
		return job
	}
	finish := func(job *printPDFPreparation, stale bool) []byte {
		t.Helper()
		select {
		case <-job.done:
		case <-time.After(10 * time.Second):
			t.Fatal("worker timeout")
		}
		data, err, complete := a.pollPrintPDFPreparation(job)
		if !complete || (stale && (err != errPrintPDFVersion || data != nil)) ||
			(!stale && (err != nil || len(data) == 0)) {
			t.Fatal("completion", stale, complete, err)
		}
		if _, _, again := a.pollPrintPDFPreparation(job); again {
			t.Fatal("duplicate completion")
		}
		return data
	}
	capture := func(mode string) printPDFRequestV1 {
		t.Helper()
		data := finish(startJob(), false)
		var r printPDFRequestV1
		if err := json.Unmarshal(data, &r); err != nil || r.Conversion.Mode != mode ||
			r.Version != 1 || r.Forms != d.printContent.Forms || r.Notes != d.printContent.Notes ||
			len(r.Sheets) != 2 || len(r.Sheets[1]) != 1 || d.previewCanSubmit() {
			t.Fatalf("%s: %v %s", mode, err, data)
		}
		return r
	}
	confirmed := false
	ready := func() {
		t.Helper()
		side, ok := d.previewSide()
		if !ok {
			t.Fatal("no current sheet")
		}
		bitmaps := make([]*printBitmap, side.cells)
		for i := range bitmaps {
			bitmaps[i] = &printBitmap{width: 1, height: 1, pixels: []byte{0, 0, 0, 255}}
		}
		d.result <- printPreviewResult{generation: d.generation, planV1: confirmed, bitmaps: bitmaps}
		a.pollPrintPreview(d)
	}
	a.view = nil
	reject("closed document")
	a.view = v
	reject("custom gray without ICC")
	change(p.gray, "gamma22")
	change(p.target, "fogra39")
	if d.printPDFPlanReady() || !d.previewReady() || printPDFEnabled(d.print) ||
		getText(d.capabilityStatus) != a.uiText("win32.PrintPDF.PreviewOnly") {
		t.Fatal("legacy preview")
	}
	confirmed = true
	ready()
	if !d.printPDFPlanReady() || d.previewCanSubmit() || !visible(d.print) || !printPDFEnabled(d.print) ||
		getText(d.print) != a.uiText("win32.PrintDialog.SavePDF") || getText(d.capabilityStatus) != a.uiText("win32.PrintPDF.Content") {
		t.Fatal("only internal PDF save may be enabled")
	}
	if symbol, _, _ := a.printDialogActionSymbol(d, d.print); symbol != "i-save" {
		t.Fatal("missing save icon")
	}
	d.planV1Generation--
	if d.printPDFPlanReady() {
		t.Fatal("stale capability")
	}
	d.planV1Generation++
	confirmed = false
	ready()
	if d.printPDFPlanReady() || !d.previewReady() {
		t.Fatal("support leaked into unknown response")
	}
	confirmed = true
	ready()
	testPrintPDFProbe(t, a, d, change)
	testPrintPDFSave(t, a, d)
	k := capture("k_cmyk")
	if k.Conversion.KProfile != "fogra39" || k.Conversion.GrayProfile != "gamma22" ||
		k.Conversion.AllowRaster || k.Conversion.RepairDPI != 0 || !k.Forms || !k.Notes ||
		len(k.Sheets[0]) != 4 || k.Sheets[1][0].Page != 1 {
		t.Fatal("K output", k)
	}
	canceled := startJob()
	d.cancelPrintPDFPreparation()
	d.cancelPrintPDFPreparation()
	finish(canceled, true)
	closed := startJob()
	activePrintPreview = nil
	finish(closed, true)
	activePrintPreview = d
	oldColor := startJob()
	change(p.mode, "k")
	finish(oldColor, true)
	command(printPDFRaster, 0, p.raster)
	gray := capture("gray").Conversion
	if !gray.AllowRaster || gray.RepairDPI == 0 || gray.KProfile != "" || gray.ProofDPI == 0 {
		t.Fatal("gray consent", gray)
	}
	for _, mode := range []string{"rich_black", ""} {
		change(p.mode, mode)
		if mode == "" {
			mode = "unchanged"
		}
		if c := capture(mode).Conversion; c != (printPDFConversion{Mode: mode}) {
			t.Fatal("inactive settings", c)
		}
	}
	change(p.mode, "k")
	if c := capture("gray").Conversion; c.AllowRaster || c.RepairDPI != 0 {
		t.Fatal("restored raster consent", c)
	}
	change(p.mode, "k_cmyk")
	oldContent := startJob()
	before := d.generation
	d.running = true
	command(previewPrintContentForms, 0, d.contentControls.forms)
	if d.generation == before || d.previewReady() || d.printContent.Forms {
		t.Fatal("content did not invalidate preview")
	}
	d.running = false
	reject("missing refreshed preview")
	ready()
	finish(oldContent, true)
	if r := capture("k_cmyk"); r.Forms || !r.Notes || !k.Forms {
		t.Fatal("content snapshot")
	}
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
	ready()
	oldTarget := startJob()
	d.running = true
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
	finish(oldTarget, true)
	reject("system printer")
	if d.printPDFPlanReady() {
		t.Fatal("system target accepted PDF capability")
	}
	// A normal Windows queue must still submit a one-up printer plan,
	// with no PDF save action or internal destination.
	d.printers[0].name = "Office printer"
	ready()
	if !d.previewCanSubmit() || a.printPDFCanSave(d) || !printPDFEnabled(d.print) || getText(d.print)!=a.uiText(uiPrint) {
		t.Fatal("system print unavailable", d.rangeError)
	}
	if symbol,_,_:=a.printDialogActionSymbol(d,d.print); symbol!="i-print" {t.Fatal("wrong printer icon")}
	if _,reqs,ok:=d.previewRequests(); !ok||len(reqs)!=1||len(reqs[0].PrintPlan)!=0||reqs[0].Output!="" {t.Fatal("PDF plan leaked to driver")}
	d.running=true
	sendMessage.Call(d.printerCombo, 0x014e, 0, 0)
	command(previewPrintPrinter, 1, d.printerCombo)
	if d.session != nil || d.pdf.device != system || d.previewSideCount() != 2 || d.scaleSettings.mode != printScaleActual ||
		p.mode.key() != "k_cmyk" || !d.printContent.Notes || d.rangeText != "1,3" || d.previewCanSubmit() {
		t.Fatal("PDF restore")
	}
	ready()
	if r := capture("k_cmyk"); r.Forms || !r.Notes || len(r.Sheets[0]) != 1 ||
		r.Sheets[0][0].Page != 4 || r.Sheets[1][0].Page != 3 || r.Conversion != k.Conversion {
		t.Fatal("restored request", r)
	}
	d.running = true
	d.pdf.geometry[2] = readerPageGeometry{}
	a.applyPrintRange(d)
	if d.rangeError != errPrintPDFGeometry || d.previewSideCount() != 0 || d.previewReady() {
		t.Fatal("missing source geometry")
	}
	reject("invalid geometry")
	if engine := os.Getenv("BLACKSMITH_TEST_C5"); engine != "" && a.dpi == 96 && a.uiLocale == uiCzech {
		testPrintPDFEngine(t, a, d, engine)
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

func TestPrintNUpPDFSupport(t *testing.T) {
	for _, raw := range []string{"1", "2", "0", "-1", "null", "true", "1.0", `"1"`, "{}", "[]", ""} {
		var v viewResponse
		if raw != "" {
			if err := json.Unmarshal([]byte(`{"print_plan_version":`+raw+`}`), &v); err != nil {
				t.Fatal(err)
			}
		}
		var batch printPDFSupport
		batch.observe(&v)
		if batch.confirmed(2) || batch.confirmed(0) {
			t.Fatal("incomplete batch")
		}
		batch.observe(&viewResponse{PrintPlanVersion: json.RawMessage("1")})
		if batch.confirmed(2) != (raw == "1") {
			t.Fatal("mixed versions", raw)
		}
	}
}

func TestPrintNUpPDFSuggestion(t *testing.T) {
	dir := t.TempDir()
	work := t.TempDir()
	v := &documentView{}
	a := &app{view: v, workDir: work}
	v.path = filepath.Join(dir, "Žlutý.katalog.PDF")
	v.draft = filepath.Join(work, "private-123.pdf")
	check := func(mode, initial, want string) {
		t.Helper()
		got, err := a.suggestPrintPDF(mode, initial)
		if err != nil || got != want {
			t.Fatalf("%q: got %q, want %q (%v)", mode, got, want, err)
		}
	}
	for mode, suffix := range map[string]string{
		"": "", "unchanged": "", "gray": "-Gray", "rich_black": "-cista-cerna", "k_cmyk": "-K-CMYK",
	} {
		check(mode, work, filepath.Join(dir, "Žlutý.katalog-Tisk"+suffix+".pdf"))
	}
	first := filepath.Join(dir, "Žlutý.katalog-Tisk.pdf")
	if err := os.WriteFile(first, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	second := filepath.Join(dir, "Žlutý.katalog-Tisk (2).pdf")
	if err := os.Mkdir(second, 0700); err != nil {
		t.Fatal(err)
	}
	tab := &documentTab{}
	tab.content.path = filepath.Join(dir, "Žlutý.katalog-Tisk (3).PDF")
	tab.content.draft = filepath.Join(dir, "Žlutý.katalog-Tisk (4).pdf")
	a.tabs = []*documentTab{tab}
	check("", "", filepath.Join(dir, "Žlutý.katalog-Tisk (5).pdf"))
	if data, err := os.ReadFile(first); err != nil || string(data) != "keep" {
		t.Fatal("changed existing output")
	}
	v.path = ""
	check("", "", "Dokument-Tisk.pdf")
	check("gray", dir, filepath.Join(dir, "Dokument-Tisk-Gray.pdf"))
	v.path = v.draft
	check("", dir, filepath.Join(dir, "Dokument-Tisk.pdf"))
	if got, err := a.suggestPrintPDF("", work); err == nil || got != "" {
		t.Fatal("private directory")
	}
	if got, err := a.suggestPrintPDF("unknown", dir); err == nil || got != "" {
		t.Fatal("unknown conversion")
	}
}

func TestPrintNUpPDFManualDestination(t *testing.T) {
	dir := t.TempDir()
	file := func(name string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	v := &documentView{}
	v.path, v.draft = file("original.pdf"), file("working.pdf")
	other := &documentTab{}
	other.content.path, other.content.draft = file("other.pdf"), file("draft.pdf")
	a := &app{view: v, tabs: []*documentTab{other}, workDir: t.TempDir()}
	reject := func(path string) {
		t.Helper()
		if _, err := a.inspectPrintPDFDestination(path); err == nil {
			t.Fatal("accepted protected path", path)
		}
	}
	for i, path := range []string{v.path, v.draft, other.content.path, other.content.draft} {
		reject(path)
		alias := filepath.Join(dir, fmt.Sprintf("alias-%d.pdf", i))
		if err := os.Link(path, alias); err != nil {
			t.Fatal(err)
		}
		reject(alias)
	}
	reject(filepath.Join(a.workDir, "new.pdf"))
	reject(filepath.Join(dir, "bad.txt"))
	reject("relative.pdf")
	selectPath := func(path string) printPDFDestination {
		t.Helper()
		d, err := a.inspectPrintPDFDestination(path)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	noPrompt := func(string) bool { t.Fatal("unexpected confirmation"); return true }
	fresh := selectPath(filepath.Join(dir, "fresh.pdf"))
	if got, err := a.confirmPrintPDFDestination(fresh, false, noPrompt); err != nil || got != fresh.target.path {
		t.Fatal(got, err)
	}
	file("fresh.pdf")
	if got, err := a.confirmPrintPDFDestination(fresh, false, noPrompt); err == nil || got != "" {
		t.Fatal("new file appeared")
	}
	copyPath := file("copy.pdf")
	d := selectPath(copyPath)
	if _, err := a.confirmPrintPDFDestination(d, false, noPrompt); err == nil {
		t.Fatal("probe mismatch")
	}
	for _, ask := range []func(string) bool{nil, func(string) bool { return false }} {
		if got, err := a.confirmPrintPDFDestination(d, true, ask); err != context.Canceled || got != "" {
			t.Fatal("missing consent", err)
		}
	}
	calls := 0
	if got, err := a.confirmPrintPDFDestination(d, true, func(path string) bool {
		calls++
		return path == d.target.path
	}); err != nil || got != d.target.path || calls != 1 {
		t.Fatal("confirmation", got, err, calls)
	}
	if got, err := a.confirmPrintPDFDestination(d, true, func(string) bool {
		other.content.path = copyPath
		return true
	}); err == nil || got != "" {
		t.Fatal("opened while confirming")
	}
	other.content.path = ""
	if got, err := a.confirmPrintPDFDestination(d, true, func(string) bool {
		if err := os.Rename(copyPath, filepath.Join(dir, "moved.pdf")); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(v.path, copyPath); err != nil {
			t.Fatal(err)
		}
		return true
	}); err == nil || got != "" {
		t.Fatal("replaced with original alias")
	}
	if data, err := os.ReadFile(v.path); err != nil || string(data) != "original.pdf" {
		t.Fatal("original changed")
	}
}

func testPrintPDFProbe(t *testing.T, a *app, d *printPreviewDialog, change func(pdfColorChoice, string)) {
	t.Helper()
	initialDir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(initialDir, "copy.pdf")
	if err := os.WriteFile(output, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	// No worker should start for a canceled, stale or protected selection.
	rejectPick := func(name, path string, dialogErr, wantErr error, during func()) {
		t.Helper()
		serial, picks := a.exportProbeSerial, 0
		probe, err := a.startPrintPDFProbe(d, initialDir, func(owner uintptr, suggestion string) (string, error) {
			picks++
			if during != nil {
				during()
			}
			return path, dialogErr
		}, func(context.Context, request) response { return operationError("unexpected probe") })
		if err != wantErr || picks != 1 || probe != nil || d.pdfProbe != nil || a.exportProbeSerial != serial {
			t.Fatal(name, "unexpected target selection result", err, picks)
		}
	}
	rejectPick("cancel", "", nil, context.Canceled, nil)
	dialogErr := fmt.Errorf("picker failed")
	rejectPick("picker error", output, dialogErr, dialogErr, nil)
	rejectPick("working source", d.req.Input, nil, errPrintOutputConflict, nil)
	originalView := a.view
	rejectPick("document switch", output, nil, errPrintPDFVersion, func() {
		a.view = &documentView{documentContent: originalView.documentContent}
	})
	a.view = originalView
	rejectPick("conversion change", output, nil, errPrintPDFVersion, func() {
		change(d.pdf.colors.mode, "rich_black")
	})
	change(d.pdf.colors.mode, "k_cmyk")

	snapshot := func(path string) json.RawMessage {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		raw, _ := json.Marshal(map[string]any{"version": 1, "path": path, "parent": []string{"1","2"},
			"state": []string{"1","2","3","4","5","6"}, "sha256": fmt.Sprintf("%x", sha256.Sum256(data))})
		return raw
	}
	start := func(fault string) *printPDFProbe {
		t.Helper()
		p, err := a.startPrintPDFProbe(d, initialDir, func(owner uintptr, suggestion string) (string, error) {
			if owner != d.hwnd || suggestion != filepath.Join(initialDir, "Dokument-Tisk-K-CMYK.pdf") {
				t.Fatal("untitled print target", owner, suggestion)
			}
			return output, nil
		}, func(ctx context.Context, req request) response {
			if req.Action != "export_target_probe" || req.Output != output || req.PDFPassword != "" ||
				req.Input != req.ReplaceDocument || fault == "engine" {
				return operationError("probe")
			}
			target, source := snapshot(req.Output), snapshot(req.Input)
			switch fault {
			case "path":
				target = source
			case "source":
				source = target
			case "digest":
				var fields map[string]any
				json.Unmarshal(source, &fields)
				fields["sha256"] = fmt.Sprintf("%064d", 0)
				source, _ = json.Marshal(fields)
			}
			sources, _ := json.Marshal([]json.RawMessage{source})
			return response{Status: "ok", View: &viewResponse{ExportTarget: target, ExportSources: sources}}
		})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	calls := 0
	var onConfirm func()
	finish := func(p *printPDFProbe, accept bool) (printPDFVerified, error) {
		t.Helper()
		until := time.Now().Add(10*time.Second)
		for {
			got, err := a.finishPrintPDFProbe(d, p, func(path string) bool {
				calls++
				if onConfirm != nil {
					onConfirm()
				}
				return accept && path == p.key.Destination
			})
			if err != errPrintPDFPending {
				return got, err
			}
			if time.Now().After(until) {
				t.Fatal("probe timeout")
			}
			time.Sleep(time.Millisecond)
		}
	}
	for _, fault := range []string{"engine", "path", "source", "digest"} {
		if got, err := finish(start(fault), true); err == nil || got.path != "" || calls != 0 {
			t.Fatal("accepted invalid probe", fault)
		}
	}
	old := start("")
	next := start("")
	if _, err := finish(old, true); err == nil || calls != 0 {
		t.Fatal("late reply")
	}
	if _, err := finish(next, false); err != context.Canceled || calls != 1 {
		t.Fatal("declined", err)
	}
	p := start("")
	got, err := finish(p, true)
	if err != nil || got.path != p.key.Destination || !got.approval.Overwrite ||
		len(got.plan) == 0 || len(got.sources) == 0 || calls != 2 {
		t.Fatal("approval", err, calls)
	}
	checkPreparedPrintPDF(t, got, p)
	precision := got.prepared
	precision.PrintPlan = json.RawMessage(`{"n":9007199254740993}`)
	wire, marshalErr := json.Marshal(precision)
	if marshalErr != nil || !bytes.Contains(wire, precision.PrintPlan) {
		t.Fatal("snapshot precision lost")
	}
	if _, err := finish(p, true); err == nil || calls != 2 {
		t.Fatal("duplicate prompt")
	}

	// Simulate modal reentry after validation but before approval returns.
	savedPassword := d.req.PDFPassword
	const marker = "C5-test-only-29522"
	d.req.PDFPassword = marker
	onConfirm = func() { d.req.PDFPassword = marker + "-changed" }
	rejected, rejectErr := finish(start(""), true)
	onConfirm = nil
	if rejectErr != errPrintPDFVersion || calls != 3 || rejected.path != "" ||
		rejected.prepared.Action != "" || rejected.prepared.PDFPassword != "" ||
		len(rejected.prepared.PrintPlan) != 0 || d.pdfProbe != nil {
		t.Fatal("password change did not invalidate approval")
	}

	d.req.PDFPassword = marker
	stable := start("")
	verified, verifyErr := finish(stable, true)
	d.req.PDFPassword = savedPassword
	if verifyErr != nil || calls != 4 {
		t.Fatal("fresh approval after password change failed")
	}
	checkPreparedPrintPDF(t, verified, stable)
	beforeWire, encodeErr := json.Marshal(verified.prepared)
	var envelope struct {
		Password string `json:"pdf_password"`
	}
	if encodeErr != nil || json.Unmarshal(beforeWire, &envelope) != nil ||
		envelope.Password != marker || bytes.Count(beforeWire, []byte(marker)) != 1 {
		t.Fatal("password must occur only in the outer request")
	}

	// Overwrite the original backing arrays, not just their slice headers.
	for _, raw := range []json.RawMessage{verified.plan, verified.sources, verified.approval.Snapshot} {
		if len(raw) == 0 {
			t.Fatal("missing verified JSON")
		}
		raw[0] = '!'
	}
	afterWire, encodeErr := json.Marshal(verified.prepared)
	if encodeErr != nil || !bytes.Equal(beforeWire, afterWire) {
		t.Fatal("prepared request shares mutable JSON with probe")
	}

	// Change one input inside the modal prompt. Keep the preview generation
	// valid so a stale approval cannot hide behind an unrelated render error.
	checkReentry := func(name string, wantErr error, mutate, restore func()) {
		t.Helper()
		before := calls
		stale := start("")
		onConfirm = mutate
		rejected, err := finish(stale, true)
		onConfirm = nil
		_, _, captureErr := a.capturePrintPDF(d)
		ready := d.printPDFPlanReady() && d.generation == stale.key.Revision
		restore()
		if !ready || captureErr != nil || err != wantErr || calls != before+1 ||
			d.pdfProbe != nil || !reflect.DeepEqual(rejected, printPDFVerified{}) {
			t.Fatal(name, "stale approval", err, captureErr, calls-before)
		}
		if again, err := finish(stale, true); err != errPrintPDFVersion ||
			!reflect.DeepEqual(again, printPDFVerified{}) || calls != before+1 {
			t.Fatal(name, "restoring state revived an old approval")
		}
		retry := start("")
		fresh, err := finish(retry, true)
		if err != nil || calls != before+2 || d.pdfProbe != nil ||
			!bytes.Equal(fresh.prepared.PrintPlan, got.prepared.PrintPlan) {
			t.Fatal(name, "fresh approval", err, calls-before)
		}
		checkPreparedPrintPDF(t, fresh, retry)
	}
	// Reopening the same file must not carry approval into another view or tab.
	view, tab := a.view, a.activeTab
	checkReentry("document", errPrintOutputChanged,
		func() { a.view = &documentView{documentContent: view.documentContent} },
		func() { a.view = view })
	checkReentry("tab", errPrintOutputChanged,
		func() { a.activeTab = &documentTab{content: view.documentContent} },
		func() { a.activeTab = tab })
	order := slices.Clone(view.order)
	checkReentry("order", errPrintPDFVersion,
		func() { view.order[0],view.order[1] = view.order[1],view.order[0] },
		func() { view.order = order })
	content := d.printContent
	setContent := func(c printContentOptions) {
		d.printContent = c
		*d.req.View.PrintContent = c
	}
	checkReentry("notes", errPrintPDFVersion,
		func() { setContent(printContentOptions{Forms: content.Forms, Notes: !content.Notes}) },
		func() { setContent(content) })
	mode := d.pdf.colors.mode
	originalMode := mode.key()
	checkReentry("conversion", errPrintPDFVersion,
		func() { change(mode, "rich_black") },
		func() { change(mode, originalMode) })
	if data, err := os.ReadFile(output); err != nil || string(data) != "existing" {
		t.Fatal("approval modified the output file", err)
	}

	// Exercise the real read-only Python transaction once per test run.
	// Keep the Win32 controls on the existing locked thread.
	if a.dpi != 96 || a.uiLocale != uiCzech {
		return
	}
	python, err := exec.LookPath("python")
	if err != nil {
		python, err = exec.LookPath("python3")
	}
	if err != nil {
		if os.Getenv("GITHUB_ACTIONS") == "true" {
			t.Fatal(err)
		}
		t.Log("Python unavailable: omitted cross-language probe cases")
		return
	}
	fixture, err := os.ReadFile("testdata/print_pdf_v1/source.pdf")
	if err != nil {
		t.Fatal(err)
	}
	draft := bytes.Replace(fixture, []byte("(5) Tj"), []byte("(9) Tj"), 1)
	if bytes.Equal(fixture, draft) {
		t.Fatal("working revision must differ")
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	write := func(name string, data []byte) (string, os.FileInfo) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		return path, info
	}
	v := a.view
	oldPath, oldInfo, oldDraft, oldDraftInfo := v.path, v.original, v.draft, v.draftInfo
	oldInput, oldOriginal := d.req.Input, d.original
	defer func() {
		v.path, v.original, v.draft, v.draftInfo = oldPath, oldInfo, oldDraft, oldDraftInfo
		d.req.Input, d.original = oldInput, oldOriginal
	}()
	v.path, v.original = write("Původní katalog.pdf", fixture)
	v.draft, v.draftInfo = write("Pracovní kopie.pdf", draft)
	d.req.Input, d.original = v.draft, v.draftInfo
	existing, _ := write("Výstup.pdf", fixture)
	fresh := filepath.Join(dir, "Nový výstup.pdf")
	const script = `
import json, sys
from export_target_probe import probe_export_transaction
request = json.load(sys.stdin.buffer)
result = probe_export_transaction(request)
print(json.dumps({"status": "ok", "message": "", "view": result}))
`
	for _, tc := range []struct {
		path string
		exists, reverse bool
	}{{fresh, false, false}, {existing, true, false}, {existing, true, true}} {
		before := calls
		probe, err := a.startPrintPDFProbe(d, initialDir, func(owner uintptr, suggestion string) (string, error) {
			if owner != d.hwnd || suggestion != filepath.Join(dir, "Původní katalog-Tisk-K-CMYK.pdf") {
				t.Fatal("expected the original document name", owner, suggestion)
			}
			return tc.path, nil
		}, func(ctx context.Context, req request) response {
			if req.Action != "export_target_probe" || req.Output != tc.path || len(req.PrintPlan) != 0 {
				return operationError("unexpected picker request")
			}
			raw, err := json.Marshal(req)
			if err != nil {
				return operationError(err.Error())
			}
			cmd := exec.CommandContext(ctx, python, "-B", "-c", script)
			cmd.Stdin = bytes.NewReader(raw)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Logf("Python probe: %v %s", err, out)
				return operationError("probe failed")
			}
			var reply response
			if err := json.Unmarshal(out, &reply); err != nil || reply.View == nil {
				return operationError("invalid response")
			}
			if tc.reverse {
				var items []json.RawMessage
				if json.Unmarshal(reply.View.ExportSources, &items) != nil || len(items) != 2 {
					return operationError("missing identities")
				}
				slices.Reverse(items)
				reply.View.ExportSources, _ = json.Marshal(items)
			}
			return reply
		})
		if err != nil {
			t.Fatal(err)
		}
		got, err := finish(probe, true)
		if tc.reverse {
			if err != errPrintPDFVersion || calls != before || got.path != "" || len(got.plan) != 0 {
				t.Fatal("reversed sources", err, calls-before)
			}
			continue
		}
		wantCalls := 0
		if tc.exists {
			wantCalls = 1
		}
		if err != nil || got.path != probe.key.Destination || got.approval.Overwrite != tc.exists ||
			calls-before != wantCalls {
			t.Fatal("Python probe", tc, err, calls-before)
		}
		checkPreparedPrintPDF(t, got, probe)
		var sources []struct{ Path, SHA256 string }
		if json.Unmarshal(got.sources, &sources) != nil || len(sources) != 2 ||
			sources[0].Path != v.draft || sources[1].Path != v.path ||
			sources[0].SHA256 != fmt.Sprintf("%x", sha256.Sum256(draft)) ||
			sources[1].SHA256 != fmt.Sprintf("%x", sha256.Sum256(fixture)) {
			t.Fatal("source order or digest", sources)
		}
	}
	if _, err := os.Lstat(fresh); !os.IsNotExist(err) {
		t.Fatal("probe created output", err)
	}
	for path, want := range map[string][]byte{v.path: fixture, v.draft: draft, existing: fixture} {
		if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, want) {
			t.Fatal("probe modified file", path, err)
		}
	}
}

func checkPreparedPrintPDF(t *testing.T, got printPDFVerified, p *printPDFProbe) {
	t.Helper()
	r := got.prepared
	if r.Action != "print_pdf" || r.Input != p.key.Source || r.ReplaceDocument != p.key.Original ||
		r.Output != got.path || r.Overwrite != got.approval.Overwrite || r.PDFPassword != p.password {
		t.Fatal("C5 transaction mismatch")
	}
	data, err := json.Marshal(r)
	var fields map[string]json.RawMessage
	if err != nil || json.Unmarshal(data, &fields) != nil {
		t.Fatal("invalid C5 request")
	}
	for name, raw := range map[string]json.RawMessage{
		"print_plan": got.plan, "export_sources": got.sources, "export_target": got.approval.Snapshot,
	} {
		want, err := json.Marshal(raw)
		if err != nil || !bytes.Equal(fields[name], want) {
			t.Fatal("C5 JSON mismatch", name)
		}
		delete(fields, name)
	}
	for _, name := range []string{"action", "input", "output", "replace_document"} {
		if len(fields[name]) == 0 { t.Fatal("missing", name) }
		delete(fields, name)
	}
	if r.Overwrite { delete(fields, "overwrite") }
	if r.PDFPassword != "" { delete(fields, "pdf_password") }
	for name := range fields { t.Fatal("unexpected C5 option", name) }
}
