package main

import(
 "syscall"
 "unsafe"
)

// Dedicated temporary controls: no insertion into workspace button,
// language or tooltip registries. Native radio/check and combo inputs
// keep their existing Win32 behavior.
func (a *app) printDialogActionSymbol(d *printPreviewDialog,handle uintptr)(string,bool,bool){
 if handle==0{return "",false,false}
 switch handle{
 case d.prev:return "i-page_previous",true,true
 case d.next:return "i-page_next",true,true
 case d.zoomControls.minus:return "i-zoom_out",true,true
 case d.zoomControls.plus:return "i-zoom_in",true,true
 case d.zoomControls.fit:return "i-fit_page",false,true
 case d.print:
  if d.pdf.active||d.printerIndex>=0&&d.printerIndex<len(d.printers)&&isMicrosoftPDFPrinter(d.printers[d.printerIndex].name){return "i-save",false,true}
  return "i-print",false,true
 case d.retry,d.properties,d.copyControls.apply,d.copyControls.revert,d.scaleControls.up,d.scaleControls.down,d.copyControls.up,d.copyControls.down,d.nupControls.gapUp[0],d.nupControls.gapUp[1],d.nupControls.gapDown[0],d.nupControls.gapDown[1],d.nupControls.gapReset:return "",false,true
 }
 return "",false,false
}
func (a *app) drawPrintDialogAction(d *printPreviewDialog,item *buttonDraw)bool{
 if item.controlType!=4{return false}
 symbol,iconOnly,ok:=a.printDialogActionSymbol(d,item.handle)
 if !ok{return false}
 b:=item.bounds
 disabled,focused:=item.state&4!=0,item.state&16!=0
 hot:=!disabled&&(d.buttonHover==item.handle||item.state&1!=0)
 primary:=item.handle==d.print
 s:=printDialogActionStyle(uiColors,primary,disabled,hot,focused)
 fillColor(item.dc,b,panelColor)
 rounded(item.dc,b,a.scale(5),s.fill,s.edge)
 label:=getText(item.handle)
 font:=a.labelFont
 if item.handle==d.copyControls.apply||item.handle==d.copyControls.revert{font=a.normalFont}
 if symbol!=""{
  size:=min(a.scale(18),min(int(b.right-b.left),int(b.bottom-b.top))-a.scale(8))
  if size>0{
   labelW:=a.captionWidth(label,font)
   gap:=a.scale(5)
   withLabel:=!iconOnly&&size+gap+labelW+a.scale(8)<=int(b.right-b.left)
   if withLabel{
    x:=int(b.left+b.right)/2-(size+gap+labelW)/2
    drawUIIcon(item.dc,symbol,x,int(b.top+b.bottom)/2-size/2,size,s.ink,s.fill)
    text:=b;text.left=int32(x+size+gap);text.right=int32(x+size+gap+labelW)
    drawText(item.dc,label,text,font,s.ink,1)
   }else if primary{
    // Never hide the main action caption at a narrow width.
    drawText(item.dc,label,b,font,s.ink,1|0x8000)
   }else{
    drawUIIcon(item.dc,symbol,int(b.left+b.right)/2-size/2,int(b.top+b.bottom)/2-size/2,size,s.ink,s.fill)
   }
  }
 }else{drawText(item.dc,label,b,font,s.ink,1|0x8000)}
 if focused&&!disabled{a.drawFocus(item.dc,b)}
 return true
}
var printDialogHoverSubclass=syscall.NewCallback(func(hwnd uintptr,msg uint32,wParam,lParam,id,data uintptr)uintptr{
 if d:=activePrintPreview;d!=nil{
  switch msg{
  case 0x0200:
   if d.buttonHover!=hwnd&&trackMouseLeave(hwnd){old:=d.buttonHover;d.buttonHover=hwnd;if old!=0{invalidate(old)};invalidate(hwnd)}
  case 0x02a3,0x0082:
   if d.buttonHover==hwnd{d.buttonHover=0;if msg!=0x0082{invalidate(hwnd)}}
  }
 }
 r,_,_:=defSubclass.Call(hwnd,uintptr(msg),wParam,lParam);return r
})
func (a *app) installPrintDialogPresentation(d *printPreviewDialog){
 actions:=[]uintptr{d.prev,d.next,d.zoomControls.minus,d.zoomControls.plus,d.zoomControls.fit,d.print,d.retry,d.properties,d.copyControls.apply,d.copyControls.revert,d.scaleControls.up,d.scaleControls.down,d.copyControls.up,d.copyControls.down}
 actions=append(actions,d.nupControls.gapUp[:]...)
 actions=append(actions,d.nupControls.gapDown[:]...)
 actions=append(actions,d.nupControls.gapReset)
 for _,hwnd:=range actions{
  if hwnd==0{continue}
  comctl32.NewProc("SetWindowSubclass").Call(hwnd,printDialogHoverSubclass,173,0)
  a.setPrintDialogTooltip(d,hwnd,getText(hwnd))
 }
 a.setPrintDialogTooltip(d,d.zoomControls.fit,a.uiText(uiMessage("win32.PrintDialog.FitSheetChangesPreviewZoomNotPrintScale")))
 for _,hwnd:=range []uintptr{d.paperControls.portrait,d.paperControls.landscape,d.colorControls.color,d.colorControls.mono}{
  a.setPrintDialogTooltip(d,hwnd,getText(hwnd))
 }
 for _,hwnd:=range d.scaleControls.buttons{a.setPrintDialogTooltip(d,hwnd,getText(hwnd))}
 for _,hwnd:=range d.nupControls.buttons{a.setPrintDialogTooltip(d,hwnd,getText(hwnd)+" · "+a.uiText(uiMessage("win32.PrintDialog.NUpChoiceHelp")))}
 for i,key:=range []uiMessage{"win32.PrintDialog.NUpGapXHelp","win32.PrintDialog.NUpGapYHelp"}{
  a.setPrintDialogTooltip(d,d.nupControls.gapEdit[i],a.uiText(key))
  a.setPrintDialogTooltip(d,d.nupControls.gapUp[i],a.uiText(uiMessage("win32.PrintDialog.IncreaseValue")))
  a.setPrintDialogTooltip(d,d.nupControls.gapDown[i],a.uiText(uiMessage("win32.PrintDialog.DecreaseValue")))
 }
 a.setPrintDialogTooltip(d,d.nupControls.gapLink,a.uiText(uiMessage("win32.PrintDialog.NUpGapLink")))
 a.setPrintDialogTooltip(d,d.nupControls.gapReset,a.uiText(uiMessage("win32.PrintDialog.NUpGapReset")))
 a.setPrintDialogTooltip(d,d.scaleControls.percentEdit,a.uiText(uiMessage("win32.PrintHelp.Percent")))
 for _,hwnd:=range d.copyControls.duplex{a.setPrintDialogTooltip(d,hwnd,getText(hwnd))}
 for _,hwnd:=range []uintptr{d.scaleControls.up,d.copyControls.up}{a.setPrintDialogTooltip(d,hwnd,a.uiText(uiMessage("win32.PrintDialog.IncreaseValue")))}
 for _,hwnd:=range []uintptr{d.scaleControls.down,d.copyControls.down}{a.setPrintDialogTooltip(d,hwnd,a.uiText(uiMessage("win32.PrintDialog.DecreaseValue")))}
 // Explanations augment the existing icon captions; no change to commands.
 for _,item:=range []struct{handle uintptr;key uiMessage}{
  {d.printerCombo,"win32.PrintHelp.Printer"},
  {d.properties,"win32.PrintHelp.Properties"},
  {d.scopeButtons[printScopeAll],"win32.PrintHelp.All"},
  {d.scopeButtons[printScopeCurrent],"win32.PrintHelp.Current"},
  {d.scopeButtons[printScopeSelected],"win32.PrintHelp.Selected"},
  {d.scopeButtons[printScopeCustom],"win32.PrintHelp.Custom"},
  {d.rangeEdit,"win32.PrintHelp.Range"},
  {d.parityCombo,"win32.PrintHelp.Parity"},
  {d.paperControls.paper,"win32.PrintHelp.Paper"},
  {d.paperControls.source,"win32.PrintHelp.Source"},
  {d.paperControls.portrait,"win32.PrintHelp.Portrait"},
  {d.paperControls.landscape,"win32.PrintHelp.Landscape"},
  {d.scaleControls.buttons[printScaleFit],"win32.PrintHelp.Fit"},
  {d.scaleControls.buttons[printScaleActual],"win32.PrintHelp.Actual"},
  {d.scaleControls.buttons[printScaleCustom],"win32.PrintHelp.CustomScale"},
  {d.scaleControls.percent,"win32.PrintHelp.Percent"},
  {d.copyControls.edit,"win32.PrintHelp.Copies"},
  {d.copyControls.apply,"win32.PrintHelp.ApplyCopies"},
  {d.copyControls.revert,"win32.PrintHelp.RevertCopies"},
  {d.copyControls.collate,"win32.PrintHelp.Collate"},
  {d.copyControls.duplex[0],"win32.PrintHelp.Simplex"},
  {d.copyControls.duplex[1],"win32.PrintHelp.LongEdge"},
  {d.copyControls.duplex[2],"win32.PrintHelp.ShortEdge"},
  {d.colorControls.color,"win32.PrintHelp.Color"},
  {d.colorControls.mono,"win32.PrintHelp.Mono"},
  {d.colorControls.resolution,"win32.PrintHelp.Resolution"},
  {d.contentControls.forms,"win32.PrintHelp.Forms"},
  {d.contentControls.notes,"win32.PrintHelp.Notes"},
  {d.prev,"win32.PrintHelp.Prev"},
  {d.next,"win32.PrintHelp.Next"},
  {d.zoomControls.minus,"win32.PrintHelp.ZoomOut"},
  {d.zoomControls.plus,"win32.PrintHelp.ZoomIn"},
  {d.retry,"win32.PrintHelp.Retry"},
 }{a.setPrintDialogTooltip(d,item.handle,a.uiText(item.key))}
}
func (a *app) setPrintDialogTooltip(d *printPreviewDialog,handle uintptr,label string){
 if handle==0||label==""{return}
 if d.printTooltip==0{
  d.printTooltip,_,_=createWindow.Call(8,uintptr(unsafe.Pointer(wideString("tooltips_class32"))),0,0x80000003,0,0,0,0,d.hwnd,0,a.instance,0)
  if d.printTooltip==0{return}
  d.printTooltipTexts=make(map[uintptr]*uint16)
  empty:=wideString("")
  syscall.NewLazyDLL("uxtheme.dll").NewProc("SetWindowTheme").Call(d.printTooltip,uintptr(unsafe.Pointer(empty)),uintptr(unsafe.Pointer(empty)))
  sendMessage.Call(d.printTooltip,0x0400+19,uiColors["tooltipBg"].win(),0)
  sendMessage.Call(d.printTooltip,0x0400+20,uiColors["tooltipText"].win(),0)
  sendMessage.Call(d.printTooltip,0x0400+24,0,uintptr(a.scale(350)))
 }
 text:=wideString(label)
 parent,_,_:=user32.NewProc("GetParent").Call(handle)
 info:=nativeTooltip{flags:0x11,owner:parent,id:handle,text:text}
 info.size=uint32(unsafe.Sizeof(info))
 if _,exists:=d.printTooltipTexts[handle];exists{
  sendMessage.Call(d.printTooltip,0x0400+57,0,uintptr(unsafe.Pointer(&info)))
 }else if ok,_,_:=sendMessage.Call(d.printTooltip,0x0400+50,0,uintptr(unsafe.Pointer(&info)));ok==0{return}
 d.printTooltipTexts[handle]=text
}
func (a *app) positionPrintTooltip(d *printPreviewDialog,param uintptr)bool{
 if param==0||d.printTooltip==0{return false}
 n:=(*struct{from,id uintptr;code uint32})(unsafe.Pointer(param))
 if n.from!=d.printTooltip||n.code!=0xfffffdf7{return false}
 info:=nativeTooltip{};info.size=uint32(unsafe.Sizeof(info))
 if ok,_,_:=sendMessage.Call(d.printTooltip,0x0400+59,0,uintptr(unsafe.Pointer(&info)));ok==0||info.flags&1==0{return false}
 var anchor,tip rect
 getRect:=user32.NewProc("GetWindowRect")
 if ok,_,_:=getRect.Call(info.id,uintptr(unsafe.Pointer(&anchor)));ok==0{return false}
 if ok,_,_:=getRect.Call(d.printTooltip,uintptr(unsafe.Pointer(&tip)));ok==0{return false}
 monitor,_,_:=user32.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&anchor)),2)
 mi:=monitorInfo{size:uint32(unsafe.Sizeof(monitorInfo{}))}
 if ok,_,_:=user32.NewProc("GetMonitorInfoW").Call(monitor,uintptr(unsafe.Pointer(&mi)));ok==0{return false}
 box:=func(r rect)tooltipBox{return tooltipBox{int(r.left),int(r.top),int(r.right),int(r.bottom)}}
 x,y,ok:=iconTooltipPosition(box(anchor),box(mi.work),int(tip.right-tip.left),int(tip.bottom-tip.top),a.scale(6),0)
 if !ok{return false}
 r,_,_:=user32.NewProc("SetWindowPos").Call(d.printTooltip,0,uintptr(x),uintptr(y),0,0,0x15)
 return r!=0
}
func (a *app) releasePrintDialogTooltips(d *printPreviewDialog){
 if d.printTooltip!=0{
  tooltip:=d.printTooltip
  d.printTooltip=0
  user32.NewProc("DestroyWindow").Call(tooltip)
 }
 d.printTooltipTexts=nil
}

func printChoiceDisabled(item *buttonDraw)bool{
 if item.state&4!=0{return true}
 enabled,_,_:=user32.NewProc("IsWindowEnabled").Call(item.handle)
 return enabled==0
}

func printDriverStateMessage(state printDriverChoiceState)uiMessage{
 switch state{
 case printDriverFixed:return "win32.PrintDialog.DriverFixed"
 case printDriverUnsupported:return "win32.PrintDialog.DriverUnsupported"
 case printDriverNoField:return "win32.PrintDialog.DriverNoField"
 default:return "win32.PrintDialog.DriverUnknown"
 }
}
