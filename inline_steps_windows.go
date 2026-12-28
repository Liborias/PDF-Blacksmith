package main

import (
	"math"
	"slices"
	"syscall"
	"unsafe"
)

type inlineNumberRange struct{ low, high, step float64 }

func (a *app) inlineNumber(h uintptr) inlineNumberRange {
	p := &a.textTool
	switch h {
	case 0:
		return inlineNumberRange{}
	case p.size:
		return inlineNumberRange{1, 600, .5}
	case p.width:
		return inlineNumberRange{1, 20000, 1}
	case p.leading:
		return inlineNumberRange{.7, 5, .05}
	case p.tracking:
		return inlineNumberRange{-72, 72, .05}
	case p.baselineShift:
		return inlineNumberRange{-baselineShiftLimit, baselineShiftLimit, .5}
	case p.charScale:
		return inlineNumberRange{minCharScale, maxCharScale, 1}
	case p.wordSpace:
		return inlineNumberRange{minWordSpace, maxWordSpace, .5}
	case p.paragraphFields[paragraphBefore], p.paragraphFields[paragraphAfter]:
		return inlineNumberRange{0, maxParagraphSpace, .5}
	case p.paragraphFields[paragraphLeft], p.paragraphFields[paragraphRight]:
		return inlineNumberRange{0, maxSideIndent, 1}
	case p.paragraphFields[paragraphFirst]:
		return inlineNumberRange{-maxFirstIndent, maxFirstIndent, 1}
	}
	return inlineNumberRange{}
}

func (r inlineNumberRange) next(value float64, direction int) float64 {
	return min(r.high, max(r.low, math.Round((value+float64(direction)*r.step)*100)/100))
}

// Measure in font units so zoom and DPI cannot affect paragraph geometry.
// A subset may lack 'n'. Half an em is the fallback in that case.
func indentAdvance(r inlineTextRun, units int32) float64 {
	if units <= 0 {
		units = 500
	}
	scale := r.HorizontalScale
	if scale <= 0 {
		scale = 100
	}
	return max(.05, math.Round((r.Size*float64(units)*scale/100000+r.Tracking)*20)/20)
}

func (a *app) inlineIndentStep() float64 {
	e := &a.textTool.inline
	at, _ := inlineSelection(e.handle)
	content := e.value()
	r, _ := e.insertionAt(content, at)
	if r == nil {
		for _, run := range a.inlineRuns(content) {
			if at >= run.Start && at <= run.End {
				r = &run
				if at < run.End {
					break
				}
			}
		}
	}
	if r == nil || r.Size <= 0 {
		s := a.inlineStyle()
		r = &inlineTextRun{Font: s.font, Size: s.size, Bold: s.bold, Italic: s.italic, Tracking: s.tracking}
	}
	dc, _, _ := user32.NewProc("GetDC").Call(e.handle)
	if dc != 0 {
		defer user32.NewProc("ReleaseDC").Call(e.handle, dc)
		if widths, ok := embeddedAdvances(dc, *r, []uint16{'n'}); ok {
			return indentAdvance(*r, widths[0])
		}
	}
	return indentAdvance(*r, 0)
}

func (a *app) stepInlineNumber(h uintptr, direction int) {
	p, e := &a.textTool, &a.textTool.inline
	spec := a.inlineNumber(h)
	if frame := a.inlineCurrent(); frame == nil || !frame.editable || a.busy || e.loading || spec.step == 0 {
		return
	}
	setFocus.Call(h)
	if e.layoutPosted {
		a.finishInlineLayout(e.layoutControl)
	}
	i := slices.Index(p.paragraphFields[:], h)
	if i >= paragraphLeft {
		if a.applyPendingParagraphSpacing(h) {
			a.applyParagraphMetric(i, float64(direction)*a.inlineIndentStep(), true)
		}
		return
	}
	value, ok := readTextNumber(h, spec.low, spec.high)
	if !ok {
		switch h {
		case p.size:
			value = e.initialStyle.size
		case p.width:
			value = e.bounds[2] - e.bounds[0]
		case p.leading:
			value = e.initialStyle.leading
		case p.charScale:
			value = 100
		default:
			value = 0
		}
	}
	next := spec.next(value, direction)
	if ok && next == value {
		return
	}
	// Suppress synchronous EN_CHANGE and dispatch exactly once, including
	// when the edit is hosted by a scrollable property section.
	e.loading = true
	setText(h, formatTextNumber(next))
	e.loading = false
	a.inlineControlChange(h)
	if e.layoutPosted {
		a.finishInlineLayout(h)
	}
	if i >= 0 {
		a.applyPendingParagraphSpacing(h)
	}
	if h == p.wordSpace {
		a.applyPendingWordSpace()
	}
}

var inlineStepSubclass uintptr

func init() { inlineStepSubclass = syscall.NewCallback(inlineStepProc) }

func (a *app) installInlineSteps() {
	p := &a.textTool
	for _, h := range append([]uintptr{p.size, p.width, p.leading, p.tracking, p.baselineShift, p.charScale, p.wordSpace}, p.paragraphFields[:]...) {
		if h == 0 {
			continue
		}
		comctl32.NewProc("SetWindowSubclass").Call(h, inlineStepSubclass, 1, 0)
		sendMessage.Call(h, 0xd3, 3, uintptr(a.scale(3))|uintptr(a.scale(18))<<16)
	}
}

func (a *app) stepArea(b rect) rect {
	b.left = b.right - int32(a.scale(17))
	return b
}

func inlineStepProc(h uintptr, msg uint32, w, l, id, data uintptr) uintptr {
	a := window
	var b rect
	if a != nil {
		switch msg {
		case 0x0020: // WM_SETCURSOR. The two arrows are painted inside an EDIT.
			if uint16(l) == 1 {
				var pt point
				user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pt)))
				user32.NewProc("ScreenToClient").Call(h, uintptr(unsafe.Pointer(&pt)))
				getClientRect.Call(h, uintptr(unsafe.Pointer(&b)))
				if contains(a.stepArea(b), pt.x, pt.y) {
					cursor, _, _ := user32.NewProc("LoadCursorW").Call(0, 32512)
					user32.NewProc("SetCursor").Call(cursor)
					return 1
				}
			}
		case 0x0100:
			if w == 0x26 || w == 0x28 {
				direction := 1
				if w == 0x28 {
					direction = -1
				}
				a.stepInlineNumber(h, direction)
				return 0
			}
		case 0x0201, 0x0203, wmPaint:
			getClientRect.Call(h, uintptr(unsafe.Pointer(&b)))
			b = a.stepArea(b)
			if msg != wmPaint && contains(b, int32(int16(l)), int32(int16(l>>16))) {
				direction := 1
				if int32(int16(l>>16)) >= b.bottom/2 {
					direction = -1
				}
				a.stepInlineNumber(h, direction)
				return 0
			}
		}
	}
	result, _, _ := defSubclass.Call(h, uintptr(msg), w, l)
	if msg == 0x0082 {
		comctl32.NewProc("RemoveWindowSubclass").Call(h, inlineStepSubclass, id)
	}
	if msg == wmPaint && a != nil && b.bottom >= 12 && b.left > 0 {
		dc, _, _ := user32.NewProc("GetDC").Call(h)
		if dc == 0 {
			return result
		}
		defer user32.NewProc("ReleaseDC").Call(h, dc)
		ink := textColor
		if enabled, _, _ := user32.NewProc("IsWindowEnabled").Call(h); enabled == 0 {
			ink = disabledColor
		}
		mid, cx := b.bottom/2, (b.left+b.right)/2
		fillColor(dc, rect{b.left, 1, b.right - 1, b.bottom - 1}, inputColor)
		fillColor(dc, rect{b.left, 1, b.left + 1, b.bottom - 1}, divider)
		fillColor(dc, rect{b.left, mid, b.right - 1, mid + 1}, divider)
		height := min(int32(a.scale(4)), mid/2)
		for i := int32(0); i < height; i++ {
			y := (mid-height)/2 + i
			fillColor(dc, rect{cx - i, y, cx + i + 1, y + 1}, ink)
			fillColor(dc, rect{cx - i, b.bottom - y - 1, cx + i + 1, b.bottom - y}, ink)
		}
	}
	return result
}
