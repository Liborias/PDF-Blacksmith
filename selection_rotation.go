package main

import "math"

func selectionCenter(bounds searchRect) textPoint {
	return textPoint{(bounds[0] + bounds[2]) / 2, (bounds[1] + bounds[3]) / 2}
}

func selectionRotationAngle(center, start, end textPoint) float64 {
	ax, ay := start[0]-center[0], start[1]-center[1]
	bx, by := end[0]-center[0], end[1]-center[1]
	return math.Atan2(ax*by-ay*bx, ax*bx+ay*by) * 180 / math.Pi
}

func rotatedSelection(frame searchRect, pivot textPoint, box searchRect, rotation int, degrees float64) ([]textPoint, searchRect) {
	sine, cosine := math.Sincos(degrees * math.Pi / 180)
	corners := rectangleSelection(textPoint{frame[0], frame[1]}, textPoint{frame[2], frame[3]})
	for i, corner := range corners {
		p := textPointToPDF(corner, box, rotation)
		x, y := p[0]-pivot[0], p[1]-pivot[1]
		corners[i] = pdfPointToText(textPoint{pivot[0] + x*cosine - y*sine, pivot[1] + x*sine + y*cosine}, box, rotation)
	}
	first := corners[0]
	edges := searchRect{first[0], first[1], first[0], first[1]}
	for _, p := range corners[1:] {
		edges = searchRect{min(edges[0], p[0]), min(edges[1], p[1]), max(edges[2], p[0]), max(edges[3], p[1])}
	}
	return corners, edges
}
