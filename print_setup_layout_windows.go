package main

import (
 "syscall"
 "unsafe"
)

// Dedicated temporary viewport and moving content window. Both act as
// dialog-control parents; the original dialog owns all command handling.
var printSettingsSubclass=syscall.NewCallback(func(hwnd uintptr,msg uint32,wParam,lParam,id,data uintptr)uintptr {
 d:=activePrintPreview
 if d!=nil && (hwnd==d.settingsViewport||hwnd==d.settingsContent) {
  switch msg {
  case wmCommand,wmDrawItem,0x002c:
   r,_,_:=sendMessage.Call(d.hwnd,uintptr(msg),wParam,lParam);return r
  case 0x004e: // forward only this dialog's own tooltip notifications
   if lParam!=0&&d.printTooltip!=0&&(*struct{from uintptr})(unsafe.Pointer(lParam)).from==d.printTooltip{
    r,_,_:=sendMessage.Call(d.hwnd,uintptr(msg),wParam,lParam);return r
   }
  case wmCtlColorText,wmCtlColorEdit,wmCtlColorList,0x0135:
   r,_,_:=sendMessage.Call(d.hwnd,uintptr(msg),wParam,lParam);return r
  case wmEraseBkgnd:
   var b rect
   getClientRect.Call(hwnd,uintptr(unsafe.Pointer(&b)))
   fillColor(wParam,b,panelColor)
   return 1
  }
 }
 r,_,_:=defSubclass.Call(hwnd,uintptr(msg),wParam,lParam)
 return r
})

func (a *app) buildPrintSettingsViewport(d *printPreviewDialog,l printLayoutRect)bool {
 d.settingsWidth=max(1,l.w-14)
 d.settingsVisible=a.scale(l.h)
 d.settingsViewport=a.add("STATIC","",0,l.x,l.y,d.settingsWidth,l.h,0x02000000,0x00010000,0)
 if d.settingsViewport==0{return false}
 a.controlParent=d.settingsViewport
 d.settingsContent=a.add("STATIC","",0,0,0,d.settingsWidth,1,0x02000000,0x00010000,0)
 a.controlParent=d.hwnd
 if d.settingsContent==0{return false}
 for _,hwnd:=range []uintptr{d.settingsViewport,d.settingsContent} {
  ok,_,_:=comctl32.NewProc("SetWindowSubclass").Call(hwnd,printSettingsSubclass,1,0)
  if ok==0{return false}
 }
 d.settingsBar=a.addPanelScrollbar(d.hwnd,func(position int){a.scrollPrintSettings(d,position)})
 if d.settingsBar==nil||d.settingsBar.handle==0{return false}
 place(d.settingsBar.handle,a.scale(l.x+d.settingsWidth),a.scale(l.y),a.scale(14),d.settingsVisible)
 return true
}

func (a *app) scrollPrintSettings(d *printPreviewDialog,position int) {
 if d.settingsContent==0{return}
 position=clampPrintSettingsScroll(d.settingsTotal,d.settingsVisible,position)
 if position!=d.settingsOffset {
  d.settingsOffset=position
  place(d.settingsContent,0,-position,a.scale(d.settingsWidth),max(d.settingsVisible,d.settingsTotal))
 }
 if d.settingsBar!=nil {d.settingsBar.update(d.settingsTotal,d.settingsVisible,position,true)}
}

type printScaleChildPosition struct {handle uintptr;x,y int}

// Capture only direct children in the settings content. Keep original
// positions, including static labels. Moving with SWP_NOSIZE preserves
// the native combo drop height and all original control state.
func (a *app) capturePrintScaleLayout(d *printPreviewDialog,height int)bool{
 c:=&d.scaleControls
 if !c.ready||d.settingsContent==0{return false}
 getRect:=user32.NewProc("GetWindowRect")
 mapPoints:=user32.NewProc("MapWindowPoints")
 getWindow:=user32.NewProc("GetWindow")
 bounds:=func(h uintptr)(rect,bool){
  var b rect
  if ok,_,_:=getRect.Call(h,uintptr(unsafe.Pointer(&b)));ok==0{return b,false}
  mapPoints.Call(0,d.settingsContent,uintptr(unsafe.Pointer(&b)),2)
  return b,true
 }
 status,ok:=bounds(c.status);if !ok{return false}
 c.statusTop=int(status.top)
 c.downstream=nil
 h,_,_:=getWindow.Call(d.settingsContent,5) // GW_CHILD
 for count:=0;h!=0;count++{
  if count>=512{return false}
  b,ok:=bounds(h);if !ok{return false}
  if int(b.top)>=d.pdf.rangeTop&&(d.pdf.host==nil||!d.pdf.host.panelLabels[h]){c.downstream=append(c.downstream,printScaleChildPosition{h,int(b.left),int(b.top)})}
  h,_,_=getWindow.Call(h,2) // GW_HWNDNEXT
 }
 c.fullHeight=a.scale(height)
 c.layoutReady=true
 c.expanded=true // all captured positions describe the expanded layout
 return true
}

func (a *app) relayoutPrintScaleControls(d *printPreviewDialog,custom bool){
 c:=&d.scaleControls
 if !c.layoutReady||c.expanded==custom{return}
 c.expanded=custom
 a.layoutPrintSettings(d)
}

// Work from captured positions on every switch. Only the scale row,
// driver-only blocks and shared output panel can change the total height.
func (a *app) layoutPrintSettings(d *printPreviewDialog){
 c:=&d.scaleControls
 if !c.layoutReady{return}
 offset:=printScaleLayoutOffset(c.expanded,c.compactDelta)
 pdf:=&d.pdf
 panel:=a.placePrintPDFPanel(d)
 source,driver:=0,0
 if pdf.active{source=pdf.orientationTop-pdf.sourceTop;driver=pdf.contentTop-pdf.driverTop}
 move:=user32.NewProc("SetWindowPos")
 for _,p:=range c.downstream{
  if (p.y>=pdf.sourceTop&&p.y<pdf.orientationTop)||(p.y>=pdf.driverTop&&p.y<pdf.contentTop){
   showControl(p.handle,!pdf.active)
   if pdf.active{continue}
  }
  y:=p.y+panel
  if p.y>=pdf.orientationTop{y-=source}
  if p.y>=c.statusTop{y-=offset}
  if p.y>=pdf.contentTop{y-=driver}
  move.Call(p.handle,0,uintptr(p.x),uintptr(y),0,0,0x15) // NOSIZE | NOZORDER | NOACTIVATE
 }
 d.settingsTotal=c.fullHeight-offset+panel-source-driver
 d.settingsOffset=clampPrintSettingsScroll(d.settingsTotal,d.settingsVisible,d.settingsOffset)
 place(d.settingsContent,0,-d.settingsOffset,a.scale(d.settingsWidth),max(d.settingsVisible,d.settingsTotal))
 if d.settingsBar!=nil{d.settingsBar.update(d.settingsTotal,d.settingsVisible,d.settingsOffset,true)}
 user32.NewProc("RedrawWindow").Call(d.settingsViewport,0,0,0x0085)
}

func (a *app) finishPrintSettingsViewport(d *printPreviewDialog,height int) bool {
 d.settingsTotal=a.scale(height)
 place(d.settingsContent,0,0,a.scale(d.settingsWidth),max(d.settingsVisible,d.settingsTotal))
 if !a.capturePrintScaleLayout(d,height){return false}
 a.relayoutPrintScaleControls(d,d.scaleSettings.mode==printScaleCustom)
 a.scrollPrintSettings(d,0)
 return true
}

// Do not fight manual scrolling while a control retains focus. Reveal
// only when keyboard/mouse focus actually changes within this dialog.
func (a *app) revealPrintSettingsFocus(d *printPreviewDialog) {
 if d.settingsContent==0{return}
 focus,_,_:=user32.NewProc("GetFocus").Call()
 if focus==d.lastSettingsFocus{return}
 d.lastSettingsFocus=focus
 inside,_,_:=user32.NewProc("IsChild").Call(d.settingsContent,focus)
 if focus==0||inside==0{return}
 var b rect
 if ok,_,_:=user32.NewProc("GetWindowRect").Call(focus,uintptr(unsafe.Pointer(&b)));ok==0{return}
 user32.NewProc("MapWindowPoints").Call(0,d.settingsContent,uintptr(unsafe.Pointer(&b)),2)
 // A combo's GetWindowRect is its closed control, not the popup list.
 a.scrollPrintSettings(d,revealPrintSettingsControl(d.settingsTotal,d.settingsVisible,d.settingsOffset,int(b.top)-a.scale(4),int(b.bottom)+a.scale(4)))
}

func (a *app) releasePrintSettingsViewport(d *printPreviewDialog) {
 if d.settingsBar!=nil {
  delete(a.scrollbars,d.settingsBar.handle)
  d.settingsBar.apply=nil
  d.settingsBar=nil
 }
}
