package main

import "slices"

type mixedCanvasSelection struct {
	pick       textSelection
	text       *textPage
	objects    *objectPage
	glyphs     []layoutGlyph
	items      []pdfObject
	textBounds []searchRect
	dim        textPoint
}

func glyphKey(g layoutGlyph) [2]int { return [2]int{g.run, g.index} }

func glyphsInRegion(glyphs []layoutGlyph, dim textPoint, pick textSelection) []layoutGlyph {
	var area searchRect
	if pick.mode == textRectangle {
		area = rectangleBetween(pick.polygon[0], pick.polygon[2])
	}
	return slices.DeleteFunc(glyphs, func(g layoutGlyph) bool {
		b := searchRect{g.bounds[0] / dim[0], g.bounds[1] / dim[1], g.bounds[2] / dim[0], g.bounds[3] / dim[1]}
		if pick.mode == textRectangle {
			return !rectangleSelects(area, b, pick.crossing())
		}
		if pick.mode == textCrossing {
			return !polylineTouchesRect(pick.polygon, b)
		}
		return !polygonContainsRect(pick.polygon, b)
	})
}

func (v *documentView) cancelCanvasSelectionProbe() bool {
	if v == nil {
		return false
	}
	canceled := v.regionText != nil || v.canvasNudge != nil
	v.regionText, v.canvasNudge = nil, nil
	for _, pick := range []*textSelection{&v.nativeText.next, &v.nativeText.flight, &v.objectProbe.next, &v.objectProbe.flight} {
		if pick.source != 0 {
			*pick = textSelection{}
			canceled = true
		}
	}
	return canceled
}

func (a *app) cancelCanvasSelectionProbes() {
	a.view.cancelCanvasSelectionProbe()
	a.comparison.view.cancelCanvasSelectionProbe()
}

func (v *documentView) failCanvasRegion() {
	v.cancelCanvasSelectionProbe()
	v.app.reportStatus(v.app.uiText(uiCanvasRegionUnavailable))
}

func (v *documentView) clearMixedSelection() bool {
	old := v.mixed.pick
	if old.source == 0 {
		return false
	}
	v.mixed = mixedCanvasSelection{}
	a := v.app
	a.updateObjectActions()
	a.syncLayerSelection()
	switch old.tool {
	case idTextTab:
		setText(a.textTool.report, "")
	case idObjectsTab:
		a.setUIMessage(a.objects.info, uiSelectPageObject)
	}
	v.invalidateCanvas()
	return true
}

func (v *documentView) clearCanvasContent() bool {
	if v == nil {
		return false
	}
	canceled := v.cancelCanvasSelectionProbe()
	return v.clearMixedSelection() || canceled
}

func (pick textSelection) sameCanvasPage(previous textSelection) bool {
	return pick.source != 0 && pick.source == previous.source && pick.generation == previous.generation && pick.box == previous.box
}

func (v *documentView) hasCanvasSelection(pick textSelection) bool {
	if v.secondary {
		return false
	}
	a := v.app
	return pick.sameCanvasPage(v.mixed.pick) ||
		(a.textTool.flow.text != "" && pick.sameCanvasPage(a.textTool.pick)) ||
		(a.mode == idObjectsTab && len(a.objects.items) != 0 && pick.sameCanvasPage(a.objects.pick))
}

func (v *documentView) previousCanvasContent(pick textSelection, text *textPage, page *objectPage) ([]layoutGlyph, []pdfObject) {
	if pick.change == replaceSelection || v.secondary {
		return nil, nil
	}
	var glyphs []layoutGlyph
	var items []pdfObject
	if m := &v.mixed; pick.sameCanvasPage(m.pick) {
		if m.text == text {
			glyphs = m.glyphs
		}
		if m.objects == page {
			items = m.items
		}
		return glyphs, items
	}
	if p := &v.app.textTool; p.model == text && pick.sameCanvasPage(p.pick) {
		glyphs = v.app.canvasTextGlyphs()
	}
	if e := &v.app.objects; e.page == page && pick.sameCanvasPage(e.pick) {
		items = e.items
	}
	return glyphs, items
}

func (v *documentView) finishCanvasRegion(page *objectPage, pick textSelection) {
	text := v.regionText
	v.regionText = nil
	if text == nil {
		return
	}
	a := v.app
	previousGlyphs, previousObjects := v.previousCanvasContent(pick, text, page)
	glyphs, dim, rotation := v.nativeTextGeometry(text, pick)
	var selectedGlyphs []layoutGlyph
	if pick.inventory.text != 0 {
		selectedGlyphs = text.glyphsForInventory(glyphs, pick.inventory.text)
	} else if pick.region() {
		selectedGlyphs = glyphsInRegion(glyphs, dim, pick)
		// The containing object already participates in the region hit test.
		selectedGlyphs = slices.DeleteFunc(selectedGlyphs, func(g layoutGlyph) bool {
			return text.Objects[g.run].SelectionGroup != 0
		})
	} else if pick.inventory.object == 0 {
		flow, _ := textAtPoint(text, glyphs, dim, rotation, pick)
		if owner := text.hitGroup(glyphs, dim, pick); owner > 0 {
			pick.inventory = inventoryTarget{object: owner}
		} else {
			selectedGlyphs = flow.glyphs()
		}
	}
	objectRotation := (page.Rotation + v.rotations[pick.source-1] + 360) % 360
	var selectedObjects []pdfObject
	if pick.region() || len(selectedGlyphs) == 0 {
		selectedObjects = page.objectsForPick(pick, objectRotation)
	}
	if pick.inventory != (inventoryTarget{}) && len(selectedGlyphs) == 0 && len(selectedObjects) == 0 {
		a.reportStatus(a.uiText(uiLayerItemUnavailable))
		return
	}
	glyphs = combineSelection(previousGlyphs, selectedGlyphs, pick.change, glyphKey)
	items := combineSelection(previousObjects, selectedObjects, pick.change, objectKey)
	flow := layoutText(glyphs)
	hasText := flow.text != ""
	mixed := hasText && len(items) != 0

	tool := idObjectsTab
	switch {
	case mixed && pick.tool == idTextTab, hasText && !mixed:
		tool = idTextTab
	case pick.region() && pick.mode != textCrossing && len(items) == 0 && pick.tool == idTextTab:
		// Keep an empty region available for OCR once neither type was hit.
		tool = idTextTab
	case len(items) == 0 && pick.tool != idObjectsTab:
		v.clearMixedSelection()
		return
	}

	oldBox, oldTool := pick.box, pick.tool
	activeMode, areaMode := v.canvasRegionMode()
	boxes, angle := page.Boxes, objectRotation
	if tool == idTextTab {
		boxes, angle = text.Boxes, rotation
	}
	pick, ok := a.activateSelection(v, pick, tool, boxes, angle)
	if !ok {
		return
	}
	v = a.view
	v.clearMixedSelection()
	v.nativeText.model, v.nativeText.source, v.nativeText.generation = text, pick.source, pick.generation
	v.objectProbe.model, v.objectProbe.source, v.objectProbe.generation = page, pick.source, pick.generation

	if oldBox != pick.box && (mixed || tool == idTextTab) {
		selected := make(map[[2]int]struct{}, len(glyphs))
		for _, glyph := range glyphs {
			selected[glyphKey(glyph)] = struct{}{}
		}
		glyphs, dim, rotation = v.nativeTextGeometry(text, pick)
		glyphs = slices.DeleteFunc(glyphs, func(g layoutGlyph) bool {
			_, found := selected[glyphKey(g)]
			return !found
		})
		flow = layoutText(glyphs)
	}
	if oldTool != tool {
		mode := pick.mode
		if areaMode && pick.region() {
			mode = activeMode
		}
		switch tool {
		case idTextTab:
			a.textTool.mode, a.textTool.explicitParagraph = mode, false
			a.syncTextSelectionModes()
		case idObjectsTab:
			if selected, ok := map[int]int{textRectangle: 1, textLasso: 2, textCrossing: 3}[mode]; ok {
				a.objects.mode = selected
				a.updateCommandBar()
			}
		}
	}
	if !mixed {
		if tool == idTextTab {
			a.applyTextSelection(v, text, pick, flow, nil, dim, rotation)
		} else {
			v.applyObjectSelection(page, pick, items)
		}
		return
	}
	v.applyMixedSelection(text, page, pick, glyphs, items, flow, dim)
}

func (v *documentView) applyMixedSelection(text *textPage, page *objectPage, pick textSelection,
	glyphs []layoutGlyph, items []pdfObject, flow textFlow, dim textPoint) {
	v.app.clearTextSelection()
	v.app.clearObjectSelection()
	previous := pick.history
	pick.history = nil
	v.mixed = mixedCanvasSelection{pick: pick, text: text, objects: page, glyphs: glyphs, items: items, textBounds: flow.selectionHighlightBounds(), dim: dim}
	v.reportMixedSelection()
	v.rememberCanvasSelection(previous)
	v.invalidateCanvas()
}

func (v *documentView) reportMixedSelection() {
	a, selection := v.app, v.mixed
	a.updateObjectActions()
	a.syncLayerSelection()
	report := a.objects.info
	if selection.pick.tool == idTextTab {
		report = a.textTool.report
	}
	a.setUIMessage(report, uiMixedCanvasSelection, len(selection.glyphs), len(selection.items))
}

func (v *documentView) paintMixedSelection(dc uintptr, source int, area rect) {
	m := &v.mixed
	if v.app.full || v.proofMode() || source != m.pick.source || v.generation != m.pick.generation || m.pick.box != v.box() {
		return
	}
	paintTextSelectionTint(dc, area, m.textBounds, m.dim)

	rotation := (m.objects.Rotation + v.rotations[source-1] + 360) % 360
	box := m.objects.Boxes[m.pick.box]
	pen, _, _ := gdiPen.Call(0, uintptr(max(1, v.app.scale(2))), selectionColor.win())
	old, _, _ := gdiSelect.Call(dc, pen)
	for _, item := range m.items {
		if b, ok := searchDisplayRect(item.Bounds, box, rotation); ok {
			drawTextOutline(dc, area, rectangleSelection(textPoint{b[0], b[1]}, textPoint{b[2], b[3]}), true)
		}
	}
	gdiSelect.Call(dc, old)
	gdiDelete.Call(pen)
}
