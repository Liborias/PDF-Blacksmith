package main

// Fit every command without clipping. A compact preview is allowed,
// otherwise keep the existing native menu available on explicit click.
func headerHoverRows(separators []bool, available, normal, divider, compact, compactDivider, padding int) ([]int, bool) {
	for _, sizes := range [][2]int{{normal, divider}, {compact, compactDivider}} {
		if sizes[0] <= 0 || sizes[1] <= 0 || padding < 0 {
			continue
		}
		offsets := make([]int, len(separators)+1)
		offsets[0] = padding
		for i, separator := range separators {
			height := sizes[0]
			if separator {
				height = sizes[1]
			}
			offsets[i+1] = offsets[i]+height
		}
		if len(separators)>0 && offsets[len(separators)]+padding <= available {
			return offsets, true
		}
	}
	return nil, false
}

// Only a full click on one enabled row can invoke a command.
func headerHoverHit(offsets []int, separators, disabled []bool, y int) int {
	for i := 0; i+1 < len(offsets) && i < len(separators) && i < len(disabled); i++ {
		if y >= offsets[i] && y < offsets[i+1] && !separators[i] && !disabled[i] {
			return i
		}
	}
	return -1
}

func headerHoverClick(pressed, released int) bool {
	return pressed >= 0 && pressed == released
}
