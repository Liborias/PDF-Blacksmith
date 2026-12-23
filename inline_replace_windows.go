package main

import (
	"syscall"
	"unsafe"
)

// EM_GETCHARFORMAT returns the first character's values even for mixed
// selections. The mask only says which fields agree throughout the selection.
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

// Keep native key processing and EN_CHANGE. Group a necessary style correction
// with the replacement, so a single Undo restores the original mixed selection.
func (e *inlineTextEditor) replaceTypedCharacter(ch uintptr, native func() uintptr) uintptr {
	h := e.handle
	start, end := inlineSelection(h)
	if !inlineTypedReplacement(ch, start, end) {
		return native()
	}
	source := readInlineFormat(h)
	if source.mask == 0 && source.height == 0 {
		return native()
	}
	doc := inlineTextDocument(h)
	if doc == nil {
		return native()
	}
	defer doc.release()
	ptr := uintptr(unsafe.Pointer(doc))
	hr, _, _ := syscall.SyscallN(doc.methods[20], ptr) // BeginEditCollection
	if int32(hr) != 0 {
		return native()
	}
	defer syscall.SyscallN(doc.methods[21], ptr) // EndEditCollection
	result := native()
	left, right := inlineSelection(h)
	if left != start+1 || right != left || e.handle != h {
		return result
	}
	// Suppress control-panel synchronization while checking just the new
	// character. The actual change was already delivered by native().
	e.loading = true
	defer func() { e.loading = false }()
	selectInline(h, start, left)
	source.mask = inlineReplacementMask(source, readInlineFormat(h))
	if source.mask != 0 {
		sendMessage.Call(h, 0x0444, 1, uintptr(unsafe.Pointer(&source))) // SCF_SELECTION
	}
	selectInline(h, left, left)
	return result
}
