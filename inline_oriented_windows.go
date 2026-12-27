package main

import (
	"math"
	"unicode/utf16"
	"unsafe"
)

// Coordinates in this frame are pixels along the baseline and down from it.
// The origin stays on the first PDF glyph, even when the frame grows left/up.
type orientedInline struct {
	x, y, c, s float64
	stops      []textPoint
	heights    []float64
	chars      []uint16
	runs       []inlineTextRun
	extent     searchRect
}

func (o *orientedInline) page(u, v float64) textPoint {
	return textPoint{o.x + u*o.c - v*o.s, o.y + u*o.s + v*o.c}
}
func (o *orientedInline) local(x, y float64) textPoint {
	x -= o.x
	y -= o.y
	return textPoint{x*o.c + y*o.s, y*o.c - x*o.s}
}
func (o *orientedInline) quad(b searchRect, box rect) [4]point {
	var q [4]point
	for i, p := range []textPoint{{b[0], b[1]}, {b[2], b[1]}, {b[2], b[3]}, {b[0], b[3]}} {
		r := o.page(p[0], p[1])
		q[i] = point{int32(math.Round(r[0])) - box.left, int32(math.Round(r[1])) - box.top}
	}
	return q
}
func orientedRegion(q [4]point) uintptr {
	region, _, _ := gdi32.NewProc("CreatePolygonRgn").Call(uintptr(unsafe.Pointer(&q[0])), 4, 1)
	return region
}
func (o *orientedInline) clipWindow(region uintptr, box rect) {
	p := orientedRegion(o.quad(o.extent, box))
	if p != 0 {
		gdi32.NewProc("CombineRgn").Call(region, region, p, 1)
		gdiDelete.Call(p)
	}
}
func orientedBox(q [4]point) rect {
	r := rect{q[0].x, q[0].y, q[0].x, q[0].y}
	for _, p := range q {
		r.left = min(r.left, p.x)
		r.right = max(r.right, p.x)
		r.top = min(r.top, p.y)
		r.bottom = max(r.bottom, p.y)
	}
	return r
}

func (o *orientedInline) hit(e *inlineTextEditor, x, y int32) int {
	p := o.local(float64(x), float64(y))
	best, at, hit := math.Inf(1), 0, 0
	for i := 0; i < len(o.chars); i++ {
		if o.chars[i] == '\n' {
			continue
		}
		a, b := o.stops[i], o.stops[i+1]
		dy := math.Abs(p[1] - a[1] + .3*o.heights[i])
		distance := 4*dy + max(0., a[0]-p[0], p[0]-b[0])
		if distance < best {
			at, hit, best = i, i, distance
			if p[0] > (a[0]+b[0])/2 {
				at++
			}
		}
	}
	if at < len(o.chars) && at > 0 && o.chars[at] >= 0xdc00 && o.chars[at] <= 0xdfff {
		at++
	}
	if e.pristine {
		e.caretAffinity = hit
		for i := range e.sourceRuns {
			r := &e.sourceRuns[i]
			if hit >= r.Start && hit < r.End {
				e.clickedRun, e.clickedOffset = e.wordStyle(hit, r), at
				break
			}
		}
	}
	return at
}

func orientedFont(r inlineTextRun, em int32) uintptr {
	h, _, _ := gdi32.NewProc("CreateFontW").Call(uintptr(-em), 0, 0, 0, 400+300*uintptr(boolFlag(r.Bold)), uintptr(boolFlag(r.Italic)), uintptr(boolFlag(r.Underline)), uintptr(boolFlag(r.Strike)), 1, 0, 0, 4, 0, uintptr(unsafe.Pointer(wideString(r.Font))))
	return h
}

func (a *app) layoutOriented(frame *inlineTextFrame, style inlineTextStyle, content string, scale float64) bool {
	p, e := &a.textTool, &a.textTool.inline
	if frame.newBounds != nil || p.model == nil || len(frame.flow.paragraphs) == 0 || len(frame.flow.paragraphs[0]) == 0 || len(frame.flow.paragraphs[0][0].glyphs) == 0 {
		return false
	}
	first := frame.flow.paragraphs[0][0].glyphs[0]
	run := p.model.Objects[first.run]
	angle := run.angle()
	if frame.stored != nil {
		angle = frame.stored.Rotation
	}
	delta := math.Remainder(float64(p.rotation)-angle, 360)
	if math.Abs(delta) <= .01 || first.index < 0 || first.index >= len(run.Glyphs) {
		return false
	}
	o := &orientedInline{chars: utf16.Encode([]rune(content))}
	o.s, o.c = math.Sincos(delta * math.Pi / 180)
	area := e.pageArea
	sy := float64(area.bottom-area.top) / p.dim[1]
	origin := pdfPointToText(run.lineOrigin(run.Glyphs[first.index].Origin), p.model.Boxes[p.pick.box], p.rotation)
	o.x = float64(area.left) + origin[0]*float64(area.right-area.left)
	o.y = float64(area.top) + origin[1]*float64(area.bottom-area.top)
	if e.pristine {
		o.runs = e.sourceRuns
	} else {
		o.runs = a.inlineRuns(content)
	}
	n := len(o.chars)
	o.stops = make([]textPoint, n+1)
	o.heights = make([]float64, n+1)
	em := max(1., style.size*scale)
	o.heights[0] = em
	dc, _, _ := user32.NewProc("GetDC").Call(e.handle)
	if dc != 0 {
		defer user32.NewProc("ReleaseDC").Call(e.handle, dc)
	}
	for _, r := range o.runs {
		if r.Start < 0 || r.End > n || r.End <= r.Start {
			continue
		}
		size := max(1., r.Size*scale)
		advance := make([]int32, r.End-r.Start)
		font := orientedFont(r, 1000)
		if dc != 0 && font != 0 {
			old, _, _ := gdiSelect.Call(dc, font)
			var extent point
			gdi32.NewProc("GetTextExtentExPointW").Call(dc, uintptr(unsafe.Pointer(&o.chars[r.Start])), uintptr(len(advance)), 0, 0, uintptr(unsafe.Pointer(&advance[0])), uintptr(unsafe.Pointer(&extent)))
			gdiSelect.Call(dc, old)
		}
		if font != 0 {
			gdiDelete.Call(font)
		}
		prev := int32(0)
		for j, ext := range advance {
			i := r.Start + j
			width := float64(ext-prev) * size / 1000
			prev = ext
			if width <= 0 {
				width = .5 * size
			}
			o.heights[i], o.heights[i+1] = size, size
			u, v := o.stops[i][0], o.stops[i][1]
			if o.chars[i] == '\n' {
				u, v = 0, v+size*style.leading
			} else {
				if r.HorizontalScale > 0 { width *= r.HorizontalScale/100 }
				if o.chars[i] == ' ' { width += r.WordSpace*scale }
				u += width + r.Tracking*scale
			}
			o.stops[i+1] = textPoint{u, v}
		}
	}
	if !e.pristine && e.metric.runs != nil {
		layouts,ok := a.previewParagraphs(content)
		if !ok { return true }
		if saved:=frame.stored; saved!=nil && len(saved.ParagraphSpacing)>0 {
			firstLayout:=saved.ParagraphSpacing[0]
			at := o.page(-(firstLayout.Left+firstLayout.First)*scale,-firstLayout.Before*scale)
			o.x, o.y = at[0], at[1]
		}
		o.metricLayout(layouts,scale,style.width,style.leading,e.fixedWidth)
	}
	if e.pristine {
		measured := append([]textPoint(nil), o.stops...)
		// Use measured PDF origins for clicks before the first change.
		for _, g := range e.glyphPositions {
			if !g.hasOrigin || g.start >= n || g.end > n {
				continue
			}
			old := measured[g.start]
			at := o.local(float64(area.left)+g.origin[0]*scale, float64(area.top)+g.origin[1]*sy)
			for i := g.start; i <= g.end; i++ {
				o.stops[i][0] = measured[i][0] + at[0] - old[0]
				o.stops[i][1] = measured[i][1] + at[1] - old[1]
			}
		}
	}
	pad := float64(max(2, a.scale(2)))
	o.extent = searchRect{-pad, -em - pad, pad, .35*em + pad}
	for i, s := range o.stops {
		o.extent[0] = min(o.extent[0], s[0]-pad)
		o.extent[1] = min(o.extent[1], s[1]-o.heights[i]-pad)
		o.extent[2] = max(o.extent[2], s[0]+pad+2)
		o.extent[3] = max(o.extent[3], s[1]+.35*o.heights[i]+pad)
	}
	box := orientedBox(o.quad(o.extent, rect{}))
	width := max(1., (o.extent[2]-o.extent[0])/scale)
	if e.fixedWidth && style.width > 0 {
		width = style.width
	}
	if e.oriented == nil || e.rect != box || e.pristine || e.oriented.x != o.x || e.oriented.y != o.y || e.oriented.s != o.s || e.oriented.c != o.c {
		e.discardPreview()
	}
	e.oriented = o
	e.bounds = searchRect{0, 0, width, (o.extent[3] - o.extent[1]) / scale}
	if !a.view.positionInlineWindow(e, box, area) {
		return true
	}
	if !e.visible {
		e.visible = true
		showWindow.Call(e.handle, 5)
	}
	// Equal length replacements and angle-preserving changes can leave
	// both the window bounds and its region unchanged.
	invalidate(e.handle)
	if e.live.image == nil {
		e.queuePreview()
	}
	return true
}

func (o *orientedInline) draft(dc uintptr, box rect) {
	saved, _, _ := gdi32.NewProc("SaveDC").Call(dc)
	if saved == 0 {
		return
	}
	defer gdi32.NewProc("RestoreDC").Call(dc, saved)
	xf := [6]float32{float32(o.c), float32(o.s), float32(-o.s), float32(o.c), float32(o.x) - float32(box.left), float32(o.y) - float32(box.top)}
	gdi32.NewProc("SetGraphicsMode").Call(dc, 2)
	if ok, _, _ := gdi32.NewProc("SetWorldTransform").Call(dc, uintptr(unsafe.Pointer(&xf[0]))); ok == 0 {
		return
	}
	gdi32.NewProc("SetBkMode").Call(dc, 1)
	gdi32.NewProc("SetTextAlign").Call(dc, 24)
	for _, r := range o.runs {
		if r.Start < 0 || r.End > len(o.chars) || r.End <= r.Start {
			continue
		}
		font := orientedFont(r, max(1, int32(math.Round(o.heights[r.Start]))))
		if font == 0 {
			continue
		}
		old, _, _ := gdiSelect.Call(dc, font)
		gdi32.NewProc("SetTextColor").Call(dc, uintptr(r.Color))
		for i := r.Start; i < r.End; {
			if o.chars[i] == '\n' {
				i++
				continue
			}
			j := i
			var dx []int32
			for j < r.End && o.chars[j] != '\n' {
				dx = append(dx, int32(math.Round(o.stops[j+1][0])-math.Round(o.stops[j][0])))
				j++
			}
			at := o.stops[i]
			gdi32.NewProc("ExtTextOutW").Call(dc, uintptr(int32(math.Round(at[0]))), uintptr(int32(math.Round(at[1]))), 0, 0, uintptr(unsafe.Pointer(&o.chars[i])), uintptr(j-i), uintptr(unsafe.Pointer(&dx[0])))
			i = j
		}
		gdiSelect.Call(dc, old)
		gdiDelete.Call(font)
	}
}

func (a *app) paintOriented(dc uintptr, x, y int32) {
	e, v := &a.textTool.inline, a.view
	o, c := e.oriented, e.clip
	w, h := c.right-c.left, c.bottom-c.top
	target, box := dc, e.rect
	buffered := e.composite.ensure(dc, w, h)
	if buffered {
		target, box = e.composite.dc, c
	}
	b := e.live.image
	done := !e.pristine && !e.layoutPosted && b != nil && b.width == int(w) && b.height == int(h) && drawBitmap(target, b, int(c.left-box.left), int(c.top-box.top), int(w), int(h)) > 0
	if !done {
		if v.canvas.dc == 0 {
			// No valid background yet. The next canvas paint invalidates us.
			return
		}
		copySurface.Call(target, uintptr(c.left-box.left), uintptr(c.top-box.top), uintptr(w), uintptr(h), v.canvas.dc, uintptr(c.left-v.viewport.left), uintptr(c.top-v.viewport.top), 0x00cc0020)
		if !e.pristine {
			o.draft(target, box)
		}
	}
	if buffered {
		defer copySurface.Call(dc, uintptr(x), uintptr(y), uintptr(w), uintptr(h), target, 0, 0, 0x00cc0020)
	}
	focus, _, _ := user32.NewProc("GetFocus").Call()
	if focus != e.handle {
		e.stopCaretBlink()
		return
	}
	e.suppressNativeCaret()
	start, end := inlineSelection(e.handle)
	if start < 0 || end >= len(o.stops) {
		return
	}
	if start == end {
		p, em := o.stops[start], o.heights[start]
		q := o.quad(searchRect{p[0], p[1] - .8*em, p[0] + float64(max(1, a.scale(1))), p[1] + .2*em}, box)
		if e.showBlinkFrame(orientedBox(q)) {
			region := orientedRegion(q)
			brush, _, _ := gdi32.NewProc("CreateSolidBrush").Call(selectionColor.win())
			gdi32.NewProc("FillRgn").Call(target, region, brush)
			gdiDelete.Call(brush)
			gdiDelete.Call(region)
		}
		return
	}
	e.stopCaretBlink()
	for i := start; i < end; {
		if o.chars[i] == '\n' {
			i++
			continue
		}
		p, em := o.stops[i], o.heights[i]
		j := i + 1
		for j < end && o.chars[j] != '\n' && math.Abs(o.stops[j][1]-p[1]) < 1 {
			em = max(em, o.heights[j])
			j++
		}
		q := o.quad(searchRect{p[0], p[1] - .8*em, o.stops[j][0], p[1] + .2*em}, box)
		region := orientedRegion(q)
		save, _, _ := gdi32.NewProc("SaveDC").Call(target)
		if save != 0 && region != 0 {
			gdi32.NewProc("ExtSelectClipRgn").Call(target, region, 1)
			paintTextSelectionTint(target, orientedBox(q), []searchRect{{0, 0, 1, 1}}, textPoint{1, 1})
		}
		if save != 0 {
			gdi32.NewProc("RestoreDC").Call(target, save)
		}
		if region != 0 {
			gdiDelete.Call(region)
		}
		i = j
	}
}
