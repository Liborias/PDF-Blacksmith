package main

// Apply only the requested attributes. Native face names and rounded
// twips must never replace unrelated embedded PDF attributes.
func patchInlineRuns(runs []inlineTextRun, left, right int, mask uint32, change inlineTextRun) []inlineTextRun {
	if len(runs) == 0 {
		return nil
	}
	if left == right {
		left, right = 0, runs[len(runs)-1].End
	}
	var out []inlineTextRun
	for _, r := range runs {
		lo, hi := max(left, r.Start), min(right, r.End)
		if lo >= hi {
			out = appendInlineRun(out, r, r.Start, r.End)
			continue
		}
		if r.Start < lo {
			out = appendInlineRun(out, r, r.Start, lo)
		}
		updated := r
		if mask&inlineFace != 0 {
			updated.Font = change.Font
		}
		if mask&inlineSize != 0 {
			updated.Size = change.Size
		}
		if mask&inlineTracking != 0 {
			updated.Tracking = change.Tracking
		}
		if mask&inlineBaseline != 0 {
			updated.BaselineShift = change.BaselineShift
		}
		if mask&inlineBold != 0 {
			updated.Bold = change.Bold
		}
		if mask&inlineItalic != 0 {
			updated.Italic = change.Italic
		}
		if mask&inlineLine != 0 {
			updated.Underline = change.Underline
		}
		if mask&inlineStrike != 0 {
			updated.Strike = change.Strike
		}
		if mask&inlineSmallCaps != 0 {
			updated.SmallCaps = change.SmallCaps
		}
		if mask&inlineScript != 0 {
			updated.Script = change.Script
		}
		if mask&inlineColor != 0 {
			updated.Color = change.Color
		}
		if mask&inlineWordSpace != 0 {
			updated.WordSpace = change.WordSpace
		}
		if mask&inlineCharScale != 0 {
			updated.HorizontalScale = change.HorizontalScale
		}
		out = appendInlineRun(out, updated, lo, hi)
		if r.End > hi {
			out = appendInlineRun(out, r, hi, r.End)
		}
	}
	return out
}

// Compare native attributes across Undo/Redo. A paragraph-only operation
// has no character delta, even when RichEdit displays a fallback face.
func restoreInlineAttributes(pdf, before, after []inlineTextRun) []inlineTextRun {
	i, j := 0, 0
	for i < len(before) && j < len(after) {
		a, b := before[i], after[j]
		lo, hi := max(a.Start, b.Start), min(a.End, b.End)
		var mask uint32
		if a.Font != b.Font {
			mask |= inlineFace
		}
		if a.Size != b.Size {
			mask |= inlineSize
		}
		if a.Tracking != b.Tracking {
			mask |= inlineTracking
		}
		if a.BaselineShift != b.BaselineShift {
			mask |= inlineBaseline
		}
		if a.Bold != b.Bold {
			mask |= inlineBold
		}
		if a.Italic != b.Italic {
			mask |= inlineItalic
		}
		if a.Underline != b.Underline {
			mask |= inlineLine
		}
		if a.Strike != b.Strike {
			mask |= inlineStrike
		}
		if a.SmallCaps != b.SmallCaps {
			mask |= inlineSmallCaps
		}
		if a.Script != b.Script {
			mask |= inlineScript
		}
		if a.Color != b.Color {
			mask |= inlineColor
		}
		if a.WordSpace != b.WordSpace {
			mask |= inlineWordSpace
		}
		if a.HorizontalScale != b.HorizontalScale {
			mask |= inlineCharScale
		}
		if mask != 0 && lo < hi {
			pdf = patchInlineRuns(pdf, lo, hi, mask, b)
		}
		if a.End <= b.End {
			i++
		}
		if b.End <= a.End {
			j++
		}
	}
	return pdf
}
