package main

import (
	"math"
	"slices"
	"strings"
	"syscall"
	"unsafe"
)

const idInlineText = 490

type inlineTextFrame struct {
	flow      textFlow
	stored    *storedTextBlock
	newBounds *searchRect
	editable  bool
}

type inlineTextEditor struct {
	metric inlineMetricPreview
	oriented *orientedInline
	orientedClip [4]point
	rowStops []rect
	sourceInsert *inlineInsertion
	handle                uintptr
	frames                []inlineTextFrame
	active                int
	original              string
	initialStyle          inlineTextStyle
	hasExtraTypography    bool
	typographySpans       []inlineTypographySpan
	importedWordSpaces    []float64
	wordSpacePending      bool
	paragraphPending      [paragraphFieldCount]bool
	hasParagraphSpacing   bool
	paragraphSpacing      []paragraphLayout
	sourceBounds, bounds  searchRect
	firstBaseline         float64
	leftLimit, rightLimit float64
	fixedWidth, loading   bool
	initialFixedWidth     bool
	nativeWrap            bool
	visible               bool
	foreground            uintptr
	background            uintptr
	live                  inlinePDFPreview
	backdrop              *printBitmap
	backdropRegion        screenRegion
	backdropRequested     bool
	capture, composite    viewportSurface
	serial                uint64
	rect, pageArea, clip  rect
	dpi, pixels           int
	previewStyle          inlineTextStyle
	mixedFormat           uint32
	layoutPosted          bool
	layoutControl         uintptr
	textPixels            float64
	fontHandles           map[string]uintptr
	glyphPositions        []inlineGlyphPosition
	sourceRuns            []inlineTextRun
	clickedRun            *inlineTextRun
	clickedOffset         int
	caretAffinity         int
	caretBlink            inlineCaretBlink
	pristine, caretHidden bool
	mouseSelecting        bool
	mouseAnchor           int
	clickSeries inlineClickSeries
	mouseRangeStart, mouseRangeEnd int
	mousePhase int
}

type inlineTextStyle struct {
	font                           string
	size, leading, tracking, width float64
	alignment                      int
	bold, italic, underline        bool
}

type inlineCharFormat struct {
	size, mask, effects                     uint32
	height, offset                          int32
	color                                   uint32
	charset, pitch                          byte
	face                                    [32]uint16
	_                                       uint16 // CHARFORMATW tail padding before the extension
	weight                                  uint16
	spacing                                 int16
	background, locale, reserved            uint32
	style                                   int16
	kerning                                 uint16
	underline, animation, author, reserved2 byte
}

type inlineParaFormat struct {
	size, mask                                                                                      uint32
	numbering, effects                                                                              uint16
	start, right, offset                                                                            int32
	alignment, tabCount                                                                             uint16
	tabs                                                                                            [32]int32
	before, after, spacing                                                                          int32
	style                                                                                           int16
	rule, outline                                                                                   byte
	shadeWeight, shadeStyle, numberStart, numberStyle, numberTab, borderSpace, borderWidth, borders uint16
}

func (a *app) createInlineTextEditor() {
	e := &a.textTool.inline
	e.active = -1
	if syscall.NewLazyDLL("Msftedit.dll").Load() == nil {
		e.handle, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(wideString("RICHEDIT50W"))), 0,
			wsChild|wsTabstop|0x1000|0x0044|0x0100, 0, 0, 1, 1, a.window, idInlineText, a.instance, 0)
	}
	if e.handle != 0 {
		sendMessage.Call(e.handle, 0x0459, 2|8, 0)          // EM_SETTEXTMODE, TM_RICHTEXT | TM_MULTILEVELUNDO
		sendMessage.Call(e.handle, 0x0452, 256, 0)          // EM_SETUNDOLIMIT
		sendMessage.Call(e.handle, 0x0445, 0, 1|0x00080000) // EM_SETEVENTMASK, ENM_CHANGE | ENM_SELCHANGE
		sendMessage.Call(e.handle, 0x0443, 0, 0x00ffffff)   // EM_SETBKGNDCOLOR
		sendMessage.Call(e.handle, 0x0435, 0, 8000)         // EM_EXLIMITTEXT
		e.background = 0xffffff
		sendMessage.Call(e.handle, 0x0448, 0, 1) // Disable soft wrapping until a fixed width is chosen.
		comctl32.NewProc("SetWindowSubclass").Call(e.handle, inlinePaintSubclass, 1, 0)
	}
}

func (a *app) inlineStyle() inlineTextStyle {
	p := &a.textTool
	size, _ := a.inlineMetric(p.size, inlineSize, 1, 600, p.inline.initialStyle.size)
	leading, _ := readTextNumber(p.leading, .7, 5)
	tracking, _ := a.inlineMetric(p.tracking, inlineTracking, -72, 72, p.inline.initialStyle.tracking)
	width, _ := readTextNumber(p.width, 1, 20000)
	return inlineTextStyle{p.fontKeys[max(0, comboIndex(p.font))], size, leading, tracking, width, p.alignment,
		a.checked(p.bold), a.checked(p.italic), a.checked(p.underline)}
}

func (a *app) inlineMetric(control uintptr, flag uint32, low, high, fallback float64) (float64, bool) {
	if a.textTool.inline.mixedFormat&flag != 0 && getText(control) == mixedTextNumber {
		return fallback, true
	}
	return readTextNumber(control, low, high)
}

func (a *app) inlineCurrent() *inlineTextFrame {
	e := &a.textTool.inline
	if e.active < 0 || e.active >= len(e.frames) {
		return nil
	}
	return &e.frames[e.active]
}

func (a *app) inlineDirty() bool {
	e := &a.textTool.inline
	frame := a.inlineCurrent()
	if frame == nil || !frame.editable || e.loading {
		return false
	}
	if frame.newBounds != nil {
		return strings.TrimSpace(a.inlineValue()) != ""
	}
	modified, _, _ := sendMessage.Call(e.handle, 0x00c6, 0, 0) // EM_CANUNDO
	style := a.inlineStyle()
	return e.layoutPosted && e.layoutControl == a.textTool.charScale && e.layoutControl != 0 ||
		a.inlineValue() != e.original || e.wordSpacePending || slices.Contains(e.paragraphPending[:], true) ||
		modified != 0 || e.fixedWidth != e.initialFixedWidth ||
		e.fixedWidth && style.width != e.initialStyle.width ||
		style.leading != e.initialStyle.leading || style.alignment != e.initialStyle.alignment
}

// Editorial commands continue after the draft was written. On any error the
// native editor and its selection stay open so the user can fix or undo the input.
func (a *app) saveInlineBefore(next func()) bool {
	return a.saveInlineWithContinuation(func(int) { next() })
}

func (a *app) saveInlineBeforeToolChange(next func()) bool {
	if !a.inlineDirty() {
		return false
	}
	v, tab := a.view, a.activeTab
	source := a.textTool.pick.source
	start, end := inlineSelection(a.textTool.inline.handle)
	content := a.inlineValue()
	return a.saveInlineWithContinuation(func(writtenBlock int) {
		next()
		if start == end || writtenBlock == 0 || a.activeTab != tab || a.view != v || !slices.Contains(v.order, source) {
			return
		}
		// The text write created a new PDF revision and its old glyph IDs
		// are stale. Reopen the exact written block before restoring offsets.
		pick := v.canvasPick()
		pick.source, pick.mode = source, textBlock
		pick.resumeRange = &textRangeResume{writtenBlock, start, end, content}
		v.requestNativeText(pick)
	})
}

func (a *app) saveInlineWithContinuation(next func(int)) bool {
	if !a.inlineDirty() {
		return false
	}
	if !a.busy {
		a.textTool.afterEdit = next
		a.startTextEdit()
		if !a.busy {
			a.textTool.afterEdit = nil
		}
	}
	return true
}

func (a *app) clearInlineFrames() {
	e := &a.textTool.inline
	e.discardPreview()
	e.frames, e.active = nil, -1
	e.backdrop, e.backdropRequested = nil, false
	e.serial++
	e.layoutPosted, e.layoutControl = false, 0
	e.capture.close()
	e.composite.close()
	e.endInlineMouse()
	e.stopCaretBlink()
	e.metric = inlineMetricPreview{}
	e.visible, e.pristine, e.mouseSelecting = false, false, false
	e.mixedFormat = 0
	e.rowStops = nil
	e.oriented=nil
	e.glyphPositions = nil
	e.sourceRuns, e.clickedRun, e.sourceInsert = nil, nil, nil
	if e.handle != 0 {
		showWindow.Call(e.handle, 0)
	}

	e.previewStyle = inlineTextStyle{}
	e.rect, e.clip = rect{}, rect{}
	a.clearInlineFonts()
}

func (a *app) setInlineFrames(flow textFlow, stored *storedTextBlock, pick textSelection) {
	e := &a.textTool.inline
	a.clearInlineFrames()
	if flow.text == "" {
		return
	}
	groups := []textFlow{flow}
	if len(flow.paragraphs) > 1 {
		switch {
		case pick.change != replaceSelection:
			groups = make([]textFlow, 0, len(flow.paragraphs))
			for _, paragraph := range flow.paragraphs {
				section := (textFlow{paragraphs: [][]textLine{paragraph}}).glyphs()
				groups = append(groups, layoutText(section))
			}
		case pick.region():
			groups = inlineTextColumns(flow)
		}
	}
	for _, group := range groups {
		glyphs := group.glyphs()
		counts := make(map[int]int)
		for _, glyph := range glyphs {
			counts[glyph.run]++
		}
		editable := len(glyphs) <= 8000
		for run, count := range counts {
			object := a.textTool.model.Objects[run]
			if !object.Editable || object.WholeRunOnly && count != len(object.Glyphs) {
				editable = false
				break
			}
		}
		e.frames = append(e.frames, inlineTextFrame{flow: group, stored: stored, editable: editable})
	}
	for i, frame := range e.frames {
		if frame.editable {
			a.focusInlineFrame(i, pick.point, a.canvasTextCursor && pick.inventory.text == 0 && !pick.region() && pick.mode != textBlock && pick.change == replaceSelection)
			if pick.caretGesture && e.visible {
				a.resumeCaretGesture(pick)
			}
			return
		}
	}
	if len(e.frames) != 0 {
		a.focusInlineFrame(0, pick.point, false)
	}
}

func inlineTextColumns(flow textFlow) []textFlow {
	var columns []textFlow
	for _, paragraph := range flow.paragraphs {
		group := textFlow{paragraphs: [][]textLine{paragraph}}
		for _, line := range paragraph {
			group.bounds = mergeTextBounds(group.bounds, line.bounds)
			group.text += joinGlyphs(line) + "\n"
		}
		group.text = strings.TrimSuffix(group.text, "\n")
		if group.text == "" {
			continue
		}
		for i, column := range columns {
			overlap := min(column.bounds[2], group.bounds[2]) - max(column.bounds[0], group.bounds[0])
			width := min(column.bounds[2]-column.bounds[0], group.bounds[2]-group.bounds[0])
			separateRows := group.bounds[1] >= column.bounds[3]-paragraph[0].em*.2
			if separateRows && overlap >= width*.65 {
				columns[i].bounds = mergeTextBounds(column.bounds, group.bounds)
				columns[i].text += "\n" + group.text
				columns[i].paragraphs = append(columns[i].paragraphs, paragraph)
				group.text = ""
				break
			}
		}
		if group.text != "" {
			columns = append(columns, group)
		}
	}
	return columns
}

func (a *app) focusInlineFrame(index int, caret textPoint, useCaret bool) {
	p, e := &a.textTool, &a.textTool.inline
	if e.handle == 0 {
		a.report("Editor textu systému Windows se nepodařilo otevřít.")
		return
	}
	if index < 0 || index >= len(e.frames) {
		return
	}
	e.discardPreview()
	frame := &e.frames[index]
	e.metric = inlineMetricPreview{}
	e.active, e.loading, e.fixedWidth, e.pixels = index, true, false, 0
	e.hasExtraTypography, e.typographySpans = false, nil
	e.importedWordSpaces = nil
	e.wordSpacePending = false
	e.paragraphPending = [paragraphFieldCount]bool{}
	e.hasParagraphSpacing, e.paragraphSpacing = false, nil
	e.mixedFormat = 0
	e.backdrop, e.backdropRequested = nil, false
	e.serial++
	e.layoutPosted, e.layoutControl = false, 0
	e.clickSeries=inlineClickSeries{}
	e.mousePhase=0
	if frame.newBounds != nil {
		a.configureNewTextFrame(frame)
	} else {
		a.configureSourceTextFrame(frame)
	}
	e.initialFixedWidth = e.fixedWidth
	e.initialStyle = a.inlineStyle()
	e.previewStyle = inlineTextStyle{}
	content, runs := a.initialInlineContent(frame)
	e.oriented=nil
	e.sourceRuns, e.clickedRun = runs, nil
	e.original = content
	e.sourceInsert = nil
	sendMessage.Call(e.handle, 0x00cf, 0, 0)
	a.loadInlineFrameText(content, runs)
	for _, run := range runs {
		e.hasExtraTypography = e.hasExtraTypography || run.WordSpace != 0 || run.HorizontalScale != 0 && run.HorizontalScale != 100
		if _, ok := e.wordSpaceTag(run.WordSpace); !ok {
			frame.editable = false
		}
		a.setInlineCharacters(run.Start, run.End, run, inlineBaseMask|inlineExtraMask, true)
	}
	a.formatInlineParagraph(e.initialStyle)
	a.loadParagraphSpacing(content, frame.stored)
	sendMessage.Call(e.handle, 0x00b1, 0, 0)
	sendMessage.Call(e.handle, 0x00cf, uintptr(boolFlag(!frame.editable)), 0) // EM_SETREADONLY
	if frame.newBounds != nil {
		style := inlineTextRun{Font: e.initialStyle.font, Size: e.initialStyle.size, Color: uint32(e.foreground)}
		a.formatEmptyTextFrame(style, inlineBaseMask|inlineExtraMask)
	}
	sendMessage.Call(e.handle, 0x00cd, 0, 0) // EM_EMPTYUNDOBUFFER
	sendMessage.Call(e.handle, 0x00b9, 0, 0) // EM_SETMODIFY
	e.loading, e.pristine = false, frame.newBounds == nil
	a.updateTextActions()
	a.layoutInlineEditor()
	if frame.newBounds == nil && !useCaret && (!a.canvasTextCursor || p.pick.region() || p.pick.mode == textBlock || p.pick.inventory.text != 0 || p.pick.change != replaceSelection) {
		selectInline(e.handle, 0, -1)
	}
    if e.visible {
        if p.pick.moved == nil {
            setFocus.Call(e.handle)
        }
        if useCaret {
			at := screenTextPoint(e.pageArea, caret)
			index := a.originalInlinePosition(at.x, at.y)
			selectInline(e.handle, index, index)
			e.primeMetricCaret()
		}
	}
	a.syncInlineControls(0)
	a.view.invalidateCanvas()
	a.view.schedule()
}

func (a *app) configureSourceTextFrame(frame *inlineTextFrame) {
	p, e := &a.textTool, &a.textTool.inline
	e.sourceBounds = frame.flow.bounds
	e.firstBaseline = frame.flow.paragraphs[0][0].baseline
	first := p.model.Objects[frame.flow.glyphs()[0].run]
	e.foreground = paletteColor{first.Fill[0], first.Fill[1], first.Fill[2]}.win()
	a.loadInlineFonts(frame)
	font := a.inlineFontForRun(first)
	chooseCombo(p.font, max(0, slices.Index(p.fontKeys, font)))
	original := p.fontNames[font]
	if original == "" {
		original = first.Font
	}
	setText(p.original, original)
	setText(p.size, formatTextNumber(first.nominalSize()))
	leading := 1.2
	if lines := frame.flow.paragraphs[0]; len(lines) >= 2 {
		size, _ := readTextNumber(p.size, 1, 600)
		if size > 0 {
			leading = min(5, max(.7, (lines[1].baseline-lines[0].baseline)/size))
		}
	}
	setText(p.leading, formatTextNumber(leading))
	setText(p.tracking, formatTextNumber(first.Tracking))
	setText(p.baselineShift, formatTextNumber(first.BaselineShift))
	width := first.HorizontalScale
	if width == 0 {
		width = 100
	}
	setText(p.charScale, formatTextNumber(width))
	setText(p.wordSpace, formatTextNumber(first.WordSpace))
	setText(p.width, formatTextNumber(max(1, e.sourceBounds[2]-e.sourceBounds[0])))
	p.alignment = 0
	a.setChecked(p.bold, first.Bold)
	a.setChecked(p.italic, first.Italic)
	a.setChecked(p.underline, first.Underline)
	a.setChecked(p.strike, first.Strike)
	a.setChecked(p.smallCaps, first.SmallCaps)
	a.setInlineScriptChecks(first.Script)
	if saved := frame.stored; saved != nil && saved.Rotation != float64(p.rotation) {
		e.fixedWidth = saved.FixedWidth
		p.alignment = min(max(saved.Alignment, 0), len(textAlignments)-1)
		setText(p.leading, formatTextNumber(saved.Leading))
		setText(p.tracking, formatTextNumber(saved.Tracking))
		setText(p.width, formatTextNumber(saved.Width))
		e.leftLimit, e.rightLimit = 0, p.dim[0]
		return
	}
	if saved := frame.stored; saved != nil && saved.Rotation == float64(p.rotation) {
		anchor := pdfPointToText(saved.Origin, p.model.Boxes[p.pick.box], p.rotation)
		x, y := anchor[0]*p.dim[0], anchor[1]*p.dim[1]
		if x >= 0 && y >= 0 && saved.Width >= 1 && x+saved.Width <= p.dim[0]+.003 {
			right := x + saved.Width
			if !saved.FixedWidth {
				right = max(right, e.sourceBounds[2])
			}
			e.sourceBounds[0], e.sourceBounds[1], e.sourceBounds[2] = x, y, right
			e.fixedWidth = saved.FixedWidth
			p.alignment = min(max(saved.Alignment, 0), len(textAlignments)-1)
			setText(p.leading, formatTextNumber(saved.Leading))
			setText(p.tracking, formatTextNumber(saved.Tracking))
			setText(p.width, formatTextNumber(saved.Width))
		}
	}
	included := map[[2]int]bool{}
	for _, glyph := range frame.flow.glyphs() {
		included[[2]int{glyph.run, glyph.index}] = true
	}
	glyphs, _, _ := a.view.nativeTextGeometry(p.model, p.pick)
	e.leftLimit, e.rightLimit = inlineNeighbourEdges(e.sourceBounds, glyphs, included, p.dim[0])
}

// Keep the original reading axes and glyph proportions when writing the edit
// from RichEdit's horizontal editing surface.
func (a *app) preserveInlineGeometry(frame *inlineTextFrame, block *textBlockEdit) {
	p := &a.textTool
	first := frame.flow.paragraphs[0][0].glyphs[0]
	run := p.model.Objects[first.run]
	angle := run.angle()
	if frame.stored != nil {
		angle = frame.stored.Rotation
	}
    if geometry := run.Geometry; geometry != nil {
        stretch := geometry[0]
        if len(block.Runs) != 0 && run.Face != "" && block.Runs[0].Font == run.Face && run.FaceStretch > 0 {
            stretch /= run.FaceStretch
        }
        if math.Abs(stretch-1) > .0001 {
            block.GeometryStretch = stretch
        }
        block.GeometryShear = geometry[1]
    }
    if block.GeometryStretch == 0 && block.GeometryShear == 0 &&
            math.Abs(math.Remainder(angle-float64(p.rotation), 360)) <= .01 {
        return
    }
    sine, cosine := math.Sincos(angle * math.Pi / 180)
    shear := block.GeometryShear
    baseline := .9 * run.nominalSize()
    at := run.lineOrigin(run.Glyphs[first.index].Origin)
    block.Origin = textPoint{at[0] + (shear*cosine-sine)*baseline, at[1] + (shear*sine+cosine)*baseline}
    if block.Wrap {
        block.Width = a.inlineStyle().width
    }
	if saved := frame.stored; saved != nil {
		block.Origin = saved.Origin
		if saved.BaselineOffset > 0 {
			baseline = saved.BaselineOffset
		} else {
			baseline = max(0, (at[0]-block.Origin[0])*sine-(at[1]-block.Origin[1])*cosine-saved.paragraphOffset(run.Block.Paragraph))
		}
	}
	block.Rotation = angle
	block.Baseline = &baseline
	block.Height = min(20000, math.Hypot(p.dim[0], p.dim[1]))
	block.Lines = nil
	if !block.Wrap && block.Align == "left" && block.Leading == p.inline.initialStyle.leading {
		for _, paragraph := range frame.flow.paragraphs {
			for _, line := range paragraph {
				glyph := line.glyphs[0]
				lineRun := p.model.Objects[glyph.run]
				origin := lineRun.lineOrigin(lineRun.Glyphs[glyph.index].Origin)
				dx, dy := origin[0]-block.Origin[0], origin[1]-block.Origin[1]
				left, down := dx*cosine+dy*sine, dx*sine-dy*cosine
                left += shear*down
				if saved := frame.stored; saved != nil {
					index := lineRun.Block.Paragraph
					if index >= 0 && index < len(saved.ParagraphSpacing) {
						layout := saved.ParagraphSpacing[index]
						left -= layout.Left + layout.First
						down -= saved.paragraphOffset(index)
					}
				}
				block.Lines = append(block.Lines, textPoint{left, max(0, down)})
			}
		}
	}
}

func boolFlag(value bool) uint32 {
	if value {
		return 1
	}
	return 0
}

func (a *app) inlineFrameAt(pick textSelection) int {
	p := &a.textTool
	if p.pick.source != pick.source || p.pick.generation != pick.generation {
		return -1
	}
	x, y := pick.point[0]*p.dim[0], pick.point[1]*p.dim[1]
	for i, frame := range p.inline.frames {
		b := frame.flow.bounds
		if x >= b[0]-2 && x <= b[2]+2 && y >= b[1]-3 && y <= b[3]+3 {
			return i
		}
	}
	return -1
}

func (a *app) editFrameAt(pick textSelection) bool {
	index := a.inlineFrameAt(pick)
	if index < 0 {
		return false
	}
	if index != a.textTool.inline.active && a.saveInlineBefore(a.resumeTextPick(pick)) {
		return true
	}
	if index != a.textTool.inline.active {
		a.focusInlineFrame(index, pick.point, true)
	}
	return true
}

func (a *app) layoutInlineEditor() {
	p, e, v := &a.textTool, &a.textTool.inline, a.view
	frame := a.inlineCurrent()
	if frame == nil || !frame.editable || e.loading || e.handle == 0 {
		if e.visible && frame != nil && !frame.editable {
			showWindow.Call(e.handle, 0)
			e.stopCaretBlink()
			e.visible = false
		}
		return
	}
	oldArea, oldClip, oldBounds, oldStyle := e.pageArea,e.clip,e.bounds,e.previewStyle
	area, source := v.textSheetAt(0, 0, p.pick.source)
	if source == 0 || v.generation != p.pick.generation || a.full || a.commandBar.hand || p.dim[0] <= 0 || a.mode != idTextTab || v.contentMove.activePixels(a.scale(4)) {
		e.discardPreview()
		e.endInlineMouse()
		if e.visible {
			showWindow.Call(e.handle, 0)
			e.stopCaretBlink()
			e.visible = false
		}
		return
	}
	e.pageArea = area
	e.pristine = frame.newBounds == nil && !a.inlineDirty()
	scale := float64(area.right-area.left) / p.dim[0]
	style := a.inlineStyle()
	if style.size <= 0 || style.leading <= 0 || e.fixedWidth && style.width <= 0 {
		return
	}
	px := max(1, min(1900, int(math.Round(style.size*scale))))
	a.zoomInlineEditor(scale)
	if e.nativeWrap != e.fixedWidth {
		e.nativeWrap = e.fixedWidth
		sendMessage.Call(e.handle, 0x0448, 0, uintptr(boolFlag(!e.nativeWrap))) // EM_SETTARGETDEVICE
	}
	e.pixels = px
	content := a.inlineValue()
	if a.layoutOriented(frame, style, content, scale) {
		return
	}
	e.oriented = nil
	paragraphs, valid := a.previewParagraphs(content)
	if !valid { return }
	desired := style.width
	if !e.fixedWidth {
		var inset float64
		for _, paragraph := range paragraphs {
			inset = max(inset, paragraph.Left+max(0., paragraph.First)+paragraph.Right)
		}
		desired = max(e.sourceBounds[2]-e.sourceBounds[0], a.measureInlineWidth(style, scale)*e.metricStretch(content)+inset)
		if p.pick.insertPoint {
			desired = max(18, desired)
		}
	}
	left, width := inlineHorizontal(e.sourceBounds, e.leftLimit, e.rightLimit, max(1, desired), style.alignment)
	top := max(0., min(e.sourceBounds[1], e.firstBaseline-.9*e.initialStyle.size))
	padding := int32(max(1, a.scale(1)))
	box := rect{area.left + int32(math.Round(left*scale)) - padding,
		area.top + int32(math.Round(top*scale)) - padding, 0, 0}
	box.right = box.left + int32(math.Ceil(width*scale)) + 2*padding + 2
	// Set the width first so RichEdit reports the current number of wrapped lines.
	height := max(1, e.rect.bottom-e.rect.top)
	box.bottom = box.top + height
	if box.right-box.left != e.rect.right-e.rect.left {
		// Measure in place without moving pixels from the previous page or toolbar.
		user32.NewProc("SetWindowPos").Call(e.handle, 0, 0, 0, uintptr(box.right-box.left), uintptr(height), 0x011e)
	}
	lines, _, _ := sendMessage.Call(e.handle, 0x00ba, 0, 0) // EM_GETLINECOUNT
	lines = max(lines, uintptr(strings.Count(content, "\n")+1))
	if e.fixedWidth && e.metricStretch(content)>1 {
		lines = uintptr(math.Ceil(float64(lines)*e.metricStretch(content)))
	}
	wantedHeight := int32(math.Ceil((1.25+float64(max(1, int(lines))-1)*style.leading)*float64(px))) + padding*2 + 4
	var paragraphHeight float64
	for _, spacing := range paragraphs {
		paragraphHeight += spacing.Before + spacing.After
	}
	wantedHeight += int32(math.Ceil(paragraphHeight * scale))
	wantedHeight = max(wantedHeight, int32(math.Ceil((e.sourceBounds[3]-top)*scale))+padding*3)
	box.bottom = box.top + wantedHeight
	box = a.anchorInlinePreview(frame, box, scale)
	box.bottom = min(area.bottom+1, box.bottom)
	e.bounds = searchRect{left, top, left + width, min(p.dim[1], top+float64(wantedHeight)/scale)}
	if !v.positionInlineWindow(e,box,area) { return }
	if !e.visible {
		e.visible = true
		showWindow.Call(e.handle, 5)
	}
	if e.pristine || oldArea!=e.pageArea || oldClip!=e.clip || oldBounds!=e.bounds || oldStyle!=e.previewStyle {
		e.discardPreview()
	}
	if e.live.image==nil { e.queuePreview() }
	if !e.fixedWidth {
		value := formatTextNumber(math.Floor(width*100) / 100)
		if getText(p.width) != value {
			e.loading = true
			setText(p.width, value)
			e.loading = false
		}
	}
}

func intersectInlineRect(a, b rect) rect {
	return rect{max(a.left, b.left), max(a.top, b.top), min(a.right, b.right), min(a.bottom, b.bottom)}
}

func (a *app) measureInlineWidth(style inlineTextStyle, scale float64) float64 {
	e := &a.textTool.inline
	dc, _, _ := user32.NewProc("GetDC").Call(e.handle)
	if dc == 0 {
		return e.sourceBounds[2] - e.sourceBounds[0]
	}
	defer user32.NewProc("ReleaseDC").Call(e.handle, dc)
	font, _, _ := gdi32.NewProc("CreateFontW").Call(uintptr(-e.pixels), 0, 0, 0, 400,
		0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wideString(style.font))))
	if font == 0 {
		return e.sourceBounds[2] - e.sourceBounds[0]
	}
	defer gdiDelete.Call(font)
	old, _, _ := gdiSelect.Call(dc, font)
	defer gdiSelect.Call(dc, old)
	width := 0.
	for _, line := range strings.Split(strings.ReplaceAll(getText(e.handle), "\r\n", "\n"), "\n") {
		line = strings.ReplaceAll(line, "\t", "    ")
		encoded := syscall.StringToUTF16(line)
		var measure point
		gdi32.NewProc("GetTextExtentPoint32W").Call(dc, uintptr(unsafe.Pointer(&encoded[0])), uintptr(len(encoded)-1), uintptr(unsafe.Pointer(&measure)))
		extent := float64(measure.x)/scale + float64(max(0, len([]rune(line))-1))*style.tracking
		width = max(width, extent+.75)
	}
	return width
}

func (a *app) inlineControlChange(handle uintptr) {
	p, e := &a.textTool, &a.textTool.inline
	if e.loading || a.inlineCurrent() == nil {
		return
	}
	// Coalesce repeated keystrokes in one field, but never let a later
	// control replace a pending character-width or leading adjustment.
	if e.layoutPosted && e.layoutControl != 0 && e.layoutControl != handle && handle != e.handle &&
		(handle == p.leading || handle == p.width || handle == p.charScale || slices.Contains(p.paragraphFields[:], handle)) {
		a.finishInlineLayout(e.layoutControl)
	}
	if handle == p.leading || handle == p.width || handle == p.charScale || slices.Contains(p.paragraphFields[:], handle) {
		e.beginMetricPreview()
	} else if handle == e.handle || handle == p.size || handle == p.tracking || handle == p.baselineShift || handle == p.wordSpace {
		e.discardPreview()
		e.metric.hold, e.metric.previous = false, nil
	}
	if handle == p.wordSpace {
		e.wordSpacePending = true
		if a.activeTab != nil {
			invalidate(a.activeTab.button)
		}
		a.refreshFooterInfo()
		return
	}
	for i, field := range p.paragraphFields {
		if handle == field {
			e.paragraphPending[i] = true
			if !e.layoutPosted {
				e.layoutPosted, e.layoutControl = true, handle
				postMessage.Call(a.window, wmInlineLayout, handle, uintptr(e.serial))
			}
			a.refreshFooterInfo()
			if a.activeTab != nil {
				invalidate(a.activeTab.button)
			}
			return
		}
	}
	switch handle {
	case e.handle, p.size, p.leading, p.tracking, p.width, p.baselineShift, p.charScale:
		if handle == e.handle {
			e.typographySpans = nil
			e.paragraphSpacing = nil
		}
		if a.activeTab != nil { invalidate(a.activeTab.button) }
		a.refreshFooterInfo()
		if handle == p.width {
			e.fixedWidth = getText(handle) != ""
		}
		if !e.layoutPosted {
			e.layoutPosted, e.layoutControl = true, handle
			postMessage.Call(a.window, wmInlineLayout, handle, uintptr(e.serial))
		}
	}
}

// Commit a complete decimal value as one native edit, after the field loses focus.
func (a *app) applyPendingWordSpace() bool {
	e := &a.textTool.inline
	if e.wordSpacePending && !e.loading && !a.busy {
		a.changeInlineCharacters(inlineWordSpace)
	}
	return !e.wordSpacePending
}

func (a *app) paintInlineFrames(dc uintptr, area rect) {
	p, e := &a.textTool, &a.textTool.inline
	if p.dim[0] <= 0 || p.dim[1] <= 0 {
		return
	}
	toPixel := func(b searchRect) rect {
		left := screenTextPoint(area, textPoint{b[0] / p.dim[0], b[1] / p.dim[1]})
		right := screenTextPoint(area, textPoint{b[2] / p.dim[0], b[3] / p.dim[1]})
		return rect{left.x, left.y, right.x, right.y}
	}
	for i, frame := range e.frames {
		if i == e.active && e.visible {
			if frame.newBounds != nil {
				if !p.pick.insertPoint {
					a.drawTextFrameOutline(dc, toPixel(e.bounds))
				}
			} else if e.holdingMetric() {
				if b := e.metric.previous; b != nil {
					a.paintInlineBackdrop(dc, area, frame.flow.highlightBounds(), toPixel)
					c := e.metric.clip
					drawBitmap(dc, b, int(c.left), int(c.top), b.width, b.height)
				}
			} else if !e.pristine {
				a.paintInlineBackdrop(dc, area, frame.flow.highlightBounds(), toPixel)
			}
			invalidate(e.handle)
		} else {
			paintTextSelectionTint(dc, area, frame.flow.selectionHighlightBounds(), p.dim)
		}
	}
}

func (a *app) resumeTextPick(pick textSelection) func() {
	position := slices.Index(a.view.order, pick.source)
	return func() {
		if position < 0 || position >= len(a.view.order) {
			return
		}
		pick.source, pick.generation = a.view.order[position], a.view.generation
		a.selectText(pick)
	}
}

// Transfer an already-started canvas gesture to the existing native editor.
// A released gesture simply restores the range; a held one continues using
// originalInlineMouse's established capture and UTF-16 position mapping.
func (a *app) resumeCaretGesture(pick textSelection) {
 e:=&a.textTool.inline
 start:=screenTextPoint(e.pageArea,pick.point)
 anchor:=a.originalInlinePosition(start.x,start.y)
 end:=anchor
 if pick.textDrag {p:=screenTextPoint(e.pageArea,pick.dragEnd);end=a.originalInlinePosition(p.x,p.y)}
 selectInline(e.handle,min(anchor,end),max(anchor,end))
 e.primeMetricCaret()
 if keyDown(0x01) && e.pristine {
  // Transfer capture only after clearing the old gesture, otherwise the
  // parent would cancel it on WM_CAPTURECHANGED.
  a.view.cancelCanvasSelection()
  a.comparison.view.cancelCanvasSelection()
  e.mouseSelecting=true
  e.mouseAnchor=anchor
  e.mousePhase=0
  e.clickSeries=inlineClickSeries{}
  user32.NewProc("SetCapture").Call(e.handle)
 }
 invalidate(e.handle)
 a.syncInlineControls(0)
}

func (v *documentView) positionInlineWindow(e *inlineTextEditor, box, area rect) bool {
	clip := intersectInlineRect(box, intersectInlineRect(v.viewport, area))
	if clip.right <= clip.left || clip.bottom <= clip.top {
		e.discardPreview()
		e.endInlineMouse()
		if e.visible {
			showWindow.Call(e.handle, 0)
			e.stopCaretBlink()
			e.visible = false
		}
		return false
	}
	var shape [4]point
	if e.oriented!=nil {shape=e.oriented.quad(e.oriented.extent,box)}
	if e.rect != box || e.clip != clip || !e.visible || e.orientedClip!=shape {
		// SWP_NOCOPYBITS | SWP_NOREDRAW | SWP_NOACTIVATE | SWP_NOZORDER.
		// Commit the child geometry and region together before either window paints.
		previous := e.clip
		region, _, _ := gdi32.NewProc("CreateRectRgn").Call(uintptr(clip.left-box.left), uintptr(clip.top-box.top),
			uintptr(clip.right-box.left), uintptr(clip.bottom-box.top))
		if region!=0 && e.oriented!=nil {e.oriented.clipWindow(region,box)}
		ok := uintptr(0)
		if region != 0 {
			ok, _, _ = user32.NewProc("SetWindowPos").Call(e.handle, 0, uintptr(box.left), uintptr(box.top), uintptr(box.right-box.left), uintptr(box.bottom-box.top), 0x011c)
			if ok != 0 { ok, _, _ = user32.NewProc("SetWindowRgn").Call(e.handle, region, 0) }
		}
		if ok == 0 {
			if region != 0 { gdiDelete.Call(region) }
			showWindow.Call(e.handle, 0)
			e.visible = false
			v.invalidateCanvas()
			return false
		}
		e.rect, e.clip, e.orientedClip = box, clip, shape
		if previous != (rect{}) { v.invalidateOverlay(previous) }
		invalidate(e.handle)
	}
	return true
}
