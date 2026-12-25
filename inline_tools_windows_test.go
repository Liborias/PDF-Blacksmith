package main

import (
	"syscall"
	"testing"
)

func TestInlineIndependentPointTools(t *testing.T) {
	TestHeaderToolbarHand(t)
	var a app
	a.mode = idTextTab
	count := 0
	for i, b := range headerButtons {
		if b.id == idHeaderPointer {
			if b.symbol != "i-cursor" || headerButtons[i+1].id != idHeaderTextCursor || headerButtons[i+1].symbol != "i-text_caret" {
				t.Fatal("missing separate buttons")
			}
			count++
		}
	}
	if count != 1 {
		t.Fatal(count)
	}
	for _, text := range []bool{false, true, true, false} {
		a.canvasTextCursor = text
		if a.pointToolActive(idHeaderPointer) == text || a.pointToolActive(idHeaderTextCursor) != text {
			t.Fatal(text)
		}
	}
	a.commandBar.hand = true
	if a.pointToolActive(idHeaderPointer) || a.pointToolActive(idHeaderTextCursor) {
		t.Fatal("hand")
	}
}

func TestInlinePrepareBeforeInput(t *testing.T) {
	h := newTestRichEdit(t)
	var a app
	e := &a.textTool.inline
	e.handle = h
	setText(h, "Xword")
	a.setInlineCharacters(0, 1, inlineTextRun{Font: "Arial", Size: 11}, inlineBaseMask, true)
	s := inlineTextRun{Start: 1, End: 5, Font: "Times New Roman", Size: 6.5, Bold: true, Color: 0x123456}
	a.setInlineCharacters(1, 5, s, inlineBaseMask, true)
	selectInline(h, 1, 1)
	sendMessage.Call(h, 0x00cd, 0, 0)
	sendMessage.Call(h, 0x00b9, 0, 0)
	e.prepareInsertion(s, 1)
	f := readInlineFormat(h)
	if f.height != 130 || f.effects&inlineBold == 0 || syscall.UTF16ToString(f.face[:]) != s.Font || f.color != s.Color {
		t.Fatal("format before input", f)
	}
	for _, m := range []uintptr{0x00c6, 0x00b8} {
		if changed, _, _ := sendMessage.Call(h, m, 0, 0); changed != 0 {
			t.Fatal("click modified history or text", m)
		}
	}
	if e.value() != "Xword" {
		t.Fatal(e.value())
	}
	selectInline(h, 0, 1)
	e.prepareInsertion(s, 0)
	if readInlineFormat(h).height != 220 {
		t.Fatal("selection reformatted")
	}
}

func TestInlineEditSourceDeletionAndReplacement(t *testing.T) {
	h := newTestRichEdit(t)
	a := &app{dpi: 96, mode: idTextTab}
	a.view = &documentView{app: a}
	e := &a.textTool.inline
	*e = inlineTextEditor{handle: h, visible: true, original: "Ceník", pristine: true, sourceRuns: []inlineTextRun{{End: 5, Font: "PBMyriad", Size: 6.5, Bold: true}}}
	setText(h, e.original)
	selectInline(h, 1, 3)
	e.replaceTypedCharacter('a', func() uintptr { t.Fatal("replacement"); return 0 })
	e.pristine = false
	if e.value() != "Caík" {
		t.Fatal(e.value())
	}
	old := window
	window = a
	defer func() { window = old }()
	if ok, _, err := comctl32.NewProc("SetWindowSubclass").Call(h, inlinePaintSubclass, 1, 0); ok == 0 {
		t.Fatal(err)
	}
	defer comctl32.NewProc("RemoveWindowSubclass").Call(h, inlinePaintSubclass, 1)
	sendMessage.Call(h, 0x0100, 8, 1)
	sendMessage.Call(h, 0x0102, 8, 1)
	sendMessage.Call(h, 0x0101, 8, 1)
	runs := e.sourceInsertionRuns(e.value())
	if e.value() != "Cík" || len(runs) != 1 || runs[0].End != 3 || runs[0].Font != "PBMyriad" || !runs[0].Bold {
		t.Fatal(e.value(), runs)
	}
	if e.sourceInsertionRuns("ZZZ") != nil {
		t.Fatal("unrelated change inherited font")
	}
}

func TestInlineEscapeAndPageSelection(t *testing.T) {
	h := newTestRichEdit(t)
	a := &app{window: h, mode: idObjectsTab}
	v := &documentView{app: a}
	a.view = v
	a.layers.list = h
	for _, escape := range []bool{true, false} {
		pick := textSelection{source: 2, change: addSelection, combined: true}
		v.mixed = mixedCanvasSelection{pick: pick, items: []pdfObject{{Token: 1}}}
		v.nativeText.next = pick
		v.objectProbe.flight = pick
		a.textTool.inline.mouseSelecting = true
		a.objects.pressed = true
		if escape {
			if !a.escapeCanvas(h) {
				t.Fatal("escape ignored")
			}
		} else {
			v.leaveSelectionPage()
		}
		if v.mixed.pick.source != 0 || v.nativeText.next.source != 0 || v.objectProbe.flight.source != 0 || a.textTool.inline.mouseSelecting || a.objects.pressed {
			t.Fatal("selection survived", escape)
		}
	}
}
