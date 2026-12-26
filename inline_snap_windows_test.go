package main

import (
	"math"
	"testing"
)

func TestInlineMagnetCommands(t *testing.T) {
	a := &app{activeTab: &documentTab{}, view: &documentView{}}
	a.view.order = []int{1}
	first := a.activeTab
	for _, id := range []int{idMagnet, idMagnetGrid, idMagnet, idMagnet} {
		a.command(id, 0)
	}
	if !first.snap.enabled || !first.snap.omitGrid || first.snap.omitGuides || first.gridVisible {
		t.Fatal(first.snap)
	}
	a.activeTab = &documentTab{}
	a.command(idMagnetGuides, 0)
	if !a.activeTab.snap.enabled || a.activeTab.snap.omitGuides || !a.activeTab.snap.omitGrid || first.snap.omitGuides {
		t.Fatal("cross-tab state")
	}
	for _, locale := range []uiLocale{uiEnglish, uiCzech} {
		for _, k := range []uiMessage{uiMagnetTitle, uiMagnetToggle, "win32.snap.grid", "win32.snap.guides", "win32.snap.help", "ui.zapnout.prichytavani.fe110549c2"} {
			if locale.text(k) == "" {
				t.Fatal(k)
			}
		}
	}
}

func TestInlineMagnetMove(t *testing.T) {
	h := newTestRichEdit(t)
	previous := window
	defer func() { window = previous }()
	for _, rot := range []int{0, 90, 180, 270} {
		for _, px := range []int32{600, 34133} {
			tab := &documentTab{snap: snapOptions{enabled: true, omitGrid: true}}
			a := &app{window: h, activeTab: tab, dpi: 96, mode: idObjectsTab, thumbnailSwitchDepth: 1}
			window = a
			v := &documentView{app: a, viewport: rect{0, 0, 800, 600}}
			a.view = v
			box := searchRect{20, 30, 220, 230}
			v.order = []int{1}
			v.sizes = []map[string][2]float64{{"crop": {400, 400}}}
			v.rotations = []int{rot}
			v.geometry = []readerPageGeometry{{userUnit: 2}}
			v.geometry[0].boxes[1] = readerGeometryBox{bounds: box, valid: true}
			v.spread = layoutPage(pageSize{400, 400}, 0, float64(px)/400, 0)
			v.scrollX, v.scrollY = float64(px*3/8-300), float64(px*3/8-240)
			page, _ := v.textSheetAt(0, 0, 1)
			// Snap the top-left corner to two raw PDF guides, including a nonzero CropBox.
			q := textPointToPDF(textPoint{.325, .325}, box, rot)
			v.guides.add(1, guidePDFX, q[0])
			v.guides.add(1, guidePDFY, q[1])
			v.guides.add(2, guidePDFX, q[0]+1)
			m := &v.contentMove
			*m = canvasContentMove{box: box, rotation: rot, bounds: []searchRect{{.2, .2, .3, .3}}, tokens: []int{1}, pick: textSelection{source: 1, box: "crop", point: textPoint{.25, .25}}, start: point{80, 70}, end: point{302, 242}}
			v.updateMoveSnap(true, m.start)
			if !m.snap.locks[0].active || !m.snap.locks[1].active {
				t.Fatalf("rotation %d width %d: %+v", rot, px, m.snap)
			}
			preview, _ := m.editAt(v.canvasMoveTarget(m.end).point)
			v.updateMoveSnap(true, m.end)
			commit, _ := m.editAt(v.canvasMoveTarget(m.end).point)
			from := textPointToPDF(textPoint{.2, .2}, box, rot)
			for i := range q {
				if math.Abs(from[i]+commit.Delta[i]-q[i]) > 1e-8 || preview.Delta != commit.Delta {
					t.Fatal(rot, px, preview.Delta, commit.Delta)
				}
			}
			raw := v.textAt(m.end.x, m.end.y)
			v.guides.guides[0].Locked = true
			v.guides.guides[1].Locked = true
			if v.resolveMoveSnap(raw, page, tab.snap, m.snap).active() {
				t.Fatal("ineligible guides retained")
			}
			v.guides.guides[0].Locked = false
			v.guides.guides[1].Locked = false
			if v.resolveMoveSnap(raw, page, snapOptions{}, m.snap).active() {
				t.Fatal("off")
			}
			m.resize.handle = cropHandle{1, 1}
			if v.resolveMoveSnap(raw, page, tab.snap, m.snap).active() {
				t.Fatal("resize")
			}
			m.resize.handle = cropHandle{}
			m.skew = true
			if v.resolveMoveSnap(raw, page, tab.snap, m.snap).active() {
				t.Fatal("skew")
			}
			m.skew = false
			if !v.cancelCanvasContentMove() || v.contentMove.snap.active() || len(v.history) != 0 || v.draft != "" {
				t.Fatal("cancel")
			}
		}
	}
}

func TestInlineSnapAdaptiveGrid(t *testing.T) {
	for _, unit := range measurementUnitChoices() {
		for _, width := range []int32{100, 1100, 34133} {
			count := 0
			visitAdaptiveLayoutGridLines(0, width, 0, width, 400, 5, unit, func(pos int32, _ layoutGridTier) {
				at := float64(pos) * 400 / float64(width)
				anchors := [3]float64{at, at, at}
				tol := 4. * 400 / float64(width)
				delta, lock := snapAxis(anchors, snapGridLines(anchors, 400, float64(width), 5, tol, unit), tol, snapLock{})
				if !lock.active || math.Abs(delta)*float64(width)/400 > .50001 {
					t.Fatal(unit, width, pos, delta)
				}
				count++
			})
			if count == 0 {
				t.Fatal("missing grid", unit, width)
			}
		}
	}
}

func TestInlineMagnetCombined(t *testing.T) {
	a := &app{dpi: 96, activeTab: &documentTab{}, measurementUnit: measurePoint}
	v := &documentView{app: a, viewport: rect{0, 0, 800, 600}}
	a.view = v
	v.order = []int{1}
	v.rotations = []int{0}
	v.sizes = []map[string][2]float64{{"crop": {400, 300}}}
	v.geometry = []readerPageGeometry{{userUnit: 1}}
	box := searchRect{0, 0, 400, 300}
	v.geometry[0].boxes[1] = readerGeometryBox{bounds: box, valid: true}
	v.guides.add(1, guidePDFX, 101)
	v.contentMove = canvasContentMove{box: box, bounds: []searchRect{{.20, .20, .25, .30}}, pick: textSelection{source: 1, box: "crop", point: textPoint{.22, .25}}}
	// Top-left at (102, 85) pt. X is near guide 101, Y near grid 84.
	raw := v.contentMove.pick
	raw.point = textPoint{110. / 400, 100. / 300}
	both := v.resolveMoveSnap(raw, v.viewport, snapOptions{enabled: true}, moveSnap{})
	if !both.locks[0].line.guide || math.Abs(both.locks[0].line.at-101) > 1e-8 || !both.locks[1].active || both.locks[1].line.guide || both.locks[1].line.at != 84 {
		t.Fatal(both)
	}
	v.guides.hidden = true
	grid := v.resolveMoveSnap(raw, v.viewport, snapOptions{enabled: true}, both)
	if !grid.locks[1].active || !grid.locks[0].line.guide || grid.marks != ([2]rect{}) || !v.guides.hidden {
		t.Fatal("hidden guides", grid)
	}
	v.guides.hidden = false
	v.guides.locked = true
	if v.resolveMoveSnap(raw, v.viewport, snapOptions{enabled: true, omitGrid: true}, both).active() {
		t.Fatal("locked guides")
	}
	raw.source = 2
	if v.resolveMoveSnap(raw, v.viewport, snapOptions{enabled: true}, both).active() {
		t.Fatal("page changed")
	}
}

func TestInlineMagnetMenuCombinations(t *testing.T) {
	a := &app{dpi: 96, activeTab: &documentTab{}, view: &documentView{}, uiLocale: uiCzech}
	a.view.order = []int{1}
	if uiCzech.text(uiMagnetMenu) != "Přichytávání" || uiEnglish.text(uiMagnetMenu) != "Snapping" {
		t.Fatal("menu translation")
	}
	const count = len(magnetKeys) - 1
	// Visit every subset, changing one checkbox at a time, then return to none.
	prev := 0
	for i := 0; i <= 1<<count; i++ {
		mask := (i ^ (i >> 1)) & ((1 << count) - 1)
		if i == 1<<count {
			mask = 0
		}
		for bit := 0; bit < count; bit++ {
			if (mask^prev)&(1<<bit) != 0 {
				a.magnetCommand(idMagnetGrid + bit)
			}
		}
		prev = mask
		opts := a.activeTab.snap
		items := a.magnetMenuItems(opts)
		if opts.enabled != (mask != 0) || len(items) != count+1 || items[0].label != "Přichytávání" {
			t.Fatal(i, opts, items)
		}
		for bit, item := range items[1:] {
			if !item.checkbox || item.label == "" || item.checked != (mask&(1<<bit) != 0) {
				t.Fatal(i, bit, item)
			}
		}
		if mask != 0 {
			a.magnetCommand(idMagnet)
			if a.activeTab.snap.checks() != ([len(magnetKeys)]bool{}) {
				t.Fatal("paused")
			}
			a.magnetCommand(idMagnet)
			if a.activeTab.snap != opts {
				t.Fatal("restore", mask)
			}
		}
	}
	a.magnetCommand(idMagnet)
	if !a.activeTab.snap.enabled || a.activeTab.snap.omitGrid || a.activeTab.snap.omitGuides {
		t.Fatal("default targets")
	}
	a.magnetCommand(idMagnet)
	a.magnetCommand(idGapSnap)
	if a.activeTab.snap != (snapOptions{enabled: true, omitGrid: true, omitGuides: true, gaps: true}) {
		t.Fatal("explicit selection")
	}
}
