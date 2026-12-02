package main

import (
 "fmt"
 "syscall"
 "unsafe"
)
const (
 previewPrintColor=44
 previewPrintMono=45
 previewPrintResolution=46
)
type printColorControls struct {
 color,mono,resolution,status uintptr
 hover uintptr
 options []printerResolution
 revision uint64
 populated,ready bool
}
func (a *app) buildPrintColorControls(d *printPreviewDialog,top,width int)(int,bool){
 c:=&d.colorControls
 a.label(a.uiText(uiMessage("win32.PrintDialog.ColorAndQuality")),12,top,width,true)
 top+=26
 half:=(width-8)/2
 c.color=a.add("BUTTON",a.uiText(uiMessage("win32.PrintDialog.Color")),previewPrintColor,12,top,half,80,wsTabstop|bsOwnerDraw,0,a.normalFont)
 c.mono=a.add("BUTTON",a.uiText(uiMessage("win32.PrintDialog.Monochrome")),previewPrintMono,20+half,top,width-half-8,80,wsTabstop|bsOwnerDraw,0,a.normalFont)
 top+=90
 a.label(a.uiText(uiMessage("win32.PrintDialog.PrinterResolution")),12,top,width,false)
 c.resolution=a.add("COMBOBOX","",previewPrintResolution,12,top+24,width,180,a.printComboStyle(),0,a.normalFont)
 c.status=a.add("STATIC","",0,12,top+58,width,290,0,0,a.normalFont)
 for _,hwnd:=range []uintptr{c.color,c.mono,c.resolution,c.status}{if hwnd==0{return top,false}}
 for _,hwnd:=range []uintptr{c.color,c.mono}{comctl32.NewProc("SetWindowSubclass").Call(hwnd,printColorButtonSubclass,1,0)}
 c.ready=true
 a.refreshPrintColorControls(d)
 return top+356,true
}
var printColorButtonSubclass=syscall.NewCallback(func(hwnd uintptr,msg uint32,wParam,lParam,id,data uintptr)uintptr{
 if d:=activePrintPreview;d!=nil{
  c:=&d.colorControls
  switch msg{
  case 0x0200:
   if c.hover!=hwnd&&trackMouseLeave(hwnd){old:=c.hover;c.hover=hwnd;if old!=0{invalidate(old)};invalidate(hwnd)}
  case 0x02a3,0x0082:
   if c.hover==hwnd{c.hover=0;invalidate(hwnd)}
  }
 }
 r,_,_:=defSubclass.Call(hwnd,uintptr(msg),wParam,lParam);return r
})
func (a *app) refreshPrintColorControls(d *printPreviewDialog){
 c:=&d.colorControls
 if !c.ready{return}
 q:=&d.capabilityQueue
 ready:=q.ready&&d.session!=nil
 if c.revision!=q.desired.generation||c.populated!=ready{
  c.revision,c.populated=q.desired.generation,ready
  c.options=nil
  sendMessage.Call(c.resolution,0x014b,0,0)
  if ready{
   options,selected:=printResolutionChoices(d.printerMode,q.capabilities)
   c.options=options
   for i,r:=range options{
    label:=fmt.Sprintf("%d × %d DPI",r.x,r.y)
    n,_,_:=sendMessage.Call(c.resolution,0x0143,0,uintptr(unsafe.Pointer(wideString(label))))
    if int32(n)!=int32(i){sendMessage.Call(c.resolution,0x014b,0,0);c.options=nil;break}
   }
   if selected>=0&&selected<len(c.options){sendMessage.Call(c.resolution,0x014e,uintptr(selected),0)}else{sendMessage.Call(c.resolution,0x014e,^uintptr(0),0)}
   // Read-only DC value, never a synthetic selectable driver option.
   if len(c.options)==0{
    m:=d.session.metrics
    if m.dpiX>0&&m.dpiY>0{
     label:=fmt.Sprintf("%d × %d DPI",m.dpiX,m.dpiY)
     sendMessage.Call(c.resolution,0x0143,0,uintptr(unsafe.Pointer(wideString(label))))
     sendMessage.Call(c.resolution,0x014e,0,0)
    }
   }
  }
 }
 enabled:=ready&&!d.opening&&!printCopiesPending(d)
 colorState:=printerFeatureChoice(d.printerMode,q.capabilities,printerFieldColor,2)
 monoState:=printerFeatureChoice(d.printerMode,q.capabilities,printerFieldColor,1)
 dpiState:=printResolutionChoiceState(d.printerMode,q.capabilities,c.options)
 setEnabled(c.color,enabled&&colorState==printDriverAvailable)
 setEnabled(c.mono,enabled&&monoState==printDriverAvailable)
 setEnabled(c.resolution,enabled&&dpiState==printDriverAvailable)
 invalidate(c.color);invalidate(c.mono)
 status:=""
 if d.session!=nil{
  m:=d.session.metrics
  status=fmt.Sprintf(a.uiText(uiMessage("win32.PrintDialog.PrinterValueValueDPI")),m.dpiX,m.dpiY)
  if d.rangeError==nil&&d.index>=0&&d.index<len(d.session.placements){
   status+="\r\n"+fmt.Sprintf(a.uiText(uiMessage("win32.PrintDialog.PageRasterTargetValuePxLongEdgeMax4096Px")),d.session.placements[d.index].rasterPixels)
  }
  status+="\r\n"+a.uiText(uiMessage("win32.PrintDialog.RendererMax300DPIRelativeToThePDFPrintedDPI"))
  if printerModeMatches(d.printerMode,printerFieldColor,1){status+="\r\n"+a.uiText(uiMessage("win32.PrintDialog.GrayscalePreviewIsApproximate"))}
  if ready&&dpiState!=printDriverAvailable{status+="\r\n"+a.uiText(printDriverStateMessage(dpiState))}
  if ready{
   raw:=q.capabilities.diagnostics
   status+="\r\n"+fmt.Sprintf("DC_COLORDEVICE=%d · DC_FIELDS=%08X · DC_ENUMRESOLUTIONS=%d",raw.color,raw.fields,raw.resolutionCount)
  }
  switch{
  case printCopiesPending(d):status+="\r\n"+a.uiText(uiMessage("win32.PrintDialog.ApplyOrRevertTheCopyCount"))
  case d.nupPending.results!=nil:status+="\r\n"+a.uiText(uiMessage("win32.PrintDialog.NUpChecking"))
  case q.err!=nil:status+="\r\n"+a.uiText(uiMessage("win32.PrintDialog.CannotReadCapabilitiesUsePrinterProperties"))
  case q.loading():status+="\r\n"+a.uiText(uiMessage("win32.PrintDialog.LoadingPrinterCapabilities"))
  case ready&&colorState!=printDriverAvailable:
   status+="\r\n"+a.uiText(printDriverStateMessage(colorState))
  case ready&&monoState!=printDriverAvailable:
   status+="\r\n"+a.uiText(printDriverStateMessage(monoState))
  }
 }
 if getText(c.status)!=status{setText(c.status,status)}
}
func (a *app) drawPrintColorButton(d *printPreviewDialog,item *buttonDraw)bool{
 c:=&d.colorControls
 if item.handle==0||(item.handle!=c.color&&item.handle!=c.mono){return false}
 value,symbol:=2,"i-print_color"
 if item.handle==c.mono{value,symbol=1,"i-print_mono"}
 selected:=d.session!=nil&&printerModeMatches(d.printerMode,printerFieldColor,value)
 disabled:=printChoiceDisabled(item)
 hovered:=!disabled&&(c.hover==item.handle||item.state&1!=0)
 style:=printChoiceStyle(uiColors,selected,disabled,hovered)
 fill,edge,ink:=style.fill,style.edge,style.ink
 b:=item.bounds
 fillColor(item.dc,b,panelColor)
 rounded(item.dc,b,a.scale(6),fill,edge)
 size:=min(a.scale(42),int(b.right-b.left)-a.scale(10))
 if size>0{drawPrintPictogramState(item.dc,symbol,int(b.left+b.right)/2-size/2,int(b.top)+a.scale(5),size,size,ink,selectionColor,fill,disabled)}
 label:=b;label.top+=int32(a.scale(48));label.bottom-=int32(a.scale(4))
 drawText(item.dc,getText(item.handle),label,a.normalFont,ink,1|0x8000)
 if item.state&16!=0&&!disabled{a.drawFocus(item.dc,b)}
 return true
}
func (a *app) handlePrintColorCommand(d *printPreviewDialog,id int,code uintptr)bool{
 c:=&d.colorControls
 if !c.ready{return false}
 switch{
 case id==previewPrintColor&&code==0:
  if !printCopiesPending(d)&&printDriverFeatureWritable(d.printerMode,d.capabilityQueue.capabilities,printerFieldColor,2){a.applyPrintModeField(d,printerFieldColor,2)}
 case id==previewPrintMono&&code==0:
  if !printCopiesPending(d)&&printDriverFeatureWritable(d.printerMode,d.capabilityQueue.capabilities,printerFieldColor,1){a.applyPrintModeField(d,printerFieldColor,1)}
 case id==previewPrintResolution&&code==1:
  i,_,_:=sendMessage.Call(c.resolution,0x0147,0,0)
  if int32(i)>=0&&i<uintptr(len(c.options))&&!printCopiesPending(d)&&printResolutionChoiceState(d.printerMode,d.capabilityQueue.capabilities,c.options)==printDriverAvailable{a.applyPrintResolution(d,c.options[i])}
 default:return false
 }
 return true
}
func (a *app) applyPrintResolution(d *printPreviewDialog,res printerResolution){
 if !d.setup||d.opening||d.session==nil||!d.capabilityQueue.ready||d.printerIndex<0||d.printerIndex>=len(d.printers){return}
 if current,ok:=confirmedPrintResolution(d.printerMode);ok&&current==res{return}
 if d.nupOriginalMode!=nil{
  a.requestPrintNUpModeChange(d,printNUpModeChange{field:printerResolutionFields,resolution:res})
  return
 }
 candidate,err:=candidatePrinterResolution(d.printerMode,d.capabilityQueue.capabilities,res)
 if err==nil{
  d.opening=true;a.refreshPrintPreview(d)
  name:=d.printers[d.printerIndex].name
  var mode []byte
  mode,err=normalizePrinterMode(name,candidate)
  if err==nil{if actual,ok:=confirmedPrintResolution(mode);!ok||actual!=res{err=errPrinterCapability}}
  if err==nil{err=a.replacePrintModeSession(d,name,mode)}
  d.opening=false
 }
 if err!=nil{
  d.colorControls.populated=false
  a.refreshPrintPreview(d)
  notice(d.hwnd,a.uiText(uiMessage("win32.PrintDialog.TheDriverRejectedThisResolutionPreviousSettingsWereKept")),0x30)
  return
 }
 a.refreshPrintPreview(d)
}
