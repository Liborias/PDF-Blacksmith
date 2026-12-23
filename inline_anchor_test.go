package main

import (
	"math"
	"testing"
)

func TestInlineAnchorAcrossViews(t *testing.T) {
	for _, scale := range []float64{.5, 1, 1.33333, 2, 4, 12} {
		for _, dpi := range []int{96, 120, 144, 192} {
			num, den := inlineZoomFraction(scale, dpi)
			actual := float64(num) * float64(dpi) / (72 * float64(den))
			if num > 65535 || den > 65535 || math.Abs(actual-scale)*600 > .1 {
				t.Fatalf("scale %g dpi %d: %d/%d gives %g", scale, dpi, num, den, actual)
			}
			for _, ascent := range []int32{7, 18, 30} {
				sy := scale + .0007
				x, y := inlineAnchorOffset(23.4, 740.6, scale, sy, 3, ascent)
				if math.Abs(float64(x+3)-23.4*scale) > .5 || math.Abs(float64(y+ascent)-740.6*sy) > .5 {
					t.Fatalf("anchor moved at scale %g ascent %d", scale, ascent)
				}
			}
		}
	}
}
