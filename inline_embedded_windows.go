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
	for _, id := range ids {
		if id == 0xffff {
			return nil, false
		}
	}
	widths := make([]int32, len(ids))
	ok, _, _ := gdi32.NewProc("GetCharWidthI").Call(dc, 0, uintptr(len(ids)), uintptr(unsafe.Pointer(&ids[0])), uintptr(unsafe.Pointer(&widths[0])))
	return widths, ok != 0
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
	widths, ok := embeddedAdvances(dc, s, units)
	if !ok {
		return false
	}
	stops := make([]rect, len(units)+1)
	dx := make([]int32, len(units))
	at := first[0]
	for i := range stops {
		stops[i] = a.sourceCaret(first, at)
		if i > 0 {
			dx[i-1] = stops[i].left - stops[i-1].left
		}
		if i < len(widths) {
			at += float64(widths[i])*s.Size/1000 + s.Tracking
		}
	}
	start, end := inlineSelection(e.handle)
	if start < 0 || end < start || end >= len(stops) {
		return false
	}
	if start == end && e.paintPDFPreview(dc, x, y) {
		e.rowStops = stops
		return true
	}
	font := rowFont(s, max(1, int32(math.Round(s.Size*e.textPixels))))
	if font == 0 {
		return false
	}
	defer gdiDelete.Call(font)
	saved, _, _ := gdi32.NewProc("SaveDC").Call(dc)
	if saved == 0 {
		return false
	}
	defer gdi32.NewProc("RestoreDC").Call(dc, saved)
	c, v := e.clip, a.view
	copied, _, _ := copySurface.Call(dc, uintptr(x), uintptr(y), uintptr(c.right-c.left), uintptr(c.bottom-c.top), v.canvas.dc, uintptr(c.left-v.viewport.left), uintptr(c.top-v.viewport.top), 0x00cc0020)
	if copied == 0 {
		return false
	}
	gdiSelect.Call(dc, font)
	gdi32.NewProc("SetBkMode").Call(dc, 1)
	gdi32.NewProc("SetTextColor").Call(dc, uintptr(s.Color))
	gdi32.NewProc("SetTextAlign").Call(dc, 24)
	baseline := e.pageArea.top - e.rect.top + int32(math.Round(e.firstBaseline*float64(e.pageArea.bottom-e.pageArea.top)/a.textTool.dim[1]))
	drawn, _, _ := gdi32.NewProc("ExtTextOutW").Call(dc, uintptr(stops[0].left), uintptr(baseline), 0, 0, uintptr(unsafe.Pointer(&units[0])), uintptr(len(units)), uintptr(unsafe.Pointer(&dx[0])))
	if drawn == 0 {
		return false
	}
	if start != end {
		box := rect{stops[start].left, stops[start].top, stops[end].left, stops[end].bottom}
		paintTextSelectionTint(dc, box, []searchRect{{0, 0, 1, 1}}, textPoint{1, 1})
	}
	e.rowStops = stops
	return true
}
