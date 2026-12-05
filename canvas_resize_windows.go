package main

import "slices"

var selectionCorners = [...]cropHandle{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}

func (v *documentView) mixedResizeFrame() (rect, searchRect, bool) {
	m := &v.mixed
	pick := m.pick
	if v.secondary || v.app.full || pick.source == 0 || pick.generation != v.generation || pick.box != v.box() ||
		v.app.mode != pick.tool || v.proofMode() || m.dim[0] <= 0 || m.dim[1] <= 0 {
		return rect{}, searchRect{}, false
	}
	page, source := v.textSheetAt(0, 0, pick.source)
	if source == 0 {
		return rect{}, searchRect{}, false
	}
	var bounds searchRect
	for _, line := range m.textBounds {
		bounds = unionPageRects(bounds, searchRect{line[0] / m.dim[0], line[1] / m.dim[1], line[2] / m.dim[0], line[3] / m.dim[1]})
	}
	box, rotation := m.objects.Boxes[pick.box], (m.objects.Rotation+v.rotations[source-1]+360)%360
	for _, item := range m.items {
		if b, ok := searchDisplayRect(item.Bounds, box, rotation); ok {
			bounds = unionPageRects(bounds, b)
		}
	}
	bounds = searchRect{max(0, bounds[0]), max(0, bounds[1]), min(1, bounds[2]), min(1, bounds[3])}
	return page, bounds, bounds[2] > bounds[0] && bounds[3] > bounds[1]
}

func (v *documentView) mixedResizeAt(pos point) selectionResize {
	page, box, ok := v.mixedResizeFrame()
	if !ok || !contains(v.viewport, pos.x, pos.y) {
		return selectionResize{}
	}
	limit := int32(v.app.scale(6))
	var closest selectionResize
	for _, corner := range selectionCorners {
		at := screenTextPoint(page, corner.point(box))
		distance := max(absTextDrag(pos.x-at.x), absTextDrag(pos.y-at.y))
		if distance <= limit {
			closest, limit = selectionResize{corner, box}, distance
		}
	}
	return closest
}

func (v *documentView) selectionRotateHandle(page rect, bounds searchRect) (point, point) {
	center := selectionCenter(bounds)
	stem := screenTextPoint(page, textPoint{center[0], bounds[1]})
	gap := int32(v.app.scale(19))
	handle := point{stem.x, stem.y - gap}
	clip := intersectInlineRect(v.viewport, page)
	if handle.y < clip.top+int32(v.app.scale(7)) {
		stem = screenTextPoint(page, textPoint{center[0], bounds[3]})
		handle = point{stem.x, stem.y + gap}
		if handle.y >= clip.bottom-int32(v.app.scale(7)) {
			stem.y = max(clip.top, screenTextPoint(page, textPoint{center[0], bounds[1]}).y)
			handle.y = stem.y + gap
		}
	}
	return handle, stem
}

func (v *documentView) mixedRotationAt(pos point) *searchRect {
	page, bounds, ok := v.mixedResizeFrame()
	if !ok || !contains(v.viewport, pos.x, pos.y) || v.mixed.hasWidgets() {
		return nil
	}
	handle, _ := v.selectionRotateHandle(page, bounds)
	r := int32(v.app.scale(7))
	if max(absTextDrag(pos.x-handle.x), absTextDrag(pos.y-handle.y)) > r {
		return nil
	}
	return &bounds
}

func (v *documentView) paintSelectionRotateHandle(dc uintptr, page rect, bounds searchRect) {
	if v.mixed.hasWidgets() {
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
	radius := int32(max(3, v.app.scale(5)))
	pen, _, _ := gdiPen.Call(0, 1, selectionColor.win())
	old, _, _ := gdiSelect.Call(dc, pen)
	brush, _, _ := gdi32.NewProc("GetStockObject").Call(5) // NULL_BRUSH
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
	gdiDelete.Call(pen)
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
	radius := int32(max(2, v.app.scale(3)))
	for _, corner := range selectionCorners {
		p := screenTextPoint(page, corner.point(bounds))
		fillColor(dc, rect{p.x - radius, p.y - radius, p.x + radius + 1, p.y + radius + 1}, selectionColor)
	}
}
