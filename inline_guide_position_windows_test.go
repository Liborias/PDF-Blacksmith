package main

import (
	"math"
	"testing"
	"unsafe"
)

func TestInlineGuidePositionUnits(t *testing.T) {
	for _, rot := range []int{0, 90, 180, 270} {
		page, _ := newLayoutRulerPageWithUnit(searchRect{0, 0, 1, 1}, searchRect{20, 30, 220, 150}, rot, 2)
		for _, axis := range []layoutGuideAxis{guidePDFX, guidePDFY} {
			for _, unit := range measurementUnitChoices() {
				e := guidePositionEdit{page: page, unit: unit, original: layoutGuide{Axis: axis, Coordinate: 63.123456}, initial: "unchanged"}
				if x, ok := e.coordinate(e.initial); !ok || x != e.original.Coordinate {
					t.Fatal("round-trip loss")
				}
				g := e.original
				for _, raw := range []string{"1,25", "1.25", "0"} {
					x, ok := e.coordinate(raw)
					g.Coordinate = x
					_, at, valid := guidePanelPhysicalCoordinate(g, page)
					want, _ := parseMeasurementPoints(raw, unit)
					if !ok || !valid || math.Abs(at-want) > 1e-7 {
						t.Fatal(rot, axis, unit, raw, at, want)
					}
				}
				for _, raw := range []string{"-1", "1.2.3", "999999", "NaN", ""} {
					if _, ok := e.coordinate(raw); ok {
						t.Fatal(raw)
					}
				}
			}
		}
	}
}

func TestInlineGuidePositionField(t *testing.T) {
	host := newTestRichEdit(t)
	previous := window
	defer func() { window = previous }()
	a := &app{dpi: 96, window: host, activeTab: &documentTab{}, measurementUnit: measurePoint, uiLocale: uiCzech}
	window = a
	v := &documentView{app: a, viewport: rect{0, 0, 300, 200}}
	a.view = v
	v.order = []int{1}
	v.rotations = []int{0}
	v.sizes = []map[string][2]float64{{"crop": {200, 200}}}
	v.geometry = []readerPageGeometry{{userUnit: 1}}
	v.geometry[0].boxes[1] = readerGeometryBox{bounds: [4]float64{0, 0, 200, 200}, valid: true}
	v.guides.add(1, guidePDFX, 12)
	v.guides.add(1, guidePDFY, 20)
	p := &a.layoutAids.guides
	h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("LISTBOX"))), 0, wsChild|0x0010|0x0040, 0, 0, 282, 150, host, 0, 0, 0)
	if h == 0 {
		t.Fatal(err)
	}
	defer destroyWindow.Call(h)
	p.list = h
	p.globalVisible, p.globalLock, p.defaultColor, p.selectedColor = h, h, h, h
	sendMessage.Call(h, 0x01a0, 0, 26)
	a.syncGuidePanel()
	for _, tc := range []struct {
		key  uintptr
		want float64
	}{{27, 12}, {13, 33.5}} {
		a.openGuidePosition(p.rows[0])
		if p.position.handle == 0 || getText(p.position.handle) != "12" {
			t.Fatal("prefill")
		}
		setText(p.position.handle, "33,5")
		if !a.handleInput(&winMessage{window: p.position.handle, message: 0x0100, wParam: tc.key}) || p.position.handle != 0 || v.guides.guides[0].Coordinate != tc.want || v.guides.guides[1].Coordinate != 20 {
			t.Fatal(tc, v.guides.guides)
		}
	}
	a.openGuidePosition(p.rows[0])
	setText(p.position.handle, "45")
	v.generation++
	a.closeGuidePosition(true, false)
	if v.guides.guides[0].Coordinate != 33.5 {
		t.Fatal("stale edit")
	}
}

func TestInlineRulerGuideBands(t *testing.T) {
	h, s := rect{20, 0, 220, 20}, rect{0, 20, 20, 220}
	for _, vertical := range []bool{false, true} {
		e := layoutGuideOverlayLine{line: layoutGuideLine{Vertical: vertical, A: textPoint{59, 59}, B: textPoint{180, 180}}, clip: searchRect{20, 20, 220, 220}}
		got := guideRulerBand(e, 96, h, s)
		want := rect{0, 59, 20, 60}
		if vertical {
			want = rect{59, 0, 60, 20}
		}
		if got != want {
			t.Fatal(got)
		}
	}
}
