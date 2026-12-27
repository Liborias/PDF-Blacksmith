package main

import (
	"slices"
	"syscall"
	"unsafe"
)

type guidePositionEdit struct {
	handle     uintptr
	tab        *documentTab
	original   layoutGuide
	generation int
	page       layoutRulerPage
	unit       measurementUnit
	initial    string
}

func (a *app) guidePositionPage(source int) (layoutRulerPage, bool) {
	v := a.view
	if v == nil || !v.ready() || source < 1 || source > len(v.sizes) || source > len(v.rotations) {
		return layoutRulerPage{}, false
	}
	i := slices.Index(v.order, source)
	return readerLayoutRulerPage(v.geometry, v.order, v.rotations, i, v.box(), searchRect{0, 0, 1, 1}, v.pageDimensions(source, v.box()))
}

func (e guidePositionEdit) coordinate(raw string) (float64, bool) {
	if raw == e.initial {
		return e.original.Coordinate, true
	}
	at, ok := parseMeasurementPoints(raw, e.unit)
	axis, _, valid := guidePanelPhysicalCoordinate(e.original, e.page)
	if !ok || !valid || at < 0 {
		return 0, false
	}
	extent := textPoint{e.page.size.width, e.page.size.height}[axis]
	if at > extent+1e-8 {
		return 0, false
	}
	var q textPoint
	q[axis] = min(at, extent)
	pt, ok := e.page.physicalToScreen(q)
	if !ok {
		return 0, false
	}
	return guideCoordinateAt(e.page, e.original.Axis, pt)
}

func (a *app) currentGuide(tab *documentTab, generation int, g layoutGuide) int {
	v := a.view
	if v == nil || a.busy || tab == nil || a.activeTab != tab || v.generation != generation || a.guidePanelSource() != g.Source {
		return -1
	}
	i := v.guides.find(g.ID)
	if i < 0 || v.guides.guides[i] != g {
		return -1
	}
	return i
}

func (a *app) chooseOneGuideColor(g layoutGuide) {
	v, tab := a.view, a.activeTab
	gen := v.generation
	color, ok := guideColorDialog(a.window, g.Color)
	if !ok || v != a.view || a.currentGuide(tab, gen, g) < 0 {
		return
	}
	// The swatch addresses one stable ID irrespective of multi-selection.
	sel := layoutGuideSelection{source: g.Source, ids: []layoutGuideID{g.ID}}
	if v.guides.applySelectedGuideColor(sel, g.Source, color, true) {
		v.invalidateOverlay(v.viewport)
		a.syncGuidePanel()
	}
}

var guidePositionCallback = syscall.NewCallback(guidePositionProc)

func guidePositionProc(h uintptr, msg uint32, w, l, id, data uintptr) uintptr {
	if msg == 0x0008 && window != nil && window.layoutAids.guides.position.handle == h {
		window.closeGuidePosition(true, false)
	}
	r, _, _ := comctl32.NewProc("DefSubclassProc").Call(h, uintptr(msg), w, l)
	return r
}

func (a *app) openGuidePosition(row layoutGuidePanelRow) {
	p := &a.layoutAids.guides
	if row.effectiveLocked || p.list == 0 || a.currentGuide(p.tab, p.generation, row.guide) < 0 {
		return
	}
	page, ok := a.guidePositionPage(p.source)
	if !ok {
		return
	}
	_, at, ok := guidePanelPhysicalCoordinate(row.guide, page)
	if !ok {
		return
	}
	unit := a.measurementUnit.normalized()
	initial, ok := formatMeasurementPoints(at, unit, a.uiLocale == uiCzech)
	if !ok {
		return
	}
	i := slices.IndexFunc(p.rows, func(r layoutGuidePanelRow) bool { return r.guide.ID == row.guide.ID })
	if i < 0 {
		return
	}
	var b rect
	res, _, _ := sendMessage.Call(p.list, 0x0198, uintptr(i), uintptr(unsafe.Pointer(&b)))
	if int32(res) < 0 {
		return
	}
	layout, inset := guideTreeRowLayout(int(b.right-b.left), a.scale(24), row)
	if !layout.actions {
		return
	}
	a.closeGuidePosition(false, false)
	if p.editHandle == 0 {
		h, _, _ := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("EDIT"))), 0, wsChild|0x00800000|esAutoHscroll, 0, 0, 1, 1, p.list, 0, a.instance, 0)
		if h == 0 {
			return
		}
		if ok, _, _ := comctl32.NewProc("SetWindowSubclass").Call(h, guidePositionCallback, 1, 0); ok == 0 {
			destroyWindow.Call(h)
			return
		}
		p.editHandle = h
		sendMessage.Call(h, 0x00c5, 64, 0)
	}
	h := p.editHandle
	p.position = guidePositionEdit{h, p.tab, row.guide, p.generation, page, unit, initial}
	sendMessage.Call(h, wmSetFont, a.normalFont, 1)
	setText(h, initial)
	place(h, int(b.left)+inset+2*layout.cell, int(b.top), layout.width-5*layout.cell, int(b.bottom-b.top))
	showControl(h, true)
	setFocus.Call(h)
	sendMessage.Call(h, 0x00b1, 0, ^uintptr(0))
}

func (a *app) closeGuidePosition(apply, keyboard bool) {
	p := &a.layoutAids.guides
	e := p.position
	if e.handle == 0 {
		return
	}
	changed := false
	if apply {
		i := a.currentGuide(e.tab, e.generation, e.original)
		page, valid := a.guidePositionPage(e.original.Source)
		if i >= 0 && valid && page == e.page && e.unit == a.measurementUnit.normalized() && a.view.guides.editable(e.original) {
			value, ok := e.coordinate(getText(e.handle))
			if !ok {
				a.reportStatus(a.uiText("win32.guide.invalid"))
				if keyboard {
					sendMessage.Call(e.handle, 0x00b1, 0, ^uintptr(0))
					return
				}
			} else if value != e.original.Coordinate {
				state := &a.view.guides
				state.guides = slices.Clone(state.guides)
				state.guides[i].Coordinate = value
				changed = true
			}
		}
	}
	p.position = guidePositionEdit{}
	showControl(e.handle, false)
	if keyboard {
		setFocus.Call(p.list)
	}
	if changed {
		a.view.invalidateOverlay(a.view.viewport)
		a.syncGuidePanel()
	}
	invalidate(p.list)
}
