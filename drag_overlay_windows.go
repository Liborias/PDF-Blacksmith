package main

// Temporary aids belong to this gesture only. Visibility never changes the
// tab settings, the guide model or the set of editable guides.
func (v *documentView) dragAids() (grid, guides bool) {
	if g := v.app.guideGesture; g.view == v && g.hasPreview && v.app.guideOwnerValid(g) && g.tab.snap.enabled {
		return !g.tab.snap.omitGrid, !g.tab.snap.omitGuides
	}
	m := &v.contentMove
	if v.secondary || m.dropped || m.skew || m.rotate != nil || m.resize.active() || !m.activePixels(v.app.scale(4)) {
		return
	}
	tab := v.app.activeTab
	if tab == nil || !tab.snap.enabled {
		return
	}
	return !tab.snap.omitGrid, !tab.snap.omitGuides
}

func (v *documentView) dragGuideState() layoutGuideState {
	state := v.guides
	if _, show := v.dragAids(); show {
		state.hidden = false
		for i, g := range state.guides {
			if g.Hidden {
				if &state.guides[0] == &v.guides.guides[0] {
					state.guides = append([]layoutGuide(nil), state.guides...)
				}
				state.guides[i].Hidden = false
			}
		}
		for i, g := range state.groups {
			if g.Hidden {
				if &state.groups[0] == &v.guides.groups[0] {
					state.groups = append([]layoutGuideGroup(nil), state.groups...)
				}
				state.groups[i].Hidden = false
			}
		}
	}
	return state
}

// A persistent grid already lives in the base raster. Restore only the
// pixels overwritten by the PDF preview, avoiding double opacity elsewhere.
func (v *documentView) paintDragGrid(dc uintptr, page rect) {
	m := &v.contentMove
	temporary, _ := v.dragAids()
	persistent := v.layoutGridVisible()
	if persistent && m.preview == nil || !persistent && !temporary {
		return
	}
	if m.pick.source < 1 || m.pick.source > len(v.sizes) {
		return
	}
	saved, _, _ := gdi32.NewProc("SaveDC").Call(dc)
	if saved == 0 {
		return
	}
	defer gdi32.NewProc("RestoreDC").Call(dc, saved)
	if persistent {
		r := dragScreenBounds(page, m.coverage, 0, 0)
		gdi32.NewProc("IntersectClipRect").Call(dc, uintptr(r.left), uintptr(r.top), uintptr(r.right), uintptr(r.bottom))
	}
	v.paintLayoutGrid(dc, page, v.pageDimensions(m.pick.source, m.pick.box))
}

// Composite the page, moving selection and aids before touching the screen.
// Reuse a single compatible bitmap until the gesture is retired.
func (v *documentView) paintBufferedMove(dc uintptr, bounds rect) bool {
	m := &v.contentMove
	if !m.activePixels(v.app.scale(4)) {
		return false
	}
	b := &m.buffer
	if !b.ensure(dc, bounds.right-bounds.left, bounds.bottom-bounds.top) {
		return false
	}
	saved, _, _ := gdi32.NewProc("SaveDC").Call(b.dc)
	if saved == 0 {
		return false
	}
	surfaceOrigin.Call(b.dc, uintptr(-bounds.left), uintptr(-bounds.top), 0)
	v.canvas.blit(b.dc, bounds)
	v.paintCanvasContentMove(b.dc)
	v.paintLayoutGuides(b.dc)
	gdi32.NewProc("RestoreDC").Call(b.dc, saved)
	b.blit(dc, bounds)
	return true
}

const dragPreviewTimer = 0x5044

func (v *documentView) stopDragTimer() {
	if v.contentMove.waiting {
		user32.NewProc("KillTimer").Call(v.app.window, dragPreviewTimer)
		v.contentMove.waiting = false
	}
}
