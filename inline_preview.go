package main

// Each edit invalidates both the queued snapshot and any result in flight.
// A single reader consumes only the most recent settled revision.
type inlinePreviewState struct {
	revision uint64
	queued   bool
}

func (s *inlinePreviewState) reset() {
	s.revision++
	s.queued = false
}

func (s inlinePreviewState) accepts(revision uint64, generation, current int) bool {
	return revision == s.revision && generation == current && !s.queued
}

func inlinePreviewFits(zoom float64, x, y, w, h int) bool {
	return zoom > 0 && zoom <= 256 && x >= 0 && y >= 0 && w > 0 && h > 0 &&
		w <= 4096 && h <= 4096 && w*h <= 4<<20
}

// Ignore the unused fourth byte of each BGRX pixel.
func inlinePreviewHasDetail(pixels []byte) bool {
	for i := 4; i+3 < len(pixels); i += 4 {
		if pixels[i] != pixels[0] || pixels[i+1] != pixels[1] || pixels[i+2] != pixels[2] {
			return true
		}
	}
	return false
}
