package main

import (
	"slices"
	"testing"
)

func TestInlineStepPDFAttributes(t *testing.T) {
	src := []inlineTextRun{{Start: 0, End: 4, Font: "PDF_A", Bold: true, Size: 9.12}, {Start: 4, End: 9, Font: "PDF_B", Italic: true, Size: 11.5}}
	original := slices.Clone(src)
	changed := patchInlineRuns(src, 2, 6, inlineWordSpace|inlineColor|inlineTracking, inlineTextRun{Color: 123, WordSpace: .5, Tracking: -.05, Font: "Calibri"})
	if len(changed) != 4 || changed[1].Start != 2 || changed[2].End != 6 || !slices.Equal(src, original) {
		t.Fatal(changed)
	}
	for i, r := range changed {
		expected := original[i/2]
		expected.Start, expected.End = r.Start, r.End
		if i == 1 || i == 2 {
			expected.Color, expected.WordSpace, expected.Tracking = 123, .5, -.05
		}
		if r != expected {
			t.Fatal(r, expected)
		}
	}
	all := patchInlineRuns(changed, 4, 4, inlineSize|inlineLine|inlineBaseline, inlineTextRun{Size: 13, Underline: true, BaselineShift: -2})
	for _, r := range all {
		if r.Size != 13 || !r.Underline || r.BaselineShift != -2 {
			t.Fatal(r)
		}
	}
	native := []inlineTextRun{{Start: 0, End: 9, Font: "Calibri", Size: 9}}
	old := patchInlineRuns(native, 2, 6, inlineWordSpace|inlineColor|inlineTracking, changed[1])
	if got := restoreInlineAttributes(changed, old, native); !slices.Equal(got, src) {
		t.Fatal(got)
	}
}

func TestInlineStepRanges(t *testing.T) {
	a := &app{}
	p := &a.textTool
	p.size, p.width, p.leading, p.tracking, p.baselineShift, p.charScale, p.wordSpace = 1, 2, 3, 4, 5, 6, 7
	for i := range p.paragraphFields {
		p.paragraphFields[i] = uintptr(8 + i)
	}
	for h := uintptr(1); h <= 12; h++ {
		s := a.inlineNumber(h)
		if s.step <= 0 || s.next(s.high, 1) != s.high || s.next(s.low, -1) != s.low || s.next(s.low, 1) <= s.low {
			t.Fatal(h, s)
		}
	}
	if a.inlineNumber(0).step != 0 || a.inlineNumber(13).step != 0 || a.inlineNumber(p.leading).next(1.15, 1) != 1.2 {
		t.Fatal("step dispatch")
	}
	r := inlineTextRun{Size: 10, HorizontalScale: 80, Tracking: .25}
	if indentAdvance(r, 600) != 5.05 || indentAdvance(r, 0) != 4.25 {
		t.Fatal("zoom independent indent")
	}
}

func TestInlineStepNewTextFrame(t *testing.T) {
	a := &app{}
	e := &a.textTool.inline
	e.handle = newTestRichEdit(t)
	setText(e.handle, "ABC")
	image := &printBitmap{width: 3, height: 1}
	e.visible, e.live.image = true, image
	e.beginMetricPreview()
	e.beginMetricPreview()
	if !e.holdingMetric() || e.metric.previous != image || !e.metric.active {
		t.Fatal("new text lost last verified frame")
	}
}

func TestInlineStepRetryHoldsVerifiedFrame(t *testing.T) {
	a := &app{view: &documentView{generation: 3}}
	e := &a.textTool.inline
	e.handle = newTestRichEdit(t)
	defer e.discardPreview()
	setText(e.handle, "Ceník")
	image := &printBitmap{width: 2, height: 1, pixels: []byte{0, 1, 2, 0, 3, 4, 5, 0}}
	e.visible, e.live.image, e.clip = true, image, rect{right: 2, bottom: 1}
	e.beginMetricPreview()
	var job readerJob
	job.generation, job.textFrame, job.result.Status = 3, e.live.revision, "ok"
	job.frame.image = &printBitmap{width: 2, height: 1, pixels: make([]byte, 8)}
	a.finishInlinePreview(job)
	if !e.holdingMetric() || e.metric.previous != image || !e.metric.retried || e.live.revision == job.textFrame {
		t.Fatal("blank raster released preview")
	}
	job.frame.image = image
	a.finishInlinePreview(job)
	if !e.holdingMetric() {
		t.Fatal("late image accepted")
	}
	job.textFrame = e.live.revision
	a.finishInlinePreview(job)
	if e.live.image != image || e.metric.hold {
		t.Fatal("retry failed")
	}
	e.beginMetricPreview()
	for i := 0; i < 2; i++ {
		job.textFrame = e.live.revision
		job.result.Status = "error"
		a.finishInlinePreview(job)
	}
	if e.metric.hold {
		t.Fatal("retry loop")
	}
}
