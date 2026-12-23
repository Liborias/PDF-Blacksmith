package main

import (
	"testing"
)

func TestInlineReplacementMixedAndManualStyle(t *testing.T) {
	h := newTestRichEdit(t)
	var a app
	e := &a.textTool.inline
	e.handle = h
	setText(h, "ABCD")
	normal := inlineTextRun{Font: "Arial", Size: 10, Color: 0x102030}
	accent := inlineTextRun{Font: "Times New Roman", Size: 17, Color: 0x335599, Bold: true}
	a.setInlineCharacters(0, 4, normal, inlineBaseMask, true)
	a.setInlineCharacters(1, 2, accent, inlineBaseMask, true)
	a.setInlineCharacters(1, 2, inlineTextRun{Italic: true}, inlineItalic, true)
	expected := readInlineFormat(h)
	selectInline(h, 0, 1)
	neighbour := readInlineFormat(h)
	selectInline(h, 1, 3)
	sendMessage.Call(h, 0x00cd, 0, 0)
	e.replaceTypedCharacter('ř', func() uintptr {
		t.Fatal("selection bypassed styled replacement")
		return 0
	})
	if start, end := inlineSelection(h); start != 2 || end != 2 || a.inlineValue() != "AřD" {
		t.Fatalf("replacement %q, caret %d..%d", a.inlineValue(), start, end)
	}
	for i, want := range []inlineCharFormat{neighbour, expected, neighbour} {
		selectInline(h, i, i+1)
		if diff := inlineReplacementMask(want, readInlineFormat(h)); diff != 0 {
			t.Fatalf("character %d differs in fields %#x", i, diff)
		}
	}
	sendMessage.Call(h, 0x00c7, 0, 0) // EM_UNDO
	if a.inlineValue() != "ABCD" {
		t.Fatalf("one undo returned %q", a.inlineValue())
	}
	selectInline(h, 1, 2)
	if inlineReplacementMask(expected, readInlineFormat(h)) != 0 {
		t.Fatal("undo lost manual style")
	}
	sendMessage.Call(h, 0x0454, 0, 0) // EM_REDO
	if a.inlineValue() != "AřD" {
		t.Fatalf("redo returned %q", a.inlineValue())
	}
	selectInline(h, 1, 2)
	if inlineReplacementMask(expected, readInlineFormat(h)) != 0 {
		t.Fatal("redo lost typed style")
	}
}

func TestInlineSnapshotPreservesCaretAndSelection(t *testing.T) {
	h := newTestRichEdit(t)
	var a app
	a.textTool.inline.handle = h
	setText(h, "Žlutý\r\nDruhý řádek")
	content := a.inlineValue()
	for _, span := range [][2]int{{0, 0}, {3, 10}, {8, 8}, {16, 16}} {
		selectInline(h, span[0], span[1])
		if len(a.inlineRuns(content)) == 0 {
			t.Fatal("empty snapshot")
		}
		if start, end := inlineSelection(h); start != span[0] || end != span[1] || a.inlineValue() != content {
			t.Fatalf("snapshot changed %v into %d..%d", span, start, end)
		}
	}
}

func inlineReplacementMask(source, typed inlineCharFormat) uint32 {
	const effects = inlineBold | inlineItalic | inlineLine | inlineStrike | inlineSmallCaps
	mask := (source.effects ^ typed.effects) & effects
	if source.face[0] != 0 && source.face != typed.face {
		mask |= inlineFace
	}
	if source.height > 0 && source.height != typed.height {
		mask |= inlineSize
	}
	if source.color != typed.color || (source.effects^typed.effects)&inlineColor != 0 {
		mask |= inlineColor
	}
	return mask
}

func TestInlineReplacementReadOnly(t *testing.T) {
	h := newTestRichEdit(t)
	e := inlineTextEditor{handle: h}
	setText(h, "ABC")
	selectInline(h, 0, 3)
	sendMessage.Call(h, 0x00cf, 1, 0) // EM_SETREADONLY
	if e.replaceTypedCharacter('Z', func() uintptr { return 42 }) != 42 || getText(h) != "ABC" {
		t.Fatal("read-only selection changed")
	}
}
