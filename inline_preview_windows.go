package main

const inlinePreviewTimer = 0x5042

type inlinePDFPreview struct {
	inlinePreviewState
	image *printBitmap
}

func (e *inlineTextEditor) discardPreview() {
	e.live.reset()
	e.live.image = nil
	if e.handle != 0 {
		user32.NewProc("KillTimer").Call(e.handle, inlinePreviewTimer)
	}
}

func (e *inlineTextEditor) queuePreview() {
	if e.visible && !e.pristine && !e.loading {
		delay := uintptr(85)
		if e.holdingMetric() {
			delay = 1
		}
		user32.NewProc("SetTimer").Call(e.handle, inlinePreviewTimer, delay, 0)
	}
}

func (a *app) scheduleInlinePreview() bool {
	p, e, v := &a.textTool, &a.textTool.inline, a.view
	if !e.live.queued {
		return false
	}
	e.live.queued = false
	retainFrame := false
	defer func() {
		if !retainFrame && !e.layoutPosted && !e.loading {
			a.releaseMetricPreview()
		}
	}()
	frame := a.inlineCurrent()
	if frame == nil || !frame.editable || !e.visible || e.loading || e.layoutPosted || e.pristine ||
		a.busy || p.model == nil || p.pick.generation != v.generation || p.pick.source < 1 ||
		p.pick.source > len(v.rotations) ||
		!a.inlineDirty() {
		return false
	}
	// Hidden objects are indexed against the unedited stream. Never expose
	// them by rendering a replacement with obsolete object indices.
	for _, state := range v.workingPages[p.pick.source] {
		if state&workHidden != 0 {
			return false
		}
	}
	c, page := e.clip, e.pageArea
	region := screenRegion{Zoom: float64(page.right-page.left) / p.dim[0],
		X: int(c.left - page.left), Y: int(c.top - page.top), Width: int(c.right - c.left), Height: int(c.bottom - c.top)}
	if !inlinePreviewFits(region.Zoom, region.X, region.Y, region.Width, region.Height) {
		return false
	}
	req := v.request("text_preview")
	req.View.Page, req.View.Rotation, req.View.Region = p.pick.source, v.rotations[p.pick.source-1], &region
	layouts, ok := a.previewParagraphs(e.value())
	if !ok {
		retainFrame = true // keep the frame while a paragraph number is incomplete
		return false
	}
	req.TextEdit = a.inlineBlockRequest(frame, a.inlineStyle())
	req.TextEdit.Block.ParagraphSpacing = layouts
	if e.wordSpacePending {
		value, valid := readTextNumber(p.wordSpace, minWordSpace, maxWordSpace)
		if !valid {
			// A partial decimal is not a new layout. Keep the last frame.
			retainFrame = true
			return false
		}
		left, right := inlineSelection(e.handle)
		block := &req.TextEdit.Block
		block.Runs = patchInlineRuns(block.Runs, left, right, inlineWordSpace, inlineTextRun{WordSpace: value})
	}
	retainFrame = true
	v.launch(req, p.pick.source, 0, false, nil)
	return true
}

func (a *app) finishInlinePreview(job readerJob) {
	e := &a.textTool.inline
	b := job.frame.image
	if !e.visible || e.pristine || e.layoutPosted ||
		!e.live.accepts(job.textFrame, job.generation, a.view.generation) {
		return
	}
	valid := b != nil && job.result.Status == "ok" &&
		b.width == int(e.clip.right-e.clip.left) && b.height == int(e.clip.bottom-e.clip.top) &&
		len(b.pixels) == 4*b.width*b.height
	if !valid || !inlinePreviewHasDetail(b.pixels) && a.inlineValue() != "" {
		// Keep the verified raster for one retry. A persistent failure
		// must not freeze the old text or create a render loop.
		if e.holdingMetric() && !e.metric.retried && !e.loading {
			e.metric.retried = true
			e.discardPreview()
			e.queuePreview()
			return
		}
		a.releaseMetricPreview()
		return
	}
	e.live.image = b
	a.releaseMetricPreview()
	invalidate(e.handle)
}

// Keep the verified PDF frame when focus leaves the editor.
// While a range is selected keep its native highlight and drag behavior.
func (e *inlineTextEditor) paintPDFPreview(dc uintptr, x, y int32) bool {
	b := e.live.image
	if b == nil || e.layoutPosted {
		return false
	}
	start, end := inlineSelection(e.handle)
	if start != end && !e.metric.active {
		if focus, _, _ := user32.NewProc("GetFocus").Call(); focus == e.handle {
			return false
		}
	}
	return drawBitmap(dc, b, int(x), int(y), b.width, b.height) > 0
}
