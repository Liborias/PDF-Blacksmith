package main

import (
	"slices"
	"testing"
)

func TestPlacePages(t *testing.T) {
	order := []int{8, 3, 7, 1, 4}
	tests := []struct {
		name     string
		selected []int
		position int
		want     []int
	}{
		{"one page moves to the start", []int{3}, 0, []int{1, 8, 3, 7, 4}},
		{"disjoint selection at the end", []int{0, 2}, 3, []int{3, 1, 4, 8, 7}},
		{"disjoint selection in the middle", []int{0, 4}, 1, []int{3, 8, 4, 7, 1}},
		{"same position", []int{2, 3}, 2, nil},
		{"position leaves too little room", []int{2, 3}, 4, nil},
		{"duplicate selection", []int{2, 2}, 1, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := placePages(order, test.selected, test.position); !slices.Equal(got, test.want) {
				t.Fatalf("got %v, want %v", got, test.want)
			}
		})
	}
	if !slices.Equal(order, []int{8, 3, 7, 1, 4}) {
		t.Fatal("the original order changed")
	}
}

func TestDropPosition(t *testing.T) {
	selected := []int{1, 3}
	for boundary, want := range []int{0, 1, 1, 2, 2, 3} {
		if got := dropPosition(selected, boundary); got != want {
			t.Errorf("boundary %d becomes %d, want %d", boundary, got, want)
		}
	}
}

func TestStepPages(t *testing.T) {
	order := []int{1,2,3,4,5,6}
	tests := []struct { selected []int; step int; want, selection []int }{
		{[]int{2,3}, -1, []int{1,3,4,2,5,6}, []int{1,2}},
		{[]int{2,3}, 1, []int{1,2,5,3,4,6}, []int{3,4}},
		{[]int{1,4}, -1, []int{2,1,3,5,4,6}, []int{0,3}},
		{[]int{1,4}, 1, []int{1,3,2,4,6,5}, []int{2,5}},
		{[]int{0,2}, -1, nil,nil},
		{[]int{1,5}, 1, nil,nil},
		{[]int{1,1}, 1, nil,nil},
		{[]int{3,2}, 1, nil,nil},
		{[]int{-1}, 1, nil,nil},
		{[]int{6}, -1, nil,nil},
		{nil, 1, nil,nil},
		{[]int{2}, 0, nil,nil},
	}
	for _, tt := range tests {
		got, selection := stepPages(order, tt.selected, tt.step)
		if !slices.Equal(got,tt.want) || !slices.Equal(selection,tt.selection) {
			t.Fatalf("selection %v step %d: %v / %v",tt.selected,tt.step,got,selection)
		}
	}
	if !slices.Equal(order,[]int{1,2,3,4,5,6}) { t.Fatal("mutated source") }
}

func TestStepPagesPreservesOrder(t *testing.T) {
	for n:=1;n<=10;n++ {
		order:=make([]int,n)
		for i:=range order { order[i]=i }
		for mask:=1;mask<(1<<n);mask++ {
			var selected, rest []int
			for i:=range order {
				if mask&(1<<i)!=0 { selected=append(selected,i) } else { rest=append(rest,i) }
			}
			for _,step:=range []int{-1,1} {
				wantOK:=step<0 && selected[0]>0 || step>0 && selected[len(selected)-1]<n-1
				next,positions:=stepPages(order,selected,step)
				if (next!=nil)!=wantOK { t.Fatalf("wrong boundary: %v %d",selected,step) }
				if !wantOK { continue }
				var gotSelected,gotRest []int
				for i,value:=range next {
					if slices.Contains(positions,i) { gotSelected=append(gotSelected,value) } else { gotRest=append(gotRest,value) }
				}
				if !slices.Equal(gotSelected,selected)||!slices.Equal(gotRest,rest) { t.Fatalf("relative order changed: %v %d",selected,step) }
				for i,pos:=range positions { if pos!=selected[i]+step { t.Fatal("selection did not move together") } }
			}
		}
	}
}

func TestInvalidPageSelectionsRejected(t *testing.T) {
	order:=[]int{1,2,3,4}
	for _, selected:=range [][]int{{-1},{4},{1,1},{2,1},{0,1,2,3,4}} {
		if validPagePositions(len(order),selected) || placePages(order,selected,0)!=nil {
			t.Fatalf("invalid selection accepted: %v",selected)
		}
	}
	if !validPagePositions(0,nil) || !validPagePositions(4,[]int{0,3}) { t.Fatal("valid selection rejected") }
}

func TestPlacePagesAllSelections(t *testing.T) {
	for n:=1;n<=9;n++ {
		order:=make([]int,n)
		for i:=range order { order[i]=i }
		for mask:=1;mask<(1<<n);mask++ {
			var picked,rest []int
			for i:=range order { if mask&(1<<i)!=0 { picked=append(picked,i) } else { rest=append(rest,i) } }
			for boundary:=0;boundary<=n;boundary++ {
				first:=dropPosition(picked,boundary)
				want:=append(slices.Clone(rest[:first]),picked...)
				want=append(want,rest[first:]...)
				got:=placePages(order,picked,first)
				if slices.Equal(order,want) { if got!=nil { t.Fatal("no-op changed order") }; continue }
				if !slices.Equal(got,want) { t.Fatalf("n=%d mask=%d boundary=%d got %v want %v",n,mask,boundary,got,want) }
			}
		}
	}
}
