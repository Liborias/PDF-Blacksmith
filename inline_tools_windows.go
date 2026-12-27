package main

import "unsafe"

func (a *app) pointToolActive(id int) bool {
	if a.commandBar.hand || a.commandBar.areaMode != 0 || a.mode == idTextTab && a.textTool.mode == textFrame {
		return false
	}
	text := a.canvasTextCursor && a.mode == idTextTab
	return id == idHeaderPointer && !text || id == idHeaderTextCursor && text
}

func (e *inlineTextEditor) endInlineMouse() {
	e.mouseSelecting = false
	e.mousePhase, e.mouseAnchor, e.mouseRangeStart, e.mouseRangeEnd = 0, 0, 0, 0
	e.clickSeries = inlineClickSeries{}
	if e.handle != 0 {
		if capture, _, _ := user32.NewProc("GetCapture").Call(); capture == e.handle {
			user32.NewProc("ReleaseCapture").Call()
		}
	}
}

// Never discard an uncommitted draft during navigation. In particular,
// page changes may be internal while a text edit is being saved.
func (v *documentView) leaveSelectionPage() {
	a := v.app
	v.cancelCanvasSelection()
	v.clearCanvasContent()
	if v.secondary || v != a.view {
		return
	}
	a.textTool.inline.endInlineMouse()
	a.cancelObjectGesture()
	if a.busy {
		return
	}
	if len(a.objects.items) != 0 {
		a.clearObjectSelection()
	}
	if a.textTool.pick.source != 0 && !a.inlineDirty() {
		a.clearTextSelection()
	}
}

func (a *app) escapeCanvas(hwnd uintptr) bool {
	if a.full || a.busy || a.view == nil || a.layoutAids.temporary || a.objects.crop.active {
		return false
	}
	v := a.focusedDocumentView()
	if v == nil || v.overview || (a.mode != idObjectsTab && a.mode != idTextTab && v.mixed.pick.source == 0) {
		return false
	}
	if hwnd != a.window && hwnd != a.layers.list && !a.textSettingsFocus(hwnd) {
		child, _, _ := user32.NewProc("IsChild").Call(a.window, hwnd)
		if child == 0 || hwnd == a.commandBar.searchEdit {
			return false
		}
	}
	if a.cancelPageDrag() {
		return true
	}
	e := &a.textTool.inline
	active := v.selection.active() || v.contentMove.pick.source != 0 || a.objects.pressed || e.mouseSelecting
	if !active && v.mixed.pick.source == 0 && a.textTool.pick.source == 0 && len(a.objects.items) == 0 {
		return v.cancelCanvasSelectionProbe()
	}
	before := v.captureCanvasSelection()
	a.cancelCanvasSelections()
	a.cancelObjectGesture()
	e.endInlineMouse()
	a.cancelCanvasSelectionProbes()
	tab := a.activeTab
	clear := func() {
		if a.activeTab != tab || a.focusedDocumentView() != v {
			return
		}
		v.clearMixedSelection()
		if !v.secondary {
			if a.textTool.pick.source != 0 {
				a.clearTextSelection()
			}
			if len(a.objects.items) != 0 {
				a.clearObjectSelection()
			}
		}
		if before.generation == v.generation {
			v.rememberCanvasSelection(&before)
		}
		setFocus.Call(a.window)
		v.invalidateCanvas()
	}
	if !a.saveInlineBefore(clear) {
		clear()
	}
	return true
}

// SCF_SELECTION with a collapsed range changes only the insertion point.
// Do this after toolbar measurement, which can temporarily move the selection.
func (e *inlineTextEditor) prepareInsertion(style inlineTextRun, at int) {
	if l, r := inlineSelection(e.handle); l != at || r != at || style.Font == "" || style.Size <= 0 {
		return
	}
	f := e.characterFormat(style, inlineBaseMask|inlineExtraMask)
	cur := readInlineFormat(e.handle)
	const effects = inlineBold | inlineItalic | inlineLine | inlineStrike | inlineScript | inlineSmallCaps | inlineColor
	if cur.face == f.face && cur.height == f.height && cur.color == f.color && cur.offset == f.offset && cur.spacing == f.spacing && cur.style == f.style && cur.author == f.author && (cur.effects^f.effects)&effects == 0 {
		return
	}
	sendMessage.Call(e.handle, 0x0444, 1, uintptr(unsafe.Pointer(&f)))
}

// Record the source range before native deletion or replacement. The run
// mapper checks both unchanged sides against the actual resulting text.
func (e *inlineTextEditor) rememberRemoval(left, right int) {
	if left < 0 || right <= left {
		return
	}
	content := e.value()
	runs := e.sourceInsertionRuns(content)
	if current := e.metricRuns(content); current != nil {
		runs = current
	} else if e.pristine && content == e.original {
		runs = e.sourceRuns
	}
	if len(runs) == 0 || right > runs[len(runs)-1].End {
		return
	}
	for _, r := range runs {
		if r.Start <= left && left < r.End {
			e.sourceInsert = &inlineInsertion{at: left, removed: right - left, style: r, base: content, runs: runs}
			return
		}
	}
}
