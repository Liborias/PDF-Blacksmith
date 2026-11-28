package main

import "testing"

func TestHeaderHoverRows(t *testing.T) {
	seps := []bool{false,true,false,false}
	for _, dpi := range []int{96,120,144,192} {
		d := func(n int) int { return n*dpi/96 }
		normal := 3*d(31)+d(9)+2*d(4)
		compact := 3*d(24)+d(7)+2*d(4)
		for height:=0; height<=normal+10; height++ {
			offsets, ok := headerHoverRows(seps,height,d(31),d(9),d(24),d(7),d(4))
			if ok != (height>=compact) { t.Fatalf("DPI %d height %d fit %v",dpi,height,ok) }
			if !ok { continue }
			if offsets[0]!=d(4) || offsets[len(seps)]+d(4)>height { t.Fatal("preview overflows") }
			row, sep := d(24),d(7)
			if height>=normal { row, sep = d(31),d(9) }
			for i,s := range seps {
				want:=row
				if s { want=sep }
				if offsets[i+1]-offsets[i]!=want { t.Fatal("bad row height") }
			}
		}
	}
}

func TestHeaderHoverHitAndClick(t *testing.T) {
	offsets:=[]int{4,35,44,75,106}
	seps:=[]bool{false,true,false,false}
	disabled:=[]bool{false,false,true,false}
	for y:=-10; y<120; y++ {
		want:=-1
		if y>=4 && y<35 { want=0 }
		if y>=75 && y<106 { want=3 }
		got:=headerHoverHit(offsets,seps,disabled,y)
		if got!=want { t.Fatalf("y=%d got %d want %d",y,got,want) }
		for pressed:=-1; pressed<=3; pressed++ {
			if headerHoverClick(pressed,got)!=(want>=0 && pressed==want) { t.Fatal("wrong click decision") }
		}
	}
}
