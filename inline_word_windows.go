package main

import (
	"slices"
	"unicode/utf16"
)

// Offsets are RichEdit UTF-16 positions, including one unit per paragraph.
type inlineInsertion struct {
	at      int
	removed int // UTF-16 units replaced at this offset
	style   inlineTextRun
	// On a second insertion elsewhere the last verified text, including
	// its PDF font IDs, becomes the base for the next edit.
	base string
	runs []inlineTextRun
}

// A PDF word can be composed of several show instructions, including a
// previously inserted character in a substitute font. Count the whole word.
// At a tie keep the side of the boundary actually clicked.
func (e *inlineTextEditor) wordStyle(hit int, clicked *inlineTextRun) *inlineTextRun {
	return inlineWordStyle(e.original, e.sourceRuns, hit, clicked)
}

func inlineWordStyle(content string, runs []inlineTextRun, hit int, clicked *inlineTextRun) *inlineTextRun {
	if content == "" {
		return clicked
	}
	left, right := inlineClickRange(content, hit, 2)
	if hit < left || hit >= right {
		return clicked
	}
	type face struct {
		font         string
		size         float64
		bold, italic bool
	}
	counts := map[face]int{}
	for _, r := range runs {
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
	if ins == nil || ins.at < 0 {
		return nil
	}
	base, runs := e.original, e.sourceRuns
	if ins.runs != nil {
		base, runs = ins.base, ins.runs
	}
	if len(runs) == 0 {
		return nil
	}
	before, after := utf16.Encode([]rune(base)), utf16.Encode([]rune(content))
	at, n := ins.at, len(after)-len(before)+ins.removed
	if n < 0 || n == 0 && ins.removed == 0 || at+ins.removed > len(before) || runs[len(runs)-1].End != len(before) ||
		!slices.Equal(before[:at], after[:at]) || !slices.Equal(before[at+ins.removed:], after[at+n:]) {
		return nil
	}
	var result []inlineTextRun
	for _, r := range runs {
		if r.Start < at {
			result = appendInlineRun(result, r, r.Start, min(r.End, at))
		}
	}
	if n > 0 {
		result = appendInlineRun(result, ins.style, at, at+n)
	}
	for _, r := range runs {
		if r.End > at+ins.removed {
			result = appendInlineRun(result, r, max(at+ins.removed, r.Start)+n-ins.removed, r.End+n-ins.removed)
		}
	}
	return result
}

// Resolve the current UTF-16 position without selecting the whole control.
// Reading RichEdit's substituted display font here would lose the PDF face.
func (e *inlineTextEditor) insertionAt(content string, at int) (*inlineTextRun, []inlineTextRun) {
	if (e.pristine || e.metricRuns(content) != nil && !e.metric.scaled) && (content == e.original || e.original == "") && e.clickedRun != nil && e.clickedOffset == at {
		return e.clickedRun, e.sourceRuns
	}
	runs := e.metricRuns(content)
	if runs == nil { runs = e.sourceInsertionRuns(content) }
	if runs == nil {
		if !e.pristine || content != e.original {
			return nil, nil
		}
		runs = e.sourceRuns
	}
	if len(runs) == 0 || at < 0 || at > runs[len(runs)-1].End {
		return nil, nil
	}
	if ins := e.sourceInsert; ins != nil && content != e.original {
		base := e.original
		if ins.runs != nil {
			base = ins.base
		}
		if at == ins.at+ins.removed+runs[len(runs)-1].End-len(utf16.Encode([]rune(base))) {
			return &ins.style, runs
		}
	}
	hit := min(at, runs[len(runs)-1].End-1)
	for i := range runs {
		if r := &runs[i]; hit >= r.Start && hit < r.End {
			return inlineWordStyle(content, runs, hit, r), runs
		}
	}
	return nil, nil
}
