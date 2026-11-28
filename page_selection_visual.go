package main

// A selection anchor belongs to the current document's page index space.
// A missing native anchor falls back to the currently displayed page.
func validPageAnchor(count, current, anchor int) int {
	if count<=0 { return -1 }
	if anchor>=0 && anchor<count { return anchor }
	return min(max(current,0),count-1)
}

type pageSelectionMarks struct {
	selected, active, anchor bool
}

func selectionMarks(count,index,current,anchor,selectedCount int,selected bool) pageSelectionMarks {
	if index<0 || index>=count { return pageSelectionMarks{} }
	return pageSelectionMarks{
		selected:selected,
		active:index==current,
		anchor:selectedCount>1 && index==anchor,
	}
}

// Selected state takes precedence over transient pointer feedback.
func thumbnailCardRoles(selected,hovered bool) (fill,edge string) {
	if selected { return "selected","accent" }
	if hovered { return "hover","focus" }
	return "panel","thumbnailOutlineSoft"
}
