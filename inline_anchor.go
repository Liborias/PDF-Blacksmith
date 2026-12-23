package main

import "math"

// Keep both EM_SETZOOM operands within 16 bits, including at high zoom.
func inlineZoomFraction(scale float64, dpi int) (uintptr, uintptr) {
	ratio := max(.016, min(63., scale*72/float64(max(1, dpi))))
	den := math.Floor(65535 / max(1., ratio))
	return uintptr(math.Round(ratio * den)), uintptr(den)
}

// The native origin includes RichEdit margins and font ascent. Only move the
// child window, never the PDF block used by save or the source glyphs.
func inlineAnchorOffset(x, baseline, sx, sy float64, nativeX, nativeY int32) (int32, int32) {
	return int32(math.Round(x*sx)) - nativeX, int32(math.Round(baseline*sy)) - nativeY
}
