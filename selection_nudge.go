package main

import "math"

// Convert physical points in display axes to fractions of the rotated page.
func selectionNudgeOffset(step textPoint, box searchRect, rotation int, unit float64) (textPoint, bool) {
	w, h := box[2]-box[0], box[3]-box[1]
	if rotation%180 != 0 {
		w, h = h, w
	}
	if unit == 0 {
		unit = 1
	}
	if w <= 0 || h <= 0 || unit <= 0 || math.IsNaN(unit) || math.IsInf(unit, 0) {
		return textPoint{}, false
	}
	return textPoint{step[0] / (w * unit), step[1] / (h * unit)}, true
}
