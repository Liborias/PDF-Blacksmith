package main

import "testing"

func TestInlinePreviewIgnoresLateResults(t *testing.T) {
	var s inlinePreviewState
	s.reset()
	first := s.revision
	s.reset()
	s.queued = true
	if s.accepts(first, 3, 3) || s.accepts(s.revision, 3, 3) {
		t.Fatal("outdated or pending preview")
	}
	s.queued = false
	if s.accepts(first, 3, 3) || s.accepts(s.revision, 3, 4) || !s.accepts(s.revision, 4, 4) {
		t.Fatal("revision or document mismatch")
	}
}

func TestInlinePreviewRegion(t *testing.T) {
	if !inlinePreviewFits(2, 462, 286, 215, 33) || inlinePreviewFits(2, 0, 0, 4096, 1025) ||
		!inlinePreviewFits(256, 0, 0, 1, 1) || inlinePreviewFits(257, 0, 0, 1, 1) || inlinePreviewFits(1, -1, 0, 1, 1) || inlinePreviewFits(1, 0, 0, 4097, 1) {
		t.Fatal("invalid preview bounds")
	}
}
