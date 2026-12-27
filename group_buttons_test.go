package main

import (
	"bytes"
	"testing"
)

func TestUIIconGroupPair(t *testing.T) {
	for _, size := range []int{16, 18, 24, 36, 48} {
		group, split := uiIcons.mask(groupSymbol, size), uiIcons.mask(ungroupSymbol, size)
		if len(group) != size*size || len(split) != size*size {
			t.Fatal("missing masks", size)
		}
		// Both symbols show the same objects above different joining marks.
		for _, mask := range [][]byte{group, split} {
			if bytes.Equal(mask[:size*size/2], make([]byte, size*size/2)) {
				t.Fatal("empty shapes", size)
			}
		}
		if bytes.Equal(group[size*size/2:], split[size*size/2:]) {
			t.Fatal("indistinguishable marks", size)
		}
	}
}
