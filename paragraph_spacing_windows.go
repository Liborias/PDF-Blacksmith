package main

import (
	"math"
	"slices"
	"unsafe"
)

const (
	paragraphBefore = iota
	paragraphAfter
	paragraphLeft
	paragraphRight
	paragraphFirst
	paragraphFieldCount
)

const (
	paragraphSpaceBefore  = 0x40 // PFM_SPACEBEFORE
	paragraphSpaceAfter   = 0x80 // PFM_SPACEAFTER
	paragraphStartIndent  = 0x01 // PFM_STARTINDENT
	paragraphRightIndent  = 0x02 // PFM_RIGHTINDENT
	paragraphOffsetIndent = 0x04 // PFM_OFFSET
	allParagraphFields    = paragraphSpaceBefore | paragraphSpaceAfter | paragraphStartIndent |
		paragraphRightIndent | paragraphOffsetIndent
	maxParagraphSpace = 120
	maxSideIndent     = 80
	maxFirstIndent    = 40
	pointsPerMM       = 72. / 25.4
)

type paragraphLayout struct {
	Before float64 `json:"before,omitempty"`
	After  float64 `json:"after,omitempty"`
	Left   float64 `json:"left,omitempty"`
	Right  float64 `json:"right,omitempty"`
	First  float64 `json:"first,omitempty"`
}

func paragraphStarts(content string) []int {
	starts := []int{0}
	offset := 0
	for _, char := range content {
		offset++
		if char > 0xffff {
			offset++
		}
		if char == '\n' {
			starts = append(starts, offset)
		}
	}
	return starts
}

func readInlineParagraph(handle uintptr) inlineParaFormat {
	format := inlineParaFormat{size: uint32(unsafe.Sizeof(inlineParaFormat{}))}
	sendMessage.Call(handle, 0x043d, 0, uintptr(unsafe.Pointer(&format))) // EM_GETPARAFORMAT
	return format
}

func paragraphLayoutOf(format inlineParaFormat) paragraphLayout {
	return paragraphLayout{
		Before: float64(format.before) / 20, After: float64(format.after) / 20,
		Left: float64(format.start+format.offset) / 20, Right: float64(format.right) / 20,
		First: -float64(format.offset) / 20,
	}
}

func setInlineParagraphLayout(handle uintptr, mask uint32, layout paragraphLayout) {
	first := int32(math.Round(layout.First * 20))
	format := inlineParaFormat{
		mask: mask, before: int32(math.Round(layout.Before * 20)), after: int32(math.Round(layout.After * 20)),
		start: int32(math.Round(layout.Left*20)) + first, right: int32(math.Round(layout.Right * 20)),
		offset: -first,
	}
	format.size = uint32(unsafe.Sizeof(format))
	sendMessage.Call(handle, 0x0447, 0, uintptr(unsafe.Pointer(&format))) // EM_SETPARAFORMAT
}

func (a *app) loadParagraphSpacing(content string, saved *storedTextBlock) {
	e := &a.textTool.inline
	selectInline(e.handle, 0, -1)
	setInlineParagraphLayout(e.handle, allParagraphFields, paragraphLayout{})
	if saved == nil || len(saved.ParagraphSpacing) == 0 {
		return
	}
	e.hasParagraphSpacing = true
	for i, start := range paragraphStarts(content) {
		if i >= len(saved.ParagraphSpacing) {
			break
		}
		layout := saved.ParagraphSpacing[i]
		if layout != (paragraphLayout{}) {
			selectInline(e.handle, start, start)
			setInlineParagraphLayout(e.handle, allParagraphFields, layout)
		}
	}
}

func (a *app) inlineParagraphSpacing(content string) []paragraphLayout {
	e := &a.textTool.inline
	if !e.hasParagraphSpacing {
		return nil
	}
	if e.paragraphSpacing != nil {
		return e.paragraphSpacing
	}
	starts := paragraphStarts(content)
	if len(starts) > 256 {
		return nil // The PDF layout already rejects more than 256 rows.
	}
	start, end := inlineSelection(e.handle)
	loading := e.loading
	e.loading = true
	sendMessage.Call(e.handle, 0x000b, 0, 0) // WM_SETREDRAW
	for _, index := range starts {
		selectInline(e.handle, index, index)
		e.paragraphSpacing = append(e.paragraphSpacing, paragraphLayoutOf(readInlineParagraph(e.handle)))
	}
	selectInline(e.handle, start, end)
	sendMessage.Call(e.handle, 0x000b, 1, 0)
	e.loading = loading
	return e.paragraphSpacing
}

func selectedParagraphs(starts []int, start, end int) (int, int) {
	index := func(offset int) int {
		i, exact := slices.BinarySearch(starts, offset)
		if !exact {
			i--
		}
		return max(0, i)
	}
	return index(start), index(max(start, end-1)) + 1
}

func paragraphFieldValue(layout paragraphLayout, field int) float64 {
	return [paragraphFieldCount]float64{layout.Before, layout.After, layout.Left, layout.Right, layout.First}[field]
}

func (a *app) syncParagraphSpacingControls() {
	p, e := &a.textTool, &a.textTool.inline
	current := paragraphLayoutOf(readInlineParagraph(e.handle))
	content := a.inlineValue()
	selected := a.inlineParagraphSpacing(content)
	if len(selected) > 0 {
		left, right := inlineSelection(e.handle)
		first, last := selectedParagraphs(paragraphStarts(content), left, right)
		selected = selected[first:last]
		current = selected[0]
	}
	for i, field := range p.paragraphFields {
		if e.paragraphPending[i] {
			continue
		}
		metric := paragraphFieldValue(current, i)
		value := metric
		if i >= paragraphLeft {
			value = math.Round(metric/pointsPerMM*100) / 100
		}
		caption := formatTextNumber(value)
		for _, other := range selected {
			if paragraphFieldValue(other, i) != metric {
				caption = mixedTextNumber
				break
			}
		}
		if getText(field) != caption {
			setText(field, caption)
		}
	}
}

func (a *app) applyParagraphMetric(field int, value float64, relative bool) bool {
	e := &a.textTool.inline
	content := a.inlineValue()
	starts := paragraphStarts(content)
	if len(starts) > 256 {
		a.reportUI(uiTextTooManyParagraphs)
		return false
	}
	layouts := a.inlineParagraphSpacing(content)
	if layouts == nil {
		layouts = make([]paragraphLayout, len(starts))
	}
	start, end := inlineSelection(e.handle)
	first, last := selectedParagraphs(starts, start, end)
	type paragraphChange struct {
		first, last int
		layout      paragraphLayout
	}
	var changes []paragraphChange
	mask := [paragraphFieldCount]uint32{paragraphSpaceBefore, paragraphSpaceAfter, paragraphStartIndent,
		paragraphRightIndent, paragraphStartIndent | paragraphOffsetIndent}[field]
	for i := first; i < last; i++ {
		var layout paragraphLayout
		switch field {
		case paragraphBefore:
			layout.Before = value
		case paragraphAfter:
			layout.After = value
		case paragraphLeft:
			layout.Left, layout.First = value, layouts[i].First
			if relative {
				layout.Left = min(max(0., layouts[i].Left+value), maxSideIndent*pointsPerMM)
			}
		case paragraphRight:
			layout.Right = value
			if relative {
				layout.Right = min(max(0., layouts[i].Right+value), maxSideIndent*pointsPerMM)
			}
		case paragraphFirst:
			layout.Left, layout.First = layouts[i].Left, value
			if relative {
				layout.First = min(max(-maxFirstIndent*pointsPerMM, layouts[i].First+value), maxFirstIndent*pointsPerMM)
			}
		}
		n := len(changes)
		if n > 0 && changes[n-1].layout == layout {
			changes[n-1].last = i
		} else {
			changes = append(changes, paragraphChange{i, i, layout})
		}
	}
	e.beginMetricPreview()
	e.paragraphPending[field] = false
	e.loading = true
	e.paragraphSpacing = nil
	e.hasParagraphSpacing = e.hasParagraphSpacing || value != 0
	sendMessage.Call(e.handle, 0x0458, 0, 0) // EM_STOPGROUPTYPING
	sendMessage.Call(e.handle, 0x000b, 0, 0) // WM_SETREDRAW
	var finish func()
	if len(changes) > 1 {
		finish = beginInlineEditCollection(e.handle)
	}
	for _, change := range changes {
		left, right := starts[change.first], starts[change.last]
		if change.first != change.last {
			right = -1
			if change.last+1 < len(starts) {
				right = starts[change.last+1] - 1
			}
		}
		selectInline(e.handle, left, right)
		setInlineParagraphLayout(e.handle, mask, change.layout)
	}
	if finish != nil {
		finish()
	}
	selectInline(e.handle, start, end)
	sendMessage.Call(e.handle, 0x000b, 1, 0)
	sendMessage.Call(e.handle, 0x0458, 0, 0)
	e.loading = false
	a.syncInlineControls(0)
	a.layoutInlineEditor()
	a.updateHistoryButtons()
	a.view.invalidateCanvas()
	return true
}

func (a *app) applyPendingParagraphSpacing(control uintptr) bool {
	p, e := &a.textTool, &a.textTool.inline
	for i, field := range p.paragraphFields {
		if !e.paragraphPending[i] || control != 0 && control != field {
			continue
		}
		if frame := a.inlineCurrent(); frame == nil || !frame.editable || e.loading || a.busy {
			return false
		}
		low, high, message := 0., float64(maxParagraphSpace), uiTextInvalidParagraphSpacing
		if i >= paragraphLeft {
			high, message = maxSideIndent, uiTextInvalidSideIndent
		}
		if i == paragraphFirst {
			low, high, message = -maxFirstIndent, maxFirstIndent, uiTextInvalidFirstIndent
		}
		value, ok := readTextNumber(field, low, high)
		if !ok {
			a.reportUI(message)
			return false
		}
		if i >= paragraphLeft {
			value = math.Round(value*pointsPerMM*20) / 20
		}
		if !a.applyParagraphMetric(i, value, false) {
			return false
		}
	}
	return true
}
