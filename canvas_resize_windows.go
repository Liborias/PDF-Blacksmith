package main

import "slices"

var selectionCorners = [...]cropHandle{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}

// Map the RichEdit range back to PDF glyphs. Separators inserted by the text
// layout have no PDF glyph, and a caret alone does not select any characters.
func (a *app) canvasTextGlyphs() []layoutGlyph {
	p := &a.textTool
	if p.model == nil || p.flow.text == "" {
		return nil
	}
	frame := a.inlineCurrent()
	if frame == nil || !frame.editable {
		return p.flow.glyphs()
	}
	e := &p.inline
	if e.loading || !e.pristine || frame.newBounds != nil {
		return nil
	}
	start, end := inlineSelection(e.handle)
	if start == end {
		return nil
	}
	glyphs := make([]layoutGlyph, 0, min(end-start, len(e.glyphPositions)))
	for _, position := range e.glyphPositions {
		if position.original && start < position.end && end > position.start {
			glyphs = append(glyphs, position.glyph)
		}
	}
	if count := len(e.glyphPositions); len(e.frames) > 1 && count > 0 && start == 0 && end >= e.glyphPositions[count-1].end {
		return p.flow.glyphs()
	}
	return glyphs
}

func (v *documentView) selectionTransformFrame() (rect, searchRect, bool) {
	a := v.app
	if v.secondary || a.full || v.overview || (a.mode != idTextTab && a.mode != idObjectsTab) {
		return rect{}, searchRect{}, false
	}
	m, p, objects := &v.mixed, &a.textTool, &a.objects
	pick := m.pick
	if pick.source == 0 {
		pick = p.pick
	}
	if pick.source == 0 && a.mode == idObjectsTab && objects.page != nil && !objects.crop.active {
		pick = objects.pick
	}
	if pick.source == 0 || pick.generation != v.generation || pick.box != v.box() {
		return rect{}, searchRect{}, false
	}
	page, source := v.textSheetAt(0, 0, pick.source)
	if source == 0 {
		return rect{}, searchRect{}, false
	}
	var bounds searchRect
	if m.pick.source != 0 {
		for _, line := range m.textBounds {
			bounds = unionPageRects(bounds, normalizedSelectionBounds(line, m.dim))
		}
		box, rotation := m.objects.Boxes[pick.box], (m.objects.Rotation+v.rotations[source-1]+360)%360
		for _, item := range m.items {
			if b, ok := searchDisplayRect(item.Bounds, box, rotation); ok {
				bounds = unionPageRects(bounds, b)
			}
		}
	} else if pick.sameCanvasPage(p.pick) && p.dim[0] > 0 && p.dim[1] > 0 {
		for _, glyph := range a.canvasTextGlyphs() {
			bounds = unionPageRects(bounds, normalizedSelectionBounds(glyph.bounds, p.dim))
		}
	} else if objects.page != nil && pick.sameCanvasPage(objects.pick) {
		box, rotation := objects.page.Boxes[pick.box], objects.rotation(v)
		for _, item := range objects.items {
			if b, ok := searchDisplayRect(item.Bounds, box, rotation); ok {
				bounds = unionPageRects(bounds, b)
			}
		}
	}
	bounds = searchRect{max(0, bounds[0]), max(0, bounds[1]), min(1, bounds[2]), min(1, bounds[3])}
	return page, bounds, bounds[2] > bounds[0] && bounds[3] > bounds[1]
}

func normalizedSelectionBounds(bounds searchRect, dim textPoint) searchRect {
	return searchRect{bounds[0] / dim[0], bounds[1] / dim[1], bounds[2] / dim[0], bounds[3] / dim[1]}
}

func (v *documentView) paintSelectionTransformFrame(dc uintptr) {
	if page, frame, ok := v.selectionTransformFrame(); ok {
		v.paintSelectionResizeFrame(dc, page, frame)
		v.paintSelectionRotateHandle(dc, page, frame)
	}
}

func (v *documentView) selectionResizeAt(pos point) (selectionResize, bool) {
	page, box, ok := v.selectionTransformFrame()
	if !ok || !contains(v.viewport, pos.x, pos.y) {
		return selectionResize{}, false
	}
	var handlePoints [len(cropHandles)]point
	for index, handle := range cropHandles {
		handlePoints[index] = screenTextPoint(page, handle.point(box))
	}
	handle, skew := selectionHandleAt(pos, handlePoints, v.app.scale(4), v.app.scale(6), v.app.scale(12), !v.selectionHasWidgets())
	return selectionResize{handle, box}, skew || (handle != cropHandle{} &&
		(handle[0] == 0 || handle[1] == 0) && keyDown(0x12) && !v.selectionHasWidgets())
}

func (v *documentView) selectionRotateHandle(page rect, bounds searchRect) (point, point) {
	center := selectionCenter(bounds)
	stem := screenTextPoint(page, textPoint{center[0], bounds[1]})
	gap := int32(v.app.scale(19))
	handle := point{stem.x, stem.y - gap}
	clip := intersectInlineRect(v.viewport, page)
	if handle.y < clip.top+int32(v.app.scale(9)) {
		stem = screenTextPoint(page, textPoint{center[0], bounds[3]})
		handle = point{stem.x, stem.y + gap}
		if handle.y >= clip.bottom-int32(v.app.scale(9)) {
			stem.y = max(clip.top, screenTextPoint(page, textPoint{center[0], bounds[1]}).y)
			handle.y = stem.y + gap
		}
	}
	return handle, stem
}

func (v *documentView) selectionRotationAt(pos point) *searchRect {
	page, bounds, ok := v.selectionTransformFrame()
	if !ok || !contains(v.viewport, pos.x, pos.y) || v.selectionHasWidgets() {
		return nil
	}
	handle, _ := v.selectionRotateHandle(page, bounds)
	r := int32(v.app.scale(9))
	if max(absTextDrag(pos.x-handle.x), absTextDrag(pos.y-handle.y)) > r {
		return nil
	}
	return &bounds
}

func (v *documentView) paintSelectionRotateHandle(dc uintptr, page rect, bounds searchRect) {
	if v.selectionHasWidgets() {
		return
	}
	handle, stem := v.selectionRotateHandle(page, bounds)
	clip := intersectInlineRect(v.viewport, page)
	if !contains(clip, handle.x, handle.y) {
		return
	}
	saved, _, _ := gdi32.NewProc("SaveDC").Call(dc)
	defer gdi32.NewProc("RestoreDC").Call(dc, saved)
	gdi32.NewProc("IntersectClipRect").Call(dc, uintptr(clip.left), uintptr(clip.top), uintptr(clip.right), uintptr(clip.bottom))
	radius := int32(max(5, v.app.scale(8)))
	pen, _, _ := gdiPen.Call(0, 1, selectionColor.win())
	old, _, _ := gdiSelect.Call(dc, pen)
	brush := makeBrush(panelColor)
	oldBrush, _, _ := gdiSelect.Call(dc, brush)
	direction := int32(1)
	if handle.y > stem.y {
		direction = -1
	}
	drawScreenOutline(dc, []point{stem, {handle.x, handle.y + direction*radius}})
	gdi32.NewProc("Ellipse").Call(dc, uintptr(handle.x-radius), uintptr(handle.y-radius),
		uintptr(handle.x+radius+1), uintptr(handle.y+radius+1))
	gdiSelect.Call(dc, oldBrush)
	gdiSelect.Call(dc, old)
	gdiDelete.Call(brush)
	gdiDelete.Call(pen)
	size := max(6, v.app.scale(11))
	drawUIIcon(dc, "i-rotate_right", int(handle.x)-size/2, int(handle.y)-size/2, size, textColor, panelColor)
}

func (v *documentView) selectionHasWidgets() bool {
	if v.mixed.pick.source == 0 {
		return v.app.mode == idObjectsTab && v.app.objects.hasWidgets()
	}
	return v.mixed.hasWidgets()
}

func (m mixedCanvasSelection) hasWidgets() bool {
	return slices.ContainsFunc(m.items, func(item pdfObject) bool { return item.Kind == "widget" })
}

func (v *documentView) paintSelectionResizeFrame(dc uintptr, page rect, bounds searchRect) {
	saved, _, _ := gdi32.NewProc("SaveDC").Call(dc)
	defer gdi32.NewProc("RestoreDC").Call(dc, saved)
	clip := v.viewport
	gdi32.NewProc("IntersectClipRect").Call(dc, uintptr(clip.left), uintptr(clip.top), uintptr(clip.right), uintptr(clip.bottom))
	pen, _, _ := gdiPen.Call(0, uintptr(max(1, v.app.scale(1))), selectionColor.win())
	old, _, _ := gdiSelect.Call(dc, pen)
	drawTextOutline(dc, page, rectangleSelection(selectionCorners[0].point(bounds), selectionCorners[2].point(bounds)), true)
	gdiSelect.Call(dc, old)
	gdiDelete.Call(pen)
	cornerRadius := int32(max(2, v.app.scale(3)))
	edgeRadius := int32(max(2, v.app.scale(2)))
	for _, handle := range cropHandles {
		p := screenTextPoint(page, handle.point(bounds))
		radius := cornerRadius
		if handle[0] == 0 || handle[1] == 0 {
			radius = edgeRadius
		}
		fillColor(dc, rect{p.x - radius, p.y - radius, p.x + radius + 1, p.y + radius + 1}, selectionColor)
	}
}
