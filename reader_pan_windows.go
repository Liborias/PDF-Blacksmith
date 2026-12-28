package main

import (
	"math"
	"unsafe"
)

// Tracks are drawn after the page, so showing them never changes fit or zoom.
type readerTrack struct {
	vertical    bool
	area, thumb rect
	end         float64
	travel      int32
}

func (v *documentView) readerTracks() [2]readerTrack {
	var tracks [2]readerTrack
	if !v.ready() || v.overview {
		return tracks
	}
	b := v.viewport
	d := v.app.scale
	edge := int32(max(10, d(12)))
	w, h := v.viewportSize()
	if min(w, h) < float64(edge*4) {
		return tracks
	}
	for i := range tracks {
		vertical := i == 1
		size, total, pos := w, v.spread.width, v.scrollX
		if vertical {
			size, total, pos = h, v.spread.height, v.scrollY
		}
		if total-size < .5 {
			continue
		}
		length := int(size) - int(edge) - 2
		off, n := panelScrollThumb(length, d(28), int(math.Round(total)), int(size), int(math.Round(pos)))
		k := int32(off) + 1
		t := readerTrack{vertical: vertical, end: total - size, travel: int32(length - n)}
		inset := max(1, edge/4)
		if vertical {
			t.area = rect{b.right - edge, b.top, b.right, b.bottom - edge}
			t.thumb = rect{t.area.left + inset, b.top + k, b.right - inset, b.top + k + int32(n)}
		} else {
			t.area = rect{b.left, b.bottom - edge, b.right - edge, b.bottom}
			t.thumb = rect{b.left + k, t.area.top + inset, b.left + k + int32(n), b.bottom - inset}
		}
		tracks[i] = t
	}
	return tracks
}

func (v *documentView) paintReaderTracks(dc uintptr) {
	for _, t := range v.readerTracks() {
		if t.travel <= 0 {
			continue
		}
		fillColor(dc, t.area, panelColor)
		r := t.area
		if t.vertical {
			r.left = (r.left+r.right)/2 - 1
			r.right = r.left + 2
		} else {
			r.top = (r.top+r.bottom)/2 - 1
			r.bottom = r.top + 2
		}
		fillColor(dc, r, uiColors["scrollTrack"])
		ink := uiColors["scrollThumb"]
		if p := v.app.pan; p.owner == v && p.track.travel > 0 && p.track.vertical == t.vertical {
			ink = uiColors["scrollThumbHover"]
		}
		rounded(dc, t.thumb, v.app.scale(6), ink, ink)
	}
}

type readerPan struct {
	space         *documentView
	pendingEdit   uintptr
	pendingKey    uintptr
	pageOnRelease bool
	used          bool
	owner         *documentView
	track         readerTrack
	start         point
	x, y          float64
}

func (a *app) endReaderPan() {
	v := a.pan.owner
	a.pan.owner = nil
	if v != nil {
		if h, _, _ := user32.NewProc("GetCapture").Call(); h == a.window {
			user32.NewProc("ReleaseCapture").Call()
		}
		v.invalidateCanvas()
	}
}

func (a *app) panViewAt(pt point) *documentView {
	v := a.view
	if a.comparisonVisible() && contains(a.comparison.view.viewport, pt.x, pt.y) {
		v = a.comparison.view
	}
	if v == nil || !v.ready() || v.overview || !contains(v.viewport, pt.x, pt.y) {
		return nil
	}
	return v
}

// Delay a plain space in an editor only while it could start a pan.
// Deliver it before the next keystroke, through the normal WM_CHAR handler.
func (a *app) finishPanSpace(insert bool) {
	p := &a.pan
	h, key := p.pendingEdit, p.pendingKey
	p.pendingEdit, p.pendingKey, p.space = 0, 0, nil
	if insert && h != 0 && !p.used {
		if focus, _, _ := user32.NewProc("GetFocus").Call(); focus == h {
			sendMessage.Call(h, 0x0102, 0x20, key)
		}
	}
}

func (a *app) panMessagePoint(m *winMessage) point {
	pt := point{m.x, m.y}
	user32.NewProc("ScreenToClient").Call(a.window, uintptr(unsafe.Pointer(&pt)))
	return pt
}

func (a *app) readerPanInput(m *winMessage) bool {
	p := &a.pan
	// Route presses before the active tool or an overlaid RichEdit can
	// turn a drag into a selection, a commit, or an object move.
	if p.owner == nil && (m.message == 0x201 || m.message == 0x203) &&
		(m.window == a.window || m.window != 0 && m.window == a.textTool.inline.handle) &&
		(p.space != nil || keyDown(0x20) && !keyDown(0x11) && !keyDown(0x12)) {
		pt := a.panMessagePoint(m)
		if v := a.panViewAt(pt); v != nil && !a.busy && !a.comparisonWheelBlocked() && a.guideGesture.view == nil {
			p.space, p.used, p.pendingEdit = v, true, 0
			return a.readerPanPointer(m.message, uintptr(uint16(pt.x))|uintptr(uint16(pt.y))<<16)
		}
	}
	if p.pendingEdit != 0 && ((m.message == 0x100 && m.wParam != 0x20) ||
		m.message == 0x201 || m.message == 0x204 || m.message == 0x207 || m.message == 0x104) {
		a.finishPanSpace(true)
	}
	if p.owner != nil {
		switch m.message {
		case 0x202, 0x200:
			// End even over the ruler or outside the view. A pan is not a
			// click outside the current guide or a new selection.
			if m.window == a.window {
				return a.readerPanPointer(m.message, m.lParam)
			}
			return false
		case 0x20a, 0x20e, 0x207, 0x204:
			return true
		case 0x100:
			if m.wParam == 27 {
				a.endReaderPan()
			}
			return true
		}
	}
	if m.wParam != 0x20 {
		return false
	}
	if m.message == 0x101 && p.space != nil {
		v := p.space
		a.finishPanSpace(true)
		if p.pageOnRelease && !p.used && m.window == a.window && !a.busy && v == a.focusedDocumentView() && v.ready() && !v.overview {
			v.key(0x20)
		}
		return true
	}
	if m.message != 0x100 || m.window == 0 || a.busy || a.guideGesture.view != nil || keyDown(0x11) || keyDown(0x12) {
		return false
	}
	if p.space != nil {
		return true
	}
	v := a.focusedDocumentView()
	if v == nil || !v.ready() || v.overview || a.comparisonWheelBlocked() {
		return false
	}
	if m.window != a.window {
		child, _, _ := user32.NewProc("IsChild").Call(a.window, m.window)
		if child == 0 || a.panViewAt(a.panMessagePoint(m)) == nil {
			return false
		}
		if a.writableEdit(m.window) {
			p.pendingEdit, p.pendingKey = m.window, m.lParam
		}
	}
	p.space, p.used, p.pageOnRelease = v, false, m.window == a.window
	return true
}

func (p *readerPan) move(x, y int32) {
	v := p.owner
	dx, dy := float64(x-p.start.x), float64(y-p.start.y)
	t := p.track
	switch {
	case t.travel == 0:
		v.scrollX, v.scrollY = p.x-dx, p.y-dy
	case t.vertical:
		v.scrollY = p.y + dy*t.end/float64(t.travel)
	default:
		v.scrollX = p.x + dx*t.end/float64(t.travel)
	}
	v.clamp()
	v.updatePageFromCenter()
}

func (a *app) readerPanPointer(msg uint32, param uintptr) bool {
	p := &a.pan
	x, y := int32(int16(param)), int32(int16(param>>16))
	if v := p.owner; v != nil {
		if msg == 0x215 || msg == 0x1f || a.busy || !v.ready() || v.overview || (v.secondary && !a.comparisonVisible()) {
			a.endReaderPan()
			return false
		}
		switch msg {
		case 0x200:
			p.move(x, y)
			v.changedViewport()
			return true
		case 0x202:
			a.endReaderPan()
			return true
		case 0x201, 0x203, 0x204, 0x207:
			return true
		}
		return false
	}
	if (msg != 0x201 && msg != 0x203) || a.busy || a.guideGesture.view != nil || a.comparisonWheelBlocked() {
		return false
	}
	v := a.view
	if a.comparisonVisible() && contains(a.comparison.view.viewport, x, y) {
		v = a.comparison.view
	}
	if !v.ready() || v.overview || !contains(v.viewport, x, y) {
		return false
	}
	var track readerTrack
	if p.space == nil {
		for _, t := range v.readerTracks() {
			if t.travel > 0 && contains(t.area, x, y) {
				track = t
				break
			}
		}
		if track.travel == 0 {
			return false
		}
	} else {
		p.used = true
	}
	user32.NewProc("SetCapture").Call(a.window)
	if h, _, _ := user32.NewProc("GetCapture").Call(); h != a.window {
		return true
	}
	p.owner, p.track, p.start, p.x, p.y = v, track, point{x, y}, v.scrollX, v.scrollY
	v.pageWheel = pageWheelGesture{}
	if track.travel > 0 && !contains(track.thumb, x, y) {
		// Clicking outside the thumb moves its centre under the pointer.
		if track.vertical {
			p.start.y = (track.thumb.top + track.thumb.bottom) / 2
		} else {
			p.start.x = (track.thumb.left + track.thumb.right) / 2
		}
		p.move(x, y)
		v.changedViewport()
	} else {
		v.invalidateCanvas()
	}
	return true
}

func (a *app) readerPanCursor() bool {
	if a.view == nil || (a.pan.space == nil && a.pan.owner == nil) {
		return false
	}
	var pt point
	user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pt)))
	user32.NewProc("ScreenToClient").Call(a.window, uintptr(unsafe.Pointer(&pt)))
	if a.pan.owner == nil && !contains(a.view.viewport, pt.x, pt.y) && !(a.comparisonVisible() && contains(a.comparison.view.viewport, pt.x, pt.y)) {
		return false
	}
	cursor, _, _ := user32.NewProc("LoadCursorW").Call(0, 32649)
	user32.NewProc("SetCursor").Call(cursor)
	return true
}
