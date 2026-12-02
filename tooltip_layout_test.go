package main

import "testing"

func TestIconTooltipPosition(t *testing.T) {
	work:=tooltipBox{-1920,0,0,1080}
	for _,side:=range []int{-1,0,1} {
		for _,x:=range []int{-1920,-1900,-1000,-100,-30} {
			for _,y:=range []int{0,15,50,400,1020,1050} {
				a:=tooltipBox{x,y,x+30,y+30}
				for _,w:=range []int{80,200,350} {
					for _,h:=range []int{24,50,110} {
						tx,ty,ok:=iconTooltipPosition(a,work,w,h,6,side)
						if !ok || tx<work.left || ty<work.top || tx+w>work.right || ty+h>work.bottom ||
							(tx+w>a.left && tx<a.right && ty+h>a.top && ty<a.bottom) {
							t.Fatalf("bad placement anchor=%+v side=%d x=%d y=%d",a,side,tx,ty)
						}
					}
				}
			}
		}
	}
	x,y,ok:=iconTooltipPosition(tooltipBox{-1000,50,-970,80},work,100,24,6,0)
	if !ok || x!=-1035 || y!=20 { t.Fatalf("above preference: %d %d %v",x,y,ok) }
}

func TestPropertyHelpPosition(t *testing.T) {
	work := tooltipBox{100, 100, 400, 400}
	cases := []struct {
		name string
		anchor tooltipBox
		width, height int
		alignLeft bool
		want tooltipBox
		ok bool
	}{
		{"below", tooltipBox{350, 120, 375, 140}, 250, 100, false, tooltipBox{125, 144, 375, 244}, true},
		{"above", tooltipBox{350, 360, 375, 380}, 250, 100, false, tooltipBox{125, 256, 375, 356}, true},
		{"shrink", tooltipBox{350, 230, 375, 250}, 350, 272, false, tooltipBox{100, 254, 400, 400}, true},
		{"header", tooltipBox{80, 60, 110, 82}, 200, 80, true, tooltipBox{100, 100, 300, 180}, true},
		{"too narrow", tooltipBox{350, 120, 375, 140}, 119, 100, false, tooltipBox{}, false},
		{"too low", tooltipBox{100, 110, 200, 390}, 200, 100, false, tooltipBox{}, false},
	}
	for _, tc := range cases {
		got, ok := propertyHelpPosition(tc.anchor, work, tc.width, tc.height, 120, 30, 4, tc.alignLeft)
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s: got %+v %v, want %+v %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
	for _, dpi := range []int{96,120,144,192} {
		d := func(v int) int { return (v*dpi+48)/96 }
		for w := 60; w <= 500; w += 11 {
			for h := 20; h <= 700; h += 13 {
				work := tooltipBox{d(10), d(80), d(10+w), d(80+h)}
				for y := 40; y <= 80+h+20; y += 17 {
					anchor := tooltipBox{work.right-d(24), d(y), work.right, d(y+22)}
					got, ok := propertyHelpPosition(anchor, work, d(346), d(272), d(120), d(30), d(4), false)
					if !ok { continue }
					if got.left < work.left || got.right > work.right || got.top < work.top || got.bottom > work.bottom ||
						got.right-got.left < d(120) || got.bottom-got.top < d(30) ||
						(got.bottom+d(4) > anchor.top && got.top < anchor.bottom+d(4)) {
						t.Fatalf("invalid property popup %+v for %+v in %+v", got, anchor, work)
					}
				}
			}
		}
	}
}
