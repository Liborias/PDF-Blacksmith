package main

import (
	"math"
	"slices"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	wmInlineLayout = 0x8019
	inlineFace     = 0x20000000
	inlineSize     = 0x80000000
	inlineColor    = 0x40000000
	inlineTracking = 0x00200000
	inlineBaseline = 0x10000000 // CFM_OFFSET
	inlineCharScale = 0x00080000 // CFM_STYLE
	inlineWordSpace = 0x00008000 // CFM_REVAUTHOR
	inlineExtraMask = inlineCharScale | inlineWordSpace
	inlineBold     = 1
	inlineItalic   = 2
	inlineLine     = 4
	inlineStrike   = 8
	inlineSmallCaps = 0x40
	inlineSub      = 0x00010000 // CFE_SUBSCRIPT
	inlineSuper    = 0x00020000 // CFE_SUPERSCRIPT
	inlineScript   = inlineSub | inlineSuper
	inlineBaseMask = inlineFace | inlineSize | inlineColor | inlineTracking | inlineBaseline | inlineBold | inlineItalic | inlineLine | inlineStrike | inlineScript | inlineSmallCaps
)

type textScript int8

const (
	scriptSub    textScript = -1
	scriptNormal textScript = 0
	scriptSuper  textScript = 1
)

type inlineTextRun struct {
	Start     int     `json:"start"`
	End       int     `json:"end"`
	Font      string  `json:"font"`
	Size      float64 `json:"size"`
	Tracking  float64 `json:"tracking"`
	Color     uint32  `json:"color"`
	Bold      bool    `json:"bold"`
	Italic    bool    `json:"italic"`
	Underline bool    `json:"underline"`
	Strike    bool    `json:"strike,omitempty"`
	Script    textScript `json:"script,omitempty"`
	SmallCaps bool       `json:"small_caps,omitempty"`
	BaselineShift float64 `json:"baseline_shift,omitempty"`
	HorizontalScale float64 `json:"horizontal_scale,omitempty"`
	WordSpace     float64 `json:"word_spacing,omitempty"`
}

func (a *app) inlineValue() string {
	return a.textTool.inline.value()
}

func (e *inlineTextEditor) value() string {
	// RichEdit counts one UTF-16 unit per paragraph break internally.
	const capacity = 8002
	buf := make([]uint16, capacity)
	type getTextEx struct {
		bytes, flags, codePage uint32
		defaultChar, used      uintptr
	}
	request := getTextEx{bytes: capacity * 2, codePage: 1200}
	sendMessage.Call(e.handle, 0x045e, uintptr(unsafe.Pointer(&request)), uintptr(unsafe.Pointer(&buf[0])))
	return strings.ReplaceAll(syscall.UTF16ToString(buf), "\r", "\n")
}

func (a *app) initialInlineContent(frame *inlineTextFrame) (string, []inlineTextRun) {
	p := &a.textTool
	var content strings.Builder
	var runs []inlineTextRun
	p.inline.glyphPositions = nil
	p.inline.caretAffinity = -1
	offset, row := 0, 0
	appendText := func(value string, glyph layoutGlyph) {
		source := p.model.Objects[glyph.run]
		style := inlineTextRun{Font: a.inlineFontForRun(source),
			Size:     max(1, math.Round(source.nominalSize()*20)/20),
			Tracking: source.Tracking,
			Color:    uint32(paletteColor{source.Fill[0], source.Fill[1], source.Fill[2]}.win()),
			Bold:     source.Bold, Italic: source.Italic, Underline: source.Underline,
			Strike: source.Strike, Script: source.Script, SmallCaps: source.SmallCaps,
			BaselineShift: source.BaselineShift * source.sizeFactor(), HorizontalScale: source.HorizontalScale, WordSpace: source.WordSpace}
		if source.Block != nil {
			style.Tracking = source.Block.Tracking
		}
		content.WriteString(value)
		length := len(utf16.Encode([]rune(value)))
		runs = appendInlineRun(runs, style, offset, offset+length)
		if !strings.HasPrefix(value, "\n") {
			p.inline.glyphPositions = append(p.inline.glyphPositions,
				inlineGlyphPosition{start: offset, end: offset + length, line: row, glyph: glyph, original: value == glyph.text})
			if value == glyph.text && glyph.index >= 0 && glyph.index < len(source.Glyphs) {
				box := p.model.Boxes[p.pick.box]
				if box[2]>box[0] && box[3]>box[1] {
					pos := pdfPointToText(source.Glyphs[glyph.index].Origin,box,p.rotation)
					g:=&p.inline.glyphPositions[len(p.inline.glyphPositions)-1]
					g.origin,g.hasOrigin=textPoint{pos[0]*p.dim[0],pos[1]*p.dim[1]},true
					if math.Abs(math.Remainder(source.angle()-float64(p.rotation),360)) < .01 {
						setInlineCell(p.inline.glyphPositions,g.origin[0],g.origin[1],glyph.em,glyph.bounds[2])
					}
				}
			}
		}
		offset += length
	}
	previous := layoutGlyph{run: -1}
	for _, group := range frame.flow.paragraphs {
		for _, line := range group {
			if previous.run >= 0 {
				separator := "\n"
				if frame.stored != nil && frame.stored.reopensRows() {
					before := p.model.Objects[previous.run].Block
					next := p.model.Objects[line.glyphs[0].run].Block
					separator = savedFrameLineBreak(before, next, previous.text)
				}
				if separator != "" {
					appendText(separator, previous)
				}
				row++
			} else if frame.stored != nil {
				first := line.glyphs[0]
				leading := frame.stored.edgeParagraphBreaks(p.model.Objects[first.run].Block.Paragraph, false)
				if leading != "" {
					appendText(leading, first)
				}
			}
			write := func(value string, glyph layoutGlyph) {
				appendText(value, glyph)
				previous = glyph
			}
			if frame.stored == nil {
				writeGlyphLine(line, write)
				continue
			}
			ordered := line.glyphs
			if !frame.stored.reopensRows() {
				ordered = slices.Clone(ordered)
				slices.SortFunc(ordered, func(a, b layoutGlyph) int {
					if a.run != b.run {
						return a.run - b.run
					}
					return a.index - b.index
				})
			}
			for _, glyph := range ordered {
				write(glyph.text, glyph)
			}
		}
	}
	if previous.run >= 0 && frame.stored != nil {
		trailing := frame.stored.edgeParagraphBreaks(p.model.Objects[previous.run].Block.Paragraph, true)
		if trailing != "" {
			appendText(trailing, previous)
		}
	}
	return content.String(), runs
}

func appendInlineRun(runs []inlineTextRun, style inlineTextRun, start, end int) []inlineTextRun {
	if len(runs) > 0 {
		last := &runs[len(runs)-1]
		style.Start, style.End = last.Start, last.End
		if last.End == start && style == *last {
			last.End = end
			return runs
		}
	}
	style.Start, style.End = start, end
	return append(runs, style)
}

func inlineSelection(handle uintptr) (int, int) {
	var start, end int32
	sendMessage.Call(handle, 0x00b0, uintptr(unsafe.Pointer(&start)), uintptr(unsafe.Pointer(&end)))
	return int(start), int(end)
}

func selectInline(handle uintptr, start, end int) {
	sendMessage.Call(handle, 0x00b1, uintptr(start), uintptr(end))
}

func readInlineFormat(handle uintptr) inlineCharFormat {
	format := inlineCharFormat{size: uint32(unsafe.Sizeof(inlineCharFormat{}))}
	sendMessage.Call(handle, 0x043a, 1, uintptr(unsafe.Pointer(&format))) // EM_GETCHARFORMAT
	return format
}

// Callers that traverse formats restore the actual selection before showing the editor again.
func visitInlineFormats(handle uintptr, left, right int, mask uint32, selection *richTextInterface, visit func(int, int, inlineCharFormat)) {
	selectInline(handle, left, right)
	format := readInlineFormat(handle)
	if right-left > 1 && format.mask&mask == mask {
		format.mask &^= selection.mixedCharacterMask(mask)
	}
	if format.mask&mask != mask && right-left > 1 {
		mid := (left + right) / 2
		visitInlineFormats(handle, left, mid, mask, selection, visit)
		visitInlineFormats(handle, mid, right, mask, selection, visit)
		return
	}
	visit(left, right, format)
}

type richTextInterface struct{ methods *[55]uintptr }

func (ref *richTextInterface) release() {
	if ref != nil {
		syscall.SyscallN(ref.methods[2], uintptr(unsafe.Pointer(ref))) // IUnknown::Release
	}
}

func inlineTextDocument(handle uintptr) *richTextInterface {
	var ole, document *richTextInterface
	if ok, _, _ := sendMessage.Call(handle, 0x043c, 0, uintptr(unsafe.Pointer(&ole))); ok == 0 || ole == nil {
		return nil // EM_GETOLEINTERFACE
	}
	defer ole.release()
	iid := syscall.GUID{Data1: 0x8cc497c0, Data2: 0xa1df, Data3: 0x11ce, Data4: [8]byte{0x80, 0x98, 0, 0xaa, 0, 0x47, 0xbe, 0x5d}}
	syscall.SyscallN(ole.methods[0], uintptr(unsafe.Pointer(ole)),
		uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&document))) // QueryInterface
	return document
}

func (document *richTextInterface) selection() *richTextInterface {
	var selection *richTextInterface
	if document != nil {
		syscall.SyscallN(document.methods[8], uintptr(unsafe.Pointer(document)),
			uintptr(unsafe.Pointer(&selection))) // ITextDocument::GetSelection
	}
	return selection
}

// EM_GETCHARFORMAT misses some mixed values, including spacing and baseline.
const inlineTOMMetrics = inlineTracking | inlineBaseline | inlineSmallCaps

func (selection *richTextInterface) mixedCharacterMask(mask uint32) uint32 {
	mask &= inlineTOMMetrics
	if selection == nil || mask == 0 {
		return 0
	}
	var font *richTextInterface
	syscall.SyscallN(selection.methods[18], uintptr(unsafe.Pointer(selection)),
		uintptr(unsafe.Pointer(&font))) // ITextRange::GetFont
	if font == nil {
		return 0
	}
	defer font.release()
	const tomUndefined = -9999999
	var mixed uint32
	if mask&inlineTracking != 0 {
		var spacing float32
		result, _, _ := syscall.SyscallN(font.methods[50], uintptr(unsafe.Pointer(font)),
			uintptr(unsafe.Pointer(&spacing))) // ITextFont::GetSpacing
		if int32(result) >= 0 && spacing == tomUndefined {
			mixed |= inlineTracking
		}
	}
	if mask&inlineSmallCaps != 0 {
		var caps int32
		result, _, _ := syscall.SyscallN(font.methods[48], uintptr(unsafe.Pointer(font)),
			uintptr(unsafe.Pointer(&caps))) // ITextFont::GetSmallCaps
		if int32(result) >= 0 && caps == tomUndefined {
			mixed |= inlineSmallCaps
		}
	}
	if mask&inlineBaseline != 0 {
		var offset float32
		result, _, _ := syscall.SyscallN(font.methods[40], uintptr(unsafe.Pointer(font)),
			uintptr(unsafe.Pointer(&offset))) // ITextFont::GetPosition
		if int32(result) >= 0 && offset == tomUndefined {
			mixed |= inlineBaseline
		}
	}
	return mixed
}

// Group the individual format changes as one Undo operation in Windows RichEdit.
func beginInlineEditCollection(handle uintptr) func() {
	document := inlineTextDocument(handle)
	if document == nil {
		return nil
	}
	ptr := uintptr(unsafe.Pointer(document))
	result, _, _ := syscall.SyscallN(document.methods[20], ptr) // ITextDocument::BeginEditCollection
	if int32(result) < 0 {
		document.release()
		return nil
	}
	return func() {
		syscall.SyscallN(document.methods[21], ptr) // ITextDocument::EndEditCollection
		document.release()
	}
}

func (a *app) setInlineCharacters(start, end int, style inlineTextRun, mask uint32, selectRange bool) {
	h := a.textTool.inline.handle
	if selectRange {
		selectInline(h, start, end)
	}
	format := a.textTool.inline.characterFormat(style, mask)
	sendMessage.Call(h, 0x0444, 1, uintptr(unsafe.Pointer(&format))) // EM_SETCHARFORMAT, SCF_SELECTION
}

func (e *inlineTextEditor) characterFormat(style inlineTextRun, mask uint32) inlineCharFormat {
	format := inlineCharFormat{mask: mask, color: style.Color, height: int32(math.Round(style.Size * 20)), charset: 1,
		offset: int32(math.Round(style.BaselineShift * 20)), spacing: int16(math.Round(style.Tracking * 20)),
		effects: boolFlag(style.Bold) | boolFlag(style.Italic)<<1 | boolFlag(style.Underline)<<2 | boolFlag(style.Strike)<<3}
	if format.offset != 0 {
		format.effects |= inlineBaseline // Also enables the offset in Wine's RichEdit renderer.
	}
	if style.HorizontalScale != 0 && style.HorizontalScale != 100 {
		format.style = int16(-inlineScaleStyleBase - int(math.Round(style.HorizontalScale*20)))
	}
	if mask&inlineWordSpace != 0 {
		format.author, _ = e.wordSpaceTag(style.WordSpace)
	}
	switch style.Script {
	case scriptSuper:
		format.effects |= inlineSuper
	case scriptSub:
		format.effects |= inlineSub
	}
	if style.SmallCaps {
		format.effects |= inlineSmallCaps
	}
	format.size = uint32(unsafe.Sizeof(format))
	copy(format.face[:len(format.face)-1], syscall.StringToUTF16(style.Font))
	return format
}

func inlineScriptValue(format inlineCharFormat) textScript {
	switch format.effects & inlineScript {
	case inlineSuper:
		return scriptSuper
	case inlineSub:
		return scriptSub
	default:
		return scriptNormal
	}
}

func (a *app) formatEmptyTextFrame(style inlineTextRun, mask uint32) {
	format := a.textTool.inline.characterFormat(style, mask)
	handle := a.textTool.inline.handle
	// Set the default, the terminal paragraph mark, and the insertion format.
	for _, scope := range [...]uintptr{0, 4, 1} { // SCF_DEFAULT, SCF_ALL, SCF_SELECTION
		sendMessage.Call(handle, 0x0444, scope, uintptr(unsafe.Pointer(&format)))
	}
}

func (a *app) changeInlineCharacters(mask uint32) {
	e := &a.textTool.inline
	frame := a.inlineCurrent()
	if frame == nil || !frame.editable || a.busy {
		return
	}
	style := a.inlineStyle()
	var edited uintptr
	var baselineShift float64
	var horizontalScale float64
	var wordSpace float64
	switch mask {
	case inlineSize:
		edited = a.textTool.size
		if _, ok := readTextNumber(edited, 1, 600); !ok {
			return
		}
	case inlineTracking:
		edited = a.textTool.tracking
		if _, ok := readTextNumber(edited, -72, 72); !ok {
			return
		}
	case inlineBaseline:
		edited = a.textTool.baselineShift
		var ok bool
		baselineShift, ok = readTextNumber(edited, -baselineShiftLimit, baselineShiftLimit)
		if !ok {
			return
		}
	case inlineCharScale:
		edited = a.textTool.charScale
		var ok bool
		horizontalScale, ok = readTextNumber(edited, minCharScale, maxCharScale)
		if !ok {
			return
		}
		e.hasExtraTypography = e.hasExtraTypography || horizontalScale != 100
		e.typographySpans = nil
	case inlineWordSpace:
		edited = a.textTool.wordSpace
		var ok bool
		wordSpace, ok = readTextNumber(edited, minWordSpace, maxWordSpace)
		if !ok {
			a.reportUI(uiTextInvalidWordSpace)
			return
		}
		if _, ok := e.wordSpaceTag(wordSpace); !ok {
			a.reportUI(uiTextWordSpaceCapacity)
			return
		}
		e.hasExtraTypography = e.hasExtraTypography || wordSpace != 0
		e.typographySpans = nil
		e.wordSpacePending = false
	}
	e.beginMetricPreview()
	e.clickedRun, e.sourceInsert = nil, nil
	start, end := inlineSelection(e.handle)
	change := inlineTextRun{Font: style.font, Size: style.size, Tracking: style.tracking,
		Bold: style.bold, Italic: style.italic, Underline: style.underline,
		Strike: a.checked(a.textTool.strike), SmallCaps: a.checked(a.textTool.smallCaps),
		BaselineShift: baselineShift, HorizontalScale: horizontalScale, WordSpace: wordSpace}
	if a.checked(a.textTool.superscript) {
		change.Script = scriptSuper
	} else if a.checked(a.textTool.subscript) {
		change.Script = scriptSub
	}
	e.loading = true
	sendMessage.Call(e.handle, 0x000b, 0, 0) // WM_SETREDRAW
	sendMessage.Call(e.handle, 0x0458, 0, 0) // EM_STOPGROUPTYPING
	switch {
	case start != end:
		a.setInlineCharacters(0, 0, change, mask, false)
	case a.inlineValue() != "":
		a.setInlineCharacters(0, -1, change, mask, true)
		selectInline(e.handle, start, end)
	case frame.newBounds != nil:
		a.formatEmptyTextFrame(change, mask)
	default:
		a.setInlineCharacters(0, 0, change, mask, false)
	}
	sendMessage.Call(e.handle, 0x0458, 0, 0)
	sendMessage.Call(e.handle, 0x000b, 1, 0)
	e.loading = false
	e.metric.runs = patchInlineRuns(e.metric.runs, start, end, mask, change)
	if mask == inlineFace && e.metric.runs != nil {
		// The text itself hasn't changed. Until layout recomputes pristine,
		// syncInlineControls would restore the original PDF face and make
		// choosing it again look like a no-op.
		e.pristine = false
	}
	if mask == inlineCharScale {
		e.metric.scaled = true
		a.syncMetricScale()
	}
	a.syncInlineControls(edited)
	a.updateHistoryButtons()
}

func (a *app) inlineRuns(content string) []inlineTextRun {
	e := &a.textTool.inline
	if runs := e.metricRuns(content); runs != nil { return runs }
	if runs := e.sourceInsertionRuns(content); runs != nil { return runs }
	return a.nativeInlineRuns(content)
}

func (a *app) nativeInlineRuns(content string) []inlineTextRun {
	e := &a.textTool.inline
	length := len(utf16.Encode([]rune(content)))
	if length == 0 {
		return nil
	}
	start, end := inlineSelection(e.handle)
	e.loading = true
	sendMessage.Call(e.handle, 0x000b, 0, 0) // WM_SETREDRAW
	defer func() {
		selectInline(e.handle, start, end)
		sendMessage.Call(e.handle, 0x000b, 1, 0)
		e.loading = false
		invalidate(e.handle)
	}()
	document := inlineTextDocument(e.handle)
	defer document.release()
	selection := document.selection()
	defer selection.release()
	var runs []inlineTextRun
	spans := a.inlineTypographySpans(length)
	for _, span := range spans {
		visitInlineFormats(e.handle, span.start, span.end, inlineBaseMask, selection, func(left, right int, format inlineCharFormat) {
			style := inlineTextRun{Font: syscall.UTF16ToString(format.face[:]), Size: float64(format.height) / 20,
				Color: format.color & 0xffffff, Tracking: float64(format.spacing) / 20,
				Bold: format.effects&inlineBold != 0, Italic: format.effects&inlineItalic != 0,
				Underline: format.effects&inlineLine != 0, Strike: format.effects&inlineStrike != 0,
				Script: inlineScriptValue(format), SmallCaps: format.effects&inlineSmallCaps != 0,
				BaselineShift: float64(format.offset) / 20, HorizontalScale: span.metrics.scale, WordSpace: span.metrics.wordSpace}
			if span.metrics.scale == 100 {
				style.HorizontalScale = 0
			}
			if style.Font == "" {
				style.Font = e.initialStyle.font
			}
			if style.Size <= 0 {
				style.Size = e.initialStyle.size
			}
			runs = appendInlineRun(runs, style, left, right)
		})
	}
	return runs
}

func (a *app) zoomInlineEditor(scale float64) {
	e := &a.textTool.inline
	dc, _, _ := user32.NewProc("GetDC").Call(e.handle)
	if dc == 0 {
		return
	}
	dpi, _, _ := gdi32.NewProc("GetDeviceCaps").Call(dc, 90)
	user32.NewProc("ReleaseDC").Call(e.handle, dc)
	if dpi == 0 || e.textPixels == scale && e.dpi == int(dpi) {
		return
	}
	num, den := inlineZoomFraction(scale, int(dpi))
	if ok, _, _ := sendMessage.Call(e.handle, 0x04e1, num, den); ok != 0 { // EM_SETZOOM
		e.textPixels, e.dpi = scale, int(dpi)
	}
}

func (a *app) formatInlineParagraph(style inlineTextStyle) {
	e := &a.textTool.inline
	if e.previewStyle.alignment == style.alignment && e.previewStyle.leading == style.leading {
		return
	}
	e.previewStyle = style
	para := inlineParaFormat{mask: 0x108, alignment: [...]uint16{1, 3, 2, 4}[style.alignment],
		spacing: int32(math.Round(style.leading * 20)), rule: 5}
	para.size = uint32(unsafe.Sizeof(para))
	start, end := inlineSelection(e.handle)
	sendMessage.Call(e.handle, 0x000b, 0, 0)
	defer sendMessage.Call(e.handle, 0x000b, 1, 0)
	selectInline(e.handle, 0, -1)
	sendMessage.Call(e.handle, 0x0447, 0, uintptr(unsafe.Pointer(&para)))
	selectInline(e.handle, start, end)
}

// Do not apply a delayed size or baseline command to a different PDF frame.
func (a *app) receiveInlineLayout(control, serial uintptr) {
	e := &a.textTool.inline
	if e.layoutPosted && uintptr(e.serial) == serial && (e.layoutControl == 0 || e.layoutControl == control) {
		a.finishInlineLayout(control)
	}
}

func (a *app) finishInlineLayout(control uintptr) {
	p, e := &a.textTool, &a.textTool.inline
	e.layoutPosted, e.layoutControl = false, 0
	if e.loading || a.inlineCurrent() == nil || a.busy {
		return
	}
	switch control {
	case p.size:
		a.changeInlineCharacters(inlineSize)
	case p.tracking:
		a.changeInlineCharacters(inlineTracking)
	case p.baselineShift:
		a.changeInlineCharacters(inlineBaseline)
	case p.charScale:
		a.changeInlineCharacters(inlineCharScale)
	case e.handle:
		a.syncInlineControls(0)
		if a.inlineCurrent().newBounds != nil {
			a.updateTextActions()
		}
	case p.leading:
		if style := a.inlineStyle(); style.leading > 0 {
			e.loading = true
			a.formatInlineParagraph(style)
			e.loading = false
		}
	}
	a.layoutInlineEditor()
	a.updateHistoryButtons()
	a.view.invalidateCanvas()
}

// Apply ink through the same RichEdit selection and serialized run path as
// existing character formatting. Preserve all unrelated character attributes.
func (a *app) changeInlineInk(ink uint32) {
 e:=&a.textTool.inline
 frame:=a.inlineCurrent()
 if frame==nil || !frame.editable || a.busy {return}
 e.beginMetricPreview()
 e.clickedRun, e.sourceInsert = nil, nil
 start,end:=inlineSelection(e.handle)
 change:=inlineTextRun{Color:ink&0xffffff}
 e.loading=true
 sendMessage.Call(e.handle,0x000b,0,0)
 sendMessage.Call(e.handle,0x0458,0,0)
 switch {
 case start!=end: a.setInlineCharacters(0,0,change,inlineColor,false)
 case a.inlineValue()!="": a.setInlineCharacters(0,-1,change,inlineColor,true);selectInline(e.handle,start,end)
 case frame.newBounds!=nil: a.formatEmptyTextFrame(change,inlineColor)
 default: a.setInlineCharacters(0,0,change,inlineColor,false)
 }
 sendMessage.Call(e.handle,0x0458,0,0)
 sendMessage.Call(e.handle,0x000b,1,0)
 e.loading=false
 e.metric.runs = patchInlineRuns(e.metric.runs, start, end, inlineColor, change)
 a.syncInlineControls(0)
 a.updateHistoryButtons()
}
