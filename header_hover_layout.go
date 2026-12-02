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

// A preview must fit in the client area without clipping any command.
func headerPreviewFits(width, height, clientWidth, availableHeight int) bool {
	return width > 0 && height > 0 && width <= clientWidth && height <= availableHeight
}

// A hover preview is not a keyboard target; system keys and character input
// close it as well as ordinary key presses, without consuming those messages.
func headerPreviewKey(message uint32) bool {
	switch message {
	case 0x0100, 0x0102, 0x0103, 0x0104, 0x0106, 0x0107, 0x0109:
		return true
	}
	return false
}
