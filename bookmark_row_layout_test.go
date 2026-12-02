package main

import "testing"

func TestBookmarkRowLayout(t *testing.T) {
	for width:=0;width<=500;width++ {
		for depth:=0;depth<=20;depth++ {
			indent:=min(7+min(depth,12)*13,max(7,width-66))
			for _,pageWidth:=range []int{0,7,21,42,100} {
				r:=layoutBookmarkRow(width,indent,17,14,5,6,24,pageWidth)
				if r.branchLeft<0 || r.branchLeft>r.branchRight || r.branchRight>r.titleLeft ||
					r.titleLeft>r.titleRight || r.titleRight>width { t.Fatalf("invalid geometry: %d %d %+v",width,depth,r) }
				if r.iconLeft>=0 && (r.iconLeft<r.branchRight || r.iconLeft+14>r.titleLeft) { t.Fatal("icon overlap") }
				if r.pageLeft>=0 && (r.pageLeft<r.titleRight || r.pageRight>width || r.pageRight-r.pageLeft!=pageWidth) { t.Fatal("destination overlap") }
				plain:=layoutBookmarkRow(width,indent,17,14,5,6,24,0)
				if plain.branchLeft!=r.branchLeft || plain.branchRight!=r.branchRight { t.Fatal("branch hit target changed") }
			}
		}
	}
}
