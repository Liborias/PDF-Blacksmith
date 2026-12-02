package main

import "testing"

func TestThumbnailHelpMode(t *testing.T) {
	for _,tt:=range []struct{comparison,editing bool;want thumbnailHelpKind}{
		{false,false,thumbnailHelpBrowse},{false,true,thumbnailHelpEdit},
		{true,false,thumbnailHelpCompare},{true,true,thumbnailHelpCompare},
	} {
		if got:=thumbnailHelpMode(tt.comparison,tt.editing);got!=tt.want { t.Fatalf("%+v: %v",tt,got) }
	}
}

func TestThumbnailHintFits(t *testing.T) {
	for _,dpi:=range []int{96,120,144,192} {
		d:=func(n int)int{return n*dpi/96}
		for width:=0;width<=d(300);width++ {
			margin:=min(d(12),width/10)
			content:=max(1,width-2*margin)
			for height:=0;height<=d(400);height+=5 {
				for _,caption:=range []int{d(95),d(132),d(180)} {
					show:=thumbnailHintFits(width,height,content,caption,d(130),d(50),d(32))
					// At fractional DPI the separate scaled bands can round
					// differently from the combined logical height.
					want:=width>=d(130)&&content>=caption&&height>=d(50)+d(32)
					if show!=want { t.Fatalf("width=%d height=%d dpi=%d",width,height,dpi) }
					if show && height-d(50)<d(32) { t.Fatal("hint consumes list") }
				}
			}
		}
	}
}
