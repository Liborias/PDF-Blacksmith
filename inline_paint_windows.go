package main

import (
	"math"
	"syscall"
	"unsafe"
)

var (
	transparentBlt      = syscall.NewLazyDLL("msimg32.dll").NewProc("TransparentBlt")
	inlinePaintSubclass = syscall.NewCallback(inlineEditProc)
)

func inlineEditProc(hwnd uintptr, message uint32, wParam, lParam, id, data uintptr) uintptr {
	a := window
	if a != nil {
		e := &a.textTool.inline
		if message == 0x0113 && wParam == inlinePreviewTimer && e.handle == hwnd {
			user32.NewProc("KillTimer").Call(hwnd, inlinePreviewTimer)
			if e.visible && !e.pristine && !e.layoutPosted {
				e.live.queued = true
				a.view.schedule()
			}
			return 0
		}
		if hwnd == e.handle && e.visible && (e.caretHidden || e.oriented != nil || e.pristine) &&
			(message == 7 || message == 0x0102 || message == 0x0100 || message == 0x0113 || message == 0x0202 || message == wmPaint) {
			defer func() {
				if e.visible && e.handle == hwnd && (e.caretHidden || e.oriented != nil || e.pristine) {
					e.suppressNativeCaret()
				}
			}()
		}
		if message==0x0100 && (wParam==0x2e || wParam==8) && e.visible && !e.loading && e.handle==hwnd && !keyDown(0x11) && !keyDown(0x10) {
			l,r:=inlineSelection(hwnd)
			if l==r {if wParam==8 {l--} else {r++}}
			e.rememberRemoval(l,r)
		}
		if message == 0x0102 && e.visible && !e.loading && e.handle == hwnd { // WM_CHAR
			return e.replaceTypedCharacter(wParam, func() uintptr {
				result, _, _ := defSubclass.Call(hwnd, uintptr(message), wParam, lParam)
				return result
			})
		}
		if hwnd == e.handle && message == 0x0113 && wParam == inlineCaretTimer {
			if e.caretBlink.active {
				e.caretBlink.off = !e.caretBlink.off
				invalidate(hwnd)
			}
			return 0
		}
		if message == 0x0008 { // WM_KILLFOCUS
			e.endInlineMouse()
			e.stopCaretBlink()
			invalidate(hwnd)
			e.caretHidden = false
			if e.visible && !a.textSettingsFocus(wParam) && wParam != 0 {
				postMessage.Call(a.window, wmInlineCommit, uintptr(e.serial), 0)
			}
		}
		if e.visible && message == 0x0020 && uint16(lParam) == 1 { // WM_SETCURSOR, HTCLIENT
			if a.readerPanCursor() || a.setCanvasCursor() {
				return 1
			}
			if !a.canvasTextCursor {
				cursor, _, _ := user32.NewProc("LoadCursorW").Call(0, 32512) // IDC_ARROW
				user32.NewProc("SetCursor").Call(cursor)
				return 1
			}
		}
		if e.visible {
			view := a.view
			x, y := int32(int16(lParam))+e.rect.left, int32(int16(lParam>>16))+e.rect.top
			if message == 0x0201 || message == 0x0203 {
				pos := point{x, y}
				if handle, _ := view.selectionResizeAt(pos); (handle.active() || view.selectionRotationAt(pos) != nil) && view.canvasPointer(message, x, y) {
					return 0
				}
			}
			_, selectingArea := view.canvasRegionMode()
			if !selectingArea && (message == 0x0201 || message == 0x0203) && canvasSelectionChange() == replaceSelection && !keyDown(0x12) {
				pick := view.textAt(x,y)
				// A tall RichEdit window may cover the next PDF line. Never snap
				// a click there back onto the previous source frame.
				if e.pristine && pick.source != 0 && a.inlineFrameAt(pick) != e.active {
					if view.canvasPointer(message,x,y) { return 0 }
				}
				if message == 0x0203 && !a.canvasTextCursor && (a.textTool.mode == textObject || a.textTool.mode == textBlock) {
					a.canvasTextCursor = true
					a.textTool.mode = textObject
					a.textTool.explicitParagraph = false
					a.syncTextSelectionModes()
					e.clickSeries = inlineClickSeries{}
					if a.originalInlineMouse(0x0201,x,y) { return 0 }
					result,_,_:=defSubclass.Call(hwnd,0x0201,wParam,lParam)
					return result
				}
			}
			ordinaryText:=a.canvasTextCursor && !selectingArea && a.textTool.mode==textObject && !keyDown(0x11) && !keyDown(0x12)
			// Native RichEdit handles keyboard and ordinary modified-text
			// selection; the pristine PDF overlay uses glyph coordinates.
			if ordinaryText && (message==0x0201 || message==0x0203 || e.mouseSelecting && (message==0x0200 || message==0x0202)) {
				if a.originalInlineMouse(message,x,y) {return 0}
				result,_,_:=defSubclass.Call(hwnd,uintptr(message),wParam,lParam)
				return result
			}
			if message == 0x0201 && view.beginCanvasContentMove(view.textAt(x, y), point{x, y}) {
				return 0
			}
			if message == 0x0207 || message == 0x0209 || selectingArea && (message == 0x0201 || message == 0x0203 ||
				message == 0x0200 && view.selection.active()) {
				if view.canvasPointer(message, x, y) {
					return 0
				}
			} else if message == 0x0203 || message == 0x0201 && canvasSelectionChange() != replaceSelection {
				view.selectionClick(x, y, message == 0x0203)
				return 0
			}
		}
		if e.visible && a.originalInlineMouse(message, int32(int16(lParam))+e.rect.left,
			int32(int16(lParam>>16))+e.rect.top) {
			return 0
		}
		// RichEdit handles input, but its own paint and print paths always
		// draw horizontal text. Keep them out of the rotated child even
		// while the viewport is being rebuilt or scratch allocation fails.
		if hwnd == e.handle && e.visible && (e.oriented != nil || e.holdingMetric() || e.metric.active && e.live.image != nil && !e.layoutPosted) {
			switch message {
			case 0x0014: // WM_ERASEBKGND
				return 1
			case wmPaint, 0x0318, 0x0317: // WM_PRINTCLIENT, WM_PRINT
				dc := wParam
				var info paintInfo
				if message == wmPaint {
					dc, _, _ = user32.NewProc("BeginPaint").Call(hwnd, uintptr(unsafe.Pointer(&info)))
					defer user32.NewProc("EndPaint").Call(hwnd, uintptr(unsafe.Pointer(&info)))
				}
				if dc != 0 {
					saved, _, _ := gdi32.NewProc("SaveDC").Call(dc)
					if saved != 0 {
						a.paintInlineWindow(dc)
						gdi32.NewProc("RestoreDC").Call(dc, saved)
					}
				}
				return 0
			}
		}
		surface := &a.view.canvas
		if e.visible && surface.complete && hwnd == e.handle && (message == wmPaint || message == 0x0014) {
			clip := e.clip
			w, h := clip.right-clip.left, clip.bottom-clip.top
			if w > 0 && h > 0 && (e.pristine || (e.capture.ensure(surface.dc, w, h) && e.composite.ensure(surface.dc, w, h))) {
				// Let WM_PRINTCLIENT clear its own memory DC, never the visible child.
				if message == 0x0014 {
					if wParam != e.capture.dc {
						return 1
					}
				} else {
					var info paintInfo
					dc, _, _ := user32.NewProc("BeginPaint").Call(hwnd, uintptr(unsafe.Pointer(&info)))
					if dc != 0 {
						a.paintInlineWindow(dc)
						user32.NewProc("EndPaint").Call(hwnd, uintptr(unsafe.Pointer(&info)))
						if e.caretHidden || e.caretBlink.area.bottom>e.caretBlink.area.top || e.pristine {
							e.suppressNativeCaret()
						}
						return 0
					}
				}
			}
		}
	}
	result, _, _ := defSubclass.Call(hwnd, uintptr(message), wParam, lParam)
	if a!=nil && a.textTool.inline.visible && message==0x0100 { // native keyboard selection remains authoritative
		a.textTool.inline.clickSeries=inlineClickSeries{}
		invalidate(hwnd)
	}
	return result
}

func (a *app) scheduleInlineBackground() bool {
	p, e, v := &a.textTool, &a.textTool.inline, a.view
	frame := a.inlineCurrent()
	if frame == nil || frame.newBounds != nil || !e.visible || e.backdropRequested || p.pick.generation != v.generation || a.busy {
		return false
	}
	bounds := frame.flow.bounds
	w, h := bounds[2]-bounds[0]+4, bounds[3]-bounds[1]+4
	zoom := min(4., 1800/max(w, h))
	x := max(0, int(math.Floor((bounds[0]-2)*zoom)))
	y := max(0, int(math.Floor((bounds[1]-2)*zoom)))
	right := min(int(math.Round(p.dim[0]*zoom)), int(math.Ceil((bounds[2]+2)*zoom)))
	bottom := min(int(math.Round(p.dim[1]*zoom)), int(math.Ceil((bounds[3]+2)*zoom)))
	if right <= x || bottom <= y {
		return false
	}
	region := screenRegion{Zoom: zoom, X: x, Y: y, Width: right - x, Height: bottom - y}
	e.backdropRegion = region
	e.backdropRequested = true
	req := v.request("text_background")
	req.View.Page, req.View.Rotation = p.pick.source, v.rotations[p.pick.source-1]
	req.View.Region = &region
	req.TextSelection = a.inlineGlyphSelection(frame)
	v.launch(req, p.pick.source, 0, false, nil)
	return true
}

func (a *app) finishInlineBackground(job readerJob) {
	e := &a.textTool.inline
	if job.generation == a.view.generation && job.textFrame == e.serial && job.frame.image != nil {
		e.backdrop = job.frame.image
		a.view.invalidateCanvas()
	}
}

func (a *app) paintInlineBackdrop(dc uintptr, area rect, lines []searchRect, toPixel func(searchRect) rect) {
	e := &a.textTool.inline
	// Sample at the height of the letters so alternating table rows keep their color.
	sample := func(box rect) uintptr {
		y := (box.top + box.bottom) / 2
		x := max(area.left, box.left-2)
		paper, _, _ := gdi32.NewProc("GetPixel").Call(dc, uintptr(x), uintptr(y))
		if paper > 0xffffff {
			return e.background
		}
		return paper
	}
	if len(lines) > 0 {
		paper := sample(toPixel(lines[0]))
		if paper == e.foreground {
			paper ^= 0x00ffffff
		}
		if paper != e.background {
			e.background = paper
			sendMessage.Call(e.handle, 0x0443, 0, paper) // EM_SETBKGNDCOLOR, also the compositing key.
		}
	}
	if bitmap := e.backdrop; bitmap != nil {
		r := e.backdropRegion
		region := toPixel(searchRect{float64(r.X) / r.Zoom, float64(r.Y) / r.Zoom,
			float64(r.X+r.Width) / r.Zoom, float64(r.Y+r.Height) / r.Zoom})
		drawBitmap(dc, bitmap, int(region.left), int(region.top), int(region.right-region.left), int(region.bottom-region.top))
		return
	}
	// Keep typing responsive while PDFium prepares the original background.
	for _, line := range lines {
		box := toPixel(line)
		paper := sample(box)
		fillColor(dc, box, paletteColor{uint8(paper), uint8(paper >> 8), uint8(paper >> 16)})
	}
}

// Build the native fallback off screen. The user must never see the bare
// backdrop between copying the page and drawing the current characters.
func (e *inlineTextEditor) paintInlineComposite(dc, canvas uintptr, viewport rect) bool {
	c := e.clip
	w, h := uintptr(c.right-c.left), uintptr(c.bottom-c.top)
	x, y := c.left-e.rect.left, c.top-e.rect.top
	dst, src := e.composite.dc, e.capture.dc
	if ok, _, _ := copySurface.Call(dst, 0, 0, w, h, canvas, uintptr(c.left-viewport.left), uintptr(c.top-viewport.top), 0x00cc0020); ok == 0 {
		return false
	}
	key := e.background
	fillColor(src, rect{right: int32(w), bottom: int32(h)}, paletteColor{uint8(key), uint8(key >> 8), uint8(key >> 16)})
	saved, _, _ := gdi32.NewProc("SaveDC").Call(src)
	if saved == 0 {
		return false
	}
	surfaceOrigin.Call(src, uintptr(-x), uintptr(-y), 0)
	sendMessage.Call(e.handle, 0x0318, src, 4|8)
	gdi32.NewProc("RestoreDC").Call(src, saved)
	if ok, _, _ := transparentBlt.Call(dst, 0, 0, w, h, src, 0, 0, w, h, key); ok == 0 {
		return false
	}
	ok, _, _ := copySurface.Call(dc, uintptr(x), uintptr(y), w, h, dst, 0, 0, 0x00cc0020)
	return ok != 0
}

// Paint in child coordinates with the same viewport clip for the original
// page, live preview, selection and caret.
func (a *app) paintInlineWindow(dc uintptr) {
	e, surface := &a.textTool.inline, &a.view.canvas
	hwnd, clip := e.handle, e.clip
	w, h := clip.right-clip.left, clip.bottom-clip.top
	x, y := clip.left-e.rect.left, clip.top-e.rect.top
	gdi32.NewProc("IntersectClipRect").Call(dc, uintptr(x), uintptr(y), uintptr(x+w), uintptr(y+h))
	e.rowStops=nil
	if e.holdingMetric() && !e.pristine {
		if surface.dc != 0 {
			copySurface.Call(dc, uintptr(x), uintptr(y), uintptr(w), uintptr(h), surface.dc,
				uintptr(clip.left-a.view.viewport.left), uintptr(clip.top-a.view.viewport.top), 0x00cc0020)
		}
		if b := e.metric.previous; b != nil {
			drawBitmap(dc, b, int(e.metric.clip.left-e.rect.left), int(e.metric.clip.top-e.rect.top), b.width, b.height)
		}
		return
	}
	if e.oriented!=nil {
		a.paintOriented(dc,x,y)
		return
	}
	if e.pristine {
		copySurface.Call(dc, uintptr(x), uintptr(y), uintptr(w), uintptr(h), surface.dc,
			uintptr(clip.left-a.view.viewport.left), uintptr(clip.top-a.view.viewport.top), 0x00cc0020)
		a.paintOriginalInline(dc)
		saved, _, _ := gdi32.NewProc("SaveDC").Call(dc)
		surfaceOrigin.Call(dc, uintptr(-e.rect.left), uintptr(-e.rect.top), 0)
		a.view.paintSelectionTransformFrame(dc)
		gdi32.NewProc("RestoreDC").Call(dc, saved)

	} else {
		if e.metric.active && e.live.image != nil && !e.layoutPosted {
			// WM_PRINTCLIENT may itself enter here. Do not send it back
			// to RichEdit if a transient GDI blit fails.
			if e.paintPDFPreview(dc, x, y) {
				a.metricSelection(dc)
			}
		} else if !a.paintEmbeddedRow(dc,x,y) && !e.paintPDFPreview(dc, x, y) && !e.paintInlineComposite(dc, surface.dc, a.view.viewport) {
			sendMessage.Call(hwnd, 0x0318, dc, 4|8)
		}
		a.paintTypingCaret(dc)
	}
}
