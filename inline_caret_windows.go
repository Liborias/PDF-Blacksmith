package main

import (
	"math"
	"unsafe"
)

// A glyph's ink can be much smaller than its advance, especially a space.
// Use adjacent origins on one row, leaving selection highlighting unchanged.
func setInlineCell(items []inlineGlyphPosition, x, baseline, em, right float64) {
	if em <= 0 || len(items) == 0 {
		return
	}
	i := len(items) - 1
	g := &items[i]
	g.cell = searchRect{x, baseline - .8*em, max(right, x+.05*em), baseline + .2*em}
	if i > 0 {
		prev := &items[i-1]
		if g.line == prev.line && prev.cell[3] > prev.cell[1] && x > prev.cell[0] && x-prev.cell[2] < .6*em {
			prev.cell[2] = x
		}
	}
}

func (a *app) sourceCaret(cell searchRect, x float64) rect {
	p := &a.textTool
	e := &p.inline
	if p.dim[0] <= 0 || p.dim[1] <= 0 {
		return rect{}
	}
	area := e.pageArea
	sx, sy := float64(area.right-area.left)/p.dim[0], float64(area.bottom-area.top)/p.dim[1]
	left := area.left - e.rect.left + int32(math.Round(x*sx))
	top := area.top - e.rect.top + int32(math.Round(cell[1]*sy))
	return rect{left, top, left + int32(max(1, a.scale(1))), top + int32(max(1., math.Round((cell[3]-cell[1])*sy)))}
}

const inlineCaretTimer = 0x5043

type inlineCaretBlink struct {
	active, off bool
	area        rect
	offset      int
}

func (e *inlineTextEditor) stopCaretBlink() {
	if e.caretBlink.active {
		user32.NewProc("KillTimer").Call(e.handle, inlineCaretTimer)
	}
	e.caretBlink = inlineCaretBlink{}
}

// Read the current UTF-16 position without moving the native selection.
func (a *app) typingCaret() (rect, bool) {
	e := &a.textTool.inline
	start, end := inlineSelection(e.handle)
	if start != end || e.textPixels <= 0 {
		return rect{}, false
	}
	pos, ok := inlineBaselineAt(e.handle, start)
	if !ok {
		return rect{}, false
	}
	f := readInlineFormat(e.handle)
	if ins := e.sourceInsert; ins != nil && start > ins.at {
		if runs := e.sourceInsertionRuns(a.inlineValue()); len(runs) > 0 {
			for _, r := range runs {
				if r.Start < start && start <= r.End {
					f = e.characterFormat(r, inlineBaseMask|inlineExtraMask)
					break
				}
			}
		}
	}
	if f.height <= 0 || f.effects&inlineScript != 0 || f.offset != 0 {
		return rect{}, false
	}
	em := float64(f.height) * e.textPixels / 20
	top := pos.y - int32(math.Round(.8*em))
	r := rect{pos.x, top, pos.x + int32(max(1, a.scale(1))), top + int32(max(1., math.Round(em)))}
	if r.right <= e.clip.left-e.rect.left || r.left >= e.clip.right-e.rect.left || r.bottom <= e.clip.top-e.rect.top || r.top >= e.clip.bottom-e.rect.top {
		return rect{}, false
	}
	return r, true
}

func (a *app) paintTypingCaret(dc uintptr) {
	e := &a.textTool.inline
	focus, _, _ := user32.NewProc("GetFocus").Call()
	if focus != e.handle {
		e.stopCaretBlink()
		return
	}
	r, ok := a.typingCaret()
	if len(e.rowStops) > 0 {
		start, end := inlineSelection(e.handle)
		if start == end && start >= 0 && start < len(e.rowStops) {
			r = e.rowStops[start]
			ok = true
		}
	}
	if !ok {
		e.stopCaretBlink()
		if e.caretHidden {
			user32.NewProc("ShowCaret").Call(e.handle)
			e.caretHidden = false
		}
		return
	}
	e.suppressNativeCaret()
	if e.showBlinkFrame(r) {
		fillColor(dc, r, selectionColor)
	}
}

func (e *inlineTextEditor) showBlinkFrame(r rect) bool {
	b := &e.caretBlink
	start, _ := inlineSelection(e.handle)
	if !b.active || b.area != r || b.offset != start {
		e.stopCaretBlink()
		delay, _, _ := user32.NewProc("GetCaretBlinkTime").Call()
		if delay == 0 || uint32(delay) == 0xffffffff {
			delay = 530
		}
		if delay > 0 {
			timer, _, _ := user32.NewProc("SetTimer").Call(e.handle, inlineCaretTimer, delay, 0)
			b.active = timer != 0
		}
		b.area, b.offset = r, start
	}
	return !b.off
}

// A single RichEdit HWND serves many PDF frames. WM_SETTEXT alone does not
// initialise its default style, paragraph end, scroll position or zoom cache.
// This runs only during frame load, before source runs and undo initialisation.
func (a *app) loadInlineFrameText(content string, runs []inlineTextRun) {
	e := &a.textTool.inline
	e.stopCaretBlink()
	if e.caretHidden {
		user32.NewProc("ShowCaret").Call(e.handle)
		e.caretHidden = false
	}
	e.rowStops = nil
	e.dpi, e.textPixels = 0, 0
	e.mouseSelecting = false
	setText(e.handle, multiline(content))
	if len(runs) > 0 {
		base := runs[0]
		base.Script, base.BaselineShift = 0, 0
		a.formatEmptyTextFrame(base, inlineBaseMask|inlineExtraMask)
	}
	selectInline(e.handle, 0, 0)
	var origin point
	sendMessage.Call(e.handle, 0x04de, 0, uintptr(unsafe.Pointer(&origin))) // EM_SETSCROLLPOS
}

// RichEdit can recreate or show its caret after a character or a format
// change. HideCaret is counted, so only hide a newly visible native caret.
func (e *inlineTextEditor) suppressNativeCaret() {
	var info struct {
		size, flags                               uint32
		active, focus, capture, menu, move, caret uintptr
		bounds                                    rect
	}
	info.size = uint32(unsafe.Sizeof(info))
	tid, _, _ := kernel32.NewProc("GetCurrentThreadId").Call()
	ok, _, _ := user32.NewProc("GetGUIThreadInfo").Call(tid, uintptr(unsafe.Pointer(&info)))
	if ok != 0 {
		if info.caret != e.handle || info.flags&1 == 0 {
			return
		} // GUI_CARETBLINKING
	} else if e.caretHidden {
		return
	}
	if hidden, _, _ := user32.NewProc("HideCaret").Call(e.handle); hidden != 0 {
		e.caretHidden = true
	}
}
