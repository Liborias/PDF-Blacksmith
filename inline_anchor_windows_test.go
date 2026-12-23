package main

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

func newTestRichEdit(t *testing.T) uintptr {
	t.Helper()
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	dll, err := syscall.LoadDLL("Msftedit.dll")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { dll.Release() })
	h, _, err := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("RICHEDIT50W"))), 0,
		0x80000000|0x0044, 0, 0, 640, 240, 0, 0, 0, 0)
	if h == 0 {
		t.Fatal(err)
	}
	t.Cleanup(func() { destroyWindow.Call(h) })
	return h
}

func TestInlineNativeBaselineKeepsSelection(t *testing.T) {
	h := newTestRichEdit(t)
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
