package main

import (
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const idRedactionPreview = 19581
const redactionImage = 3130
const redactionSave = 3131

type redactionReport struct {
	Repeated                            []int
	Blocked                             string
	Width, Height, Count, Bands         int
	Image                               []byte
	Plan                                string
	save                                bool
	Verified, Protected, Extra, Complex bool
}

func (a *app) previewRedaction() {a.redactPicked(false)}
func (a *app) redactPicked(whole bool) {
	p, v := &a.textTool, a.view
	if a.busy || a.readOnly || !v.ready() {
		return
	}
	invalid := func() { notice(a.window, a.uiText("win32.redact.invalid"), 0x30) }
	n := p.pick.source
	if p.model == nil || p.pick.generation != v.generation || n < 1 || n > len(v.rotations) || a.inlineDirty() || !v.sourceUnchanged() {
		invalid()
		return
	}
	glyphs := a.canvasTextGlyphs()
 if whole {glyphs=v.wholeWordGlyphs(p.model,p.pick,glyphs)}
	if len(glyphs) == 0 {
		invalid()
		return
	}
	for _, g := range glyphs {
		if g.run < 0 || g.run >= len(p.model.Objects) || p.model.Objects[g.run].BlockToken == 0 {
			invalid()
			return
		}
	}
	path, _ := v.readSource()
	a.runDocumentDraft(request{Action: "text_batch", Input: path, PDFPassword: v.password,
		View: &viewRequest{Page: n}, TextSelection: glyphSelectionFor(p.model, glyphs)},a.uiText("tx.running"),p.report)
}

var activeRedaction *redactionReport
var redactionCallback = syscall.NewCallback(redactionMessage)

func redactionMessage(hwnd, msg, wp, lp uintptr) uintptr {
	s := activeRedaction
	if s == nil {
		return 0
	}
	if msg == wmCommand && wp == redactionSave && s.canSave() {
		user32.NewProc("EndDialog").Call(hwnd, redactionSave)
		return 1
	}
	if msg == wmClose || (msg == wmCommand && (wp == 1 || wp == 2)) {
		user32.NewProc("EndDialog").Call(hwnd, 2)
		return 1
	}
	if msg != 0x2b || wp != redactionImage || lp == 0 {
		return 0
	}
	item := (*buttonDraw)(unsafe.Pointer(lp))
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
	drawBitmap(item.dc, &printBitmap{width: s.Width, height: s.Height, pixels: s.Image}, x, y, w, h)
	return 1
}

func (s *redactionReport) show(owner uintptr, l uiLocale, callback uintptr) bool {
	if activeRedaction != nil || s == nil || s.Width < 1 || s.Height < 1 || s.Width > 1400 || s.Height > 800 || len(s.Image) != s.Width*s.Height*4 || s.Bands < 1 || s.Count < s.Bands {
		return false
	}
	s.save = false
	activeRedaction = s
	defer func() { activeRedaction = nil }()
	status := l.text("win32.redact.fail")
	switch {
	case s.Protected:
		status = l.text("win32.redact.protected")
	case s.Complex:
		status = l.text("win32.redact.complex")
	case s.Verified:
		status = l.text("win32.redact.pass")
	}
	if s.Blocked != "" {
		status += "\r\n" + s.Blocked
	} else if len(s.Repeated) > 0 {
		status += "\r\n" + fmt.Sprintf(l.text("win32.redact.again"), s.Repeated[0])
	} else if s.Extra {
		status += "\r\n" + l.text("win32.redact.extra")
	}
	template := []uint16{0x08c0, 0x80c8, 0, 0, 5, 0, 0, 416, 304, 0, 0}
	str := func(s string) { template = append(append(template, utf16.Encode([]rune(s))...), 0) }
	if s.canSave() {
		template[4]++
	}
	str(l.text("win32.redact.title"))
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
	add(0x80, 10, 9, 396, 20, 65535, 0x82, fmt.Sprintf(l.text("win32.redact.info"), s.Count, s.Bands))
	add(13, 10, 30, 396, 160, redactionImage, 0x82, "")
	add(0x80, 10, 197, 396, 49, 65535, 0x82, status)
	add(0x80, 10, 248, 396, 24, 65535, 0x82, l.text("win32.redact.warn"))
	if s.canSave() {
		add(0x10000, 115, 274, 194, 21, redactionSave, 0x80, l.text("win32.redact.save"))
	}
	add(0x10001, 316, 274, 90, 21, 2, 0x80, l.text("win32.redact.close"))
	result, _, _ := user32.NewProc("DialogBoxIndirectParamW").Call(0, uintptr(unsafe.Pointer(&template[0])), owner, callback, 0)
	runtime.KeepAlive(template)
	s.save = result == redactionSave && s.canSave()
	return result == 2 || s.save
}

func (s *redactionReport) canSave() bool {
	return s != nil && s.Verified && !s.Protected && !s.Complex && s.Blocked == "" && len(s.Plan) == 64
}

func (a *app) saveRedaction(req request, report *redactionReport) {
	if !report.canSave() || !report.save || a.readOnly || a.busy {
		return
	}
	confirm := a.uiText("win32.redact.confirm")
	if len(report.Repeated) > 0 {
		confirm = fmt.Sprintf(a.uiText("win32.redact.again"), report.Repeated[0]) + "\r\n\r\n" + confirm
	}
	if notice(a.window, confirm, 0x134) != 6 {
		return
	}
	base := a.view.path
	path := a.fileDialog(pdfFilter, strings.TrimSuffix(base, filepath.Ext(base))+"-redacted.pdf", "pdf", true)
	if path == "" {
		return
	}
	v := a.view
	input, _ := v.readSource()
	if input != req.Input || !v.sourceUnchanged() || !slices.Equal(v.order, req.View.Order) || !slices.Equal(v.rotations, req.View.Rotations) || a.readOnly || a.busy {
		notice(a.window, a.uiText("win32.redact.invalid"), 0x30)
		return
	}
	req.Action, req.Output, req.RedactionPlan, req.RedactionConfirmed = "text_redaction_copy", path, report.Plan, true
	a.run(req)
}
