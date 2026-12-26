package main

func (o snapOptions) objects() bool { return o.objectEdges || o.sideCentres || o.objectCentres }

// A text-only selection need not have populated the object cache. Read
// geometry without dispatching a selection or changing the active tool.
func (v *documentView) scheduleSnapProbe() bool {
	a, p, t := v.app, &v.objectProbe, &v.nativeText
	if v.secondary || a.busy || a.activeTab == nil || !a.activeTab.snap.enabled || !a.activeTab.snap.objects() || t.model == nil || t.generation != v.generation || t.source <= 0 || p.next.source != 0 || p.flight.source != 0 || p.snapFlight != 0 {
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
	m := &v.contentMove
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
	case v.mixed.pick.sameCanvasPage(m.pick):
		model = v.mixed.objects
	case v.app.objects.pick.sameCanvasPage(m.pick):
		model = v.app.objects.page
	}
	if model == nil || model.Boxes[m.pick.box] != m.box || (model.Rotation+v.rotations[m.pick.source-1]+360)%360 != m.rotation {
		return nil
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
		idx.add(searchRect{b[0] * size.width, b[1] * size.height, b[2] * size.width, b[3] * size.height}, opts.objectEdges, opts.sideCentres, opts.objectCentres)
	}
	idx.prepare()
	m.targets = idx
	return idx
}

func (v *documentView) paintMoveTargets(dc uintptr, s moveSnap) {
	for axis, r := range s.marks {
		if r == (rect{}) {
			continue
		}
		kind := s.locks[axis].line.kind
		if kind == snapPlain {
			fillColor(dc, r, selectionColor)
			continue
		}
		if kind == snapSide || kind == snapCentre {
			continue
		}
		n := int32(max(1, v.app.scale(1)))
		dash := 6 * n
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
		if s.locks[0].line.kind == snapSide {
			for _, line := range []rect{{r.left, r.top, r.right, r.top + 2}, {r.left, r.bottom - 2, r.right, r.bottom}, {r.left, r.top, r.left + 2, r.bottom}, {r.right - 2, r.top, r.right, r.bottom}} {
				fillColor(dc, line, selectionColor)
			}
		} else {
			fillColor(dc, rect{x - 1, r.top, x + 1, r.bottom}, selectionColor)
			fillColor(dc, rect{r.left, y - 1, r.right, y + 1}, selectionColor)
		}
	}
}
