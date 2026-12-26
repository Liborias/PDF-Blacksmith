package main

import (
	"fmt"
	"testing"
	"unsafe"
)

func TestInlineNativeFontPicker(t *testing.T) {
	owner := newTestRichEdit(t)
	previous := window
	defer func() { window = previous }()
	a := &app{dpi: 96, window: owner, scrollbars: map[uintptr]*panelScrollbar{}}
	window = a
	a.instance, _, _ = kernel32.NewProc("GetModuleHandleW").Call(0)
	if a.registerScrollTrack(0) {
		defer user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(wideString(trackClassName))), a.instance)
	}
	c := &choiceControl{handle: owner, notification: idTextFont, index: 23}
	for i := 0; i < 60; i++ {
		c.names = append(c.names, fmt.Sprintf("Font %02d", i))
	}
	a.recentFonts = []fontIdentity{{label: "Font 23"}}
	for _, dpi := range []int{96, 144, 192} {
		a.dpi = dpi
		place(owner, 0, 0, a.scale(640), a.scale(460))
		if !a.showFontPicker(c) {
			t.Fatal("popup", dpi)
		}
		p := a.fontPicker
		if len(p.recent) != 1 || p.bar.total != 60 || p.bar.visible >= 60 {
			t.Fatal("header or scrollbar", dpi)
		}
		before := p.bar.position
		a.routeFontPicker(&winMessage{message: 0x20a, wParam: 120 << 16})
		if p.bar.position != before-3 {
			t.Fatal("wheel", dpi)
		}
		setText(p.edit, "unknown")
		a.routeFontPicker(&winMessage{window: p.edit, message: 0x100, wParam: 13})
		if a.fontPicker == nil || p.bar.total != 0 || len(p.recent) > 0 {
			t.Fatal("empty result")
		}
		setText(p.edit, "T 23")
		if len(p.matches) != 1 || p.matches[0] != 23 || p.bar.position != 0 {
			t.Fatal("filter", p.matches)
		}
		a.routeFontPicker(&winMessage{window: p.edit, message: 0x100, wParam: 27})
		if c.index != 23 || a.fontPicker != nil || len(a.scrollbars) != 0 || len(a.recentFonts) != 1 {
			t.Fatal("cancel")
		}
		if !a.showFontPicker(c) {
			t.Fatal("reopen")
		}
		sendMessage.Call(a.fontPicker.hwnd, 0x201, 0, uintptr(a.scale(74))<<16)
		if a.fontPicker != nil || len(a.recentFonts) != 1 {
			t.Fatal("recent selection")
		}
	}
}
