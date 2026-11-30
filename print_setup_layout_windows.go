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
  case wmCommand,wmDrawItem:
   r,_,_:=sendMessage.Call(d.hwnd,uintptr(msg),wParam,lParam);return r
  case wmCtlColorText,wmCtlColorEdit,wmCtlColorList,0x0135:
   r,_,_:=sendMessage.Call(d.hwnd,uintptr(msg),wParam,lParam);return r
  case wmEraseBkgnd:
   var b rect
   getClientRect.Call(hwnd,uintptr(unsafe.Pointer(&b)))
   fillColor(wParam,b,panelColor)
   return 1
  case 0x020a: // WM_MOUSEWHEEL; controls with native wheel behavior keep it.
   delta:=int(int16(wParam>>16))
   d.wheelRemainder+=delta
   ticks:=d.wheelRemainder/120
   d.wheelRemainder%=120
   if ticks!=0 {window.scrollPrintSettings(d,d.settingsOffset-ticks*window.scale(48))}
   return 0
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

func (a *app) finishPrintSettingsViewport(d *printPreviewDialog,height int) {
 d.settingsTotal=a.scale(height)
 place(d.settingsContent,0,0,a.scale(d.settingsWidth),max(d.settingsVisible,d.settingsTotal))
 a.scrollPrintSettings(d,0)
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
