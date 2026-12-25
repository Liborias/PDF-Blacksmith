package main

// The hand temporarily owns the left button. The underlying text/object
// mode and committed selection stay in place when the hand is released.
func (a *app) setHandTool(enabled bool) {
	if a.commandBar.hand == enabled {
		return
	}
	if enabled {
		a.cancelCanvasSelections()
		a.cancelCanvasSelectionProbes()
		a.cancelObjectGesture()
	} else {
		a.cancelHandDrag()
	}
	a.commandBar.hand = enabled
	a.layoutInlineEditor()
	a.updateCommandBar()
	for _, control := range a.commandBar.controls {
		switch control.id {
		case idHeaderPointer, idHeaderTextCursor, idHeaderHand, idHeaderRectangle, idHeaderLasso:
			invalidate(control.handle)
		}
	}
}

func (v *documentView) handAt(x, y int32) bool {
	a := v.app
	return a.commandBar.hand && !a.full && !a.busy && a.documentTools &&
		v.ready() && !v.overview && contains(v.viewport, x, y)
}

func (a *app) handDragging() bool {
	return a.commandBar.hand && (a.view != nil && a.view.dragging ||
		a.comparison.view != nil && a.comparison.view.dragging)
}

func (a *app) cancelHandDrag() {
	if !a.handDragging() {
		return
	}
	for _, v := range [...]*documentView{a.view, a.comparison.view} {
		if v != nil {
			v.dragging = false
		}
	}
	if capture, _, _ := user32.NewProc("GetCapture").Call(); capture != 0 && capture == a.window {
		user32.NewProc("ReleaseCapture").Call()
	}
}
