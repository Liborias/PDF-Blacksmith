package main

import (
	"slices"
	"testing"
)

func TestCompactPropertyRows(t *testing.T) {
	// Hidden section contents were already left out. Reports and controls
	// sharing a row stay in visual order and keep their size.
	items := []panelItem{
		{handle: 4, x: 16, y: 390, height: 44},
		{handle: 1, x: 16, y: 16, height: 22},
		{handle: 2, x: 290, y: 16, height: 22},
		{handle: 3, x: 16, y: 230, height: 22},
		{handle: 5, x: 169, y: 395, height: 28},
		{handle: 6, x: 16, y: 442, height: 22},
	}
	want := []panelItem{
		{handle: 1, x: 16, y: 16, height: 22},
		{handle: 2, x: 290, y: 16, height: 22},
		{handle: 3, x: 16, y: 54, height: 22},
		{handle: 4, x: 16, y: 92, height: 44},
		{handle: 5, x: 169, y: 97, height: 28},
		{handle: 6, x: 16, y: 144, height: 22},
	}
	compactPropertyRows(items)
	if !slices.Equal(items, want) {
		t.Errorf("compact rows = %+v, want %+v", items, want)
	}
}


func TestCompactPropertyHeadersKeepControlsAndReports(t *testing.T) {
	items := []panelItem{
		{handle:1,x:16,y:16,height:22},
		{handle:2,x:290,y:16,height:22},
		{handle:3,x:16,y:110,height:30,section:1},
		{handle:4,x:16,y:210,height:22},
		{handle:5,x:290,y:210,height:22},
		{handle:6,x:16,y:350,height:59},
	}
	compactPropertyRowsWithHeaders(items,map[uintptr]bool{1:true,2:true,4:true,5:true})
	want:=[]int{16,16,48,88,88,120}
	for i,item:=range items {
		if item.y!=want[i] || item.handle!=uintptr(i+1) { t.Fatalf("item %d: %+v",i,item) }
	}
	if items[2].section!=1 || items[2].height!=30 || items[5].height!=59 { t.Fatal("control or report changed") }
}

func TestCompactReadoutHeight(t *testing.T) {
	for _, tc := range []struct{ authored, pixels, dpi, want int }{
		{82, 16, 96, 22}, {82, 30, 96, 30}, {82, 31, 120, 25},
		{44, 100, 96, 44}, {179, 100, 192, 50}, {82, 0, 96, 82},
		{82, 40, 0, 82}, {15, 20, 96, 15},
	} {
		if got := compactReadoutHeight(tc.authored, tc.pixels, tc.dpi); got != tc.want {
			t.Errorf("%+v: got %d", tc, got)
		}
	}
	for _, dpi := range []int{96,120,144,192} {
		for authored := 22; authored <= 200; authored++ {
			previous := 0
			for pixels := 1; pixels <= 600; pixels++ {
				got := compactReadoutHeight(authored, pixels, dpi)
				if got < 22 || got > authored || got < previous {
					t.Fatalf("height %d, previous %d, authored %d, pixels %d, dpi %d", got, previous, authored, pixels, dpi)
				}
				previous = got
			}
		}
	}
}

func TestPropertyIconSizeForNarrowTypographyControls(t *testing.T) {
	for _, dpi := range []int{96,120,144,192} {
		d := func(n int) int { return n*dpi/96 }
		for w := 0; w <= d(80); w++ {
			for h := 0; h <= d(40); h++ {
				size := propertyIconSize(w,h,d(18),d(3))
				if size < 0 || size > d(18) || (size > 0 && (size+2*d(3)>w || size+2*d(3)>h)) {
					t.Fatalf("dpi %d control %dx%d: icon %d",dpi,w,h,size)
				}
			}
		}
		if got := propertyIconSize(d(32),d(30),d(18),d(3)); got != d(18) { t.Fatalf("normal icon %d",got) }
	}
}

func TestProofPlateListHeight(t *testing.T) {
	for n := -1; n <= 100; n++ {
		got := proofPlateListHeight(n)
		if got < 24 || got > 168 || got%24 != 0 { t.Fatalf("count %d: height %d", n, got) }
		if n >= 1 && n <= 7 && got != n*24 { t.Fatalf("count %d: wasted row", n) }
	}
	if proofPlateListHeight(4) != 96 { t.Fatal("CMYK must occupy four rows") }
}
