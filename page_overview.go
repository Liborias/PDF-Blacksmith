package main

import "slices"

type overviewLayout struct {
	count, columns, cardWidth, cardHeight, gap, left, height int
}

func layoutOverview(count, width, preferred, gap, caption int) overviewLayout {
	if count <= 0 || width <= 0 {
		return overviewLayout{}
	}
	cardWidth := min(preferred, max(1, width-2*gap))
	columns := min(count, max(1, (width-gap)/(cardWidth+gap)))
	cardHeight := cardWidth*4/3 + caption
	rows := (count-1)/columns + 1
	return overviewLayout{
		count: count, columns: columns, cardWidth: cardWidth, cardHeight: cardHeight, gap: gap,
		left:   (width - columns*cardWidth - (columns-1)*gap) / 2,
		height: rows*(cardHeight+gap) + gap,
	}
}

func (grid overviewLayout) card(index int) (int, int) {
	return grid.left + index%grid.columns*(grid.cardWidth+grid.gap),
		grid.gap + index/grid.columns*(grid.cardHeight+grid.gap)
}

func (grid overviewLayout) visible(top, height int) (int, int) {
	if grid.columns == 0 || height <= 0 {
		return 0, 0
	}
	stride := grid.cardHeight + grid.gap
	firstRow := max(0, top/stride)
	lastRow := max(firstRow, (top+height-1)/stride+1)
	return min(grid.count, firstRow*grid.columns), min(grid.count, lastRow*grid.columns)
}

func (grid overviewLayout) at(x, y int) int {
	if grid.columns == 0 || x < grid.left || y < grid.gap {
		return -1
	}
	x, y = x-grid.left, y-grid.gap
	column, row := x/(grid.cardWidth+grid.gap), y/(grid.cardHeight+grid.gap)
	index := row*grid.columns + column
	if column >= grid.columns || index >= grid.count ||
		x%(grid.cardWidth+grid.gap) >= grid.cardWidth || y%(grid.cardHeight+grid.gap) >= grid.cardHeight {
		return -1
	}
	return index
}

func overviewSelection(selected []int, anchor, page int, toggle, extend bool) []int {
	if extend {
		first, last := min(anchor, page), max(anchor, page)
		rangeSelection := make([]int, last-first+1)
		for i := range rangeSelection {
			rangeSelection[i] = first + i
		}
		return rangeSelection
	}
	if !toggle {
		return []int{page}
	}
	picked := slices.Clone(selected)
	index, exists := slices.BinarySearch(picked, page)
	if exists {
		return slices.Delete(picked, index, index+1)
	}
	return slices.Insert(picked, index, page)
}

// Thumbnail geometry is shared by painting and the wheel transition.
const overviewSwitchFraction = 0.60

func overviewPreviewSize(grid overviewLayout, size pageSize, caption, margin int) (int, int) {
	fit := min(float64(max(1, grid.cardWidth-2*margin))/size.width,
		float64(max(1, grid.cardHeight-caption-2*margin))/size.height)
	return max(1, int(size.width*fit)), max(1, int(size.height*fit))
}

func overviewZoomLimit(width, base, gap int) float64 {
	return max(2.6, float64(max(1, width-2*gap))/float64(max(1, base)))
}

// Use the largest thumbnail below the transition on the way out of reading.
func overviewReturnScale(width, base, gap, cardCaption, caption, margin int, size pageSize, viewportHeight float64) float64 {
	low, high := 0.48, overviewZoomLimit(width, base, gap)
	for i := 0; i < 32; i++ {
		mid := (low + high) / 2
		grid := layoutOverview(1, width, int(float64(base)*mid), gap, cardCaption)
		_, h := overviewPreviewSize(grid, size, caption, margin)
		if float64(h) < overviewSwitchFraction*viewportHeight {
			low = mid
		} else {
			high = mid
		}
	}
	return low
}

func overviewWheelSwitch(delta, pageHeight, viewportHeight float64, overview bool) bool {
	if pageHeight <= 0 || viewportHeight <= 0 {
		return false
	}
	if overview {
		return delta > 0 && pageHeight >= overviewSwitchFraction*viewportHeight
	}
	return delta < 0 && pageHeight <= overviewSwitchFraction*viewportHeight
}

// A narrow viewport can cap the card width before a wide sheet reaches 60%.
// Treat further enlargement at that physical limit as opening the sheet.
func overviewWidthLimitSwitch(delta, requested float64, width, base, gap int) bool {
	return delta > 0 && width > 2*gap && base > 0 &&
		requested*float64(base) >= float64(width-2*gap)
}

// A boundary belongs to the row under the pointer. The right edge of a
// full row and the left edge of the next row share the same insertion index.
type overviewInsertion struct {
	boundary, x, y int
	horizontal     bool
}

func (g overviewLayout) insertion(x, y int) overviewInsertion {
	if g.columns <= 0 || g.count < 1 || g.cardWidth < 1 || g.cardHeight < 1 || y < 0 {
		return overviewInsertion{boundary: -1}
	}
	dy, dx := g.cardHeight+g.gap, g.cardWidth+g.gap
	if g.columns == 1 {
		index := min(g.count, (y+g.cardHeight/2)/dy)
		return overviewInsertion{index, g.left, g.gap/2 + index*dy, true}
	}
	row := min((g.count-1)/g.columns, max(0, y-g.gap/2)/dy)
	start := row * g.columns
	width := min(g.columns, g.count-start)
	col := min(width, max(0, x-g.left+g.cardWidth/2+g.gap)/dx)
	if y >= g.height {
		col = width
	}
	return overviewInsertion{start + col, g.left + col*dx - g.gap/2, g.gap + row*dy, false}
}
