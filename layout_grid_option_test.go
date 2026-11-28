package main

import "testing"

func TestLayoutGridOption(t *testing.T) {
	for width:=0;width<=500;width++ {
		for _,height:=range []int{0,8,14,20,28,42} {
			for _,caption:=range []int{0,40,90,160,300} {
				r:=layoutGridOption(width,height,6,17,14,6,caption)
				if r.checkLeft<0 || r.checkTop<0 || r.checkLeft+r.checkSize>width || r.checkTop+r.checkSize>height || r.textLeft<r.checkLeft+r.checkSize || r.textLeft>r.textRight || r.textRight>width { t.Fatalf("invalid geometry: %d %d %d %+v",width,height,caption,r) }
				if r.iconLeft>=0 && (r.iconLeft<r.checkLeft+r.checkSize || r.iconLeft+r.iconSize>r.textLeft || r.iconTop<0 || r.iconTop+r.iconSize>height || r.textRight-r.textLeft<caption) { t.Fatalf("icon overlap: %+v",r) }
			}
		}
	}
	full:=layoutGridOption(298,28,6,17,14,6,100)
	narrow:=layoutGridOption(120,28,6,17,14,6,100)
	if full.iconLeft<0 || narrow.iconLeft>=0 || narrow.checkSize!=17 { t.Fatal("wrong compact priority") }
}
