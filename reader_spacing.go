package main

import (
	"math"
	"sort"
)

type baselineTarget struct {
	at    float64
	frame searchRect
}
type gapPlan struct {
	refs  [2]searchRect
	spans [2][2]float64
	cross float64
}

func (idx *moveTargets) equalGap(k int, a [2][3]float64, tol float64, old snapLock) (delta float64, lock snapLock, plan gapPlan) {
	j := 1 - k
	lo, hi := a[k][0], a[k][2]
	var left, right [2]searchRect
	for _, b := range idx.boxes {
		if b[j] >= a[j][2] || b[j+2] <= a[j][0] {
			continue
		}
		if b[k+2] <= lo {
			if left[0] == (searchRect{}) || b[k+2] > left[0][k+2] {
				left[1], left[0] = left[0], b
			} else if left[1] == (searchRect{}) || b[k+2] > left[1][k+2] {
				left[1] = b
			}
		} else if b[k] >= hi {
			if right[0] == (searchRect{}) || b[k] < right[0][k] {
				right[1], right[0] = right[0], b
			} else if right[1] == (searchRect{}) || b[k] < right[1][k] {
				right[1] = b
			}
		}
	}
	consider := func(b, c searchRect, d float64, spans [2][2]float64) {
		if b == (searchRect{}) || c == (searchRect{}) || spans[0][1] <= spans[0][0] {
			return
		}
		start, end := max(b[j], c[j], a[j][0]), min(b[j+2], c[j+2], a[j][2])
		if start >= end {
			return
		}
		candidate := snapLock{snapLine{kind: snapGap, at: lo + d}, 0, true}
		held := old.active && old.line.kind == snapGap && math.Abs(old.line.at-candidate.line.at) < 1e-8
		if !(held && math.Abs(d) <= 1.5*tol) && (math.Abs(d) > tol || lock.active && math.Abs(d) >= math.Abs(delta)) {
			return
		}
		delta, lock, plan = d, candidate, gapPlan{[2]searchRect{b, c}, spans, (start + end) / 2}
	}
	l, r := left[0][k+2], right[0][k]
	d := (r - hi - (lo - l)) / 2
	consider(left[0], right[0], d, [2][2]float64{{l, lo + d}, {hi + d, r}})
	x, y := left[1][k+2], left[0][k]
	consider(left[1], left[0], l+(y-x)-lo, [2][2]float64{{x, y}, {l, l + (y - x)}})
	x, y = right[0][k+2], right[1][k]
	consider(right[0], right[1], r-(y-x)-hi, [2][2]float64{{x, y}, {r - (y - x), r}})
	return
}

func (idx *moveTargets) baseline(k int, a [2][3]float64, shift, tol float64, old snapLock) (delta float64, lock snapLock, ref searchRect) {
	targets := idx.bases[k]
	anchors := idx.moving[k]
	if len(anchors) == 0 {
		anchors = a[k][:]
		shift = 0
	}
	nearest := math.Inf(1)
	for i, x := range anchors {
		x += shift
		first := sort.Search(len(targets), func(i int) bool { return targets[i].at >= x-1.5*tol })
		for _, t := range targets[first:] {
			d := t.at - x
			if d > 1.5*tol {
				break
			}
			next := snapLock{snapLine{kind: snapBaseline, at: t.at}, i, true}
			distance := math.Abs((t.frame[1-k]+t.frame[3-k])/2 - a[1-k][1])
			if next != old && (math.Abs(d) > tol || lock.active && (lock == old || math.Abs(d) > math.Abs(delta))) {
				continue
			}
			if lock.active && math.Abs(d) == math.Abs(delta) && distance >= nearest {
				continue
			}
			delta, lock, ref, nearest = d, next, t.frame, distance
		}
	}
	return
}

func (idx *moveTargets) edgeFrame(k int, at, cross float64) (frame searchRect) {
	best := math.Inf(1)
	for _, b := range idx.boxes {
		if b[k] == at || b[k+2] == at {
			distance := math.Abs((b[1-k]+b[3-k])/2 - cross)
			if distance < best {
				best, frame = distance, b
			}
		}
	}
	return
}
