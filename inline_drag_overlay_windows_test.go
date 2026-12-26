package main

import "testing"

func TestInlineDragTemporaryAids(t *testing.T) {
	tab := &documentTab{snap: snapOptions{enabled: true}}
	a := &app{dpi: 96, activeTab: tab}
	v := &documentView{app: a}
	a.view = v
	v.guides.add(1, guidePDFX, 15)
	v.guides.groups = []layoutGuideGroup{{ID: 1, Source: 1, Hidden: true}}
	g := &v.guides.guides[0]
	g.Hidden, g.Group, g.Color = true, 1, layoutGuideColor{11, 99, 201}
	v.guides.hidden = true
	m := &v.contentMove
	m.pick.source = 1
	m.end = point{15, 15}
	grid, guides := v.dragAids()
	state := v.dragGuideState()
	if !grid || !guides || !state.visible(state.guides[0]) || state.guides[0].Color != g.Color || !g.Hidden || !v.guides.hidden || !v.guides.groups[0].Hidden || tab.gridVisible {
		t.Fatal("temporary aid state")
	}
	m.dropped = true
	state = v.dragGuideState()
	if grid, guides = v.dragAids(); grid || guides || state.visible(state.guides[0]) {
		t.Fatal("drop")
	}
	m.dropped = false
	v.secondary = true
	if grid, guides = v.dragAids(); grid || guides {
		t.Fatal("secondary")
	}
	v.secondary = false
	tab.snap.omitGuides = true
	if grid, guides = v.dragAids(); !grid || guides {
		t.Fatal("grid only")
	}
	m.requested = true
	m.requestAt = point{5, 5}
	v.finishContentDragPreview(readerJob{})
	if m.failed || m.preview != nil {
		t.Fatal("accepted obsolete preview")
	}
}

func TestInlineMagnetMenus303(t *testing.T) {
	a := &app{dpi: 96, activeTab: &documentTab{}, view: &documentView{}, uiLocale: uiCzech}
	a.view.order = []int{1}
	rows := []headerMenuItem{{popupItem: popupItem{magnetMenu: true}}, {popupItem: popupItem{label: "grid"}}}
	for _, expand := range []bool{false, true, false} {
		items, icons, at, end := a.viewMagnetRows(rows, []string{"magnet", "grid"}, expand)
		if at != 0 || items[at].expanded != expand || len(icons) != len(items) || items[end].label != "grid" || icons[end] != "grid" {
			t.Fatal("row order")
		}
		if expand {
			if end != len(magnetKeys) {
				t.Fatal("target count")
			}
			items[1].run()
			items[2].run()
		} else if end != 1 {
			t.Fatal("collapse")
		}
	}
	o := a.activeTab.snap.pickerState()
	if !o.enabled || o.omitGrid || o.omitGuides {
		t.Fatal("accepted choices")
	}
	a.magnetCommand(idMagnetGrid)
	a.magnetCommand(idMagnetGuides)
	for _, s := range []snapOptions{{}, a.activeTab.snap} {
		if s.pickerState().enabled || s.pickerState().hasTargets() {
			t.Fatal("activated empty picker")
		}
	}
}

func TestInlineDragGridPixels(t *testing.T) {
	host := newTestRichEdit(t)
	ref, _, _ := user32.NewProc("GetDC").Call(host)
	defer user32.NewProc("ReleaseDC").Call(host, ref)
	var target viewportSurface
	if ref == 0 || !target.ensure(ref, 200, 200) {
		t.Fatal("surface")
	}
	defer target.close()
	a := &app{dpi: 96, measurementUnit: measurePoint, activeTab: &documentTab{snap: snapOptions{enabled: true, omitGuides: true}}}
	page := rect{0, 0, 200, 200}
	v := &documentView{app: a, viewport: page}
	v.sizes = []map[string][2]float64{{"crop": {200, 200}}}
	v.rotations = []int{0}
	a.view = v
	m := &v.contentMove
	m.pick = textSelection{source: 1, box: "crop"}
	m.end = point{8, 8}
	white := paletteColor{255, 255, 255}
	pixel := func(x int) uintptr { c, _, _ := gdi32.NewProc("GetPixel").Call(target.dc, uintptr(x), 17); return c }
	fillColor(target.dc, page, white)
	v.paintDragGrid(target.dc, page)
	grid := pixel(12)
	if grid == white.win() || grid == 0xffffffff || pixel(13) != white.win() {
		t.Fatal("temporary grid", grid, pixel(13))
	}
	a.activeTab.gridVisible = true
	m.preview = &printBitmap{}
	m.coverage = searchRect{0, 0, .5, .5}
	fillColor(target.dc, rect{0, 0, 100, 100}, white)
	v.paintDragGrid(target.dc, page)
	if pixel(12) != grid || pixel(120) != grid || pixel(13) != white.win() {
		t.Fatal("grid missing or darkened", grid, pixel(12), pixel(120))
	}
}
