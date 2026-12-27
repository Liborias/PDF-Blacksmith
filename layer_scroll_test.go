package main

import "testing"

func TestLayerViewport(t *testing.T) {
	for _, tt := range []struct{ width, height, extent, count, w, h int }{
		{200, 120, 200, 5, 200, 120},
		{200, 120, 201, 4, 200, 106},
		{200, 120, 186, 6, 186, 120},
		{200, 120, 187, 6, 186, 106},
		{200, 120, 201, 5, 186, 106},
		{200, 12, 270, 5, 186, 12},
	} {
		w, h := layerViewport(tt.width, tt.height, tt.extent, tt.count, 24, 14, 16)
		if w != tt.w || h != tt.h {
			t.Fatalf("%+v => %d x %d", tt, w, h)
		}
	}
}

func TestLayerScrolledBranch(t *testing.T) {
	for _, dpi := range []int{96, 120, 144, 192} {
		d := func(n int) int { return n * dpi / 96 }
		for _, depth := range []int{1, 12, 13, 35, 550, 3999} {
			indent := d(layerInset(depth))
			if indent != d(4+12*depth) {
				t.Fatal("clipped depth", depth)
			}
			for _, offset := range []int{0, indent / 2, indent, indent + d(7)} {
				w := d(165)
				hit := layerBranchLayout(w, offset, indent, d(17), d(5), d(4), d(24))
				paint := layoutBookmarkRow(w+offset, indent, d(17), d(14), d(5), d(4), d(24), d(33))
				for x := 0; x < w; x++ {
					want := layerChevronVisible(paint, d(12)) && x >= paint.branchLeft-offset && x < paint.branchRight-offset
					if layerChevronHit(hit, x+offset, d(12)) != want {
						t.Fatal(dpi, depth, offset, x)
					}
				}
			}
		}
	}
}
