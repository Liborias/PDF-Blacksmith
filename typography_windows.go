package main

import (
	"math"
	"slices"
	"syscall"
	"unicode/utf16"
)

const (
	idTextSmaller = 521 + iota
	idTextLarger
	idTextSizes
	idTextWidths
	idTextLeadings
	idTextTracking
)

var typographicSizes = []float64{6, 7, 8, 9, 10, 11, 12, 14, 16, 18, 20, 22, 24, 28, 32, 36, 40, 48, 60, 72, 96, 120, 144, 200, 300, 450, 600}

const mixedTextNumber = "—"
const baselineShiftLimit = 20

const (
	minCharScale        = 50
	maxCharScale        = 200
	inlineScaleStyleBase = 19000
	minWordSpace        = -5
	maxWordSpace        = 40
	wordSpaceSteps      = (maxWordSpace-minWordSpace)*2 + 1
)

type inlineTypography struct {
	scale, wordSpace float64
}

type inlineTypographySpan struct {
	start, end int
	metrics    inlineTypography
}

func inlineScaleFromFormat(format inlineCharFormat) float64 {
	value := float64(-int(format.style)-inlineScaleStyleBase) / 20
	if format.mask&inlineCharScale != 0 && value >= minCharScale && value <= maxCharScale {
		return value
	}
	return 100
}

// RichEdit retains the spacing tag with each range through typing and Undo.
// The tag uses the revision-author byte without marking text as revised.
// Reserve tags for half-point steps and keep other precise values in a table.
func (e *inlineTextEditor) wordSpaceTag(value float64) (byte, bool) {
	if value == 0 {
		return 0, true
	}
	steps := (value - minWordSpace) * 2
	if math.Abs(steps-math.Round(steps)) < 1e-8 {
		return byte(math.Round(steps)) + 1, true
	}
	at := slices.Index(e.importedWordSpaces, value)
	if at < 0 {
		at = len(e.importedWordSpaces)
		if wordSpaceSteps + 1 + at > 255 {
			return 0, false
		}
		e.importedWordSpaces = append(e.importedWordSpaces, value)
	}
	return byte(wordSpaceSteps + 1 + at), true
}

func (e *inlineTextEditor) typographyFromFormat(format inlineCharFormat) inlineTypography {
	metrics := inlineTypography{scale: inlineScaleFromFormat(format)}
	if format.mask&inlineWordSpace != 0 && format.author != 0 {
		tag := int(format.author)
		if tag <= wordSpaceSteps {
			metrics.wordSpace = minWordSpace + float64(tag-1)/2
		} else if index := tag - wordSpaceSteps - 1; index < len(e.importedWordSpaces) {
			metrics.wordSpace = e.importedWordSpaces[index]
		}
	}
	return metrics
}

// EM_GETCHARFORMAT does not reliably report mixed private tags. Cache the
// exact spans until the next format or text edit.
func (a *app) inlineTypographySpans(length int) []inlineTypographySpan {
	e := &a.textTool.inline
	if !e.hasExtraTypography {
		return []inlineTypographySpan{{0, length, inlineTypography{scale: 100}}}
	}
	if e.typographySpans != nil {
		return e.typographySpans
	}
	start, end := inlineSelection(e.handle)
	defer selectInline(e.handle, start, end)
	for at := 0; at < length; at++ {
		selectInline(e.handle, at, at+1)
		value := e.typographyFromFormat(readInlineFormat(e.handle))
		n := len(e.typographySpans)
		if n > 0 && e.typographySpans[n-1].metrics == value {
			e.typographySpans[n-1].end = at + 1
		} else {
			e.typographySpans = append(e.typographySpans, inlineTypographySpan{at, at + 1, value})
		}
	}
	return e.typographySpans
}

func (a *app) typographyCommand(id int) bool {
	if id == idTextCharScalePresets {
		a.pickCharScalePreset()
		return true
	}
	if id < idTextSmaller || id > idTextTracking {
		return false
	}
	p := &a.textTool
	if frame := a.inlineCurrent(); frame == nil || !frame.editable || a.busy {
		return true
	}
	if id == idTextSmaller || id == idTextLarger {
		a.stepInlineSizes(id == idTextLarger)
		a.focusInlineEditor()
		return true
	}
	fields := [...]uintptr{p.size, p.width, p.leading, p.tracking}
	presets := [...][]float64{
		typographicSizes, {0, 40, 60, 90, 120, 160, 200, 250, 300, 400, 500},
		{.8, 1, 1.15, 1.2, 1.3, 1.5, 1.75, 2, 2.5, 3}, {-2, -1, -.5, -.25, 0, .25, .5, 1, 2, 4},
	}
	index := id - idTextSizes
	var entries []popupItem
	for _, value := range presets[index] {
		caption := formatTextNumber(value) + " pt"
		if id == idTextWidths && value == 0 {
			caption = "Automaticky"
		} else if id == idTextLeadings {
			caption = formatTextNumber(value) + "×"
		}
		entries = append(entries, popupItem{label: caption})
	}
	chosen := a.trackPopup(p.typography[id-idTextSmaller], 144, entries)
	if chosen >= 0 {
		value := formatTextNumber(presets[index][chosen])
		if id == idTextWidths && chosen == 0 {
			value = ""
		}
		setText(fields[index], value)
	}
	a.focusInlineEditor()
	return true
}

func (a *app) pickCharScalePreset() {
	p := &a.textTool
	if frame := a.inlineCurrent(); frame == nil || !frame.editable || a.busy {
		return
	}
	presets := [...]float64{50, 75, 90, 100, 110, 125, 150, 200}
	var entries []popupItem
	for _, scale := range presets {
		entries = append(entries, popupItem{label: formatTextNumber(scale) + " %"})
	}
	if index := a.trackPopup(p.charScalePresets, 144, entries); index >= 0 {
		setText(p.charScale, formatTextNumber(presets[index]))
	}
	a.focusInlineEditor()
}

func (a *app) syncInlineControls(edited uintptr) {
	p, e := &a.textTool, &a.textTool.inline
	if a.inlineCurrent() == nil || !e.visible || e.loading || e.layoutPosted || a.busy {
		return
	}
	e.loading = true
	defer func() { e.loading = false }()
	a.syncParagraphSpacingControls()
	start, end := inlineSelection(e.handle)
	// Without a character selection the Typography commands address the active frame.
	content := a.inlineValue()
	var insertion *inlineTextRun
	if start == end && (e.pristine || e.clickedRun != nil || e.sourceInsert != nil || e.metricRuns(content) != nil) {
		insertion, _ = e.insertionAt(content,start)
	}
	wholeFrame := insertion == nil && start == end && content != ""
	if wholeFrame {
		sendMessage.Call(e.handle, 0x000b, 0, 0) // WM_SETREDRAW
		selectInline(e.handle, 0, -1)
	}
	format := readInlineFormat(e.handle)
	if format.mask&inlineTOMMetrics != 0 && (wholeFrame || end-start > 1) {
		document := inlineTextDocument(e.handle)
		defer document.release()
		selection := document.selection()
		defer selection.release()
		format.mask &^= selection.mixedCharacterMask(format.mask)
	}
	if wholeFrame {
		selectInline(e.handle, start, end)
		sendMessage.Call(e.handle, 0x000b, 1, 0)
	}
	if insertion != nil {
		defer e.prepareInsertion(*insertion,start)
		format = e.characterFormat(*insertion, inlineBaseMask|inlineExtraMask)
	}
	// A temporary native fallback does not constitute a user font change.
	if start < end {
		runs := e.metricRuns(content)
		if runs == nil { runs = e.sourceInsertionRuns(content) }
		if e.pristine && content == e.original { runs = e.sourceRuns }
		for _, r := range runs {
			if r.Start <= start && end <= r.End && r.Font != "" {
				format.face = e.characterFormat(r, inlineFace).face
				format.mask |= inlineFace
				break
			}
		}
	}
	e.mixedFormat = inlineBaseMask &^ format.mask
	metrics := e.typographyFromFormat(format)
	if e.hasExtraTypography && content != "" {
		length := len(utf16.Encode([]rune(content)))
		left, right := start, end
		if wholeFrame {
			left, right = 0, length
		}
		sendMessage.Call(e.handle, 0x000b, 0, 0)
		spans := a.inlineTypographySpans(length)
		sendMessage.Call(e.handle, 0x000b, 1, 0)
		first := true
		for _, span := range spans {
			if span.start >= right || span.end <= left {
				continue
			}
			if first {
				metrics, first = span.metrics, false
				continue
			}
			if span.metrics.scale != metrics.scale {
				e.mixedFormat |= inlineCharScale
			}
			if span.metrics.wordSpace != metrics.wordSpace {
				e.mixedFormat |= inlineWordSpace
			}
		}
	}
	choice := a.choices[p.font]
	if e.mixedFormat&inlineFace != 0 {
		if choice.placeholder == "" {
			choice.placeholder = uiMixedTypography
			setText(p.font, a.choiceLabel(choice))
			invalidate(p.font)
		}
	} else {
		index := slices.Index(p.fontKeys, syscall.UTF16ToString(format.face[:]))
		if index < 0 {
			index = choice.index
		}
		chooseCombo(p.font, index)
	}
	for _, field := range [...]struct {
		control uintptr
		mask    uint32
		value   float64
	}{
		{p.size, inlineSize, float64(format.height) / 20},
		{p.tracking, inlineTracking, float64(format.spacing) / 20},
		{p.baselineShift, inlineBaseline, float64(format.offset) / 20},
		{p.charScale, inlineCharScale, metrics.scale},
		{p.wordSpace, inlineWordSpace, metrics.wordSpace},
	} {
		if field.control != edited && (field.control != p.wordSpace || !e.wordSpacePending) {
			value := formatTextNumber(field.value)
			if e.mixedFormat&field.mask != 0 {
				value = mixedTextNumber
			}
			if getText(field.control) != value {
				setText(field.control, value)
			}
		}
	}
	for flag, control := range map[uint32]uintptr{inlineBold: p.bold, inlineItalic: p.italic,
		inlineLine: p.underline, inlineStrike: p.strike, inlineSmallCaps: p.smallCaps} {
		a.setChecked(control, format.mask&flag != 0 && format.effects&flag != 0)
	}
	script := scriptNormal
	if format.mask&inlineScript == inlineScript {
		script = inlineScriptValue(format)
	}
	a.setInlineScriptChecks(script)
	a.setChecked(p.regular, format.mask&(inlineBold|inlineItalic) == inlineBold|inlineItalic &&
		format.effects&(inlineBold|inlineItalic) == 0)
}

func (a *app) setInlineScriptChecks(script textScript) {
	a.setChecked(a.textTool.superscript, script == scriptSuper)
	a.setChecked(a.textTool.subscript, script == scriptSub)
}

func (a *app) stepInlineSizes(larger bool) {
	e := &a.textTool.inline
	start, end := inlineSelection(e.handle)
	left, right := start, end
	if left == right {
		left, right = 0, len(utf16.Encode([]rune(a.inlineValue())))
		if right == 0 {
			left, right = start, end
		}
	}
	e.loading = true
	sendMessage.Call(e.handle, 0x000b, 0, 0) // WM_SETREDRAW
	var changes []inlineTextRun
	visitInlineFormats(e.handle, left, right, inlineSize, nil, func(from, to int, format inlineCharFormat) {
		size := float64(format.height) / 20
		index, exact := slices.BinarySearch(typographicSizes, size)
		switch {
		case !larger:
			index--
		case exact:
			index++
		}
		if size > 0 && index >= 0 && index < len(typographicSizes) {
			changes = appendInlineRun(changes, inlineTextRun{Size: typographicSizes[index]}, from, to)
		}
	})
	if len(changes) > 0 {
		e.beginMetricPreview()
		e.clickedRun, e.sourceInsert = nil, nil
		sendMessage.Call(e.handle, 0x0458, 0, 0) // EM_STOPGROUPTYPING
		var endCollection func()
		if len(changes) > 1 {
			endCollection = beginInlineEditCollection(e.handle)
		}
		for _, run := range changes {
			e.metric.runs = patchInlineRuns(e.metric.runs, run.Start, run.End, inlineSize, run)
			if left == right && a.inlineCurrent().newBounds != nil {
				a.formatEmptyTextFrame(run, inlineSize)
			} else {
				a.setInlineCharacters(run.Start, run.End, run, inlineSize, true)
			}
		}
		if endCollection != nil {
			endCollection()
		}
		sendMessage.Call(e.handle, 0x0458, 0, 0)
	}
	selectInline(e.handle, start, end)
	sendMessage.Call(e.handle, 0x000b, 1, 0)
	e.loading = false
	a.syncInlineControls(0)
	a.layoutInlineEditor()
	a.updateHistoryButtons()
	a.view.invalidateCanvas()
}
