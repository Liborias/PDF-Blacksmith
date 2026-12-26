package main

import (
	"math"
	"sort"
)

type snapKind uint8

const (
	snapPlain snapKind = iota
	snapPage
	snapEdge
	snapSide
	snapCentre
	snapNode
	snapBaseline
	snapGap
	snapFrame
	snapWidget
	snapDivider
)

type snapPoint struct {
	x, y float64
	kind snapKind
}
type moveTargets struct {
	special [2][]frameTarget
	boxes   []searchRect
	refs    map[snapPoint]searchRect
	bases   [2][]baselineTarget
	moving  [2][]float64
	edges   [2][]float64
	points  []snapPoint
}

func (idx *moveTargets) add(b searchRect, edges, sides, centre bool) {
	idx.boxes = append(idx.boxes, b)
	start := len(idx.points)
	x, y := (b[0]+b[2])/2, (b[1]+b[3])/2
	if edges {
		for i := range idx.edges {
			idx.edges[i] = append(idx.edges[i], b[i], b[i+2])
		}
	}
	if sides {
		idx.points = append(idx.points, snapPoint{x, b[1], snapSide}, snapPoint{x, b[3], snapSide}, snapPoint{b[0], y, snapSide}, snapPoint{b[2], y, snapSide})
	}
	if centre {
		idx.points = append(idx.points, snapPoint{x, y, snapCentre})
	}
	for _, pt := range idx.points[start:] {
		idx.remember(pt, b)
	}
}
func (idx *moveTargets) remember(p snapPoint, b searchRect) {
	if idx.refs == nil {
		idx.refs = make(map[snapPoint]searchRect)
	}
	idx.refs[p] = b
}
func (idx *moveTargets) prepare() {
	for k, b := range idx.bases {
		rows := idx.special[k]
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].line.at < rows[j].line.at })
		sort.Slice(b, func(i, j int) bool { return b[i].at < b[j].at })
		sort.Float64s(idx.moving[k])
	}
	for _, a := range idx.edges {
		sort.Float64s(a)
	}
	sort.Slice(idx.points, func(i, j int) bool { return idx.points[i].x < idx.points[j].x })
}
func (idx *moveTargets) nearby(axis int, anchors [3]float64, r float64, lines []snapLine) []snapLine {
	if idx == nil {
		return lines
	}
	a := idx.edges[axis]
	for _, v := range anchors {
		for i := sort.SearchFloat64s(a, v-r); i < len(a) && a[i] <= v+r; i++ {
			if i == 0 || a[i] != a[i-1] {
				lines = append(lines, snapLine{at: a[i], kind: snapEdge})
			}
		}
	}
	return lines
}

// A midpoint is a two-dimensional target. Never combine unrelated X and Y coordinates.
func (idx *moveTargets) pointLock(anchors [2][3]float64, tol [2]float64, old [2]snapLock) (best [2]snapLock) {
	if idx == nil {
		return
	}
	distance := math.Inf(1)
	for i, x := range anchors[0] {
		first := sort.Search(len(idx.points), func(j int) bool { return idx.points[j].x >= x-1.5*tol[0] })
		for _, p := range idx.points[first:] {
			if p.x > x+1.5*tol[0] {
				break
			}
			for j, y := range anchors[1] {
				d := math.Hypot((p.x-x)/tol[0], (p.y-y)/tol[1])
				if d > 1.5 {
					continue
				}
				pair := [2]snapLock{{snapLine{at: p.x, kind: p.kind}, i, true}, {snapLine{at: p.y, kind: p.kind}, j, true}}
				if pair == old {
					return pair
				}
				if d <= 1 && d < distance {
					distance, best = d, pair
				}
			}
		}
	}
	return
}

type frameTarget struct {
	line snapLine
	ref  searchRect
}

func (idx *moveTargets) frameLock(k int, a [2][3]float64, tol float64, old snapLock) (float64, snapLock, searchRect) {
	rows := idx.special[k]
	if len(rows) == 0 {
		return 0, snapLock{}, searchRect{}
	}
	var lines []snapLine
	for _, x := range a[k] {
		start := sort.Search(len(rows), func(i int) bool { return rows[i].line.at >= x-1.5*tol })
		for _, row := range rows[start:] {
			if row.line.at > x+1.5*tol {
				break
			}
			lines = append(lines, row.line)
		}
	}
	d, c := snapAxis(a[k], lines, tol, old)
	var ref searchRect
	if c.active {
		start := sort.Search(len(rows), func(i int) bool { return rows[i].line.at >= c.line.at })
		best := math.Inf(1)
		for _, row := range rows[start:] {
			if row.line.at != c.line.at {
				break
			}
			dist := math.Abs((row.ref[1-k]+row.ref[3-k])/2 - a[1-k][1])
			if row.line == c.line && dist < best {
				best, ref = dist, row.ref
			}
		}
	}
	return d, c, ref
}
