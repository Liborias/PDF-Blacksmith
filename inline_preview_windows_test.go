package main

import "testing"

func TestInlineRapidTypingAndLateFrames(t *testing.T) {
	h := newTestRichEdit(t)
	a := app{view: &documentView{generation: 7}}
	e := &a.textTool.inline
	e.handle, e.visible, e.clip = h, true, rect{right: 2, bottom: 1}
	var jobs []readerJob
	const text = "Příliš žluťoučký kůň"
	for _, ch := range text {
		sendMessage.Call(h, 0x0102, uintptr(ch), 1)
		e.discardPreview()
		var job readerJob
		job.generation, job.textFrame, job.result.Status = 7, e.live.revision, "ok"
		job.frame.image = &printBitmap{width: 2, height: 1, pixels: make([]byte, 8)}
		jobs = append(jobs, job)
	}
	last := jobs[len(jobs)-1]
	a.finishInlinePreview(last)
	for i := len(jobs) - 2; i >= 0; i-- {
		a.finishInlinePreview(jobs[i])
	}
	if e.live.image != last.frame.image || a.inlineValue() != text {
		t.Fatal("late response replaced current content")
	}
	if start, end := inlineSelection(h); start != len(jobs) || end != start {
		t.Fatalf("caret moved to %d..%d", start, end)
	}
	selectInline(h, 2, 7)
	e.discardPreview()
	a.finishInlinePreview(last)
	if start, end := inlineSelection(h); start != 2 || end != 7 || e.live.image != nil {
		t.Fatal("stale frame affected new selection")
	}
}
