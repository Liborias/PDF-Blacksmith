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

// The sidebar uses background only. Current page is distinct from other
// selected pages; transient hover never hides either persistent state.
func thumbnailCardFill(marks pageSelectionMarks,hovered bool) string {
	if marks.active { return "toolbarActive" }
	if marks.selected { return "selected" }
	if hovered { return "hover" }
	return "panel"
}
