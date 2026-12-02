package main

import (
	"slices"
	"testing"
)

func TestParkedThumbnailBudget(t *testing.T) {
	for _,tt:=range []struct{limit,want int64}{
		{-1,0},{0,0},{8<<20,1<<20},{256<<20,32<<20},{768<<20,64<<20},
	} {
		if got:=parkedThumbnailBudget(tt.limit);got!=tt.want { t.Fatalf("%+v: %d",tt,got) }
	}
}

func TestParkedThumbnailEvictions(t *testing.T) {
	entries:=[]parkedThumbnailEntry{{5,3},{4,1},{0,0},{6,2}}
	for _,tt:=range []struct{budget int64;want []int}{
		{15,nil},{14,[]int{1}},{10,[]int{1,3}},{5,[]int{1,3}},{0,[]int{1,3,0}},
	} {
		if got:=parkedThumbnailEvictions(entries,tt.budget);!slices.Equal(got,tt.want) {
			t.Fatalf("budget %d: %v != %v",tt.budget,got,tt.want)
		}
	}
	for budget:=int64(0);budget<=20;budget++ {
		evict:=parkedThumbnailEvictions(entries,budget)
		total:=int64(15)
		for _,i:=range evict { total-=entries[i].bytes }
		if total>budget { t.Fatal("budget exceeded") }
	}
}

func TestThumbnailSnapshotMatches(t *testing.T) {
	order,rot:=[]int{1,2,3},[]int{0,90,0}
	if !thumbnailSnapshotMatches("draft-a","draft-a",true,order,order,rot,rot) { t.Fatal("valid snapshot rejected") }
	if thumbnailSnapshotMatches("draft-a","draft-b",true,order,order,rot,rot) ||
		thumbnailSnapshotMatches("draft-a","draft-a",false,order,order,rot,rot) ||
		thumbnailSnapshotMatches("draft-a","draft-a",true,order,[]int{1,3,2},rot,rot) ||
		thumbnailSnapshotMatches("draft-a","draft-a",true,order,order,rot,[]int{0,0,0}) ||
		thumbnailSnapshotMatches("","",true,order,order,rot,rot) { t.Fatal("stale snapshot accepted") }
}
