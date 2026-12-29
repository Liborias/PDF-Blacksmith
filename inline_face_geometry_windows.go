package main

import (
	"math"
	"slices"
	"strings"
)

// Compare spans rather than their indices. A word selection can split a run,
// and a replacement can merge formerly distinct faces.
func faceChangeOnly(before, after []inlineTextRun) bool {
	i, j, at, changed := 0, 0, 0, false
	for i < len(before) && j < len(after) {
		a, b := before[i], after[j]
		end := min(a.End, b.End)
		if a.Start > at || b.Start > at || end <= at {
			return false
		}
		changed = changed || a.Font != b.Font
		a.Font, a.Start, a.End = b.Font, b.Start, b.End
		if a != b {
			return false
		}
		if before[i].End == end { i++ }
		if b.End == end { j++ }
		at = end
	}
	return changed && i == len(before) && j == len(after)
}

// Carry original kerning and column gaps only for an unchanged, unwrapped
// layout. Project PDF origins onto the baseline, independent of screen zoom.
func (a *app) anchorFaceChange(b *textBlockEdit) {
	p, e := &a.textTool, &a.textTool.inline
	if b.Text != e.original || b.Wrap || e.initialFixedWidth || b.Align != "left" ||
		e.initialStyle.alignment != 0 || b.Leading != e.initialStyle.leading ||
		len(b.Lines) == 0 || len(e.glyphPositions) == 0 || p.model == nil ||
		!faceChangeOnly(e.sourceRuns, b.Runs) {
		return
	}
	lines := strings.Split(b.Text, "\n")
	if len(lines) != len(b.Lines) { return }
	steps := make([][]float64, len(lines))
	runs := slices.Clone(b.Runs)
	var previous textPoint
	var sine, cosine float64
	k, offset, j := 0, 0, 0
	for row, line := range lines {
		steps[row] = []float64{}
		for col, ch := range []rune(line) {
			if ch > 0xffff || ch == '\t' || k >= len(e.glyphPositions) { return }
			g := e.glyphPositions[k]
			if !g.original || g.start != offset || g.end != offset+1 || g.line != row ||
				g.glyph.run < 0 || g.glyph.run >= len(p.model.Objects) { return }
			src := p.model.Objects[g.glyph.run]
			if g.glyph.index < 0 || g.glyph.index >= len(src.Glyphs) { return }
			origin := src.lineOrigin(src.Glyphs[g.glyph.index].Origin)
			if col == 0 {
				sine, cosine = math.Sincos(src.angle()*math.Pi/180)
			} else {
				dx, dy := origin[0]-previous[0], origin[1]-previous[1]
				delta := dx*cosine + dy*sine
				if math.Abs(delta) > 20000 || math.Abs(dy*cosine-dx*sine) > .05 { return }
				steps[row] = append(steps[row], delta)
			}
			// RichEdit rounds to twips. Recover the actual PDF size for output.
			for j < len(runs) && runs[j].End <= offset { j++ }
			if j >= len(runs) { return }
			if size := src.nominalSize(); size >= 1 && size <= 600 && math.Abs(size-runs[j].Size) <= .025001 {
				runs[j].Size = size
			}
			previous = origin
			k++
			offset++
		}
		offset++ // paragraph break
	}
	if k == len(e.glyphPositions) {
		b.SourceSteps, b.Runs = steps, runs
	}
}
