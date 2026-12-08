package main

import "testing"

func TestSelectionGripZones(t *testing.T) {
	locations := [...]point{{0, 0}, {50, 0}, {100, 0}, {100, 50}, {100, 100}, {50, 100}, {0, 100}, {0, 50}}
	for _, tt := range []struct {
		position  point
		allowSkew bool
		handle    cropHandle
		skew      bool
	}{
		{point{98, 51}, true, cropHandle{1, 0}, false},
		{point{100, 58}, true, cropHandle{1, 0}, true},
		{point{57, 0}, true, cropHandle{0, -1}, true},
		{point{100, 58}, false, cropHandle{}, false},
		{point{91, 56}, true, cropHandle{}, false},
		{point{4, 3}, true, cropHandle{-1, -1}, false},
	} {
		handle, skew := selectionHandleAt(tt.position, locations, 4, 6, 12, tt.allowSkew)
		if handle != tt.handle || skew != tt.skew {
			t.Errorf("point %v returned (%v, %v), want (%v, %v)", tt.position, handle, skew, tt.handle, tt.skew)
		}
	}
}
