package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

type swapSample struct {
	Width, Height, Overlaps int
	Before, After           []byte
	Marks                   []int
}
type swapPreview struct {
	Page, Overlaps int
	Samples        []swapSample
}

func (p *swapPreview) valid() bool {
	if p == nil || p.Page < 1 || len(p.Samples) == 0 || len(p.Samples) > 5 {
		return false
	}
	for _, s := range p.Samples {
		if s.Width != 1200 || s.Height != 148 || len(s.Before) != s.Width*s.Height*4 || len(s.After) != len(s.Before) {
			return false
		}
		for _, x := range s.Marks {
			if x < 0 || x >= s.Width {
				return false
			}
		}
	}
	return true
}

const (
	swapInfo = 3001 + iota
	swapLine
	swapOriginal
	swapResult
	swapAlert
	swapPrev
	swapNext
	swapApply
)

type swapPreviewDialog struct {
	preview *swapPreview
	locale  uiLocale
	summary string
	index   int
}

// Modal on the existing UI thread. Keep the Go image buffers out of native window data.
var activeSwapDialog *swapPreviewDialog
var swapPreviewCallback = syscall.NewCallback(swapPreviewMessage)

func (d *swapPreviewDialog) update(hwnd uintptr) {
	get := func(id uintptr) uintptr { h, _, _ := user32.NewProc("GetDlgItem").Call(hwnd, id); return h }
	p := d.preview
	s := p.Samples[d.index]
	setText(get(swapLine), fmt.Sprintf(d.locale.text("win32.preview.line"), p.Page, d.index+1, len(p.Samples)))
	warning := d.locale.text("win32.preview.clean")
	if p.Overlaps > 0 {
		warning = fmt.Sprintf(d.locale.text("win32.preview.warn"), p.Overlaps, s.Overlaps)
	}
	setText(get(swapAlert), warning)
	setEnabled(get(swapPrev), d.index > 0)
	setEnabled(get(swapNext), d.index+1 < len(p.Samples))
	invalidate(get(swapOriginal))
	invalidate(get(swapResult))
}
func swapPreviewMessage(hwnd, msg, wp, lp uintptr) uintptr {
	d := activeSwapDialog
	if d == nil {
		return 0
	}
	switch msg {
	case 0x110:
		info, _, _ := user32.NewProc("GetDlgItem").Call(hwnd, swapInfo)
		setText(info, d.summary)
		d.update(hwnd)
		cancel, _, _ := user32.NewProc("GetDlgItem").Call(hwnd, 2)
		setFocus.Call(cancel)
		return 0
	case 0x2b:
		if lp == 0 || wp != swapOriginal && wp != swapResult {
			return 0
		}
		item := (*buttonDraw)(unsafe.Pointer(lp))
		s := d.preview.Samples[d.index]
		pixels := s.Before
		if wp == swapResult {
			pixels = s.After
		}
		r := item.bounds
		fillColor(item.dc, r, paletteColor{255, 255, 255})
		w, h := int(r.right-r.left), int(r.bottom-r.top)-5
		w = min(w, h*s.Width/s.Height)
		h = w * s.Height / s.Width
		if h < 1 {
			return 1
		}
		x, y := int(r.left)+(int(r.right-r.left)-w)/2, int(r.top)+(int(r.bottom-r.top)-5-h)/2
		gdi32.NewProc("SetStretchBltMode").Call(item.dc, 4)
		drawBitmap(item.dc, &printBitmap{width: s.Width, height: s.Height, pixels: pixels}, x, y, w, h)
		if wp == swapResult {
			for _, offset := range s.Marks {
				cx := int32(x + offset*w/s.Width)
				fillColor(item.dc, rect{cx - 2, r.bottom - 5, cx + 3, r.bottom}, paletteColor{198, 37, 48})
			}
		}
		return 1
	case wmClose:
		user32.NewProc("EndDialog").Call(hwnd, 2)
		return 1
	case wmCommand:
		if wp>>16 != 0 {
			return 0
		}
		switch id := wp & 0xffff; id {
		case 2, swapApply:
			user32.NewProc("EndDialog").Call(hwnd, id)
		case swapPrev, swapNext:
			if id == swapPrev {
				d.index = max(0, d.index-1)
			} else {
				d.index = min(len(d.preview.Samples)-1, d.index+1)
			}
			d.update(hwnd)
		default:
			return 0
		}
		return 1
	}
	return 0
}

func (d *swapPreviewDialog) show(owner, callback uintptr) bool {
	if activeSwapDialog != nil || !d.preview.valid() {
		return false
	}
	activeSwapDialog = d
	defer func() { activeSwapDialog = nil }()
	l := d.locale
	template := []uint16{0x08c0, 0x80c8, 0, 0, 12, 0, 0, 416, 304, 0, 0}
	str := func(s string) { template = append(append(template, utf16.Encode([]rune(s))...), 0) }
	str(l.text("win32.preview.title"))
	template = append(template, 9)
	str("Segoe UI")
	add := func(style uint32, x, y, w, h, id, class uint16, label string) {
		if len(template)%2 != 0 {
			template = append(template, 0)
		}
		style |= 0x50000000
		template = append(template, uint16(style), uint16(style>>16), 0, 0, x, y, w, h, id, 0xffff, class)
		str(label)
		template = append(template, 0)
	}
	add(0x00a10844, 10, 8, 396, 37, swapInfo, 0x81, "")
	add(0x80, 10, 51, 218, 14, swapLine, 0x82, "")
	add(0x10000, 234, 48, 80, 18, swapPrev, 0x80, l.text("win32.preview.back"))
	add(0x10000, 318, 48, 88, 18, swapNext, 0x80, l.text("win32.preview.next"))
	add(0x80, 10, 70, 396, 12, 65535, 0x82, l.text("win32.preview.before"))
	add(13, 10, 83, 396, 48, swapOriginal, 0x82, "")
	add(0x80, 10, 135, 396, 12, 65535, 0x82, l.text("win32.preview.after"))
	add(13, 10, 148, 396, 48, swapResult, 0x82, "")
	add(0x80, 10, 200, 396, 32, swapAlert, 0x82, "")
	add(0x80, 10, 237, 396, 30, 65535, 0x82, l.text("win32.swap.confirm"))
	add(0x10001, 181, 274, 87, 21, 2, 0x80, l.text(uiCancel))
	add(0x10000, 274, 274, 132, 21, swapApply, 0x80, l.text("win32.preview.apply"))
	result, _, _ := user32.NewProc("DialogBoxIndirectParamW").Call(0, uintptr(unsafe.Pointer(&template[0])), owner, callback, 0)
	runtime.KeepAlive(template)
	return result == swapApply
}

func (a *app) confirmSwapPreview(r *fontSwapReport, summary string) bool {
	if !r.Preview.valid() {
		return notice(a.window, summary+"\r\n\r\n"+a.uiText("win32.preview.none")+"\r\n"+a.uiText("win32.swap.confirm"), 0x134) == 6
	}
	d := swapPreviewDialog{preview: r.Preview, locale: a.uiLocale, summary: summary}
	return d.show(a.window, swapPreviewCallback)
}
