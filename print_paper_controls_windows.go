package main

import (
 "syscall"
 "unsafe"
)

const (
 previewPrintPaper=30
 previewPrintSource=31
 previewPrintPortrait=32
 previewPrintLandscape=33
)

type printPaperControls struct {
 paper,source,portrait,landscape uintptr
 paperOptions,sourceOptions []printerMediaOption
 revision uint64
 populated bool
 hover uintptr
}

// Called with settingsContent as parent, returns next section's y.
func (a *app) buildPrintPaperControls(d *printPreviewDialog,top,width int)(int,bool) {
 p:=&d.paperControls
 a.label(a.uiText(uiMessage("win32.PrintDialog.PaperAndOrientation")),12,top,width,true)
 top+=26
 a.label(a.uiText(uiMessage("win32.PrintDialog.PaperSize")),12,top,width,false)
 p.paper=a.add("COMBOBOX","",previewPrintPaper,12,top+24,width,180,a.printComboStyle(),0,a.normalFont)
 top+=60
 d.pdf.sourceTop=a.scale(top)
 a.label(a.uiText(uiMessage("win32.PrintDialog.PaperSource")),12,top,width,false)
 p.source=a.add("COMBOBOX","",previewPrintSource,12,top+24,width,150,a.printComboStyle(),0,a.normalFont)
 top+=60
 d.pdf.orientationTop=a.scale(top)
 half:=(width-8)/2
 p.portrait=a.add("BUTTON",a.uiText(uiMessage("win32.PrintDialog.Portrait")),previewPrintPortrait,12,top,half,78,wsTabstop|bsOwnerDraw|wsGroup,0,a.normalFont)
 p.landscape=a.add("BUTTON",a.uiText(uiMessage("win32.PrintDialog.Landscape")),previewPrintLandscape,20+half,top,width-half-8,78,wsTabstop|bsOwnerDraw,0,a.normalFont)
 for _,hwnd:=range []uintptr{p.paper,p.source,p.portrait,p.landscape} {
  if hwnd==0{return top,false}
  setEnabled(hwnd,false)
 }
 for _,hwnd:=range []uintptr{p.portrait,p.landscape}{
  comctl32.NewProc("SetWindowSubclass").Call(hwnd,printPaperButtonSubclass,1,0)
 }
 return top+90,true
}

var printPaperButtonSubclass=syscall.NewCallback(func(hwnd uintptr,msg uint32,wParam,lParam,id,data uintptr)uintptr {
 if d:=activePrintPreview;d!=nil {
  p:=&d.paperControls
  if hwnd==p.portrait||hwnd==p.landscape {
   switch msg {
   case 0x0200: // WM_MOUSEMOVE
    if p.hover!=hwnd && trackMouseLeave(hwnd){old:=p.hover;p.hover=hwnd;if old!=0{invalidate(old)};invalidate(hwnd)}
   case 0x02a3: // WM_MOUSELEAVE
    if p.hover==hwnd{p.hover=0;invalidate(hwnd)}
   case 0x0082: // WM_NCDESTROY
    if p.hover==hwnd{p.hover=0}
   }
  }
 }
 r,_,_:=defSubclass.Call(hwnd,uintptr(msg),wParam,lParam);return r
})

func (a *app) fillPrintMediaCombo(hwnd uintptr,options []printerMediaOption,selected int,withSize bool)[]printerMediaOption {
 sendMessage.Call(hwnd,0x014b,0,0)
 for i,o:=range options {
  label:=o.name
  if withSize && o.width10mm>0 && o.height10mm>0 {
   if size,ok:=formatPrintPaperDimensions(float64(o.width10mm)*72/254,float64(o.height10mm)*72/254,a.measurementUnit,a.uiLocale==uiCzech);ok{label+=" · "+size}
  }
  index,_,_:=sendMessage.Call(hwnd,0x0143,0,uintptr(unsafe.Pointer(wideString(label))))
  if int32(index)!=int32(i){sendMessage.Call(hwnd,0x014b,0,0);return nil}
 }
 if selected>=0&&selected<len(options){sendMessage.Call(hwnd,0x014e,uintptr(selected),0)}else{sendMessage.Call(hwnd,0x014e,^uintptr(0),0)}
 return options
}

func (a *app) refreshPrintPaperControls(d *printPreviewDialog) {
 p:=&d.paperControls
 if !d.setup||p.paper==0{return}
 q:=&d.capabilityQueue
 ready:=q.ready&&d.session!=nil
 // Only rebuild the combos when capability identity/readiness changes.
 // Preview rendering must not close a user's open combo popup.
 if p.revision!=q.desired.generation || p.populated!=ready {
  p.revision,p.populated=q.desired.generation,ready
  var papers,sources []printerMediaOption
  pi,si:=-1,-1
  if ready {
   papers,pi=printMediaChoices(d.printerMode,q.capabilities,printerFieldPaper)
   sources,si=printMediaChoices(d.printerMode,q.capabilities,printerFieldSource)
  }
  p.paperOptions=a.fillPrintMediaCombo(p.paper,papers,pi,true)
  p.sourceOptions=a.fillPrintMediaCombo(p.source,sources,si,false)
 }
 enabled:=ready&&!d.opening
 setEnabled(p.paper,enabled&&len(p.paperOptions)>0)
 setEnabled(p.source,enabled&&len(p.sourceOptions)>0)
 _,orientationKnown:=printerModeValue(d.printerMode,printerFieldOrientation)
 setEnabled(p.portrait,enabled&&orientationKnown&&q.capabilities.accepts(printerFieldOrientation,1))
 setEnabled(p.landscape,enabled&&orientationKnown&&q.capabilities.accepts(printerFieldOrientation,2))
 invalidate(p.portrait);invalidate(p.landscape)
}

func (a *app) drawPrintPaperButton(d *printPreviewDialog,item *buttonDraw)bool {
 p:=&d.paperControls
 if item.handle==0 || (item.handle!=p.portrait&&item.handle!=p.landscape){return false}
 value,symbol:=1,"i-print_portrait"
 if item.handle==p.landscape{value,symbol=2,"i-print_landscape"}
 selected:=d.session!=nil&&printerModeMatches(d.printerMode,printerFieldOrientation,value)
 if d.pdf.active{selected=d.pdf.layout.landscape==(value==2)}
 disabled:=printChoiceDisabled(item)
 hovered:=!disabled&&(p.hover==item.handle||item.state&1!=0)
 style:=printChoiceStyle(uiColors,selected,disabled,hovered)
 fill,edge,ink:=style.fill,style.edge,style.ink
 b:=item.bounds
 fillColor(item.dc,b,panelColor)
 rounded(item.dc,b,a.scale(6),fill,edge)
 size:=min(a.scale(34),int(b.right-b.left)-a.scale(10))
 if size>0{drawPrintPictogramState(item.dc,symbol,int(b.left+b.right)/2-size/2,int(b.top)+a.scale(8),size,size,ink,selectionColor,fill,disabled)}
 label:=b;label.top+=int32(a.scale(43));label.bottom-=int32(a.scale(5))
 drawText(item.dc,getText(item.handle),label,a.normalFont,ink,1|0x8000)
 if item.state&16!=0&&!disabled{a.drawFocus(item.dc,b)}
 return true
}

func (a *app) handlePrintPaperCommand(d *printPreviewDialog,id int,code uintptr)bool {
 p:=&d.paperControls
 var field uint32
 var value int
 switch {
 case id==previewPrintPaper&&code==1,id==previewPrintSource&&code==1:
  hwnd,options:=p.paper,p.paperOptions
  field=printerFieldPaper
  if id==previewPrintSource{hwnd,options,field=p.source,p.sourceOptions,printerFieldSource}
  i,_,_:=sendMessage.Call(hwnd,0x0147,0,0)
  if int32(i)<0||i>=uintptr(len(options)){return true}
  value=int(options[i].id)
 case id==previewPrintPortrait&&code==0:field,value=printerFieldOrientation,1
 case id==previewPrintLandscape&&code==0:field,value=printerFieldOrientation,2
 default:return false
 }
 a.applyPrintModeField(d,field,value)
 return true
}

// Generic transactional path for subsequent copy/duplex/color controls.
// The existing DC is retained until driver normalization and geometry
// both succeed. No global printer settings are written.
func (a *app) applyPrintModeField(d *printPreviewDialog,field uint32,value int) {
 if !d.setup||d.opening||d.session==nil||!d.capabilityQueue.ready||d.printerIndex<0||d.printerIndex>=len(d.printers){return}
 if printerModeMatches(d.printerMode,field,value){return}
 if d.nupOriginalMode!=nil{
  a.requestPrintNUpModeChange(d,printNUpModeChange{field:field,value:value})
  return
 }
 candidate,err:=candidatePrinterMode(d.printerMode,d.capabilityQueue.capabilities,field,value)
 if err==nil {
  d.opening=true
  a.refreshPrintPreview(d)
  name:=d.printers[d.printerIndex].name
  var mode []byte
  mode,err=normalizePrinterMode(name,candidate)
  if err==nil&&!printerModeMatches(mode,field,value){err=errPrinterCapability}
  if err==nil{err=a.replacePrintModeSession(d,name,mode)}
  d.opening=false
 }
 if err!=nil{
  // Restore the selection from the last confirmed mode, not the
  // requested combo row.
  d.paperControls.populated=false
  a.refreshPrintPreview(d)
  notice(d.hwnd,a.uiText(uiMessage("win32.PrintDialog.TheDriverRejectedThisSettingPreviousSettingsWereKept")),0x30)
  return
 }
 a.refreshPrintPreview(d)
}

func (a *app) replacePrintModeSession(d *printPreviewDialog,name string,mode []byte)error {
 device,err:=openConfiguredPrintDevice(name,mode)
 if err!=nil{return err}
 replacement,err:=preparePrintSession(device.takeDC(),d.req,d.pages,d.original)
 device.close()
 if err!=nil{return err}
 old:=d.session
 d.session=replacement
 d.printerMode=mode
 if old!=nil{old.close()}
 a.requestPrintCapabilities(d)
 a.applyPrintRange(d)
 return nil
}
