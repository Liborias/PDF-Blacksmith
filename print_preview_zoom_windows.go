package main

import (
 "fmt"
 "unsafe"
)

const (
 previewPrintZoomOut=49
 previewPrintZoomIn=50
 previewPrintZoomFit=51
)
type printPreviewZoomControls struct {
 minus,plus,fit,label uintptr
 dragging bool
 lastX,lastY,wheel int
}
func (d *printPreviewDialog) previewCanvasRect()printLayoutRect{
 b:=d.canvas
 return printLayoutRect{int(b.left),int(b.top),int(b.right-b.left),int(b.bottom-b.top)}
}
func (a *app) refreshPrintPreviewZoom(d *printPreviewDialog){
 c:=&d.zoomControls
 if c.minus==0{return}
 d.viewport.normalize()
 enabled:=!d.opening&&d.session!=nil&&d.rangeError==nil
 setEnabled(c.minus,enabled&&d.viewport.zoom>printPreviewZoomMin)
 setEnabled(c.plus,enabled&&d.viewport.zoom<printPreviewZoomMax)
 setEnabled(c.fit,enabled&&d.viewport.zoom!=printPreviewZoomMin)
 setText(c.label,fmt.Sprintf("%d %%",d.viewport.zoom))
}
func (a *app) changePrintPreviewZoom(d *printPreviewDialog,zoom int,x,y float64){
 if d.opening||d.session==nil||d.rangeError!=nil{return}
 d.viewport.changeZoom(d.session.metrics,d.previewCanvasRect(),float64(a.scale(12)),zoom,x,y)
 a.refreshPrintPreviewZoom(d)
 invalidate(d.hwnd)
}
func (a *app) handlePrintPreviewZoomCommand(d *printPreviewDialog,id int)bool{
 d.viewport.normalize()
 next:=d.viewport.zoom
 switch id{
 case previewPrintZoomOut:next-=printPreviewZoomStep
 case previewPrintZoomIn:next+=printPreviewZoomStep
 case previewPrintZoomFit:next=printPreviewZoomMin
 default:return false
 }
 b:=d.previewCanvasRect()
 a.changePrintPreviewZoom(d,next,float64(b.x)+float64(b.w)/2,float64(b.y)+float64(b.h)/2)
 return true
}
func printPreviewMousePoint(lParam uintptr)(int,int){
 return int(int16(lParam&0xffff)),int(int16(lParam>>16&0xffff))
}
func (a *app) stopPrintPreviewDrag(d *printPreviewDialog){
 if !d.zoomControls.dragging{return}
 d.zoomControls.dragging=false
 capture,_,_:=user32.NewProc("GetCapture").Call()
 if capture==d.hwnd{user32.NewProc("ReleaseCapture").Call()}
}
func (a *app) handlePrintPreviewPointer(d *printPreviewDialog,message uint32,wParam,lParam uintptr)bool{
 c:=&d.zoomControls
 x,y:=printPreviewMousePoint(lParam)
 b:=d.previewCanvasRect()
 inside:=func()bool{return x>=b.x&&x<b.x+b.w&&y>=b.y&&y<b.y+b.h}
 switch message{
 case 0x0215: // WM_CAPTURECHANGED
  c.dragging=false
  return false
 case 0x001f: // WM_CANCELMODE
  a.stopPrintPreviewDrag(d)
  return false
 case 0x0202: // WM_LBUTTONUP
  if c.dragging{a.stopPrintPreviewDrag(d);return true}
  return false
 }
 if d.opening||d.session==nil||d.rangeError!=nil{a.stopPrintPreviewDrag(d);return false}
 switch message{
 case 0x0201: // WM_LBUTTONDOWN
  if inside()&&d.viewport.zoom>printPreviewZoomMin{
   c.dragging=true;c.lastX,c.lastY=x,y
   user32.NewProc("SetCapture").Call(d.hwnd)
   return true
  }
 case 0x0200: // WM_MOUSEMOVE
  if c.dragging{
   if wParam&1==0{a.stopPrintPreviewDrag(d);return true}
   d.viewport.panX+=float64(x-c.lastX);d.viewport.panY+=float64(y-c.lastY)
   c.lastX,c.lastY=x,y
   d.viewport.transform(d.session.metrics,b,float64(a.scale(12)))
   invalidate(d.hwnd)
   return true
  }
 case 0x020a: // WM_MOUSEWHEEL (screen coordinates)
  var pt struct{x,y int32}
  pt.x,pt.y=int32(x),int32(y)
  ok,_,_:=user32.NewProc("ScreenToClient").Call(d.hwnd,uintptr(unsafe.Pointer(&pt)))
  if ok==0{return false}
  x,y=int(pt.x),int(pt.y)
  if inside(){
   c.wheel+=int(int16(wParam>>16))
   ticks:=c.wheel/120;c.wheel%=120
   if ticks!=0{a.changePrintPreviewZoom(d,d.viewport.zoom+ticks*printPreviewZoomStep,float64(x),float64(y))}
   return true
  }
 }
 return false
}
