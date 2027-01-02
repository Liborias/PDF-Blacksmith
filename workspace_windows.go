package main

import (
	"context"
	"time"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"unsafe"
)

const (
	idOpen = 100 + iota
	idShowOutput
	idToggleTools
	idFullscreen
	idBrowseTab
	idPagesTab
	idProofTab
	idExportTab
	idSignTab
	idReload
	idICCProfile
	idICCBrowse
	idOutline
	idDecrypt
	idRaster
	idRun
	idExportOption
	idResetExportOptions
	idCertBrowse
	idTrustBrowse
	idSign
	idVerify
	idVisible
	idClosePDF
	idFileTab
	idSaveDocument
	idSaveDocumentAs
	idPrintDocument
	idExportScope
	idExportPreset
	idPressICC
	idToggleDetails
	idFileSign
	_
	idFileDetails
	idSplitTab
	idSplitScope
	idSplitRun
	idPageOrderTool
	idGrayICC
	idGrayProfile
	idKOutputProfile
	idProofApply
	idProofColorMode
	idProofGrayProfile
	idProofGrayICC
	idProofKProfile
	idRecentFiles
	idRecentList
	idRecentMore
	idExportIncludeNotes
	idExportRemovePrintNotes
	idSplitImport
	idExportProofDPI
	idExportRepairDPI
	idProofCheckDPI
	idProofRaster
	idProofRepairDPI
	idSplitSeparate
	idSplitCombined
)

const (
	exportAllPages = iota
	exportCurrentPage
	exportPageRanges
	exportThumbnails
)

const (
	panelWidth   = 350
	headerHeight = 50
	footerHeight = 48
)

var workspaceTabs = []struct {
	id       int
	name     uiMessage
	needsPDF bool
}{
	{idFileTab, uiFile, false},
	{idBrowseTab, uiView, false},
	{idSearchTab, uiFind, true},
	{idObjectsTab, uiObjects, true},
	{idTextTab, uiText, true},
	{idOCRTab, uiOCR, true},
	{idProofTab, uiSeparations, true},
	{idSignTab, uiSignature, true},
	{idSplitTab, uiSplitPDF, true},
	{idMergeTab, uiMergePDF, false},
	{idPageOrderTool, uiPageOrder, true},
}

var pageScopeNames = []uiMessage{uiAllPages, uiCurrentPage, uiCustomRange, uiSelectedThumbnails}

type point struct{ x, y int32 }

type windowPlacement struct {
	length, flags, show uint32
	minimum, maximum    point
	normal              rect
}

type minMaxInfo struct {
	reserved, maxSize, maxPosition, minimumTrack, maximumTrack point
}

type monitorInfo struct {
	size          uint32
	monitor, work rect
	flags         uint32
}

func (a *app) setupWorkspace() bool {
	controls := [2]uint32{8, 4} // ICC_BAR_CLASSES includes native tooltips.
	comctl32.NewProc("InitCommonControlsEx").Call(uintptr(unsafe.Pointer(&controls)))
	className := wideString("PDFBlaksmithSidebar")
	cursor, _, _ := user32.NewProc("LoadCursorW").Call(0, 32512)
	class := windowClass{instance: a.instance, className: uintptr(unsafe.Pointer(className)),
		windowProc: syscall.NewCallback(sidebarProc), cursor: cursor}
	class.size = uint32(unsafe.Sizeof(class))
	if ok, _, _ := registerClass.Call(uintptr(unsafe.Pointer(&class))); ok == 0 || !a.registerScrollTrack(cursor) {
		return false
	}
	a.sidebar, _, _ = createWindow.Call(0x10000|wsExPanelComposited, uintptr(unsafe.Pointer(className)), 0,
		wsChild|0x06000000, 0, 0, 1, 1, a.window, 0, a.instance, 0)
	a.thumbnailSidebar, _, _ = createWindow.Call(0x10000, uintptr(unsafe.Pointer(className)), 0,
		wsChild|0x02000000|0x04000000, 0, 0, 1, 1, a.window, 0, a.instance, 0) // Clip the File menu above it.
	a.bookmarkSidebar, _, _ = createWindow.Call(0x10000, uintptr(unsafe.Pointer(className)), 0,
		wsChild|0x06000000, 0, 0, 1, 1, a.window, 0, a.instance, 0)
	a.searchSidebar, _, _ = createWindow.Call(0x10000, uintptr(unsafe.Pointer(className)), 0,
		wsChild|0x06000000, 0, 0, 1, 1, a.window, 0, a.instance, 0)
	a.layers.sidebar, _, _ = createWindow.Call(0x10000, uintptr(unsafe.Pointer(className)), 0,
		wsChild|0x06000000, 0, 0, 1, 1, a.window, 0, a.instance, 0)
	a.historyPanel.sidebar, _, _ = createWindow.Call(0x10000, uintptr(unsafe.Pointer(className)), 0,
		wsChild|0x06000000, 0, 0, 1, 1, a.window, 0, a.instance, 0)
	if a.sidebar == 0 || a.thumbnailSidebar == 0 || a.bookmarkSidebar == 0 || a.searchSidebar == 0 || a.layers.sidebar == 0 || a.historyPanel.sidebar == 0 {
		return false
	}
	a.sideScroll = a.addPanelScrollbar(a.sidebar, func(offset int) {
		a.panelScroll[a.detailsTab()] = offset
		a.layoutPanel()
	})

	var catalog []profileChoice
	if json.Unmarshal(printCatalog, &catalog) != nil || len(catalog) == 0 {
		return false
	}
	if json.Unmarshal(exportCatalog, &a.exportPresets) != nil || len(a.exportPresets) == 0 {
		return false
	}

	a.railFont = a.orientedFont(14, 600, 900)
	a.toolsToggle = a.shellButton(uiTools, idToggleTools, sidebarRailWidth, 0x04000000)
	a.detailsToggle = a.shellButton(uiProperties, idToggleDetails, sidebarRailWidth, 0x04000000)
	watchNavigationHover(a.detailsToggle)
	showControl(a.toolsToggle, false)
	showControl(a.detailsToggle, false)
	a.thumbnailsToggle = a.shellButton(uiThumbnails, idToggleThumbnails, sidebarRailWidth, 0x04000000)
	watchNavigationHover(a.thumbnailsToggle)
	a.bookmarksToggle = a.shellButton(uiBookmarks, idToggleBookmarks, sidebarRailWidth, 0x04000000)
	watchNavigationHover(a.bookmarksToggle)
	a.resultsToggle = a.shellButton(uiResults, idToggleSearchResults, sidebarRailWidth, 0x04000000)
	watchNavigationHover(a.resultsToggle)
	a.leftPanelsToggle = a.button("", idToggleLeftPanels, 0, 0, sidebarRailWidth, 0x04000000)
	a.rightPanelsToggle = a.button("", idToggleRightPanels, 0, 0, sidebarRailWidth, 0x04000000)
	watchNavigationHover(a.leftPanelsToggle)
	watchNavigationHover(a.rightPanelsToggle)
	a.windowButtons[0] = a.shellButton(uiMinimize, idMinimize, 36, 0)
	a.windowButtons[1] = a.shellButton(uiMaximize, idMaximize, 36, 0)
	a.windowButtons[2] = a.shellButton(uiClose, idCloseWindow, 36, 0)
	a.tabList = a.shellButton(uiDocumentList, idListDocumentTabs, 26, 0)
	a.status = a.add("STATIC", "", 0, 0, 0, 160, 22, 0x4100, 0, a.normalFont)
	a.focusHelp = a.add("STATIC", "", 0, 0, 0, 1, 22, 0x400c, 0, a.normalFont)
	a.buildFooterInfo()
	a.buildExportProgress()
	for _, tab := range workspaceTabs {
		handle := a.shellButton(tab.name, tab.id, 1, 0x04000000) // WS_CLIPSIBLINGS
		watchNavigationHover(handle)
		a.toolButtons[tab.id] = handle
		a.panelButtons[handle] = true
	}
	a.buildInlineFileMenu()
	a.buildInlineViewMenu()
	a.measureToolNames()
	if !a.buildFileMenu(className) {
		return false
	}
	// The click-based native View menu still works if this optional
	// mouse-only preview window cannot be created.
	a.buildViewHover(className)
	a.sidebarTitle = a.label("", 0, 0, 298, true)
	a.panelLabels[a.sidebarTitle] = true
	a.addDetailButton(idBrowseTab, uiPreview)
	a.addDetailButton(idPagesTab, uiPages)
 for i,k:=range []uiMessage{"tx.type","tx.font","tx.words"} {a.addDetailButton(txType+i,k)}

	a.view = newDocumentView(a)
	a.view.thumbnailSidebar = a.thumbnailSidebar
	a.view.buildToolbar()
	a.beginPanel(idBrowseTab)
	a.buildViewPropertyIcons()
	a.uiLabel(uiScreenBox, 16, 316, 298, false)
	a.view.screenBox = a.uiCombo(idReaderScreenBox, 16, 338, 298, []uiMessage{uiCropBox, uiMediaBox, uiTrimBox, uiBleedBox})
	a.view.documentInfo = a.readout(16, 383, 298, 82)
	a.beginPropertySection(uiDocumentPassword, 487, uiDocumentPasswordHelp)
	a.password = a.edit(16, 510, 298, true)
	a.uiButton(uiReloadPassword, idReload, 16, 548, 298, 0)

	a.beginPanel(idLayoutAids)
	a.buildLayoutAidsPanel()
	a.beginPanel(idPagesTab)
	a.view.buildPagePanel()
	a.beginPanel(idProofTab)
	a.view.buildProofPanel(catalog)
	a.beginPanel(idExportTab)
	a.buildExportPanel(catalog)
	a.beginPanel(idSignTab)
	a.buildSignPanel()
	a.beginPanel(idFileDetails)
	a.buildRecentPanel()
	a.beginPanel(idSearchTab)
	a.view.buildSearchPanel()
	a.beginPanel(idTextTab)
	a.buildTextPanel()
	a.addingTab, a.controlParent = 0, 0
	a.buildCommandBar()
	a.beginPanel(idObjectsTab)
	a.buildObjectPanel()
	a.beginPanel(idOCRTab)
	a.buildOCRPanel()
	a.beginPanel(idSplitTab)
	a.buildSplitPanel()
	a.beginPanel(idMergeTab)
	a.buildMergePanel()
	a.beginPanel(idSaveDocumentAs)
	a.saveAs.build(a, catalog)
	a.addingTab, a.controlParent = 0, a.bookmarkSidebar
	a.view.buildBookmarkPanel()
	a.controlParent = a.searchSidebar
	a.view.buildSearchResults()
	a.buildLayersPanel()
	watchNavigationHover(a.layers.toggle)
	a.buildHistoryPanel()
	watchNavigationHover(a.historyPanel.toggle)
	a.controlParent = a.thumbnailSidebar
	a.view.buildThumbnails()
	a.controlParent = 0
	if !a.buildComparison(className) {
		return false
	}
	a.buildHome()
	a.layout()
	a.updateActions()
	return true
}

func (a *app) beginPanel(tab int) {
	a.addingTab, a.controlParent = tab, a.sidebar
	a.addingSection = 0
}

func (a *app) buildExportPanel(catalog []profileChoice) {
	a.runButton = a.pdfOutputAction(17, idRun, uiSaveExport, uiIconHelpExportDefault, uiIconHelpExportRun)
	a.beginPropertySection(uiExportPreset, 122, uiExportPresetHelp).detail = func() string {
		return a.uiText(uiMessage("win32.ExportHelp.PresetDetail"))
	}
	formats := make([]string, 0, len(a.exportPresets))
	formatMessages := make([]uiMessage, 0, len(a.exportPresets))
	for _, preset := range a.exportPresets {
		formats = append(formats, preset.Name)
		formatMessages = append(formatMessages, exportPresetMessages[preset.Key].name)
	}
	a.exportFormat = a.comboWithMessages(idExportPreset, 16, 150, 298, formats, formatMessages)
	a.exportWarning = a.readout(16, 184, 298, 96)
	a.beginPropertySection(uiExportPages, 290, uiExportPagesHelp).detail = func() string { return a.uiText(uiMessage("win32.ExportHelp.PagesDetail")) }
	a.exportScope = a.uiCombo(idExportScope, 16, 318, 298, pageScopeNames)
	a.exportRange = a.edit(16, 352, 298, false)
	a.bindUICue(a.exportRange, uiRangeExample) // EM_SETCUEBANNER
	a.bindUIHelp(a.exportScope, uiMessage("win32.ExportHelp.Pages"))
	a.bindUIHelp(a.exportRange, uiMessage("win32.ExportHelp.Range"))
	a.exportIncludeNotes = a.uiButton(uiMessage("win32.ExportUI.IncludeNotes"), idExportIncludeNotes, 16, 382, 298, bsAutoCheck)
	a.bindUIHelp(a.exportIncludeNotes, uiMessage("win32.ExportUI.NoteCopyHelp"))
	a.exportRemovePrintNotes = a.uiButton(uiMessage("win32.ExportUI.RemovePrintNotes"), idExportRemovePrintNotes, 16, 382, 298, bsAutoCheck)
	a.bindUIHelp(a.exportRemovePrintNotes, uiMessage("win32.ExportUI.PrintNotesHelp"))
	y := a.exportColors.build(a, 418, exportConversionCommands, true, catalog)
	a.exportManualStart = len(a.panelItems[idExportTab])
	a.beginPropertySection("win32.ExportUI.Processing", y, "win32.ExportUI.ProcessingHelp").detail = func() string {
		return a.uiText("win32.ExportHelp.ProcessingDetail")
	}
	a.outline = a.uiButton(uiConvertTextOutlines, idOutline, 16, y+28, 298, bsAutoCheck)
	a.decrypt = a.uiButton(uiRemovePasswordRestrictions, idDecrypt, 16, y+64, 298, bsAutoCheck)
	y += 102
	a.beginPropertySection(uiExportParameters, y, uiExportParametersHelp).detail = func() string {
		return a.uiText("win32.ExportHelp.ParametersDetail")
	}
	labels := []uiMessage{uiRenderingIntent, uiBlackPoint, uiImages, uiCompression}
	choices := [][]uiMessage{
		{uiFromPDF, uiPerceptual, uiRelative, uiSaturation, uiAbsolute},
		{uiAutomatic, uiTurnOn, uiTurnOff},
		{uiUnchanged, uiResolution150, uiResolution300, uiResolution600},
		{uiAutomaticCompression, uiLossless},
	}
	parameterHelp := []string{"Intent", "BlackPoint", "Images", "Compression"}
	for index, label := range labels {
		x, rowY, w := exportParameterRow(y+28, index)
		a.exportOptionLabels[index] = a.uiLabel(label, x, rowY, w, false)
		a.exportOptionControls[index] = a.uiCombo(idExportOption, x, rowY+22, w, choices[index])
		help := uiMessage("win32.ExportHelp." + parameterHelp[index])
		a.bindUIHelp(a.exportOptionControls[index], help)
		a.bindUIHelp(a.exportOptionLabels[index], help)
	}
	y += 28 + 56*len(labels) + 8
	reset := a.uiTextIconButton(uiResetExport, idResetExportOptions, 16, y, 34)
	a.addPropertyIconHelpRow(y+38, uiIconHelpExportReset, []propertyIconHelpItem{
		{reset, "i-undo", uiIconHelpExportReset},
	})
	a.addingSection=0
	a.exportReport = a.readout(16, y+100, 298, 160)
	a.bindUIHelp(a.exportFormat, "win32.ExportHelp.Preset")
	a.bindUIHelp(a.outline, "win32.ExportHelp.Outline")
	a.bindUIHelp(a.decrypt, "win32.ExportHelp.Decrypt")
	a.applyExportOptions(a.export)
}

func (a *app) buildSignPanel() {
	a.beginPropertySection(uiSignDocument, 18, uiSignDocumentHelp)
	a.uiLabel(uiPKCSFile, 16, 53, 298, false)
	a.cert = a.edit(16, 76, 258, false)
	certBrowse := a.uiTextIconButton(uiChoose, idCertBrowse, 280, 74, 34)
	a.bindUIHelp(certBrowse, uiPKCSFile)
	a.addPropertyIconHelpRow(112, uiIconHelpSignCertificate, []propertyIconHelpItem{
		{certBrowse, "i-open_folder", uiIconHelpSignCertificate},
	})
	a.uiLabel(uiCertificatePassword, 16, 170, 298, false)
	a.certPass = a.edit(16, 192, 298, true)
	a.visible = a.uiButton(uiVisibleSignature, idVisible, 16, 231, 298, bsAutoCheck)
	a.signButton = a.uiTextIconButton(uiSaveSignedPDF, idSign, 16, 272, 298)
	a.primaryButtons[a.signButton] = true
	a.addPropertyIconHelpRow(310, uiSignDocumentHelp, []propertyIconHelpItem{
		{a.signButton, "i-nav_signature", uiIconHelpSignRun},
	})
	a.beginPropertySection(uiVerifySignatures, 370, uiVerifySignatureHelp)
	a.uiLabel(uiExtraRootCertificate, 16, 404, 298, false)
	a.trust = a.edit(16, 427, 258, false)
	trustBrowse := a.uiTextIconButton(uiChoose, idTrustBrowse, 280, 425, 34)
	a.bindUIHelp(trustBrowse, uiExtraRootCertificate)
	a.addPropertyIconHelpRow(463, uiIconHelpSignTrust, []propertyIconHelpItem{
		{trustBrowse, "i-open_folder", uiIconHelpSignTrust},
	})
	a.verifyButton = a.uiTextIconButton(uiVerifySignatures, idVerify, 16, 523, 34)
	a.addPropertyIconHelpRow(561, uiVerifySignatureHelp, []propertyIconHelpItem{
		{a.verifyButton, "i-signature_verify", uiIconHelpSignVerify},
	})
	a.signReport = a.readout(16, 615, 298, 179)
}

func (a *app) applyExportOptions(value exportOptions) {
	a.export = value
	a.exportColors.restore(a, value)
	indexes := []int{
		defaultIndex(intents, value.Intent, defaults.Intent),
		defaultIndex(blackPoints, value.BlackPoint, defaults.BlackPoint),
		defaultIndex(imageDPIs, value.ImageDPI, defaults.ImageDPI),
		defaultIndex(compressions, value.Compression, defaults.Compression),
	}
	for index, handle := range a.exportOptionControls {
		chooseCombo(handle, indexes[index])
	}
}

func (a *app) updateExportOptions() {
	c := a.exportOptionControls
	a.export.Intent = intents[max(0, comboIndex(c[0]))]
	a.export.BlackPoint = blackPoints[max(0, comboIndex(c[1]))]
	a.export.ImageDPI = imageDPIs[max(0, comboIndex(c[2]))]
	a.export.Compression = compressions[max(0, comboIndex(c[3]))]
	a.savePDFPreferences()
}

func (a *app) selectedExportPreset() exportPreset {
	index := comboIndex(a.exportFormat)
	if index < 0 || index >= len(a.exportPresets) {
		return exportPreset{}
	}
	return a.exportPresets[index]
}

type toolActivationSource uint8

const (
	toolInternal toolActivationSource = iota
	toolExplicit
	toolHeaderMenu
)

func (a *app) activate(id int) {
	a.activateFrom(id,toolInternal)
}

// Only explicit tool selection calls this path; canvas modes, document
// loading, hover previews and other internal activations keep their behavior.
func (a *app) selectTool(id int,source toolActivationSource) {
	if a.busy { return }
	if id==idSearchTab {
		a.showSearchFrom(source)
		return
	}
	a.activateFrom(id,source)
}

func (a *app) revealToolDocks(id int,source toolActivationSource) {
	if source==toolInternal { return }
	a.endTemporaryDocks()
	if a.comparisonVisible() {
		a.comparison.right.reveal(auxiliaryProperties)
		if source==toolHeaderMenu {a.leftDock.revealPrimary()}
		return
	}
	a.rightAux.revealPrimary(&a.rightDock)
	if source!=toolHeaderMenu { return }
	a.leftDock.revealPrimary()
	if a.view.ready() && !a.comparisonVisible() && (id==idPageOrderTool || id==idPagesTab) {
		a.leftDock.auxiliaryCollapsed=false
	}
	if a.view.ready() && id==idSearchTab {
		// Results are contextual, not a permanent replacement of the
		// user's previous auxiliary panel when leaving search.
		a.rightAux.panel=auxiliaryResults
	}
}

func (a *app) activateFrom(id int,source toolActivationSource) {
	if a.readOnly && !readerAllows(id) { return }
	if a.mode == idTextTab && id != idTextTab && a.saveInlineBeforeToolChange(func() { a.activateFrom(id,source) }) {
		return
	}
	a.cancelPendingOpenView()
	old := a.mode
	switch id {
	case idFileTab:
		if a.tool != idFileTab {
			a.mode = idFileDetails
		}
		a.tool = idFileTab
	case idExportTab, idFileSign, idSaveDocumentAs:
		if !a.fileOptionEnabled(id) {
			return
		}
		a.tool, a.mode = idFileTab, id
		if id == idFileSign {
			a.mode = idSignTab
		}
	case idBrowseTab, idPagesTab, idLayoutAids:
		if id != idBrowseTab && !a.documentTools {
			return
		}
		a.tool, a.mode = idBrowseTab, id
	case idPageOrderTool:
		if !a.documentTools {
			return
		}
		a.tool, a.mode = idPageOrderTool, idPagesTab
	case idMergeTab:
		a.tool, a.mode = idMergeTab, idMergeTab
	case idProofTab, idSignTab, idSplitTab, idSearchTab, idOCRTab, idTextTab, idObjectsTab:
		if !a.documentTools {
			return
		}
		a.tool, a.mode = id, id
	}
	if source != toolInternal {
		a.setHandTool(false)
	}
	if source!=toolInternal && (id==idTextTab || id==idObjectsTab) {
		a.canvasTextCursor=id==idTextTab
	}
	if old != a.mode {
		if a.mode == idObjectsTab {
			a.canvasTextCursor = false
		}
		a.cancelCanvasSelections()
		a.cancelCanvasSelectionProbes()
		a.view.invalidateCanvas()
		if a.view.mixed.pick.source != 0 && (a.mode == idTextTab || a.mode == idObjectsTab) {
			a.view.mixed.pick.tool = a.mode
			a.view.reportMixedSelection()
		}
	}
	a.clearGuideInspectorSelection()
	a.layoutAids.temporary = false
	if id == idSearchTab || id == idExportTab || id == idFileSign || id == idLayoutAids {
		a.endTemporaryDocks()
	}
	a.syncSearchAuxiliary()
	if source!=toolInternal {
		a.revealToolDocks(id,source)
	} else if id == idExportTab || id == idFileSign || id == idLayoutAids {
		if a.comparisonVisible() {a.comparison.right.reveal(auxiliaryProperties)} else {a.rightDock.revealPrimary()}
	}
	if (old == idProofTab) != (a.mode == idProofTab) {
		a.view.reframeProof()
	}
	if old == idTextTab && a.mode != idTextTab && a.textTool.flow.text == "" {
		a.clearTextSelection()
	}
	if old == idObjectsTab && a.mode != idObjectsTab {
		a.clearObjectSelection()
		a.view.invalidateCanvas()
	}
	a.updateObjectActions()
	a.updateHistoryButtons()
	if (old == idSearchTab) != (a.mode == idSearchTab) {
		a.view.invalidateCanvas()
	}
	a.layout()
	if old != a.mode && (old == idTextTab || a.mode == idTextTab) {
		a.layoutInlineEditor()
	}
	a.updateCommandBar()
	// Split starts with all pages until the user chooses a scope in that tool.
	if scope, _ := a.scopeControls(); old != a.mode && a.mode != idSplitTab &&
		(a.thumbnailScopes[scope] || comboIndex(scope) == exportAllPages) {
		a.applyThumbnailScope()
	}
	if old != a.mode && a.view.pageDrag.guardPrimary {
		a.view.endPageDrag()
	}
	a.view.schedule()
}

func (a *app) layout() {
 a.cancelNativeGuide()
 a.hideGuideContextStrip(false)
 a.refreshGuideInspector()
	// Initial comparison attachment also needs final reader geometry
	// before scheduling. Nested switches are released only at the end.
	if a.comparisonVisible() {
		other:=a.comparison.tabs[0]
		if other==a.activeTab { other=a.comparison.tabs[1] }
		if a.comparison.tab!=other { defer a.beginThumbnailSwitch()() }
	}
	a.hideViewHover()
	a.hideFileMenu(false)
	var size rect
	if ok, _, _ := getClientRect.Call(a.window, uintptr(unsafe.Pointer(&size))); ok == 0 {
		return
	}
	a.width, a.height = int(size.right), int(size.bottom)
	if a.width == 0 || a.height == 0 {
		return
	}
	a.thumbnailArea, a.dockThumbnailArea, a.rightAuxArea = rect{}, rect{}, rect{}
	if a.full {
		a.viewport = size
	} else {
		a.layoutDocumentPanels()
		a.layoutHeader()
		a.view.layoutToolbar()
	}
	chrome := uintptr(5)
	if a.full {
		chrome = 0
	}
	for _, handle := range a.windowButtons {
		showWindow.Call(handle, chrome)
	}
	a.view.showToolbar(chrome)
	a.layoutFooterInfo()
	a.layoutDocumentTabs()
	active := a.layoutComparison()
	a.layoutCommandBar()
	a.layoutSidebars()
	a.refreshTemporaryDocksButton()
	a.view.resize(active)
	a.layoutHome()
	a.raiseHeaderMenuSurface()
	invalidate(a.window)
}

func contextActionMask(handles []uintptr) uint8 {
	var mask uint8
	for i,h:=range handles {
		if h!=0 {if enabled,_,_:=user32.NewProc("IsWindowEnabled").Call(h);enabled!=0 {mask|=1<<i}}
	}
	return mask
}

// Preserve logical order and compact only the context action row.
func contextActionItem(item panelItem, handles []uintptr, mask uint8, start, step int) (panelItem,bool,bool) {
	slot:=0
	for i,h:=range handles {
		visible:=mask&(1<<i)!=0
		if h!=0 && item.handle==h {item.x=start+slot*step;return item,visible,true}
		if visible {slot++}
	}
	return item,true,false
}

func (a *app) panelItemLayout(tab, index int, item panelItem) (panelItem, bool) {
	if tab==idTextTab {
		p:=&a.textTool
        if item.handle==p.swapPriority {return item,false}
        if !p.tools.visible(item,p.report) {return item,false}
		t := &p.tools
		if t.mode==2 && (item.handle==t.status || item.handle==t.jump){item.width=146}
        if t.mode == 1 && item.handle == t.status { item.y = 48 }
        if t.listControl(item.handle) {
            y:=204
            if t.mode==1 {y=84} else if t.missingCount>0{y+=38}
            for _, row:=range t.rows {
                if item.handle==row.label || item.handle==row.restore || item.handle==row.value || item.handle==row.black || item.handle==row.replace || item.handle==row.zoom {
                    item.y=y
                    if t.mode==1 {
                        if item.handle==row.label {item.width=258}
                        if item.handle==row.black {item.x=280}
                        if item.handle==row.restore {item.y+=36}
                    } else {
                        if item.handle==row.restore {item.x=16;item.width=30}
                        if item.handle==row.label {item.x=50;item.width=188;if row.isOCR {item.width=150}}
                        if item.handle==row.value {item.y+=36}
                    }
                    break
                }
                y+=36
                if row.state==3 || row.state==4 {y+=36}
            }
            if t.total>len(t.rows) {
                if item.handle==t.rows[0].restore && t.mode==1 {item.width-=18
                } else if item.width>40 {item.width-=18} else if item.x>100 {item.x-=18}
            }
        }
        if item.handle==a.propertyIconHelpLabel(p.copy) {return item,p.actionMask!=0}
		if placed,visible,matched:=contextActionItem(item,[]uintptr{p.copy,p.ocr},p.actionMask,16,40);matched {return placed,visible}
	}
	if tab==idOCRTab {
		if item.handle==a.ocr.undo {return item,a.ocr.undoVisible}
	}
	if tab==idPagesTab {
		v:=a.view
		if item.handle==v.save || item.handle==a.propertyIconHelpLabel(v.save) {return item,v.pageContextMask&2!=0}
		if item.handle==v.undoButton {return item,v.pageContextMask&1!=0}
		// Move/rotate/delete controls retain authored positions: those are
		// primary tools, not history-dependent commands.
	}
	if tab == idObjectsTab {
		e:=&a.objects
		if item.handle==e.actionHeader || item.handle==e.actionHelp || item.handle==a.propertyIconHelpLabel(e.copy) {
			return item,true
		}
		slot:=0
		for i,h:=range e.actionButtons() {
			visible:=e.actionMask&(1<<i)!=0
			if h==item.handle {
				item.x=16+40*slot
				return item,visible
			}
			if visible {slot++}
		}
		switch item.handle {
		case e.orderFront, e.orderBack, e.toFront, e.toBack:
			return item, e.orderVisible
		case e.flipHorizontal, e.flipVertical:
			return item, e.flipVisible
		case a.objects.cropApply, a.objects.cropCancel:
			return item, a.objects.crop.active
		case a.propertyIconHelpLabel(a.objects.cropApply):
			return item, a.hasImageCropTarget() && (a.objects.crop.active || a.objects.selected.ImageMask != nil)
		case a.objects.cropScaleLabel, a.objects.cropZoomOut, a.objects.cropZoomIn, a.propertyIconHelpLabel(a.objects.cropZoomOut):
			return item, a.canZoomCropImage()
		case a.objects.cropMoveMode:
			return item, a.objects.crop.active && a.objects.selected.ImageMask != nil
		case a.objects.cropReset:
			return item, a.hasImageCropTarget() && a.objects.selected.ImageMask != nil
		case a.objects.cropTool, a.objects.cropHint, a.objects.cropRatioLabel, a.objects.cropRatio, a.propertyIconHelpLabel(a.objects.cropShapes[0]):
			return item, a.hasImageCropTarget()
		}
		for _, handle := range a.objects.cropShapes {
			if item.handle == handle {
				return item, a.hasImageCropTarget()
			}
		}
	}
	if tab == idBrowseTab && item.handle == a.view.flow {
		// The legacy choice remains the single backing state for idReaderFlow.
		// Its visible replacement is the shared two-state icon.
		return item, false
	}
	if tab == idFileDetails {
		return a.recentItemLayout(item)
	}
	if tab == idSplitTab {
		if a.checked(a.splitCombined) {
			switch item.handle {
			case a.splitNamesLabel, a.splitNames, a.splitSepLabel, a.splitSeparator, a.splitImport:
				return item, false
			}
		}
		custom := comboIndex(a.splitScope) == exportPageRanges
		if item.handle == a.splitScope && !custom {
			item.width = 298
		}
		if item.handle == a.splitRange {
			return item, custom
		}
	}
	if tab == idOCRTab {
		custom := comboIndex(a.ocr.scope) == exportPageRanges
		if item.handle == a.ocr.scope && !custom {
			// Give longer localized scope captions the space otherwise
			// reserved for the hidden custom range input.
			item.width = 298
		}
		if item.handle == a.ocr.pageRange {
			return item, custom
		}
	}
	if item.handle == a.runButton || item.handle == a.proofApply || item.handle == a.saveAs.submit {
		item.height = 42
		return item, true
	}
	if tab == idSaveDocumentAs {
		s:=&a.saveAs
		if item.handle==s.faces.pickName || item.handle==s.faces.pickFile {return item,len(s.faces.ambiguous)>0}
		if s.faces.contains(item.handle) {return item,len(s.faces.names)>0}
		if len(s.faces.names)>0 {
			switch item.handle {
			case s.fontLabel,s.summary,s.policy,s.families,s.familyHint: return item,false
			}
		}
		if item.handle==s.fonts.report && item.section>0 && a.propertySections[item.section-1].collapsed {return item,false}
		if item.handle==s.policy || item.handle==s.families || item.handle==s.familyHint {
			if s.scope!=usedFaces && s.scope!=usedFamilies {return item,false}
			if item.handle!=s.policy && a.choices[s.policy].index!=2 {return item,false}
		}
		p := &a.saveAs.colors
		return item, p.visible(item.handle, p.state(a).visible)
	}
	if tab == idProofTab {
		if item.handle == a.view.list {
			item.height = proofPlateListHeight(len(a.view.plates))
		}
		return item, a.proofColors.visible(item.handle, a.proofColors.state(a).visible)
	}
	if tab != idExportTab {
		return item, true
	}
	return a.exportPanelItemLayout(index,item)
}

func (a *app) layoutPanel() {
	if a.full || a.settingsWidth == 0 {
		a.updatePropertyHelp()
		return
	}
	active := a.detailsTab()
	if active != idSaveDocumentAs && a.saveAs.fonts.key.tab != nil { a.saveAs.fonts.clear() }
	a.refreshPDFPanel(active)
 if t:=&a.textTool.tools;active==idTextTab && t.mode!=0 && len(t.rows)>0 && a.dpi>0 {
    available:=int(a.detailsArea.bottom-a.detailsArea.top)*96/a.dpi
    top:=204
    if t.mode==1 {top=84}
    n:=max(3,min(cap(t.rows),(available-top-14)/36))
    if n!=len(t.rows) {t.rows=t.rows[:n]; t.render(a)}
 }
 a.syncTextPanel(active)
	items := a.visiblePropertyItems(active)
	placed := make(map[uintptr]panelItem, len(items))
	height := 1
	for _, item := range items {
		height = max(height, item.y+item.height+18)
		placed[item.handle] = a.scaleSettingsItem(item)
	}
	area := a.detailsArea
	total := max(2, int(area.bottom-area.top))
	left, top, width := int(area.left), int(area.top), int(area.right-area.left)
	place(a.sidebar, left, top, width, total)
	available := max(1, total*96/a.dpi)
	offset := min(max(0, a.panelScroll[active]), max(0, height-available))
	a.panelScroll[active] = offset
	var inner rect
	getClientRect.Call(a.sidebar, uintptr(unsafe.Pointer(&inner)))
	place(a.sideScroll.handle, int(inner.right)-a.scale(18), 0, a.scale(14), int(inner.bottom))
	a.sideScroll.update(height, available, offset, true)
	if t:=&a.textTool.tools; t.bar!=nil && len(t.rows)>0 {
		y, bottom := placed[t.rows[0].label].y, 0
		for h, row := range placed {
			if t.listControl(h) { bottom = max(bottom, row.y+row.height) }
		}
		pos:=a.scaleSettingsItem(panelItem{x:300,width:14})
		moveWindow.Call(t.bar.handle,uintptr(pos.x),uintptr(a.scale(y-offset)),uintptr(pos.width),uintptr(a.scale(max(1,bottom-y))),0)
		t.bar.update(t.total,len(t.rows),t.offset,active==idTextTab && t.mode!=0)
	}
	for _, controls := range a.panelItems {
		for _, control := range controls {
			item, show := placed[control.handle]
			if pane := a.scrollPanes[control.handle]; pane != nil {
				a.layoutScrollPane(pane, item, offset, show)
				continue
			}
			if show {
				// MoveWindow(..., TRUE) calls UpdateWindow after each move.
				// Finish positioning siblings before drawing the panel.
				moveWindow.Call(item.handle, uintptr(item.x), uintptr(a.scale(item.y-offset)),
					uintptr(max(1,item.width)), uintptr(max(1,a.scale(item.height))), 0)
			}
			showControl(control.handle, show)
		}
	}
	a.refreshPropertyIconHelp()
	// Moving native child controls and changing their visibility exposes old
	// pixels. Invalidate the whole subtree, not just the clipped parent.
	user32.NewProc("RedrawWindow").Call(a.sidebar, 0, 0, 0x00a1) // INVALIDATE | NOERASE | ALLCHILDREN
	a.updatePropertyHelp()
}

func (a *app) revealFocusedControl() {
	if a.settingsWidth == 0 || a.full {
		return
	}
	focus, _, _ := user32.NewProc("GetFocus").Call()
	var bounds rect
	getClientRect.Call(a.sidebar, uintptr(unsafe.Pointer(&bounds)))
	height := max(1, int(bounds.bottom)*96/a.dpi)
	tab := a.detailsTab()
	offset := a.panelScroll[tab]
	for _, item := range a.visiblePropertyItems(tab) {
		if item.handle != focus {
			continue
		}
		if item.y < offset || item.y+item.height > offset+height {
			a.panelScroll[tab] = max(0, min(item.y, item.y+item.height-height))
			a.layoutPanel()
		}
		return
	}
}

func sidebarProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	a := window
	if msg == 0x004e && a.positionIconTooltip(lParam) {
		return 1
	}
	switch msg {
	case wmPaint:
		var paint paintInfo
		var bounds rect
		getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&bounds)))
		dc, _, _ := user32.NewProc("BeginPaint").Call(hwnd, uintptr(unsafe.Pointer(&paint)))
		if hwnd == a.guideContextStrip.handle {
			rounded(dc,bounds,a.scale(5),uiColors["popoverBg"],divider)
		} else if hwnd == a.propertyHelp.handle {
			fillColor(dc, bounds, panelColor)
			rounded(dc, bounds, a.scale(7), panelColor, divider)
		} else if hwnd == a.viewHover.handle {
			a.paintViewHover(dc, bounds)
		} else if hwnd == a.fileMenu.handle {
			outline := bounds
			outline.top -= int32(a.scale(9))
			rounded(dc, outline, a.scale(9), uiColors["popoverBg"], divider)
			fillColor(dc, rect{right: bounds.right, bottom: 1}, divider)
			d:=a.scale
			drawText(dc,a.uiText(uiFileCommands),rect{int32(d(10)),int32(d(2)),bounds.right-int32(d(10)),int32(d(24))},a.normalFont,mutedColor,0x8000)
		} else {
			fillColor(dc, bounds, panelColor)
		}
		// Child panels paint their own internal seam: their surfaces can
		// cover the parent's paint. No new gutter or change of dock width.
		if a.comparison.view != nil && hwnd == a.comparison.view.thumbnailSidebar {
			fillColor(dc, rect{right: 1, bottom: bounds.bottom}, divider)
		}
		if hwnd == a.thumbnailSidebar && a.thumbnailArea.right > a.thumbnailArea.left &&
			(a.comparisonVisible() || (a.toolsWidth > 0 && a.dockThumbnailArea.right > a.dockThumbnailArea.left)) {
			fillColor(dc, rect{right: 1, bottom: bounds.bottom}, divider)
		}
		if a.settingsWidth > 0 && a.rightAuxArea.right > a.rightAuxArea.left &&
			(hwnd == a.bookmarkSidebar || hwnd == a.searchSidebar || hwnd == a.layers.sidebar || hwnd == a.historyPanel.sidebar) && bounds.right > 0 {
			fillColor(dc, rect{left: bounds.right-1, right: bounds.right, bottom: bounds.bottom}, divider)
		}
		user32.NewProc("EndPaint").Call(hwnd, uintptr(unsafe.Pointer(&paint)))
		return 0
	case wmEraseBkgnd:
		return 1
	case wmDrawItem:
		if a.drawControl(lParam) {
			return 1
		}
	case wmCtlColorEdit, wmCtlColorList, wmCtlColorButton, wmCtlColorText:
		return a.colorControl(msg, wParam, lParam)
	case wmCommand:
		notification := int(wParam >> 16 & 0xffff)
		if notification == 0x0200 && lParam == a.textTool.wordSpace { // EN_KILLFOCUS
			a.applyPendingWordSpace()
			return 0
		}
		if notification == 0x0200 && lParam != 0 && slices.Contains(a.textTool.paragraphFields[:], lParam) {
			a.applyPendingParagraphSpacing(lParam)
			return 0
		}
		if notification == 0x0300 {
            if hwnd == a.sidebar && a.textPanelChange(lParam) { return 0 }
			if a.view != nil && lParam != 0 && lParam == a.view.proofTACLimit {
				a.view.refreshProofTACLimit()
				return 0
			}
			if a.searchInputChanged(lParam) {
				return 0
			}
			a.inlineControlChange(lParam)
		}
		if v := a.comparison.view; v != nil && hwnd == v.thumbnailSidebar && lParam == v.pageList {
			if wParam>>16&0xffff == 1 { // LBN_SELCHANGE
				v.readPageSelection()
			}
			return 0
		}
		a.command(int(wParam&0xffff), notification)
		return 0
	case 0x020a: // WM_MOUSEWHEEL
		if a.wheelSettings(lParam, int(int16(wParam>>16)), wParam&8 != 0) {
			return 0
		}
	}
	result, _, _ := defWindowProc.Call(hwnd, uintptr(msg), wParam, lParam)
	return result
}

func (a *app) minimumSize(pointer uintptr) {
	var info minMaxInfo
	copyDrawItem.Call(uintptr(unsafe.Pointer(&info)), pointer, unsafe.Sizeof(info))
	info.minimumTrack = point{int32(a.scale(minimumWorkspaceWidth)), int32(a.scale(545))}
	copyDrawItem.Call(pointer, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info))
}

func (a *app) toggleFullscreen() {
	if a.saveInlineBefore(a.toggleFullscreen) {
		return
	}
	a.cancelCanvasSelections()
	a.cancelCanvasSelectionProbes()
	getStyle := user32.NewProc("GetWindowLongW")
	setStyle := user32.NewProc("SetWindowLongW")
	position := user32.NewProc("SetWindowPos")
	const styleIndex = ^uintptr(15)
	if a.full {
		a.full = false
		setStyle.Call(a.window, styleIndex, a.savedStyle)
		user32.NewProc("SetWindowPlacement").Call(a.window, uintptr(unsafe.Pointer(&a.placement)))
		position.Call(a.window, 0, 0, 0, 0, 0, 0x37)
	} else {
		monitor, _, _ := user32.NewProc("MonitorFromWindow").Call(a.window, 2)
		info := monitorInfo{size: uint32(unsafe.Sizeof(monitorInfo{}))}
		if ok, _, _ := user32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
			return
		}
		a.placement = windowPlacement{length: uint32(unsafe.Sizeof(windowPlacement{}))}
		user32.NewProc("GetWindowPlacement").Call(a.window, uintptr(unsafe.Pointer(&a.placement)))
		a.savedStyle, _, _ = getStyle.Call(a.window, styleIndex)
		a.full = true
		setStyle.Call(a.window, styleIndex, (a.savedStyle&^0x00c40000)|0x80000000)
		r := info.monitor
		position.Call(a.window, 0, uintptr(r.left), uintptr(r.top), uintptr(r.right-r.left), uintptr(r.bottom-r.top), 0x24)
	}
	a.layout()
	setFocus.Call(a.window)
}

func (a *app) openDrop(handle uintptr) {
	proc := shell32.NewProc("DragQueryFileW")
	defer shell32.NewProc("DragFinish").Call(handle)
	if a.busy {
		return
	}
	count, _, _ := proc.Call(handle, 0xffffffff, 0, 0)
	var paths []string
	for index := range count {
		if length, _, _ := proc.Call(handle, index, 0, 0); length > 0 {
			buf := make([]uint16, length+1)
			proc.Call(handle, index, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
			paths = append(paths, syscall.UTF16ToString(buf))
		}
	}
	if a.mode == idMergeTab {
		a.addMergeFiles(paths)
	} else {
		for _, path := range paths {
			a.openDocument(path, "")
		}
	}
}

func (a *app) openDialog() {
	if a.saveInlineBefore(a.openDialog) {
		return
	}
	if a.busy {
		return
	}
	for _, path := range a.fileDialogPaths(pdfFilter, "", "", false, true) {
		a.openDocument(path, "")
	}
}

func (a *app) mayReplaceDocument() bool {
	return !a.view.changed() || notice(a.window, "Zahodit neuložené úpravy PDF?", 0x134) == 6
}

func (a *app) openDocument(path, password string) {
	if a.busy {
		return
	}
	path, err := filepath.Abs(path)
	if err != nil {
		a.report("Cestu k dokumentu nelze otevřít.")
		return
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		a.report("Vyberte existující soubor PDF.")
		return
	}
	a.addDocumentTab(path, password, info)
}

func (a *app) clearDocumentControls() {
 a.closeFontComparison()
 p:=&a.textTool.tools
 p.ocr.stop()
 p.stop()
 p.cursor=termCursor{}
 p.marked,p.marks="",nil
 p.path,p.tab,p.terms,p.fonts,p.request="",nil,nil,nil,request{}
 p.collision=nil
 p.setting=true
 if p.query!=0 {setText(p.query,"")}
 for _,row:=range p.rows {if row.value!=0 {setText(row.value,"");setText(row.label,"");setText(row.restore,"")}}
 p.setting=false
	a.saveAs.reset(a)
	setText(a.password, "")
	setText(a.signReport, "")
	setText(a.exportReport, "")
	chooseCombo(a.exportScope, exportAllPages)
	setText(a.exportRange, "")
	// Export-note choices belong to the current document, not another tab.
	a.setChecked(a.exportIncludeNotes, false)
	a.setChecked(a.exportRemovePrintNotes, false)
	a.setSplitMode(false)
	chooseCombo(a.splitScope, exportAllPages)
	setText(a.splitRange, "")
	setText(a.splitNames, "")
	setText(a.splitSeparator, "")
	setText(a.splitReport, "")
	chooseCombo(a.ocr.scope, exportAllPages)
	setText(a.ocr.pageRange, "")
	setText(a.ocr.report, "")
}

func (a *app) loadDocument(path, password string, info os.FileInfo) {
	a.dropRedo(a.activeTab)
	a.retireDocumentDrafts(a.view.documentContent)
	a.clearDocumentControls()
	setText(a.password, password)
	setText(a.window, filepath.Base(path)+" · "+appName)
	a.view.open(path, password, info)
	a.layout()
}

func (a *app) command(id, notification int) {
	if notification==0 && (id==idWorkspaceMode || id==idWorkspaceEdit) {
		if a.readOnly!=(id==idWorkspaceMode) { a.switchWorkspaceMode() }
		return
	}
	if notification == 0 && id == idPageNotes { a.readPageNotes(); return }
	if a.readOnly && !readerAllows(id) { return }
 if (notification==0 || notification==1 && id>=txSource && id<=txWhole) && a.textPanelCommand(id){return}
 if notification==0 && a.magnetCommand(id){return}
 if a.guideContextStripCommand(id,notification){return}
 if a.guidePanelCommand(id,notification){return}
	if a.inlineFileCommand(id,notification) || a.inlineViewCommand(id,notification) { return }
	if index := id - idFileMenuFirst; index >= 0 && index < len(fileOptions) && notification == 0 {
		preview := a.fileMenu.hoverOnly
		source:=toolExplicit
		if a.fileMenu.anchor==a.headerControl(idHeaderFile) { source=toolHeaderMenu }
		a.hideFileMenu(!preview)
		a.chooseFileMenuOptionFrom(fileOptions[index].id,source)
		return
	}
	if choice := a.choiceCommands[id]; choice != nil && notification == 0 {
		a.openChoice(choice)
		return
	}
	if a.mode==idSaveDocumentAs && a.saveAs.faceCommand(a,id,notification) {return}
	if notification==1 && id==idSaveVariant {
		if !a.busy {
			a.saveAs.refreshVariant(a,a.saveAs.colors.mode.key()!="")
			setText(a.saveAs.report,"")
		}
		return
	}
	if notification==1 && (id==idSaveOptions || id==idFontPolicy) {
		if !a.busy {a.changeFontOptions()}
		return
	}
	if a.exportColors.command(a, id, notification) || a.proofColors.command(a, id, notification) {
		return
	}
	if a.saveAs.colors.command(a, id, notification) {
		a.saveAs.fonts.clear()
		a.layoutPanel()
		return
	}
	if a.commandBarCommand(id, notification) {
		return
	}
	if notification == 0 && a.propertySectionCommand(id) {
		return
	}
	if notification == 0 && (id == idHeaderUndo || id == idHeaderRedo) {
		command := docUndo
		if id == idHeaderRedo {
			command = docRedo
		}
		setFocus.Call(a.window)
		a.doDocumentCommand(a.view, command, false)
		return
	}
	if a.historyPanelCommand(id,notification) { return }
	if a.comparisonCommand(id, notification) || a.textCommand(id, notification) ||
		a.objectCommand(id, notification) || a.view.command(id, notification) {
		return
	}
	if a.mergeCommand(id, notification) {
		return
	}
	if id == idRecentList {
		switch notification {
		case 2: // LBN_DBLCLK
			a.openRecentFile()
		}
		return
	}
	if notification == 1 {
		switch id {
		case idExportOption:
			a.updateExportOptions()
		case idExportPreset:
			a.exportColors.clearConsent(a)
			a.layoutPanel()
		case idExportScope:
			delete(a.thumbnailScopes, a.exportScope)
			a.layoutPanel()
			if comboIndex(a.exportScope) == exportPageRanges {
				setFocus.Call(a.exportRange)
			}
		case idSplitScope:
			delete(a.thumbnailScopes, a.splitScope)
			a.layoutPanel()
			if comboIndex(a.splitScope) == exportPageRanges {
				setFocus.Call(a.splitRange)
			}
		case idOCRScope:
			delete(a.thumbnailScopes, a.ocr.scope)
			a.layoutPanel()
			if comboIndex(a.ocr.scope) == exportPageRanges {
				setFocus.Call(a.ocr.pageRange)
			}
		}
		return
	}
	if notification != 0 {
		return
	}
	switch id {
	case idFileTab:
		a.toggleInlineFileMenu()
	case idBrowseTab:
		a.toggleInlineViewMenu()
	case idSearchTab, idPagesTab, idLayoutAids, idPageOrderTool, idProofTab, idSignTab, idSplitTab, idMergeTab, idOCRTab, idTextTab, idObjectsTab:
		a.selectTool(id,toolExplicit)
	case idToggleLayoutGuides:
		a.toggleReaderGuides(a.view)
	case idToggleLayoutGrid:
		a.toggleLayoutGrid()
 case idToggleLayoutRulers:
  a.toggleLayoutRulers()
	case idFitOverviewPage:
		a.view.fitOverviewSelection()
	case idOpen, idRecentFiles, idShowOutput, idSaveDocument, idSaveDocumentAs, idExportTab, idFileSign, idPrintDocument:
		a.runFileOption(id)
	case idRecentClearPanel:
		if notification==0 { a.clearRecentFiles() }
	case idRecentMore:
		a.toggleRecentFiles()
	case idSaveAsSubmit:
		a.submitSaveAs()
	case idSaveAsCancel:
		a.cancelSaveAs()
	case idToggleTools:
		hidden := a.effectiveLeftDock().showsPrimary()
		a.endTemporaryDocks()
		if !hidden { a.leftDock.collapsed = false }
		a.leftDock.primaryCollapsed = hidden
		a.layout()
		a.view.schedule()
	case idToggleDetails:
		if a.comparisonVisible() {a.toggleComparisonRightPanel(auxiliaryProperties);return}
		hidden := a.effectiveRightDock().showsPrimary()
		a.endTemporaryDocks()
		a.layoutAids.temporary = false
		if !hidden { a.rightAux.setGroupCollapsed(&a.rightDock, false) }
		a.rightAux.setPropertiesCollapsed(&a.rightDock, hidden)
		a.layout()
		a.view.schedule()
	case idToggleThumbnails:
		a.endTemporaryDocks()
		a.leftDock.auxiliaryCollapsed = !a.leftDock.auxiliaryCollapsed
		a.view.endPageDrag()
		a.layout()
		a.view.schedule()
	case idToggleLeftPanels, idToggleRightPanels:
		a.togglePanelSide(id == idToggleLeftPanels)
	case idToggleBookmarks:
		a.toggleRightAuxiliary(auxiliaryBookmarks)
	case idToggleLayers:
		a.toggleRightAuxiliary(auxiliaryLayers)
	case idToggleSearchResults, idCloseSearchResults:
		a.toggleRightAuxiliary(auxiliaryResults)
		if id == idCloseSearchResults {
			setFocus.Call(a.resultsToggle)
		}
	case idFullscreen:
		a.toggleFullscreen()
	case idMinimize:
		showWindow.Call(a.window, 6)
	case idMaximize:
		a.toggleMaximized()
	case idCloseWindow:
		postMessage.Call(a.window, wmClose, 0, 0)
	case idSplitSeparate, idSplitCombined:
		if !a.busy && a.mode == idSplitTab {
			a.setSplitMode(id == idSplitCombined)
			a.layoutPanel()
		}
	case idSplitRun:
		a.splitDocument()
	case idSplitImport:
		a.importSplitNames()
	case idOCRRun:
		a.startOCR()
	case idOCRUndo:
		if !a.busy && a.view.lastDraftIs("ocr") {
			a.view.undo()
		}
	case idReload:
		if !a.busy && a.view.path != "" {
			if info, err := os.Stat(a.view.path); err == nil && a.mayReplaceDocument() {
				a.loadDocument(a.view.path, getText(a.password), info)
			} else if err != nil {
				a.report("Původní PDF nelze otevřít.")
			}
		}
	case idCertBrowse:
		a.chooseInput(a.cert, "Osobní certifikát PKCS#12\x00*.p12;*.pfx")
	case idTrustBrowse:
		a.chooseInput(a.trust, "Kořenové certifikáty\x00*.pem;*.cer;*.crt;*.der")
	case idExportIncludeNotes, idExportRemovePrintNotes:
		// BS_AUTOCHECKBOX already updates its native check state.
		if !a.busy {a.refreshExportContext()}
	case idOutline:
		if !a.currentExportContext().outlineAllowed{return}
		a.exportColors.clearConsent(a)
		a.setChecked(a.outline, !a.checked(a.outline))
		if a.checked(a.outline) {
			a.setChecked(a.decrypt, false)
		}
		a.layoutPanel()
	case idDecrypt:
		a.setChecked(a.decrypt, !a.checked(a.decrypt))
		if a.checked(a.decrypt) {
			a.exportColors.clearConsent(a)
			a.exportColors.mode.selectKey("")
			a.setChecked(a.outline, false)
		}
		a.layoutPanel()
	case idVisible:
		a.setChecked(a.visible, !a.checked(a.visible))
	case idResetExportOptions:
		a.applyExportOptions(defaults)
		a.updateExportOptions()
		a.layoutPanel()
	case idRun, idSign, idVerify, idProofApply:
		a.startAction(id)
	}
}

func (a *app) selectPages(req *request, scope, pageRange uintptr) bool {
	switch comboIndex(scope) {
	case exportCurrentPage:
		req.View.Pages = []int{a.view.page + 1}
	case exportThumbnails:
		selected := a.view.selectedPagePositions()
		if len(selected) == 0 {
			a.reportUI(uiOverviewEmpty)
			return false
		}
		for _, position := range selected {
			req.View.Pages = append(req.View.Pages, position+1)
		}
	case exportPageRanges:
		pages, err := parseExportPages(getText(pageRange), len(a.view.order))
		if err != nil {
			if pageError, ok := err.(exportPagesError); ok {
				a.reportUI(pageError.key, pageError.args...)
			} else {
				a.report(err.Error())
			}
			a.revealPropertyControl(pageRange)
			setFocus.Call(pageRange)
			a.revealFocusedControl()
			return false
		}
		req.View.Pages = pages
	}
	return true
}

func (a *app) startAction(id int) {
	if a.busy || !a.view.ready() {
		return
	}
	req := a.view.request("")
	var suffix string
	switch id {
	case idProofApply:
		req.Action, req.OpenResult = "transform", true
		if !a.proofColors.apply(a, a.proofColors.state(a), &req) {
			return
		}
		suffix = pdfConversionSuffix(req.ColorMode)
	case idRun:
		req.Action = "transform"
		preset := a.selectedExportPreset()
		if !a.selectPages(&req, a.exportScope, a.exportRange) {
			return
		}
		state := a.exportColors.state(a)
		if !a.exportColors.apply(a, state, &req) {
			return
		}
		key, ctx := state.key, state.context
		allPages:=len(req.View.Pages)==0
		noteOption,notesOK:=exportNoteChoice(req.Preset,a.exportNoteOptionAvailable(req.Preset,allPages),a.checked(a.exportIncludeNotes),a.exportPrintNoteOptionAvailable(req.Preset,allPages),a.checked(a.exportRemovePrintNotes))
		if !notesOK {a.reportUI(uiMessage("win32.ExportUI.PrintNotesUnavailable"));return}
		req.IncludeNotes=noteOption
		if !ctx.actionable(key,len(req.View.Pages)>0) {
			a.reportUI(uiSelectExportSettings)
			return
		}
		switch {
		case req.Preset != "":
			suffix = preset.Suffix
		case req.ColorMode != "":
			suffix = pdfConversionSuffix(req.ColorMode)
		case key != "":
			suffix = "-" + key
		case req.Decrypt:
			suffix = "-bez-hesla"
		}
		if req.Outline {
			suffix += "-krivky"
		}
		if len(req.View.Pages) > 0 {
			suffix += "-vyber"
		}
		if ctx.pdfwrite||ctx.flatten{
			warning:=uiMessage("win32.ExportUI.ConfirmRewrite")
			if ctx.flatten{warning=uiMessage("win32.ExportUI.ConfirmFlatten")}
			if notice(a.window,a.uiText(warning),0x134)!=6{return}
		}
	case idSign:
		req.Action, suffix = "sign", "-podepsano"
		req.Certificate = getText(a.cert)
		req.CertPassword, req.Visible = getText(a.certPass), a.checked(a.visible)
		if info, err := os.Stat(req.Certificate); err != nil || !info.Mode().IsRegular() {
			a.reportUI(uiSelectCertificate)
			return
		}
	case idVerify:
		req.Action, req.Trust = "verify", getText(a.trust)
	}
	if req.Action == "transform" {
		// Raster repair is consent for this request only.
		if req.AllowRaster {
			if id == idProofApply {
				a.proofColors.clearConsent(a)
			} else {
				a.exportColors.clearConsent(a)
			}
			a.layoutPanel()
		}
		a.startExportSelection(req, suffix)
		return
	}
	if req.Action != "verify" {
		if !a.chooseOutput(&req, suffix) {
			return
		}
		if a.view.changed() {
			a.view.includeEdits(&req)
		}
	}
	a.run(req)
}

func (a *app) updateActions() {
 a.syncActiveRulers()
 if a.refreshGuideInspector(){a.layout()}
 a.syncGuidePanel()
	documentReady := a.view.ready()
	if a.documentTools != documentReady {
		a.documentTools = documentReady
		if !documentReady {
			a.layoutAids.temporary = false
			switch a.mode {
			case idProofTab, idSignTab, idExportTab, idSaveDocumentAs, idSplitTab, idPagesTab, idLayoutAids, idSearchTab, idOCRTab, idTextTab, idObjectsTab:
				if a.tool == idFileTab {
					a.mode = idFileDetails
				} else {
					a.tool, a.mode = idBrowseTab, idBrowseTab
				}
			}
		}
		a.syncSearchAuxiliary()
		a.layout()
	}
	setEnabled(a.detailButtons[idPagesTab], documentReady && !a.readOnly)
	a.updateRecentActions()
	ready := !a.busy && documentReady
	for _, tab := range a.tabs {
		setEnabled(tab.button, !a.busy)
		setEnabled(tab.close, !a.busy)
		invalidate(tab.button)
	}
	setEnabled(a.tabList, !a.busy)
	setEnabled(a.ocr.undo, ready && a.view.lastDraftIs("ocr"))
	if !a.busy {
		visible:=ready && a.view.lastDraftIs("ocr")
		if visible!=a.ocr.undoVisible {
			a.ocr.undoVisible=visible
			if a.detailsTab()==idOCRTab {a.layoutPanel()}
		}
	}
	a.updateTextActions()
 if p:=&a.textTool.tools;ready && a.detailsTab()==idTextTab && p.mode!=0 && (p.tab!=a.activeTab || p.generation!=a.view.generation || p.mode==2 && p.pageOnly>0 && p.pageOnly!=a.view.page+1) {a.layoutPanel()}
 a.updateObjectActions()
	a.updateHistoryButtons()
	a.refreshPDFPanel(a.detailsTab())
	for _, button := range []uintptr{a.runButton, a.signButton, a.verifyButton, a.scanButton, a.splitButton, a.splitImport, a.splitSeparate, a.splitCombined, a.proofApply, a.ocr.start} {
		setEnabled(button, ready)
	}
	a.updateMergeActions()
	a.view.updateActions()
	a.view.restartSearchIfPending()
	if a.comparison.view!=nil {a.comparison.view.restartSearchIfPending()}
	a.updateComparisonNavigation()
}

func (a *app) reportStatus(message string) {
	if a.status!=0 && a.tooltipCaptions[a.status].label!=message { a.setTooltip(a.status,multiline(message)) }
	setText(a.status, strings.SplitN(message, "\n", 2)[0])
}

func (a *app) report(message string) {
	a.reportStatus(message)
	if target := a.activeReportField(); target != 0 {
		setText(target, multiline(message))
	}
}

func (a *app) activeReportField() uintptr {
	switch a.mode {
	case idSaveDocumentAs:
		return a.saveAs.report
	case idMergeTab:
		return a.merge.report
	case idExportTab:
		return a.exportReport
	case idSignTab:
		return a.signReport
	case idSplitTab:
		return a.splitReport
	case idTextTab:
		return a.textTool.report
    case idOCRTab:
		return a.ocr.report
    case idProofTab:
		return a.view.convertReport
	}
	return 0
}

func (a *app) run(req request) bool {
	if req.PageLocal && req.View != nil && (req.Action == "text_edit" || req.Action == "object_edit") {
		req.View.TrackWorkingTokens = a.view.workingTokens(req.View.Page)
	}
	if req.ReplaceSource {
		if a.beginJob(req, "Ukládám dokument…") {
			a.waitingOverwrite = true
			a.view.cancelSearch()
			a.comparison.view.cancelSearch()
			a.startOverwrite()
			return true
		}
		return false
	}
	if a.beginJob(req, "Zpracovávám dokument…") {
		if req.Action == "split" {
			a.waitingSplit = true
			a.startSplit()
		} else if req.Action == "transform" {
			progress := a.startExportProgress("prepare")
			a.launchJob(func() response { return runOperationWithProgress(context.Background(), req, progress.publish) })
		} else if req.Action == "text_edit" {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			a.cancelTextJob = cancel
			a.launchJob(func() response { return runOperationContext(ctx, req) })
		} else {
			a.launchJob(func() response { return runOperation(req) })
		}
		return true
	}
	return false
}

func (a *app) beginJob(req request, status string) bool {
	if a.readOnly {
		switch req.Action {
		case "font_restore", "text_batch", "text_edit", "object_edit", "ocr", "insert_pages", "merge", "split", "sign", "transform":
			return false
		}
	}
	if a.busy {
		return false
	}
	if req.Action != "merge" && req.Action != "merge_probe" && !a.view.sourceUnchanged() {
		message := "Vstupní PDF se změnilo. Otevřete je znovu."
		if req.Action == "transform" || req.Action == "export_target_probe" {
			a.reportExportFailure(req.Output, message)
		} else {
			a.report(message)
		}
		return false
	}
	a.pending, a.busy = req, true
	a.updateActions()
	a.reportStatus(status)
	return true
}

func (a *app) startOverwrite() {
	if !a.waitingOverwrite || a.view.hasRenderJobs() || a.comparison.view.hasRenderJobs() || a.view.search.task != nil || a.comparison.view.search.task != nil {
		return
	}
	a.waitingOverwrite = false
	req := a.pending
	pending := append(a.view.releaseReadersForOverwrite(), a.comparison.view.releaseReadersForOverwrite()...)
	a.launchJob(func() response {
		// An idle PDFium process may still hold a reader file. Wait here,
		// away from the UI thread, for its handles to close before replacing it.
		for _, done := range pending {
			<-done
		}
		return runOperation(req)
	})
}

func (a *app) launchJob(operation func() response) {
	go func() {
		a.results <- operation()
		postMessage.Call(a.window, wmJobFinished, 0, 0)
	}()
}

var operationErrorNotice = notice

func (a *app) finish(result response) {
	req := a.pending
	if req.Action == "export_target_probe" && a.exportProbe != nil {
		a.finishExportSelection(result)
		return
	}
	if req.Action == "transform" {
		a.stopExportProgress()
	}
	if a.cancelTextJob != nil {
		a.cancelTextJob()
		a.cancelTextJob = nil
	}
	a.busy = false
	a.pending = request{}
	if req.Action == "save_font_subset" || req.Action == "save_font_full" || req.Action == "save_font_family" {
		a.finishSubsetCopy(result)
		return
	}
	if req.Action == "text_redaction_copy" {
		a.updateActions()
		a.view.schedule()
		a.reportStatus("")
		if result.Status != "ok" {
			notice(a.window, a.uiText("win32.redact.failed")+"\r\n"+result.Message, 0x30)
		} else {
			notice(a.window, a.uiText("win32.redact.done")+"\r\n"+req.Output, 0x40)
		}
		return
	}
	if req.Action == "text_redaction_preview" {
		a.updateActions()
		a.view.schedule()
		a.reportStatus("")
		path, _ := a.view.readSource()
		if result.Status != "ok" || result.View == nil || path != req.Input || !a.view.sourceUnchanged() ||
			!result.View.Redaction.show(a.window, a.uiLocale, redactionCallback) {
			notice(a.window, a.uiText("win32.redact.invalid"), 0x30)
		} else if result.View.Redaction.save {
			a.saveRedaction(req, result.View.Redaction)
		}
		return
	}
	if req.Action == "reader_notes" {
		a.updateActions()
		a.view.schedule()
		a.reportStatus("")
		if result.Status != "ok" { a.report(a.uiText(uiReadNotesFailed)); return }
		if result.Message == "" { result.Message = a.uiText(uiReadNoNotes) }
		notice(a.window, a.uiText(uiReadPageNotes)+"\r\n\r\n"+result.Message, 0x40)
		return
	}
	if req.Action == "split_name_import" {
		a.finishSplitNamesImport(result)
		a.updateActions()
		a.view.schedule()
		return
	}
	if req.Action == "merge_probe" {
		a.finishMergeProbe(result)
		a.updateActions()
		a.view.schedule()
		return
	}
	if req.Action == "insert_probe" {
		a.finishInsertProbe(req, result)
		a.updateActions()
		a.view.schedule()
		return
	}

	draft := req.Action=="text_batch" || req.Action=="font_restore" || req.Action == "ocr" || req.Action == "text_edit" || req.Action == "insert_pages" || req.Action == "object_edit"
	if result.Status == "merge_encrypted" {
		question := "Uložit sloučené PDF bez šifrování?"
		if req.InsertPages != nil {
			question = "Vložit vybrané strany do nešifrovaného PDF?"
		}
		if notice(a.window, result.Message+"\n\n"+question, 0x134) == 6 {
			req.AllowUnencryptedMerge = true
			if a.run(req) {
				return
			}
		}
		result.Message = "Sloučení zrušeno."
		if req.InsertPages != nil {
			result.Message = "Vložení stránek zrušeno."
		}
	}
	if result.Status == "signed_pdf" && req.SaveAsCopy {
		// A converted working copy must never retry with ClearSignatures.
		result = operationError(a.uiText("win32.SaveAs.Protected"))
	}
	if result.Status == "signed_pdf" {
		message := result.Message
		question := "Uložit kopii bez původních podpisů?"
		if req.Action == "split" {
			question = "Uložit vybrané strany bez původních podpisů?"
		}
		if req.Action == "merge" {
			question = "Sloučit dokumenty do jednoho PDF bez původních podpisů?"
		}
		if req.Action == "ocr" {
			question = "Použít OCR v pracovní kartě bez původních podpisů?"
		}
		if req.Action == "text_edit" {
			question = "Použít úpravu textu v pracovní kartě bez původních podpisů?"
		}
		if req.Action == "object_edit" {
			question = "Použít úpravu objektu v pracovní kartě bez původních podpisů?"
		}
		if req.InsertPages != nil {
			question = "Vložit strany do pracovní karty bez původních podpisů cílového PDF?"
		}
		if req.ReplaceSource {
			message = "Původní PDF obsahuje digitální podpis."
			question = "Přepsat původní soubor a odstranit jeho stávající podpisy?"
		}
		if notice(a.window, message+"\n\n"+question, 0x134) == 6 {
			req.ClearSignatures = true
			if a.run(req) {
				return
			}
		}
		result.Message = "Uložení zrušeno."
	}
	if draft {
		nudge := a.view.canvasNudge
		if result.Status == "ok" && !a.applyDocumentDraft(req, result) {
			result = operationError("Upravené PDF se nepodařilo načíst do pracovní karty.")
		}
		if result.Status != "ok" || !a.view.contentMove.settling {
			a.view.cancelCanvasContentMove()
		}
        a.draftDamage = nil
        if result.Status != "ok" {
            a.view.canvasNudge = nil
            a.retiredDrafts = append(a.retiredDrafts, req.Output)
		} else if req.ObjectEdit != nil && req.ObjectEdit.RetainSelection {
			var queued textPoint
			if nudge != nil {
				queued = nudge.queued
			}
			a.view.restoreEditedCanvasSelection(result.View.MovedSelection, queued)
		}
    }
	if result.Status == "ok" && req.Action == "transform" {
		info, err := os.Stat(req.Output)
		if err != nil || !info.Mode().IsRegular() {
			result = operationError(a.uiText(exportOutputMissing))
		}
	}
	if result.Status == "ok" && req.Output != "" && !req.ReplaceSource && !draft {
		a.lastOutput, a.lastPassword = req.Output, ""
		if req.Action == "save_document" || req.Action == "split" ||
			(req.Action == "transform" && (req.Preset == "export" ||
				(req.Preset == "" && !req.Gray && !req.Outline && req.Profile == "" && !req.Decrypt))) {
			a.lastPassword = req.PDFPassword
		}
	}
	if result.Status == "ok" && req.Action == "save_document" {
		if !a.reopenSaved(req) {
			result = operationError("PDF bylo uloženo, ale nepodařilo se znovu otevřít. Karta zůstala otevřená.")
		}
	} else if result.Status == "ok" && req.OpenResult {
		a.openDocument(req.Output, a.lastPassword)
		if req.Action == "transform" {
			info, err := os.Stat(req.Output)
			if err != nil || !info.Mode().IsRegular() {
				result = operationError(a.uiText(exportOutputMissing))
			} else if tab := a.openedFile(req.Output, info); tab == nil || a.activeTab != tab {
				result = operationError("PDF bylo uloženo. Jeho kartu se nepodařilo otevřít.")
			}
		}
	}
	if result.Status == "ok" && req.Action == "scan" && result.View != nil {
		a.view.showScan(result.View, req.View.Box)
		a.reportStatus("Kontrola tiskových desek dokončena.")
	} else {
		message := result.Message
		if result.Status == "ok" && req.Output != "" && !draft {
			message += "\n" + req.Output
		}
		a.reportStatus(message)
		if req.Action == "sign" || req.Action == "verify" {
			setText(a.signReport, multiline(message))
		}
		if req.Action == "scan" {
			setText(a.view.scanReport, multiline(message))
		}
		if req.Action == "transform" {
			target := a.exportReport
			if req.SaveAsCopy {
				if result.Status == "ok" {
					a.saveAs.reset(a)
				}
				target = a.saveAs.report
			} else if req.OpenResult {
				target = a.view.convertReport
			}
			setText(target, multiline(message))
		}
		if req.Action == "split" {
			if result.Status == "ok" && req.OutputDir != "" {
				message += "\n" + req.OutputDir
			}
			setText(a.splitReport, multiline(message))
		}
		if req.Action == "merge" {
			setText(a.merge.report, multiline(message))
		}
		if req.Action == "ocr" {
			setText(a.ocr.report, multiline(message))
		}
		if req.Action == "text_batch" || req.Action=="font_restore" || req.Action == "text_edit" || len(req.OCRRegion) > 0 {
			setText(a.textTool.report, multiline(message))
		}
	}
	if req.Action == "sign" {
		setText(a.certPass, "")
	}
	if result.Status == "error" && req.Action == "transform" {
		a.showExportFailure(req.Output, result.Message)
	}
	if result.Status == "error" && req.Action=="text_batch" && a.offerTermCollision(req, result) {
        // The panel keeps the batch editable and offers a direct jump.
    } else if result.Status == "error" && (req.Action=="text_batch" || req.Action=="font_restore" || req.Action == "save_document" || req.Action == "print_page" || req.Action == "insert_pages" || req.Action == "object_edit") {
		operationErrorNotice(a.window, result.Message, 0x10)
	}
	a.updateActions()
	if active, _, _ := user32.NewProc("GetForegroundWindow").Call(); active == a.window {
		focus, _, _ := user32.NewProc("GetFocus").Call()
		if enabled, _, _ := user32.NewProc("IsWindowEnabled").Call(focus); enabled == 0 {
			setFocus.Call(a.window)
		}
	}
	a.view.schedule()
	if req.Action == "split" && a.comparisonVisible() {
		a.comparison.view.schedule()
	}
	a.pruneDrafts()
	if req.Action == "text_edit" {
		next := a.textTool.afterEdit
		a.textTool.afterEdit = nil
		if a.closeAfterTextJob {
			a.closeAfterTextJob = false
			a.closeWindow()
			return
		}
		if result.Status == "ok" && next != nil {
			next(result.View.WrittenTextBlock)
			return
		}
	}
	if a.closing != nil {
		if result.Status == "ok" && req.Action == "save_document" {
			a.continueCloseDocuments()
		} else {
			a.closing = nil
		}
	}
}

func (a *app) handleInput(msg *winMessage) bool {
	if v := a.view; v != nil && v.pageDrag.overview {
		switch msg.message {
		case 0x0100: // WM_KEYDOWN: don't navigate or edit underneath a captured drag.
			if msg.wParam == 0x1b { v.endPageDrag() }
			return true
		case 0x020a, 0x020e:
			return true
		}
	}
 if h:=a.layoutAids.guides.position.handle;h!=0{
  if msg.message==0x020a||msg.message==0x020e||msg.message==0x0201&&msg.window!=h||msg.message==0x00a1{a.closeGuidePosition(true,false)
  }else if msg.window==h{
   if msg.message==0x0100&&(msg.wParam==0x0d||msg.wParam==0x1b||msg.wParam==9){
    a.closeGuidePosition(msg.wParam!=0x1b,true)
    return true
   }
   return false
  }
 }
 if a.layoutAids.guideClickRelease{
  if msg.message==0x0202{a.layoutAids.guideClickRelease=false;return true}
  if msg.message==0x0201||msg.message==0x0204||msg.message==0x0207||msg.message==0x001f||msg.message==0x0100&&msg.wParam==0x1b{a.layoutAids.guideClickRelease=false}
 }
 if a.guideContextStripInput(msg){return true}
 if a.guideGesture.view!=nil {
  // While a guide owns the pointer, no PDF edit or shortcut may run.
  // Modifier key changes are harmless; the drag mode is pinned at down.
  if msg.message==0x0100||msg.message==0x0104{
   if msg.wParam==0x1b{a.cancelNativeGuide();a.layoutAids.guideClickRelease=true}
   return true
  }
  if msg.message==0x020a||msg.message==0x020e||msg.message==0x0204||msg.message==0x0205||msg.message==0x0207||msg.message==0x0208{return true}
  // Owned release must reach wndProc, not the ruler corner popup.
  if msg.window==a.window&&msg.message==0x0202{return false}
 }
 if msg.message==0x0100 && msg.wParam==0x1b && a.exportProbe!=nil {
  a.exportProbe.cancel()
  a.reportStatus("Kontrola cílového souboru zrušena.")
  return true
 }
 if a.guidePanelInput(msg){return true}
	// A captured pan can end outside the page, including over a ruler
	// corner. Route the release to the reader before processing popups.
	if msg.window == a.window && msg.message == 0x0202 && a.handDragging() {
		return false
	}
	if a.view!=nil && a.view.proofPlateInput(msg) {return true}
	// Some keyboard/wheel messages are consumed before the child subclass.
	if msg.message==0x0100 || msg.message==0x0104 || msg.message==0x020a || msg.message==0x020e ||
		msg.message==0x0201 || msg.message==0x0204 || msg.message==0x0207 {
		a.clearLayerRowTooltip()
	}
	if a.rulerInput(msg) || a.headerHoverInput(msg) || a.propertyHelpInput(msg) || a.fileMenuInput(msg) || a.recentContextInput(msg) || a.thumbnailContextInput(msg) || a.documentMouseContext(msg) {
		return true
	}
	if msg.message == 0x020a { // WM_MOUSEWHEEL
		pos := point{int32(int16(msg.lParam)), int32(int16(msg.lParam >> 16))}
		user32.NewProc("ScreenToClient").Call(a.window, uintptr(unsafe.Pointer(&pos)))
		delta, control := int(int16(msg.wParam>>16)), msg.wParam&8 != 0
		var reader *documentView
		switch {
		case a.comparisonVisible() && contains(a.comparison.view.viewport, pos.x, pos.y):
			reader = a.comparison.view
		case contains(a.view.viewport, pos.x, pos.y):
			reader = a.view
		}
		if reader != nil {
			if reader == a.view && !control && a.zoomCropImage(float64(delta)/120, &pos) {
				return true
			}
			if !control && a.wheelTargetsEdit(msg.window) {
				reader.pageWheel = pageWheelGesture{}
				return false
			}
			if reader != a.view {
				a.activateComparisonWheel(delta, control, pos, msg.time)
			} else {
				reader.wheel(delta, control, pos, msg.time)
			}
			return true
		}
		if contains(a.thumbnailArea, pos.x, pos.y) || contains(a.comparison.thumbnailArea, pos.x, pos.y) {
			return a.wheelSettings(msg.lParam, delta, control)
		}
		if !control && (contains(a.rightAuxArea, pos.x, pos.y) ||
			(!a.full && a.settingsWidth > 0 && pos.x >= a.detailsArea.left && pos.x < int32(a.width) &&
				pos.y >= a.viewport.top && pos.y < a.viewport.bottom)) {
			return a.wheelSettings(msg.lParam, delta, false)
		}
	}
	if msg.message != 0x0100 {
		return false
	}
	if msg.wParam == 0x1b && msg.window == a.window && !a.full && a.commandBar.hand {
		if !a.cancelCanvasSelections() && !a.cancelPageDrag() {
			a.setHandTool(false)
		}
		return true
	}
	if !a.readOnly && a.magnetShortcut(msg){return true}
	if a.guideInspectorEscape(msg){return true}
	if a.footerPageInput(msg) { return true }
	if msg.wParam==0x0d && a.comparisonSearchChanged(msg.window) {return true}
	if !a.readOnly && (a.layerOrderKey(msg) || a.groupKey(msg) || a.layerKey(msg)) {
		return true
	}
	if msg.wParam == 0x1b && a.readOnly && a.focusedDocumentView().hasReadingSelection() {
		v := a.focusedDocumentView()
		v.readingSelection = readingSelection{}
		v.invalidateCanvas()
		return true
	}
	if msg.wParam == 0x1b && a.escapeCanvas(msg.window) {
		return true
	}
	if msg.wParam == 0x1b && (msg.window == a.window && a.cancelCanvasSelections() || a.cancelPageDrag()) {
		return true
	}
	// Escape cancels an active gesture first (above). Otherwise dismiss
	// the temporary properties before clearing a committed selection.
	if msg.wParam==0x1b && !a.full && a.layoutAids.temporary &&
		(msg.window==a.window || msg.window==a.sidebar || msg.window==a.sidebarTitle || msg.window==a.layoutAids.grid || msg.window==a.layoutAids.rulers || a.layoutAids.guideTemporary) {
		if a.dismissLayoutAids() { setFocus.Call(a.window); return true }
	}
	if msg.wParam == 0x1b && msg.window == a.window && !a.full {
		v := a.focusedDocumentView()
		previous := v.captureCanvasSelection()
		if v.clearCanvasContent() {
			v.rememberCanvasSelection(&previous)
			return true
		}
	}
	if msg.wParam == 0x0d && msg.window == a.window && !keyDown(0x11) && !keyDown(0x12) {
		v := a.focusedDocumentView()
		if v.selection.active() && polygonSelectionMode(v.selection.pick.mode) {
			v.finishCanvasSelection()
			return true
		}
		if v.overview {
			v.fitOverviewSelection()
			return true
		}
	}
	if !a.readOnly && a.guideCanvasDelete(msg){return true}
	if !a.readOnly && (a.objectKey(msg) || a.textKey(msg)) || a.documentKey(msg) {
		return true
	}
	if msg.wParam == 0x0d && a.mode == idTextTab && a.textTool.inline.visible && !a.busy {
		p := &a.textTool
		switch msg.window {
		case p.size, p.width, p.leading, p.tracking, p.baselineShift, p.charScale, p.wordSpace:
			a.focusInlineEditor()
			return true
		}
		if slices.Contains(p.paragraphFields[:], msg.window) {
			a.focusInlineEditor()
			return true
		}
	}
	if msg.wParam == 0x0d && msg.window == a.view.moveTarget {
		a.view.moveToPosition()
		return true
	}
	if msg.wParam == 0x0d && msg.window == a.recent.list {
		a.openRecentFile()
		return true
	}
	if msg.wParam == 0x0d && msg.window == a.view.bookmarkPanel.list {
		a.view.goToBookmark()
		return true
	}
	if msg.wParam == 0x0d {
		p := &a.view.search
		switch msg.window {
		case p.input, a.commandBar.searchEdit:
			a.view.queueSearch(getText(msg.window))
			return true
		case p.list:
			a.view.jumpToSearch(p.selected())
			return true
		}
	}
	if msg.wParam == 0x2e && msg.window == a.view.pageList && a.mode == idPagesTab {
		a.view.deleteSelectedPages()
		return true
	}
	ctrl, _, _ := user32.NewProc("GetKeyState").Call(0x11)
	if ctrl&0x8000 != 0 {
		switch msg.wParam {
		case 'O':
			a.openDialog()
			return true
		case 'F':
			a.showSearch()
			return true
		case 'W':
			a.closeDocument()
			return true
		case 9:
			shift, _, _ := user32.NewProc("GetKeyState").Call(0x10)
			step := 1
			if shift&0x8000 != 0 {
				step = -1
			}
			a.stepDocumentTab(step)
			return true
		case 'S':
			shift, _, _ := user32.NewProc("GetKeyState").Call(0x10)
			if shift&0x8000 != 0 {
				a.showSaveAs()
			} else {
				a.saveDocument(false)
			}
			return true
		case 'P':
			a.printDocument()
			return true
		}
	}
	switch msg.wParam {
	case 0x72: // F3
		if a.mode == idSearchTab || msg.window == a.view.search.list {
			shift, _, _ := user32.NewProc("GetKeyState").Call(0x10)
			step := 1
			if shift&0x8000 != 0 {
				step = -1
			}
			a.view.stepSearch(step)
			return true
		}
	case 0x7a: // F11
		a.toggleFullscreen()
		return true
	case 0x1b: // Escape
		if a.full {
			a.toggleFullscreen()
			return true
		}
		if a.dismissLayoutAids() {
			setFocus.Call(a.window)
			return true
		}
		if a.mode == idSaveDocumentAs && (!a.busy || a.saveAs.job != nil) {
			a.cancelSaveAs()
			return true
		}
		if a.mode == idSearchTab {
			a.activate(idBrowseTab)
			setFocus.Call(a.window)
			return true
		}
	}
	if msg.window == a.window || a.full {
		if a.comparisonVisible() && a.comparison.canvasFocused {
			return a.comparison.view.key(msg.wParam)
		}
		return a.view.key(msg.wParam)
	}
	return false
}

func (a *app) wheelTargetsEdit(receiver uintptr) bool {
	focus, _, _ := user32.NewProc("GetFocus").Call()
	return a.writableEdit(focus) || (receiver != focus && a.writableEdit(receiver))
}

func (a *app) writableEdit(handle uintptr) bool {
	if handle == 0 || handle == a.window || a.readOnlyFields[handle] {
		return false
	}
	if handle == a.textTool.inline.handle {
		return true
	}
	var name [16]uint16
	user32.NewProc("GetClassNameW").Call(handle, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
	return strings.EqualFold(syscall.UTF16ToString(name[:]), "Edit")
}
