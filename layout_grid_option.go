package main

type gridOptionLayout struct {
	checkLeft,checkTop,checkSize int
	iconLeft,iconTop,iconSize int
	textLeft,textRight int
}

// Keep the checkbox before the caption; omit the optional grid glyph before
// truncating the localized caption. Clamp all geometry to the actual row.
func layoutGridOption(width,height,pad,check,icon,gap,captionWidth int) gridOptionLayout {
	width,height=max(0,width),max(0,height)
	left:=min(width,max(0,pad))
	right:=max(left,width-max(0,pad))
	gap=max(0,gap)
	size:=min(max(0,check),min(right-left,height))
	r:=gridOptionLayout{checkLeft:left,checkTop:(height-size)/2,checkSize:size,iconLeft:-1,textLeft:left,textRight:right}
	if size>0 { r.textLeft=min(right,left+size+gap) }
	if icon>0 && icon<=height && right-r.textLeft>=icon+gap+max(0,captionWidth) {
		r.iconLeft,r.iconTop,r.iconSize=r.textLeft,(height-icon)/2,icon
		r.textLeft+=icon+gap
	}
	return r
}
