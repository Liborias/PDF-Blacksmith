package main

type panelEarGeometry struct {
	left,right,radius,extension int
}

// Local coordinates: the attached edge is always flush, with clearance
// only at the free tip. Extend the outline past the attachment so clipping
// removes its closing stroke and rounding at the root.
func panelEarShape(width,height,clearance,radius int,onLeft bool) panelEarGeometry {
	width,height=max(0,width),max(0,height)
	clearance=min(max(0,clearance),max(0,width-1))
	r:=panelEarGeometry{left:0,right:width-clearance}
	if !onLeft { r.left,r.right=clearance,width }
	r.radius=min(max(0,radius),min(r.right-r.left,height))
	r.extension=max(1,r.radius+1)
	return r
}

// The root joins the active visible auxiliary panel without a stroke.
// Every other ear, including the group toggle, has the rail boundary.
func panelEarRootClosed(group,auxiliaryVisible bool) bool {
	return group || !auxiliaryVisible
}
