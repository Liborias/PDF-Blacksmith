package main

import (
	"cmp"
	"slices"
)

type panelItem struct {
	handle              uintptr
	x, y, width, height int
	section             int
}

// Compact only gaps between rows. Controls on the same row keep their alignment.
func compactPropertyRows(items []panelItem) {
	compactPropertyRowsWithHeaders(items,nil)
}

// Section headings already carry their own separator. Keep the surrounding
// gaps compact while preserving ordinary control spacing, alignment and sizes.
func compactPropertyRowsWithHeaders(items []panelItem, headers map[uintptr]bool) {
	slices.SortStableFunc(items, func(a, b panelItem) int { return cmp.Compare(a.y, b.y) })
	end, removed := 0, 0
	rowY, rowHeader := -1,false
	for i := range items {
		item := &items[i]
		limit := 16
		if i>0 && (headers[item.handle] || rowHeader) {
			limit=10
		}
		removed += max(0, item.y-end-limit)
		end = max(end, item.y+item.height)
		if item.y != rowY { rowY,rowHeader=item.y,false }
		rowHeader = rowHeader || headers[item.handle]
		item.y -= removed
	}
}

// compactReadoutHeight converts measured pixels to logical units without
// exceeding the authored height, preserving room for at least one full line.
func compactReadoutHeight(authored, pixels, dpi int) int {
	if authored <= 0 || pixels <= 0 || dpi <= 0 {
		return authored
	}
	return min(authored, max(22, (pixels*96+dpi-1)/dpi))
}

// The requested icon stays centered and inside the actual owner-draw control.
func propertyIconSize(width, height, preferred, padding int) int {
	return max(0, min(preferred, min(width, height)-2*max(0, padding)))
}

// Reserve a single row while loading, and cap long spot-color lists at
// seven rows. The list's internal scrollbar handles additional colors.
func proofPlateListHeight(count int) int {
	return 24 * max(1, min(7, count))
}
