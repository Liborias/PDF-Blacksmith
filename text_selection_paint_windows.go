package main

import "math"

// Paint a translucent tint, not PDF annotations or character formatting.
// Clip each rectangle to its page; the caller retains viewport DC clipping.
func paintTextSelectionTint(dc uintptr, area rect, bounds []searchRect, dim [2]float64) {
 if len(bounds)==0 || dim[0]<=0 || dim[1]<=0 || area.right<=area.left || area.bottom<=area.top {return}
 mask,_,_:=createSurfaceDC.Call(dc)
 if mask==0 {return}
 defer deleteSurfaceDC.Call(mask)
 bitmap,_,_:=createSurfaceBitmap.Call(dc,1,1)
 if bitmap==0 {return}
 defer gdiDelete.Call(bitmap)
 old,_,_:=gdiSelect.Call(mask,bitmap)
 if old==0 || old==^uintptr(0) {return}
 defer gdiSelect.Call(mask,old)
 fillColor(mask,rect{right:1,bottom:1},selectionColor)
 w,h:=float64(area.right-area.left),float64(area.bottom-area.top)
 for _,raw:=range bounds {
  if math.IsNaN(raw[0]+raw[1]+raw[2]+raw[3]) || math.IsInf(raw[0]+raw[1]+raw[2]+raw[3],0) {continue}
  left:=max(0,min(1,raw[0]/dim[0]))
  top:=max(0,min(1,raw[1]/dim[1]))
  right:=max(0,min(1,raw[2]/dim[0]))
  bottom:=max(0,min(1,raw[3]/dim[1]))
  if right<=left || bottom<=top {continue}
  box:=rect{area.left+int32(math.Floor(w*left)),area.top+int32(math.Floor(h*top)),area.left+int32(math.Ceil(w*right)),area.top+int32(math.Ceil(h*bottom))}
  box=intersectInlineRect(area,box)
  if box.right>box.left && box.bottom>box.top {
   // Partial opacity preserves original glyphs on both light and dark paper.
   alphaBlend.Call(dc,uintptr(box.left),uintptr(box.top),uintptr(box.right-box.left),uintptr(box.bottom-box.top),mask,0,0,1,1,112<<16)
  }
 }
}
