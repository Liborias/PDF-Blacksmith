package main

// Comparison columns are local to the document viewport; none of these
// coordinates belong to the outer Tools/Properties docks.
type comparisonColumn struct {
	left, right, railLeft, documentLeft int
}

func comparisonColumns(left, right, minThumb, maxThumb, railWidth int, hidden [2]bool) [2]comparisonColumn {
	right = max(left, right)
	mid := left + (right-left)/2
	// Preserve the two-pixel separator whenever both readers can fit.
	halfGap := 0
	if right-left >= 4 {
		halfGap = 1
	}
	columns := [2]comparisonColumn{
		{left: left, right: mid-halfGap},
		{left: mid+halfGap, right: right},
	}
	for i := range columns {
		c := &columns[i]
		width := c.right-c.left
		// Reserve a local rail even when thumbnails are hidden. Give at
		// least half of a very narrow column to the reader itself.
		rail := min(max(0,railWidth),max(0,width/2))
		budget := max(0,width-rail-max(1,width/2))
		c.railLeft = c.left
		if !hidden[i] {
			thumb := max(minThumb,min(maxThumb,width/4))
			c.railLeft += min(max(0,thumb),budget)
		}
		c.documentLeft = c.railLeft+rail
	}
	return columns
}

// An overlay hides both thumbnail strips without changing their manual state.
func comparisonHiddenThumbs(manual, available [2]bool, temporary bool) [2]bool {
	return [2]bool{manual[0] || !available[0] || temporary,manual[1] || !available[1] || temporary}
}

func comparisonNeedsExpansion(manual, available [2]bool) bool {
	return (available[0] && manual[0]) || (available[1] && manual[1])
}

func expandComparisonThumbs(manual, available [2]bool) [2]bool {
	for i := range manual { if available[i] { manual[i]=false } }
	return manual
}

// A footer prioritizes page/zoom readout and navigation over a long name.
// All positions are relative to the local reader column.
type comparisonFooterPlan struct {
	previous,next,buttonWidth,nameLeft,nameWidth,locationLeft,locationWidth int
}

func comparisonFooterLayout(width,pad,button,gap,locationPreferred,nameMin int) comparisonFooterPlan {
	var p comparisonFooterPlan
	width=max(0,width)
	pad=min(max(0,pad),width/2)
	left,right:=pad,width-pad
	if right-left>=2*(button+gap)+nameMin {
		p.previous,p.next,p.buttonWidth=left,right-button,button
		left+=button+gap
		right-=button+gap
	}
	available:=max(0,right-left)
	p.locationWidth=min(available,locationPreferred)
	p.locationLeft=right-p.locationWidth
	if available-p.locationWidth-gap>=nameMin {
		p.nameLeft,p.nameWidth=left,available-p.locationWidth-gap
	}
	return p
}

func comparisonClickActivates(leftPress,inOther,ready,busy,gesture bool) bool {
	return leftPress && inOther && ready && !busy && !gesture
}

// A deferred wheel is valid only at its original pointer location.
func comparisonWheelReplayAllowed(deferred, samePointer bool) bool {
	return !deferred || samePointer
}

func comparisonLocalFits(width,height,pad,button,zoom,gap,row,minCanvas int) bool {
	return width>=2*pad+7*button+zoom+7*gap && height>=row+minCanvas
}

// 2 = full row, 1 = complete popup, 0 = preserve global fallback.
func comparisonLocalMode(width,height,pad,button,zoom,gap,row,minCanvas int) int {
	if comparisonLocalFits(width,height,pad,button,zoom,gap,row,minCanvas) {return 2}
	if width>=2*pad+zoom && height>=row+minCanvas {return 1}
	return 0
}

func comparisonSearchStep(current,step,count int) int {
	if count<=0 {return -1}
	if current<0 || current>=count {if step<0 {return count-1};return 0}
	return (current+step+count)%count
}
