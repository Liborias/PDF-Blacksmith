package main

import "math"

// Positions are in PDF points along one displayed page axis. A guide and a
// grid line at the same coordinate remain distinct when a target is disabled.
type snapLine struct {
	at    float64
	guide bool
	kind  snapKind
}

type snapLock struct {
	line   snapLine
	anchor int
	active bool
}

// snapAxis takes the three uncorrected positions of the moving selection
// (near edge, centre, far edge). Keep the previous pair within a wider exit
// radius, but only if the caller still offers that line.
func snapAxis(anchors [3]float64, lines []snapLine, tolerance float64, previous snapLock) (correction float64, next snapLock) {
	if !(tolerance > 0) || math.IsInf(tolerance, 0) {
		return 0, snapLock{}
	}
	best := tolerance
	for _, line := range lines {
		if previous.active && previous.line == line && previous.anchor >= 0 && previous.anchor < len(anchors) {
			delta := line.at - anchors[previous.anchor]
			if math.Abs(delta) <= 1.5*tolerance && !math.IsInf(delta, 0) {
				return delta, previous
			}
		}
		for i, anchor := range anchors {
			delta := line.at - anchor
			distance := math.Abs(delta)
			if !(distance <= best) {
				continue
			}
			// Stable ties even if candidates came from an unordered collection.
			if distance == best && next.active {
				if line.guide != next.line.guide {
					if !line.guide {
						continue
					}
				} else if i > next.anchor || (i == next.anchor && line.at >= next.line.at) {
					continue
				}
			}
			best, correction = distance, delta
			next = snapLock{line: line, anchor: i, active: true}
		}
	}
	return correction, next
}
