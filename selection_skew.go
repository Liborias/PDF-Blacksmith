package main

const maxSelectionShear = 2

// A shear slides points along one screen axis in proportion to their
// distance from the opposite edge. The frame and art are page-normalized.
type selectionShear struct {
	pivot  textPoint
	axis   int
	factor float64
}

func (r selectionResize) shear(start, end textPoint, art, box searchRect, rotation int) selectionShear {
	axis := r.skewAxis()
	pivot := r.pivot()
	cross := 1 - axis
	distance := r.handle.point(r.frame)[cross] - pivot[cross]
	if distance == 0 {
		return selectionShear{pivot: pivot, axis: axis}
	}
	w, h := box[2]-box[0], box[3]-box[1]
	if rotation%180 != 0 {
		w, h = h, w
	}
	dim := textPoint{w, h}
	limit := maxSelectionShear * dim[cross] / dim[axis]
	lower, upper := -limit, limit
	// Art can already extend off the page. Prevent additional overflow.
	left, right := -max(0, art[axis]), max(0, 1-art[axis+2])
	for _, edge := range []float64{art[cross], art[cross+2]} {
		arm := edge - pivot[cross]
		if arm > 0 {
			lower, upper = max(lower, left/arm), min(upper, right/arm)
		} else if arm < 0 {
			lower, upper = max(lower, right/arm), min(upper, left/arm)
		}
	}
	factor := (end[axis] - start[axis]) / distance
	return selectionShear{pivot: pivot, axis: axis, factor: min(upper, max(lower, factor))}
}

func (r selectionResize) skewAxis() int {
	if r.handle[0] != 0 {
		return 1
	}
	return 0
}

func (s selectionShear) outline(bounds searchRect) ([]textPoint, searchRect) {
	corners := rectangleSelection(textPoint{bounds[0], bounds[1]}, textPoint{bounds[2], bounds[3]})
	for i := range corners {
		corners[i][s.axis] += (corners[i][1-s.axis] - s.pivot[1-s.axis]) * s.factor
	}
	result := searchRect{corners[0][0], corners[0][1], corners[0][0], corners[0][1]}
	for _, p := range corners[1:] {
		result = searchRect{min(result[0], p[0]), min(result[1], p[1]), max(result[2], p[0]), max(result[3], p[1])}
	}
	return corners, result
}

// One unit along the perpendicular display axis determines the matrix's
// off-diagonal term, including the swap and sign of rotated PDF axes.
func (s selectionShear) pdf(box searchRect, rotation int) (textPoint, textPoint) {
	pivot := textPointToPDF(s.pivot, box, rotation)
	probe := s.pivot
	probe[1-s.axis]++
	deflected := probe
	deflected[s.axis] += s.factor
	from, to := textPointToPDF(probe, box, rotation), textPointToPDF(deflected, box, rotation)
	axis := (s.axis + rotation/90) % 2
	var coefficients textPoint
	coefficients[axis] = min(maxSelectionShear, max(-maxSelectionShear, (to[axis]-from[axis])/(from[1-axis]-pivot[1-axis])))
	return pivot, coefficients
}
