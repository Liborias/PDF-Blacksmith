package main

import (
	"math"
	"slices"
	"unicode/utf16"
)

// Retain PDF runs independently of the face RichEdit substitutes for display.
// A pending layout can reuse only pixels from this frame and viewport.
type inlineMetricPreview struct {
	content    string
	runs       []inlineTextRun
	scaled     bool
	active, hold bool
	retried bool
	page, clip rect
	previous   *printBitmap
}

func (e *inlineTextEditor) beginMetricPreview() {
	if !e.visible || len(e.sourceRuns) == 0 && e.live.image == nil && !e.metric.hold {
		e.discardPreview()
		return
	}
	m := &e.metric
	e.primeMetricCaret()
	content := e.value()
	if m.runs == nil || content != m.content {
		runs := e.sourceInsertionRuns(content)
		if e.pristine && content == e.original {
			runs = e.sourceRuns
		}
		m.content, m.runs, m.scaled = content, runs, false
	}
	if e.live.image != nil || !m.hold {
		m.page, m.clip, m.previous = e.pageArea, e.clip, e.live.image
	}
	m.active, m.hold, m.retried = true, true, false
	e.discardPreview()
}

func (e *inlineTextEditor) metricRuns(content string) []inlineTextRun {
	if content == e.metric.content {
		return e.metric.runs
	}
	return nil
}

// Native scale tags participate in RichEdit undo. Read only those tags,
// never the display font, and split runs at the actual UTF-16 boundaries.
func (a *app) syncMetricScale() {
	e := &a.textTool.inline
	m := &e.metric
	if !m.scaled || len(m.runs) == 0 || m.content != e.value() {
		return
	}
	n := len(utf16.Encode([]rune(m.content)))
	if n == 0 || m.runs[len(m.runs)-1].End != n {
		return
	}
	loading := e.loading
	e.loading = true
	sendMessage.Call(e.handle, 0x000b, 0, 0)
	spans := a.inlineTypographySpans(n)
	sendMessage.Call(e.handle, 0x000b, 1, 0)
	e.loading = loading
	var out []inlineTextRun
	j := 0
	for _, r := range m.runs {
		for left := r.Start; left < r.End; {
			for j < len(spans) && spans[j].end <= left {
				j++
			}
			if j >= len(spans) || spans[j].start > left {
				return
			}
			right := min(r.End, spans[j].end)
			r.HorizontalScale = spans[j].metrics.scale
			if r.HorizontalScale == 100 {
				r.HorizontalScale = 0
			}
			out = appendInlineRun(out, r, left, right)
			left = right
		}
	}
	m.runs = out
}

func (e *inlineTextEditor) holdingMetric() bool {
	return e.metric.hold && e.metric.page == e.pageArea && e.live.image == nil
}

func (a *app) releaseMetricPreview() {
	e := &a.textTool.inline
	if e.metric.hold {
		e.metric.hold = false
		e.metric.previous = nil
		if a.view != nil && a.view.app != nil {
			a.view.invalidateCanvas()
		}
		invalidate(e.handle)
	}
}

// Pending decimals affect only the temporary PDF request. The final field
// value still produces a single native edit when focus leaves the field.
func (a *app) previewParagraphs(content string) ([]paragraphLayout, bool) {
	p, e := &a.textTool, &a.textTool.inline
	layouts := a.inlineParagraphSpacing(content)
	if !slices.Contains(e.paragraphPending[:], true) {
		return layouts, true
	}
	starts := paragraphStarts(content)
	if len(starts) > 256 {
		return nil, false
	}
	draft := make([]paragraphLayout, len(starts))
	copy(draft, layouts)
	left, right := inlineSelection(e.handle)
	first, last := selectedParagraphs(starts, left, right)
	for i, pending := range e.paragraphPending {
		if !pending {
			continue
		}
		low, high := 0., float64(maxParagraphSpace)
		if i >= paragraphLeft {
			high = maxSideIndent
		}
		if i == paragraphFirst {
			low, high = -maxFirstIndent, maxFirstIndent
		}
		value, ok := readTextNumber(p.paragraphFields[i], low, high)
		if !ok {
			return nil, false
		}
		if i >= paragraphLeft {
			value = math.Round(value*pointsPerMM*20) / 20
		}
		for j := first; j < last; j++ {
			r := &draft[j]
			switch i {
			case paragraphBefore:
				r.Before = value
			case paragraphAfter:
				r.After = value
			case paragraphLeft:
				r.Left = value
			case paragraphRight:
				r.Right = value
			case paragraphFirst:
				r.First = value
			}
		}
	}
	return draft, true
}

// Draw selection on top of the PDF instead of asking the native control
// to repaint all glyphs whenever focus returns to the editor.
func (a *app) metricSelection(dc uintptr) {
	e := &a.textTool.inline
	start, end := inlineSelection(e.handle)
	if start >= end {
		return
	}
	if focus, _, _ := user32.NewProc("GetFocus").Call(); focus != e.handle {
		return
	}
	for start < end {
		line, _, _ := sendMessage.Call(e.handle, 0x00c9, uintptr(start), 0)
		next, _, _ := sendMessage.Call(e.handle, 0x00bb, line+1, 0)
		stop := end
		if int32(next) > int32(start) {
			stop = min(end, int(next))
		}
		l, ok := inlineBaselineAt(e.handle, start)
		if !ok {
			return
		}
		r, ok := inlineBaselineAt(e.handle, stop)
		if !ok || r.y != l.y {
			r.x = e.clip.right - e.rect.left
		}
		em := int32(max(1, e.pixels))
		if r.x > l.x {
			paintTextSelectionTint(dc, rect{l.x, l.y - em*4/5, r.x, l.y + em/5}, []searchRect{{0, 0, 1, 1}}, textPoint{1, 1})
		}
		start = stop
	}
}

// Resolve the insertion style immediately, before toolbar focus or temporary
// selections used for measuring the paragraph can change RichEdit's face.
func (e *inlineTextEditor) primeMetricCaret() {
	start, end := inlineSelection(e.handle)
	if start != end || !e.visible || e.loading || len(e.sourceRuns) == 0 {
		return
	}
	content := e.value()
	if run, _ := e.insertionAt(content, start); run != nil {
		e.loading = true
		e.prepareInsertion(*run, start)
		e.loading = false
	}
}

// RichEdit does not measure our private horizontal scale tag. Account for
// the widest run in the transient surface, without scaling the PDF twice.
func (e *inlineTextEditor) metricStretch(content string) float64 {
	stretch := 1.
	for _, r := range e.metricRuns(content) {
		stretch = max(stretch, r.HorizontalScale/100)
	}
	return stretch
}

func (o *orientedInline) metricLayout(layouts []paragraphLayout, scale, width, leading float64, wrap bool) {
	if len(o.chars) == 0 {
		return
	}
	advances := make([]float64, len(o.chars))
	for i, c := range o.chars {
		if c != '\n' {
			advances[i] = o.stops[i+1][0] - o.stops[i][0]
		}
	}
	row, y := 0, 0.
	for start := 0; start <= len(o.chars); row++ {
		layout := paragraphLayout{}
		if row < len(layouts) {
			layout = layouts[row]
		}
		y += layout.Before * scale
		left := (layout.Left + layout.First) * scale
		right := (width - layout.Right) * scale
		for {
			end, gap, x := start, start, left
			for end < len(o.chars) && o.chars[end] != '\n' {
				if wrap && end > start && x+advances[end] > right && o.chars[end] != ' ' {
					if gap > start {
						end = gap
					}
					break
				}
				x += advances[end]
				end++
				if o.chars[end-1] == ' ' {
					gap = end
				}
			}
			x = left
			height := o.heights[start]
			for i := start; i < end; i++ {
				o.stops[i] = textPoint{x, y}
				x += advances[i]
				height = max(height, o.heights[i])
			}
			o.stops[end] = textPoint{x, y}
			if end == len(o.chars) {
				return
			}
			y += height * leading
			if o.chars[end] == '\n' {
				y += layout.After * scale
				start = end + 1
				break
			}
			start = end
			left = layout.Left * scale
		}
	}
}
