package main

import "testing"

func TestObjectPointTargets(t *testing.T) {
	idx := new(moveTargets)
	idx.add(searchRect{10, 20, 50, 80}, true, true, true)
	idx.prepare()
	var old [2]snapLock
	tol := [2]float64{4, 4}
	for _, tc := range []struct {
		x, y float64
		want snapKind
	}{{31, 21, snapSide}, {11, 51, snapSide}, {30, 50, snapCentre}, {50, 80, snapPlain}, {31, 102, snapPlain}} {
		locks := idx.pointLock([2][3]float64{{tc.x, 200, 300}, {tc.y, 200, 300}}, tol, old)
		if locks[0].line.kind != tc.want || locks[1].line.kind != tc.want {
			t.Fatal(tc, locks)
		}
	}
	if len(idx.nearby(0, [3]float64{12, 30, 48}, 3, nil)) != 2 {
		t.Fatal("edges")
	}
}
func BenchmarkMagnet10000(b *testing.B) {
	idx := new(moveTargets)
	for i := 0; i < 10000; i++ {
		x, y := float64(i%100)*40, float64(i/100)*40
		idx.add(searchRect{x, y, x + 20, y + 20}, true, true, true)
	}
	idx.prepare()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		x := float64(i % 3900)
		a := [3]float64{x, x + 12, x + 24}
		idx.nearby(0, a, 6, nil)
		idx.nearby(1, a, 6, nil)
		idx.pointLock([2][3]float64{a, a}, [2]float64{4, 4}, [2]snapLock{})
	}
}
