package main

import (
	"math"
	"syscall"
	"unsafe"
)

// The private PDF face already incorporates the horizontal text matrix.
// Measure at 1000 em units and round cumulative origins, never individual
// screen advances. Long narrow rows otherwise drift by several characters.
func embeddedAdvances(dc uintptr, style inlineTextRun, units []uint16) ([]int32, bool) {
	return rowAdvances(dc, style, units, nil)
}

// Only replace missing glyphs. Losing the complete row measurement here
// would send mouse hits to RichEdit's uncompressed substitute font.
func rowAdvances(dc uintptr, style inlineTextRun, units []uint16, fallback []bool) ([]int32, bool) {
	if len(units) == 0 {
		return nil, false
	}
	font := rowFont(style, 1000)
	if font == 0 {
		return nil, false
	}
	defer gdiDelete.Call(font)
	old, _, _ := gdiSelect.Call(dc, font)
	if old == 0 {
		return nil, false
	}
	defer gdiSelect.Call(dc, old)
	var name [64]uint16
	gdi32.NewProc("GetTextFaceW").Call(dc, 64, uintptr(unsafe.Pointer(&name[0])))
	if syscall.UTF16ToString(name[:]) != style.Font {
		return nil, false
	}
	ids := make([]uint16, len(units))
	n, _, _ := gdi32.NewProc("GetGlyphIndicesW").Call(dc, uintptr(unsafe.Pointer(&units[0])), uintptr(len(units)), uintptr(unsafe.Pointer(&ids[0])), 1)
	if int(n) != len(units) {
		return nil, false
	}
	var missing []uint16
	for i, id := range ids {
		if id == 0xffff || id == 0 {
			if fallback == nil {
				return nil, false
			}
			fallback[i] = true
			missing = append(missing, units[i])
			ids[i] = 0
		}
	}
	widths := make([]int32, len(ids))
	ok, _, _ := gdi32.NewProc("GetCharWidthI").Call(dc, 0, uintptr(len(ids)), uintptr(unsafe.Pointer(&ids[0])), uintptr(unsafe.Pointer(&widths[0])))
	if ok == 0 {
		return nil, false
	}
	if len(missing) > 0 {
		// Arial is metrically compatible with the bundled Liberation Sans.
		style.Font = "Arial"
		other, found := embeddedAdvances(dc, style, missing)
		if !found {
			return nil, false
		}
		for i, sub := range fallback {
			if sub {
				widths[i] = other[0]
				other = other[1:]
			}
		}
	}
	return widths, true
}

func rowFont(s inlineTextRun, height int32) uintptr {
	font, _, _ := gdi32.NewProc("CreateFontW").Call(uintptr(-height), 0, 0, 0, 400+300*uintptr(boolFlag(s.Bold)), 0, 0, 0, 1, 0, 0, 4, 0, uintptr(unsafe.Pointer(wideString(s.Font))))
	return font
}

func (a *app) inlineMouseOffset(x, y int32) int {
	e := &a.textTool.inline
	if e.pristine || len(e.rowStops) == 0 {
		return a.originalInlinePosition(x, y)
	}
	for i := 1; i < len(e.rowStops); i++ {
		if 2*(x-e.rect.left) < e.rowStops[i-1].left+e.rowStops[i].left {
			return i - 1
		}
	}
	return len(e.rowStops) - 1
}

// Only use this fast path for a verified insertion into a simple embedded
// Latin row. Keep RichEdit for shaping, fallback fonts and complex layout.
func (a *app) paintEmbeddedRow(dc uintptr, x, y int32) bool {
	e := &a.textTool.inline
	if e.sourceInsert == nil || e.fixedWidth || e.hasParagraphSpacing || e.previewStyle.alignment != 0 || len(e.glyphPositions) == 0 || e.textPixels <= 0 {
		return false
	}
	first := e.glyphPositions[0].cell
	if first[3] <= first[1] {
		return false
	}
	content := e.value()
	runs := e.sourceInsertionRuns(content)
	if len(runs) != 1 {
		return false
	}
	s := runs[0]
	if e.fontHandles[s.Font] == 0 || s.Italic || s.Script != 0 || s.SmallCaps || s.Underline || s.Strike || s.BaselineShift != 0 || s.WordSpace != 0 || s.HorizontalScale != 0 && s.HorizontalScale != 100 {
		return false
	}
	for _, c := range content {
		if c < 32 || c > 0x024f {
			return false
		}
	}
	units := syscall.StringToUTF16(content)
	units = units[:len(units)-1]
	if len(units) == 0 || len(units) > 4096 {
		return false
	}
	fallback := make([]bool, len(units))
	widths, ok := rowAdvances(dc, s, units, fallback)
	if !ok {
		return false
	}
	stops := make([]rect, len(units)+1)
	origins := make([]float64, len(stops))
	at := first[0]
	for i := range stops {
		stops[i] = a.sourceCaret(first, at)
		origins[i] = at * e.textPixels
		if i < len(widths) {
			at += float64(widths[i])*s.Size/1000 + s.Tracking
		}
	}
	start, end := inlineSelection(e.handle)
	if start < 0 || end < start || end >= len(stops) {
		return false
	}
	// The selection is an overlay. It must not switch an already rendered
	// PDF row back to the native text rasterizer.
	b := e.live.image
	ready := b != nil && !e.layoutPosted && b.width == int(e.clip.right-e.clip.left) && b.height == int(e.clip.bottom-e.clip.top)
	if !ready || drawBitmap(dc, b, int(x), int(y), b.width, b.height) <= 0 {
		if !a.paintRowDraft(dc, x, y, s, units, origins, fallback) {
			return false
		}
	}
	focus, _, _ := user32.NewProc("GetFocus").Call()
	if start != end && focus == e.handle {
		box := rect{stops[start].left, stops[start].top, stops[end].left, stops[end].bottom}
		paintTextSelectionTint(dc, box, []searchRect{{0, 0, 1, 1}}, textPoint{1, 1})
	}
	e.rowStops = stops
	return true
}

// Supersample the transient row on the same backdrop before presenting
// it. Avoid a frame with only the background between successive characters.
func (a *app) paintRowDraft(dc uintptr, x, y int32, s inlineTextRun, units []uint16, origins []float64, fallback []bool) bool {
	e, v := &a.textTool.inline, a.view
	c := e.clip
	w, h := c.right-c.left, c.bottom-c.top
	if w <= 0 || h <= 0 {
		return false
	}
	scale := int32(1)
	if int64(w)*int64(h) <= 512*1024 && w <= 4096 && h <= 1024 && s.Size*e.textPixels <= 96 {
		scale = 4
	}
	var draft viewportSurface
	if !draft.ensure(dc, w*scale, h*scale) {
		return false
	}
	defer draft.close()
	stretch := gdi32.NewProc("StretchBlt")
	gdi32.NewProc("SetStretchBltMode").Call(draft.dc, 3)
	ok, _, _ := stretch.Call(draft.dc, 0, 0, uintptr(w*scale), uintptr(h*scale), v.canvas.dc, uintptr(c.left-v.viewport.left), uintptr(c.top-v.viewport.top), uintptr(w), uintptr(h), 0x00cc0020)
	if ok == 0 {
		return false
	}
	font := rowFont(s, max(1, int32(math.Round(s.Size*e.textPixels*float64(scale)))))
	if font == 0 {
		return false
	}
	defer gdiDelete.Call(font)
	old, _, _ := gdiSelect.Call(draft.dc, font)
	if old == 0 {
		return false
	}
	defer gdiSelect.Call(draft.dc, old)
	gdi32.NewProc("SetBkMode").Call(draft.dc, 1)
	gdi32.NewProc("SetTextColor").Call(draft.dc, uintptr(s.Color))
	gdi32.NewProc("SetTextAlign").Call(draft.dc, 24)
	baseline := (e.pageArea.top-c.top)*scale + int32(math.Round(e.firstBaseline*float64(e.pageArea.bottom-e.pageArea.top)*float64(scale)/a.textTool.dim[1]))
	// Round positions only at the raster scale, including fractional advances.
	dx := make([]int32, len(units))
	origin := int32(math.Round(origins[0] * float64(scale)))
	prev := origin
	for i := range dx {
		next := int32(math.Round(origins[i+1] * float64(scale)))
		dx[i] = next - prev
		prev = next
	}
	var other uintptr
	for i := 0; i < len(units); {
		j := i + 1
		for j < len(units) && fallback[j] == fallback[i] {
			j++
		}
		if fallback[i] {
			if other == 0 {
				s.Font = "Arial"
				other = rowFont(s, max(1, int32(math.Round(s.Size*e.textPixels*float64(scale)))))
				if other == 0 {
					return false
				}
				defer gdiDelete.Call(other)
			}
			gdiSelect.Call(draft.dc, other)
		}
		at := int32(math.Round(origins[i] * float64(scale)))
		drawn, _, _ := gdi32.NewProc("ExtTextOutW").Call(draft.dc, uintptr((e.pageArea.left-c.left)*scale+at), uintptr(baseline), 0, 0, uintptr(unsafe.Pointer(&units[i])), uintptr(j-i), uintptr(unsafe.Pointer(&dx[i])))
		if fallback[i] {
			gdiSelect.Call(draft.dc, font)
		}
		if drawn == 0 {
			return false
		}
		i = j
	}
	saved, _, _ := gdi32.NewProc("SaveDC").Call(dc)
	if saved == 0 {
		return false
	}
	defer gdi32.NewProc("RestoreDC").Call(dc, saved)
	gdi32.NewProc("SetStretchBltMode").Call(dc, 4) // HALFTONE
	gdi32.NewProc("SetBrushOrgEx").Call(dc, 0, 0, 0)
	ok, _, _ = stretch.Call(dc, uintptr(x), uintptr(y), uintptr(w), uintptr(h), draft.dc, 0, 0, uintptr(w*scale), uintptr(h*scale), 0x00cc0020)
	return ok != 0
}
