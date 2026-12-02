package main

import "testing"

func TestValidPageAnchor(t *testing.T) {
	for n:=0;n<=20;n++ {
		for current:=-2;current<=n+2;current++ {
			for anchor:=-2;anchor<=n+2;anchor++ {
				got:=validPageAnchor(n,current,anchor)
				want:=-1
				if n>0 {
					want=min(max(current,0),n-1)
					if anchor>=0 && anchor<n { want=anchor }
				}
				if got!=want { t.Fatalf("%d %d %d: %d != %d",n,current,anchor,got,want) }
			}
		}
	}
}

func TestSelectionMarksIndependent(t *testing.T) {
	for n:=1;n<=10;n++ {
		for current:=0;current<n;current++ {
			for anchor:=0;anchor<n;anchor++ {
				for picked:=0;picked<(1<<n);picked++ {
					count:=0
					for i:=0;i<n;i++ { if picked&(1<<i)!=0 { count++ } }
					for i:=0;i<n;i++ {
						selected:=picked&(1<<i)!=0
						got:=selectionMarks(n,i,current,anchor,count,selected)
						if got.selected!=selected || got.active!=(i==current) || got.anchor!=(count>1 && i==anchor) {
							t.Fatalf("wrong marks: n=%d page=%d active=%d anchor=%d selection=%d",n,i,current,anchor,picked)
						}
					}
				}
			}
		}
	}
	if selectionMarks(3,-1,0,0,2,true)!=(pageSelectionMarks{}) ||
		selectionMarks(3,3,3,3,2,true)!=(pageSelectionMarks{}) {
		t.Fatal("invalid index marked")
	}
}

func TestThumbnailCardFill(t *testing.T) {
	for mask:=0;mask<8;mask++ {
		marks:=pageSelectionMarks{selected:mask&1!=0,active:mask&2!=0}
		hovered:=mask&4!=0
		want:="panel"
		if hovered { want="hover" }
		if marks.selected { want="selected" }
		if marks.active { want="toolbarActive" }
		if got:=thumbnailCardFill(marks,hovered);got!=want {
			t.Errorf("mask %d: %s != %s",mask,got,want)
		}
	}
}
