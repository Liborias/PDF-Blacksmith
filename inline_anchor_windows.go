package main

import (
	"math"
	"syscall"
	"unsafe"
)

// Query a separate range so measuring cannot change the selection or undo stack.
func inlineNativeBaseline(handle uintptr) (point, bool) {
	return inlineBaselineAt(handle, 0)
}

func inlineBaselineAt(handle uintptr, offset int) (point, bool) {
	doc := inlineTextDocument(handle)
	if doc == nil {
		return point{}, false
	}
	defer doc.release()
	var start *richTextInterface
	hr, _, _ := syscall.SyscallN(doc.methods[24], uintptr(unsafe.Pointer(doc)), uintptr(offset), uintptr(offset),
		uintptr(unsafe.Pointer(&start))) // ITextDocument::Range(offset,offset)
	if int32(hr) != 0 || start == nil {
		return point{}, false
	}
	defer start.release()
	const flags = 32 | 256 | 24 // tomStart | tomClientCoord | TA_BASELINE
	var pos point
	hr, _, _ = syscall.SyscallN(start.methods[54], uintptr(unsafe.Pointer(start)), flags,
		uintptr(unsafe.Pointer(&pos.x)), uintptr(unsafe.Pointer(&pos.y))) // ITextRange::GetPoint
	return pos, int32(hr) == 0 && pos.x >= 0 && pos.y > 0
}

func (a *app) anchorInlinePreview(frame *inlineTextFrame, box rect, scale float64) rect {
	p, e := &a.textTool, &a.textTool.inline
	if e.pristine || e.paragraphPending[paragraphBefore] || frame.newBounds != nil || len(frame.flow.paragraphs) == 0 ||
		len(frame.flow.paragraphs[0]) == 0 || len(frame.flow.paragraphs[0][0].glyphs) == 0 {
		return box
	}
	first := frame.flow.paragraphs[0][0].glyphs[0]
	run := p.model.Objects[first.run]
	if math.Abs(math.Remainder(run.angle()-float64(p.rotation), 360)) > .01 {
		return box
	}
	if saved := frame.stored; saved != nil && (saved.Rotation != float64(p.rotation) || len(saved.ParagraphSpacing) != 0) {
		return box
	}
	pos, ok := inlineNativeBaseline(e.handle)
	if !ok || pos.y > box.bottom-box.top || pos.x > box.right-box.left {
		return box
	}
	at := run.lineOrigin(run.Glyphs[first.index].Origin)
	origin := pdfPointToText(at, p.model.Boxes[p.pick.box], p.rotation)
	area := e.pageArea
	x, y := inlineAnchorOffset(origin[0]*p.dim[0], e.firstBaseline, scale,
		float64(area.bottom-area.top)/p.dim[1], pos.x, pos.y)
	if !e.fixedWidth && p.alignment == 0 && !e.hasParagraphSpacing && !e.paragraphPending[paragraphLeft] && !e.paragraphPending[paragraphFirst] {
		dx := area.left + x - box.left
		box.left, box.right = box.left+dx, box.right+dx
	}
	dy := area.top + y - box.top
	box.top, box.bottom = box.top+dy, box.bottom+dy
	return box
}
