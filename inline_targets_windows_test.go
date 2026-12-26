package main

import (
	"math"
	"testing"
)

func TestInlineMagnetPageAndObjects(t *testing.T) {
	a := &app{dpi: 96, activeTab: &documentTab{}}
	v := &documentView{app: a}
	a.view = v
	v.order = []int{1}
	for _, id := range []int{idPageEdgesSnap, idPageCentreSnap, idObjectEdgesSnap, idSideCentresSnap, idObjectCentresSnap} {
		a.command(id, 0)
	}
	o := a.activeTab.snap
	if !o.pageEdges || !o.pageCentre || !o.objectEdges || !o.sideCentres || !o.objectCentres || !o.enabled {
		t.Fatal(o)
	}
	box := searchRect{20, 30, 220, 230}
	v.sizes = []map[string][2]float64{{"crop": {400, 400}}}
	v.workingPages = map[int]map[inventoryTarget]workingItemState{1: {{object: 2}: workHidden, {object: 3}: workLocked}}
	for _, rot := range []int{0, 90, 180, 270} {
		v.rotations = []int{rot}
		model := &objectPage{Boxes: map[string]searchRect{"crop": box}}
		for token := 1; token <= 4; token++ {
			model.Objects = append(model.Objects, pdfObject{Token: token, Bounds: searchRect{40, 60, 80, 100}})
		}
		v.objectProbe = objectProbeState{model: model, source: 1}
		for _, px := range []int32{600, 34133} {
			v.viewport = rect{0, 0, px, px}
			pick := textSelection{source: 1, box: "crop", point: textPoint{.15, .15}}
			v.contentMove = canvasContentMove{box: box, rotation: rot, pick: pick, bounds: []searchRect{{.1, .1, .2, .2}}, tokens: []int{1}}
			m := &v.contentMove
			idx := v.moveObjectTargets(o, pageSize{400, 400})
			if idx == nil || len(idx.points) != 5 || len(idx.edges[0]) != 2 {
				t.Fatal("filter", idx)
			}
			for _, pt := range idx.points {
				raw := pick
				raw.point = textPoint{pt.x/400 + 2/float64(px), pt.y/400 - 1/float64(px)}
				opts := o
				opts.enabled = true
				opts.omitGrid = true
				got := v.resolveMoveSnap(raw, v.viewport, opts, moveSnap{})
				if got.marker == (rect{}) || got.locks[0].line.kind != pt.kind {
					t.Fatal(rot, px, pt, got)
				}
				target := textPoint{raw.point[0] + got.correction[0], raw.point[1] + got.correction[1]}
				edit, _ := m.editAt(target)
				from := textPointToPDF(pick.point, box, rot)
				want := textPointToPDF(textPoint{pt.x / 400, pt.y / 400}, box, rot)
				for k := range from {
					if math.Abs(from[k]+edit.Delta[k]-want[k]) > 1e-8 {
						t.Fatal(edit.Delta, want)
					}
				}
			}
			for _, x := range []float64{.05, .5, .95} {
				raw := pick
				raw.point = textPoint{x + 1/float64(px), .42}
				got := v.resolveMoveSnap(raw, v.viewport, snapOptions{enabled: true, omitGrid: true, pageEdges: true, pageCentre: true}, moveSnap{})
				if got.locks[0].line.kind != snapPage || got.marks[0] == (rect{}) || math.Abs(raw.point[0]+got.correction[0]-x) > 1e-8 {
					t.Fatal(x, got)
				}
			}
		}
	}
}
