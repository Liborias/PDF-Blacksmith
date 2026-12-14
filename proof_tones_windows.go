package main

import (
	"fmt"
	"strings"
	"unsafe"
)

type proofCursorState struct {
	position     point
	tracking     bool
	live         bool
	page, center int
	plates       []plateInfo
	ink          []byte
	buffer       proofToneBuffer
	text         string
}

func (v *documentView) proofPointer(message uint32, param uintptr) {
	if !v.proofMode() {
		return
	}
	switch message {
	case 0x0200: // WM_MOUSEMOVE
		pos := point{int32(int16(param)), int32(int16(param >> 16))}
		if !contains(v.viewport, pos.x, pos.y) {
			v.leaveProofCursor()
			return
		}
		cursor := &v.proofCursor
		if !cursor.tracking {
			cursor.tracking = trackMouseLeave(v.app.window)
		}
		cursor.position = pos
		if !v.dragging {
			v.refreshProofCursor()
		}
	case 0x02a3: // WM_MOUSELEAVE
		v.leaveProofCursor()
	}
}

func (v *documentView) leaveProofCursor() {
	cursor := &v.proofCursor
	cursor.live, cursor.tracking = false, false
	cursor.buffer = proofToneBuffer{}
	v.syncProofCursorText()
}

func (v *documentView) clearProofCursor() {
	cursor := &v.proofCursor
	cursor.page, cursor.live = 0, false
	cursor.ink, cursor.plates = nil, nil
	cursor.buffer = proofToneBuffer{}
	v.syncProofCursorText()
}

func (v *documentView) refreshProofCursor() {
	cursor := &v.proofCursor
	if !v.proofMode() || !v.ready() || v.overview || v.app.full || v.app.busy {
		cursor.tracking = false
		v.clearProofCursor()
		return
	}
	pos := cursor.position
	if cursor.tracking && contains(v.viewport, pos.x, pos.y) {
		_, height := v.viewportSize()
		for _, page := range v.spread.visible(v.scrollY, height) {
			bounds := v.pageBounds(page)
			if !contains(bounds, pos.x, pos.y) {
				continue
			}
			number := v.order[page.index]
			frame := v.printPreview.frames[number]
			if frame.image != nil && frame.proof != nil {
				raster := frame.proof.PlateTones
				x, y, ok := raster.pixelAt(int(pos.x-bounds.left), int(pos.y-bounds.top),
					int(bounds.right-bounds.left), int(bounds.bottom-bounds.top), v.rotations[number-1])
				if ok {
					ink := cursor.buffer.sample(raster, x, y)
					if len(ink) >= 4 && len(ink) == len(frame.proof.Plates) {
						cursor.page, cursor.center, cursor.live = page.index+1, v.page, true
						cursor.ink, cursor.plates = ink, frame.proof.Plates
						v.syncProofCursorText()
						return
					}
				}
			}
			// A page that is still rendering has no corresponding measurement.
			v.clearProofCursor()
			return
		}
	}
	if cursor.page != 0 && cursor.center != v.page {
		v.clearProofCursor()
		return
	}
	cursor.live = false
	cursor.buffer = proofToneBuffer{}
	v.syncProofCursorText()
}

func (v *documentView) syncProofCursorText() {
	if v.proofCursorField == 0 {
		return
	}
	cursor := &v.proofCursor
	a := v.app
	text := a.uiText(uiProofCursorHint)
	if cursor.page != 0 {
		title := uiProofCursorLast
		if cursor.live {
			title = uiProofCursorPage
		}
		var lines strings.Builder
		fmt.Fprintf(&lines, a.uiText(title), cursor.page)
		fmt.Fprintf(&lines, "\r\nC %s    M %s\r\nY %s    K %s", a.proofToneText(cursor.ink[0]),
			a.proofToneText(cursor.ink[1]), a.proofToneText(cursor.ink[2]), a.proofToneText(cursor.ink[3]))
		for i, plate := range cursor.plates[4:] {
			name := strings.ReplaceAll(strings.ReplaceAll(plate.Name, "\r", " "), "\n", " ")
			fmt.Fprintf(&lines, "\r\n%s    %s", name, a.proofToneText(cursor.ink[i+4]))
		}
		text = lines.String()
	}
	if text != cursor.text {
		cursor.text = text
		// This fixed-height field never requests a panel or canvas layout.
		setWindowText.Call(v.proofCursorField, uintptr(unsafe.Pointer(wideString(text))))
		if pane := a.scrollPanes[v.proofCursorField]; pane.shown {
			total, visible, _ := pane.lines()
			if (total > visible) != pane.narrow {
				pane.reflow()
			} else if pane.narrow {
				pane.syncScrollbar()
			}
		}
	}
}

func (a *app) proofToneText(ink byte) string {
	value := fmt.Sprintf("%.1f %%", 100*float64(ink)/255)
	if a.uiLocale == uiCzech {
		return strings.Replace(value, ".", ",", 1)
	}
	return value
}
