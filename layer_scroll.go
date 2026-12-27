package main

// Indentation is in document-independent units, without a depth cap.
func layerInset(depth int) int { return 4 + 12*max(0, depth) }

// Reserve the vertical gutter first. A horizontal bar can cost one more
// visible row, which can in turn require a vertical gutter.
func layerViewport(width, height, extent, count, line, gutter, minWidth int) (int, int) {
	available := func(h int) int {
		if width > minWidth && count > max(1, h/max(1, line)) {
			return width - gutter
		}
		return width
	}
	if extent > available(height) && height > gutter {
		height -= gutter
	}
	return available(height), height
}

func layerBranchLayout(width, offset, indent, branch, gap, pad, title int) bookmarkRowLayout {
	return layoutBookmarkRow(width+offset, indent, branch, 0, gap, pad, title, 0)
}
