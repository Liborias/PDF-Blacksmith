package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"
	"unsafe"
)

const (
	idReaderPrevious = 300 + iota
	idReaderNext
	idReaderGo
	idReaderFit
	idReaderZoomOut
	idReaderZoomIn
	idReaderFlow
	idReaderScreenBox
	idReaderProofBox
	idReaderProof
	idReaderPlateList
	idReaderAll
	idReaderNone
	idReaderScan
	idReaderPageList
	idReaderRotateLeft
	idReaderRotateRight
	idReaderMoveBack
	idReaderMoveAhead
	idReaderUndo
	idReaderSave
	idReaderMoveTo
	idReaderDeletePages
	idReaderScanSelection
	idReaderProofDisplay
	idReaderIsolatePlate
)

const (
	wmReaderFinished          = 0x8002
	readerZoomTimer           = 2
	readerComparisonZoomTimer = 3
	zoomSettleDelay           = 65 * time.Millisecond
)

type printBitmap struct {
	width, height int
	pixels        []byte
}

type bitmapHeader struct {
	size                        uint32
	width, height               int32
	planes, bits                uint16
	compression, imageSize      uint32
	xPixels, yPixels            int32
	colorsUsed, colorsImportant uint32
}

func decodePrintBitmap(data []byte) (*printBitmap, error) {
	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	bounds := decoded.Bounds()
	result := &printBitmap{width: bounds.Dx(), height: bounds.Dy(),
		pixels: make([]byte, bounds.Dx()*bounds.Dy()*4)}
	if rgba, ok := decoded.(*image.RGBA); ok {
		rowSize := result.width * 4
		for y := range result.height {
			src := rgba.Pix[y*rgba.Stride : y*rgba.Stride+rowSize]
			dst := result.pixels[y*rowSize : (y+1)*rowSize]
			for i := 0; i < rowSize; i += 4 {
				dst[i], dst[i+1], dst[i+2], dst[i+3] = src[i+2], src[i+1], src[i], src[i+3]
			}
		}
		return result, nil
	}
	for y := range result.height {
		for x := range result.width {
			r, g, b, alpha := decoded.At(x+bounds.Min.X, y+bounds.Min.Y).RGBA()
			offset := (y*result.width + x) * 4
			result.pixels[offset], result.pixels[offset+1], result.pixels[offset+2], result.pixels[offset+3] = byte(b>>8), byte(g>>8), byte(r>>8), byte(alpha>>8)
		}
	}
	return result, nil
}

func plateCaption(name string) string {
	switch name {
	case "Cyan":
		return "Cyan (C)"
	case "Magenta":
		return "Magenta (M)"
	case "Yellow":
		return "Yellow (Y)"
	case "Black":
		return "Black (K)"
	default:
		return name + " · přímá"
	}
}

// Process swatches are stable identifiers, not a proof of printed color.
// Spot swatches are shown only when Ghostscript supplies a real equivalent.
func proofPlateSwatch(plate plateInfo) (paletteColor, bool) {
	switch plate.Name {
	case "Cyan": return paletteColor{0,183,209}, true
	case "Magenta": return paletteColor{204,56,148}, true
	case "Yellow": return paletteColor{223,197,55}, true
	case "Black": return paletteColor{22,22,22}, true
	}
	c:=plate.PreviewCMYK
	if len(c)!=4 { return paletteColor{},false }
	for _,n:=range c { if n<0 || n>32760 { return paletteColor{},false } }
	channel:=func(n int) uint8 { return uint8(math.Round(255*(1-float64(n)/32760)*(1-float64(c[3])/32760))) }
	return paletteColor{channel(c[0]),channel(c[1]),channel(c[2])},true
}

func coverageText(plate plateInfo) string {
	if plate.Active && plate.Coverage < 0.01 {
		return "<0,01 %"
	}
	return strings.Replace(fmt.Sprintf("%.2f %%", plate.Coverage), ".", ",", 1)
}

func plateRow(plate plateInfo) string {
	maximum := strings.Replace(fmt.Sprintf("%.1f", plate.Maximum), ".", ",", 1)
	return fmt.Sprintf("%s    %s  /  max %s %%", plateCaption(plate.Name), coverageText(plate), maximum)
}

func (v *documentView) drawListRow(item *buttonDraw) bool {
	if v.drawBookmarkRow(item) {
		return true
	}
	if item.controlType != 2 || (item.handle != v.list && item.handle != v.pageList) { // ODT_LISTBOX
		return false
	}
	bounds := item.bounds
	fillColor(item.dc, bounds, panelColor)
	index := int(item.itemID)
	selected := item.state&1 != 0
	foreground := textColor
	if selected {
		foreground = selectionColor
	}
	var label string
	if item.handle == v.pageList {
		if index >= len(v.order) {
			return true
		}
		v.drawPageThumbnail(item, index, foreground)
		return true
	} else {
		if index >= len(v.plates) {
			return true
		}
		plate := v.plates[index]
		label = plateRow(plate)
		action:=v.proofSoloRect(bounds)
		left, size := int32(v.app.scale(7)), int32(v.app.scale(16))
		top := bounds.top + (bounds.bottom-bounds.top-size)/2
		check := rect{bounds.left + left, top, bounds.left + left + size, top + size}
		// Visibility is independent of whether the current page uses ink
		// on this plate. Keep labels readable in either visibility state.
		foreground = textColor
		if selected {
			fillColor(item.dc, item.bounds, uiColors["toolbarActive"])
		}
		edge, background := divider, panelColor
		if selected {
			edge, background = uiColors["accentStrong"], uiColors["toolbarActive"]
		}
		rounded(item.dc, check, v.app.scale(5), background, edge)
		if selected {
			drawCheck(item.dc, check, foreground)
		}
		if !plate.Active && !selected {
			foreground = mutedColor
		}
		if swatch,ok:=proofPlateSwatch(plate); ok && bounds.right-bounds.left>=int32(v.app.scale(70)) {
			x:=bounds.left+int32(v.app.scale(28))
			h:=int32(v.app.scale(13))
			y:=bounds.top+(bounds.bottom-bounds.top-h)/2
			rounded(item.dc,rect{x,y,x+int32(v.app.scale(16)),y+h},v.app.scale(2),swatch,divider)
			bounds.left += int32(v.app.scale(50))
		} else {
			bounds.left += int32(v.app.scale(30))
		}
		if action.right>action.left {
			bg:=panelColor
			caption:=v.app.uiText(uiProofIsolate)
			if v.proofSolo==plate.Name {bg=uiColors["toolbarActive"];caption=v.app.uiText(uiMessage("win32.properties.ProofRestorePlates"))}
			rounded(item.dc,action,v.app.scale(3),bg,divider)
			drawText(item.dc,caption,action,v.app.normalFont,textColor,1)
			bounds.right=action.left-int32(v.app.scale(3))
		}
	}
	drawText(item.dc, label, bounds, v.app.normalFont, foreground, 0x8000)
	if item.state&16 != 0 {
		v.app.drawFocus(item.dc, item.bounds)
	}
	return true
}

func pageRanges(pages []int) string {
	slices.Sort(pages)
	parts := make([]string, 0, len(pages))
	for index := 0; index < len(pages); {
		start := pages[index]
		end := start
		index++
		for index < len(pages) && pages[index] == end+1 {
			end = pages[index]
			index++
		}
		if start == end {
			parts = append(parts, strconv.Itoa(start))
		} else {
			parts = append(parts, fmt.Sprintf("%d–%d", start, end))
		}
	}
	return strings.Join(parts, ", ")
}

func (v *documentView) showScan(result *viewResponse, box string) {
	index := make(map[int]int, len(v.order))
	for position, page := range v.order {
		index[page] = position + 1
	}
	lines := []string{fmt.Sprintf("%d stran · nejméně %d dpi", result.Pages, result.DPI)}
	areas := map[string]uiMessage{"media": uiMediaBox, "crop": uiCropBox, "trim": uiTrimBox, "bleed": uiBleedBox}
	if area := areas[box]; area != "" {
		lines = append(lines, v.app.uiText(area)+" · "+result.Simulation)
	}
	if check := result.TACCheck; check != nil {
		lines = append(lines, check.reportLines(v.app.uiLocale, v.order, result.Pages)...)
	}
	if len(result.UsedPlates) == 0 {
		lines = append(lines, "Ve vykreslené ploše nebyl nalezen tiskový bod.")
	}
	for _, plate := range result.UsedPlates {
		pages := make([]int, 0, len(plate.Pages))
		for _, original := range plate.Pages {
			pages = append(pages, index[original])
		}
		lines = append(lines, plateCaption(plate.Name)+"   str. "+pageRanges(pages))
	}
	setText(v.scanReport, multiline(strings.Join(lines, "\n")))
}

type pageEdit struct {
	page             int
	order, selection []int
	rotations        []pageRotation
	bookmarks        []pdfBookmark
	bookmarkSelection int
	draftBase *documentContent
	draftAction string
	visuallyUnchanged bool
	changedPages []int
	memberOrder *layerMemberEdit
	damage       *pageDamage
}

type pageRotation struct{ number, angle int }

type readerFrame struct {
	image  *printBitmap
	proof  *viewResponse
	pixels int
	scale float64
}

func (f readerFrame) bytes() int64 {
	var cost int64
	if f.image != nil {
		cost = int64(len(f.image.pixels))
	}
	if f.proof != nil {
		cost += f.proof.PlateTones.storedBytes()
	}
	return cost
}

type readerTask struct {
	generation   int
	page, pixels int
	background   bool
	tile         *screenTile
	patch        *screenTile
}

type readerJob struct {
	cropRevision uint64
	cropCoverage searchRect
	textFrame uint64
	dragSerial uint64
	objectPage              int
	objectSerial            uint64
	readerTask
	action string
	result response
	frame  readerFrame
}

type documentContent struct {
    redacted bool
    fontHistory []fontChange
	path, password, draft                        string
	original, draftInfo                          os.FileInfo
	sizes                                        []map[string][2]float64
	geometry                                     []readerPageGeometry // immutable, indexed by source page
 guides layoutGuideState // Working metadata, persisted only by explicit extended Save As.
	intent                                       string
	order, rotations, savedOrder, savedRotations  []int
	history                                      []pageEdit
	bookmarks, savedBookmarks                    []pdfBookmark
	page, reference                              int
	pageSelection                                []int
	overview                                     bool
	overviewScale                                float64
	overviewScroll, overviewAnchor               int
	thumbnailScale                               int
	fitMode                                      readingZoomMode
	continuous, describing, invalidSource        bool
	zoom                                         float64
	hidden                                       map[string]bool
	workingPages                                 map[int]map[inventoryTarget]workingItemState
	proofDisplay int
	proofSolo string
	proofBeforeSolo map[string]bool
	proofSoloPage int
}

func emptyDocument() documentContent {
	return documentContent{fitMode: readingZoomFitPage, thumbnailScale: 32, overviewScale: 1, hidden: make(map[string]bool)}
}

type documentView struct {
	readingSelection readingSelection
 guideSelection layoutGuideSelection // transient reader-role selection
	pageContextMask uint8
	documentContent
	app                                                                        *app
	secondary                                                                  bool
	secondaryBox                                                               int
	thumbnailSidebar                                                           uintptr
	readerError                                                                string
	nativeText                                                                 textProbeState
	objectProbe                                                                objectProbeState
	selection                                                                  canvasSelectionGesture
	mixed                                                                      mixedCanvasSelection
	contentMove                                                                canvasContentMove
	canvasNudge *canvasNudgeState
	moveSerial                                                                 uint64
	selectionHistory canvasSelectionHistory
	regionText                                                                 *textPage
	dragStart                                                                  point
	dragMoved                                                                  bool
	engine, prefetchEngine                                                     *readerEngine
	readerShutdown                                                             []<-chan struct{}
	bookmarkPanel                                                              bookmarkPanel
	search                                                                     searchPanel
	pageDrag                                                                   thumbnailDrag
	thumbnailPanelPixels                                                       int
	thumbnailZoomRemainder                                                     int
	thumbnailFeedbackPage, thumbnailFeedbackCount                             int
	thumbnailFeedbackActive                                                    bool
	thumbnailHoverRow int // 1-based; zero means no pointer feedback.
	overviewGrid                                                               overviewLayout
	overviewBar                                                                *panelScrollbar
	overviewFit                                                                uintptr
	viewport                                                                   rect
	readerArea                                                                 rect // unreserved local reader bounds
	rulerStrips                                                                rulerStripLayout
	spread                                                                     readingLayout
	scrollX, scrollY                                                           float64
	dragging                                                                   bool
	dragX, dragY                                                               int32
	pageWheel                                                                  pageWheelGesture
	generation                                                                 int
	running                                                                    bool
	reading, printPreview, thumbnails                                          pageCache
	visibleDetails                                                             []screenTile
	rasterDamage                                                               map[screenTile]searchRect
	detailFrames                                                               map[screenTile]detailFrame
	failedDetails                                                              map[screenTile]bool
	detailClock                                                                uint64
	detailBytes                                                                int64
	canvas                                                                     viewportSurface
	canvasDirtyArea rect
	canvasDirty                                                                bool
	zoomDeadline                                                               time.Time
	cacheLimit                                                                 int64
	prefetch                                                                   readerTask
	prefetchAction string
	prefetchFailed                                                             map[int]bool
	jobs                                                                       chan readerJob
	profiles                                                                   []string
	plates                                                                     []plateInfo
	proofPage                                                                  int
	previous, next, jump, pageInput, location, zoomOut, zoomIn, zoomLabel, fit uintptr
	footerSelection uintptr
	flow, screenBox, proofBox, proof, list, pageList, documentInfo             uintptr
	outputInfo, sample, maximumTAC, scanReport, all, none                                  uintptr
	proofTACLimit, proofTACStatus uintptr
	proofCursorField                                                           uintptr
	proofCursor                                                                proofCursorState
	proofDisplayCombo, isolatePlate uintptr
	proofDisplayHelp, proofCoverageHelp uintptr
	proofRowMouse bool
	convertReport            uintptr
	thumbnailHeading, thumbnailHint, scanSelection                             uintptr
	left, right, back, ahead, undoButton, save                                 uintptr
	moveLabel, moveTarget, moveButton, deleteButton                            uintptr
}

func newDocumentView(a *app) *documentView {
	return &documentView{app: a, documentContent: emptyDocument(), proofPage: -1, jobs: make(chan readerJob, 2)}
}

var readingZoomChoices = [...]readingZoomMode{readingZoomFitPage, readingZoomFitWidth, readingZoomActual, readingZoomManual}

func (v *documentView) buildToolbar() {
	a := v.app
	v.previous = a.button("‹", idReaderPrevious, 0, 0, 35, 0)
	v.pageInput = a.edit(0, 0, 48, false)
	v.next = a.button("›", idReaderNext, 0, 0, 35, 0)
	v.location = a.label("", 0, 0, 57, false)
	v.footerSelection = a.label("",0,0,120,false)
	v.jump = a.shellButton(uiGoToPage, idReaderGo, 65, 0)
	v.zoomOut = a.button("−", idReaderZoomOut, 0, 0, 36, 0)
	v.zoomLabel = a.label("", 0, 0, 56, false)
	v.zoomIn = a.button("+", idReaderZoomIn, 0, 0, 36, 0)
	v.fit = a.uiCombo(idReaderFit, 0, 0, 158, []uiMessage{uiWholePage, uiPageWidth, uiZoom100, uiCustomZoom})
	v.overviewFit = a.shellButton(uiOverviewFit, idFitOverviewPage, 156, 0)
	v.overviewBar = a.addPanelScrollbar(a.window, v.scrollOverview)
	a.localizeReaderHelp()
}

func (a *app) localizeReaderHelp() {
	v := a.view
	for _, entry := range []struct {
		handle uintptr
		key    uiMessage
	}{
		{v.previous, uiPreviousPage}, {v.next, uiNextPage}, {v.pageInput, uiGoToPage},
		{v.zoomOut, uiZoomOut}, {v.zoomIn, uiZoomIn}, {v.fit, uiView},
	} {
		a.setTooltip(entry.handle, a.uiText(entry.key))
	}
}

// The reader's old footer handles remain as internal state for existing
// handlers. Navigation, zoom and fit actions live in the header/View menu.
func (v *documentView) layoutToolbar() {}

func (v *documentView) showToolbar(_ uintptr) {
	for _, h := range []uintptr{v.previous,v.next,v.jump,v.pageInput,v.location,v.footerSelection,v.zoomOut,v.zoomIn,v.zoomLabel,v.fit,v.overviewFit} {
		showControl(h,false)
	}
}

func (v *documentView) syncOverviewFooter() {
	showControl(v.fit,false)
	showControl(v.overviewFit,false)
}

const (
 uiProofDisplayComposite uiMessage = "win32.properties.ProofDisplayComposite"
 uiProofDisplayGray uiMessage = "win32.properties.ProofDisplayGray"
 uiProofDisplayColor uiMessage = "win32.properties.ProofDisplayColor"
 uiProofDisplayLabel uiMessage = "ui.zobrazovany.rezim.7374e14340"
 uiProofIsolate uiMessage = "ui.jen.tato.f14935fefe"
)
var proofDisplayModes = [...]string{"color","gray"}

func (v *documentView) buildProofPanel(catalog []profileChoice) {
	a := v.app
	a.beginPropertySection(uiProofProfile, 18, uiProofProfileHelp)
	names := []string{"Podle PDF / výchozí CMYK"}
	v.profiles = []string{""}
	for _, profile := range catalog {
		names = append(names, profile.Name)
		v.profiles = append(v.profiles, profile.Key)
	}
	v.proof = a.comboWithMessages(idReaderProof, 16, 43, 298, names, []uiMessage{uiDefaultCMYK})
	a.uiLabel(uiPrintArea, 16, 83, 298, false)
	v.proofBox = a.uiCombo(idReaderProofBox, 16, 106, 298, []uiMessage{uiMediaBox, uiCropBox, uiTrimBox, uiBleedBox})
	v.outputInfo = a.readout(16, 142, 298, 78)
	a.beginPropertySection(uiPagePlates, 240, uiPagePlatesHelp)
	a.uiLabel(uiProofDisplayLabel,16,265,298,false)
	v.proofDisplayCombo=a.uiCombo(idReaderProofDisplay,16,289,298,[]uiMessage{uiProofDisplayColor,uiProofDisplayGray})
	a.bindUIHelp(v.proofDisplayCombo,uiProofDisplayLabel)
	v.proofDisplayHelp=a.readout(16,325,298,72)
	v.proofCoverageHelp=a.readout(16,401,298,44)
	a.setUIMessage(v.proofCoverageHelp,uiMessage("win32.properties.ProofCoverageHelp"))
	v.refreshProofDisplayHelp()
	v.all=a.button(a.uiText(uiMessage("win32.properties.ProofAllPlates")),idReaderAll,16,449,298,bsAutoCheck)
	a.setTooltip(v.all,a.uiText(uiMessage("win32.properties.ProofAllPlates")))
	const listStyle = 0x0001 | 0x0008 | 0x0010 | 0x0040 | 0x0100
	v.list = a.add("LISTBOX", "", idReaderPlateList, 16, 483, 298, 168,
		wsTabstop|listStyle, 0, a.normalFont)
	rowHeight := a.scale(24)
	sendMessage.Call(v.list, 0x01a0, 0, uintptr(rowHeight))
	a.addScrollPane(v.list, rowHeight, true)
	a.setTooltip(v.list,a.uiText(uiMessage("win32.properties.ProofRowHelp")))
	v.sample = a.label("", 16, 665, 298, false)
	v.maximumTAC = a.label("", 16, 693, 298, false)
	a.uiLabel(uiProofTACLimit, 16, 722, 168, false)
	v.proofTACLimit = a.edit(192, 719, 122, false)
	v.proofTACStatus = a.label("", 16, 750, 298, true)
	a.bindUIHelp(v.proofTACLimit, uiProofTACLimitHelp)
	setText(v.proofTACLimit, strconv.Itoa(defaultProofTACLimit))
	v.refreshProofTACLimit()
	v.proofCursorField = a.readout(16, 779, 298, 77)
	v.syncProofCursorText()
	a.scanButton = a.uiTextIconButton(uiCheckDocument, idReaderScan, 16, 877, 34)
	v.scanSelection = a.uiTextIconButton(uiCheckSelected, idReaderScanSelection, 56, 877, 34)
	a.addPropertyIconHelpRow(915, uiIconHelpProofScanDefault, []propertyIconHelpItem{
		{a.scanButton, "i-search", uiIconHelpProofScanAll},
		{v.scanSelection, "i-nav_thumbnails", uiIconHelpProofScanSelected},
	})
	v.scanReport = a.readout(16, 969, 298, 133)
	y := a.proofColors.build(a, 1130, proofConversionCommands, false, catalog)
	a.proofApply = a.pdfOutputAction(y, idProofApply, uiConvertAndOpen, uiConvertDocumentColorsHelp, uiIconHelpProofConvert)
	v.convertReport = a.readout(16, y+100, 298, 112)
}

func (v *documentView) ready() bool { return len(v.order) > 0 && !v.invalidSource }

func (v *documentView) changed() bool {
	return v.documentContent.changed()
}

func (v *documentContent) changed() bool {
	return v.draft != "" || v.hasPageEdits()
}

func (v *documentContent) hasPageEdits() bool {
	return !slices.Equal(v.order, v.savedOrder) || !slices.Equal(v.rotations, v.savedRotations) ||
		!slices.Equal(v.bookmarks, v.savedBookmarks)
}

func (v *documentView) markSaved() {
	v.savedOrder, v.savedRotations = slices.Clone(v.order), slices.Clone(v.rotations)
	v.savedBookmarks = slices.Clone(v.bookmarks)
}

func (v *documentView) includeEdits(req *request) {
	req.View.Order, req.View.Rotations = slices.Clone(v.order), slices.Clone(v.rotations)
	req.View.Bookmarks = v.bookmarkChanges()
}

func unchanged(path string, original os.FileInfo) bool {
	info, err := os.Stat(path)
	return err == nil && original != nil && os.SameFile(original, info) &&
		info.Size() == original.Size() && info.ModTime().Equal(original.ModTime())
}

func (v *documentView) readSource() (string, os.FileInfo) {
	if v.draft != "" {
		return v.draft, v.draftInfo
	}
	return v.path, v.original
}

func (v *documentView) sourceUnchanged() bool {
	path, info := v.readSource()
	return unchanged(path, info)
}

func (v *documentView) resetRendering() {
	if v.app.guideGesture.view == v {
		v.app.cancelNativeGuide()
	}
	if v.app.guideContextStrip.session.view == v {
		v.app.hideGuideContextStrip(false)
	}
	v.guideSelection.clear()
	v.clearProofCursor()
	v.selectionHistory = canvasSelectionHistory{}
	v.cancelCanvasContentMove()
	v.clearCanvasContent()
	v.generation++
	if !v.secondary {
		v.app.clearObjectSelection()
	}
	user32.NewProc("KillTimer").Call(v.app.window, v.zoomTimer())
	v.zoomDeadline = time.Time{}
	v.readerError = ""
	v.nativeText = textProbeState{}
	v.objectProbe = objectProbeState{}
	v.cancelCanvasSelection()
	if v.dragging {
		v.dragging = false
		user32.NewProc("ReleaseCapture").Call()
	}
	released := v.cachedBytes()
	v.canvas.close()
	v.reading.clear()
	v.printPreview.clear()
	v.thumbnails.clear()
	v.endPageDrag()
	v.clearDetails()
	v.closeReaders()
	v.prefetchFailed = make(map[int]bool)
	v.pageWheel = pageWheelGesture{}
	v.thumbnailZoomRemainder = 0
	v.overviewGrid = overviewLayout{}
	if released >= 32<<20 {
		go debug.FreeOSMemory()
	}
}

func (v *documentView) resetDocument() {
	v.resetDocumentState(true)
}

// A tab switch immediately installs a new document. Avoid publishing
// the temporary empty page list in between those two states.
func (v *documentView) resetDocumentForSwitch() {
	v.resetDocumentState(false)
}

func (v *documentView) resetDocumentState(updateList bool) {
	v.readingSelection = readingSelection{}
	if v.pageDrag.guardPrimary { v.endPageDrag() }
	v.resetSearch()
	v.app.clearTextSelection()
	v.app.resetThumbnailScopes()
	user32.NewProc("KillTimer").Call(v.app.window, readerMemoryTimer)
	v.resetRendering()
	v.documentContent = emptyDocument()
	if v.proofDisplayCombo!=0 { chooseCombo(v.proofDisplayCombo,0) }
	v.refreshProofDisplayHelp()
	v.bookmarkPanel.collapsed = nil
	v.refreshBookmarks(-1)
	v.scrollX, v.scrollY = 0, 0
	v.clearPlateView()
	chooseCombo(v.fit, 0)
	chooseCombo(v.flow, 1)
	setText(v.documentInfo, "")
	setText(v.scanReport, "")
	v.rebuild(false)
	if updateList { v.updatePageList() }
}

func (v *documentView) closeReaders() {
	if v.engine != nil {
		v.trackReaderShutdown(v.engine.close())
		v.engine = nil
	}
	v.stopPrefetchEngine()
}

func (v *documentView) stopPrefetchEngine() {
	if v.prefetchEngine != nil {
		v.trackReaderShutdown(v.prefetchEngine.close())
		v.prefetchEngine = nil
	}
}

func (v *documentView) trackReaderShutdown(done <-chan struct{}) {
	v.readerShutdown = slices.DeleteFunc(v.readerShutdown, func(previous <-chan struct{}) bool {
		select {
		case <-previous:
			return true
		default:
			return false
		}
	})
	if done != nil {
		v.readerShutdown = append(v.readerShutdown, done)
	}
}

func (v *documentView) releaseReadersForOverwrite() []<-chan struct{} {
	v.closeReaders()
	pending := v.readerShutdown
	v.readerShutdown = nil
	if v.path != "" {
		v.engine = &readerEngine{}
	}
	return pending
}

func (v *documentView) open(path, password string, original os.FileInfo) {
	v.resetDocument()
	v.path, v.password, v.original = path, password, original
	v.describing = true
	v.resumeReader()
	v.app.report("Načítám dokument…")
	v.app.updateActions()
	v.changedViewport()
}

func (v *documentView) resumeReader() {
	v.engine = &readerEngine{}
	v.updateCacheLimit()
	user32.NewProc("SetTimer").Call(v.app.window, readerMemoryTimer, 3000, 0)
}

func (v *documentView) proofMode() bool { return !v.secondary && v.app.mode == idProofTab }

func (v *documentView) box() string {
	if v.proofMode() {
		boxes := [...]string{"media", "crop", "trim", "bleed"}
		return boxes[max(0, comboIndex(v.proofBox))]
	}
	boxes := [...]string{"crop", "media", "trim", "bleed"}
	if v.secondary {
		return boxes[v.secondaryBox]
	}
	return boxes[max(0, comboIndex(v.screenBox))]
}

func (v *documentView) request(action string) request {
	opts := v.app.export
	path, _ := v.readSource()
	req := request{Action: action, Input: path, PDFPassword: v.password, Export: &opts,
		View: &viewRequest{Box: v.box()}}
	if index := comboIndex(v.proof); index >= 0 && index < len(v.profiles) {
		req.View.ProofProfile = v.profiles[index]
	}
	if v.proofMode() {
		if action=="preview" { req.View.ProofDisplay=proofDisplayModes[v.proofDisplay] }
		for color, hidden := range v.hidden {
			if hidden {
				req.View.HidePlates = append(req.View.HidePlates, color)
			}
		}
	}
	return req
}

func (v *documentView) clearPlateView() {
	v.clearProofCursor()
	oldCount := len(v.plates)
	v.proofPage = -1
	v.plates = nil
	v.queueProofPlateLayout(oldCount)
	sendMessage.Call(v.list, 0x0184, 0, 0)
	v.app.scrollPanes[v.list].reflow()
	setText(v.sample, "")
	setText(v.maximumTAC, "")
	v.refreshProofTACLimit()
	setText(v.outputInfo, "")
}

func (v *documentView) reframe() {
	v.selectionHistory = canvasSelectionHistory{}
	v.cancelCanvasContentMove()
	v.clearCanvasContent()
	v.generation++
	if !v.secondary {
		v.app.clearObjectSelection()
	}
	v.clearDetails()
	v.clearPlateView()
	setText(v.scanReport, "")
	v.reference = v.page
	v.rebuild(true)
	v.changedViewport()
}

// Entering proof or changing its settings changes the raster generation,
// but the PDF glyph IDs and the original reading box still describe the selection.
func (v *documentView) reframeProof() {
	p := &v.app.textTool
	generation, mixed := v.generation, v.mixed
	v.reframe()
	if p.pick.source != 0 && p.pick.generation == generation {
		p.pick.generation = v.generation
		v.nativeText = textProbeState{model: p.model, source: p.pick.source, generation: v.generation}
		v.app.layoutInlineEditor()
	}
	if mixed.pick.source != 0 && mixed.pick.generation == generation {
		mixed.pick.generation = v.generation
		v.mixed = mixed
		v.nativeText = textProbeState{model: mixed.text, source: mixed.pick.source, generation: v.generation}
		v.objectProbe = objectProbeState{model: mixed.objects, source: mixed.pick.source, generation: v.generation}
		v.reportMixedSelection()
	}
}

func (v *documentView) sizesInOrder() []pageSize {
	box := v.box()
	result := make([]pageSize, len(v.order))
	for index, page := range v.order {
		result[index] = v.pageDimensions(page, box)
	}
	return result
}

func (v *documentView) pageDimensions(number int, box string) pageSize {
	d := v.sizes[number-1][box]
	if d[0] <= 0 || d[1] <= 0 {
		d = [2]float64{595, 842}
	}
	if v.rotations[number-1]%180 != 0 {
		d[0], d[1] = d[1], d[0]
	}
	return pageSize{d[0], d[1]}
}

func (v *documentView) viewportSize() (float64, float64) {
	return float64(v.viewport.right - v.viewport.left), float64(v.viewport.bottom - v.viewport.top)
}

func (v *documentView) rebuild(keep bool) {
	v.pageWheel = pageWheelGesture{}
	width, height := v.viewportSize()
	anchor, have := v.spread.anchor(v.scrollX+width/2, v.scrollY+height/2)
	v.buildLayout()
	if keep && have {
		width, height = v.viewportSize()
		v.restore(anchor, width/2, height/2)
	} else {
		v.centerPage(false)
	}
	v.rebuildOverview()
}

func (v *documentView) buildLayout() {
	v.applyRulerReservation()
	width, height := v.viewportSize()
	if len(v.order) == 0 || width <= 0 || height <= 0 {
		v.spread = readingLayout{}
		return
	}
	gap := float64(v.app.scale(18))
	box := v.box()
	ref := v.pageDimensions(v.order[min(max(v.reference, 0), len(v.order)-1)], box)
	v.zoom = readingZoomScale(v.fitMode, v.zoom, width, height, gap, ref, v.app.displayDPI)
	if v.continuous {
		v.spread = layoutPages(v.sizesInOrder(), v.page, true, v.zoom, gap)
	} else {
		v.spread = layoutPage(v.pageDimensions(v.order[v.page], box), v.page, v.zoom, gap)
	}
}

func (v *documentView) zoomPercent() float64 {
	return v.zoom * 100 / pixelsPerPDFPoint(v.app.displayDPI)
}

func (v *documentView) setZoomMode(mode readingZoomMode) {
	if !v.ready() {
		v.syncZoomChoice()
		return
	}
	wasOverview := v.overview
	v.overview = false
	v.reference, v.fitMode = v.page, mode
	v.syncZoomChoice()
	if mode == readingZoomManual {
		if wasOverview && v.rulerReservationChanged() {
			v.rebuild(true)
			v.changedViewport()
		}
		v.app.updateCommandBar()
		return
	}
	v.rebuild(mode == readingZoomActual)
	v.changedViewport()
}

func (v *documentView) syncZoomChoice() {
	chooseCombo(v.fit, slices.Index(readingZoomChoices[:], v.fitMode))
}

func (v *documentView) resize(bounds rect) {
	v.readerArea = bounds
	if !v.rulerReservationChanged() {
		return
	}
	v.pageWheel = pageWheelGesture{}
	oldWidth, oldHeight := v.viewportSize()
	anchor, ok := v.spread.anchor(v.scrollX+oldWidth/2, v.scrollY+oldHeight/2)
	v.buildLayout()
	if ok {
		width, height := v.viewportSize()
		v.restore(anchor, width/2, height/2)
	} else {
		v.centerPage(false)
	}
	v.rebuildOverview()
	v.changedViewport()
}

func (v *documentView) clamp() {
	w, h := v.viewportSize()
	v.scrollX = clampReadingOffset(v.scrollX, v.spread.width, w)
	v.scrollY = clampReadingOffset(v.scrollY, v.spread.height, h)
}

func (v *documentView) restore(anchor readingAnchor, x, y float64) {
	if newX, newY, ok := v.spread.restore(anchor, x, y); ok {
		v.scrollX, v.scrollY = newX, newY
	}
	v.clamp()
}

func (v *documentView) centerPage(atEnd bool) {
	width, height := v.viewportSize()
	page, ok := v.spread.position(v.page)
	if !ok {
		v.scrollX, v.scrollY = 0, 0
		return
	}
	v.scrollX = (v.spread.width - width) / 2
	if v.spread.height <= height {
		v.scrollY = (v.spread.height - height) / 2
	} else if atEnd && !v.continuous {
		v.scrollY = v.spread.height - height
	} else if v.continuous {
		v.scrollY = page.top - float64(v.app.scale(18))
	} else {
		v.scrollY = 0
	}
	v.clamp()
}

func (v *documentView) gotoPage(index int, atEnd bool) {
	v.gotoPageAt(index, atEnd, nil)
}

func (v *documentView) gotoPageAt(index int, atEnd bool, anchor *readingAnchor) {
	if index < 0 || index >= len(v.order) {
		return
	}
	if index != v.page && v.app != nil {
		v.leaveSelectionPage()
	}
	v.pageWheel = pageWheelGesture{}
	v.page = index
	if v.overview && anchor != nil {
		v.overview = false
		if v.rulerReservationChanged() { v.buildLayout() }
		v.rebuildOverview()
	}
	if v.overview {
		v.revealOverviewPage(index)
		v.changedViewport()
		return
	}
	if !v.continuous {
		v.reference = index
		v.buildLayout()
	}
	if anchor == nil {
		v.centerPage(atEnd)
	} else {
		width, height := v.viewportSize()
		v.restore(*anchor, width/2, height/2)
	}
	v.changedViewport()
}

func (v *documentView) scroll(delta float64) {
	if !v.ready() || delta == 0 {
		return
	}
	if v.overview {
		v.scrollOverview(v.overviewScroll + int(math.Round(delta)))
		return
	}
	if !v.continuous {
		_, height := v.viewportSize()
		if direction := readingPageTurn(v.scrollY, v.spread.height, height, delta); direction != 0 {
			v.gotoPage(v.page+direction, direction < 0)
			return
		}
	}
	v.scrollY += delta
	v.clamp()
	v.updatePageFromCenter()
	v.changedViewport()
}

func (v *documentView) updatePageFromCenter() {
	if !v.continuous {
		return
	}
	width, height := v.viewportSize()
	if anchor, ok := v.spread.anchor(v.scrollX+width/2, v.scrollY+height/2); ok {
		v.page = anchor.index
	}
}

func (v *documentView) zoomAt(delta, x, y float64) {
	v.pageWheel = pageWheelGesture{}
	if !v.ready() || v.zoom <= 0 {
		return
	}
	if v.overview {
		v.zoomOverview(delta, x, y)
		return
	}
	anchor, ok := v.spread.anchor(v.scrollX+x, v.scrollY+y)
	if !ok {
		return
	}
	next := stepReadingZoom(v.zoom, delta, v.app.displayDPI)
	if math.Abs(next-v.zoom) < 1e-7 {
		return
	}
	v.zoom, v.fitMode = next, readingZoomManual
	v.syncZoomChoice()
	previousPage := v.page
	v.buildLayout()
	v.restore(anchor, x, y)
	v.updatePageFromCenter()
	if timer, _, _ := user32.NewProc("SetTimer").Call(v.app.window, v.zoomTimer(),
		uintptr(zoomSettleDelay/time.Millisecond), 0); timer != 0 {
		v.zoomDeadline = time.Now().Add(zoomSettleDelay)
	}
	if v.page == previousPage {
		v.updateZoomLabel()
		if !v.secondary {
			v.app.layoutInlineEditor()
		}
		v.refreshViewportRaster()
	} else {
		v.changedViewport()
	}
}

func (v *documentView) zoomTimer() uintptr {
	if v.secondary {
		return readerComparisonZoomTimer
	}
	return readerZoomTimer
}

func (v *documentView) finishZoom() {
	if !v.zoomDeadline.IsZero() && time.Now().Before(v.zoomDeadline) {
		return
	}
	v.finishZoomTimer()
	v.schedule()
}

func (v *documentView) finishZoomTimer() {
	user32.NewProc("KillTimer").Call(v.app.window, v.zoomTimer())
	v.zoomDeadline = time.Time{}
}

func (v *documentView) wheel(delta int, control bool, cursor point, tick uint32) {
	if control {
		if !v.ready() || delta == 0 {
			return
		}
		steps := float64(delta) / wheelDetent
		x, y := float64(cursor.x-v.viewport.left), float64(cursor.y-v.viewport.top)
		if v.overview {
			v.wheelOverview(steps, x, y)
		} else if !v.wheelReturnToOverview(steps) {
			v.zoomAt(steps, x, y)
		}
		return
	}
	if !v.ready() || delta == 0 {
		return
	}
	distance := -float64(delta) / wheelDetent * float64(v.app.scale(105))
	if v.overview || v.continuous {
		v.scroll(distance)
		return
	}
	_, height := v.viewportSize()
	atEdge := readingPageTurn(v.scrollY, v.spread.height, height, distance) != 0
	gesture := v.pageWheel
	if gesture.allow(delta, tick, atEdge) {
		v.scroll(distance)
	}
	// A wheel-driven turn continues the same gesture across the page boundary.
	v.pageWheel = gesture
}

func (v *documentView) key(key uintptr) bool {
    if v.overview {
        return v.overviewKey(key)
    }
    if !v.app.readOnly && v.canvasNudgeKey(key) {
        return true
    }
    _, height := v.viewportSize()
	switch key {
	case 0x25:
		v.gotoPage(v.page-1, false)
	case 0x27:
		v.gotoPage(v.page+1, false)
	case 0x26:
		v.scroll(-float64(v.app.scale(65)))
	case 0x28:
		v.scroll(float64(v.app.scale(65)))
	case 0x21:
		v.scroll(-height * 0.88)
	case 0x22, 0x20:
		v.scroll(height * 0.88)
	case 0x24:
		v.gotoPage(0, false)
	case 0x23:
		v.gotoPage(len(v.order)-1, false)
	default:
		return false
	}
	v.pageWheel = pageWheelGesture{}
	return true
}

func contains(bounds rect, x, y int32) bool {
	return x >= bounds.left && x < bounds.right && y >= bounds.top && y < bounds.bottom
}

func absTextDrag(value int32) int32 {
	return max(value,-value)
}

func (v *documentView) pointer(msg uint32, param uintptr) bool {
	x, y := int32(int16(param)), int32(int16(param>>16))
	panning := v.dragging && v.app.commandBar.hand
	if panning && msg == 0x0215 {
		v.dragging = false // Capture already belongs to another window.
		return false
	}
	if panning && (msg == 0x001f || v.app.busy || v.overview) {
		v.app.cancelHandDrag()
		return false
	}
	if v.overview {
		return v.overviewPointer(msg, x, y)
	}
	// A second press in a double click can start a new pan, never a word
	// selection, object move or crop. Keep middle-button selection intact.
	if (msg == 0x0201 || msg == 0x0203) && v.handAt(x, y) {
		if v.app.comparisonWheelBlocked() || v.app.guideGesture.view != nil {
			return true
		}
		msg = 0x0201
	} else if !panning && v.canvasPointer(msg, x, y) {
		return true
	}
	if v.app.busy || v.contentMove.dropped {
		return false
	}
	switch msg {
	case 0x0201:
		if contains(v.viewport, x, y) {
			setFocus.Call(v.app.window)
			if v.path == "" {
				v.app.openDialog()
				return true
			}
			if v.ready() {
				v.dragging, v.dragX, v.dragY = true, x, y
				v.dragStart, v.dragMoved = point{x, y}, false
				user32.NewProc("SetCapture").Call(v.app.window)
				if v.app.commandBar.hand {
					capture, _, _ := user32.NewProc("GetCapture").Call()
					v.dragging = capture != 0 && capture == v.app.window
				}
			}
			return true
		}
	case 0x0200:
		if v.dragging {
			v.moveViewportDrag(x, y)
			v.changedViewport()
			return true
		}
	case 0x0202:
		if v.dragging {
			v.dragging = false
			user32.NewProc("ReleaseCapture").Call()
			if !v.app.readOnly && !panning && !v.dragMoved && max(absTextDrag(x-v.dragStart.x), absTextDrag(y-v.dragStart.y)) <= int32(v.app.scale(3)) {
				v.selectionClick(x, y, false)
			}
			return true
		}
	case 0x0215:
		v.dragging = false
	}
	return false
}

func (v *documentView) moveViewportDrag(x, y int32) {
	v.dragMoved = v.dragMoved || max(absTextDrag(x-v.dragStart.x), absTextDrag(y-v.dragStart.y)) > int32(v.app.scale(3))
	v.scrollX += float64(v.dragX - x)
	v.scrollY += float64(v.dragY - y)
	v.dragX, v.dragY = x, y
	v.clamp()
	v.updatePageFromCenter()
}

func (v *documentView) changedViewport() {
	v.invalidateStaleSearch()
	if v.secondary {
		v.syncPageListSelection()
	} else {
		v.syncProofPanel()
		v.refreshProofCursor()
		v.updateActions()
		v.app.layoutInlineEditor()
	}
	v.app.updateComparisonNavigation()
	v.refreshViewportRaster()
}

func (v *documentView) refreshViewportRaster() {
	v.syncDetails()
	v.invalidateCanvas()
	v.schedule()
}

func previewPixels(size float64) int {
	switch {
	case size <= 780:
		return 820
	case size <= 1020:
		return 1070
	default:
		return 1450
	}
}

func (v *documentView) schedule() {
	// All readers must have their final owner, cache and geometry before
	// requesting a page or evicting thumbnails for temporary visible rows.
	if v.app.thumbnailSwitchDepth>0 { return }
	if !v.secondary {
		v.app.syncLayersPage()
	}
	if v.app.busy && v.app.pending.ReplaceSource {
		v.app.startOverwrite()
		return
	}
	if v.app.busy && v.app.pending.Action == "split" {
		return
	}
	if v.running || v.path == "" || v.invalidSource || (v.secondary && !v.app.comparisonVisible()) {
		return
	}
	if v.describing {
		v.launch(v.request("describe"), 0, 0, false, nil)
		return
	}
	if !v.ready() || !v.zoomDeadline.IsZero() {
		return
	}
	if v.overview {
		if !v.app.busy && v.prefetch.page == 0 {
			// Keep an idle overview worker available while the user scrolls.
			// resetRendering/overwrite/shutdown still explicitly close it.
			if !v.scheduleThumbnails() {v.scheduleLayers()}
		}
		return
	}
	if v.scheduleGuideProbe() || v.scheduleContentDragPreview() || v.scheduleNativeText() || v.scheduleObjects() || (!v.secondary && (v.app.scheduleInlinePreview() || v.app.scheduleInlineBackground())) {
		return
	}
	_, height := v.viewportSize()
	candidates := slices.Clone(v.spread.visible(v.scrollY, height))
	if current, ok := v.spread.position(v.page); ok {
		candidates = append([]sheet{current}, candidates...)
	}
	if v.scheduleRasterPatch(candidates) {
		return
	}
	cache, proof := v.activeCache(), v.proofMode()
	for _, item := range candidates {
		number := v.order[item.index]
		frame := cache.frames[number]
		pixels := v.fullPreviewTarget(item)
		if pixels == 0 || cache.failed[number] || frame.pixels >= pixels {
			continue
		}
		if !proof && v.prefetchAction=="screen" && v.prefetch.generation == v.generation && v.prefetch.page == number && v.prefetch.pixels >= pixels {
			continue
		}
		v.renderPage(number, pixels, false)
		return
	}
	for _, tile := range v.visibleDetails {
		if v.detailFrames[tile].image == nil && !v.failedDetails[tile] {
			v.renderDetail(tile)
			return
		}
	}
	if !v.app.busy && v.contentMove.pick.source == 0 && v.prefetch.page == 0 {
		if v.scheduleLayers() {
			return
		}
		if !v.scheduleThumbnails() && !proof && !v.secondary {
			v.schedulePrefetch()
		}
	}
}

func (v *documentView) schedulePrefetch() {
	v.updateCacheLimit()
	free := v.cacheLimit - v.reading.bytes - v.printPreview.bytes - v.detailBytes - v.canvas.bytes() - v.thumbnails.bytes
	if free > 0 {
		box := v.box()
		width, height := v.viewportSize()
		margin := float64(2 * v.app.scale(18))
		for offset := 1; offset < len(v.order); offset++ {
			number := v.order[(v.page+offset)%len(v.order)]
			if v.reading.frames[number].image != nil || v.reading.failed[number] || v.prefetchFailed[number] {
				continue
			}
			size := v.pageDimensions(number, box)
			long, short := max(size.width, size.height), min(size.width, size.height)
			fit := min((width-margin)/size.width, (height-margin)/size.height)
			pixels := previewPixels(fit * long)
			// Leave room for Ghostscript rounding the width and height to pixels.
			rendered := min(float64(pixels), long*64)
			estimate := int64(math.Ceil(rendered)+2) * int64(math.Ceil(rendered*short/long)+2) * 4
			if estimate <= free {
				v.renderPage(number, pixels, true)
				return
			}
		}
	}
	v.stopPrefetchEngine()
}

func (v *documentView) renderPage(number, pixels int, background bool) {
	action := "screen"
	if v.proofMode() {
		action = "preview"
	}
	req := v.request(action)
	req.View.Page, req.View.Rotation, req.View.Pixels = number, v.rotations[number-1], pixels
	v.launch(req, number, pixels, background, nil)
}

func (v *documentView) launch(req request, number, pixels int, background bool, tile *screenTile) {
	v.launchReader(req, number, pixels, background, tile, nil)
}

func (v *documentView) launchReader(req request, number, pixels int, background bool, tile, patch *screenTile) {
	v.applyWorkingView(&req)
	_, original := v.readSource()
	generation := v.generation
	dragSerial := v.contentMove.serial
	var textFrame uint64
	if req.Action == "text_preview" {
		textFrame = v.app.textTool.inline.live.revision
	}
	if req.Action == "text_background" {
		textFrame = v.app.textTool.inline.serial
	}
	var objectPage int
	var objectSerial uint64
	if req.Action == "object_probe" || req.Action == "object_snapshot" || req.Action == "object_crop_preview" || req.Action == "object_crop_motion_preview" {
		objectPage = req.View.Page
		if req.ObjectEdit != nil {
			objectSerial = v.app.objects.serial
		}
	}
	var cropRevision uint64
	var cropCoverage searchRect
	if req.Action == "object_crop_motion_preview" {
		cropRevision = v.app.objects.cropRevision
		cropCoverage = v.app.cropMotionCoverage()
	}
	task := readerTask{generation, number, pixels, background, tile, patch}
	engine := v.engine
	if background {
		v.prefetch = task
		v.prefetchAction=req.Action
		if v.prefetchEngine == nil {
			v.prefetchEngine = &readerEngine{background: true}
		}
		engine = v.prefetchEngine
	} else {
		v.running = true
	}
	go func() {
		job := readerJob{readerTask: task, action: req.Action, textFrame: textFrame, dragSerial: dragSerial, objectPage: objectPage, objectSerial: objectSerial,
			cropRevision: cropRevision, cropCoverage: cropCoverage,
			result: response{Status: "changed", Message: "Vstupní PDF se změnilo. Otevřete je znovu."}}
		if unchanged(req.Input, original) {
			result := engine.run(req)
			if unchanged(req.Input, original) {
				job.result = result
			}
		}
		if job.result.Status == "ok" && number > 0 && job.result.View != nil &&
			req.Action != "page_inventory" &&
			(req.Action != "object_snapshot" || len(job.result.View.Image) > 0) {
			var err error
			view := job.result.View
			if view.RasterWidth != 0 {
				job.frame.image = &printBitmap{width: view.RasterWidth, height: view.RasterHeight, pixels: view.Image}
			} else {
				job.frame.image, err = decodePrintBitmap(view.Image)
			}
			if err != nil {
				job.result = operationError("Obraz náhledu se nepodařilo načíst.")
			} else if tile != nil && (job.frame.image.width != tile.Width || job.frame.image.height != tile.Height) {
				job.frame.image = nil
				job.result = operationError("Rozměry vykresleného výřezu neodpovídají náhledu.")
			} else {
				job.frame.proof, job.frame.pixels, job.frame.scale = view, pixels, view.RasterScale
			}
			view.Image = nil
		}
		v.jobs <- job
		postMessage.Call(v.app.window, wmReaderFinished, v.readerMessageSource(), 0)
	}()
}

func (v *documentView) hasRenderJobs() bool {
	return v.running || v.prefetch.page != 0
}

func (v *documentView) readerMessageSource() uintptr {
	if v.secondary {
		return 1
	}
	return 0
}

func (v *documentView) finished(job readerJob) {
	if job.background {
		v.finishedPrefetch(job)
		return
	}
	v.running = false
	if job.action == "object_drag_preview" {
		v.finishContentDragPreview(job)
		v.schedule()
		return
	}
	if job.action == "object_probe" || job.action == "object_snapshot" || job.action == "object_crop_preview" || job.action == "object_crop_motion_preview" {
		v.finishObjects(job)
        v.refreshGuideSnap()
		v.schedule()
		return
	}
	if job.action == "text_probe" {
		v.finishNativeText(job)
        v.refreshGuideSnap()
		v.schedule()
		return
	}
	if job.action == "text_preview" {
		v.app.finishInlinePreview(job)
		v.schedule()
		return
	}
	if job.action == "text_background" {
		v.app.finishInlineBackground(job)
		v.schedule()
		return
	}
	if job.generation != v.generation {
		v.schedule()
		return
	}
	// Never publish a full raster into a different rendering mode.
	if (job.action=="preview" && !v.proofMode()) || (job.action=="screen" && v.proofMode()) {
		v.schedule()
		return
	}
	if job.patch != nil {
		v.finishRasterPatch(job)
		return
	}
	if job.tile != nil {
		v.finishDetail(job)
		return
	}
	if job.result.Status != "ok" {
		if !v.secondary {
			v.app.cancelPendingOpenView()
		}
		v.describing = false
		v.invalidSource = job.result.Status == "changed"
		if v.invalidSource {
			v.endPageDrag()
		}
		if job.page != 0 {
			v.cacheForRenderAction(job.action).failed[job.page] = true
		}
		if job.page == 0 && !v.secondary {
			setText(v.documentInfo, multiline(job.result.Message))
			if !v.app.full {
				v.app.activate(idBrowseTab)
			}
		}
		if v.secondary {
			if job.page == 0 || v.invalidSource {
				v.showComparisonReaderError(job.result.Message)
			}
		} else {
			v.app.report(job.result.Message)
		}
	} else if job.action == "describe" {
		data := job.result.View
		v.describing = false
		if data == nil || len(data.Sizes) == 0 {
			if v.secondary {
				v.showComparisonReaderError("Rozměry stránek nelze načíst.")
			} else {
				v.app.cancelPendingOpenView()
				v.app.report("Rozměry stránek nelze načíst.")
			}
			return
		}
		if data.GuideData != nil && !v.guides.initialized {
			v.guides = restoredGuideData(*data.GuideData,len(data.Sizes))
		}
		v.applyDescription(data)
		v.app.rememberRecentFile(v.path)
		if v.secondary {
			v.app.layoutComparisonThumbnails(v.app.comparison.thumbnailArea)
		} else if v.app.activeTab == nil || !v.app.activeTab.openViewPending {
			v.app.report("")
		}
	} else if job.frame.image != nil {
		v.cacheForRenderAction(job.action).store(job.page, job.frame)
		v.trimCaches()
		if job.action == "screen" {
			v.completePendingOpenView(job.page)
		}
		if job.action == "screen" && job.page == v.draggedPage() && v.thumbnails.frames[job.page].image == nil {
			v.showPageDragPreview()
		}
	}
	if !v.secondary {
		v.updateDocumentInfo()
		v.app.updateActions()
	}
	v.settleContentPreview(job.page)
	v.changedViewport()
}

func (v *documentView) applyDescription(data *viewResponse) {
	v.sizes, v.intent, v.bookmarks = data.Sizes, data.OutputIntent, data.Bookmarks
	v.geometry = decodeReaderGeometry(data.PageGeometry, data.Sizes)
	v.order, v.rotations = make([]int, len(v.sizes)), make([]int, len(v.sizes))
	for i := range v.order {
		v.order[i] = i + 1
	}
	v.page = min(v.page, len(v.order)-1)
	v.reference = v.page
	v.markSaved()
	if !v.secondary {
		v.refreshBookmarks(-1)
	}
	v.updatePageList()
	v.rebuild(false)
}

func (v *documentView) finishedPrefetch(job readerJob) {
	v.prefetch = readerTask{}
	v.prefetchAction=""
	if job.generation == v.generation && v.ready() {
		v.updateCacheLimit()
		switch {
		case job.result.Status == "changed":
			v.invalidSource = true
			v.endPageDrag()
			if v.secondary {
				v.showComparisonReaderError(job.result.Message)
				v.changedViewport()
			} else {
				v.app.report(job.result.Message)
				v.app.updateActions()
			}
		case job.action == "page_inventory":
			v.app.finishLayers(job)
		case job.action == "thumbnail":
			if image := job.frame.image; image == nil ||
				!validThumbnailRaster(job.pixels, image.width, image.height, len(image.pixels)) {
				// Reject an invalid renderer result once; never spin on a
				// single page or discard a previously available preview.
				v.thumbnails.failed[job.page] = true
			} else {
				v.thumbnails.store(job.page, job.frame)
				v.trimThumbnails(v.thumbnailBudget())
				invalidate(v.pageList)
				if v.overview {
					v.invalidateCanvas()
				}
				if job.page == v.draggedPage() {
					v.showPageDragPreview()
				}
			}
		case job.frame.image == nil:
			v.prefetchFailed[job.page] = true
		case job.action=="screen" && !v.proofMode() && v.reading.frames[job.page].image == nil &&
			v.reading.bytes+v.printPreview.bytes+v.detailBytes+v.canvas.bytes()+v.thumbnails.bytes+int64(len(job.frame.image.pixels)) <= v.cacheLimit:
			v.reading.store(job.page, job.frame)
			if job.page == v.draggedPage() && v.thumbnails.frames[job.page].image == nil {
				v.showPageDragPreview()
			}
			v.syncDetails()
			v.updateDocumentInfo()
			_, height := v.viewportSize()
			for _, item := range v.spread.visible(v.scrollY, height) {
				if v.order[item.index] == job.page {
					v.invalidateCanvas()
					break
				}
			}
		}
	}
	first, last := v.thumbnailRange()
	if !v.ready() || (v.proofMode() && !v.overview && first == last) || v.app.busy {
		v.stopPrefetchEngine()
	}
	v.schedule()
}

func (v *documentView) updateDocumentInfo() {
	if v.secondary {
		return
	}
	if !v.ready() {
		return
	}
	intent := any(v.intent)
	if v.intent == "" {
		intent = uiOutputIntentUnspecified
	}
	v.app.setUIMessage(v.documentInfo, uiDocumentInfo, len(v.order), intent, len(v.reading.frames), len(v.order))
}

// Coalesce list-height changes with readout layout updates. The plate
// list retains a scrollbar for documents with many actual spot colors.
func (v *documentView) queueProofPlateLayout(oldCount int) {
	if !v.proofMode() || proofPlateListHeight(oldCount) == proofPlateListHeight(len(v.plates)) || v.app.propertyLayoutQueued {
		return
	}
	result, _, _ := postMessage.Call(v.app.window, wmPropertyReadoutLayout, 0, 0)
	v.app.propertyLayoutQueued = result != 0
}

func (v *documentView) refreshProofDisplayHelp() {
	if v.proofDisplayHelp==0 {return}
	keys:=[...]uiMessage{"win32.properties.ProofColorHelp","win32.properties.ProofGrayHelp"}
	v.app.setUIMessage(v.proofDisplayHelp,keys[max(0,min(v.proofDisplay,len(keys)-1))])
}

func (v *documentView) refreshProofTACLimit() {
	if v.proofTACStatus == 0 {
		return
	}
	var maximum *float64
	if v.proofMode() && v.ready() && v.proofPage == v.order[v.page] {
		if proof := v.printPreview.frames[v.proofPage].proof; proof != nil {
			maximum = proof.MaximumTAC
		}
	}
	v.app.setUIMessage(v.proofTACStatus, proofTACLimitMessage(getText(v.proofTACLimit), maximum))
}

func (v *documentView) syncProofPanel() {
	v.refreshProofDisplayHelp()
	if !v.proofMode() {
		return
	}
	if !v.ready() {
		v.refreshProofTACLimit()
		return
	}
	number := v.order[v.page]
	if v.proofPage == number {
		return
	}
	frame, exists := v.printPreview.frames[number]
	oldCount := len(v.plates)
	defer v.queueProofPlateLayout(oldCount)
	defer v.refreshProofTACLimit()
	v.plates = nil
	sendMessage.Call(v.list, 0x0184, 0, 0)
	setText(v.sample, "")
	setText(v.maximumTAC, "")
	if !exists || frame.proof == nil {
		v.app.scrollPanes[v.list].reflow()
		v.proofPage = -1
		return
	}
	v.proofPage = number
	result := frame.proof
	v.plates = result.Plates
	for _, plate := range v.plates {
		sendMessage.Call(v.list, 0x0180, 0, uintptr(unsafe.Pointer(wideString(plateRow(plate)))))
	}
	v.app.scrollPanes[v.list].reflow()
	v.syncPlateSelection()
	intent := any(result.OutputIntent)
	if result.OutputIntent == "" {
		intent = uiOutputIntentUnspecified
	}
	v.app.setUIMessage(v.outputInfo, uiProofInfo, intent, result.Simulation)
	v.app.setUIMessage(v.sample, uiPageSample, v.page+1, result.DPI)
	if result.MaximumTAC != nil {
		v.app.setUIMessage(v.maximumTAC, uiProofMaximumTAC, *result.MaximumTAC)
	}
}

func (v *documentView) syncPlateSelection() {
	all:=len(v.plates)>0
	for _,p:=range v.plates {if v.hidden[p.Name] {all=false}}
	v.app.setChecked(v.all,all)
	for index, plate := range v.plates {
		selected := uintptr(1)
		if v.hidden[plate.Name] {
			selected = 0
		}
		sendMessage.Call(v.list, 0x0185, selected, uintptr(index)) // LB_SETSEL
	}
}

func (v *documentView) platesChanged() {
	v.proofPage=-1
	v.generation++
	v.printPreview.clear()
	v.changedViewport()
}

func (v *documentView) updatePageList() {
	sendMessage.Call(v.pageList, 0x000b, 0, 0)
	sendMessage.Call(v.pageList, 0x0184, 0, 0) // LB_RESETCONTENT
	sendMessage.Call(v.pageList, 0x01a7, uintptr(len(v.order)), 0) // LB_SETCOUNT for LBS_NODATA
	v.resetPageListSelection()
	sendMessage.Call(v.pageList, 0x000b, 1, 0)
	v.app.scrollPanes[v.pageList].reflow()
	invalidate(v.pageList)
	// Destination labels use the current page order, including undo/redo.
	if !v.secondary && v.bookmarkPanel.list!=0 { invalidate(v.bookmarkPanel.list) }
}

func (v *documentView) updateActions() {
 if !v.secondary&&nativeGuideInputReady&&nativeGuideOverlayReady{
  if v.app.refreshGuideInspector(){v.app.layout()}
  v.app.syncGuidePanel()
 }
	loaded := v.ready()
	if !v.secondary {
		v.app.updateCommandBar()
		v.app.refreshHistoryPanel()
	}
	editing := loaded && !v.app.busy
	v.app.updateMergeInputButtons()
	v.updateBookmarkActions()
	v.updateSearchActions()
	for _, control := range []uintptr{v.next, v.previous, v.jump, v.pageInput, v.zoomIn, v.zoomOut, v.fit, v.pageList} {
		setEnabled(control, loaded)
	}
	setEnabled(v.previous, loaded && v.page > 0)
	setEnabled(v.next, loaded && v.page+1 < len(v.order))
	selected := v.selectedPagePositions()
	setEnabled(v.left, editing && len(selected) > 0)
	setEnabled(v.right, editing && len(selected) > 0)
	setEnabled(v.overviewFit, editing && len(v.pageSelection) > 0)
	v.syncOverviewFooter()
	setEnabled(v.back, editing && v.canStepSelectedPages(-1))
	setEnabled(v.ahead, editing && v.canStepSelectedPages(1))
	setEnabled(v.scanSelection, editing && len(selected) > 0)
	setEnabled(v.undoButton, editing && len(v.history) > 0)
	setEnabled(v.save, editing && v.changed())
	if !v.secondary && !v.app.busy {
		mask:=contextActionMask([]uintptr{v.undoButton,v.save})
		if mask!=v.pageContextMask {
			v.pageContextMask=mask
			if v.app.detailsTab()==idPagesTab {v.app.layoutPanel()}
		}
	}
	v.updatePageEditActions(editing)
	setEnabled(v.proofDisplayCombo,loaded)
	for _, control := range []uintptr{v.list, v.all, v.none, v.isolatePlate} {
		setEnabled(control, len(v.plates) > 0)
	}
	if loaded {
		if getText(v.pageInput) != strconv.Itoa(v.page+1) {
			focus, _, _ := user32.NewProc("GetFocus").Call()
			if focus != v.pageInput {
				setText(v.pageInput, strconv.Itoa(v.page+1))
			}
		}
		if !v.secondary { v.app.setComparisonLabel(v.location, fmt.Sprintf("/ %d",len(v.order))) }
		v.updateZoomLabel()
		v.syncPageListSelection()
	} else {
		setText(v.pageInput, "")
		setText(v.location, "")
		setText(v.zoomLabel, "")
		if !v.secondary {
			v.app.syncHeaderZoomLabel()
		}
	}
	v.refreshPageSelectionFeedback()
}

func (v *documentView) displayedZoomPercent() float64 {
	if v.overview {
		return 100 * v.overviewScale
	}
	return v.zoomPercent()
}

func (v *documentView) updateZoomLabel() {
	setText(v.zoomLabel, fmt.Sprintf("%.0f %%", v.displayedZoomPercent()))
	if !v.secondary {
		v.app.syncHeaderZoomLabel()
	}
}

// An explicit percentage selects document zoom, not thumbnail overview zoom.
func (v *documentView) setZoomPercent(percent int) {
	if !v.ready() || v.app.busy {
		return
	}
	if percent == 100 {
		v.setZoomMode(readingZoomActual)
		return
	}
	v.finishZoomTimer()
	v.overview = false
	v.reference, v.fitMode = v.page, readingZoomManual
	v.zoom = readingPresetScale(percent, v.app.displayDPI)
	v.syncZoomChoice()
	v.rebuild(true)
	v.changedViewport()
}

func (v *documentView) rotate(angle int) {
	selected := v.selectedPagePositions()
	if len(selected) == 0 {
		return
	}
	before := make([]pageRotation, 0, len(selected))
	after := make([]pageRotation, 0, len(selected))
	for _, position := range selected {
		number := v.order[position]
		previous := v.rotations[number-1]
		before = append(before, pageRotation{number, previous})
		after = append(after, pageRotation{number, (previous + 360 + angle) % 360})
	}
	v.app.dropRedo(v.app.activeTab)
	v.history = append(v.history, pageEdit{page: v.page, rotations: before})
	v.applyRotations(after)
}

func (v *documentView) applyRotations(rotations []pageRotation) {
	for _, rotation := range rotations {
		number := rotation.number
		v.rotations[number-1] = rotation.angle
		v.reading.remove(number)
		v.printPreview.remove(number)
		v.thumbnails.remove(number)
		delete(v.prefetchFailed, number)
	}
	invalidate(v.pageList)
	v.updateDocumentInfo()
	v.reframe()
}

func (v *documentView) undo() {
	if v.app.readOnly { return }
	index := len(v.history) - 1
	if index < 0 {
		return
	}
	if tab := v.app.activeTab; tab != nil {
		version := v.documentContent
		version.rotations = slices.Clone(version.rotations)
		tab.redo = append(tab.redo, version)
	}
	edit := v.history[index]
	v.history = v.history[:index:index]
	defer v.app.updateHistoryButtons()
	if edit.draftBase != nil {
		v.app.undoDocumentDraft(edit)
		return
	}
	if edit.bookmarks != nil {
		v.bookmarks = edit.bookmarks
		v.refreshBookmarks(edit.bookmarkSelection)
		v.app.updateActions()
		return
	}
	if edit.order == nil {
		v.page, v.reference = edit.page, edit.page
		v.applyRotations(edit.rotations)
		v.gotoPage(edit.page, false)
		return
	}
	v.changePageOrder(edit.order, edit.selection, edit.page)
}

func (v *documentView) command(id, notification int) bool {
	if v.app.readOnly && !readerAllows(id) { return true }
	if v.bookmarkCommand(id, notification) || v.searchCommand(id, notification) {
		return true
	}
	if id==idReaderPlateList && notification==2 || id==idReaderIsolatePlate && notification==0 {
		index,_,_:=sendMessage.Call(v.list,0x019f,0,0)
		v.isolateProofPlate(int(index))
		return true
	}
	if notification == 1 {
		switch id {
		case idReaderFlow:
			v.setReaderFlow(comboIndex(v.flow)==0)
		case idReaderFit:
			value := comboIndex(v.fit)
			if value >= 0 && value < len(readingZoomChoices) {
				v.setZoomMode(readingZoomChoices[value])
			}
		case idReaderScreenBox:
			v.reading.clear()
			clear(v.prefetchFailed)
			v.updateDocumentInfo()
			v.reframe()
		case idReaderProofDisplay:
			index:=comboIndex(v.proofDisplayCombo)
			if index>=0 && index<len(proofDisplayModes) {
				v.proofDisplay=index
				v.platesChanged()
			}
		case idReaderProofBox, idReaderProof:
			v.proofPage=-1
			v.printPreview.clear()
			v.reframeProof()
		case idReaderPageList:
			v.readPageSelection()
		case idReaderPlateList:
			v.proofSolo="";v.proofBeforeSolo=nil
			for index, plate := range v.plates {
				on, _, _ := sendMessage.Call(v.list, 0x0187, uintptr(index), 0)
				v.hidden[plate.Name] = on == 0
			}
			v.platesChanged()
		default:
			return false
		}
		return true
	}
	if notification != 0 || !v.ready() {
		return false
	}
	switch id {
	case idReaderPrevious:
		v.gotoPage(v.page-1, false)
	case idReaderNext:
		v.gotoPage(v.page+1, false)
	case idReaderGo:
		index, err := strconv.Atoi(strings.TrimSpace(getText(v.pageInput)))
		if err != nil || index < 1 || index > len(v.order) {
			v.app.report("Zadejte číslo existující stránky.")
			return true
		}
		v.gotoPage(index-1, false)
	case idReaderZoomOut, idReaderZoomIn:
		w, h := v.viewportSize()
		dir := 1.0
		if id == idReaderZoomOut {
			dir = -1
		}
		v.zoomAt(dir, w/2, h/2)
	case idReaderAll, idReaderNone:
		if v.app.busy || len(v.plates)==0 {return true}
		hide:=id==idReaderNone || v.app.checked(v.all)
		v.proofSolo="";v.proofBeforeSolo=nil
		if !hide {clear(v.hidden)} else {for _,plate:=range v.plates {v.hidden[plate.Name]=true}}
		v.syncPlateSelection()
		v.platesChanged()
	case idReaderScan, idReaderScanSelection:
		if !v.app.busy {
			limit, valid := parseProofTACLimit(getText(v.proofTACLimit))
			if !valid {
				v.app.setUIMessage(v.scanReport, uiProofTACInvalid)
				return true
			}
			req := v.request("scan")
			req.View.TACLimit = limit
			if id == idReaderScanSelection {
				req.View.Order = v.selectedSourcePages()
				if len(req.View.Order) == 0 {
					return true
				}
			} else {
				req.View.Order = slices.Clone(v.order)
			}
			if v.app.run(req) {
				setText(v.scanReport, "")
			}
		}
	case idReaderRotateLeft, idReaderRotateRight, idReaderMoveBack, idReaderMoveAhead, idReaderUndo, idReaderSave,
		idReaderMoveTo, idReaderDeletePages:
		if v.app.busy {
			return true
		}
		switch id {
		case idReaderRotateLeft:
			v.rotate(-90)
		case idReaderRotateRight:
			v.rotate(90)
		case idReaderMoveBack:
			v.stepSelectedPages(-1)
		case idReaderMoveAhead:
			v.stepSelectedPages(1)
		case idReaderMoveTo:
			v.moveToPosition()
		case idReaderDeletePages:
			v.deleteSelectedPages()
		case idReaderUndo:
			v.undo()
		case idReaderSave:
			if v.changed() {
				v.app.saveDocument(true)
			}
		}
	default:
		return false
	}
	return true
}

func (v *documentView) paintCanvas(dc uintptr) {
	viewport := v.viewport
	fillColor(dc, viewport, editorColor)
	if v.overview && v.ready() {
		v.paintOverview(dc)
		return
	}
	if len(v.spread.sheets) == 0 {
		text := "Otevřít PDF"
		if v.describing {
			text = "Načítám dokument…"
		} else if v.readerError != "" {
			text = v.readerError
		}
		if v.app.full {
			text += "   ·   Esc zpět"
		}
		drawText(dc, text, viewport, v.app.titleFont, mutedColor, 1)
		return
	}
	_, height := v.viewportSize()
	saved, _, _ := gdi32.NewProc("SaveDC").Call(dc)
	gdi32.NewProc("IntersectClipRect").Call(dc, uintptr(viewport.left), uintptr(viewport.top), uintptr(viewport.right), uintptr(viewport.bottom))
	gdi32.NewProc("SetStretchBltMode").Call(dc, 4)
	cache := v.activeCache()
	grid := v.layoutGridVisible()
	for _, page := range v.spread.visible(v.scrollY, height) {
		number := v.order[page.index]
		bounds := v.pageBounds(page)
		bitmap := cache.frames[number].image
		hasDetail := v.hasDetailFrame(number, bounds)
		if bitmap != nil {
			drawBitmap(dc, bitmap, int(bounds.left), int(bounds.top), int(bounds.right-bounds.left), int(bounds.bottom-bounds.top))
		} else {
			fillColor(dc, bounds, paletteColor{255, 255, 255})
			if !hasDetail {
				hint := "Načítám stránku…"
				if cache.failed[number] || v.detailFailed(number) {
					hint = "Stránku nelze vykreslit."
				}
				drawText(dc, hint, bounds, v.app.normalFont, paperInkColor, 1)
			}
		}
		v.paintDetails(dc, number, bounds)
		if grid && (hasDetail || bitmap != nil) {
			v.paintLayoutGrid(dc, bounds, v.pageDimensions(number, v.box()))
		}
		v.paintSearchHighlights(dc, number, bounds)
		if v.hasReadingSelection() && v.readingSelection.pick.source == number {
			paintTextSelectionTint(dc, bounds, v.readingSelection.bounds, v.readingSelection.dim)
		}
		if !v.secondary {
			v.app.paintTextSelection(dc, number, bounds)
			v.app.paintObjectSelection(dc, number, bounds)
		}
		v.paintMixedSelection(dc, number, bounds)
	}
	v.paintCanvasSelection(dc)
	gdi32.NewProc("RestoreDC").Call(dc, saved)
	if v.app.full {
		w, h := int(viewport.right), int(viewport.bottom)
		badge := rect{int32(w - v.app.scale(209)), int32(h - v.app.scale(39)), int32(w - v.app.scale(12)), int32(h - v.app.scale(10))}
		fillColor(dc, badge, panelColor)
		drawText(dc, fmt.Sprintf("%d / %d   ·   Esc zpět", v.page+1, len(v.order)), badge, v.app.normalFont, textColor, 1)
	}
}

// The owner-drawn row and hit test share the same local rectangle.
func (v *documentView) proofSoloRect(row rect) rect {
 d:=v.app.scale
 if row.right-row.left<int32(d(175)) {return rect{}}
 width:=max(d(66),v.app.captionWidth(v.app.uiText(uiMessage("win32.properties.ProofRestorePlates")),v.app.normalFont)+d(10))
 width=min(width,int(row.right-row.left)/3)
 return rect{row.right-int32(width+d(3)),row.top+int32(d(2)),row.right-int32(d(3)),row.bottom-int32(d(2))}
}
func (v *documentView) isolateProofPlate(index int) {
 if !v.ready() || !v.proofMode() || v.app.busy || index<0 || index>=len(v.plates) {return}
 page:=v.order[v.page];name:=v.plates[index].Name
 if v.proofSolo==name && v.proofSoloPage==page && v.proofBeforeSolo!=nil {
  v.hidden=v.proofBeforeSolo;v.proofBeforeSolo=nil;v.proofSolo=""
 } else {
  if v.proofSolo=="" || v.proofSoloPage!=page || v.proofBeforeSolo==nil {
   v.proofBeforeSolo=make(map[string]bool,len(v.hidden));for k,b:=range v.hidden {v.proofBeforeSolo[k]=b}
  }
  v.proofSolo=name;v.proofSoloPage=page
  for _,p:=range v.plates {v.hidden[p.Name]=p.Name!=name}
 }
 v.syncPlateSelection();v.platesChanged()
}
func (v *documentView) proofPlateInput(msg *winMessage) bool {
 if msg.window!=v.list || v.list==0 {return false}
 if msg.message==0x0202 && v.proofRowMouse {v.proofRowMouse=false;return true}
 if !v.proofMode() || !v.ready() || v.app.busy {return false}
 if msg.message==0x0100 && msg.wParam==0x0d {index,_,_:=sendMessage.Call(v.list,0x019f,0,0);v.isolateProofPlate(int(index));return true}
 if msg.message!=0x0201 && msg.message!=0x0203 {return false}
 pos:=point{int32(int16(msg.lParam)),int32(int16(msg.lParam>>16))}
 raw,_,_:=sendMessage.Call(v.list,0x01a9,0,msg.lParam) // LB_ITEMFROMPOINT
 index:=int(raw&0xffff)
 if raw>>16!=0 || index>=len(v.plates) {return false}
 var row rect
 result,_,_:=sendMessage.Call(v.list,0x0198,uintptr(index),uintptr(unsafe.Pointer(&row)))
 if int32(result)<0 || !contains(v.proofSoloRect(row),pos.x,pos.y) {return false}
 v.proofRowMouse=true
 if msg.message==0x0201 {v.isolateProofPlate(index)}
 return true
}

func (v *documentView) setReaderFlow(continuous bool) {
	if !v.ready() || v.app.busy {return}
	v.setPageOverview(false)
	if v.continuous==continuous {return}
	v.pageWheel=pageWheelGesture{}
	x,y:=v.viewportSize()
	anchor,ok:=v.spread.anchor(v.scrollX+x/2,v.scrollY+y/2)
	v.continuous=continuous
	if !v.secondary {index:=1;if continuous {index=0};chooseCombo(v.flow,index)}
	if ok {v.page,v.reference=anchor.index,anchor.index}
	v.buildLayout()
	if ok {v.restore(anchor,x/2,y/2)}
	v.changedViewport()
}
