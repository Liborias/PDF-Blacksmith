package main

import (
	"slices"
	"testing"
)

func TestOverviewWrapsAndHitsOnlyRealCards(t *testing.T) {
	for _, tc := range []struct {
		width, cardWidth, columns int
	}{{630, 173, 3}, {420, 173, 2}, {420, 115, 3}, {140, 173, 1}} {
		grid := layoutOverview(7, tc.width, tc.cardWidth, 12, 28)
		if grid.columns != tc.columns {
			t.Fatalf("layout %+v got %d columns", tc, grid.columns)
		}
		for index := 0; index < grid.count; index++ {
			x, y := grid.card(index)
			if hit := grid.at(x+grid.cardWidth/2, y+grid.cardHeight/2); hit != index {
				t.Fatalf("card %d was hit as %d", index, hit)
			}
			if hit := grid.at(x+grid.cardWidth, y); hit != -1 {
				t.Fatalf("gap after card %d hit as %d", index, hit)
			}
		}
		x, y := grid.card(grid.count)
		if hit := grid.at(x, y); hit != -1 {
			t.Fatalf("unused slot was hit as %d", hit)
		}
	}
}

func TestOverviewRestrictsTheVisibleRangeForLargePDFs(t *testing.T) {
	grid := layoutOverview(18000, 1200, 145, 12, 28)
	_, y := grid.card(9000)
	first, last := grid.visible(y, 640)
	if first > 9000 || last <= 9000 || last-first > 45 {
		t.Fatalf("unexpected visible range %d to %d", first, last)
	}
	_, last = grid.visible(grid.height-500, 500)
	if last != grid.count {
		t.Fatalf("last row was clipped at %d of %d", last, grid.count)
	}
}

func TestOverviewSelectionKeepsSortedPositionsAndEarlierSelection(t *testing.T) {
	initial := []int{1, 5}
	added := overviewSelection(initial, 1, 3, true, false)
	if !slices.Equal(added, []int{1, 3, 5}) || !slices.Equal(initial, []int{1, 5}) {
		t.Fatalf("Ctrl+click gave %v, previous selection %v", added, initial)
	}
	if got := overviewSelection(added, 3, 1, true, false); !slices.Equal(got, []int{3, 5}) {
		t.Fatalf("Ctrl+click did not remove %v", got)
	}
	if got := overviewSelection(added, 5, 2, false, true); !slices.Equal(got, []int{2, 3, 4, 5}) {
		t.Fatalf("Shift+click gave %v", got)
	}
	if got := overviewSelection([]int{1}, 1, 1, true, false); len(got) != 0 {
		t.Fatalf("last selected card could not be deselected: %v", got)
	}
}

func TestOverviewWheelTransition(t *testing.T) {
	for _, tc := range []struct {
		delta, page, viewport float64
		overview, want        bool
	}{
		{1, 599, 1000, true, false},
		{1, 600, 1000, true, true},
		{-1, 600, 1000, true, false},
		{-1, 601, 1000, false, false},
		{-1, 600, 1000, false, true},
		{1, 599, 1000, false, false},
		{0, 600, 1000, true, false},
		{1, 600, 0, true, false},
	} {
		if got := overviewWheelSwitch(tc.delta, tc.page, tc.viewport, tc.overview); got != tc.want {
			t.Fatalf("transition %+v: %v", tc, got)
		}
	}
}

func TestOverviewReturnScale(t *testing.T) {
	for _, dpi := range []int{96, 120, 144, 192} {
		d := func(px int) int { return px * dpi / 96 }
		for _, size := range []pageSize{{595, 842}, {842, 595}, {300, 1000}, {1000, 300}} {
			for _, width := range []int{350, 800, 1400} {
				for _, height := range []int{420, 800, 1200} {
					w, h := d(width), float64(d(height))
					scale := overviewReturnScale(w, d(172), d(12), d(28), d(23), d(7), size, h)
					grid := layoutOverview(1, w, int(float64(d(172))*scale), d(12), d(28))
					_, actual := overviewPreviewSize(grid, size, d(23), d(7))
					if float64(actual) >= overviewSwitchFraction*h {
						t.Fatalf("returned thumbnail already above threshold: %d / %f", actual, h)
					}
				}
			}
		}
	}
}

func TestOverviewWidthLimitSwitch(t *testing.T) {
	if overviewWidthLimitSwitch(1, 1, 500, 172, 12) ||
		overviewWidthLimitSwitch(-1, 3, 500, 172, 12) ||
		!overviewWidthLimitSwitch(1, 3, 500, 172, 12) ||
		overviewWidthLimitSwitch(1, 3, 20, 172, 12) {
		t.Fatal("only enlargement at the available card width may open the page")
	}
}

func TestOverviewInsertionAcrossRows(t *testing.T) {
	for _, width := range []int{100, 340, 520, 720, 1280} {
		for _, size := range []int{83, 150, 173, 330} {
			for _, count := range []int{1, 2, 5, 8, 31, 10000} {
				g := layoutOverview(count, width, size, 12, 28)
				for i := range count {
					x, y := g.card(i)
					before, after := g.insertion(x+1, y+1), g.insertion(x+g.cardWidth-1, y+g.cardHeight-1)
					if before.boundary != i || after.boundary != i+1 || before.horizontal != (g.columns == 1) {
						t.Fatalf("card %d in %+v: %+v %+v", i, g, before, after)
					}
					if g.columns > 1 {
						if before.x >= x || after.x < x+g.cardWidth || before.y != y || after.y != y {
							t.Fatal("vertical marker", i, g)
						}
						if g.insertion(x+g.cardWidth+g.gap/2, y+5).boundary != i+1 {
							t.Fatal("gap", i)
						}
					} else if before.y >= y || after.y < y+g.cardHeight || before.x != x {
						t.Fatal("horizontal marker", i)
					}
				}
				if g.insertion(0, 0).boundary != 0 || g.insertion(width-1, g.height-1).boundary != count || g.insertion(0, g.height+30).boundary != count {
					t.Fatal("edges", g)
				}
			}
		}
	}
	if (overviewLayout{}).insertion(0, 0).boundary != -1 {
		t.Fatal("empty grid")
	}
}
