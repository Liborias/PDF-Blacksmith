package main

import (
	"math"
	"unsafe"
)

const (
	paragraphSpaceBefore = 0x40 // PFM_SPACEBEFORE
	paragraphSpaceAfter  = 0x80 // PFM_SPACEAFTER
	maxParagraphSpace    = 120
)

type paragraphSpacing struct {
	Before float64 `json:"before,omitempty"`
	After  float64 `json:"after,omitempty"`
}

func paragraphStarts(content string) []int {
	starts := []int{0}
	offset := 0
	for _, char := range content {
		offset++
		if char > 0xffff {
			offset++
		}
		if char == '\n' {
			starts = append(starts, offset)
		}
	}
	return starts
}

func readInlineParagraph(handle uintptr) inlineParaFormat {
	format := inlineParaFormat{size: uint32(unsafe.Sizeof(inlineParaFormat{}))}
	sendMessage.Call(handle, 0x043d, 0, uintptr(unsafe.Pointer(&format))) // EM_GETPARAFORMAT
	return format
}

func setInlineParagraphSpacing(handle uintptr, mask uint32, spacing paragraphSpacing) {
	format := inlineParaFormat{mask: mask, before: int32(math.Round(spacing.Before * 20)), after: int32(math.Round(spacing.After * 20))}
	format.size = uint32(unsafe.Sizeof(format))
	sendMessage.Call(handle, 0x0447, 0, uintptr(unsafe.Pointer(&format))) // EM_SETPARAFORMAT
}

func (a *app) loadParagraphSpacing(content string, saved *storedTextBlock) {
	e := &a.textTool.inline
	selectInline(e.handle, 0, -1)
	setInlineParagraphSpacing(e.handle, paragraphSpaceBefore|paragraphSpaceAfter, paragraphSpacing{})
	if saved == nil || len(saved.ParagraphSpacing) == 0 {
		return
	}
	e.hasParagraphSpacing = true
	for i, start := range paragraphStarts(content) {
		if i >= len(saved.ParagraphSpacing) {
			break
		}
		spacing := saved.ParagraphSpacing[i]
		if spacing != (paragraphSpacing{}) {
			selectInline(e.handle, start, start)
			setInlineParagraphSpacing(e.handle, paragraphSpaceBefore|paragraphSpaceAfter, spacing)
		}
	}
}

func (a *app) inlineParagraphSpacing(content string) []paragraphSpacing {
	e := &a.textTool.inline
	if !e.hasParagraphSpacing {
		return nil
	}
	if e.paragraphSpacing != nil {
		return e.paragraphSpacing
	}
	starts := paragraphStarts(content)
	if len(starts) > 256 {
		return nil // The PDF layout already rejects more than 256 rows.
	}
	start, end := inlineSelection(e.handle)
	loading := e.loading
	e.loading = true
	sendMessage.Call(e.handle, 0x000b, 0, 0) // WM_SETREDRAW
	for _, index := range starts {
		selectInline(e.handle, index, index)
		format := readInlineParagraph(e.handle)
		e.paragraphSpacing = append(e.paragraphSpacing, paragraphSpacing{float64(format.before) / 20, float64(format.after) / 20})
	}
	selectInline(e.handle, start, end)
	sendMessage.Call(e.handle, 0x000b, 1, 0)
	e.loading = loading
	return e.paragraphSpacing
}

func (a *app) syncParagraphSpacingControls() {
	p, e := &a.textTool, &a.textTool.inline
	format := readInlineParagraph(e.handle)
	for i, field := range p.paragraphSpacing {
		if e.paragraphPending[i] {
			continue
		}
		value := mixedTextNumber
		mask := uint32(paragraphSpaceBefore << i)
		if format.mask&mask != 0 {
			value = formatTextNumber(float64([2]int32{format.before, format.after}[i]) / 20)
		}
		if getText(field) != value {
			setText(field, value)
		}
	}
}

func (a *app) applyPendingParagraphSpacing(control uintptr) bool {
	p, e := &a.textTool, &a.textTool.inline
	for i, field := range p.paragraphSpacing {
		if !e.paragraphPending[i] || control != 0 && control != field {
			continue
		}
		if frame := a.inlineCurrent(); frame == nil || !frame.editable || e.loading || a.busy {
			return false
		}
		value, ok := readTextNumber(field, 0, maxParagraphSpace)
		if !ok {
			a.reportUI(uiTextInvalidParagraphSpacing)
			return false
		}
		e.paragraphPending[i] = false
		e.hasParagraphSpacing = e.hasParagraphSpacing || value != 0
		e.paragraphSpacing = nil
		e.loading = true
		sendMessage.Call(e.handle, 0x0458, 0, 0) // EM_STOPGROUPTYPING
		spacing := [2]paragraphSpacing{{Before: value}, {After: value}}[i]
		setInlineParagraphSpacing(e.handle, uint32(paragraphSpaceBefore<<i), spacing)
		sendMessage.Call(e.handle, 0x0458, 0, 0)
		e.loading = false
		a.syncInlineControls(0)
		a.layoutInlineEditor()
		a.updateHistoryButtons()
		a.view.invalidateCanvas()
	}
	return true
}
