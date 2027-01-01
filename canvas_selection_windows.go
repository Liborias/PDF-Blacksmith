package main

import (
	"slices"
	"unsafe"
)

func keyDown(key uintptr) bool {
	state, _, _ := user32.NewProc("GetKeyState").Call(key)
	return state&0x8000 != 0
}

func canvasSelectionChange() selectionChange {
	shift, ctrl := keyDown(0x10), keyDown(0x11)
	switch {
	case shift && ctrl:
		return subtractSelection
	case ctrl:
		return toggleSelection
	case shift:
		return addSelection
	default:
		return replaceSelection
	}
}

func polygonSelectionMode(mode int) bool { return mode == textLasso || mode == textCrossing }

func (pick textSelection) region() bool {
	return len(pick.polygon) >= 3 || pick.mode == textCrossing && len(pick.polygon) >= 2
}

func (a *app) updatePolygonButton(handle uintptr, crossing bool, lasso uiMessage) {
	if handle == 0 {
		return
	}
	label := lasso
	if crossing {
		label = uiCrossingSelection
	}
	if caption := a.uiText(label); caption != getText(handle) {
		a.setUIMessage(handle, label)
		a.bindUIHelp(handle, label)
	}
}
func (pick textSelection) crossing() bool {
	return pick.mode == textRectangle && pick.region() && pick.polygon[2][0] < pick.polygon[0][0]
}

func (v *documentView) selectionClick(x, y int32, paragraph bool) {
	a := v.app
	if a.busy || a.full || !v.ready() {
		return
	}
	pick := v.textAt(x, y)
	if pick.source == 0 && contains(v.viewport, x, y) && canvasSelectionChange() == replaceSelection {
		v.clearCanvasContent()
		return
	}
	v.selectCanvasPoint(pick, paragraph)
}

func (v *documentView) selectCanvasPoint(pick textSelection, paragraph bool) {
	if pick.source == 0 {
		return
	}
	a := v.app
	pick.mode = textObject
	pick.paragraphRequested = paragraph
	if paragraph || a.mode != idTextTab || a.textTool.mode == textBlock {
		pick.mode = textBlock
	}
	pick.automatic = true
	pick.combined = pick.change != replaceSelection && v.hasCanvasSelection(pick)
	v.dispatchCanvasSelection(pick)
}

func (v *documentView) dispatchCanvasSelection(pick textSelection) {
    a:=v.app
	if a.readOnly {
		if pick.source == 0 { return }
		pick.tool, pick.generation = a.mode, v.generation
		pick.combined, pick.automatic, pick.insertPoint = false, false, false
		v.requestNativeText(pick)
		return
	}
	position := a.selectionPagePosition(v, pick.source)
	target := a.activeTab
	if v.secondary {
		target = a.comparison.tab
	}
	apply := func() {
		view := a.view
		if a.activeTab != target {
			if !a.comparisonVisible() || a.comparison.tab != target {
				return
			}
			view = a.comparison.view
		}
		if position < 0 || position >= len(view.order) {
			return
		}
		if pick.inventory != (inventoryTarget{}) && (view != v || view.generation != pick.generation || view.order[view.page] != pick.source) {
			// The key belongs to the page revision shown when its row was clicked.
			return
		}
		pick.source, pick.generation, pick.tool = view.order[position], view.generation, a.mode
		previous := view.captureCanvasSelection()
		pick.history = &previous
		a.cancelCanvasSelectionProbes()
		if !pick.combined {
			view.clearMixedSelection()
		}
		if pick.inventory.object != 0 && !pick.combined {
			view.requestObjects(pick)
		} else {
			view.requestNativeText(pick)
		}
	}
	if !a.saveInlineBefore(apply) {
		apply()
	}
}

func (a *app) selectionPagePosition(v *documentView, source int) int {
	for index, page := range v.order {
		if page == source {
			return index
		}
	}
	return -1
}

func (a *app) activateSelection(v *documentView, pick textSelection, tool int, boxes map[string]searchRect, rotation int) (textSelection, bool) {
	if v.secondary {
		tab := a.comparison.tab
		a.selectDocumentTab(tab)
		if a.activeTab != tab {
			return pick, false
		}
	}
	if a.mode != tool {
		a.activate(tool)
	}
	primary := a.view
	box := primary.box()
	if pick.box != box {
		old, current := boxes[pick.box], boxes[box]
		convert := func(point textPoint) textPoint {
			return pdfPointToText(textPointToPDF(point, old, rotation), current, rotation)
		}
		pick.point = convert(pick.point)
		if pick.textDrag {pick.dragEnd=convert(pick.dragEnd)}
		for index, point := range pick.polygon {
			pick.polygon[index] = convert(point)
		}
	}
	pick.generation, pick.tool, pick.box = primary.generation, tool, box
	return pick, a.mode == tool
}

type canvasSelectionGesture struct {
	pick            textSelection
	vertices        []point
	release, button uint32
	alternate       int
	hover           point
	hasHover        bool
	dragged         bool
}

func (g *canvasSelectionGesture) active() bool { return len(g.vertices) != 0 }

func (v *documentView) canvasRegionMode() (int, bool) {
	switch v.app.mode {
	case idTextTab:
		mode := v.app.textTool.mode
		return mode, mode == textRectangle || polygonSelectionMode(mode)
	case idOCRTab:
		mode := v.app.ocr.areaMode
		return mode, mode == textRectangle || polygonSelectionMode(mode)
	case idObjectsTab:
		switch v.app.objects.mode {
		case 1:
			return textRectangle, true
		case 2:
			return textLasso, true
		case 3:
			return textCrossing, true
		}
	}
	return 0, false
}

func (v *documentView) canvasPointer(message uint32, x, y int32) bool {
	a := v.app
	if a.readOnly {
		if v.selection.active() { return v.continueCanvasSelection(message,x,y) }
		if !a.readerSelect || a.busy || !v.ready() || keyDown(0x20) ||
			(message != 0x0201 && message != 0x0203) || !contains(v.viewport,x,y) { return false }
		pick := v.textAt(x,y)
		if pick.source == 0 { return false }
		v.cancelCanvasSelectionProbe()
		v.readingSelection = readingSelection{}
		v.beginCanvasSelection(pick, point{x,y}, textRectangle, 0x0202)
		return true
	}
	if !v.secondary && v.contentMove.settling && !a.busy &&
		(message == 0x0201 || message == 0x0203 || message == 0x0207) {
		v.cancelCanvasContentMove()
	}
	if !v.secondary && v.imageCropPointer(message, x, y) {
		return true
	}
	if !v.secondary && v.canvasContentMovePointer(message, x, y) {
		return true
	}
	// A fresh press cannot continue a captured drag whose release was lost.
	if (message == 0x0201 || message == 0x0203) && v.selection.release == 0x0202 {
		v.cancelCanvasSelection()
	}
	if v.selection.active() && v.continueCanvasSelection(message, x, y) {
		return true
	}
	if !v.secondary && a.objects.pressed {
		if !a.objects.released {
			return v.objectPointer(message, x, y)
		}
		if message == 0x0201 || message == 0x0203 || message == 0x0207 {
			a.cancelObjectGesture()
		}
	}
	if v.dragging || a.busy || a.full || !v.ready() {
		return false
	}
	switch message {
	case 0x0201, 0x0203, 0x0207, 0x0209: // Left and middle press/double click.
	default:
		return false
	}
	if !contains(v.viewport, x, y) {
		return false
	}
	pick := v.textAt(x, y)
	a.cancelCanvasSelectionProbes()
	mode, region := v.canvasRegionMode()
	pos := point{x, y}
	if message == 0x0203 {
		if handle, _ := v.selectionResizeAt(pos); (handle.active() || v.selectionRotationAt(pos) != nil) && v.beginCanvasContentMove(pick, pos) {
			return true
		}
		if pick.source != 0 && !polygonSelectionMode(mode) {
			if !region && !a.canvasTextCursor && pick.change == replaceSelection && !keyDown(0x12) &&
				(a.mode == idObjectsTab || a.mode == idBrowseTab || a.mode == idTextTab && (mode == textObject || mode == textBlock)) {
				pick.mode, pick.caretGesture, pick.automatic = textObject, true, true
				v.dispatchCanvasSelection(pick)
			} else {
				v.selectCanvasPoint(pick, true)
			}
		}
		return true
	}
	if message == 0x0207 && polygonSelectionMode(mode) {
		alternate := textLasso
		if mode == textLasso {
			alternate = textCrossing
		}
		v.beginCanvasSelection(pick, pos, textRectangle, 0x0208)
		v.selection.alternate = alternate
		return true
	}
	if message == 0x0207 {
		v.beginCanvasSelection(pick, pos, textRectangle, 0x0208)
		return true
	}
	if keyDown(0x20) {
		return false
	}
	// On small type the hit zones of opposite resize handles overlap the
	// letters. Keep a plain text-cursor press inside the selected line for
	// editing. The handles outside the text, the arrow and Alt remain usable.
	if !v.secondary && a.mode == idTextTab && a.canvasTextCursor && a.textTool.mode == textObject &&
		pick.change == replaceSelection && !keyDown(0x12) && v.mixed.pick.source == 0 &&
		pick.source != 0 && pick.sameCanvasPage(a.textTool.pick) {
		if page, bounds, ok := v.selectionTransformFrame(); ok &&
			(bounds[3]-bounds[1])*float64(page.bottom-page.top) <= float64(a.scale(12)) &&
			pick.point[0] >= bounds[0] && pick.point[0] <= bounds[2] &&
			pick.point[1] >= bounds[1] && pick.point[1] <= bounds[3] {
			return v.beginTextCaretGesture(pick, pos)
		}
	}
	if v.beginCanvasContentMove(pick, pos) {
		return true
	}
	if a.mode == idTextTab && a.textTool.mode == textFrame && pick.change == replaceSelection {
		if pick.source != 0 {
			v.beginCanvasSelection(pick, pos, textFrame, 0x0202)
		} else {
			setFocus.Call(a.window)
		}
		return true
	}
	if !v.secondary && region && keyDown(0x12) && a.mode == idObjectsTab && v.objectPointer(message, x, y) {
		return true
	}
	if region {
		v.beginCanvasSelection(pick, pos, mode, 0x0202)
		return true
	}
	if pick.source == 0 {
		if a.mode == idObjectsTab || a.mode == idTextTab {
			v.beginCanvasSelection(pick, pos, textRectangle, 0x0202)
			return true
		}
		return false
	}
	if !v.secondary && a.mode == idObjectsTab && v.objectPointer(message, x, y) {
		return true
	}
	if a.mode == idTextTab {
		if a.canvasTextCursor && a.textTool.mode == textObject && pick.change == replaceSelection {
			return v.beginTextCaretGesture(pick,pos)
		}
		if !v.secondary && pick.change == replaceSelection && a.editFrameAt(pick) {
			return true
		}
		setFocus.Call(a.window)
		v.selectCanvasPoint(pick, a.textTool.explicitParagraph)
		return true
	}
	// In the ordinary reading tool, a plain click can discover real text.
	// Preserve explicit object, OCR, polygon and space-pan modes.
	if a.mode==idBrowseTab && pick.change==replaceSelection {
		if !a.canvasTextCursor {v.selectCanvasPoint(pick,false);return true}
		return v.beginTextCaretGesture(pick,pos)
	}
	return false
}

func (v *documentView) beginCanvasSelection(pick textSelection, pos point, mode int, release uint32) {
	if pick.source == 0 {
		pick = v.canvasPick()
	}
	pick.mode = mode
	vertices := []point{pos, pos}
	button := uint32(0x0201)
	if polygonSelectionMode(mode) {
		if release == 0x0208 {
			button = 0x0207
		}
		vertices, release = vertices[:1], 0
	}
	v.selection = canvasSelectionGesture{pick: pick, vertices: vertices, release: release, button: button}
	v.app.comparison.canvasFocused = v.secondary
	setFocus.Call(v.app.window)
	if release != 0 {
		user32.NewProc("SetCapture").Call(v.app.window)
	}
	v.invalidateCanvas()
}

func (v *documentView) continueCanvasSelection(message uint32, x, y int32) bool {
	g := &v.selection
	if g.pick.generation != v.generation || g.pick.tool != v.app.mode ||
		message == 0x001f || message == 0x0215 && g.release != 0 {
		v.cancelCanvasSelection()
		return false
	}
	if polygonSelectionMode(g.pick.mode) {
		return v.continueCanvasLasso(message, x, y)
	}
	if message != 0x0200 && message != g.release {
		return message == 0x0201 || message == 0x0203 || message == 0x0207
	}
	if g.pick.mode == textObject {
		start := g.vertices[0]
		g.dragged = g.dragged || max(absTextDrag(x-start.x), absTextDrag(y-start.y)) >= int32(v.app.scale(3))
		if g.pick.caretGesture {
			if area,source:=v.textSheetAt(0,0,g.pick.source);source!=0 {
				g.pick.dragEnd=normalizedTextPoint(area,x,y)
				g.pick.textDrag=g.dragged
				// Coalesce the endpoint into a pending probe. Cached text may
				// already be available; don't start a second backend request.
				if v.nativeText.next.caretGesture && g.pick.sameCanvasPage(v.nativeText.next) {v.nativeText.next.dragEnd=g.pick.dragEnd;v.nativeText.next.textDrag=g.dragged}
				if v.nativeText.flight.caretGesture && g.pick.sameCanvasPage(v.nativeText.flight) {v.nativeText.flight.dragEnd=g.pick.dragEnd;v.nativeText.flight.textDrag=g.dragged}
			}
			if message==g.release {
				v.cancelCanvasSelection()
			}
			return true
		}
		if message == g.release {
			pick := g.pick
			release := v.textAt(x, y)
			pick.insertPoint = !g.dragged && release.source == pick.source && release.change == replaceSelection
			v.cancelCanvasSelection()
			v.selectCanvasPoint(pick, false)
		}
		return true
	}
	last := point{min(max(x, v.viewport.left), v.viewport.right), min(max(y, v.viewport.top), v.viewport.bottom)}
	g.vertices[1] = last
	if message == g.release {
		first, threshold := g.vertices[0], int32(v.app.scale(3))
		if g.alternate != 0 && max(absTextDrag(last.x-first.x), absTextDrag(last.y-first.y)) < threshold {
			pick, alternate := g.pick, g.alternate
			v.cancelCanvasSelection()
			v.beginCanvasSelection(pick, first, alternate, 0x0208)
			return true
		}
		if absTextDrag(last.x-first.x) < threshold || absTextDrag(last.y-first.y) < threshold {
			mode, change := g.pick.mode, g.pick.change
			click := g.release == 0x0202 && mode != textFrame
			v.cancelCanvasSelection()
			if mode == textFrame {
				if frame := v.app.inlineCurrent(); frame != nil && frame.newBounds != nil && !v.app.inlineDirty() {
					v.app.clearTextSelection()
				}
			}
			if click {
				pick := v.textAt(x, y)
				if pick.source == 0 && contains(v.viewport, x, y) && change == replaceSelection {
					v.clearCanvasContent()
					v.app.commitInlineOnBlur(uintptr(v.app.textTool.inline.serial))
				} else {
					pick.change = change
					v.selectCanvasPoint(pick, false)
				}
			}
		} else {
			v.finishCanvasSelection()
		}
	} else {
		v.invalidateCanvas()
	}
	return true
}

func (v *documentView) continueCanvasLasso(message uint32, x, y int32) bool {
	g := &v.selection
	pos := point{x, y}
	switch message {
	case g.button, g.button + 2:
		if !contains(v.viewport, x, y) {
			if message == g.button {
				v.cancelCanvasSelection()
			}
			return false
		}
		first := g.vertices[0]
		close := g.pick.mode == textLasso && len(g.vertices) >= 3 && max(absTextDrag(pos.x-first.x), absTextDrag(pos.y-first.y)) <= int32(v.app.scale(9))
		if !close && len(g.vertices) < 256 && pos != g.vertices[len(g.vertices)-1] {
			g.vertices = append(g.vertices, pos)
			g.hasHover = false
			v.invalidateCanvas()
		}
		if message == g.button+2 || close {
			v.finishCanvasSelection()
		}
		return true
	case 0x0200, 0x02a3: // Move or leave.
		show := message == 0x0200 && contains(v.viewport, x, y)
		if show && !g.hasHover {
			trackMouseLeave(v.app.window)
		}
		if show != g.hasHover || show && pos != g.hover {
			g.hasHover, g.hover = show, pos
			v.invalidateCanvas()
		}
		return show
	case 0x0201, 0x0207:
		v.cancelCanvasSelection()
	}
	return false
}

func selectionScreenPolygon(g canvasSelectionGesture) []textPoint {
	toPoint := func(p point) textPoint { return textPoint{float64(p.x), float64(p.y)} }
	if !polygonSelectionMode(g.pick.mode) {
		return rectangleSelection(toPoint(g.vertices[0]), toPoint(g.vertices[1]))
	}
	polygon := make([]textPoint, len(g.vertices))
	for i, vertex := range g.vertices {
		polygon[i] = toPoint(vertex)
	}
	return polygon
}

func (v *documentView) canvasRegionPage(startSource int, polygon []textPoint, mode int) (rect, int) {
	var best rect
	var source int
	var bestOverlap float64
	bounds := polygonBounds(polygon)
	_, h := v.viewportSize()
	for _, page := range v.spread.visible(v.scrollY, h) {
		number := v.order[page.index]
		if startSource != 0 && number != startSource {
			continue
		}
		area := v.pageBounds(page)
		visible := searchRect{float64(max(area.left, v.viewport.left)), float64(max(area.top, v.viewport.top)),
			float64(min(area.right, v.viewport.right)), float64(min(area.bottom, v.viewport.bottom))}
		overlap := rectangleOverlapArea(bounds, visible)
		if mode == textCrossing && polylineTouchesRect(polygon, visible) {
			overlap++
		} else if mode == textCrossing {
			continue
		}
		if overlap > bestOverlap && (mode != textLasso || polygonTouchesRect(polygon, visible)) {
			best, source, bestOverlap = area, number, overlap
		}
	}
	return best, source
}

func (v *documentView) finishCanvasSelection() bool {
	g := v.selection
	if len(g.vertices) < 3 && g.pick.mode == textLasso || len(g.vertices) < 2 && g.pick.mode == textCrossing {
		return false
	}
	polygon := selectionScreenPolygon(g)
	pick := g.pick
	v.cancelCanvasSelection()
	area, source := v.canvasRegionPage(pick.source, polygon, pick.mode)
	if source == 0 {
		return true
	}
	if pick.mode == textFrame {
		v.finishTextFrameDrag(pick, area, g.vertices[0], g.vertices[1])
		return true
	}
	pick.source = source
	for i, vertex := range polygon {
		polygon[i] = normalizedTextPoint(area, int32(vertex[0]), int32(vertex[1]))
	}
	pick.polygon, pick.point = polygon, polygon[0]
	pick.combined = pick.tool != idOCRTab || pick.mode == textCrossing
	pick.automatic = !pick.combined
	v.dispatchCanvasSelection(pick)
	return true
}

func (v *documentView) cancelCanvasSelection() bool {
	if v == nil || !v.selection.active() {
		return false
	}
	captured := v.selection.release != 0
	v.selection = canvasSelectionGesture{}
	v.invalidateCanvas()
	if captured {
		if capture, _, _ := user32.NewProc("GetCapture").Call(); capture == v.app.window {
			user32.NewProc("ReleaseCapture").Call()
		}
	}
	if v.app.mode == idTextTab && v.app.inlineDirty() {
		postMessage.Call(v.app.window, wmInlineCommit, uintptr(v.app.textTool.inline.serial), 0)
	}
	return true
}

func (a *app) cancelCanvasSelections() bool {
	primary := a.view.cancelCanvasSelection()
	move := a.view.cancelCanvasContentMove()
	return a.comparison.view.cancelCanvasSelection() || primary || move
}

func (v *documentView) paintCanvasSelection(dc uintptr) {
	g := &v.selection
	if !g.active() || g.pick.generation != v.generation {
		return
	}
	if g.pick.mode == textObject {
		return
	}
	if g.pick.mode == textFrame {
		if area, source := v.textSheetAt(0, 0, g.pick.source); source != 0 {
			v.app.drawTextFrameOutline(dc, intersectInlineRect(area, textFrameDragRect(g.vertices[0], g.vertices[1])))
		}
		return
	}
	if g.pick.mode == textRectangle {
		first, last := g.vertices[0], g.vertices[1]
		preview := textSelection{mode: textRectangle, polygon: rectangleSelection(
			normalizedTextPoint(v.viewport, first.x, first.y), normalizedTextPoint(v.viewport, last.x, last.y))}
		v.app.drawSelectionRegion(dc, v.viewport, preview)
		return
	}
	style, width := uintptr(0), uintptr(max(1, v.app.scale(2)))
	if g.pick.mode == textCrossing {
		style, width = 1, 1
	}
	mode, _, _ := gdi32.NewProc("SetBkMode").Call(dc, 1)
	defer gdi32.NewProc("SetBkMode").Call(dc, mode)
	pen, _, _ := gdiPen.Call(style, width, selectionColor.win())
	old, _, _ := gdiSelect.Call(dc, pen)
	vertices := g.vertices
	if g.hasHover {
		vertices = append(slices.Clone(vertices), g.hover)
	}
	drawScreenOutline(dc, vertices)
	n := int32(max(2, v.app.scale(2)))
	for _, pos := range g.vertices {
		fillColor(dc, rect{pos.x - n, pos.y - n, pos.x + n + 1, pos.y + n + 1}, selectionColor)
	}
	gdiSelect.Call(dc, old)
	gdiDelete.Call(pen)
}

func (a *app) setCanvasCursor() bool {
	cropping := a.mode == idObjectsTab && a.objects.crop.active
	if a.full || a.busy || keyDown(0x20) || a.mode != idTextTab && a.mode != idObjectsTab && !cropping {
		return false
	}
	var p point
	user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p)))
	user32.NewProc("ScreenToClient").Call(a.window, uintptr(unsafe.Pointer(&p)))
	if a.view.contentMove.rotate != nil || a.view.selectionRotationAt(p) != nil {
		user32.NewProc("SetCursor").Call(a.rotationGripCursor())
		return true
	}
	resize, skew := a.view.contentMove.resize, a.view.contentMove.skew
	if !resize.active() {
		resize, skew = a.view.selectionResizeAt(p)
	}
	if resize.active() {
        cursorID := uintptr(32642) // IDC_SIZENWSE
        switch {
        case skew:
            cursorID = 32644 // IDC_SIZEWE
            if resize.skewAxis() == 1 {
                cursorID = 32645 // IDC_SIZENS
            }
        case resize.handle[0] == 0:
            cursorID = 32645 // IDC_SIZENS
        case resize.handle[1] == 0:
            cursorID = 32644 // IDC_SIZEWE
        case resize.handle[0] != resize.handle[1]:
            cursorID = 32643 // IDC_SIZENESW
        }
		cursor, _, _ := user32.NewProc("LoadCursorW").Call(0, cursorID)
		user32.NewProc("SetCursor").Call(cursor)
		return true
	}
	if a.mode != idTextTab && !cropping {
		return false
	}
	cursorID := uintptr(32513) // IDC_IBEAM
	if cropping || a.textTool.mode == textFrame {
		cursorID = 32515 // IDC_CROSS
	} else if !a.canvasTextCursor || a.textTool.mode >= textRectangle {
		return false
	}
	v := a.view
	if a.comparisonVisible() && contains(a.comparison.view.viewport, p.x, p.y) {
		if cropping {
			return false
		}
		v = a.comparison.view
	}
	if v.overview || v.dragging || v.selection.active() || !v.ready() || !contains(v.viewport, p.x, p.y) {
		return false
	}
	if _, source := v.textSheetAt(p.x, p.y, 0); source == 0 || cropping && source != a.objects.source {
		return false
	}
	cursor, _, _ := user32.NewProc("LoadCursorW").Call(0, cursorID)
	user32.NewProc("SetCursor").Call(cursor)
	return true
}

func (a *app) drawSelectionRegion(dc uintptr, area rect, pick textSelection) {
	style, width := uintptr(0), uintptr(max(1, a.scale(2)))
	if pick.crossing() {
		style, width = 1, 1 // PS_DASH is available for cosmetic pens.
	}
	pen, _, _ := gdiPen.Call(style, width, selectionColor.win())
	old, _, _ := gdiSelect.Call(dc, pen)
	background, _, _ := gdi32.NewProc("SetBkMode").Call(dc, 1) // TRANSPARENT
	drawTextOutline(dc, area, pick.polygon, true)
	gdi32.NewProc("SetBkMode").Call(dc, background)
	gdiSelect.Call(dc, old)
	gdiDelete.Call(pen)
}

// Start the text probe at button-down, retaining the release endpoint if
// the reader has not yet finished extracting glyphs.
func (v *documentView) beginTextCaretGesture(pick textSelection,pos point) bool {
 a:=v.app
 if !v.secondary && a.inlineFrameAt(pick)>=0 && a.editFrameAt(pick) {
  if a.textTool.inline.visible {
   a.resumeCaretGesture(pick)
  }
  return true
 }
 if a.inlineDirty() { // preserve the existing guarded commit path
  v.beginCanvasSelection(pick,pos,textObject,0x0202)
  return true
 }
 pick.caretGesture=true
 pick.automatic=true
 pick.mode=textObject
 pick.insertPoint=a.mode==idTextTab && a.canvasTextCursor
 v.beginCanvasSelection(pick,pos,textObject,0x0202)
 v.dispatchCanvasSelection(pick)
 return true
}
