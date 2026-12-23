package main

import (
 "syscall"
 "unsafe"
)

// Install after all controls exist. A focused native child can receive
// WM_MOUSEWHEEL even when the pointer is over the other panel. Consume
// the message exactly once; an open native combo retains its behavior.
var printWheelChildSubclass=syscall.NewCallback(func(hwnd uintptr,msg uint32,wParam,lParam,id,data uintptr)uintptr{
 if d:=activePrintPreview;d!=nil&&msg==0x020a{
  if window.routePrintWheel(d,wParam,lParam){return 0}
 }
 r,_,_:=defSubclass.Call(hwnd,uintptr(msg),wParam,lParam)
 return r
})
var printWheelChildEnum=syscall.NewCallback(func(hwnd,lParam uintptr)uintptr{
 d:=activePrintPreview
 if d==nil{return 0}
 ok,_,_:=comctl32.NewProc("SetWindowSubclass").Call(hwnd,printWheelChildSubclass,171,0)
 if ok==0{d.wheelRoutingOK=false;return 0}
 return 1
})
func (a *app) installPrintWheelRouting(d *printPreviewDialog)bool{
 d.wheelRoutingOK=true
 user32.NewProc("EnumChildWindows").Call(d.hwnd,printWheelChildEnum,0)
 return d.wheelRoutingOK
}
func (d *printPreviewDialog) printComboDropped()bool{
 for _,hwnd:=range []uintptr{d.printerCombo,d.parityCombo,d.paperControls.paper,d.paperControls.source,d.colorControls.resolution,d.scaleControls.percent}{
  if hwnd==0{continue}
  if dropped,_,_:=sendMessage.Call(hwnd,0x0157,0,0);dropped!=0{return true} // CB_GETDROPPEDSTATE
 }
 return false
}
func (a *app) routePrintWheel(d *printPreviewDialog,wParam,lParam uintptr)bool{
 if d.pdf.saving!=nil{return true}
 x,y:=printPreviewMousePoint(lParam)
 pt:=struct{x,y int32}{int32(x),int32(y)}
 if ok,_,_:=user32.NewProc("ScreenToClient").Call(d.hwnd,uintptr(unsafe.Pointer(&pt)));ok==0{return false}
 x,y=int(pt.x),int(pt.y)
 target:=printWheelTarget(d.settingsWheelRect,d.previewCanvasRect(),x,y,d.printComboDropped())
 if target==printWheelNative{return false}
 delta:=int(int16(wParam>>16))
 switch target{
 case printWheelSettings:
  d.wheelRemainder+=delta
  ticks:=d.wheelRemainder/120
  d.wheelRemainder%=120
  if ticks!=0{a.scrollPrintSettings(d,d.settingsOffset-ticks*a.scale(48))}
 case printWheelPreview:
  if d.opening||d.previewSideCount()==0||d.rangeError!=nil{return true}
  c:=&d.zoomControls
  c.wheel+=delta
  ticks:=c.wheel/120
  c.wheel%=120
  if ticks!=0{d.viewport.normalize();a.changePrintPreviewZoom(d,d.viewport.zoom+ticks*printPreviewZoomStep,float64(x),float64(y))}
 }
 // Outside the panels: do not accidentally change a focused combo.
 return true
}
