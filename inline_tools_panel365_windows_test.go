package main

import (
	"syscall"
	"testing"
)

func TestInlineTextToolsComparison(t *testing.T) {
	owner := newTestRichEdit(t)
	previous, proc, save := window, compareProc, saveToolsProc
	defer func() { window, compareProc, saveToolsProc = previous, proc, save }()
	a := &app{dpi: 96, window: owner, uiLocale: uiCzech}
	window = a
	var painted [2]bool
	var sample, manual, filtered, stepped, matched, recent bool
	a.recentFonts = []fontIdentity{{key: "one", label: "Verdana"}}
	compareProc = syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
		result := compareMessage(h, m, w, l)
		if m == 0x2b && (w == 25 || w == 26) {
			painted[w-25] = result == 1
		}
		if m == 0x110 {
			sample = getText(dlgControl(h, 24)) == "Příliš žluťoučký kůň úpěl ďábelské ódy."
			manual = !comparing.plan.Auto
			recent = comparing.recentCount == 1 && comparing.visible[0].Key == "one"
			setText(dlgControl(h, 20), "arial")
			sendMessage.Call(dlgControl(h, 33), 0xf5, 0, 0)
			sendMessage.Call(dlgControl(h, 36), 0xf5, 0, 0)
			stepped = comparing.plan.SizeDelta == 0.1 && comparing.plan.Tracking == -0.1
			sendMessage.Call(dlgControl(h, 31), 0xf5, 0, 0)
			sendMessage.Call(dlgControl(h, 27), 0xf5, 0, 0)
			sendMessage.Call(dlgControl(h, 29), 0xf5, 0, 0)
			sendMessage.Call(dlgControl(h, 37), 0xf5, 0, 0)
			matched = comparing.plan.MatchHeight && comparing.plan.SizeDelta == 0.1 && comparing.plan.Auto && comparing.plan.Tracking == -0.1 && comparing.plan.Fit && comparing.plan.WidthDelta == .1
			sendMessage.Call(dlgControl(h, 27), 0xf5, 0, 0)
			sendMessage.Call(dlgControl(h, 29), 0xf5, 0, 0)
			sendMessage.Call(dlgControl(h, 31), 0xf5, 0, 0)
			sendMessage.Call(dlgControl(h, 30), 0x14e, 1, 0)
			sendMessage.Call(h, wmCommand, 30|1<<16, dlgControl(h, 30))
			setText(dlgControl(h, 24), "Test 123")
			setText(dlgControl(h, 28), "15")
			filtered = len(comparing.visible) == 1
			user32.NewProc("ShowWindow").Call(h, 5)
			user32.NewProc("RedrawWindow").Call(h, 0, 0, 0x181)
		}
		return result
	})
	var target faceTarget
	var plan spacingPlan
	var ok bool
	opened := a.chooseReplacement("Segoe UI", &fontSwapReport{Targets: []faceTarget{
		{Key: "one", Name: "Verdana", Family: "Verdana", Category: 2, Score: 95},
		{Key: "two", Name: "Arial", Family: "Arial", Category: 2, Score: 90, HeightRatio: 1.04, HeightScore: 81},
	}}, func(t faceTarget, p spacingPlan) bool { target, plan, ok = t, p, true; return true })
	if !opened || comparing == nil || ok {
		t.Fatal("comparison must return to the reader before confirmation")
	}
	defer a.closeFontComparison()
	if enabled, _, _ := user32.NewProc("IsWindowEnabled").Call(owner); enabled == 0 {
		t.Fatal("reader disabled")
	}
	h := comparing.hwnd
	if a.routeFontComparison(&winMessage{window: owner, message: 0x100, wParam: 0x22}) {
		t.Fatal("Page Down stolen from reader")
	}
	setFocus.Call(dlgControl(h, 24))
	if !a.routeFontComparison(&winMessage{window: dlgControl(h, 24), message: 0x102, wParam: 'X'}) {
		t.Fatal("dialog edit routed to reader")
	}
	sendMessage.Call(h, wmCommand, 1, 0)
	if comparing != nil {
		t.Fatal("dialog not released")
	}
	if !recent || !stepped || !matched || plan.priority != "height" || target.Score != 81 {
		t.Fatalf("recent=%v stepped=%v auto=%v plan=%+v target=%+v", recent, stepped, matched, plan, target)
	}
	if !ok || !manual || !sample || !filtered || target.Key != "two" || plan.Tracking != 15 || plan.WidthDelta != .1 || plan.SizeDelta != .1 || !painted[0] || !painted[1] {
		t.Fatalf("ok %v, manual %v sample %v filter %v target %v spacing %v painted %v", ok, manual, sample, filtered, target.Key, plan, painted)
	}
	for _, choice := range []uintptr{11, 12, 2} {
		saveToolsProc = syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
			if m == 0x110 {
				postMessage.Call(h, wmCommand, choice, 0)
				postMessage.Call(h, wmClose, 0, 0)
			}
			return saveToolsMessage(h, m, w, l)
		})
		if got := a.confirmRedactedSave(); got != choice {
			t.Fatalf("save choice %d, got %d", choice, got)
		}
	}
}

func TestInlineTextToolsHistory(t *testing.T) {
	base := documentContent{fontHistory: []fontChange{{"A", "B", "first"}, {"C", "D", "other"}}}
	next := base
	next.recordTextChanges(request{SwapSource: "B"}, &viewResponse{Backup: "second", FaceName: "E"})
	next.recordTextChanges(request{Terms: []textTerm{{Black: true}}}, &viewResponse{})
	if !next.redacted || base.redacted || base.fontHistory[0].current != "B" || next.fontHistory[1] != (fontChange{"A", "E", "second.first"}) {
		t.Fatal("history is not independent")
	}
	next.recordTextChanges(request{Restore: "second.first"}, &viewResponse{})
	if len(next.fontHistory) != 1 || next.fontHistory[0].current != "D" || !next.redacted {
		t.Fatal("selective font restore")
	}
}
