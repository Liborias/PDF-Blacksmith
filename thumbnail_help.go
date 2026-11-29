package main

type thumbnailHelpKind uint8
const (
	thumbnailHelpBrowse thumbnailHelpKind = iota
	thumbnailHelpEdit
	thumbnailHelpCompare
)

// Comparison has independent navigation/drag paths. Do not promise the
// primary page editor's context menu in either comparison column.
func thumbnailHelpMode(comparison,editing bool) thumbnailHelpKind {
	if comparison { return thumbnailHelpCompare }
	if editing { return thumbnailHelpEdit }
	return thumbnailHelpBrowse
}

func thumbnailHintFits(width,height,contentWidth,captionWidth,minWidth,headerHeight,minList int) bool {
	return width>=minWidth && contentWidth>=captionWidth && height>=headerHeight+minList
}
