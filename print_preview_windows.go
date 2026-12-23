package main

import (
 "context"
 "fmt"
 "bytes"
 "image/png"
 "math"
 "os"
 "path/filepath"
 "strings"
 "reflect"
 "errors"
 "syscall"
 "sync/atomic"
 "unsafe"
)

const (
 previewPrintOK=1
 previewPrintCancel=2
 previewPDFSaved=3
 previewPrintPrev=10
 previewPrintNext=11
 previewPrintRetry=12
 previewPrintPrinter=13
 previewPrintScopeAll=20
 previewPrintScopeCurrent=21
 previewPrintScopeSelected=22
 previewPrintScopeCustom=23
 previewPrintRange=24
 previewPrintParity=25
 previewPrintProperties=26
)

type printPreviewDialog struct {
 planV1Generation uint64
 planV1 bool
 pdfProbe *printPDFProbe
 preparation *printPDFPreparation
 session *printSession
 pdf printPDFTarget
 index int
 hwnd,prev,next,count,details,print,retry,cancel uintptr
 canvas rect
 engine *readerEngine
 result chan printPreviewResult
 running bool
 generation uint64
 previewGeneration atomic.Uint64
 bitmaps []*printBitmap
 failed bool
 setup bool
 req request
 pages []printPage
 original os.FileInfo
 printers []printerChoice
 printerIndex int
 printerCombo,properties uintptr
 printerMode []byte
 capabilityQueue printCapabilityQueue
 capabilityResults chan printCapabilityResult
 nupPending printNUpPending
 nupErr error
 nupControls printNUpControls
 nupOriginalMode []byte
 nupOriginalScale printScaleSettings
 capabilityStatus uintptr
 listResult chan printPrinterListResult
 listLoading,opening bool
 setupStatus string
 scope printScope
 parity printParity
 current int
 selected []int
 rangeText string
 rangeError error
 scopeButtons [4]uintptr
 rangeEdit,parityCombo uintptr
 rangeReady bool
 settingsViewport,settingsContent uintptr
 settingsBar *panelScrollbar
 settingsWidth,settingsTotal,settingsVisible,settingsOffset,wheelRemainder int
 lastSettingsFocus uintptr
 settingsWheelRect printLayoutRect
 wheelRoutingOK bool
 buttonHover uintptr
 printTooltip uintptr
 printTooltipTexts map[uintptr]*uint16
 paperControls printPaperControls
 scaleSettings printScaleSettings
 scaleControls printScaleControls
 clippedPages int
 copyControls printCopyControls
 colorControls printColorControls
 contentControls printContentControls
 printContent printContentOptions
 viewport printPreviewViewport
 zoomControls printPreviewZoomControls
}

type printPrinterListResult struct {
 choices []printerChoice
 defaultErr,listErr error
}

type printPreviewResult struct {
 planV1 bool
 generation uint64
 bitmaps []*printBitmap
}

// A native modal dialog runs on the existing UI thread. Only this call
// owns the temporary UI state; no worker receives the printer DC here.
var activePrintPreview *printPreviewDialog
var printPreviewCallback=syscall.NewCallback(printPreviewProc)

func (a *app) previewCaption(cz,en string) string {
 if a.uiLocale==uiEnglish {return en}
 return cz
}

// Owns every selected session until the final modal result transfers it.
func (a *app) showPrintSetup(req request,pages []printPage,original os.FileInfo,current int,selected []int) *printSession {
 if activePrintPreview!=nil || req.View==nil {return nil}
 opts:=printContentOptions{Forms:true,Notes:false}
 view:=*req.View
 view.PrintContent=&opts
 req.View=&view
 d:=&printPreviewDialog{setup:true,printContent:opts,req:req,pages:pages,original:original,current:current,selected:selected,printerIndex:-1,listResult:make(chan printPrinterListResult,1),capabilityResults:make(chan printCapabilityResult,maxPrintCapabilityWorkers)}
 d.pdf.geometry=a.view.geometry // immutable version snapshot, indexed by source page
 result:=a.runPrintPreview(d)
 if d.pdf.device!=nil {d.pdf.device.close()}
 if result==previewPrintOK && !d.pdf.active && d.session!=nil {return d.session}
 if d.session!=nil {d.session.close()}
 return nil
}

func (a *app) runPrintPreview(d *printPreviewDialog) uintptr {
 d.engine=&readerEngine{background:true}
 d.result=make(chan printPreviewResult,1)
 activePrintPreview=d
 defer func(){d.cancelPrintPDFPreparation();d.previewGeneration.Add(1);d.engine.close();activePrintPreview=nil}()
 template:=struct{
 style,exStyle uint32
 count uint16
 x,y,cx,cy int16
 menu,class,title uint16
 }{style:interfaceDialogStyle,cx:340,cy:310}
 result,_,_:=user32.NewProc("DialogBoxIndirectParamW").Call(a.instance,uintptr(unsafe.Pointer(&template)),a.window,printPreviewCallback,0)
 if result==^uintptr(0) {notice(a.window,a.uiText(uiMessage("win32.PrintDialog.CannotOpenPrintPreview")),0x10)}
 return result
}

func printPreviewProc(hwnd uintptr,message uint32,wParam,lParam uintptr) uintptr {
 a,d:=window,activePrintPreview
 if d==nil {return 0}
 if message==0x020a {if a.routePrintWheel(d,wParam,lParam){return 1};return 0}
 if a.handlePrintPreviewPointer(d,message,wParam,lParam){return 1}
 switch message {
 case 0x0110: // WM_INITDIALOG
  d.hwnd=hwnd
  a.buildPrintPreview(d)
  // buildPrintPreview explicitly focuses Cancel. FALSE preserves that
  // choice instead of asking the dialog manager to assign focus again.
  return 0
 case wmEraseBkgnd:
  var bounds rect
  getClientRect.Call(hwnd,uintptr(unsafe.Pointer(&bounds)))
  fillColor(wParam,bounds,panelColor)
  return 1
 case 0x0136:
  return a.panelBrush
 case wmCtlColorText:
  if brush,ok:=a.printNativeFieldColor(d,message,wParam,lParam);ok{return brush}
  gdiTextColor.Call(wParam,textColor.win())
  gdiBkColor.Call(wParam,panelColor.win())
  return a.panelBrush
 case 0x002c: // WM_MEASUREITEM, native owner-drawn print combos
  if d.pdf.host!=nil&&d.pdf.host.measurePopup(lParam){return 1}
  if a.measurePrintCombo(lParam){return 1}
 case wmDrawItem:
  if d.setup&&lParam!=0 {
   var item buttonDraw
   copyDrawItem.Call(uintptr(unsafe.Pointer(&item)),lParam,unsafe.Sizeof(item))
   if d.drawPrintPDFControl(&item){return 1}
   if a.drawPrintCombo(&item)||a.drawPrintDialogAction(d,&item)||a.drawPrintPaperButton(d,&item)||a.drawPrintScaleButton(d,&item)||a.drawPrintDuplexButton(d,&item)||a.drawPrintColorButton(d,&item)||a.drawPrintNUpButton(d,&item){return 1}
  }
 case 0x004e: // WM_NOTIFY
  if a.positionPrintTooltip(d,lParam){
   user32.NewProc("SetWindowLongPtrW").Call(hwnd,0,1) // DWLP_MSGRESULT
   return 1
  }
 case 0x0135: // WM_CTLCOLORBTN, native check/radio retain their semantics
  gdiTextColor.Call(wParam,textColor.win())
  gdiBkColor.Call(wParam,panelColor.win())
  return a.panelBrush
 case wmCtlColorEdit,wmCtlColorList:
  if brush,ok:=a.printNativeFieldColor(d,message,wParam,lParam);ok{return brush}
  return a.colorControl(message,wParam,lParam)
 case wmPaint:
  var info paintInfo
  dc,_,_:=user32.NewProc("BeginPaint").Call(hwnd,uintptr(unsafe.Pointer(&info)))
  if dc!=0 {a.paintPrintPreview(dc,d);user32.NewProc("EndPaint").Call(hwnd,uintptr(unsafe.Pointer(&info)))}
  return 1
 case 0x0113: // WM_TIMER: consume at most one completed raster on UI thread
  if wParam==1 && d.pdf.saving!=nil {a.pollPrintPDFSave(d);return 1}
  if wParam==1 {a.pollPrintPrinterList(d);a.pollPrintCapabilities(d);a.pollPrintNUpSession(d);a.pollPrintPreview(d);a.revealPrintSettingsFocus(d);return 1}
 case wmCommand:
  if d.pdf.saving!=nil {
   if int(wParam&0xffff)==previewPrintCancel&&wParam>>16==0 {a.stopPrintPDFSave(d)}
   return 1
  }
  if d.opening {return 1}
  if d.setup&&a.handlePrintPDFPanel(d,int(wParam&0xffff),int(wParam>>16&0xffff),lParam){return 1}
  if d.pdf.active{
   id,code:=int(wParam&0xffff),wParam>>16&0xffff
   if a.handlePrintPDFPaper(d,id,code){return 1}
   switch id{
   case previewPrintProperties:
    if code==0&&len(d.printers)==0{a.loadPrintPrinterList(d)}
    return 1
   case previewPrintOK:
    if code==0&&lParam==d.print&&a.printPDFCanSave(d){
     a.printPDFSaveError(d,a.beginPrintPDFSave(d,nil,nil))
    }
    return 1
   case previewPrintPaper,previewPrintPortrait,previewPrintLandscape,previewPrintSource,
    previewPrintCopies,previewPrintApplyCopies,previewPrintRevertCopies,previewPrintCopiesUp,previewPrintCopiesDown,
    previewPrintCollate,previewPrintSimplex,previewPrintLongEdge,previewPrintShortEdge,previewPrintColor,previewPrintMono,previewPrintResolution:
    return 1
   }
  }
  if d.setup&&a.handlePrintGapCommand(d,int(wParam&0xffff),wParam>>16&0xffff){return 1}
  if d.setup&&a.handlePrintNUpCommand(d,int(wParam&0xffff),wParam>>16&0xffff){return 1}
  if d.setup&&d.nupDriverLocked()&&d.printNUpLockedCommand(int(wParam&0xffff)){return 1}
  if d.setup && (a.handlePrintPaperCommand(d,int(wParam&0xffff),wParam>>16&0xffff)||a.handlePrintScaleCommand(d,int(wParam&0xffff),wParam>>16&0xffff)||a.handlePrintCopyCommand(d,int(wParam&0xffff),wParam>>16&0xffff)||a.handlePrintColorCommand(d,int(wParam&0xffff),wParam>>16&0xffff)||a.handlePrintContentCommand(d,int(wParam&0xffff),wParam>>16&0xffff)){return 1}
  if d.setup && d.rangeReady {
   id,code:=int(wParam&0xffff),wParam>>16&0xffff
   switch {
   case id>=previewPrintScopeAll && id<=previewPrintScopeCustom && code==0:
    d.scope=printScope(id-previewPrintScopeAll);a.applyPrintRange(d);return 1
   case id==previewPrintRange && code==0x0300: // EN_CHANGE
    d.rangeText=getText(d.rangeEdit);d.scope=printScopeCustom;a.applyPrintRange(d);return 1
   case id==previewPrintParity && code==1:
    index,_,_:=sendMessage.Call(d.parityCombo,0x0147,0,0)
    if int32(index)>=0 && index<=2 {d.parity=printParity(index);a.applyPrintRange(d)}
    return 1
   }
  }
  if d.setup && int(wParam&0xffff)==previewPrintPrinter && wParam>>16&0xffff==1 {
   index,_,_:=sendMessage.Call(d.printerCombo,0x0147,0,0) // CB_GETCURSEL
   a.choosePrintTarget(d,int(int32(index)))
   return 1
  }
  if wParam>>16&0xffff!=0 {return 0}
  if a.handlePrintPreviewZoomCommand(d,int(wParam&0xffff)){return 1}
  switch int(wParam&0xffff) {
  case previewPrintOK:
   if d.session==nil || d.rangeError!=nil || !printPreviewRenderable(d.session.metrics,d.previewCanvasRect(),float64(a.scale(12))) || printCopiesPending(d) || !d.previewCanSubmit() {return 1}
   if !unchanged(d.session.req.Input,d.session.original) {
    d.bitmaps=nil;d.failed=true;a.refreshPrintPreview(d)
    notice(hwnd,a.uiText(uiMessage("win32.PrintDialog.TheSourcePDFChangedPreparePrintingAgain")),0x30)
    return 1
   }
   if d.setup && d.printerIndex>=0 && d.printerIndex<len(d.printers) && isMicrosoftPDFPrinter(d.printers[d.printerIndex].name) {
    d.opening=true;a.refreshPrintPreview(d)
    accepted:=a.confirmPrintPDFOutput(hwnd,d.session)
    d.opening=false;a.refreshPrintPreview(d)
    if !accepted {return 1}
   }
   if !d.previewCanSubmit()||!validPrintSubmissionPlan(d.session.metrics,d.session.sidePlan,d.session.placements,len(d.session.pages),d.session.nupDeviceName,d.session.nupDeviceMode,d.session.nupProof){return 1}
   user32.NewProc("EndDialog").Call(hwnd,previewPrintOK)
  case previewPrintCancel:
   d.cancelPrintPDFPreparation()
  user32.NewProc("EndDialog").Call(hwnd,previewPrintCancel)
  case previewPrintProperties:
   a.editPrintPrinterProperties(d)
  case previewPrintRetry:
   if d.pdf.active{
    if d.rangeError==nil&&d.failed&&!d.running{a.updatePrintPreview(d)}
   }else if d.setup && d.session==nil && !d.listLoading {
    if d.printerIndex>=0 {a.selectPrintPrinter(d,d.printerIndex)} else {a.loadPrintPrinterList(d)}
   } else if d.session!=nil && d.rangeError==nil && d.failed && !d.running {a.updatePrintPreview(d)}
  case previewPrintPrev:
   if d.rangeError==nil && d.index>0 {d.index--;a.updatePrintPreview(d)}
  case previewPrintNext:
   if d.rangeError==nil && d.index+1<d.previewSideCount() {d.index++;a.updatePrintPreview(d)}
  default:return 0
  }
  return 1
 case 0x0002: // WM_DESTROY
  if s:=d.pdf.saving;s!=nil&&s.write!=nil {_=s.write.cancel()}
  user32.NewProc("KillTimer").Call(hwnd,1)
  a.stopPrintPreviewDrag(d)
  a.releasePrintDialogTooltips(d)
  a.releasePrintSettingsViewport(d)
  return 0
 case wmClose:
  if d.pdf.saving!=nil {a.stopPrintPDFSave(d);return 1}
  if d.opening {return 1}
  d.cancelPrintPDFPreparation()
  user32.NewProc("EndDialog").Call(hwnd,previewPrintCancel)
  return 1
 }
 return 0
}

func (a *app) buildPrintPreview(d *printPreviewDialog) {
 setText(d.hwnd,a.uiText(uiPrint))
 a.applyWindowTheme(d.hwnd)
 // Fit the dialog to the work area, including at high DPI.
 var work rect
 user32.NewProc("SystemParametersInfoW").Call(0x0030,0,uintptr(unsafe.Pointer(&work)),0)
 width,height:=960,690
 if work.right>work.left && work.bottom>work.top {
  width=min(width,int(work.right-work.left)*100/max(1,a.scale(100))-32)
  height=min(height,int(work.bottom-work.top)*100/max(1,a.scale(100))-52)
 }
 if _,ok:=planPrintSetupLayout(width,height);!ok {notice(d.hwnd,a.uiText(uiMessage("win32.PrintDialog.ThePrintDialogDoesNotFitThisWorkArea")),0x30);user32.NewProc("EndDialog").Call(d.hwnd,previewPrintCancel);return}
 frame:=rect{right:int32(a.scale(width)),bottom:int32(a.scale(height))}
 user32.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&frame)),interfaceDialogStyle,0,0)
 fw,fh:=int(frame.right-frame.left),int(frame.bottom-frame.top)
 var owner rect
 user32.NewProc("GetWindowRect").Call(a.window,uintptr(unsafe.Pointer(&owner)))
 x,y:=(int(owner.left+owner.right)-fw)/2,(int(owner.top+owner.bottom)-fh)/2
 if work.right>work.left && work.bottom>work.top {x=max(int(work.left),min(x,int(work.right)-fw));y=max(int(work.top),min(y,int(work.bottom)-fh))}
 place(d.hwnd,x,y,fw,fh)
 if !a.buildPrintPreviewControls(d,width,height){
  notice(d.hwnd,a.uiText("win32.PrintDialog.CannotInitializePrintDialogControls"),0x30)
  user32.NewProc("EndDialog").Call(d.hwnd,previewPrintCancel)
  return
 }
 // Default to cancellation, not printing, on accidental Enter.
 sendMessage.Call(d.hwnd,0x0401,previewPrintCancel,0)
 setFocus.Call(d.cancel)
 timer,_,_:=user32.NewProc("SetTimer").Call(d.hwnd,1,50,0)
 if timer==0 {notice(d.hwnd,a.uiText(uiMessage("win32.PrintDialog.CannotInitializePreview")),0x10);user32.NewProc("EndDialog").Call(d.hwnd,previewPrintCancel);return}
 a.loadPrintPrinterList(d)
}

// Construct controls without enumerating devices or starting a print job.
func (a *app) buildPrintPreviewControls(d *printPreviewDialog,width,height int)bool{
 old:=a.controlParent
 a.controlParent=d.hwnd
 defer func(){a.controlParent=old}()
 button:=func(caption string,id,x,y,w int) uintptr {
  return a.add("BUTTON",caption,id,x,y,w,30,wsTabstop|bsOwnerDraw,0,a.labelFont)
 }
 layout,_:=planPrintSetupLayout(width,height)
 sr:=layout.settings
 d.settingsWheelRect=printLayoutRect{a.scale(sr.x),a.scale(sr.y),a.scale(sr.x+sr.w)-a.scale(sr.x),a.scale(sr.y+sr.h)-a.scale(sr.y)}
 {
  if !a.buildPrintSettingsViewport(d,layout.settings) {return false}
  a.controlParent=d.settingsContent
  scopeWidth:=d.settingsWidth-24
  top:=148
  a.label(a.uiText("win32.PrintPDF.Heading"),12,8,scopeWidth,true)
  // Use native combo: the custom workspace choice registry belongs to
  // permanent controls, not this short-lived modal.
  d.printerCombo=a.add("COMBOBOX","",previewPrintPrinter,12,32,scopeWidth,180,a.printComboStyle(),0,a.normalFont)
  d.properties=button(a.uiText(uiMessage("win32.PrintDialog.PrinterProperties")),previewPrintProperties,12,66,scopeWidth)
  d.capabilityStatus=a.add("STATIC","",0,12,102,scopeWidth,42,0,0,a.normalFont)
  d.pdf.rangeTop=a.scale(top)
  d.pdf.layout=printPDFLayout{perSide:1}
  d.pdf.other=printTargetOptions{content:printContentOptions{Forms:true},percent:"100",lastPercent:100,linked:true,gapText:[2]string{"0","0"}}
  if !a.buildPrintPDFPanel(d)||!a.resetPrintTargetList(d){return false}
  a.label(a.uiText(uiMessage("win32.PrintDialog.PrintRange")),12,top,scopeWidth,true)
  labels:=[]string{a.uiText(uiMessage("ui.vsechny.stranky.4a2d761248")),a.uiText(uiMessage("win32.PrintDialog.CurrentPage")),a.uiText(uiMessage("win32.PrintDialog.SelectedThumbnails")),a.uiText(uiMessage("ui.vlastni.rozsah.7bdb7c161c"))}
  for i,label:=range labels {
   style:=uintptr(wsTabstop|0x0009) // BS_AUTORADIOBUTTON
   if i==0 {style|=0x00020000} // WS_GROUP
   d.scopeButtons[i]=a.add("BUTTON",label,previewPrintScopeAll+i,12,top+24+i*24,scopeWidth,24,style,0,a.normalFont)
  }
  d.rangeEdit=a.add("EDIT","",previewPrintRange,12,top+122,scopeWidth,28,wsTabstop|0x0080|0x00020000,0x00000200,a.normalFont)
  if a.uiTheme.Mode!="dark"{sendMessage.Call(d.rangeEdit,0x1501,0,uintptr(unsafe.Pointer(wideString(printRangeCue))))} // native light cue
  a.label(a.uiText(uiMessage("win32.PrintDialog.PrintFromRange")),12,top+158,scopeWidth,false)
  d.parityCombo=a.add("COMBOBOX","",previewPrintParity,12,top+181,scopeWidth,125,a.printComboStyle(),0,a.normalFont)
  for _,label:=range []string{a.uiText(uiMessage("ui.vsechny.stranky.4a2d761248")),a.uiText(uiMessage("ui.pouze.liche.524838769e")),a.uiText(uiMessage("ui.pouze.sude.41e1c2ee6c"))} {
   sendMessage.Call(d.parityCombo,0x0143,0,uintptr(unsafe.Pointer(wideString(label))))
  }
  sendMessage.Call(d.parityCombo,0x014e,0,0)
  for _,handle:=range d.scopeButtons {if handle==0 {return false}}
  if d.rangeEdit==0 || d.parityCombo==0 {return false}
  setEnabled(d.scopeButtons[printScopeSelected],len(d.selected)>0)
  setEnabled(d.scopeButtons[printScopeCurrent],d.current>=0 && d.current<len(d.pages))
  sendMessage.Call(d.scopeButtons[printScopeAll],0x00f1,1,0)
  d.rangeReady=true
  nextTop,ok:=a.buildPrintPaperControls(d,top+218,scopeWidth)
  if !ok{return false}
  nextTop,ok=a.buildPrintScaleControls(d,nextTop,scopeWidth)
  if !ok{return false}
  nextTop,ok=a.buildPrintNUpControls(d,nextTop,scopeWidth)
  if !ok{return false}
  d.pdf.driverTop=a.scale(nextTop)
  nextTop,ok=a.buildPrintCopyControls(d,nextTop,scopeWidth)
  if !ok{return false}
  nextTop,ok=a.buildPrintColorControls(d,nextTop,scopeWidth)
  if !ok{return false}
  d.pdf.contentTop=a.scale(nextTop)
  nextTop,ok=a.buildPrintContentControls(d,nextTop,scopeWidth)
  if !ok{return false}
  a.controlParent=d.hwnd
  if !a.finishPrintSettingsViewport(d,nextTop){return false}
 }
 addRect:=func(kind,text string,id int,r printLayoutRect,style,font uintptr)uintptr {
  return a.add(kind,text,id,r.x,r.y,r.w,r.h,style,0,font)
 }
 d.details=addRect("STATIC","",0,layout.details,0,a.normalFont)
 b:=layout.preview
 d.canvas=rect{int32(a.scale(b.x)),int32(a.scale(b.y)),int32(a.scale(b.x+b.w)),int32(a.scale(b.y+b.h))}
 d.prev=addRect("BUTTON",a.uiText(uiMessage("win32.PrintDialog.PreviousPreviewPage")),previewPrintPrev,layout.previous,wsTabstop|bsOwnerDraw,a.labelFont)
 d.next=addRect("BUTTON",a.uiText(uiMessage("win32.PrintDialog.NextPreviewPage")),previewPrintNext,layout.next,wsTabstop|bsOwnerDraw,a.labelFont)
 d.count=addRect("STATIC","",0,layout.count,0,a.normalFont)
 d.retry=addRect("BUTTON",a.uiText(uiMessage("win32.PrintDialog.Retry")),previewPrintRetry,layout.retry,wsTabstop|bsOwnerDraw,a.labelFont)
 d.zoomControls.minus=addRect("BUTTON",a.uiText(uiMessage("win32.PrintDialog.ZoomPreviewOut")),previewPrintZoomOut,layout.zoomOut,wsTabstop|bsOwnerDraw,a.labelFont)
 d.zoomControls.plus=addRect("BUTTON",a.uiText(uiMessage("win32.PrintDialog.ZoomPreviewIn")),previewPrintZoomIn,layout.zoomIn,wsTabstop|bsOwnerDraw,a.labelFont)
 d.zoomControls.fit=addRect("BUTTON",a.uiText(uiMessage("win32.PrintDialog.FitSheet")),previewPrintZoomFit,layout.zoomFit,wsTabstop|bsOwnerDraw,a.labelFont)
 d.zoomControls.label=addRect("STATIC","100 %",0,layout.zoomLabel,1,a.normalFont)
 d.print=addRect("BUTTON",a.uiText(uiPrint),previewPrintOK,layout.print,wsTabstop|bsOwnerDraw,a.labelFont)
 d.cancel=addRect("BUTTON",a.uiText(uiCancel),previewPrintCancel,layout.cancel,wsTabstop,a.labelFont)
 if d.zoomControls.minus==0||d.zoomControls.plus==0||d.zoomControls.fit==0||d.zoomControls.label==0||d.print==0 || d.cancel==0 || d.prev==0 || d.next==0 || d.retry==0 || d.details==0 || d.count==0 || (d.setup && (d.printerCombo==0 || d.properties==0 || d.capabilityStatus==0)) {return false}
 if !a.installPrintWheelRouting(d){return false}
 a.installPrintDialogPresentation(d)
 if !a.installPrintDarkControls(d){return false}
 a.setPrintDialogTooltip(d,d.printerCombo,a.uiText("win32.PrintPDF.TargetHelp"))
 return true
}

func (a *app) loadPrintPrinterList(d *printPreviewDialog) {
 if !d.setup || d.listLoading || d.opening || d.pdf.device!=nil {return}
 d.listLoading=true
 a.resetPrintCapabilities(d)
 if !d.pdf.active{d.failed=false}
 d.setupStatus=a.uiText(uiMessage("win32.PrintDialog.LoadingPrinters"))
 a.refreshPrintPreview(d)
 out:=d.listResult
 go func(){
  choices,defaultErr,listErr:=windowsPrinterChoices()
  out<-printPrinterListResult{choices,defaultErr,listErr}
 }()
}

func (a *app) pollPrintPrinterList(d *printPreviewDialog) {
 if !d.setup || !d.listLoading {return}
 select {
 case result:=<-d.listResult:
  d.listLoading=false
  d.printers=result.choices
  d.printerIndex=-1
  if result.listErr!=nil {d.printers=nil}
  // The internal PDF row is present even during enumeration. A late
  // result must never replace a target already selected by the user.
  for i,choice:=range d.printers {
   label:=choice.name
   if choice.isDefault {label+=" ("+a.uiText(uiMessage("win32.PrintDialog.Default"))+")"}
   index,_,_:=sendMessage.Call(d.printerCombo,0x0143,0,uintptr(unsafe.Pointer(wideString(label))))
   if int32(index)!=int32(i+1) {
    d.printers=nil
    if !a.resetPrintTargetList(d){setEnabled(d.printerCombo,false)}
    break
   }
  }
  if d.pdf.active {
   sendMessage.Call(d.printerCombo,0x014e,0,0)
   a.setPrintPDFPresentation(d)
  }else if len(d.printers)==0 {
   sendMessage.Call(d.printerCombo,0x014e,0,0)
   a.choosePrintTarget(d,0)
   return
  }else if index:=selectedPrinterIndex(d.printers,"");index>=0 {
   sendMessage.Call(d.printerCombo,0x014e,uintptr(index+1),0)
   a.selectPrintPrinter(d,index)
   return
  }else if result.defaultErr!=nil && !errors.Is(result.defaultErr,errNoDefaultPrinter) {
   d.setupStatus=a.uiText(uiMessage("win32.PrintDialog.CannotIdentifyTheDefaultPrinterSelectAPrinter"))
  }else {d.setupStatus=a.uiText(uiMessage("win32.PrintDialog.SelectAPrinter"))}
  a.refreshPrintPreview(d)
 default:
 }
}

func (a *app) selectPrintPrinter(d *printPreviewDialog,index int) {
 if !d.setup || d.pdf.active || d.opening || d.listLoading || index<0 || index>=len(d.printers) {return}
 if d.printerIndex==index&&d.session!=nil{return}
 if d.printerIndex!=index {
  if d.nupOriginalMode!=nil{d.scaleSettings=d.nupOriginalScale}
  d.nupOriginalMode=nil;d.nupPending=printNUpPending{};d.nupErr=nil
  a.restoreConfirmedPrintGapText(d)
  d.printerMode=nil;d.viewport.reset();a.stopPrintPreviewDrag(d)
 }
 d.printerIndex=index
 a.resetPrintCapabilities(d)
 d.cancelPrintPDFPreparation()
 d.generation++
 d.previewGeneration.Store(d.generation)
 d.bitmaps=nil
 d.clippedPages=0
 d.failed=false
 d.index=0
 if d.session!=nil {d.session.close();d.session=nil}
 d.opening=true
 d.setupStatus=a.uiText(uiMessage("win32.PrintDialog.OpeningPrinter"))
 a.refreshPrintPreview(d)
 // Driver DC creation can block for remote queues. Keep the dialog's
 // ownership on this thread; async driver initialization is a later task.
 name:=d.printers[index].name
 var err error
 if len(d.printerMode)==0 {
  d.printerMode,_,err=printerDocumentMode(d.hwnd,name,nil,false)
 }
 var device *printerDevice
 if err==nil {device,err=openConfiguredPrintDevice(name,d.printerMode)}
 if err==nil {
  d.session,err=preparePrintSession(device.takeDC(),d.req,d.pages,d.original)
  device.close()
 }
 d.opening=false
 if err!=nil {
  d.failed=true
  d.setupStatus=a.uiText(uiMessage("win32.PrintDialog.CannotOpenPrinterOrReadItsSettings"))
  a.refreshPrintPreview(d)
  return
 }
 a.requestPrintCapabilities(d)
 a.applyPrintRange(d)
}

// The current session and raster remain valid until a replacement DC
// and geometry have both been prepared successfully. A canceled driver
// dialog or failed replacement leaves them untouched.
func (a *app) editPrintPrinterProperties(d *printPreviewDialog) {
 if !d.setup || d.opening || d.listLoading || d.printerIndex<0 || d.printerIndex>=len(d.printers) {return}
 if d.nupOriginalMode!=nil{a.editPrintNUpPrinterProperties(d);return}
 if d.nupPending.results!=nil{return}
 d.opening=true
 a.refreshPrintPreview(d)
 defer func(){d.opening=false;a.refreshPrintPreview(d)}()
 name:=d.printers[d.printerIndex].name
 previous:=d.printerMode
 if !validPrinterMode(previous){previous=nil}
 mode,accepted,err:=printerDocumentMode(d.hwnd,name,previous,true)
 if err==nil && !accepted {return}
 if err==nil {err=a.replacePrintModeSession(d,name,mode)}
 if err!=nil {
  notice(d.hwnd,a.uiText(uiMessage("win32.PrintDialog.CannotApplyPrinterSettingsPreviousStateWasKept")),0x30)
  return
 }
}

// Range changes reuse the selected printer DC and its metrics. Only the
// immutable page sequence and placements are replaced, on the UI thread.
func (a *app) applyPrintRange(d *printPreviewDialog) {
 if !d.setup || !d.rangeReady {return}
 d.nupPending=printNUpPending{} // old driver result cannot apply to the new range/content
 for i,handle:=range d.scopeButtons {
  checked:=uintptr(0);if printScope(i)==d.scope {checked=1}
  sendMessage.Call(handle,0x00f1,checked,0)
 }
 d.cancelPrintPDFPreparation()
 d.generation++
 d.previewGeneration.Store(d.generation)
 d.bitmaps=nil
 d.clippedPages=0
 if d.session!=nil||d.pdf.active {d.failed=false}
 if d.pdf.active {d.pdf.preview=printPDFPreview{}}
 d.index=0
 if d.scaleSettings.mode==printScaleCustom&&d.scaleSettings.percent==0{d.rangeError=errPrintScaleValue;a.refreshPrintPreview(d);return}
 positions,err:=printRangePositions(len(d.pages),d.current,d.selected,d.scope,d.rangeText,d.parity)
 d.rangeError=err
 if d.pdf.active{a.applyPrintPDFRange(d,positions);return}
 if err!=nil || d.session==nil {a.refreshPrintPreview(d);return}
 pages:=make([]printPage,0,len(positions))
 dimensions:=make([][2]float64,0,len(positions))
 for _,i:=range positions {
  page:=d.pages[i];pages=append(pages,page)
  dimensions=append(dimensions,[2]float64{page.size.width,page.size.height})
 }
 perSide:=d.session.sidePlan.columns*d.session.sidePlan.rows
 plan,placements,ok:=planVerifiedPrintNUpWithGaps(d.session.metrics,dimensions,d.scaleSettings,perSide,d.session.nupProof,effectivePrintNUpGaps(perSide,d.nupControls.gaps))
 if !ok {d.rangeError=errPrintScaleGeometry;a.refreshPrintPreview(d);return}
 d.session.pages,d.session.placements,d.session.sidePlan=pages,placements,plan
 d.clippedPages=printClippedPageCount(d.session.metrics,placements)
 a.updatePrintPreview(d)
}

func (a *app) updatePrintPreview(d *printPreviewDialog) {
 d.nupPending=printNUpPending{}
 d.cancelPrintPDFPreparation()
 d.generation++
 d.previewGeneration.Store(d.generation)
 d.bitmaps=nil
 d.failed=false
 a.refreshPrintPreview(d)
 a.schedulePrintPreview(d)
}

func (d *printPreviewDialog) currentSide()(printNUpSide,bool){
 if d.session==nil||d.index<0||d.index>=len(d.session.sidePlan.sides){return printNUpSide{},false}
 side:=d.session.sidePlan.sides[d.index]
 return side,len(side.cells)>0&&len(side.cells)<=16
}
func (d *printPreviewDialog) previewReady()bool{
 side,ok:=d.previewSide()
 return ok&&printPreviewBatchReady(side.cells,d.bitmaps)
}
// A complete current preview is mandatory. N-up additionally requires
// the accepted mode, selected queue and binding to the prepared DC.
func (d *printPreviewDialog) previewCanSubmit()bool{
 if d.pdf.active{return false}
 if d.rangeError!=nil||printCopiesPending(d)||d.nupControls.gapInvalid||d.nupPending.results!=nil||d.session==nil||!printPreviewCanSubmit(d.previewReady(),d.failed,d.running){return false}
 s:=d.session
 if !requiresPrintNUpProof(s.sidePlan,s.nupDeviceName,s.nupDeviceMode,s.nupProof){return true}
 if d.printerIndex<0||d.printerIndex>=len(d.printers)||d.capabilityQueue.loading(){return false}
 if d.nupCount()>1&&(d.nupOriginalMode==nil||d.scaleSettings.mode!=printScaleFit||s.sidePlan.gaps!=d.nupControls.gaps){return false}
 return s.nupProof.matchesDevice(d.printers[d.printerIndex].name,d.printerMode)&&s.nupProof.matchesDevice(s.nupDeviceName,s.nupDeviceMode)
}

func (a *app) refreshPrintPreview(d *printPreviewDialog) {
 s:=d.session
 a.refreshPrintPreviewZoom(d)
 if d.setup {
  if d.pdf.active{a.refreshPrintPDFControls(d)}else{a.refreshPrintCapabilities(d)}
  a.refreshPrintScaleControls(d)
  a.refreshPrintContentControls(d)
  setEnabled(d.printerCombo,!d.opening)
  pdf:=d.printerIndex>=0 && d.printerIndex<len(d.printers) && isMicrosoftPDFPrinter(d.printers[d.printerIndex].name)
  caption:=a.uiText(uiPrint)
  if d.pdf.active||pdf {caption=a.uiText(uiMessage("win32.PrintDialog.SavePDF"))}
  if getText(d.print)!=caption{setText(d.print,caption);invalidate(d.print);a.setPrintDialogTooltip(d,d.print,caption)}
  if !d.pdf.active{setEnabled(d.properties,!d.opening && !d.listLoading && d.printerIndex>=0 && d.printerIndex<len(d.printers))}
  setEnabled(d.cancel,!d.opening)
  a.refreshPrintNUpControls(d)
 }
 if d.rangeError!=nil {
  message:=a.uiText(uiMessage("win32.PrintDialog.InvalidPageRange"))
  if errors.Is(d.rangeError,errEmptyPrintRange) {message=a.uiText(uiMessage("win32.PrintDialog.NoPagesInTheSelectedRange"))}
  if errors.Is(d.rangeError,errPrintScaleValue){message=a.uiText(uiMessage("win32.PrintDialog.InvalidScaleEnter11000"))}
  if errors.Is(d.rangeError,errPrintScaleGeometry){message=a.uiText(uiMessage("win32.PrintDialog.CannotApplyScaleToSelectedRange"))}
  if errors.Is(d.rangeError,errPrintPDFGeometry){message=a.uiText("win32.PrintPDF.Geometry")}
  if errors.Is(d.rangeError,errPrintPDFGaps){message=a.uiText("win32.PrintPDF.Gaps")}
  if d.pdf.active&&d.nupControls.gapInvalid{message=a.uiText("win32.PrintPDF.GapInput")}
  setText(d.details,message);setText(d.count,"")
  setEnabled(d.prev,false);setEnabled(d.next,false);setEnabled(d.print,false)
  setEnabled(d.retry,s==nil && d.failed && !d.listLoading && !d.opening)
  invalidate(d.hwnd);return
 }
 if s==nil&&!d.pdf.active {
  setText(d.details,d.setupStatus)
  setText(d.count,"")
  setEnabled(d.prev,false);setEnabled(d.next,false);setEnabled(d.print,false)
  setEnabled(d.retry,d.failed && !d.listLoading && !d.opening)
  invalidate(d.hwnd);return
 }
 side,ok:=d.previewSide()
 if !ok{
  setText(d.details,a.uiText(uiMessage("win32.PrintDialog.CannotRenderPreview")));setText(d.count,"")
  setEnabled(d.prev,false);setEnabled(d.next,false);setEnabled(d.print,false);setEnabled(d.retry,false)
  invalidate(d.hwnd);return
 }
 m:=d.previewMetrics()
 single:=d.nupCount()==1
 status:=a.uiText(uiMessage("win32.PrintDialog.RenderingPrintPreview"))
 if d.failed {status=a.uiText(uiMessage("win32.PrintDialog.CannotRenderPreview"))} else if d.previewReady() {status=a.uiText(uiMessage("win32.PrintDialog.PreviewOfPrintPlacementAndContent"))}
 if d.pdf.active&&d.previewReady(){status=a.uiText("win32.PrintPDF.PreviewTitle")}
 if d.clippedPages>0 {
  status=fmt.Sprintf(a.uiText(uiMessage("win32.PrintDialog.ClippingValueOfValuePages")),d.clippedPages,d.previewPageCount())
  if side.clipped{status+=a.uiText(uiMessage("win32.PrintDialog.ThisPageToo"))}
  if d.failed{status+=a.uiText(uiMessage("win32.PrintDialog.PreviewFailed"))}
 }
 if !printPreviewRenderable(m,d.previewCanvasRect(),float64(a.scale(12))){status=a.uiText(uiMessage("win32.PrintDialog.NotEnoughRoomForThePreview"))}
 paper:=a.uiText(uiMessage("win32.PrintDialog.Paper"))
 if m.dpiX>0&&m.dpiY>0{if size,ok:=formatPrintPaperDimensions(float64(m.paperW)*72/float64(m.dpiX),float64(m.paperH)*72/float64(m.dpiY),a.measurementUnit,a.uiLocale==uiCzech);ok{paper+=" · "+size}}
 label:=a.uiText(uiMessage("win32.PrintDialog.Page"))
 if single{paper+=fmt.Sprintf(" · %.1f %%",side.scale*100)}else{
  label=a.uiText(uiMessage("win32.PrintDialog.PrintedSide"))
  paper+=fmt.Sprintf(" · %d / %d %s",side.cells,d.nupCount(),a.uiText(uiMessage("win32.PrintDialog.PDFPagesOnSide")))
 }
 setText(d.details,paper+"\r\n"+status)
 count:=fmt.Sprintf("%s %d / %d",label,d.index+1,d.previewSideCount())
 var countBounds rect
 getClientRect.Call(d.count,uintptr(unsafe.Pointer(&countBounds)))
 if a.captionWidth(count,a.normalFont)>int(countBounds.right-countBounds.left){count=fmt.Sprintf("%d / %d",d.index+1,d.previewSideCount())}
 setText(d.count,count)
 setEnabled(d.prev,d.index>0)
 setEnabled(d.next,d.index+1<d.previewSideCount())
 if d.pdf.active {
  setEnabled(d.print,a.printPDFCanSave(d))
 }else{
  setEnabled(d.print,!d.opening && printPreviewRenderable(m,d.previewCanvasRect(),float64(a.scale(12))) && !printCopiesPending(d) && d.previewCanSubmit())
 }
 setEnabled(d.retry,d.failed && !d.running)
 invalidate(d.hwnd)
}

func (a *app) paintPrintPreview(dc uintptr,d *printPreviewDialog) {
 b:=d.canvas
 if b.right<=b.left || b.bottom<=b.top {return}
 fillColor(dc,b,editorColor)
 if d.rangeError!=nil {return}
 if _,ok:=d.previewSide();!ok{return}
 m:=d.previewMetrics()
 transform,ok:=d.viewport.transform(m,d.previewCanvasRect(),float64(a.scale(12)))
 if !ok{return}
 // Clip the whole preview, including the paper/background, before any
 // zoomed geometry is painted. The inner clip remains the print area.
 outer,ok:=beginPrintClip(dc,int(b.left),int(b.top),int(b.right),int(b.bottom))
 if !ok{return}
 defer endPrintClip(dc,outer)
 pointX:=func(n int) int32{return int32(math.Round(transform.left+float64(n)/float64(m.dpiX)*transform.scale))}
 pointY:=func(n int) int32{return int32(math.Round(transform.top+float64(n)/float64(m.dpiY)*transform.scale))}
 paper:=rect{pointX(0),pointY(0),pointX(m.paperW),pointY(m.paperH)}
 area:=rect{pointX(m.offsetX),pointY(m.offsetY),pointX(m.offsetX+m.areaW),pointY(m.offsetY+m.areaH)}
 fillColor(dc,paper,paletteColor{255,255,255})
 if d.pdf.active{a.paintPrintPDFSide(dc,d,b,transform);return}
 side,_:=d.currentSide()
 fillColor(dc,area,paletteColor{225,230,234})
 ready:=d.previewReady()
 for i,cell:=range side.cells{
  var bitmap *printBitmap
  if ready{bitmap=d.bitmaps[i]}
  a.paintPrintPreviewCell(dc,d,cell,bitmap,b,pointX,pointY)
 }
}

func (a *app) paintPrintPreviewCell(dc uintptr,d *printPreviewDialog,cell printNUpCell,bitmap *printBitmap,b rect,pointX,pointY func(int)int32){
 m,p:=d.session.metrics,cell.placement
 content:=rect{pointX(p.paperX),pointY(p.paperY),pointX(p.paperX+p.width),pointY(p.paperY+p.height)}
 visible,ok:=printNUpVisibleBounds(m,cell)
 if !ok{return}
 clip:=rect{pointX(m.offsetX+visible.left),pointY(m.offsetY+visible.top),pointX(m.offsetX+visible.right),pointY(m.offsetY+visible.bottom)}
 a.paintPrintBitmap(dc,d,bitmap,b,content,clip)
}

func (a *app) paintPrintBitmap(dc uintptr,d *printPreviewDialog,bitmap *printBitmap,b,content,clip rect){
 saved,ok:=beginPrintClip(dc,int(max(b.left,clip.left)),int(max(b.top,clip.top)),int(min(b.right,clip.right)),int(min(b.bottom,clip.bottom)))
 if !ok{return}
 defer endPrintClip(dc,saved)
 if bitmap!=nil && content.right>content.left && content.bottom>content.top {
  gdi32.NewProc("SetStretchBltMode").Call(dc,4)
  drawBitmap(dc,bitmap,int(content.left),int(content.top),int(content.right-content.left),int(content.bottom-content.top))
 } else {
  rounded(dc,content,0,paletteColor{245,239,242},selectionColor)
  label:=a.uiText(uiMessage("win32.PrintDialog.Loading"))
  if d.failed {label=a.uiText(uiMessage("win32.PrintDialog.PreviewUnavailable"))}
  drawText(dc,label,content,a.normalFont,paperInkColor,1)
 }
}


// One worker at a time; rapid navigation only changes the desired generation.
// No HWND or printer DC is accessed by the worker, even after modal close.
func (a *app) schedulePrintPreview(d *printPreviewDialog) {
 if d.running || d.previewSideCount()==0 || d.rangeError!=nil {return}
 cells,reqs,ok:=d.previewRequests()
 // The batch is published atomically; multi-cell submission stays
 // disabled until the spool and driver guard are integrated.
 if !ok{d.failed=true;a.refreshPrintPreview(d);return}
 d.running=true
 generation:=d.generation
 token:=&d.previewGeneration
 original:=d.original
 if !d.pdf.active{original=d.session.original}
 pdfTarget:=d.pdf.active
 engine,out:=d.engine,d.result
 mono:=d.setup&&!d.pdf.active&&printerModeMatches(d.printerMode,printerFieldColor,1)
 go func(){
  result:=printPreviewResult{generation:generation}
  current:=func()bool{return token.Load()==generation&&unchanged(reqs[0].Input,original)}
  support:=printPDFSupport{}
  bitmaps,ok:=renderPrintPreviewBatch(cells,current,func(cell printPreviewCellRequest)(*printBitmap,int,int,bool){
   req:=reqs[cell.index-cells[0].index]
   response:=engine.run(req)
   if response.Status!="ok"||response.View==nil||!current(){return nil,0,0,false}
   if pdfTarget {support.observe(response.View)}
   cfg,err:=png.DecodeConfig(bytes.NewReader(response.View.Image))
   if err!=nil||!validPrintPreviewBitmap(cfg.Width,cfg.Height)||cfg.Width>cell.pixels||cfg.Height>cell.pixels{return nil,0,0,false}
   bitmap,err:=decodePrintBitmap(response.View.Image)
   if err!=nil||bitmap==nil||bitmap.width!=cfg.Width||bitmap.height!=cfg.Height||len(bitmap.pixels)!=bitmap.width*bitmap.height*4{return nil,0,0,false}
   if mono{simulatePrintMonochrome(bitmap.pixels)}
   return bitmap,bitmap.width,bitmap.height,true
  })
  if ok{result.bitmaps=bitmaps;result.planV1=pdfTarget&&support.confirmed(len(cells))}
  out<-result
 }()
}

func (a *app) pollPrintPreview(d *printPreviewDialog) {
 select {
 case result:=<-d.result:
  d.running=false
  if result.generation!=d.generation {a.schedulePrintPreview(d);a.refreshPrintPreview(d);return}
  d.bitmaps=nil
  if side,ok:=d.previewSide();ok&&printPreviewBatchReady(side.cells,result.bitmaps){d.bitmaps=result.bitmaps}
  d.failed=!d.previewReady()
  d.planV1=d.pdf.active && !d.failed && result.planV1
  d.planV1Generation=result.generation
  a.refreshPrintPreview(d)
 default:
 }
}

// Capture only the active PDF controls. The probe verifies the chosen target.
// Preview slices are immutable snapshots replaced on each range change.
func (a *app) capturePrintPDF(d *printPreviewDialog) (printPDFSnapshot, printPDFPreview, error) {
	var empty printPDFSnapshot
	if d == nil || d != activePrintPreview || !d.setup || !d.pdf.active || d.pdf.host == nil ||
		d.opening || d.rangeError != nil || d.nupControls.gapInvalid || d.failed || d.running ||
		!d.previewReady() || d.req.View == nil || d.req.View.PrintContent == nil ||
		*d.req.View.PrintContent != d.printContent || a.busy || a.view == nil || !a.view.ready() {
		return empty, printPDFPreview{}, errPrintPDFGeometry
	}
	path, info := a.view.readSource()
	if path != d.req.Input || info == nil || d.original == nil || !os.SameFile(info, d.original) ||
		!unchanged(path, d.original) {
		return empty, printPDFPreview{}, errPrintPDFVersion
	}
	positions, err := printRangePositions(len(d.pages), d.current, d.selected, d.scope, d.rangeText, d.parity)
	if err != nil {
		return empty, printPDFPreview{}, err
	}
	p := &d.pdf
	state := p.colors.state(p.host)
	colors, ok := p.colors.selection(p.host, state)
	if !ok || !state.context.valid {
		return empty, printPDFPreview{}, errPrintPDFConversion
	}
	return printPDFSnapshot{path: path, original: d.original, layout: p.layout, pages: d.pages,
		positions: positions, geometry: p.geometry, scale: d.scaleSettings, gaps: d.nupControls.gaps,
		forms: d.printContent.Forms, notes: d.printContent.Notes, colors: colors}, p.preview, nil
}

// Only the UI thread starts and polls a preparation. The worker receives
// immutable document and preview snapshots, never a window or app pointer.
type printPDFPreparation struct {
	cancel     context.CancelFunc
	dialog     *printPreviewDialog
	view       *documentView
	generation uint64
	input      printPDFSnapshot
	shown      printPDFPreview
	done       <-chan struct{}
	result     *printPDFPrepared
}

type printPDFPrepared struct {
	data []byte
	err  error
}

func (d *printPreviewDialog) cancelPrintPDFPreparation() {
	d.cancelPrintPDFProbe()
	if job := d.preparation; job != nil {
		d.preparation = nil
		job.cancel()
	}
}

func (a *app) preparePrintPDF(d *printPreviewDialog) (*printPDFPreparation, error) {
	input, shown, err := a.capturePrintPDF(d)
	if err != nil {
		return nil, err
	}
	done := make(chan struct{})
	result := new(printPDFPrepared)
	d.cancelPrintPDFPreparation()
	ctx, cancel := context.WithCancel(context.Background())
	job := &printPDFPreparation{cancel, d, a.view, d.generation, input, shown, done, result}
	d.preparation = job
	go func() {
		defer close(done) // completion never waits for a closed dialog
		result.data, result.err = input.encodeContext(ctx, shown)
	}()
	return job, nil
}

// Pending returns false. A completed result can be consumed only once.
// Reject a stale dialog before reading any of its native controls.
func (a *app) pollPrintPDFPreparation(job *printPDFPreparation) ([]byte, error, bool) {
	select {
	case <-job.done:
		job.done = nil
	default:
		return nil, nil, false
	}
	d := job.dialog
	if d.preparation != job {
		return nil, errPrintPDFVersion, true
	}
	d.cancelPrintPDFPreparation()
	if d != activePrintPreview || a.view != job.view || d.generation != job.generation || !d.pdf.active {
		return nil, errPrintPDFVersion, true
	}
	input, shown, err := a.capturePrintPDF(d)
	if err != nil || !reflect.DeepEqual(input, job.input) || !reflect.DeepEqual(shown, job.shown) {
		return nil, errPrintPDFVersion, true
	}
	return job.result.data, job.result.err, true
}

// The capability belongs only to a complete batch of print_page responses.
// Metadata is optional so an old engine still delivers a usable preview.
type printPDFSupport struct {
	count int
	unknown bool
}

func (s *printPDFSupport) observe(v *viewResponse) {
	s.count++
	if v == nil || !bytes.Equal(bytes.TrimSpace(v.PrintPlanVersion), []byte("1")) {
		s.unknown = true
	}
}

func (s printPDFSupport) confirmed(expected int) bool {
	return expected > 0 && s.count == expected && !s.unknown
}

// Readiness for the internal PDF target only. The printer submission
// guard is independent and never accepts this target.
func (d *printPreviewDialog) printPDFPlanReady() bool {
	return d != nil && d == activePrintPreview && d.setup && d.pdf.active &&
		d.planV1 && d.planV1Generation == d.generation && !d.opening &&
		!d.failed && !d.running && d.rangeError == nil && !d.nupControls.gapInvalid &&
		d.preparation == nil && d.previewReady()
}

// Suggestion only. The final choice must still pass the guarded export
// transaction. Pass the user-facing initial directory for untitled files.
func (a *app) suggestPrintPDF(mode, initialDir string) (string, error) {
	if a.view == nil {
		return "", errPrintOutputInvalid
	}
	switch mode {
	case "", "unchanged", "gray", "rich_black", "k_cmyk":
	default:
		return "", errPrintPDFConversion
	}
	v := a.view
	dir, stem := initialDir, "Dokument"
	if v.path != "" && !strings.EqualFold(filepath.Clean(v.path), filepath.Clean(v.draft)) {
		dir = filepath.Dir(v.path)
		name := filepath.Base(v.path)
		if base := strings.TrimSuffix(name, filepath.Ext(name)); base != "" {
			stem = base
		}
	}
	stem += "-Tisk" + pdfConversionSuffix(mode)
	if dir == "" {
		// No directory has been chosen yet. Return only a display name.
		return stem + ".pdf", nil
	}
	protected := a.printPDFProtectedFiles()
	for i := 1; i <= 1000; i++ {
		name := stem
		if i > 1 {
			name += fmt.Sprintf(" (%d)", i)
		}
		path := filepath.Join(dir, name+".pdf")
		if _, err := os.Lstat(path); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return "", err
		}
		target, err := inspectPrintOutput(path, protected)
		if errors.Is(err, errPrintOutputConflict) || target.existing != nil {
			continue
		}
		if err != nil {
			return "", err
		}
		if !a.safeSaveAsTarget(target.path) {
			return "", errPrintOutputInvalid
		}
		return path, nil
	}
	return "", errPrintOutputConflict
}

func (a *app) printPDFProtectedFiles() []printProtectedFile {
	v := a.view
	protected := []printProtectedFile{{v.path, v.original}, {v.draft, v.draftInfo}}
	for _, tab := range a.tabs {
		c := a.contentOf(tab)
		protected = append(protected, printProtectedFile{c.path, c.original}, printProtectedFile{c.draft, c.draftInfo})
	}
	// Windows may use an 8.3 alias for the parent of an open file.
	// Resolve the directory independently even if the leaf has disappeared.
	for i, source := range protected {
		if source.path == "" {
			continue
		}
		if parent, err := filepath.EvalSymlinks(filepath.Dir(source.path)); err == nil {
			protected[i].path = filepath.Join(parent, filepath.Base(source.path))
		}
	}
	return protected
}

// UI preflight only. C5 must independently check export_target and
// export_sources at publication, including their content digests.
type printPDFDestination struct {
	target printOutputTarget
	view *documentView
	tab *documentTab
	original, draft string
}

func (a *app) inspectPrintPDFDestination(path string) (printPDFDestination, error) {
	if a.view == nil || !filepath.IsAbs(path) {
		return printPDFDestination{}, errPrintOutputInvalid
	}
	target, err := inspectPrintOutput(path, a.printPDFProtectedFiles())
	if err != nil {
		return printPDFDestination{}, err
	}
	if !a.safeSaveAsTarget(target.path) {
		return printPDFDestination{}, errPrintOutputInvalid
	}
	return printPDFDestination{target, a.view, a.activeTab, a.view.path, a.view.draft}, nil
}

// Call after export_target_probe with its overwrite flag. Prompt once,
// only for an existing unrelated file. Return the canonical path only.
func (a *app) confirmPrintPDFDestination(d printPDFDestination, overwrite bool, confirm func(string) bool) (string, error) {
	if overwrite != (d.target.existing != nil) {
		return "", errPrintOutputChanged
	}
	check := func() error {
		if a.view == nil || a.view != d.view || a.activeTab != d.tab ||
			a.view.path != d.original || a.view.draft != d.draft {
			return errPrintOutputChanged
		}
		if err := d.target.recheck(); err != nil {
			return err
		}
		current, err := a.inspectPrintPDFDestination(d.target.path)
		if err != nil {
			return err
		}
		if current.target.path != d.target.path || (current.target.existing != nil) != overwrite {
			return errPrintOutputChanged
		}
		return nil
	}
	if err := check(); err != nil {
		return "", err
	}
	if overwrite {
		if confirm == nil || !confirm(d.target.path) {
			return "", context.Canceled
		}
		if err := check(); err != nil {
			return "", err
		}
	}
	return d.target.path, nil
}
