package main

// Magnitude 1 means one neighbour, 2 means the edge of this sibling list.
func layerOrderStep(key uintptr, ctrl, shift, alt bool) int {
	if alt || ctrl == shift || (key != 0x21 && key != 0x22) {
		return 0
	}
	step := 1
	if shift {
		step = 2
	}
	if key == 0x22 {
		return -step
	}
	return step
}
