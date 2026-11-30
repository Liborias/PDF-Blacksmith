package main

// Return the two line rectangles relative to the row's top.
func recentRowLines(height,padding,gap int) (nameTop,nameBottom,pathTop,pathBottom int) {
	height=max(0,height)
	padding=min(max(0,padding),height/2)
	space:=height-2*padding
	gap=min(max(0,gap),space)
	nameTop=padding
	nameBottom=nameTop+((space-gap)*55+99)/100
	pathTop=nameBottom+gap
	pathBottom=height-padding
	return
}

// Reserve a common leading document icon gutter for both text lines.
// On extremely narrow rows preserve text rather than clipping the icon.
func recentRowIcon(width,height,preferred,gap,minText int)(size,inset int) {
 size=max(0,min(preferred,height,width-gap-minText))
 if size<max(1,preferred/2) {return 0,0}
 return size,size+gap
}

const (fileIconInset=16; fileIconWidth=34; fileIconPitch=40; fileIconCount=5)
// Include the authored left inset, five fixed-width buttons, their four
// gaps and the matching right inset. No content-dependent expansion.
func compactFilePanelWidth() int {return 2*fileIconInset+(fileIconCount-1)*fileIconPitch+fileIconWidth}
