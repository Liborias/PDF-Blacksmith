package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"unsafe"
)

// Exercise all four conversion panels on the Win32 UI thread. No PDF engine,
// printer, file picker, user preferences or visible desktop is required.
func TestExportContextHelpLocalizationPDFPanels(t *testing.T) {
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
	var catalog []profileChoice
	if json.Unmarshal(printCatalog, &catalog) != nil || json.Unmarshal(exportCatalog, &a.exportPresets) != nil {
		t.Fatal("catalog")
	}
	a.view = newDocumentView(a)
	a.view.order = []int{1, 2, 3}
	a.beginPanel(idProofTab)
	a.view.buildProofPanel(catalog)
	a.beginPanel(idExportTab)
	a.buildExportPanel(catalog)
	a.beginPanel(idSaveDocumentAs)
	a.saveAs.build(a, catalog)
	e, p, s := &a.exportColors, &a.proofColors, &a.saveAs.colors
	d := &printPreviewDialog{hwnd: h, settingsContent: h}
	if !a.buildPrintPDFPanel(d) {
		t.Fatal("print conversion panel")
	}
	printPanel, host := &d.pdf.colors, d.pdf.host
	if !slices.Equal(printPanel.mode.keys, s.mode.keys) || !slices.Equal(printPanel.mode.control.icons, s.mode.control.icons) ||
		!slices.Equal(printPanel.mode.control.names, s.mode.control.names) || printPanel.mode.handle == s.mode.handle {
		t.Fatal("print menu differs")
	}
	if !slices.Equal(s.mode.keys, e.mode.keys[:4]) || s.mode.key() != "" || s.mode.handle == e.mode.handle || s.mode.handle == p.mode.handle {
		t.Fatal("Save As must start with preserve colors and own its controls")
	}
	if !slices.Equal(p.mode.keys, []string{"k", "rich_black", "k_cmyk"}) || !slices.Equal(e.mode.keys[1:4], p.mode.keys) ||
		len(e.mode.keys) != len(catalog)+5 || idProofApply != 142 || p.mode.handle == e.mode.handle {
		t.Fatal("host choices or existing proof command changed")
	}
	if a.propertyIconSymbol(a.runButton) != "i-export" || a.propertyIconSymbol(a.proofApply) != "i-export" {
		t.Fatal("inconsistent output actions")
	}
	for _, locale := range []uiLocale{uiEnglish, uiCzech} {
		a.uiLocale = locale
		a.localizeProperties()
		exportChoice, proofChoice := a.choices[e.mode.handle], a.choices[p.mode.handle]
		saveChoice := a.choices[s.mode.handle]
		if !slices.Equal(saveChoice.names, exportChoice.names[:4]) || !slices.Equal(saveChoice.icons, exportChoice.icons[:4]) ||
			getText(s.mode.handle) != a.uiText(uiKeepColors) || a.uiHelpKeys[s.mode.handle] != a.uiHelpKeys[p.mode.handle] {
			t.Fatal("Save As menu, icons or help diverged", locale)
		}
		if !slices.Equal(exportChoice.names[1:4], proofChoice.names) || !slices.Equal(exportChoice.icons[1:4], proofChoice.icons) ||
			proofChoice.names[0] != a.uiText(uiGrayDevice) || !strings.Contains(getText(e.header), a.uiText("win32.PDFOutput.Title")) {
			t.Fatal("conversion rows diverged", locale)
		}
		for _, panel := range []*pdfConversionPanel{e, p} {
			if getText(panel.mode.handle) != a.uiText(uiGrayDevice) || a.propertyIconSymbol(panel.grayFile.browse) != "i-open_folder" ||
				a.uiHelpKeys[panel.target.handle] != "win32.ExportHelp.KICC" || a.uiHelpKeys[panel.raster] != "win32.ExportHelp.Raster" {
				t.Fatal("preview, icon or help diverged", locale)
			}
			for i, c := range catalog {
				if a.choices[panel.target.handle].names[i] != c.Name {
					t.Fatal("profile name changed")
				}
			}
		}
	}
	// The engine validates ICC bytes. Here only the active file and extension matter.
	profile := filepath.Join(dir, "šedá.ICM")
	if err := os.WriteFile(profile, []byte("path test"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, panel := range []*pdfConversionPanel{e, p, s} {
		setText(panel.grayFile.path, "  \""+profile+"\"  ")
		panel.target.selectKey("fogra39")
	}
	setText(printPanel.grayFile.path, profile)
	printPanel.target.selectKey("fogra39")
	for _, mode := range pdfConversionMenu(false) {
		for _, gray := range grayProfiles {
			for i, dpi := range proofDPIs {
				for _, repair := range []int{0, 300, 600} {
					if repair != 0 && mode.mode != "gray" {
						continue
					}
					printPanel.mode.selectKey(mode.exportKey)
					printPanel.gray.selectKey(gray)
					host.choices[printPanel.proof].selectIndex(i)
					host.choices[printPanel.repair].selectIndex(slices.Index(repairDPIs, repair))
					host.setChecked(printPanel.raster, repair != 0)
					printChoice, ok := printPanel.selection(host, printPanel.state(host))
					if !ok {
						t.Fatal("print choice", mode, gray, dpi, repair)
					}
					var first request
					for _, panel := range []*pdfConversionPanel{e, p, s} {
						tab := idExportTab
						if panel == p {
							tab = idProofTab
						} else if panel == s {
							tab = idSaveDocumentAs
						}
						a.mode = tab
						panel.mode.selectKey(mode.exportKey)
						panel.gray.selectKey(gray)
						chooseCombo(panel.proof, i)
						chooseCombo(panel.repair, slices.Index(repairDPIs, repair))
						a.setChecked(panel.raster, repair != 0)
						state := panel.state(a)
						if choice, ok := panel.selection(a, state); !ok || choice != printChoice {
							t.Fatal("print choice differs", choice, printChoice)
						}
						checkPDFPanelRows(t, a, tab, panel, mode.mode, gray, repair != 0)
						req := request{OpenResult: panel == p, View: &viewRequest{HidePlates: []string{"C"}, ProofProfile: "fogra52", ProofDisplay: "gray"}}
						if panel == e {
							req.View.Pages = []int{3, 1}
						}
						if !panel.apply(a, state, &req) || req.ColorMode != mode.mode || req.Gray != (mode.mode == "gray") ||
							req.AllowRaster != (repair != 0) || req.Profile != "" || req.View.ProofProfile != "" || len(req.View.HidePlates) != 0 ||
							req.View.ProofDisplay != "" || req.OpenResult != (panel == p) || req.Export == nil || req.Export.ProofDPI == 0 || req.Export.RepairDPI == 0 {
							t.Fatalf("invalid request %s %s %d %d: %+v", mode.mode, gray, dpi, repair, req)
						}
						if mode.mode != "rich_black" && (req.GrayProfile != gray || req.Export.ProofDPI != dpi || gray == "custom" && req.GrayCustomICC != profile) ||
							mode.mode == "k_cmyk" && req.KProfile != "fogra39" || repair != 0 && req.Export.RepairDPI != repair {
							t.Fatal("active profile or DPI missing", req)
						}
						if panel == e {
							if !slices.Equal(req.View.Pages, []int{3, 1}) {
								t.Fatal("export scope changed")
							}
							first = req
							first.View.Pages = nil
						} else {
							req.OpenResult = false
							if !reflect.DeepEqual(first, req) {
								t.Fatalf("different requests with same settings: %+v / %+v", first, req)
							}
						}
					}
				}
			}
		}
	}
	checkPDFOutputIsolation(t, a)
	checkSaveAsPanel(t, a, dir)
}

func checkPDFPanelRows(t *testing.T, a *app, tab int, p *pdfConversionPanel, mode, gray string, repair bool) {
	t.Helper()
	grayscale := mode != "rich_black"
	file := grayscale && gray == "custom"
	expected := map[uintptr]bool{p.header: true, p.mode.handle: true, p.gray.handle: grayscale, p.grayLabel: grayscale,
		p.grayFile.path: file, p.grayFile.browse: file, p.grayFile.help: file, p.target.handle: mode == "k_cmyk",
		p.targetLabel: mode == "k_cmyk", p.proof: grayscale, p.proofLabel: grayscale, p.raster: mode == "gray",
		p.repair: repair, p.repairLabel: repair}
	rows := a.visiblePropertyItems(tab)
	for h, want := range expected {
		if h == 0 || slices.ContainsFunc(rows, func(row panelItem) bool { return row.handle == h }) != want {
			t.Fatalf("wrong row %d in %d for %s / %s / %v", h, tab, mode, gray, repair)
		}
	}
	for i, one := range rows {
		if _, ok := expected[one.handle]; !ok {
			continue
		}
		for _, two := range rows[i+1:] {
			if two.y >= one.y+one.height {
				break
			}
			if two.x < one.x+one.width && one.x < two.x+two.width {
				t.Fatalf("overlapping PDF rows %+v / %+v", one, two)
			}
		}
	}
}

func checkPDFOutputIsolation(t *testing.T, a *app) {
	t.Helper()
	e, p := &a.exportColors, &a.proofColors
	a.mode = idProofTab
	p.restore(a, defaults)
	e.restore(a, defaults)
	p.gray.selectKey("custom")
	a.command(idProofGrayProfile, 1)
	setText(p.grayFile.path, "missing.ICC")
	chooseCombo(p.proof, 2)
	a.command(idProofCheckDPI, 1)
	a.command(idProofRaster, 0)
	chooseCombo(p.repair, 0)
	a.command(idProofRepairDPI, 1)
	saved := loadExportOptions()
	if saved.GrayProfile != "custom" || saved.ProofDPI != 300 || saved.RepairDPI != 300 ||
		!a.checked(p.raster) || !strings.Contains(getText(p.raster), "300") ||
		e.gray.key() != "automatic" || a.checked(e.raster) || comboIndex(e.proof) != 1 ||
		comboIndex(e.repair) != 1 || getText(e.grayFile.path) == getText(p.grayFile.path) {
		t.Fatal("lost defaults or shared live controls", saved)
	}
	for _, panel := range []*pdfConversionPanel{p, e} {
		panel.gray.selectKey("custom")
		setText(panel.grayFile.path, "missing.ICC")
		req := request{Action: "transform"}
		if panel.apply(a, panel.state(a), &req) || req.Export != nil {
			t.Fatal("missing Gray ICC accepted")
		}
	}
	p.mode.selectKey("rich_black")
	a.command(idProofColorMode, 1)
	if a.checked(p.raster) || e.mode.key() != "k" {
		t.Fatal("mode switch leaked state")
	}
	if !p.apply(a, p.state(a), &request{}) {
		t.Fatal("inactive profile blocked K100")
	}
	a.mode = idExportTab
	a.applyExportOptions(defaults)
	if p.mode.key() != "rich_black" || p.gray.key() != "custom" {
		t.Fatal("export reset modified proof panel")
	}
	a.command(idRaster, 0)
	if !a.checked(e.raster) {
		t.Fatal("explicit consent missing")
	}
	a.command(idOutline, 0)
	if a.checked(e.raster) || e.state(a).visible.raster {
		t.Fatal("repair allowed with outlines")
	}
	for i, preset := range a.exportPresets {
		if preset.Key == "" {
			continue
		}
		chooseCombo(a.exportFormat, i)
		e.press.selectKey("fogra39")
		s := e.state(a)
		req := request{}
		if !e.apply(a, s, &req) || req.Preset != preset.Key || req.Outline || req.Gray || req.ColorMode != "" || req.AllowRaster ||
			!p.state(a).context.rich || s.visible.gray || s.visible.manual || (req.Profile == "fogra39") != (preset.Profile != "") {
			t.Fatalf("preset or proof mode leak: %s %+v", preset.Key, req)
		}
	}
	chooseCombo(a.exportFormat, 0)
	e.mode.selectKey("custom")
	setText(e.outputFile.path, "missing.icc")
	if e.apply(a, e.state(a), &request{}) {
		t.Fatal("missing CMYK profile accepted")
	}
	e.mode.selectKey("fogra51")
	req := request{}
	if !e.apply(a, e.state(a), &req) || req.Profile != "fogra51" || req.ColorMode != "" || !req.Outline {
		t.Fatal("manual CMYK or outline was lost")
	}
}

func checkSaveAsPanel(t *testing.T, a *app, dir string) {
	t.Helper()
	p, v := &a.saveAs, a.view
	c := &p.colors
	a.tool, a.mode = idFileTab, idSaveDocumentAs
	a.activeTab = &documentTab{}
	a.tabs = []*documentTab{a.activeTab}
	write := func(name string) (string, os.FileInfo) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		return path, info
	}
	a.workDir = filepath.Join(dir, "drafts")
	if err := os.Mkdir(a.workDir, 0700); err != nil {
		t.Fatal(err)
	}
	v.path, v.original = write("original.pdf")
	v.draft, v.draftInfo = write("drafts/working.pdf")
	v.order, v.rotations, v.pageSelection = []int{3, 1}, []int{90, 0, 0}, []int{1}
	v.bookmarks = []pdfBookmark{{Title: "Cíl", Page: 3}}
	v.history = []pageEdit{{order: []int{1, 2, 3}}}
	a.activeTab.redo = []documentContent{{path: v.path}}
	before := &pendingExportProbe{view: v, tab: a.activeTab, content: v.exportContentSnapshot()}
	if !before.matchesSaveAs(a, v.path, v.draft) || !a.safeSaveAsTarget(filepath.Join(dir, "external.pdf")) {
		t.Fatal("valid working copy rejected")
	}
	for _, path := range []string{v.draft, v.path, filepath.Join(a.workDir, "history.pdf"), filepath.Join(dir, "wrong.icc")} {
		if a.safeSaveAsTarget(path) {
			t.Fatal("unsafe Save As path", path)
		}
	}
	v.rotations[0] = 180
	if before.matchesSaveAs(a, v.path, v.draft) {
		t.Fatal("accepted edits during target dialog")
	}
	v.rotations[0] = 90
	if saveAsCheckError("ok") != "" {
		t.Fatal("valid approval blocked")
	}
	for _, check := range []string{"protected", "encrypted", "unverified", "", "unexpected"} {
		key := saveAsCheckError(check)
		if key == "" || uiEnglish.text(key) == uiCzech.text(key) {
			t.Fatal("missing or unlocalized refusal", check)
		}
	}
	for _, mode := range []string{"gray", "k_cmyk", "rich_black"} {
		a.export.ColorMode = mode
		preferences, saved := a.export, loadExportOptions()
		p.reset(a)
		a.refreshPDFPanel(a.detailsTab())
		if a.detailsTab() != idSaveDocumentAs || a.activeReportField() != p.report ||
			c.mode.key() != "" || getText(p.submit) != a.uiText(uiSaveAs) || a.propertyIconSymbol(p.submit) != "i-save_copy" ||
			a.checked(c.raster) || getText(c.grayFile.path) != "" || c.state(a).visible.gray {
			t.Fatal("Save As inherited a previous conversion", mode)
		}
		if _, ok := p.convertedRequest(a); ok {
			t.Fatal("preserve colors was sent to transform")
		}
		p.scope=usedFaces
		c.mode.selectKey("k")
		a.command(idSaveAsMode, 1)
		p.refresh(a)
		if p.scope!=keepEmbedding || getText(p.summary)!=a.uiText("win32.Options.Auto") { t.Fatal("font mode leaked into conversion") }
		c.gray.selectKey("custom")
		a.command(idSaveAsGray, 1)
		if _, ok := p.convertedRequest(a); ok {
			t.Fatal("missing profile was accepted")
		}
		c.gray.selectKey("gamma18")
		a.command(idSaveAsGray, 1)
		chooseCombo(c.proof, 2)
		a.command(idSaveAsProofDPI, 1)
		a.command(idSaveAsRaster, 0)
		a.refreshPDFPanel(a.detailsTab())
		req, ok := p.convertedRequest(a)
		if !ok || !req.SaveAsCopy || req.Action != "transform" || req.Input != v.draft || req.OpenResult || req.ReplaceSource ||
			req.Overwrite || req.ClearSignatures || req.IncludeNotes != nil || req.Preset != "" || req.Outline || req.Decrypt ||
			req.ColorMode != "gray" || req.GrayProfile != "gamma18" || req.Export.ProofDPI != 300 || !req.AllowRaster || len(req.View.Pages) != 0 ||
			getText(p.submit) != a.uiText("win32.SaveAs.Copy") {
			t.Fatal("invalid converted Save As request", req)
		}
		v.includeEdits(&req)
		if !slices.Equal(req.View.Order, v.order) || !slices.Equal(req.View.Rotations, v.rotations) ||
			!slices.Equal(req.View.Bookmarks, []bookmarkChange{{Title: "Cíl", Page: 3}}) {
			t.Fatal("working edits missing")
		}
		if a.export != preferences || loadExportOptions() != saved || a.proofColors.mode.key() != "rich_black" || a.exportColors.mode.key() != "fogra51" {
			t.Fatal("one-off choice mutated export preferences or another panel")
		}
		setText(c.grayFile.path, "old.icc")
		setText(p.report, "old result")
		p.reset(a)
		if a.checked(c.raster) || getText(c.grayFile.path) != "" || getText(p.report) != "" || c.mode.key() != "" {
			t.Fatal("copy options crossed a document boundary")
		}
	}
	if !before.matchesSaveAs(a, v.path, v.draft) || !v.changed() || len(v.history) != 1 || len(a.activeTab.redo) != 1 ||
		!slices.Equal(v.pageSelection, []int{1}) {
		t.Fatal("Save As altered the working tab")
	}
	if err := os.WriteFile(v.path, []byte("original replaced outside app"), 0600); err != nil {
		t.Fatal(err)
	}
	if before.matchesSaveAs(a, v.path, v.draft) {
		t.Fatal("ignored original change behind a draft")
	}
}
