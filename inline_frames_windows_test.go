package main

import (
	"math"
	"testing"
)

func TestInlineMagnetFrames(t *testing.T) {
	h := newTestRichEdit(t)
	previous := window
	defer func() { window = previous }()
	box := searchRect{20, 30, 220, 230}
	boxes := map[string]searchRect{"crop": box}
	for _, rot := range []int{0, 90, 180, 270} {
		for _, px := range []int32{600, 34133} {
			tab := &documentTab{}
			a := &app{dpi: 96, window: h, activeTab: tab, thumbnailSwitchDepth: 1, mode: idObjectsTab}
			window = a
			v := &documentView{app: a, viewport: rect{0, 0, px, px}}
			a.view = v
			v.order = []int{1}
			v.rotations = []int{rot}
			v.sizes = []map[string][2]float64{{"crop": {400, 400}}}
			v.objectProbe = objectProbeState{source: 1, model: &objectPage{Boxes: boxes, Objects: []pdfObject{
				{Token: -1, Kind: "widget", Bounds: searchRect{0, 110, 160, 150}, CombCells: 4},
				{Token: -2, Kind: "widget", Bounds: searchRect{45, 50, 80, 70}, CombCells: 4},
			}}}
			v.workingPages = map[int]map[inventoryTarget]workingItemState{1: {{object: -2}: workLocked}}
			block := storedTextBlock{ID: 1, Origin: textPoint{60, 195}, Width: 80, FixedWidth: true}
			v.nativeText = textProbeState{source: 1, model: &textPage{Boxes: boxes, Objects: []textRun{
				{BlockToken: 5, Block: &block, Glyphs: []textGlyph{{Bounds: searchRect{65, 170, 75, 189}}}},
				{BlockToken: 6, Block: &block, Glyphs: []textGlyph{{Bounds: searchRect{65, 165, 80, 172}}}},
			}}}
			pick := textSelection{source: 1, box: "crop", point: textPoint{.5, .5}}
			reset := func() {
				v.contentMove = canvasContentMove{box: box, rotation: rot, pick: pick, bounds: []searchRect{{.48, .48, .52, .52}}, tokens: []int{1}}
			}
			k := rot / 90 % 2
			for _, tc := range []struct {
				id    int
				kind  snapKind
				x     float64
				count int
			}{
				{idFrameSnap, snapFrame, 140, 2}, {idWidgetSnap, snapWidget, 160, 1}, {idDividerSnap, snapDivider, 40, 3},
			} {
				tab.snap = snapOptions{}
				a.magnetCommand(tc.id)
				reset()
				o := tab.snap
				idx := v.moveObjectTargets(o, pageSize{400, 400})
				if idx == nil || len(idx.special[k]) != tc.count {
					t.Fatal(rot, tc, idx)
				}
				target := textPoint{tc.x, 130}
				raw := pick
				raw.point = pdfPointToText(target, box, rot)
				raw.point[k] += 2 / float64(px)
				s := v.resolveMoveSnap(raw, v.viewport, o, moveSnap{})
				if s.locks[k].line.kind != tc.kind || s.refs[k] == (searchRect{}) || math.Abs(s.correction[k]+2/float64(px)) > 1e-8 {
					t.Fatal(rot, px, tc, s)
				}
				raw.point[k] += s.correction[k]
				edit, _ := v.contentMove.editAt(raw.point)
				if math.Abs(edit.Delta[0]+120-tc.x) > 1e-8 || math.Abs(edit.Delta[1]) > 1e-8 {
					t.Fatal(rot, px, tc, edit.Delta)
				}
				v.contentMove.snap = s
				if !a.cancelCanvasSelections() || v.contentMove.snap.active() || len(v.history) != 0 || v.draft != "" {
					t.Fatal("cancel")
				}
			}
			reset()
			v.contentMove.text = []glyphSelection{{Token: 6}}
			v.contentMove.tokens = []int{-1}
			o := snapOptions{enabled: true, frames: true, widgets: true, dividers: true, objectEdges: true}
			idx := v.moveObjectTargets(o, pageSize{400, 400})
			if len(idx.special[0])+len(idx.special[1])+len(idx.edges[0]) != 0 {
				t.Fatal("self or locked target")
			}
			reset()
			idx = v.moveObjectTargets(snapOptions{objectEdges: true}, pageSize{400, 400})
			if len(idx.edges[0]) != 0 {
				t.Fatal("widget leaked through object edges")
			}
			v.secondary = true
			tab.snap = o
			v.updateMoveSnap(true, point{})
			if v.contentMove.snap.active() || v.scheduleSnapProbe() || v.scheduleBaselineProbe() {
				t.Fatal("secondary view")
			}
		}
	}
}

// A snapped drag is still a page-local object edit. Exercise the actual
// undo path with a completed draft and a pending highlight, without a renderer.
func TestInlineMagnetDraftUndo(t *testing.T) {
	h := newTestRichEdit(t)
	previous := window
	defer func() { window = previous }()
	tab := &documentTab{button: h, snap: snapOptions{enabled: true, widgets: true, omitGrid: true, omitGuides: true}}
	a := &app{dpi: 96, window: h, activeTab: tab, thumbnailSwitchDepth: 1, mode: idObjectsTab, documentTools: true}
	window = a
	v := &documentView{app: a, viewport: rect{0, 0, 600, 600}}
	a.view = v
	v.path = "source.pdf"
	v.order = []int{1}
	v.rotations = []int{0}
	v.sizes = []map[string][2]float64{{"crop": {200, 200}}}
	a.scrollPanes = map[uintptr]*scrollPane{0: {}} // Hidden search controls share the null handle.
	base := v.documentContent
	v.draft = "moved.pdf"
	v.history = []pageEdit{{draftBase: &base, draftAction: "object_edit", changedPages: []int{1}}}
	v.contentMove = canvasContentMove{pick: textSelection{source: 1, box: "crop"}, dropped: true, snap: moveSnap{locks: [2]snapLock{{line: snapLine{kind: snapWidget}, active: true}}}}
	v.undo()
	if !v.isVersion(base) || v.contentMove.snap.active() || len(v.history) != 0 || len(tab.redo) != 1 || tab.redo[0].draft != "moved.pdf" || !tab.snap.widgets {
		t.Fatal("draft undo")
	}
}
