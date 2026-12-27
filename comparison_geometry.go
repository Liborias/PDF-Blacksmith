package main

import (
 "fmt"
 "path"
 "strings"
)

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
	return width>=2*pad+10*button+zoom+10*gap && height>=row+minCanvas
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

// One row only. Reserve page information first, then search and name;
// optional search navigation and selection disappear as space contracts.
type comparisonFooterSlot struct {left,width int}
func comparisonSingleFooter(width,pad,gap,button,count,edit,page,location,selectionWidth int) ([10]comparisonFooterSlot,comparisonFooterSlot) {
	var slots [10]comparisonFooterSlot
	var selection comparisonFooterSlot
	budget:=max(0,width-2*pad)
	// All lengths are in scaled pixels. Charge a trailing gap conservatively.
	used:=0
	reserve:=func(i,n int) bool {if n<=0 || used+n+gap>budget {return false};slots[i].width=n;used+=n+gap;return true}
	reserve(8,location)
	reserve(7,page)
	if used+2*(button+gap)<=budget {reserve(6,button);reserve(9,button)}
	// Keep a compact field plus clear together.
	if used+edit+button+2*gap<=budget {reserve(1,edit);reserve(5,button)}
	if slots[1].width>0 && used+count+2*button+3*gap<=budget {reserve(2,count);reserve(3,button);reserve(4,button)}
	if budget-used>=selectionWidth+gap+edit {selection.width=selectionWidth;used+=selectionWidth+gap}
	if budget-used>gap {reserve(0,budget-used-gap)}
	left:=pad
	for i:=range slots {if slots[i].width>0 {slots[i].left=left;left+=slots[i].width+gap}}
	if selection.width>0 {selection.left=left}
	return slots,selection
}

// A surface contains a particular camera, not just a document raster.
func comparisonSurfaceCameraMatches(oldPage,page int,oldZoom,zoom,oldX,x,oldY,y float64) bool {
 return oldPage==page && oldZoom==zoom && oldX==x && oldY==y
}

// Same one-row footer, but reserve search controls only when useful.
// The clear button adjoins the edit (no intervening gap).
func comparisonSearchFooter(width,pad,gap,button,count,edit,page,location,selectionWidth int,query,matches bool) ([10]comparisonFooterSlot,comparisonFooterSlot) {
 var slots [10]comparisonFooterSlot
 var selection comparisonFooterSlot
 budget:=max(0,width-2*pad)
 used:=0
 reserve:=func(i,n int)bool {if n<=0||used+n+gap>budget{return false};slots[i].width=n;used+=n+gap;return true}
 reserve(8,location);reserve(7,page)
 if used+2*(button+gap)<=budget {reserve(6,button);reserve(9,button)}
 if reserve(1,edit) {
  if query && edit>button {slots[1].width-=button;slots[5].width=button}
  if matches && used+count+2*button+3*gap<=budget {reserve(2,count);reserve(3,button);reserve(4,button)}
 }
 if budget-used>=selectionWidth+gap+edit {selection.width=selectionWidth;used+=selectionWidth+gap}
 if budget-used>gap {reserve(0,budget-used-gap)}
 // search cluster first, then page controls. Preserve original slot IDs.
 left:=pad
 for _,i:=range []int{0,1,5,2,3,4,6,7,8,9} {if slots[i].width>0 {slots[i].left=left;left+=slots[i].width;if i!=1||slots[5].width==0 {left+=gap}}}
 if selection.width>0 {selection.left=left}
 return slots,selection
}


// Align the outer left group control with the first local thumbnail ear
// when the rail can accommodate both. Otherwise keep its outer fallback.
func comparisonGroupEarFits(width,height,minWidth,top,groupPitch,minEar int) bool {
 return width>=minWidth && height>=top+groupPitch+minEar
}


// Menu labels are presentation only: the selected index still identifies
// the original tab. Windows paths are handled identically in all Go tests.
func comparisonDocumentLabels(paths []string) []string {
 labels:=make([]string,len(paths))
 counts:=make(map[string]int)
 for i,p:=range paths{
  labels[i]=path.Base(strings.ReplaceAll(p,"\\","/"))
  counts[strings.ToLower(labels[i])]++
 }
 used:=make(map[string]int)
 for i,p:=range paths{
  if counts[strings.ToLower(labels[i])]>1{
   dir:=path.Dir(strings.ReplaceAll(p,"\\","/"))
   labels[i]+=" · "+dir
  }
  key:=strings.ToLower(labels[i])
  used[key]++
  if used[key]>1{labels[i]+=fmt.Sprintf(" (%d)",used[key])}
 }
 return labels
}
