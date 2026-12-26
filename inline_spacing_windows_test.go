package main

import (
	"math"
	"testing"
)

func TestInlineMagnetDimensions(t *testing.T) {
	a := &app{dpi: 96, activeTab: &documentTab{}}
	v := &documentView{app: a}
	a.view = v
	v.order = []int{1}
	for _, id := range []int{idBaselineSnap, idNodeSnap, idGapSnap} {
		a.command(id, 0)
	}
	if o := a.activeTab.snap; !o.baselines || !o.nodes || !o.gaps || !o.enabled {
		t.Fatal(o)
	}
	box := searchRect{0, 0, 200, 200}
	boxes := map[string]searchRect{"crop": box}
	v.sizes = []map[string][2]float64{{"crop": {200, 200}}}
	pick := textSelection{source: 1, box: "crop", point: textPoint{.25, .25}}
	v.objectProbe = objectProbeState{source: 1, model: &objectPage{Boxes: boxes, Objects: []pdfObject{
		{Token: 1, Bounds: searchRect{10, 140, 30, 160}, Outline: &objectOutline{Nodes: []textPoint{{20, 150}, {-1, 150}}}},
		{Token: 2, Bounds: searchRect{70, 140, 100, 160}},
	}}}
	run := func(token int, y float64) textRun {
		return textRun{BlockToken: token, Matrix: [6]float64{1, 0, 0, 1}, BaselineShift: 2, Glyphs: []textGlyph{{Origin: textPoint{50, y + 2}, Bounds: searchRect{40, y - 4, 60, y + 8}}}}
	}
	v.nativeText = textProbeState{source: 1, model: &textPage{Boxes: boxes, Objects: []textRun{run(3, 150), run(4, 120), run(5, 135)}}}
	v.workingPages = map[int]map[inventoryTarget]workingItemState{1: {{text: 5}: workLocked}}
	for _, rot := range []int{0, 90, 180, 270} {
		v.rotations = []int{rot}
		for _, px := range []int32{600, 34133} {
			v.viewport = rect{0, 0, px, px}
			reset := func() {
				v.contentMove = canvasContentMove{box: box, rotation: rot, pick: pick, bounds: []searchRect{{.2, .2, .3, .3}}}
			}
			reset()
			raw := pick
			node := pdfPointToText(textPoint{20, 150}, box, rot)
			raw.point = node
			raw.point[0] += 2 / float64(px)
			got := v.resolveMoveSnap(raw, v.viewport, snapOptions{enabled: true, omitGrid: true, nodes: true}, moveSnap{})
			if got.marker == (rect{}) || got.refs[0] == (searchRect{}) || len(v.contentMove.targets.points) != 1 || math.Abs(got.correction[0]+2/float64(px)) > 1e-8 {
				t.Fatal(rot, px, got)
			}
			reset()
			k := rot / 90 % 2
			raw.point = pdfPointToText(textPoint{50, 150}, box, rot)
			raw.point[k] += 1 / float64(px)
			got = v.resolveMoveSnap(raw, v.viewport, snapOptions{enabled: true, omitGrid: true, gaps: true}, moveSnap{})
			g := got.gaps[k]
			if got.locks[k].line.kind != snapGap || math.Abs(g.spans[0][1]-g.spans[0][0]-10) > 1e-8 || math.Abs(got.correction[k]+1/float64(px)) > 1e-8 {
				t.Fatal(rot, px, got)
			}
			reset()
			// A node at the exact centre must keep the equal-gap overlay.
			idx := v.moveObjectTargets(snapOptions{nodes: true, gaps: true}, pageSize{200, 200})
			xy := pdfPointToText(textPoint{50, 150}, box, rot)
			idx.points = append(idx.points, snapPoint{xy[0] * 200, xy[1] * 200, snapNode})
			idx.prepare()
			got = v.resolveMoveSnap(raw, v.viewport, snapOptions{enabled: true, omitGrid: true, gaps: true, nodes: true}, moveSnap{})
			if got.marker == (rect{}) || got.gaps[k] == (gapPlan{}) {
				t.Fatal("missing coincident dimensions", got)
			}
			reset()
			v.contentMove.text = []glyphSelection{{Token: 3, Glyphs: []int{0}}}
			k = 1 - k
			raw = pick
			raw.point[k] += pdfPointToText(textPoint{50, 120}, box, rot)[k] - pdfPointToText(textPoint{50, 150}, box, rot)[k] + 1/float64(px)
			got = v.resolveMoveSnap(raw, v.viewport, snapOptions{enabled: true, omitGrid: true, baselines: true}, moveSnap{})
			if len(v.contentMove.targets.bases[k]) != 1 || got.locks[k].line.kind != snapBaseline || got.refs[k] == (searchRect{}) || math.Abs(got.correction[k]+1/float64(px)) > 1e-8 {
				t.Fatal(rot, px, got)
			}
		}
	}
}
