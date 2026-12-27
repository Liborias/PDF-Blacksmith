package main

import "math"

func (o snapOptions) objects() bool {
	return o.baselines || o.frames || o.needsObjectProbe()
}
func (o snapOptions) needsObjectProbe() bool {
	return o.widgets || o.dividers || o.nodes || o.gaps || o.objectEdges || o.sideCentres || o.objectCentres
}

// A text-only selection need not have populated the object cache. Read
// geometry without dispatching a selection or changing the active tool.
func (v *documentView) scheduleSnapProbe() bool {
	a, p, t := v.app, &v.objectProbe, &v.nativeText
	if a.guideGesture.view == v || v.secondary || a.busy || a.activeTab == nil || !a.activeTab.snap.enabled || !a.activeTab.snap.needsObjectProbe() || t.model == nil || t.generation != v.generation || t.source <= 0 || p.next.source != 0 || p.flight.source != 0 || p.snapFlight != 0 {
		return false
	}
	if p.model != nil && p.source == t.source && p.generation == v.generation || p.snapAttempt == t.source && p.snapGeneration == v.generation {
		return false
	}
	p.snapFlight, p.snapAttempt, p.snapGeneration = t.source, t.source, v.generation
	req := v.request("object_probe")
	req.View.Page = t.source
	v.launch(req, 0, 0, false, nil)
	return true
}

func (v *documentView) moveObjectTargets(opts snapOptions, size pageSize) *moveTargets {
	return v.collectSnapTargets(&v.contentMove, opts, size)
}

func (v *documentView) collectSnapTargets(m *canvasContentMove, opts snapOptions, size pageSize) *moveTargets {
	if !opts.objects() {
		return nil
	}
	if m.targets != nil {
		return m.targets
	}
	p := &v.objectProbe
	var model *objectPage
	switch {
	case p.source == m.pick.source && p.generation == v.generation:
		model = p.model
	case m == &v.contentMove && v.mixed.pick.sameCanvasPage(m.pick):
		model = v.mixed.objects
	case m == &v.contentMove && v.app.objects.pick.sameCanvasPage(m.pick):
		model = v.app.objects.page
	}
	if model == nil || model.Boxes[m.pick.box] != m.box || (model.Rotation+v.rotations[m.pick.source-1]+360)%360 != m.rotation {
		if !opts.baselines && !opts.frames {
			return nil
		}
		model = &objectPage{}
	}
	skip := make(map[int]bool, len(m.tokens))
	for _, token := range m.tokens {
		skip[token] = true
	}
	for item, state := range v.workingPages[m.pick.source] {
		if state&(workHidden|workLocked) != 0 {
			skip[item.object] = true
		}
	}
	idx := new(moveTargets)
	for _, obj := range model.Objects {
		if obj.Token == 0 || skip[obj.Token] || !rulerRectValid(obj.Bounds) {
			continue
		}
		b, ok := searchDisplayRect(obj.Bounds, m.box, m.rotation)
		if !ok {
			continue
		}
		frame := scaledFrame(b, size)
		if obj.Kind == "widget" {
			idx.addField(obj, opts, m.box, m.rotation, size)
			continue
		}
		if opts.nodes && obj.Outline != nil {
			for _, node := range obj.Outline.Nodes {
				xy := pdfPointToText(node, m.box, m.rotation)
				if xy[0] >= 0 && xy[0] <= 1 && xy[1] >= 0 && xy[1] <= 1 {
					pt := snapPoint{xy[0] * size.width, xy[1] * size.height, snapNode}
					idx.points = append(idx.points, pt)
					idx.remember(pt, frame)
				}
			}
		}
		idx.add(frame, opts.objectEdges, opts.sideCentres, opts.objectCentres)
	}
	if opts.baselines || opts.frames {
		v.addTextTargets(m, idx, size, skip, opts)
	}
	idx.prepare()
	m.targets = idx
	return idx
}

func (v *documentView) paintMoveTargets(dc uintptr, s moveSnap) {
	v.paintSnapDimensions(dc, s)
	for axis, r := range s.marks {
		if r == (rect{}) {
			continue
		}
		kind := s.locks[axis].line.kind
		if kind == snapPlain {
			continue
		}
		if kind == snapSide || kind == snapCentre || kind == snapNode || kind == snapGap {
			continue
		}
		n := int32(max(1, v.app.scale(1)))
		dash := 6 * n
		if kind == snapDivider {
			fillColor(dc, r, selectionColor)
			continue
		}
		if kind == snapEdge {
			dash = n
		}
		if axis == 0 {
			for y := r.top; y < r.bottom; y += dash + 3*n {
				fillColor(dc, rect{r.left, y, r.right, min(y+dash, r.bottom)}, selectionColor)
			}
		} else {
			for x := r.left; x < r.right; x += dash + 3*n {
				fillColor(dc, rect{x, r.top, min(x+dash, r.right), r.bottom}, selectionColor)
			}
		}
	}
	if s.marker != (rect{}) {
		r := s.marker
		x, y := (r.left+r.right)/2, (r.top+r.bottom)/2
		if s.locks[0].line.kind == snapNode {
			fillColor(dc, r, panelColor)
			fillColor(dc, rect{r.left + 2, r.top + 2, r.right - 2, r.bottom - 2}, selectionColor)
		} else if s.locks[0].line.kind == snapSide {
			for _, line := range []rect{{r.left, r.top, r.right, r.top + 2}, {r.left, r.bottom - 2, r.right, r.bottom}, {r.left, r.top, r.left + 2, r.bottom}, {r.right - 2, r.top, r.right, r.bottom}} {
				fillColor(dc, line, selectionColor)
			}
		} else {
			fillColor(dc, rect{x - 1, r.top, x + 1, r.bottom}, selectionColor)
			fillColor(dc, rect{r.left, y - 1, r.right, y + 1}, selectionColor)
		}
	}
}

func scaledFrame(b searchRect, size pageSize) searchRect {
	return searchRect{b[0] * size.width, b[1] * size.height, b[2] * size.width, b[3] * size.height}
}

func (v *documentView) scheduleBaselineProbe() bool {
	a, p, o := v.app, &v.nativeText, &v.objectProbe
	if a.guideGesture.view == v || v.secondary || a.busy || a.activeTab == nil || !a.activeTab.snap.enabled || (!a.activeTab.snap.baselines && !a.activeTab.snap.frames) || o.model == nil || o.source <= 0 || o.generation != v.generation || o.next.source != 0 || p.flight.source != 0 || p.snapFlight != 0 {
		return false
	}
	if p.model != nil && p.source == o.source && p.generation == v.generation || p.snapAttempt == o.source && p.snapGeneration == v.generation {
		return false
	}
	p.snapFlight, p.snapAttempt, p.snapGeneration = o.source, o.source, v.generation
	req := v.request("text_probe")
	req.View.Page = o.source
	v.launch(req, 0, 0, false, nil)
	return true
}

func (v *documentView) addTextTargets(m *canvasContentMove, idx *moveTargets, size pageSize, skip map[int]bool, opts snapOptions) {
	p := &v.nativeText
	var model *textPage
	switch {
	case p.model != nil && p.source == m.pick.source && p.generation == v.generation:
		model = p.model
	case m == &v.contentMove && v.mixed.pick.sameCanvasPage(m.pick):
		model = v.mixed.text
	case m == &v.contentMove && v.app.textTool.pick.sameCanvasPage(m.pick):
		model = v.app.textTool.model
	}
	if model == nil || model.Boxes[m.pick.box] != m.box || (model.Rotation+v.rotations[m.pick.source-1]+360)%360 != m.rotation {
		return
	}
	moving, blocked := map[int]bool{}, map[int]bool{}
	for _, part := range m.text {
		moving[part.Token] = true
	}
	for item, state := range v.workingPages[m.pick.source] {
		if state&(workHidden|workLocked) != 0 && item.text != 0 {
			blocked[item.text] = true
		}
	}
	if opts.frames {
		idx.addTextFrames(model, m.box, m.rotation, size, moving, blocked)
	}
	if !opts.baselines {
		return
	}
	for _, run := range model.Objects {
		if blocked[run.BlockToken] || blocked[run.GroupOwner] || run.GroupOwner != 0 && skip[run.GroupOwner] || run.Matrix[0] == 0 && run.Matrix[1] == 0 {
			continue
		}
		angle := run.angle()
		turn := math.Round(angle / 90)
		if math.Abs(angle-turn*90) > 0.001 {
			continue
		}
		k := 1 - (int(turn)+m.rotation/90)%2
		extent := [2]float64{size.width, size.height}[k]
		start := len(idx.bases[k])
		for _, g := range run.Glyphs {
			b, ok := searchDisplayRect(g.Bounds, m.box, m.rotation)
			if !ok {
				continue
			}
			at := pdfPointToText(run.lineOrigin(g.Origin), m.box, m.rotation)[k] * extent
			if !rulerFinite(at) || at < 0 || at > extent {
				continue
			}
			if moving[run.BlockToken] || moving[run.GroupOwner] {
				a := idx.moving[k]
				if len(a) == 0 || a[len(a)-1] != at {
					idx.moving[k] = append(a, at)
				}
				continue
			}
			frame := scaledFrame(b, size)
			if n := len(idx.bases[k]); n > start && idx.bases[k][n-1].at == at {
				t := &idx.bases[k][n-1]
				t.frame = unionPageRects(t.frame, frame)
			} else {
				idx.bases[k] = append(idx.bases[k], baselineTarget{at, frame})
			}
		}
	}
}

func (v *documentView) paintSnapDimensions(dc uintptr, s moveSnap) {
	if s.size.width <= 0 || s.size.height <= 0 {
		return
	}
	a := v.app
	clip := intersectInlineRect(v.viewport, s.page)
	pixel := func(k int, x float64) int32 {
		if k == 0 {
			return s.page.left + int32(math.Round(x*float64(s.page.right-s.page.left)/s.size.width))
		}
		return s.page.top + int32(math.Round(x*float64(s.page.bottom-s.page.top)/s.size.height))
	}
	n := int32(max(1, a.scale(1)))
	highlight := func(b searchRect) {
		if b == (searchRect{}) {
			return
		}
		l, t, r, h := pixel(0, b[0]), pixel(1, b[1]), pixel(0, b[2]), pixel(1, b[3])
		for _, strip := range []rect{{l - n, t - n, r + n, t + n}, {l - n, h - n, r + n, h + n}, {l - n, t, l + n, h}, {r - n, t, r + n, h}} {
			fillColor(dc, strip, selectionColor)
		}
	}
	for _, b := range s.refs {
		highlight(b)
	}
	var labels []rect
	for k, g := range s.gaps {
		if g == (gapPlan{}) {
			continue
		}
		for _, b := range g.refs {
			highlight(b)
		}
		cross := pixel(1-k, g.cross)
		stroke := func(x, y, r, b int32) {
			if k == 0 {
				fillColor(dc, rect{x, y, r, b}, selectionColor)
			} else {
				fillColor(dc, rect{y, x, b, r}, selectionColor)
			}
		}
		for _, span := range g.spans {
			l, r := pixel(k, span[0]), pixel(k, span[1])
			stroke(l, cross-n, r, cross+n)
			for _, x := range []int32{l, r} {
				stroke(x-n, cross-5*n, x+n, cross+5*n)
			}
		}
		unit := a.measurementUnit
		value, ok := formatMeasurementPoints(g.spans[0][1]-g.spans[0][0], unit, a.uiLocale == uiCzech)
		if !ok {
			continue
		}
		label := value + " " + unit.symbol()
		w, h := int32(a.captionWidth(label, a.normalFont)+a.scale(10)), int32(a.scale(22))
		for _, span := range g.spans {
			mid := pixel(k, (span[0]+span[1])/2)
			x, y := mid-w/2, cross-h-6*n
			if k == 1 {
				x, y = cross+6*n, mid-h/2
			}
			if k == 0 && (mid < clip.left || mid >= clip.right) || k == 1 && (mid < clip.top || mid >= clip.bottom) {
				continue
			}
			x = max(clip.left, min(x, clip.right-w))
			y = max(clip.top, min(y, clip.bottom-h))
			box := rect{x, y, x + w, y + h}
			overlap := false
			for _, prev := range labels {
				if x < prev.right && x+w > prev.left && y < prev.bottom && y+h > prev.top {
					overlap = true
				}
			}
			if overlap {
				continue
			}
			labels = append(labels, box)
			fillColor(dc, box, panelColor)
			drawText(dc, label, box, a.normalFont, textColor, 1)
		}
	}
}
