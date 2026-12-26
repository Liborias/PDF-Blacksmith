package main

type canvasContentMove struct {
	waiting     bool
	buffer      viewportSurface
	snap        moveSnap
	targets     *moveTargets
	pick        textSelection
	serial      uint64
	start, end  point
	text        []glyphSelection
	tokens      []int
	bounds      []searchRect // Page-normalized coordinates at the start of the gesture.
	box         searchRect
	rotation    int
	unit        float64
	resize      selectionResize
	skew        bool
	rotate      *searchRect
	startBounds searchRect
	requested   bool
	requestAt   point
	failed      bool
	dropped     bool
	settling    bool
	preview     *printBitmap
	coverage    searchRect
}

func (v *documentView) beginCanvasContentMove(pick textSelection, start point) bool {
	a := v.app
	if v.secondary || a.full || a.busy || pick.source == 0 || pick.change != replaceSelection || keyDown(0x20) {
		return false
	}
	// Area tools still start a new selection normally. Alt drags existing content.
	resize, skew := v.selectionResizeAt(start)
	rotate := v.selectionRotationAt(start)
	if _, area := v.canvasRegionMode(); !resize.active() && rotate == nil &&
		((area || a.canvasTextCursor) && !keyDown(0x12) || a.mode == idTextTab && a.textTool.mode == textFrame) {
		return false
	}
	move := canvasContentMove{pick: pick, start: start, end: start, resize: resize, rotate: rotate, skew: rotate == nil && skew}
	v.resolveCanvasContentMove(&move)
	r := searchRect{pick.point[0], pick.point[1], pick.point[0], pick.point[1]}
	hit := (resize.active() || rotate != nil) && (len(move.text) != 0 || len(move.tokens) != 0)
	for _, bounds := range move.bounds {
		hit = hit || boundsContain(bounds, r)
	}
	if !hit {
		return false
	}
	v.moveSerial++
	move.serial = v.moveSerial
	v.dragging = false
	v.contentMove = move
	setFocus.Call(a.window)
	// A probe may hand off an already captured press to this gesture.
	// Calling SetCapture again can send WM_CAPTURECHANGED even to us.
	if capture, _, _ := user32.NewProc("GetCapture").Call(); capture != a.window {
		user32.NewProc("SetCapture").Call(a.window)
	}
	return true
}

func (v *documentView) resolveCanvasContentMove(move *canvasContentMove) {
	a, pick := v.app, move.pick
	var model *textPage
	var glyphs []layoutGlyph
	var lines []searchRect
	var dim textPoint
	var items []pdfObject
	if m := &v.mixed; pick.sameCanvasPage(m.pick) {
		model, glyphs, lines, dim = m.text, m.glyphs, m.textBounds, m.dim
		items = m.items
		move.box, move.rotation = m.objects.Boxes[pick.box], m.objects.Rotation+v.rotations[pick.source-1]
		move.unit = m.objects.Unit
	} else if p := &a.textTool; (a.mode == idTextTab || a.mode == idObjectsTab) &&
		pick.sameCanvasPage(p.pick) && p.flow.text != "" && !a.inlineDirty() {
		model, glyphs, dim = p.model, a.canvasTextGlyphs(), p.dim
		lines = layoutText(glyphs).highlightBounds()
	} else if e := &a.objects; a.mode == idObjectsTab && e.page != nil && pick.sameCanvasPage(e.pick) {
		items, move.box, move.rotation = e.items, e.page.Boxes[pick.box], e.rotation(v)
		move.unit = e.page.Unit
	}
	for _, item := range items {
		if bounds, visible := searchDisplayRect(item.Bounds, move.box, move.rotation%360); visible {
			move.bounds = append(move.bounds, bounds)
		}
		move.tokens = append(move.tokens, item.Token)
	}
	if model != nil && len(glyphs) > 0 && dim[0] > 0 && dim[1] > 0 {
		for _, line := range lines {
			move.bounds = append(move.bounds, searchRect{line[0] / dim[0], line[1] / dim[1], line[2] / dim[0], line[3] / dim[1]})
		}
		move.text = glyphSelectionFor(model, glyphs)
		move.box, move.rotation = model.Boxes[pick.box], model.Rotation+v.rotations[pick.source-1]
		move.unit = model.Unit
	}
	move.rotation %= 360
	if move.rotate != nil || move.skew {
		for _, item := range items {
			move.includeTransformBounds(item.Bounds)
		}
		for _, g := range glyphs {
			move.includeTransformBounds(model.Objects[g.run].Glyphs[g.index].Bounds)
		}
	}
}

func (m *canvasContentMove) activePixels(scale int) bool {
	return m.pick.source != 0 && max(absTextDrag(m.end.x-m.start.x), absTextDrag(m.end.y-m.start.y)) > int32(scale)
}

func (m *canvasContentMove) paintBounds() searchRect {
	var result searchRect
	for _, bounds := range m.bounds {
		result = unionPageRects(result, bounds)
	}
	w, h := m.box[2]-m.box[0], m.box[3]-m.box[1]
	if m.rotation%180 != 0 {
		w, h = h, w
	}
	// Include stroke edges, underlines and the selection adornments.
	x, y := 6/max(1, w), 6/max(1, h)
	return searchRect{max(0, result[0]-x), max(0, result[1]-y), min(1, result[2]+x), min(1, result[3]+y)}
}

func (m *canvasContentMove) destination(target textPoint) (textPoint, searchRect) {
	start := textPointToPDF(m.pick.point, m.box, m.rotation)
	end := textPointToPDF(target, m.box, m.rotation)
	shift := textPoint{target[0] - m.pick.point[0], target[1] - m.pick.point[1]}
	base := m.paintBounds()
	return textPoint{end[0] - start[0], end[1] - start[1]}, unionPageRects(base, moveCropBounds(base, shift))
}

func (m *canvasContentMove) editAt(target textPoint) (objectEditRequest, searchRect) {
	if m.rotate != nil {
		pivot, angle := m.rotationAt(target)
		base := m.paintBounds()
		_, edges := rotatedSelection(unionPageRects(base, m.startBounds), pivot, m.box, m.rotation, angle)
		return objectEditRequest{Operation: "rotate_selection", Tokens: m.tokens, SelectionAngle: angle, Anchor: &pivot},
			unionPageRects(base, edges)
	}
	if m.skew {
		shear := m.shearAt(target)
		pivot, coefficients := shear.pdf(m.box, m.rotation)
		base := unionPageRects(m.paintBounds(), m.startBounds)
		_, edges := shear.outline(base)
		return objectEditRequest{Operation: "skew_selection", Tokens: m.tokens, SelectionShear: &coefficients, Anchor: &pivot},
			unionPageRects(base, edges)
	}
	if m.resize.active() {
		pivot := textPointToPDF(m.resize.pivot(), m.box, m.rotation)
		factors := m.resize.factors(m.pick.point, target, m.box, m.rotation)
		edit := objectEditRequest{Operation: "scale_selection", Tokens: m.tokens, Anchor: &pivot}
		if factors[0] == factors[1] {
			edit.SelectionScale = factors[0]
		} else {
			axes := factors
			if m.rotation%180 != 0 {
				axes[0], axes[1] = axes[1], axes[0]
			}
			edit.SelectionScales = &axes
		}
		base := m.paintBounds()
		return edit, unionPageRects(base, m.resize.boundsAt(base, factors))
	}
	delta, area := m.destination(target)
	operation := "move_selection"
	if len(m.text) == 0 {
		operation = "move"
	}
	return objectEditRequest{Operation: operation, Tokens: m.tokens, Delta: delta}, area
}

func (m *canvasContentMove) rotationAt(target textPoint) (textPoint, float64) {
	pivot := textPointToPDF(selectionCenter(*m.rotate), m.box, m.rotation)
	start := textPointToPDF(m.pick.point, m.box, m.rotation)
	end := textPointToPDF(target, m.box, m.rotation)
	return pivot, selectionRotationAngle(pivot, start, end)
}

func (m *canvasContentMove) shearAt(target textPoint) selectionShear {
	art := unionPageRects(m.resize.frame, m.startBounds)
	return m.resize.shear(m.pick.point, target, art, m.box, m.rotation)
}

func (m *canvasContentMove) transformOutline(target textPoint) ([]textPoint, searchRect) {
	if m.skew {
		return m.shearAt(target).outline(m.resize.frame)
	}
	pivot, angle := m.rotationAt(target)
	return rotatedSelection(*m.rotate, pivot, m.box, m.rotation, angle)
}

func (m *canvasContentMove) includeTransformBounds(bounds searchRect) {
	first := pdfPointToText(textPoint{bounds[0], bounds[1]}, m.box, m.rotation)
	last := pdfPointToText(textPoint{bounds[2], bounds[3]}, m.box, m.rotation)
	m.startBounds = unionPageRects(m.startBounds, rectangleBetween(first, last))
}
func (v *documentView) canvasMoveTarget(pos point) textSelection {
	m := &v.contentMove
	if (m.rotate != nil || m.resize.active()) && m.pick.generation == v.generation && m.pick.box == v.box() {
		if page, source := v.textSheetAt(0, 0, m.pick.source); source != 0 {
			target := m.pick
			target.point = normalizedTextPoint(page, pos.x, pos.y)
			return target
		}
	}
	target := v.textAt(pos.x, pos.y)
	if pos == m.end && m.snap.active() && target.sameCanvasPage(m.pick) {
		target.point[0] += m.snap.correction[0]
		target.point[1] += m.snap.correction[1]
	}
	return target
}

func (v *documentView) canvasContentMovePointer(message uint32, x, y int32) bool {
	m := &v.contentMove
	if m.pick.source == 0 || m.dropped {
		return false
	}
	switch message {
	case 0x001f, 0x0215: // Cancel mode or capture changed.
		v.cancelCanvasContentMove()
		return false
	case 0x0200, 0x0202: // Move or release.
		previous := m.end
		a := v.app
		wasDragged := m.activePixels(a.scale(4))
		m.end = point{x, y}
		dragged := m.activePixels(a.scale(4))
		// Keep a stationary release identical to its preview even if a probe just finished.
		if dragged != wasDragged {
			v.invalidateOverlay(v.viewport)
		}
		if m.end != previous && m.preview != nil {
			if page, source := v.textSheetAt(0, 0, m.pick.source); source != 0 {
				v.invalidateDragArea(dragScreenBounds(page, m.coverage, 0, 0))
			}
			m.preview = nil
			m.requested = false
		}
		if message != 0x0202 || m.end != previous {
			v.updateMoveSnap(dragged, previous)
		}
		if m.rotate != nil || m.resize.active() || m.preview == nil || dragged != wasDragged {
			v.redrawContentDrag(previous)
		}
		if message == 0x0200 {
			if dragged && previous != m.end {
				// During continuous translation draw the corrected outline at
				// pointer speed. Render the PDF only after a short pause.
				if m.rotate == nil && !m.skew && !m.resize.active() && a.window != 0 {
					timer, _, _ := user32.NewProc("SetTimer").Call(a.window, dragPreviewTimer, 65, 0)
					m.waiting = timer != 0
				}
				if !m.waiting {
					v.schedule()
				}
			}
			if a.textTool.inline.visible && dragged {
				a.layoutInlineEditor()
			} else if !dragged {
				a.layoutInlineEditor()
			}
			return true
		}
		target := v.canvasMoveTarget(m.end)
		if !target.sameCanvasPage(m.pick) || a.busy {
			v.cancelCanvasContentMove()
			return true
		}
		if !dragged {
			handling := m.resize.active() || m.rotate != nil
			v.cancelCanvasContentMove()
			if !handling && !a.editFrameAt(target) && v.mixed.pick.source == 0 {
				v.selectionClick(x, y, false)
			}
			return true
		}
		v.invalidateSnap(m.snap)
		v.stopDragTimer()
		m.dropped = true
		v.invalidateOverlay(v.viewport)
		user32.NewProc("ReleaseCapture").Call()
		return v.commitCanvasContentMove(target)
	}
	return message == 0x0201 || message == 0x0203 || message == 0x0207
}

func (v *documentView) commitCanvasContentMove(target textSelection) bool {
	a, m := v.app, &v.contentMove
	source := m.pick.source
	edit, area := m.editAt(target.point)
	if m.snap.active() && edit.Delta == (textPoint{}) {
		v.cancelCanvasContentMove()
		return true
	}
	status := uiMovingSelection
	if m.rotate != nil {
		status = uiRotatingSelection
		if edit.SelectionAngle == 0 {
			v.cancelCanvasContentMove()
			return true
		}
	} else if m.skew {
		status = uiSkewingSelection
		if *edit.SelectionShear == (textPoint{}) {
			v.cancelCanvasContentMove()
			return true
		}
	} else if m.resize.active() {
		status = uiScalingSelection
		if edit.SelectionScales == nil && edit.SelectionScale == 1 {
			v.cancelCanvasContentMove()
			return true
		}
	} else if len(m.text) == 0 {
		var accepted bool
		edit.Grouping, accepted = a.chooseObjectGrouping()
		if !accepted || m.pick.source != source {
			v.cancelCanvasContentMove()
			return true
		}
	}
	damage := &pageDamage{source, m.pick.box, area}
	req := v.request("object_edit")
	req.View.Page, req.View.Rotation = source, v.rotations[source-1]
	req.ObjectEdit = &edit
	req.TextSelection = m.text
	a.runDamagedDraft(req, a.uiText(status), 0, damage)
	if !a.busy {
		v.cancelCanvasContentMove()
	}
	return true
}

func (v *documentView) cancelCanvasContentMove() bool {
	if v == nil || v.contentMove.pick.source == 0 {
		return false
	}
	m := &v.contentMove
	v.invalidateSnap(m.snap)
	v.redrawContentDrag(m.end)
	v.stopDragTimer()
	m.buffer.close()
	v.contentMove = canvasContentMove{}
	v.invalidateOverlay(v.viewport)
	v.dragging = false
	if capture, _, _ := user32.NewProc("GetCapture").Call(); capture == v.app.window {
		user32.NewProc("ReleaseCapture").Call()
	}
	v.app.layoutInlineEditor()
	return true
}

func (v *documentView) scheduleContentDragPreview() bool {
	m := &v.contentMove
	if m.waiting || m.dropped || m.failed || (m.requested && m.requestAt == m.end) ||
		!m.activePixels(v.app.scale(4)) || v.app.busy {
		return false
	}
	target := v.canvasMoveTarget(m.end)
	if !target.sameCanvasPage(m.pick) {
		return false
	}
	page, _ := v.textSheetAt(0, 0, m.pick.source)
	visible := intersectInlineRect(v.viewport, page)
	upper := normalizedTextPoint(page, visible.left, visible.top)
	lower := normalizedTextPoint(page, visible.right, visible.bottom)
	edit, area := m.editAt(target.point)
	area = searchRect{max(area[0], upper[0]), max(area[1], upper[1]), min(area[2], lower[0]), min(area[3], lower[1])}
	if area[0] >= area[2] || area[1] >= area[3] {
		return false
	}
	// The reader has one foreground request in flight. Its completion asks
	// again at the latest cursor position, skipping intermediate events.
	m.requested, m.requestAt = true, m.end
	req := v.request("object_drag_preview")
	req.View.Page, req.View.Rotation = m.pick.source, v.rotations[m.pick.source-1]
	req.View.DragBounds, req.View.DragZoom = &area, min(v.zoom, 64)
	req.ObjectEdit = &edit
	req.TextSelection = m.text
	v.launch(req, m.pick.source, 0, false, nil)
	return true
}

func (v *documentView) finishContentDragPreview(job readerJob) {
	m, result := &v.contentMove, job.result.View
	if job.generation != v.generation || job.dragSerial != m.serial || m.pick.source == 0 || !m.requested || m.requestAt != m.end || !m.activePixels(v.app.scale(4)) {
		return
	}
	v.redrawContentDrag(m.end)
	if result == nil || job.frame.image == nil || result.DragBounds == (searchRect{}) {
		m.preview, m.failed = nil, true
		v.redrawContentDrag(m.end)
		return
	}
	m.preview, m.coverage = job.frame.image, result.DragBounds
	if page, source := v.textSheetAt(0, 0, m.pick.source); source != 0 {
		v.invalidateDragArea(dragScreenBounds(page, m.coverage, 0, 0))
	}
}

// Keep the completed gesture on screen until the driver's first correct
// visible pixels replace it. A failed or cancelled edit clears it immediately.
func (v *documentView) settleContentPreview(page int) {
	m := &v.contentMove
	if !m.settling || page != m.pick.source {
		return
	}
	highZoom := false
	for _, tile := range v.visibleDetails {
		if tile.page != page {
			continue
		}
		highZoom = true
		if v.detailFrames[tile].image == nil && !v.failedDetails[tile] {
			return
		}
		if _, pending := v.rasterDamage[tile]; pending {
			return
		}
	}
	if !highZoom && v.reading.frames[page].image == nil && !v.reading.failed[page] {
		return
	}
	if !highZoom {
		if _, pending := v.rasterDamage[screenTile{page: page}]; pending {
			return
		}
	}
	v.cancelCanvasContentMove()
}

func dragScreenBounds(page rect, coverage searchRect, dx, dy int32) rect {
	first := screenTextPoint(page, textPoint{coverage[0], coverage[1]})
	last := screenTextPoint(page, textPoint{coverage[2], coverage[3]})
	return rect{first.x + dx, first.y + dy, last.x + dx, last.y + dy}
}

func (v *documentView) redrawContentDrag(previous point) {
	m := &v.contentMove
	if page, source := v.textSheetAt(0, 0, m.pick.source); source != 0 {
		if _, frame, ok := v.selectionTransformFrame(); ok {
			handle, stem := v.selectionRotateHandle(page, frame)
			r := int32(v.app.scale(6))
			v.invalidateDragArea(rect{handle.x - r, min(handle.y, stem.y) - r, handle.x + r + 1, max(handle.y, stem.y) + r + 1})
		}
		if m.preview != nil {
			v.invalidateDragArea(dragScreenBounds(page, m.coverage, 0, 0))
		}
		if m.rotate != nil || m.skew {
			for _, cursor := range []point{previous, m.end} {
				at := normalizedTextPoint(page, cursor.x, cursor.y)
				_, edges := m.transformOutline(at)
				v.invalidateDragArea(dragScreenBounds(page, edges, 0, 0))
			}
			return
		}
		if m.resize.active() {
			for _, cursor := range []point{previous, m.end} {
				at := normalizedTextPoint(page, cursor.x, cursor.y)
				scale := m.resize.factors(m.pick.point, at, m.box, m.rotation)
				v.invalidateDragArea(dragScreenBounds(page, m.resize.boundsAt(m.resize.frame, scale), 0, 0))
			}
			return
		}
		if m.preview != nil {
			return
		}
		bounds := m.paintBounds()
		if m.snap.active() {
			v.invalidateDragArea(dragScreenBounds(page, bounds, m.end.x-m.start.x+m.snap.pixels.x, m.end.y-m.start.y+m.snap.pixels.y))
		}
		for _, cursor := range []point{m.start, previous, m.end} {
			v.invalidateDragArea(dragScreenBounds(page, bounds, cursor.x-m.start.x, cursor.y-m.start.y))
		}
	}
}

func (v *documentView) invalidateDragArea(area rect) {
	padding := int32(max(3, v.app.scale(4)))
	area = intersectInlineRect(rect{area.left - padding, area.top - padding, area.right + padding, area.bottom + padding}, v.viewport)
	if area.right > area.left && area.bottom > area.top {
		v.invalidateOverlay(area)
	}
}

func (v *documentView) paintCanvasContentMove(dc uintptr) {
	m := &v.contentMove
	if !m.activePixels(v.app.scale(4)) {
		v.paintSelectionTransformFrame(dc)
		return
	}
	page, source := v.textSheetAt(0, 0, m.pick.source)
	if source == 0 {
		return
	}
	clip := intersectInlineRect(v.viewport, page)
	saved, _, _ := gdi32.NewProc("SaveDC").Call(dc)
	defer gdi32.NewProc("RestoreDC").Call(dc, saved)
	gdi32.NewProc("IntersectClipRect").Call(dc, uintptr(clip.left), uintptr(clip.top), uintptr(clip.right), uintptr(clip.bottom))
	dx, dy := m.end.x-m.start.x+m.snap.pixels.x, m.end.y-m.start.y+m.snap.pixels.y
	if m.preview != nil {
		area := dragScreenBounds(page, m.coverage, 0, 0)
		drawBitmap(dc, m.preview, int(area.left), int(area.top), int(area.right-area.left), int(area.bottom-area.top))
	}
	v.paintDragGrid(dc, page)
	if !m.dropped && m.snap.active() {
		v.paintMoveTargets(dc, m.snap)
	}
	if m.rotate != nil || m.skew {
		if !m.dropped {
			at := normalizedTextPoint(page, m.end.x, m.end.y)
			outline, _ := m.transformOutline(at)
			pen, _, _ := gdiPen.Call(0, uintptr(max(1, v.app.scale(1))), selectionColor.win())
			old, _, _ := gdiSelect.Call(dc, pen)
			drawTextOutline(dc, page, outline, true)
			gdiSelect.Call(dc, old)
			gdiDelete.Call(pen)
		}
		return
	}
	if m.resize.active() {
		if !m.dropped {
			at := normalizedTextPoint(page, m.end.x, m.end.y)
			scale := m.resize.factors(m.pick.point, at, m.box, m.rotation)
			v.paintSelectionResizeFrame(dc, page, m.resize.boundsAt(m.resize.frame, scale))
		}
		return
	}
	if m.preview != nil {
		return
	}
	// Keep the initial gesture responsive while the first frame is rendered.
	page.left, page.right = page.left+dx, page.right+dx
	page.top, page.bottom = page.top+dy, page.bottom+dy
	pen, _, _ := gdiPen.Call(0, uintptr(max(1, v.app.scale(2))), selectionColor.win())
	old, _, _ := gdiSelect.Call(dc, pen)
	for _, bounds := range m.bounds {
		drawTextOutline(dc, page, rectangleSelection(textPoint{bounds[0], bounds[1]}, textPoint{bounds[2], bounds[3]}), true)
	}
	gdiSelect.Call(dc, old)
	gdiDelete.Call(pen)
}
