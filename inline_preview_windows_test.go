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
		job.frame.image = &printBitmap{width: 2, height: 1, pixels: []byte{0, 0, 0, 0, 1, 0, 0, 0}}
		jobs = append(jobs, job)
	}
	last := jobs[len(jobs)-1]
	blank := last
	blank.frame.image = &printBitmap{width: 2, height: 1, pixels: []byte{255, 255, 255, 0, 255, 255, 255, 255}}
	a.finishInlinePreview(blank)
	if e.live.image != nil {
		t.Fatal("blank preview obscured native text")
	}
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

func TestInlineCompositeVisiblePixels(t *testing.T) {
	h := newTestRichEdit(t)
	var a app
	e := &a.textTool.inline
	e.handle, e.background = h, 0xffffff
	sendMessage.Call(h, 0x0443, 0, e.background)
	screen, _, _ := user32.NewProc("GetDC").Call(0)
	if screen == 0 {
		t.Fatal("no screen DC")
	}
	defer user32.NewProc("ReleaseDC").Call(0, screen)
	var page, output viewportSurface
	for _, s := range []*viewportSurface{&page, &output, &e.capture, &e.composite} {
		if !s.ensure(screen, 320, 80) {
			t.Fatal("allocation")
		}
		defer s.close()
	}
	paper := paletteColor{80, 80, 80}
	e.clip = rect{left: 10, top: 15, right: 330, bottom: 95}
	e.rect = e.clip
	fillColor(page.dc, rect{right: 320, bottom: 80}, paper)
	pixel := gdi32.NewProc("GetPixel")
	for _, value := range []string{"Ceník", "Ceník 2026", ""} {
		setText(h, value)
		if value != "" {
			a.setInlineCharacters(0, -1, inlineTextRun{Font: "Arial", Size: 22, Color: 0xfefefe}, inlineBaseMask, true)
		}
		selectInline(h, 0, 0)
		if !e.paintInlineComposite(output.dc, page.dc, e.clip) {
			t.Fatal("composite")
		}
		ink := false
		for y := 0; y < 70; y += 2 {
			for x := 0; x < 200; x += 2 {
				c, _, _ := pixel.Call(output.dc, uintptr(x), uintptr(y))
				if c != paper.win() {
					ink = true
				}
			}
		}
		if ink != (value != "") {
			t.Fatalf("ink=%v after %q", ink, value)
		}
		if c, _, _ := pixel.Call(output.dc, 300, 75); c != paper.win() {
			t.Fatalf("background replaced by %x", c)
		}
	}
}
