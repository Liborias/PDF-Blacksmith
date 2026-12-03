package main

import (
	"math"
	"testing"
)

func TestSelectionResizeKeepsOppositeCorner(t *testing.T) {
	box := searchRect{20, 40, 440, 640}
	for _, corner := range []cropHandle{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		r := selectionResize{corner, searchRect{.3, .3, .6, .6}}
		pivot, edge := r.pivot(), corner.point(r.frame)
		// Drag from anywhere within the handle's hit area without jumping.
		start := textPoint{edge[0] + .003, edge[1] - .005}
		end := textPoint{start[0] + (edge[0]-pivot[0])*.25, start[1] + (edge[1]-pivot[1])*.25}
		for _, rotation := range []int{0, 90, 180, 270} {
			factor := r.factor(start, end, box, rotation)
			scaled := r.boundsAt(r.frame, factor)
			if math.Abs(factor-1.25) > 1e-10 || (selectionResize{corner, scaled}).pivot() != pivot {
				t.Fatalf("corner %v rotation %d: factor %v, scaled bounds %v", corner, rotation, factor, scaled)
			}
		}
	}
}

func TestSelectionResizeStaysWithinPageAndDoesNotFlip(t *testing.T) {
	r := selectionResize{cropHandle{1, 1}, searchRect{.2, .2, .6, .6}}
	box := searchRect{0, 0, 400, 600}
	start := r.corner.point(r.frame)
	if scale := r.factor(start, textPoint{2, 2}, box, 0); math.Abs(scale-2) > 1e-10 {
		t.Fatalf("page limit: %v", scale)
	}
	if scale := r.factor(start, textPoint{0, 0}, box, 0); scale != .05 {
		t.Fatalf("minimum scale: %v", scale)
	}
}
