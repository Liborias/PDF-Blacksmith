package main

// Keep the comparison renderer and its existing selection behavior intact.
func (v *documentView) pageFeedbackEnabled() bool {
	return v!=nil && !v.secondary && v.app!=nil && !v.app.comparisonVisible()
}

func (v *documentView) nativePageAnchor() int {
	anchor:=-1
	if v.pageList!=0 {
		raw,_,_:=sendMessage.Call(v.pageList,lbGetAnchorIndex,0,0)
		anchor=int(int32(raw))
	}
	return validPageAnchor(len(v.order),v.page,anchor)
}

func (v *documentView) pageMarks(index int) pageSelectionMarks {
	anchor:=v.overviewAnchor
	if !v.overview { anchor=v.nativePageAnchor() }
	return selectionMarks(len(v.order),index,v.page,anchor,len(v.selectedPagePositions()),v.inPageSelection(index))
}

// Refresh both the old and new current-page markers without invalidating the
// thumbnail list for every pixel of scroll on the same page. Selection changes
// also invalidate explicitly in the native selection handlers.
func (v *documentView) refreshPageSelectionFeedback() {
	enabled:=v.pageFeedbackEnabled()
	count:=0
	if v.ready() { count=len(v.selectedPagePositions()) }
	if v.thumbnailFeedbackPage!=v.page || v.thumbnailFeedbackCount!=count || v.thumbnailFeedbackActive!=enabled {
		v.thumbnailFeedbackPage,v.thumbnailFeedbackCount,v.thumbnailFeedbackActive=v.page,count,enabled
		if v.pageList!=0 { invalidate(v.pageList) }
	}
	v.updateThumbnailHeading()
	if !v.secondary && v.footerSelection!=0 {v.app.setComparisonLabel(v.footerSelection,v.app.pageSelectionCaption(v))}
}

func (v *documentView) paintPageSelectionCard(dc uintptr,card rect,base paletteColor,marks pageSelectionMarks) {
	if card.right<=card.left || card.bottom<=card.top { return }
	fill,edge:=base,uiColors["thumbnailOutlineSoft"]
	if marks.selected { fill,edge=uiColors["selected"],uiColors["thumbnailOutline"] }
	rounded(dc,card,v.app.scale(6),fill,edge)
}

func (v *documentView) paintPageSelectionMarks(dc uintptr,card,label rect,marks pageSelectionMarks) {
	d:=v.app.scale
	if marks.active && card.right-card.left>=int32(d(18)) && card.bottom-card.top>=int32(d(20)) {
		left,top:=card.left+int32(d(2)),card.top+int32(d(6))
		fillColor(dc,rect{left,top,left+int32(max(1,d(3))),card.bottom-int32(d(6))},selectionColor)
	}
	v.paintPageSelectionAnchor(dc,card,label,marks)
}

func (v *documentView) paintPageSelectionAnchor(dc uintptr,card,label rect,marks pageSelectionMarks) {
	d:=v.app.scale
	// The range anchor is a small geometric status marker, not a command
	// icon. Place it in the label band, never on the rendered PDF page.
	if marks.anchor && card.right-card.left>=int32(d(48)) && label.bottom-label.top>=int32(d(12)) {
		size:=int32(max(2,d(5)))
		right:=card.right-int32(d(6))
		top:=(label.top+label.bottom-size)/2
		if top>=card.top && top+size<=card.bottom {
			rounded(dc,rect{right-size,top,right,top+size},int(size),uiColors["focus"],uiColors["focus"])
		}
	}
}

// Sidebar thumbnails have no enclosing border or permanent current-page
// stripe. The actual PDF bitmap is drawn independently and stays unchanged.
func (v *documentView) paintThumbnailCard(dc uintptr,card rect,marks pageSelectionMarks,hovered bool) {
	if card.right<=card.left || card.bottom<=card.top { return }
	fillColor(dc,card,uiColors[thumbnailCardFill(marks,hovered)])
}
