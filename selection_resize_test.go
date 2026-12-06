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
			scaled := r.boundsAt(r.frame, textPoint{factor, factor})
			if math.Abs(factor-1.25) > 1e-10 || (selectionResize{corner, scaled}).pivot() != pivot {
				t.Fatalf("corner %v rotation %d: factor %v, scaled bounds %v", corner, rotation, factor, scaled)
			}
		}
	}
}

func TestSelectionResizeStaysWithinPageAndDoesNotFlip(t *testing.T) {
	r := selectionResize{cropHandle{1, 1}, searchRect{.2, .2, .6, .6}}
	box := searchRect{0, 0, 400, 600}
	start := r.handle.point(r.frame)
	if scale := r.factor(start, textPoint{2, 2}, box, 0); math.Abs(scale-2) > 1e-10 {
		t.Fatalf("page limit: %v", scale)
	}
	if scale := r.factor(start, textPoint{0, 0}, box, 0); scale != .05 {
		t.Fatalf("minimum scale: %v", scale)
	}
}

func TestSelectionSideHandlesKeepOppositeEdgeAndOtherAxis(t *testing.T) {
	box := searchRect{20, 40, 440, 640}
	frame := searchRect{.25, .25, .75, .75}
	for _, handle := range []cropHandle{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		resize := selectionResize{handle, frame}
		start := handle.point(frame)
		pivot := resize.pivot()
		end := textPoint{start[0] + float64(handle[0])*.125, start[1] + float64(handle[1])*.125}
		limit := textPoint{start[0] + 2*float64(handle[0]), start[1] + 2*float64(handle[1])}
		reverse := textPoint{start[0] - 2*float64(handle[0]), start[1] - 2*float64(handle[1])}
		for _, rotation := range []int{0, 90, 180, 270} {
			scale := resize.factors(start, end, box, rotation)
			for axis, side := range handle {
				if side == 0 {
					if scale[axis] != 1 {
						t.Errorf("handle %v changed the other axis: %v", handle, scale)
					}
					continue
				}
				if math.Abs(scale[axis]-1.25) > 1e-10 {
					t.Errorf("handle %v at rotation %v produced %v", handle, rotation, scale)
				}
				clipped := resize.factors(start, limit, box, rotation)
				if math.Abs(clipped[axis]-1.5) > 1e-10 {
					t.Errorf("handle %v exceeded the page boundary: %v", handle, clipped)
				}
				minimum := resize.factors(start, reverse, box, rotation)
				if minimum[axis] != .05 {
					t.Errorf("handle %v flipped the selection: %v", handle, minimum)
				}
			}
			scaled := resize.boundsAt(frame, scale)
			if (selectionResize{handle, scaled}).pivot() != pivot {
				t.Errorf("handle %v moved the opposite edge from %v: %v", handle, pivot, scaled)
			}
		}
	}
}
