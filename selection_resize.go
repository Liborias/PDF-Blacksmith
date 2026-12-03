package main

type selectionResize struct {
	corner cropHandle
	frame  searchRect
}

func (r selectionResize) active() bool { return r.corner != (cropHandle{}) }

func (r selectionResize) pivot() textPoint {
	return cropHandle{-r.corner[0], -r.corner[1]}.point(r.frame)
}

func (r selectionResize) factor(start, end textPoint, box searchRect, rotation int) float64 {
	pivot := r.pivot()
	corner := r.corner.point(r.frame)
	p := textPointToPDF(pivot, box, rotation)
	moving := textPointToPDF(corner, box, rotation)
	from, to := textPointToPDF(start, box, rotation), textPointToPDF(end, box, rotation)
	dx, dy := moving[0]-p[0], moving[1]-p[1]
	squared := dx*dx + dy*dy
	if squared <= 0 {
		return 1
	}
	scale := 1 + ((to[0]-from[0])*dx+(to[1]-from[1])*dy)/squared
	limit := 20.
	for axis := range 2 {
		distance := corner[axis] - pivot[axis]
		if distance > 0 {
			limit = min(limit, (1-pivot[axis])/distance)
		} else if distance < 0 {
			limit = min(limit, -pivot[axis]/distance)
		}
	}
	return min(limit, max(.05, scale))
}

func (r selectionResize) boundsAt(bounds searchRect, scale float64) searchRect {
	p := r.pivot()
	return searchRect{
		p[0] + (bounds[0]-p[0])*scale, p[1] + (bounds[1]-p[1])*scale,
		p[0] + (bounds[2]-p[0])*scale, p[1] + (bounds[3]-p[1])*scale,
	}
}
