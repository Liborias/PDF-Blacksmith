package main

import "unsafe"

// EM_REPLACESEL inherits the first selected character's current formatting.
// Keep replacement and formatting in one native undo record, even on versions
// of Msftedit that do not implement TOM edit collections.
func (e *inlineTextEditor) replaceTypedCharacter(ch uintptr, native func() uintptr) uintptr {
	h := e.handle
	start, end := inlineSelection(h)
	clicked := e.clickedRun
	e.clickedRun = nil
	insert := clicked != nil && e.pristine && start == end && start == e.clickedOffset &&
		inlinePrintableUnit(ch)
	if !insert && !inlineTypedReplacement(ch, start, end) {
		return native()
	}
	style, _, _ := user32.NewProc("GetWindowLongW").Call(h, ^uintptr(15)) // GWL_STYLE
	if style == 0 || style&0x0800 != 0 {                                  // ES_READONLY
		return native()
	}
	if insert {
		// The controls inspect the whole frame and restore the caret, which
		// may reset its insertion format. Apply the source only once, just
		// before native typing, and never override an intervening edit.
		if changed, _, _ := sendMessage.Call(h, 0x00c6, 0, 0); changed == 0 {
			format := e.characterFormat(*clicked, inlineBaseMask|inlineExtraMask)
			sendMessage.Call(h, 0x0444, 1, uintptr(unsafe.Pointer(&format)))
		}
		return native()
	}
	text := [2]uint16{uint16(ch), 0}
	sendMessage.Call(h, 0x00c2, 1, uintptr(unsafe.Pointer(&text[0]))) // EM_REPLACESEL, undoable
	return 0
}
