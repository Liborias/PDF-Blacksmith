package main

import "testing"

func TestRecentRowLines(t *testing.T) {
	for _,dpi:=range []int{96,120,144,192} {
		d:=func(n int) int { return n*dpi/96 }
		for height:=0;height<=d(60);height++ {
			nt,nb,pt,pb:=recentRowLines(height,d(5),d(3))
			if nt<0 || nb<nt || pt<nb || pb<pt || pb>height {
				t.Fatalf("bad row geometry DPI=%d height=%d: %d %d %d %d",dpi,height,nt,nb,pt,pb)
			}
			if height==d(54) && (nb-nt<d(18)||pb-pt<d(15)||nb-nt<=pb-pt) { t.Fatal("name and path hierarchy does not fit") }
		}
	}
}
