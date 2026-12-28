package main

import "slices"

const overviewDragTimer = 0x5045

func (v *documentView) beginOverviewDrag(index int, xy point) {
	a := v.app
	if v.pageDrag.pressed || index < 0 || index >= len(v.order) {
		return
	}
	v.pageDrag = thumbnailDrag{pressed: true, overview: true, page: index, start: xy, current: xy, boundary: -1, primarySelection: slices.Clone(v.pageSelection)}
	v.guardPageDrag()
	user32.NewProc("SetCapture").Call(a.window)
	if capture, _, _ := user32.NewProc("GetCapture").Call(); capture != a.window {
		v.endPageDrag()
	}
}

// Handle capture before the two canvas views dispatch their own pointer events.
// Finish capture before opening a modal confirmation (including WM_CAPTURECHANGED).
func (v *documentView) overviewDragMessage(msg uint32, key, param uintptr, confirm func(string) bool) bool {
	d := &v.pageDrag
	if !d.overview {
		return false
	}
	switch msg {
	case 0x0215, 0x001f, 0x0005: // capture loss, cancellation or viewport resize
		v.endPageDrag()
		return false
	case 0x0113:
		if key != overviewDragTimer {
			return false
		}
	case 0x0200, 0x0202:
		d.current = point{int32(int16(param)), int32(int16(param >> 16))}
	case 0x0201, 0x0203, 0x0204, 0x0207:
		v.endPageDrag()
		return true
	default:
		return false
	}
	if !v.overview || !v.validPrimaryThumbnailDrag() || !v.canReorderThumbnails() || !slices.Equal(d.primarySelection, v.pageSelection) {
		v.endPageDrag()
		return true
	}
	if msg == 0x0113 {
		if d.moving {
			v.updateOverviewDrop(true)
		}
		return true
	}
	if !d.moving && max(absTextDrag(d.current.x-d.start.x), absTextDrag(d.current.y-d.start.y)) >= int32(v.app.scale(5)) {
		if !v.inPageSelection(d.page) {
			v.selectOverviewPage(d.page, false, false)
			if !d.overview || !v.validPrimaryThumbnailDrag() {
				v.endPageDrag()
				return true
			}
			d.primarySelection = slices.Clone(v.pageSelection)
		}
		d.moving = true
		v.showPageDragPreview()
		v.schedule()
		user32.NewProc("SetTimer").Call(v.app.window, overviewDragTimer, 60, 0)
	}
	if d.moving {
		d.preview.move(v.thumbnailScreenPoint())
		v.updateOverviewDrop(false)
	}
	if msg == 0x0202 {
		index, boundary, moving := d.page, d.boundary, d.moving
		v.endPageDrag()
		if !moving {
			v.selectOverviewPage(index, false, false)
		} else if boundary >= 0 && boundary <= len(v.order) {
			first := dropPosition(v.pageSelection, boundary)
			if v.movePageBlock(first, confirm) {
				v.revealOverviewPage(first)
				v.invalidateCanvas()
				v.schedule()
			}
		}
	}
	return true
}

func (v *documentView) updateOverviewDrop(scroll bool) {
	d, b, g := &v.pageDrag, v.overviewBounds(), v.overviewGrid
	old := d.overviewLine
	d.boundary, d.overviewLine = -1, rect{}
	if contains(b, d.current.x, d.current.y) && g.columns > 0 {
		x, y := int(d.current.x-b.left), int(d.current.y-b.top)
		if scroll {
			height := int(b.bottom - b.top)
			margin := min(v.app.scale(36), height/3)
			delta := max(0, margin-(height-1-y)) - max(0, margin-y)
			next := min(max(0, g.height-height), max(0, v.overviewScroll+delta))
			if next != v.overviewScroll {
				v.scrollOverview(next)
			}
		}
		target := g.insertion(x, y+v.overviewScroll)
		d.boundary = target.boundary
		left, top := b.left+int32(target.x), b.top+int32(target.y-v.overviewScroll)
		width := int32(max(2, v.app.scale(3)))
		if target.horizontal {
			top -= width / 2
			d.overviewLine = rect{left, top, left + int32(g.cardWidth), top + width}
		} else {
			left -= width / 2
			d.overviewLine = rect{left, top, left + width, top + int32(g.cardHeight)}
		}
	}
	if old != d.overviewLine {
		v.invalidateCanvas()
	}
}
