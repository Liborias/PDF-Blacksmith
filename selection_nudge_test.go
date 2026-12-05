package main

import (
	"math"
	"testing"
)

func TestSelectionNudgePhysicalPointsFollowDisplayAxes(t *testing.T) {
	box := searchRect{13, 30, 433, 610}
	start := textPoint{.5, .5}
	for _, test := range []struct {
		rotation    int
		right, down textPoint
	}{
		{0, textPoint{1, 0}, textPoint{0, -1}},
		{90, textPoint{0, 1}, textPoint{1, 0}},
		{180, textPoint{-1, 0}, textPoint{0, 1}},
		{270, textPoint{0, -1}, textPoint{-1, 0}},
	} {
		for _, unit := range []float64{1, 2.5} {
			for axis, want := range []textPoint{test.right, test.down} {
				var step textPoint
				step[axis] = 1
				offset, ok := selectionNudgeOffset(step, box, test.rotation, unit)
				from := textPointToPDF(start, box, test.rotation)
				to := textPointToPDF(textPoint{start[0] + offset[0], start[1] + offset[1]}, box, test.rotation)
				for i := range want {
					if !ok || math.Abs((to[i]-from[i])*unit-want[i]) > 1e-10 {
						t.Errorf("rotation %d, UserUnit %g, axis %d: moved from %v to %v, want %v physical points",
							test.rotation, unit, axis, from, to, want)
					}
				}
			}
		}
	}
}
