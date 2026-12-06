package main

type selectionResize struct {
	handle cropHandle
	frame  searchRect
}

func (r selectionResize) active() bool { return r.handle != (cropHandle{}) }

func (r selectionResize) pivot() textPoint {
	return cropHandle{-r.handle[0], -r.handle[1]}.point(r.frame)
}

func (r selectionResize) factor(start, end textPoint, box searchRect, rotation int) float64 {
	pivot := r.pivot()
	corner := r.handle.point(r.frame)
	p := textPointToPDF(pivot, box, rotation)
	moving := textPointToPDF(corner, box, rotation)
	from, to := textPointToPDF(start, box, rotation), textPointToPDF(end, box, rotation)
	dx, dy := moving[0]-p[0], moving[1]-p[1]
	squared := dx*dx + dy*dy
	if squared <= 0 {
		return 1
	}
	scale := 1 + ((to[0]-from[0])*dx+(to[1]-from[1])*dy)/squared
	limit := min(selectionScaleLimit(pivot[0], corner[0]-pivot[0]),
		selectionScaleLimit(pivot[1], corner[1]-pivot[1]))
	return min(limit, max(.05, scale))
}

func selectionScaleLimit(pivot, distance float64) float64 {
	switch {
	case distance > 0:
		return min(20, (1-pivot)/distance)
	case distance < 0:
		return min(20, -pivot/distance)
	default:
		return 20
	}
}

func (r selectionResize) factors(start, end textPoint, box searchRect, rotation int) textPoint {
	if r.handle[0] != 0 && r.handle[1] != 0 {
		scale := r.factor(start, end, box, rotation)
		return textPoint{scale, scale}
	}
	out := textPoint{1, 1}
	pivot, handle := r.pivot(), r.handle.point(r.frame)
	for axis, side := range r.handle {
		distance := handle[axis] - pivot[axis]
		if side != 0 && distance != 0 {
			scale := 1 + (end[axis]-start[axis])/distance
			out[axis] = min(selectionScaleLimit(pivot[axis], distance), max(.05, scale))
		}
	}
	return out
}

func (r selectionResize) boundsAt(bounds searchRect, scale textPoint) searchRect {
	p := r.pivot()
	return searchRect{
		p[0] + (bounds[0]-p[0])*scale[0], p[1] + (bounds[1]-p[1])*scale[1],
		p[0] + (bounds[2]-p[0])*scale[0], p[1] + (bounds[3]-p[1])*scale[1],
	}
}
