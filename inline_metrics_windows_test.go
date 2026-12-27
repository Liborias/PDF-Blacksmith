package main

import (
	"math"
	"slices"
	"testing"
)

func TestInlineMetricsKeepPDFRunsAndFrame(t *testing.T) {
	a := &app{view: &documentView{generation: 4}}
	e := &a.textTool.inline
	e.handle = newTestRichEdit(t)
	e.original = "ABC\nDEF"
	e.sourceRuns = []inlineTextRun{{Start: 0, End: 4, Size: 17, Font: "PDF_Priv_A", Bold: true, Tracking: .25, Color: 123}, {Start: 4, End: 7, Size: 11, Font: "PDF_Priv_B", Italic: true, Color: 246}}
	a.loadInlineFrameText(e.original, e.sourceRuns)
	a.setInlineCharacters(0, -1, inlineTextRun{Font: "Arial", Size: 9}, inlineBaseMask, true)
	selectInline(e.handle, 5, 5)
	e.visible, e.pristine = true, true
	e.clip = rect{right: 2, bottom: 1}
	e.beginMetricPreview()
	e.pristine = false
	if !slices.Equal(a.inlineRuns(e.value()), e.sourceRuns) || !e.holdingMetric() {
		t.Fatal("lost original face or frame")
	}
	if r, _ := e.insertionAt(e.value(), 5); r == nil || r.Font != "PDF_Priv_B" || !r.Italic {
		t.Fatal("typing after layout", r)
	}
	image := &printBitmap{width: 2, height: 1, pixels: []byte{44, 55, 66, 0, 66, 55, 44, 0}}
	var job readerJob
	job.generation, job.textFrame, job.result.Status = 4, e.live.revision, "ok"
	job.frame.image = image
	a.finishInlinePreview(job)
	if e.live.image != image || e.holdingMetric() {
		t.Fatal("first frame")
	}
	e.beginMetricPreview()
	e.beginMetricPreview()
	a.finishInlinePreview(job)
	if !e.holdingMetric() || e.metric.previous != image || e.live.image != nil {
		t.Fatal("late image released hold")
	}
	if l, r := inlineSelection(e.handle); l != 5 || r != 5 {
		t.Fatal("moved caret", l, r)
	}
	selectInline(e.handle, 4, 7)
	e.hasExtraTypography = true
	a.setInlineCharacters(4, 7, inlineTextRun{HorizontalScale: 125}, inlineCharScale, true)
	e.metric.scaled = true
	a.syncMetricScale()
	runs := a.inlineRuns(e.value())
	if len(runs) != 2 || runs[1].HorizontalScale != 125 || runs[0] != e.sourceRuns[0] || runs[1].Font != "PDF_Priv_B" || !runs[1].Italic {
		t.Fatal("scaled runs", runs)
	}
	if l, r := inlineSelection(e.handle); l != 4 || r != 7 {
		t.Fatal("moved range", l, r)
	}
}

func TestInlineMetricsPendingIndent(t *testing.T) {
	a := &app{}
	p := &a.textTool
	e := &p.inline
	e.handle = newTestRichEdit(t)
	p.paragraphFields[paragraphLeft] = newTestRichEdit(t)
	setText(e.handle, "ABC\r\nDEF")
	selectInline(e.handle, 5, 5)
	e.paragraphPending[paragraphLeft] = true
	e.hasParagraphSpacing = true
	e.paragraphSpacing = []paragraphLayout{{Before: 3}, {Right: 4}}
	for _, s := range []string{"2", "2,5", "5"} {
		setText(p.paragraphFields[paragraphLeft], s)
		rows, ok := a.previewParagraphs(e.value())
		if !ok || len(rows) != 2 || rows[0].Before != 3 || rows[0].Left != 0 || rows[1].Left <= 0 || rows[1].Right != 4 || e.paragraphSpacing[1].Left != 0 {
			t.Fatal(s, rows)
		}
	}
	setText(p.paragraphFields[paragraphLeft], "-")
	if _, ok := a.previewParagraphs(e.value()); ok {
		t.Fatal("partial value")
	}
}

func TestInlineMetricTransitionPixels(t *testing.T) {
	a := &app{view: &documentView{viewport: rect{right: 100, bottom: 40}}}
	e := &a.textTool.inline
	e.handle = newTestRichEdit(t)
	e.visible = true
	e.clip = a.view.viewport
	e.rect = e.clip
	e.metric.hold = true
	dc, _, _ := user32.NewProc("GetDC").Call(e.handle)
	defer user32.NewProc("ReleaseDC").Call(e.handle, dc)
	var out viewportSurface
	defer out.close()
	defer a.view.canvas.close()
	if !a.view.canvas.ensure(dc, 100, 40) || !out.ensure(dc, 100, 40) {
		t.Fatal("surface")
	}
	ink := paletteColor{38, 62, 90}
	fillColor(a.view.canvas.dc, e.clip, ink)
	pixel := gdi32.NewProc("GetPixel")
	for _, rotated := range []bool{false, true} {
		if rotated {
			e.oriented = &orientedInline{}
		}
		e.metric.previous = nil
		a.paintInlineWindow(out.dc)
		if c, _, _ := pixel.Call(out.dc, 1, 1); c != ink.win() {
			t.Fatal("source replaced", c)
		}
		e.metric.previous = &printBitmap{width: 2, height: 1, pixels: []byte{0, 0, 255, 0, 0, 255, 0, 0}}
		e.metric.clip = rect{left: 1, top: 1, right: 3, bottom: 2}
		a.paintInlineWindow(out.dc)
		if c, _, _ := pixel.Call(out.dc, 1, 1); c != 255 {
			t.Fatal("previous raster lost", c)
		}
	}
}

func TestInlineMetricOrientedStops(t *testing.T) {
	o := orientedInline{chars: []uint16{'A', 'B', '\n', 'C'}, stops: []textPoint{{0, 0}, {9, 0}, {18, 0}, {0, 10}, {9, 10}}, heights: []float64{10, 10, 10, 10, 10}}
	o.metricLayout([]paragraphLayout{{Left: 3, Before: 2}, {First: 1}}, 1, 15, 1.3, true)
	if math.Abs(o.stops[3][1]-28) > .01 || o.stops[3][0] != 1 || o.stops[1][0] != 3 {
		t.Fatal(o.stops)
	}
}
