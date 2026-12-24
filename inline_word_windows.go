package main

import (
	"slices"
	"unicode/utf16"
)

// Offsets are RichEdit UTF-16 positions, including one unit per paragraph.
type inlineInsertion struct {
	at    int
	style inlineTextRun
}

// A PDF word can be composed of several show instructions, including a
// previously inserted character in a substitute font. Count the whole word.
// At a tie keep the side of the boundary actually clicked.
func (e *inlineTextEditor) wordStyle(hit int, clicked *inlineTextRun) *inlineTextRun {
	if e.original == "" {
		return clicked
	}
	left, right := inlineClickRange(e.original, hit, 2)
	if hit < left || hit >= right {
		return clicked
	}
	type face struct {
		font         string
		size         float64
		bold, italic bool
	}
	counts := map[face]int{}
	for _, r := range e.sourceRuns {
		n := min(right, r.End) - max(left, r.Start)
		if n <= 0 || r.Font == "" || r.Size <= 0 {
			continue
		}
		key := face{r.Font, r.Size, r.Bold, r.Italic}
		counts[key] += n
		if counts[key] > (right-left)/2 {
			style := *clicked
			style.Font, style.Size, style.Bold, style.Italic = r.Font, r.Size, r.Bold, r.Italic
			return &style
		}
	}
	return clicked
}

// For an uninterrupted insertion preserve PDF font IDs even when RichEdit
// reports its display fallback. Any other edit uses native formatting.
func (e *inlineTextEditor) sourceInsertionRuns(content string) []inlineTextRun {
	ins := e.sourceInsert
	if ins == nil || len(e.sourceRuns) == 0 || ins.at < 0 {
		return nil
	}
	before, after := utf16.Encode([]rune(e.original)), utf16.Encode([]rune(content))
	at, n := ins.at, len(after)-len(before)
	if n <= 0 || at > len(before) || e.sourceRuns[len(e.sourceRuns)-1].End != len(before) ||
		!slices.Equal(before[:at], after[:at]) || !slices.Equal(before[at:], after[at+n:]) {
		return nil
	}
	var result []inlineTextRun
	for _, r := range e.sourceRuns {
		if r.Start < at {
			result = appendInlineRun(result, r, r.Start, min(r.End, at))
		}
	}
	result = appendInlineRun(result, ins.style, at, at+n)
	for _, r := range e.sourceRuns {
		if r.End > at {
			result = appendInlineRun(result, r, max(at, r.Start)+n, r.End+n)
		}
	}
	return result
}
