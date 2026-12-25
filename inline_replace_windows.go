package main

import "unsafe"

// EM_REPLACESEL inherits the first selected character's current formatting.
// Keep replacement and formatting in one native undo record, even on versions
// of Msftedit that do not implement TOM edit collections.
func (e *inlineTextEditor) replaceTypedCharacter(ch uintptr, native func() uintptr) uintptr {
	h := e.handle
	start, end := inlineSelection(h)
	var clicked *inlineTextRun
	var runs []inlineTextRun
	var content string
	if start == end && inlinePrintableUnit(ch) && (e.clickedRun != nil || e.sourceInsert != nil) {
		content = e.value()
		clicked, runs = e.insertionAt(content, start)
	}
	if (inlineTypedReplacement(ch, start, end) || ch == 8) && (e.pristine || e.sourceInsert != nil) {
		left := start
		if start == end && left > 0 {
			left--
		}
		e.rememberRemoval(left, end)
	}
	e.clickedRun = nil
	insert := clicked != nil
	if !insert && !inlineTypedReplacement(ch, start, end) {
		return native()
	}
	style, _, _ := user32.NewProc("GetWindowLongW").Call(h, ^uintptr(15)) // GWL_STYLE
	if style == 0 || style&0x0800 != 0 {                                  // ES_READONLY
		return native()
	}
	if insert {
		continuing := e.sourceInsert != nil && clicked == &e.sourceInsert.style
		if !continuing {
			e.sourceInsert = &inlineInsertion{at: start, style: *clicked, base: content, runs: runs}
		}
		// Reapply only when necessary to preserve native undo coalescing.
		format := e.characterFormat(*clicked, inlineBaseMask|inlineExtraMask)
		current := readInlineFormat(h)
		if !continuing || current.face != format.face || current.height != format.height ||
			(current.effects^format.effects)&(inlineBold|inlineItalic) != 0 {
			sendMessage.Call(h, 0x0444, 1, uintptr(unsafe.Pointer(&format)))
		}
		return native()
	}
	text := [2]uint16{uint16(ch), 0}
	sendMessage.Call(h, 0x00c2, 1, uintptr(unsafe.Pointer(&text[0]))) // EM_REPLACESEL, undoable
	return 0
}
