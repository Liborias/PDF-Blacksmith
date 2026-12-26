package main

import (
	"math"
	"testing"
)

func TestSnapAxisSelection(t *testing.T) {
	anchors := [3]float64{10, 20, 30}
	left := snapLine{at: 9}
	centre := snapLine{at: 21, guide: true}
	right := snapLine{at: 30.25}
	for _, tc := range []struct {
		name  string
		lines []snapLine
		want  float64
		lock  snapLock
	}{
		{"lower limit", []snapLine{left}, -1, snapLock{left, 0, true}},
		{"closest", []snapLine{left, centre, right}, .25, snapLock{right, 2, true}},
		{"guide first", []snapLine{centre, left}, 1, snapLock{centre, 1, true}},
		{"guide last", []snapLine{left, centre}, 1, snapLock{centre, 1, true}},
		{"stable grid tie", []snapLine{{at: 11}, left}, -1, snapLock{left, 0, true}},
		{"exact", []snapLine{{at: 10}}, 0, snapLock{snapLine{at: 10}, 0, true}},
		{"too far", []snapLine{{at: 11.01}}, 0, snapLock{}},
		{"empty", nil, 0, snapLock{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, lock := snapAxis(anchors, tc.lines, 1, snapLock{})
			if got != tc.want || lock != tc.lock {
				t.Fatalf("got %g %+v, want %g %+v", got, lock, tc.want, tc.lock)
			}
		})
	}
}

func TestSnapAxisHysteresis(t *testing.T) {
	grid, guide := snapLine{at: 5}, snapLine{at: 6.5, guide: true}
	old := snapLock{grid, 0, true}
	anchors := [3]float64{6.5, 16.5, 26.5}
	delta, held := snapAxis(anchors, []snapLine{guide, grid}, 1, old)
	if delta != -1.5 || held != old {
		t.Fatal("lost lock at exit radius", delta, held)
	}
	if d, l := snapAxis(anchors, []snapLine{guide}, 1, old); d != 0 || l != (snapLock{guide, 0, true}) {
		t.Fatal("retained missing grid", d, l)
	}
	if d, l := snapAxis(anchors, []snapLine{{at: 5, guide: true}}, 1, old); d != 0 || l.active {
		t.Fatal("inherited lock from disabled target", d, l)
	}
	anchors[0] = 6.625
	if d, l := snapAxis(anchors, []snapLine{grid, guide}, 1, old); d != -.125 || l != (snapLock{guide, 0, true}) {
		t.Fatal("failed to switch after exit", d, l)
	}
}

func TestSnapAxisScaleAndInvalidInput(t *testing.T) {
	for _, scale := range []float64{.5, 1, 16, 128} {
		a := [3]float64{1, 100, 199}
		if d, l := snapAxis(a, []snapLine{{at: 100 - 5/scale}}, 6/scale, snapLock{}); d != -5/scale || l.anchor != 1 || !l.active {
			t.Fatal(scale, d, l)
		}
		if d, l := snapAxis(a, []snapLine{{at: 100 + 7/scale}}, 6/scale, snapLock{}); d != 0 || l.active {
			t.Fatal(scale, d, l)
		}
	}
	for _, tol := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if d, l := snapAxis([3]float64{}, []snapLine{{}}, tol, snapLock{active: true}); d != 0 || l.active {
			t.Fatal(tol, d, l)
		}
	}
	if d, l := snapAxis([3]float64{math.NaN(), 1, 2}, []snapLine{{at: math.NaN()}, {at: 1}}, 1, snapLock{line: snapLine{at: 1}, anchor: 3, active: true}); d != 0 || l.anchor != 1 || !l.active {
		t.Fatal(d, l)
	}
}
