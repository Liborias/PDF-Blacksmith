package main

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

func TestInlineNativeBaselineKeepsSelection(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dll, err := syscall.LoadDLL("Msftedit.dll")
	if err != nil {
		t.Fatal(err)
	}
	defer dll.Release()
	h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("RICHEDIT50W"))), 0,
		0x80000000|0x0044, 0, 0, 640, 240, 0, 0, 0, 0)
	if h == 0 {
		t.Fatal(err)
	}
	defer destroyWindow.Call(h)
	setText(h, "Příliš žluťoučký")
	selectInline(h, 2, 5)
	var a app
	a.textTool.inline.handle = h
	a.zoomInlineEditor(1)
	small, ok := inlineNativeBaseline(h)
	if !ok {
		t.Fatal("missing RichEdit baseline")
	}
	a.zoomInlineEditor(2)
	large, ok := inlineNativeBaseline(h)
	if !ok || large.y <= small.y {
		t.Fatalf("baseline did not scale: %v -> %v", small, large)
	}
	if start, end := inlineSelection(h); start != 2 || end != 5 {
		t.Fatalf("measurement changed selection to %d..%d", start, end)
	}
}
