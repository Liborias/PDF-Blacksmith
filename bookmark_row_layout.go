package main

// Pixel-space layout shared by paint and branch hit testing. Reserve the
// title before optional icon and destination columns in a narrow dock.
type bookmarkRowLayout struct {
	branchLeft,branchRight int
	iconLeft int
	titleLeft,titleRight int
	pageLeft,pageRight int
}

func layoutBookmarkRow(width,indent,branch,icon,gap,pad,minTitle,pageWidth int) bookmarkRowLayout {
	width=max(0,width)
	left:=min(width,max(0,indent))
	right:=max(left,min(width,width-max(0,pad)))
	branchRight:=min(right,left+max(0,branch))
	r:=bookmarkRowLayout{branchLeft:left,branchRight:branchRight,iconLeft:-1,titleLeft:branchRight,titleRight:right,pageLeft:-1}
	if pageWidth>0 && right-r.titleLeft>=minTitle+gap+pageWidth {
		r.pageLeft,r.pageRight=right-pageWidth,right
		r.titleRight=r.pageLeft-gap
	}
	if icon>0 && r.titleRight-r.titleLeft>=minTitle+icon+gap {
		r.iconLeft=r.titleLeft
		r.titleLeft+=icon+gap
	}
	return r
}
