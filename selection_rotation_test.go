package main

import (
	"math"
	"testing"
)

func TestSelectionRotationUsesPagePointsInEveryOrientation(t *testing.T) {
	box := searchRect{20, 30, 620, 330}
	center := textPoint{231, 154}
	start, end := textPoint{231, 210}, textPoint{287, 154}
	const angle = -90
	if got := selectionRotationAngle(center, start, end); got != angle {
		t.Fatalf("angle = %v", got)
	}
	for _, turn := range []int{0, 90, 180, 270} {
		low, high := pdfPointToText(textPoint{211, 144}, box, turn), pdfPointToText(textPoint{251, 164}, box, turn)
		_, edges := rotatedSelection(rectangleBetween(low, high), center, box, turn, angle)
		want := rectangleBetween(pdfPointToText(textPoint{221, 134}, box, turn), pdfPointToText(textPoint{241, 174}, box, turn))
		for i, value := range edges {
			if math.Abs(value-want[i]) > 1e-10 {
				t.Fatalf("rotation %d: %v != %v", turn, edges, want)
			}
		}
	}
}
