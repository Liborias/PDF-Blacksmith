package main

import "math"

// Keep the mouse position raw for hit testing, drag thresholds and cancellation.
// Preview and commit use the same subpixel correction in page coordinates.
type moveSnap struct {
	page       rect
	size       pageSize
	refs       [2]searchRect
	gaps       [2]gapPlan
	marker     rect
	locks      [2]snapLock
	correction textPoint
	marks      [2]rect
	pixels     point
}

func (s moveSnap) active() bool { return s.locks[0].active || s.locks[1].active }

func snapGridLines(anchors [3]float64, extent, pixels, gap, tolerance float64, unit measurementUnit) []snapLine {
	_, _, _, pitch := adaptiveGridPitch(pixels, extent, gap, unit)
	if !rulerFinite(pitch) || pitch <= 0 {
		return nil
	}
	step := pitch * extent / pixels
	if !rulerFinite(step) || step <= 0 || !rulerFinite(tolerance) {
		return nil
	}
	var lines []snapLine
	for _, at := range anchors {
		// Include neighbours inside the release radius. Never enumerate a whole page.
		first := max(1, math.Ceil((at-1.5*tolerance)/step))
		last := min(math.Ceil(pixels/pitch), math.Floor((at+1.5*tolerance)/step))
		for n := first; n <= last && n*step < extent; n++ {
			if math.Round(n*pitch) < pixels {
				lines = append(lines, snapLine{at: n * step})
			}
		}
	}
	return lines
}

func (v *documentView) resolveMoveSnap(raw textSelection, page rect, opts snapOptions, previous moveSnap) moveSnap {
	m := &v.contentMove
	var result moveSnap
	if !opts.enabled || !raw.sameCanvasPage(m.pick) || m.skew || m.resize.active() || m.rotate != nil || raw.source > len(v.sizes) || raw.source < 1 || raw.source > len(v.rotations) {
		return result
	}
	var frame searchRect
	for _, b := range m.bounds {
		frame = unionPageRects(frame, b)
	}
	if !rulerRectValid(frame) {
		return result
	}
	bounds := searchRect{float64(page.left), float64(page.top), float64(page.right), float64(page.bottom)}
	size := v.pageDimensions(raw.source, raw.box)
	if !rulerRectValid(bounds) || size.width <= 0 || size.height <= 0 {
		return result
	}
	var lines [2][]snapLine
	if !opts.omitGuides && !v.guides.locked {
		b, u, rotation, valid := readerGeometryForPage(v.geometry, raw.source, raw.box)
		p, ok := newLayoutRulerPageWithUnit(bounds, searchRect(b.bounds), rotation+v.rotations[raw.source-1], u)
		if valid && ok && p.size == size && p.rotation == m.rotation && p.box == m.box {
			for _, g := range v.guides.guides {
				if g.Source != raw.source || !v.guides.editable(g) {
					continue
				}
				axis, at, ok := guidePanelPhysicalCoordinate(g, p)
				if ok {
					lines[axis] = append(lines[axis], snapLine{at: at, guide: true})
				}
			}
		}
	}
	clip := intersectInlineRect(page, v.viewport)
	idx := v.moveObjectTargets(opts, size)
	var all [2][3]float64
	var tol [2]float64
	for axis, extent := range []float64{size.width, size.height} {
		pixels := bounds[axis+2] - bounds[axis]
		shift := raw.point[axis] - m.pick.point[axis]
		lo, hi := (frame[axis]+shift)*extent, (frame[axis+2]+shift)*extent
		anchors := [3]float64{lo, (lo + hi) / 2, hi}
		tolerance := float64(max(2, v.app.scale(4))) * extent / pixels
		if !opts.omitGrid {
			for _, line := range snapGridLines(anchors, extent, pixels, float64(v.app.scale(5)), tolerance, v.app.measurementUnit) {
				pos := int32(bounds[axis] + math.Round(line.at*pixels/extent))
				if axis == 0 && pos >= clip.left && pos < clip.right || axis == 1 && pos >= clip.top && pos < clip.bottom {
					lines[axis] = append(lines[axis], line)
				}
			}
		}
		all[axis], tol[axis] = anchors, tolerance
		if opts.pageEdges {
			lines[axis] = append(lines[axis], snapLine{at: 0, kind: snapPage}, snapLine{at: extent, kind: snapPage})
		}
		if opts.pageCentre {
			lines[axis] = append(lines[axis], snapLine{at: extent / 2, kind: snapPage})
		}
		lines[axis] = idx.nearby(axis, anchors, 1.5*tolerance, lines[axis])
	}
	pair := idx.pointLock(all, tol, previous.locks)
	for axis, extent := range []float64{size.width, size.height} {
		pixels := bounds[axis+2] - bounds[axis]
		delta, lock := snapAxis(all[axis], lines[axis], tol[axis], previous.locks[axis])
		if idx != nil && !pair[axis].active {
			prefer := func(d float64, c snapLock) bool {
				return c.active && (!lock.active || c == previous.locks[axis] || lock != previous.locks[axis] && (math.Abs(d) < math.Abs(delta) || math.Abs(d) == math.Abs(delta) && !lock.line.guide))
			}
			d, c, b := idx.frameLock(axis, all, tol[axis], previous.locks[axis])
			if prefer(d, c) {
				delta, lock, result.refs[axis] = d, c, b
			}
			if opts.baselines {
				d, c, b := idx.baseline(axis, all, (raw.point[axis]-m.pick.point[axis])*extent, tol[axis], previous.locks[axis])
				if prefer(d, c) {
					delta, lock, result.refs[axis] = d, c, b
				}
			}
			if opts.gaps {
				d, c, _ := idx.equalGap(axis, all, tol[axis], previous.locks[axis])
				if prefer(d, c) {
					delta, lock = d, c
					result.refs[axis] = searchRect{}
				}
			}
			if lock.line.kind == snapEdge {
				result.refs[axis] = idx.edgeFrame(axis, lock.line.at, all[1-axis][1])
			}
		}
		if pair[axis].active {
			lock = pair[axis]
			delta = lock.line.at - all[axis][lock.anchor]
		}
		if !lock.active {
			continue
		}
		result.locks[axis] = lock
		result.correction[axis] = delta / extent
		offset := int32(math.Round(delta * pixels / extent))
		coord := int32(bounds[axis] + math.Round(lock.line.at*pixels/extent))
		if coord == int32(bounds[axis+2]) {
			coord--
		}
		if axis == 0 {
			result.pixels.x = offset
			if coord >= clip.left && coord < clip.right {
				result.marks[axis] = rect{coord, clip.top, coord + 1, clip.bottom}
			}
		} else {
			result.pixels.y = offset
			if coord >= clip.top && coord < clip.bottom {
				result.marks[axis] = rect{clip.left, coord, clip.right, coord + 1}
			}
		}
	}
	// The grid and coloured guides already show the target.
	for axis, lock := range result.locks {
		if lock.line.kind == snapPlain {
			result.marks[axis] = rect{}
		}
	}
	if result.active() {
		result.page, result.size = page, size
		// Dimension the final position, even when a coincident point or guide won.
		if opts.gaps && idx != nil {
			for k, extent := range [2]float64{size.width, size.height} {
				for i := range all[k] {
					all[k][i] += result.correction[k] * extent
				}
			}
			for k := range all {
				_, _, result.gaps[k] = idx.equalGap(k, all, 1e-8, snapLock{})
			}
		}
	}
	if pair[0].active {
		result.refs[0] = idx.refs[snapPoint{pair[0].line.at, pair[1].line.at, pair[0].line.kind}]
	}
	if pair[0].active && result.marks[0] != (rect{}) && result.marks[1] != (rect{}) {
		x, y := result.marks[0].left, result.marks[1].top
		r := int32(max(4, v.app.scale(5)))
		result.marker = rect{x - r, y - r, x + r + 1, y + r + 1}
	}
	return result
}

func (v *documentView) invalidateSnap(s moveSnap) {
	if s.refs != ([2]searchRect{}) || s.gaps != ([2]gapPlan{}) {
		v.invalidateOverlay(v.viewport)
		return
	}
	if s.marker != (rect{}) {
		v.invalidateOverlay(s.marker)
		return
	}
	for _, r := range s.marks {
		if r != (rect{}) {
			v.invalidateOverlay(r)
		}
	}
}
func (v *documentView) updateMoveSnap(dragged bool, previous point) {
	m := &v.contentMove
	old := m.snap
	var next moveSnap
	if tab := v.app.activeTab; dragged && tab != nil && tab.snap.enabled && !v.secondary && !m.skew && m.rotate == nil && !m.resize.active() {
		raw := v.textAt(m.end.x, m.end.y)
		if page, source := v.textSheetAt(0, 0, m.pick.source); source != 0 {
			next = v.resolveMoveSnap(raw, page, tab.snap, old)
		}
	}
	if !old.active() && !next.active() {
		return
	}
	if old != next || m.end != previous {
		v.invalidateSnap(old)
		v.invalidateSnap(next)
		if page, source := v.textSheetAt(0, 0, m.pick.source); source != 0 {
			v.invalidateDragArea(dragScreenBounds(page, m.paintBounds(), previous.x-m.start.x+old.pixels.x, previous.y-m.start.y+old.pixels.y))
			if m.preview != nil {
				v.invalidateDragArea(dragScreenBounds(page, m.coverage, 0, 0))
			}
		}
		m.preview = nil
		m.requested = false
		// Invalidate only the obsolete drag raster, never its document generation.
		v.moveSerial++
		m.serial = v.moveSerial
	}
	m.snap = next
}
