package main

import (
	"math"
	"testing"
)

func TestInlineGuideTargets(t *testing.T) {
	tab := &documentTab{}
	a := &app{dpi: 96, activeTab: tab, measurementUnit: measurePoint}
	v := &documentView{app: a, viewport: rect{0, 0, 600, 600}}
	a.view = v
	previous := window
	window = a
	defer func() { window = previous }()
	v.order = []int{1}
	v.rotations = []int{0}
	box := searchRect{0, 0, 200, 200}
	p, _ := newLayoutRulerPage(searchRect{0, 0, 600, 600}, box, 0)
	boxes := map[string]searchRect{"crop": box}
	v.objectProbe = objectProbeState{source: 1, model: &objectPage{Boxes: boxes, Objects: []pdfObject{
		{Token: 1, Bounds: searchRect{10, 140, 30, 160}, Outline: &objectOutline{Nodes: []textPoint{{17, 150}}}},
		{Token: 2, Bounds: searchRect{70, 140, 100, 160}},
		{Token: -1, Kind: "widget", Bounds: searchRect{110, 70, 190, 90}, CombCells: 4},
	}}}
	block := storedTextBlock{ID: 1, Origin: textPoint{60, 195}, Width: 80, FixedWidth: true}
	v.nativeText = textProbeState{source: 1, model: &textPage{Boxes: boxes, Objects: []textRun{
		{BlockToken: 5, Block: &block, Glyphs: []textGlyph{{Bounds: searchRect{65, 170, 75, 189}}}},
		{BlockToken: 6, Matrix: [6]float64{1, 0, 0, 1}, Glyphs: []textGlyph{{Origin: textPoint{50, 120}, Bounds: searchRect{40, 116, 60, 128}}}},
	}}}
	v.guides.add(1, guidePDFX, 41)
	for _, tc := range []struct {
		id   int
		at   float64
		kind snapKind
	}{
		{idMagnetGrid, 36, snapPlain}, {idMagnetGuides, 41, snapPlain}, {idPageEdgesSnap, 0, snapPage}, {idPageCentreSnap, 100, snapPage},
		{idObjectEdgesSnap, 30, snapEdge}, {idSideCentresSnap, 20, snapSide}, {idObjectCentresSnap, 85, snapCentre}, {idBaselineSnap, 80, snapBaseline}, {idNodeSnap, 17, snapNode}, {idGapSnap, 50, snapGap}, {idFrameSnap, 140, snapFrame}, {idWidgetSnap, 110, snapWidget}, {idDividerSnap, 130, snapDivider},
	} {
		tab.snap = snapOptions{}
		a.magnetCommand(tc.id)
		axis := guidePDFX
		cursor := textPoint{tc.at*3 + 2, 150}
		if tc.kind == snapBaseline {
			axis = guidePDFY
			cursor = textPoint{150, tc.at*3 + 2}
		}
		g := nativeGuideGesture{view: v, tab: tab, page: p, drag: layoutGuideDrag{source: 1, axis: axis, create: true, threshold: 1, crossed: true}}
		g.updatePreview(cursor, true)
		if !g.hasPreview || !g.snap.lock.active || g.snap.lock.line.kind != tc.kind || math.Abs(g.snap.lock.line.at-tc.at) > 1e-7 {
			t.Fatalf("id %d got %+v", tc.id, g.snap.lock)
		}
		if id, ok := g.finishPreview(cursor); !ok || v.guides.guides[v.guides.find(id)].Coordinate != g.preview.Coordinate {
			t.Fatal("commit", tc.id)
		}
	}
}

func TestInlineGuideGrab(t *testing.T) {
	for _, rot := range []int{0, 90, 180, 270} {
		for _, dup := range []bool{false, true} {
			tab := &documentTab{snap: snapOptions{enabled: true, omitGrid: true, omitGuides: true, pageCentre: true}}
			a := &app{dpi: 144, activeTab: tab}
			v := &documentView{app: a, viewport: rect{0, 0, 800, 600}}
			a.view = v
			p, _ := newLayoutRulerPageWithUnit(searchRect{-9600, -9700, 10400, 10300}, searchRect{20, 30, 220, 230}, rot, 2)
			axis, _ := guideAxisFromRuler(p, rulerVertical)
			start := textPoint{300, 250}
			coord, _ := guideCoordinateAt(p, axis, textPoint{302, 250})
			id, _ := v.guides.add(1, axis, coord)
			d, _ := beginLayoutGuideDrag(&v.guides, id, 1, start, 7, dup)
			d.setGrabOffset(p)
			cursor := textPoint{401, 250}
			d.updateThreshold(cursor)
			g := nativeGuideGesture{view: v, tab: tab, page: p, drag: d}
			g.updatePreview(cursor, true)
			if !g.snap.lock.active || v.guides.guides[0].Coordinate != coord {
				t.Fatal("preview", rot)
			}
			got, ok := g.finishPreview(cursor)
			want, _ := guideCoordinateAt(p, axis, textPoint{400, 250})
			if !ok || dup != (got != id) || math.Abs(v.guides.guides[v.guides.find(got)].Coordinate-want) > 1e-8 {
				t.Fatal("release", rot, dup)
			}
			tab.snap.enabled = false
			g.updatePreview(cursor, false)
			if g.hasPreview || g.snap.lock.active {
				t.Fatal("outside")
			}
		}
	}
}
