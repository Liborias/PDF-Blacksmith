package main

// Apply an explicit intersection for both the screen preview and printer
// DC, retaining the original full destination rectangle for stretching.
// The caller owns restoration of the saved GDI state on success.
func beginPrintClip(dc uintptr,left,top,right,bottom int)(uintptr,bool){
 if right<=left||bottom<=top{return 0,false}
 saved,_,_:=gdi32.NewProc("SaveDC").Call(dc)
 if int32(saved)<=0{return 0,false}
 result,_,_:=gdi32.NewProc("IntersectClipRect").Call(dc,uintptr(left),uintptr(top),uintptr(right),uintptr(bottom))
 if int32(result)<=1 {endPrintClip(dc,saved);return 0,false}
 return saved,true
}
func endPrintClip(dc,saved uintptr)bool {
 ok,_,_:=gdi32.NewProc("RestoreDC").Call(dc,saved)
 return ok!=0
}
