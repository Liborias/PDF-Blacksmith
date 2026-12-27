package main

import "math"

// A guide constrains only one displayed coordinate. Cache the projections
// for this gesture, independently of any selected or moving PDF content.
type guideSnapSession struct {
	cursor                         textPoint
	lock                           snapLock
	feedback                       moveSnap
	index                          *moveTargets
	opts                           snapOptions
	objectRequested, textRequested bool
}

func (g *nativeGuideGesture) screenPage() rect {
	b := g.page.bounds
	return rect{int32(b[0]), int32(b[1]), int32(b[2]), int32(b[3])}
}

func (g *nativeGuideGesture) guideTargets(o snapOptions) *moveTargets {
	if !o.objects() {
		return nil
	}
	if g.snap.index != nil && g.snap.opts == o {
		return g.snap.index
	}
	v := g.view
	m := canvasContentMove{pick: textSelection{source: g.drag.source, box: v.box(), generation: g.generation}, box: g.page.box, rotation: g.page.rotation}
	idx := v.collectSnapTargets(&m, o, g.page.size)
	if idx == nil {
		idx = &moveTargets{}
	}
	// Point targets project onto the normal of the moving guide.
	for _, p := range idx.points {
		for k, at := range (textPoint{p.x, p.y}) {
			idx.special[k] = append(idx.special[k], frameTarget{snapLine{at: at, kind: p.kind}, idx.refs[p]})
		}
	}
	idx.prepare()
	g.snap.index, g.snap.opts = idx, o
	return idx
}

func (g *nativeGuideGesture) updatePreview(cursor textPoint, inside bool) {
	s := &g.snap
	old := s.lock
	s.cursor, s.feedback, s.lock = cursor, moveSnap{}, snapLock{}
	g.preview, g.hasPreview = layoutGuide{}, false
	if !inside {
		return
	}
	v, p := g.view, g.page
	g.preview, g.hasPreview = g.drag.preview(&v.guides, g.drag.source, p, cursor)
	if !g.hasPreview || g.tab == nil || !g.tab.snap.enabled {
		return
	}
	o := g.tab.snap
	axis, at, ok := guidePanelPhysicalCoordinate(g.preview, p)
	q, valid := p.screenToPhysical(cursor)
	if !ok || !valid {
		return
	}
	k := int(axis)
	extent := textPoint{p.size.width, p.size.height}[k]
	pixels := p.bounds[k+2] - p.bounds[k]
	tol := float64(max(2, v.app.scale(4))) * extent / pixels
	anchors := [3]float64{at, at, at}
	var lines []snapLine
	if !o.omitGrid {
		lines = snapGridLines(anchors, extent, pixels, float64(v.app.scale(5)), tol, v.app.measurementUnit)
	}
	if !o.omitGuides {
		for _, other := range v.guides.guides {
			if other.ID == g.drag.original.ID || other.Source != g.drag.source || other.Axis != g.drag.axis || !v.guides.editable(other) {
				continue
			}
			if _, x, ok := guidePanelPhysicalCoordinate(other, p); ok {
				lines = append(lines, snapLine{at: x, guide: true})
			}
		}
	}
	if o.pageEdges {
		lines = append(lines, snapLine{kind: snapPage}, snapLine{kind: snapPage, at: extent})
	}
	if o.pageCentre {
		lines = append(lines, snapLine{kind: snapPage, at: extent / 2})
	}
	idx := g.guideTargets(o)
	lines = idx.nearby(k, anchors, 1.5*tol, lines)
	var all [2][3]float64
	cross := q[1-k]
	all[k], all[1-k] = anchors, [3]float64{cross - tol, cross, cross + tol}
	var special, base, gap snapLock
	var frame, text searchRect
	var plan gapPlan
	if idx != nil {
		_, special, frame = idx.frameLock(k, all, tol, old)
		_, base, text = idx.baseline(k, all, 0, tol, old)
		if o.gaps {
			_, gap, plan = idx.equalGap(k, all, tol, old)
		}
		for _, c := range []snapLock{special, base, gap} {
			if c.active {
				lines = append(lines, c.line)
			}
		}
	}
	clip := intersectInlineRect(v.viewport, g.screenPage())
	low, high := clip.left, clip.right
	if k == 1 {
		low, high = clip.top, clip.bottom
	}
	visible := lines[:0]
	for _, l := range lines {
		x := p.bounds[k] + math.Round(l.at*pixels/extent)
		if l.at >= 0 && l.at <= extent && x >= float64(low) && x <= float64(high) && (x < float64(high) || l.at == extent) {
			visible = append(visible, l)
		}
	}
	_, lock := snapAxis(anchors, visible, tol, old)
	if !lock.active {
		return
	}
	s.lock = lock
	s.feedback.page, s.feedback.size = g.screenPage(), p.size
	switch lock.line.kind {
	case snapGap:
		s.feedback.gaps[k] = plan
	case snapBaseline:
		s.feedback.refs[k] = text
	case snapEdge:
		s.feedback.refs[k] = idx.edgeFrame(k, lock.line.at, cross)
	case snapPage, snapPlain:
	default:
		s.feedback.refs[k] = frame
	}
	q[k] = lock.line.at
	if pixel, ok := p.physicalToScreen(q); ok {
		if coordinate, ok := guideCoordinateAt(p, g.drag.axis, pixel); ok {
			g.preview.Coordinate = coordinate
		}
	}
}

func (g *nativeGuideGesture) finishPreview(cursor textPoint) (layoutGuideID, bool) {
	d, state := g.drag, &g.view.guides
	if !g.hasPreview || cursor != g.snap.cursor {
		return 0, false
	}
	if _, ok := d.preview(state, d.source, g.page, cursor); !ok {
		return 0, false
	}
	if !d.create && !d.duplicate && g.preview.Coordinate == d.original.Coordinate {
		return d.original.ID, true
	}
	return d.commitPreview(state, d.source, g.preview)
}

// A guide can be the first interaction on a page. Use the existing
// read-only probes, without changing the selection or switching tools.
func (v *documentView) scheduleGuideProbe() bool {
	g := &v.app.guideGesture
	if g.view != v || !v.app.guideOwnerValid(*g) || v.app.busy || !g.tab.snap.enabled {
		return false
	}
	o, t, n := &v.objectProbe, &v.nativeText, g.drag.source
	opts := g.tab.snap
	if o.next.source != 0 || t.next.source != 0 || o.flight.source != 0 || t.flight.source != 0 || o.snapFlight != 0 || t.snapFlight != 0 {
		return false
	}
	action := ""
	if opts.needsObjectProbe() && !g.snap.objectRequested && (o.source != n || o.model == nil || o.generation != v.generation) {
		g.snap.objectRequested = true
		o.snapFlight, o.snapAttempt, o.snapGeneration = n, n, v.generation
		action = "object_probe"
	} else if (opts.frames || opts.baselines) && !g.snap.textRequested && (t.source != n || t.model == nil || t.generation != v.generation) {
		g.snap.textRequested = true
		t.snapFlight, t.snapAttempt, t.snapGeneration = n, n, v.generation
		action = "text_probe"
	}
	if action == "" {
		return false
	}
	req := v.request(action)
	req.View.Page = n
	v.launch(req, 0, 0, false, nil)
	return true
}

func (v *documentView) refreshGuideSnap() {
	g := &v.app.guideGesture
	if g.view != v || !v.app.guideOwnerValid(*g) {
		return
	}
	g.snap.index = nil
	if g.hasPreview {
		g.updatePreview(g.snap.cursor, true)
		v.invalidateOverlay(v.viewport)
	}
}
