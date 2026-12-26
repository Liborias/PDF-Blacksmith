package main

import (
	"math"
)

// Clip the highlight, never turn a CropBox cut into a synthetic field edge.
func (idx *moveTargets) addFrame(b, box searchRect, rot int, size pageSize, kind snapKind) {
	visible, ok := searchDisplayRect(b, box, rot)
	if !ok {
		return
	}
	frame := scaledFrame(visible, size)
	for _, p := range []textPoint{{b[0], b[1]}, {b[2], b[3]}} {
		for k, x := range pdfPointToText(p, box, rot) {
			if x >= 0 && x <= 1 {
				at := x * [2]float64{size.width, size.height}[k]
				idx.special[k] = append(idx.special[k], frameTarget{snapLine{at: at, kind: kind}, frame})
			}
		}
	}
}

func (idx *moveTargets) addField(obj pdfObject, o snapOptions, box searchRect, rot int, size pageSize) {
	if o.widgets {
		idx.addFrame(obj.Bounds, box, rot, size, snapWidget)
	}
	n := obj.CombCells
	if !o.dividers || n < 2 || n > 4096 {
		return
	}
	b := obj.Bounds
	visible, ok := searchDisplayRect(b, box, rot)
	if !ok {
		return
	}
	frame := scaledFrame(visible, size)
	k := rot / 90 % 2
	for i := 1; i < n; i++ {
		x := b[0] + (b[2]-b[0])*float64(i)/float64(n)
		if x < box[0] || x > box[2] {
			continue
		}
		at := pdfPointToText(textPoint{x, b[1]}, box, rot)[k] * [2]float64{size.width, size.height}[k]
		idx.special[k] = append(idx.special[k], frameTarget{snapLine{at: at, kind: snapDivider}, frame})
	}
}

// Match configureSourceTextFrame in the block's own writing orientation.
// A saved block stores its top and width. Its content supplies the lower edge.
func (idx *moveTargets) addTextFrames(model *textPage, box searchRect, rot int, size pageSize, moving, blocked map[int]bool) {
	type blockFrame struct {
		saved    *storedTextBlock
		bounds   searchRect
		excluded bool
	}
	groups := map[int]*blockFrame{}
	var order []int
	for _, run := range model.Objects {
		b := run.Block
		if b == nil || b.ID <= 0 {
			continue
		}
		f := groups[b.ID]
		if f == nil {
			f = &blockFrame{saved: b}
			groups[b.ID] = f
			order = append(order, b.ID)
		}
		if run.BlockToken == 0 || run.GroupOwner != 0 || moving[run.BlockToken] || blocked[run.BlockToken] || b.Origin != f.saved.Origin || b.Width != f.saved.Width || b.Rotation != f.saved.Rotation || b.FixedWidth != f.saved.FixedWidth || math.Mod(b.Rotation, 90) != 0 {
			f.excluded = true
			continue
		}
		for _, g := range run.Glyphs {
			if rulerRectValid(g.Bounds) {
				f.bounds = unionPageRects(f.bounds, g.Bounds)
			}
		}
	}
	for _, id := range order {
		f := groups[id]
		b := f.saved
		if f.excluded || !rulerRectValid(f.bounds) || !rulerFinite(b.Width) || b.Width < 1 {
			continue
		}
		angle := (int(b.Rotation)%360 + 360) % 360
		w := box[2] - box[0]
		if angle%180 != 0 {
			w = box[3] - box[1]
		}
		// Work in the uncut content bounds so a crop cannot manufacture a new edge.
		start := pdfPointToText(b.Origin, box, angle)
		end := start
		end[0] += b.Width / w
		for _, p := range []textPoint{{f.bounds[0], f.bounds[1]}, {f.bounds[2], f.bounds[3]}} {
			q := pdfPointToText(p, box, angle)
			end[1] = max(end[1], q[1])
			if !b.FixedWidth {
				end[0] = max(end[0], q[0])
			}
		}
		if end[1] <= start[1] {
			continue
		}
		x, y := b.Origin, textPointToPDF(end, box, angle)
		bounds := searchRect{min(x[0], y[0]), min(x[1], y[1]), max(x[0], y[0]), max(x[1], y[1])}
		if rulerRectValid(bounds) {
			idx.addFrame(bounds, box, rot, size, snapFrame)
		}
	}
}
