package main

import (
	"slices"
	"strconv"
	"unsafe"
)

const (
	thumbnailDragTimer = 7
	wmThumbnailUpdate  = 0x8003
)

type thumbnailDrag struct {
	start, current              point
	page, boundary              int
	primaryTab                  *documentTab
	primaryGeneration           int
	primaryMode                 int
	overview                    bool
	overviewLine                rect
	primaryComparison           *documentTab
	primarySelection            []int
	guardPrimary                bool
	target                      *documentView
	preview                     dragPreview
	pressed, moving, overDelete bool
}

func (v *documentView) buildThumbnails() {
	a := v.app
	v.thumbnailHeading = a.uiLabel(uiPageThumbnails, 16, 4, 160, true)
	a.panelLabels[v.thumbnailHeading] = true
	v.thumbnailHint = a.uiLabel(uiThumbnailWheelHint, 196, 4, 123, false)
	a.panelLabels[v.thumbnailHint] = true
	const listStyle = 0x0001 | 0x0010 | 0x0100 | 0x0800 | 0x2000 // LBS_NODATA, LBS_OWNERDRAWFIXED, LBS_EXTENDEDSEL
	v.pageList = a.add("LISTBOX", "", idReaderPageList, 16, 31, 298, 1, wsTabstop|listStyle, 0, a.normalFont)
	a.bindUILabel(v.pageList, uiPageThumbnails)
	rowHeight := a.scale(112)
	sendMessage.Call(v.pageList, 0x01a0, 0, uintptr(rowHeight))
	a.addScrollPane(v.pageList, rowHeight, true)
}

func (v *documentView) thumbnailWidth() int {
	// Comparison has its own existing thumbnail layout and zoom behavior.
	if v.secondary || v.app.comparisonVisible() {
		return v.thumbnailPanelPixels * v.thumbnailScale / 100
	}
	margin := min(v.app.scale(12), v.thumbnailPanelPixels/10)
	return compactThumbnailImageWidth(v.thumbnailPanelPixels, margin, v.app.scale(14), v.thumbnailScale)
}

func (v *documentView) layoutThumbnails(width, height int) {
	d := v.app.scale
	v.thumbnailPanelPixels = width
	margin := min(d(12), width/10)
	top := d(31)
	a := v.app
	contentWidth := max(1, width-2*margin)
	v.updateThumbnailHeading()
	place(v.thumbnailHeading, margin, d(5), contentWidth, d(22))
	showHint := thumbnailHintFits(width,height,contentWidth,a.captionWidth(a.uiText(uiThumbnailWheelHint),a.normalFont),d(130),d(50),d(32))
	if showHint {
		place(v.thumbnailHint, margin, d(27), width-2*margin, d(19))
		top = d(50)
	}
	showControl(v.thumbnailHint, showHint)
	// The heading's contextual tooltip remains available when the
	// narrow column cannot fit the short wheel hint.
	frame := rect{int32(margin), int32(min(top,height)), int32(width - margin), int32(height)}
	pane := v.app.scrollPanes[v.pageList]
	rowHeight := max(1, min(int(frame.bottom-frame.top), v.thumbnailWidth()*3/2+d(32)))
	changed := rowHeight != pane.lineHeight
	if changed {
		pane.lineHeight = rowHeight
		sendMessage.Call(v.pageList, 0x01a0, 0, uintptr(rowHeight)) // LB_SETITEMHEIGHT
	}
	pane.arrange(frame, frame.bottom>frame.top && frame.right>frame.left)
	if changed {
		pane.reflow()
		invalidate(v.pageList)
	}
}

// Use the full localized count when space allows and a compact fraction
// for narrow docks. The wheel hint and list geometry are unchanged.
func (v *documentView) updateThumbnailHeading() {
	a := v.app
	width := v.thumbnailPanelPixels
	if v.thumbnailHeading == 0 || width <= 0 { return }
	contentWidth := max(1,width-2*min(a.scale(12),width/10))
	fits := func(label string) bool { return a.captionWidth(label,a.labelFont)<=contentWidth }
	full,short := a.uiText(uiPageThumbnails),a.uiText(uiThumbnails)
	heading := full
	if width<a.scale(137) || !fits(full) { heading=short }
	if v.pageFeedbackEnabled() && v.ready() && (a.mode==idPagesTab || v.overview || len(v.pageSelection)>1) {
		count,total:=len(v.selectedPagePositions()),len(v.order)
		countLabel:=a.uiLocale.formatMessage(localizedMessage{uiThumbnailSelection,[]any{count,total}})
		fraction:=strconv.Itoa(count)+"/"+strconv.Itoa(total)
		for _, candidate:=range []string{heading+" · "+countLabel,short+" · "+fraction,countLabel,fraction} {
			if fits(candidate) { heading=candidate; break }
		}
	}
	if getText(v.thumbnailHeading)!=heading { setText(v.thumbnailHeading,heading) }
	v.refreshThumbnailHelp()
}

func (v *documentView) refreshThumbnailHelp() {
	a:=v.app
	key:=uiIconHelpThumbnailBrowse
	switch thumbnailHelpMode(v.secondary || a.comparisonVisible(),v==a.view && a.mode==idPagesTab) {
	case thumbnailHelpEdit: key=uiIconHelpThumbnailEdit
	case thumbnailHelpCompare: key=uiIconHelpThumbnailCompare
	}
	caption:=a.uiText(key)
	// Help on the heading/hint, not on the list: never cover a dragged
	// page or intercept the native page-list input.
	for _,handle:=range []uintptr{v.thumbnailHeading,v.thumbnailHint} {
		if handle!=0 && a.tooltipCaptions[handle].label!=caption { a.setTooltip(handle,caption) }
	}
}

func thumbnailWheelSteps(delta int) int {
	if delta > 0 {
		return max(1, delta/120)
	}
	if delta < 0 {
		return min(-1, delta/120)
	}
	return 0
}

func (v *documentView) zoomThumbnails(screen point, delta int) {
	if delta == 0 || !v.ready() || v.pageDrag.pressed {
		return
	}
	scale, remainder := stepThumbnailZoom(v.thumbnailScale, delta, v.thumbnailZoomRemainder)
	v.thumbnailZoomRemainder = remainder
	if scale == v.thumbnailScale {
		return
	}
	user32.NewProc("ScreenToClient").Call(v.pageList, uintptr(unsafe.Pointer(&screen)))
	x, y := screen.x, max(0, int(screen.y))
	pane := v.app.scrollPanes[v.pageList]
	_, _, top := pane.lines()
	row := min(len(v.order)-1, top+y/pane.lineHeight)
	if !contains(v.pageListBounds(), x, screen.y) {
		row, y = top, 0
	}
	v.thumbnailScale = scale
	var bounds rect
	getClientRect.Call(v.thumbnailSidebar, uintptr(unsafe.Pointer(&bounds)))
	v.layoutThumbnails(int(bounds.right), int(bounds.bottom))
	pane.bar.setPosition(row - y/pane.lineHeight)
	v.schedule()
}

func (v *documentView) thumbnailRange() (int, int) {
	pane := v.app.scrollPanes[v.pageList]
	visible, _, _ := user32.NewProc("IsWindowVisible").Call(v.pageList)
	if visible == 0 || !pane.shown || !v.ready() {
		return 0, 0
	}
	_, rows, top := pane.lines()
	top = max(0, min(top, len(v.order)))
	return top, min(len(v.order), top+rows+1)
}

func (v *documentView) thumbnailBudget() int64 {
	return thumbnailBudgetFor(v.cacheLimit, len(v.thumbnailCandidates()))
}

func (v *documentView) thumbnailCandidates() []int {
	first, last := v.thumbnailRange()
	numbers := slices.Clone(v.order[first:last])
	if v.overview {
		start, end := v.overviewVisiblePages()
		start, end = min(start, len(v.order)), min(end, len(v.order))
		numbers = slices.Clone(v.order[start:end])
		for index := first; index < last; index++ {
			if index < start || index >= end {
				numbers = append(numbers, v.order[index])
			}
		}
	}
	// Prioritize an active drag without counting the same source twice.
	if number := v.draggedPage(); number != 0 {
		numbers = slices.DeleteFunc(numbers, func(n int) bool { return n == number })
		numbers = append([]int{number}, numbers...)
	}
	return numbers
}

func (v *documentView) thumbnailEntries() map[int]thumbnailCacheEntry {
	entries := make(map[int]thumbnailCacheEntry, len(v.thumbnails.frames))
	for number, frame := range v.thumbnails.frames {
		if frame.image != nil {
			entries[number] = thumbnailCacheEntry{frame.pixels, int64(len(frame.image.pixels))}
		}
	}
	return entries
}

func (v *documentView) evictThumbnailFrames(numbers []int) {
	if len(numbers) == 0 { return }
	for _, number := range numbers {
		// Memory eviction is not a new render attempt for a failed page.
		failed := v.thumbnails.failed[number]
		v.thumbnails.remove(number)
		if failed { v.thumbnails.failed[number] = true }
	}
	invalidate(v.pageList)
	if v.overview { v.invalidateCanvas() }
}

func (v *documentView) trimThumbnails(budget int64) {
	if v.thumbnails.bytes <= budget { return }
	v.evictThumbnailFrames(thumbnailTrimPlan(v.thumbnailCandidates(), v.thumbnailEntries(), v.thumbnails.bytes, budget))
}

func (v *documentView) scheduleThumbnails() bool {
	numbers := v.thumbnailCandidates()
	if len(numbers) == 0 { return false }
	v.updateCacheLimit()
	rowHeight := v.app.scrollPanes[v.pageList].lineHeight
	if v.overview { rowHeight = max(rowHeight, v.overviewGrid.cardHeight) }
	desired := thumbnailMaxPixels
	for _, size := range []int{128, 256, 400} {
		if rowHeight <= size {
			desired = size
			break
		}
	}
	budget := thumbnailBudgetFor(v.cacheLimit, len(numbers))
	job := planThumbnailJob(numbers, v.thumbnailEntries(), v.thumbnails.failed, v.thumbnails.bytes, budget, desired)
	if job.page == 0 { return false }
	v.evictThumbnailFrames(job.evict)
	req := v.request("thumbnail")
	req.View.Page, req.View.Rotation, req.View.Pixels, req.View.Box = job.page, v.rotations[job.page-1], job.pixels, "crop"
	v.launch(req, job.page, job.pixels, true, nil)
	return true
}

func (v *documentView) drawPageThumbnail(item *buttonDraw, index int, color paletteColor) {
	d, bounds := v.app.scale, item.bounds
	feedback := v.pageFeedbackEnabled()
	var marks pageSelectionMarks
	card := rect{bounds.left+int32(d(2)),bounds.top+int32(d(2)),bounds.right-int32(d(2)),bounds.bottom-int32(d(2))}
	if feedback {
		marks=v.pageMarks(index)
		v.paintThumbnailCard(item.dc,card,marks,v.thumbnailHoverRow==index+1)
		color=textColor
	}
	number := v.order[index]
	image := v.thumbnails.frames[number].image
	labelHeight, gap := d(18), d(2)
	width, height := v.thumbnailWidth(), max(1, int(bounds.bottom-bounds.top)-labelHeight-gap-d(12))
	if feedback {
		width = max(1,min(width,int(bounds.right-bounds.left)-d(12)))
	}
	size := v.pageDimensions(number, "crop")
	if image != nil {
		size = pageSize{float64(image.width), float64(image.height)}
	}
	if size.width > 0 && size.height > 0 {
		fit := min(float64(width)/size.width, float64(height)/size.height)
		width, height = max(1, int(size.width*fit)), max(1, int(size.height*fit))
	}
	x := (int(bounds.left+bounds.right) - width) / 2
	y := (int(bounds.top+bounds.bottom) - height - gap - labelHeight) / 2
	if image != nil {
		gdi32.NewProc("SetStretchBltMode").Call(item.dc, 4)
		drawBitmap(item.dc, image, x, y, width, height)
	} else {
		fillColor(item.dc, rect{int32(x), int32(y), int32(x + width), int32(y + height)}, divider)
	}
	labelTop := int32(y + height + gap)
	labelWidth := max(width, d(45))
	if !v.secondary && !v.app.comparisonVisible() {
		labelWidth = min(labelWidth, max(1,int(bounds.right-bounds.left)))
	}
	labelLeft := (int(bounds.left+bounds.right) - labelWidth) / 2
	label := rect{int32(labelLeft), labelTop, int32(labelLeft + labelWidth), labelTop + int32(labelHeight)}
	drawText(item.dc, strconv.Itoa(index+1), label, v.app.normalFont, color, 1)
	if feedback { v.paintPageSelectionAnchor(item.dc,card,label,marks) }
	if item.state&16 != 0 {
		// Use the label band, keeping focus off the rendered PDF preview.
		v.app.drawFocus(item.dc, label)
	}
	if boundary := v.thumbnailDropBoundary(); boundary >= 0 {
		line := bounds.top
		switch {
		case boundary == index:
		case boundary == index+1 && index+1 == len(v.order):
			line = bounds.bottom - int32(d(2))
		default:
			return
		}
		if !feedback {
			fillColor(item.dc, rect{bounds.left, line, bounds.right, line + int32(d(2))}, selectionColor)
			return
		}
		// A thicker, inset insertion marker is separate from the background state.
		thickness:=int32(max(1,d(3)))
		line=max(bounds.top,min(line,bounds.bottom-thickness))
		left,right:=bounds.left+int32(d(3)),bounds.right-int32(d(3))
		if right>left && bounds.bottom-line>=thickness {
			fillColor(item.dc,rect{left,line,right,line+thickness},selectionColor)
			capBottom:=min(bounds.bottom,line+int32(d(6)))
			fillColor(item.dc,rect{left,line,min(right,left+thickness),capBottom},selectionColor)
			fillColor(item.dc,rect{max(left,right-thickness),line,right,capBottom},selectionColor)
		}
	}
}

func (v *documentView) thumbnailDropBoundary() int {
	for _, view := range [...]*documentView{v.app.view, v.app.comparison.view} {
		if view != nil && view.pageDrag.target == v {
			return view.pageDrag.boundary
		}
	}
	return -1
}

func (v *documentView) pageListBounds() rect {
	var bounds rect
	getClientRect.Call(v.pageList, uintptr(unsafe.Pointer(&bounds)))
	var sidebar rect
	var origin point
	user32.NewProc("GetWindowRect").Call(v.thumbnailSidebar, uintptr(unsafe.Pointer(&sidebar)))
	user32.NewProc("ClientToScreen").Call(v.pageList, uintptr(unsafe.Pointer(&origin)))
	bounds.top = max(bounds.top, sidebar.top-origin.y)
	bounds.bottom = min(bounds.bottom, sidebar.bottom-origin.y)
	return bounds
}

func (v *documentView) pageAt(y int32) int {
	pane := v.app.scrollPanes[v.pageList]
	_, _, first := pane.lines()
	return first + int(y)/pane.lineHeight
}

func (v *documentView) pageListMouse(msg uint32, keys, position uintptr) bool {
	a := v.app
	xy := point{int32(int16(position)), int32(int16(position >> 16))}
	drag := &v.pageDrag
	switch msg {
	case 0x0203: // WM_LBUTTONDBLCLK
		if v.ready() && !a.busy && keys&(4|8) == 0 && contains(v.pageListBounds(), xy.x, xy.y) {
			if row := v.pageAt(xy.y); row >= 0 && row < len(v.order) {
				v.endPageDrag()
				v.openThumbnailPage(row)
				return true
			}
		}
	case 0x0201: // WM_LBUTTONDOWN
		if !v.ready() || a.busy || a.full || (!a.comparisonVisible() && (v != a.view || v.secondary || a.activeTab == nil)) ||
			keys&(4|8) != 0 || !contains(v.pageListBounds(), xy.x, xy.y) { // Use native Shift and Ctrl selection.
			return false
		}
		if row := v.pageAt(xy.y); row >= 0 && row < len(v.order) {
			setFocus.Call(v.pageList)
			*drag = thumbnailDrag{start: xy, current: xy, page: row, boundary: -1, pressed: true}
			if v == a.view && !v.secondary {
				v.guardPageDrag()
			}
			user32.NewProc("SetCapture").Call(v.pageList)
			if drag.guardPrimary {
				if capture,_,_:=user32.NewProc("GetCapture").Call(); capture!=v.pageList { v.endPageDrag() }
			}
			return true
		}
	case 0x0200: // WM_MOUSEMOVE
		if drag.pressed {
			if !v.validPrimaryThumbnailDrag() { v.endPageDrag(); return true }
			drag.current = xy
			deltaX, deltaY := xy.x-drag.start.x, xy.y-drag.start.y
			distance := max(max(deltaX, -deltaX), max(deltaY, -deltaY))
			if !drag.moving && !a.busy && distance >= int32(a.scale(5)) {
				// Don't navigate away from an unfinished edit just to start a drag.
				// Transfers between documents already have their own save continuation.
				if drag.guardPrimary && !a.comparisonVisible() && !v.canReorderThumbnails() {
					v.endPageDrag()
					a.reportStatus(a.uiText(uiFinishEditBeforePageMove))
					return true
				}
				if !v.inPageSelection(drag.page) {
					v.selectOnlyPage(drag.page)
				}
				if !drag.pressed || !v.validPrimaryThumbnailDrag() {
					v.endPageDrag()
					return true
				}
				drag.moving = true
				if drag.guardPrimary {
					drag.primarySelection=slices.Clone(v.selectedPagePositions())
					if len(drag.primarySelection)==0 { v.endPageDrag(); return true }
				}
				v.showPageDragPreview()
				v.schedule()
				user32.NewProc("SetTimer").Call(v.pageList, thumbnailDragTimer, 160, 0)
			}
			if drag.moving {
				drag.preview.move(v.thumbnailScreenPoint())
				v.updatePageDrop()
			}
			return true
		}
	case 0x0202: // WM_LBUTTONUP
		if drag.pressed {
			if !v.validPrimaryThumbnailDrag() { v.endPageDrag(); return true }
			drag.current = xy
			if drag.moving {
				v.updatePageDrop()
			}
			last := *drag
			v.endPageDrag()
			if !last.moving {
				v.selectOnlyPage(last.page)
			} else if !a.busy && last.overDelete && a.mode == idPagesTab {
				v.deleteSelectedPages()
			} else if !a.busy && last.target == v {
				if v.canReorderThumbnails() && last.boundary >= 0 && last.boundary <= len(v.order) {
					v.moveSelectedPages(dropPosition(v.selectedPagePositions(), last.boundary))
				}
			} else if !a.busy && last.target != nil {
				a.insertDraggedPages(v, last.target, last.boundary)
			}
			return true
		}
	case 0x0113: // WM_TIMER
		if keys == thumbnailDragTimer && drag.moving {
			if !v.validPrimaryThumbnailDrag() { v.endPageDrag(); return true }
			if target := drag.target; target != nil {
				xy := v.thumbnailPoint(target)
				bounds := target.pageListBounds()
				bar := a.scrollPanes[target.pageList].bar
				margin := int32(a.scale(24))
				if xy.y < bounds.top+margin {
					bar.setPosition(bar.position - 1)
				} else if xy.y >= bounds.bottom-margin {
					bar.setPosition(bar.position + 1)
				}
				v.updatePageDrop()
			}
			return true
		}
	case 0x0215, 0x001f: // WM_CAPTURECHANGED, WM_CANCELMODE
		v.endPageDrag()
	}
	return false
}

func (v *documentView) guardPageDrag() {
	drag, a := &v.pageDrag, v.app
	drag.guardPrimary = true
	drag.primaryTab, drag.primaryGeneration = a.activeTab, v.generation
	drag.primaryMode = a.mode
	if a.comparisonVisible() {
		drag.primaryComparison = a.comparison.tab
	}
}

// The active document owns the history. The comparison partner remains a
// copy source/target, never an implicit reorder of a different document.
func (v *documentView) canReorderThumbnails() bool {
	a := v.app
	if a.readOnly { return false }
	return v == a.view && !v.secondary && a.activeTab != nil && v.ready() && !a.busy && !a.full &&
		!v.dragging && !v.selection.active() && v.contentMove.pick.source == 0 &&
		a.pan.owner == nil && a.guideGesture.view == nil && !a.objects.pressed &&
		!a.objects.crop.active && !a.textTool.inline.mouseSelecting && !a.inlineDirty()
}

// Do not dispatch a stale drag after a tab, tool, order or selection change.
func (v *documentView) validPrimaryThumbnailDrag() bool {
	drag, a := &v.pageDrag, v.app
	if !drag.guardPrimary {
		return v.secondary && v == a.comparison.view && a.comparisonVisible() && !a.busy && v.ready()
	}
	return v == a.view && a.activeTab != nil && a.activeTab == drag.primaryTab &&
		v.generation == drag.primaryGeneration && a.mode == drag.primaryMode &&
		!a.busy && !a.full && a.comparisonVisible() == (drag.primaryComparison != nil) &&
		(drag.primaryComparison == nil || drag.primaryComparison == a.comparison.tab) &&
		v.ready() && drag.page >= 0 && drag.page < len(v.order) &&
		(!drag.moving || slices.Equal(v.selectedPagePositions(), drag.primarySelection))
}

func (v *documentView) draggedPage() int {
	if drag := &v.pageDrag; drag.moving && drag.page >= 0 && drag.page < len(v.order) {
		return v.order[drag.page]
	}
	return 0
}

func (v *documentView) showPageDragPreview() {
	number := v.draggedPage()
	if number == 0 {
		return
	}
	d, drag := v.app.scale, &v.pageDrag
	image := v.thumbnails.frames[number].image
	if image == nil && v.box() == "crop" {
		image = v.reading.frames[number].image
	}
	size := v.pageDimensions(number, "crop")
	if image != nil {
		size = pageSize{float64(image.width), float64(image.height)}
	}
	pictureW, pictureH := d(88), d(112)
	if size.width > 0 && size.height > 0 {
		fit := min(float64(pictureW)/size.width, float64(pictureH)/size.height)
		pictureW, pictureH = max(1, int(size.width*fit)), max(1, int(size.height*fit))
	}
	padding := d(5)
	width, height := max(d(38), pictureW)+2*padding, max(d(38), pictureH)+2*padding
	count := len(v.selectedPagePositions())
	drag.preview.show(v.app.window, v.thumbnailScreenPoint(), point{int32(width), int32(height)}, int32(d(13)), int32(d(7)), func(dc uintptr) {
		bounds := rect{right: int32(width), bottom: int32(height)}
		fillColor(dc, bounds, panelColor)
		edge:=divider
		if count>1 && v.pageFeedbackEnabled() { edge=selectionColor }
		rounded(dc, bounds, d(7), panelColor, edge)
		x, y := (width-pictureW)/2, (height-pictureH)/2
		if image != nil {
			gdi32.NewProc("SetStretchBltMode").Call(dc, 4)
			drawBitmap(dc, image, x, y, pictureW, pictureH)
		} else {
			paper := rect{int32(x), int32(y), int32(x + pictureW), int32(y + pictureH)}
			fillColor(dc, paper, paletteColor{235, 234, 232})
			drawText(dc, strconv.Itoa(drag.page+1), paper, v.app.labelFont, paperInkColor, 1)
		}
		if count > 1 {
			label := strconv.Itoa(count)
			if v.pageFeedbackEnabled() { label="×"+label }
			w := v.app.captionWidth(label, v.app.labelFont) + d(14)
			right, bottom := width-d(2), height-d(2)
			badge := rect{int32(max(2, right-w)), int32(bottom - d(22)), int32(right), int32(bottom)}
			fill := uiColors["toolbarActive"]
			rounded(dc, badge, d(7), fill, fill)
			drawText(dc, label, badge, v.app.labelFont, textColor, 1)
		}
	})
}

func (v *documentView) thumbnailScreenPoint() point {
	xy := v.pageDrag.current
	owner := v.pageList
	if v.pageDrag.overview { owner = v.app.window }
	user32.NewProc("ClientToScreen").Call(owner, uintptr(unsafe.Pointer(&xy)))
	return xy
}

func (v *documentView) thumbnailPoint(target *documentView) point {
	xy := v.pageDrag.current
	if target != v {
		xy = v.thumbnailScreenPoint()
		user32.NewProc("ScreenToClient").Call(target.pageList, uintptr(unsafe.Pointer(&xy)))
	}
	return xy
}

func (v *documentView) updatePageDrop() {
	a := v.app
	drag := &v.pageDrag
	oldTarget, oldBoundary, oldDelete := drag.target, drag.boundary, drag.overDelete
	drag.target, drag.boundary, drag.overDelete = nil, -1, false
	canReorder := v.canReorderThumbnails()
	for _, target := range [...]*documentView{a.view, a.comparison.view} {
		if target == nil || (target == v && !canReorder) || (target != v && !a.comparisonVisible()) || !target.ready() {
			continue
		}
		visible, _, _ := user32.NewProc("IsWindowVisible").Call(target.pageList)
		xy := v.thumbnailPoint(target)
		if visible == 0 || !contains(target.pageListBounds(), xy.x, xy.y) {
			continue
		}
		row := target.pageAt(xy.y)
		line := a.scrollPanes[target.pageList].lineHeight
		if int(xy.y)%line >= line/2 {
			row++
		}
		drag.target, drag.boundary = target, min(row, len(target.order))
		break
	}
	if drag.target == nil && canReorder && a.mode == idPagesTab && a.settingsWidth > 0 && !a.full {
		screen := v.thumbnailScreenPoint()
		hover, _, _ := user32.NewProc("WindowFromPoint").Call(uintptr(uint32(screen.x)) | uintptr(uint32(screen.y))<<32)
		drag.overDelete = hover == v.deleteButton && len(v.selectedPagePositions()) < len(v.order)
	}
	if oldTarget != drag.target || oldBoundary != drag.boundary {
		if oldTarget != nil {
			invalidate(oldTarget.pageList)
		}
		if drag.target != nil && drag.target != oldTarget {
			invalidate(drag.target.pageList)
		}
	}
	if oldDelete != drag.overDelete {
		invalidate(v.deleteButton)
	}
}

func (v *documentView) endPageDrag() {
	if !v.pageDrag.pressed {
		return
	}
	owner, timer := v.pageList, uintptr(thumbnailDragTimer)
	if v.pageDrag.overview {
		owner, timer = v.app.window, overviewDragTimer
		v.invalidateCanvas()
	}
	target, overDelete := v.pageDrag.target, v.pageDrag.overDelete
	v.pageDrag.preview.close()
	v.pageDrag = thumbnailDrag{}
	user32.NewProc("KillTimer").Call(owner, timer)
	if capture, _, _ := user32.NewProc("GetCapture").Call(); capture == owner {
		user32.NewProc("ReleaseCapture").Call()
	}
	if target != nil {
		invalidate(target.pageList)
	}
	if overDelete {
		invalidate(v.deleteButton)
	}
}

func (a *app) cancelPageDrag() bool {
	cancelled := false
	for _, v := range [...]*documentView{a.view, a.comparison.view} {
		if v != nil && v.pageDrag.pressed {
			v.endPageDrag()
			cancelled = true
		}
	}
	return cancelled
}

// Presentation only: never consume mouse messages or modify selection/drag.
func (v *documentView) thumbnailHover(message uint32, position uintptr) {
	row:=0
	switch message {
	case 0x0200: // WM_MOUSEMOVE
		if v.pageFeedbackEnabled() && v.ready() && !v.app.busy && !v.pageDrag.pressed {
			xy:=point{int32(int16(position)),int32(int16(position>>16))}
			if contains(v.pageListBounds(),xy.x,xy.y) && trackMouseLeave(v.pageList) {
				index:=v.pageAt(xy.y)
				if index>=0 && index<len(v.order) { row=index+1 }
			}
		}
	case 0x02a3,0x0018,0x000a,0x0082,0x0201,0x0215,0x001f,0x0197:
		// Leave, visibility, enable, destroy, click, capture or scroll.
	default:
		return
	}
	if v.thumbnailHoverRow!=row {
		v.thumbnailHoverRow=row
		invalidate(v.pageList)
	}
}
