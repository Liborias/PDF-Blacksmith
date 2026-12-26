package main

import "testing"

func TestMagnetGaps(t *testing.T) {
	for k := 0; k < 2; k++ {
		idx := new(moveTargets)
		for _, b := range []searchRect{{10, 10, 30, 30}, {70, 15, 100, 35}, {34, 40, 44, 55}} {
			if k == 1 {
				b = searchRect{b[1], b[0], b[3], b[2]}
			}
			idx.add(b, false, false, false)
		}
		for _, tc := range []struct{ start, want, gap float64 }{{41, 40, 10}, {142, 140, 40}, {-52, -50, 40}, {45, 0, 0}} {
			var a [2][3]float64
			a[k] = [3]float64{tc.start, tc.start + 10, tc.start + 20}
			a[1-k] = [3]float64{10, 20, 30}
			d, c, g := idx.equalGap(k, a, 4, snapLock{})
			if c.active != (tc.gap != 0) || c.active && (tc.start+d != tc.want || g.cross != 22.5) {
				t.Fatal(k, tc, d, c, g)
			}
			for _, span := range g.spans {
				if span[1]-span[0] != tc.gap {
					t.Fatal(g)
				}
			}
		}
	}
}
func BenchmarkMagnetGaps10000(b *testing.B) {
	idx := new(moveTargets)
	for i := 0; i < 10000; i++ {
		x, y := float64(i%100)*40, float64(i/100)*40
		idx.add(searchRect{x, y, x + 20, y + 20}, false, false, false)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		x := float64(i % 3900)
		a := [3]float64{x, x + 12, x + 24}
		for k := 0; k < 2; k++ {
			idx.equalGap(k, [2][3]float64{a, a}, 4, snapLock{})
		}
	}
}
