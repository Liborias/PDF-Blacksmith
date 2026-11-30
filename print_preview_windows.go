package main

import (
 "fmt"
 "bytes"
 "image/png"
 "math"
 "os"
 "errors"
 "syscall"
 "unsafe"
)

const (
 previewPrintOK=1
 previewPrintCancel=2
 previewPrintPrev=10
 previewPrintNext=11
 previewPrintRetry=12
 previewPrintPrinter=13
 previewPrintLegacy=14
)

type printPreviewDialog struct {
 session *printSession
 index int
 hwnd,prev,next,count,details,print,retry,cancel uintptr
 canvas rect
 engine *readerEngine
 result chan printPreviewResult
 running bool
 generation uint64
 bitmap *printBitmap
 failed bool
 setup bool
 req request
 pages []printPage
 original os.FileInfo
 printers []printerChoice
 printerIndex int
 printerCombo,legacy uintptr
 listResult chan printPrinterListResult
 listLoading,opening bool
 setupStatus string
}

type printPrinterListResult struct {
 choices []printerChoice
 defaultErr,listErr error
}

type printPreviewResult struct {
 generation uint64
 bitmap *printBitmap
}

// A native modal dialog runs on the existing UI thread. Only this call
// owns the temporary UI state; no worker receives the printer DC here.
var activePrintPreview *printPreviewDialog
var printPreviewCallback=syscall.NewCallback(printPreviewProc)

func (a *app) previewCaption(cz,en string) string {
 if a.uiLocale==uiEnglish {return en}
 return cz
}

func (a *app) showPrintPreview(s *printSession) bool {
 if activePrintPreview!=nil || s==nil || len(s.pages)==0 {return false}
 d:=&printPreviewDialog{session:s}
 return a.runPrintPreview(d)==previewPrintOK
}

// Owns every selected session until the final modal result transfers it.
func (a *app) showPrintSetup(req request,pages []printPage,original os.FileInfo) (*printSession,bool) {
 if activePrintPreview!=nil {return nil,false}
 d:=&printPreviewDialog{setup:true,req:req,pages:pages,original:original,printerIndex:-1,listResult:make(chan printPrinterListResult,1)}
 result:=a.runPrintPreview(d)
 if result==previewPrintOK && d.session!=nil {return d.session,false}
 if d.session!=nil {d.session.close()}
 return nil,result==previewPrintLegacy
}

func (a *app) runPrintPreview(d *printPreviewDialog) uintptr {
 d.engine=&readerEngine{background:true}
 d.result=make(chan printPreviewResult,1)
 activePrintPreview=d
 defer func(){d.engine.close();activePrintPreview=nil}()
 template:=struct{
 style,exStyle uint32
 count uint16
 x,y,cx,cy int16
 menu,class,title uint16
 }{style:interfaceDialogStyle,cx:340,cy:310}
 result,_,_:=user32.NewProc("DialogBoxIndirectParamW").Call(a.instance,uintptr(unsafe.Pointer(&template)),a.window,printPreviewCallback,0)
 if result==^uintptr(0) {notice(a.window,a.previewCaption("Náhled před tiskem nelze otevřít.","Cannot open print preview."),0x10)}
 return result
}

func printPreviewProc(hwnd uintptr,message uint32,wParam,lParam uintptr) uintptr {
 a,d:=window,activePrintPreview
 if d==nil {return 0}
 switch message {
 case 0x0110: // WM_INITDIALOG
  d.hwnd=hwnd
  a.buildPrintPreview(d)
  return 1
 case wmEraseBkgnd:
  var bounds rect
  getClientRect.Call(hwnd,uintptr(unsafe.Pointer(&bounds)))
  fillColor(wParam,bounds,panelColor)
  return 1
 case 0x0136:
  return a.panelBrush
 case wmCtlColorText:
  gdiTextColor.Call(wParam,textColor.win())
  gdiBkColor.Call(wParam,panelColor.win())
  return a.panelBrush
 case wmPaint:
  var info paintInfo
  dc,_,_:=user32.NewProc("BeginPaint").Call(hwnd,uintptr(unsafe.Pointer(&info)))
  if dc!=0 {a.paintPrintPreview(dc,d);user32.NewProc("EndPaint").Call(hwnd,uintptr(unsafe.Pointer(&info)))}
  return 1
 case 0x0113: // WM_TIMER: consume at most one completed raster on UI thread
  if wParam==1 {a.pollPrintPrinterList(d);a.pollPrintPreview(d);return 1}
 case wmCommand:
  if d.opening {return 1}
  if d.setup && int(wParam&0xffff)==previewPrintPrinter && wParam>>16&0xffff==1 {
   index,_,_:=sendMessage.Call(d.printerCombo,0x0147,0,0) // CB_GETCURSEL
   a.selectPrintPrinter(d,int(int32(index)))
   return 1
  }
  if wParam>>16&0xffff!=0 {return 0}
  switch int(wParam&0xffff) {
  case previewPrintOK:
   if d.session==nil || !printPreviewCanSubmit(d.bitmap!=nil,d.failed,d.running) {return 1}
   if !unchanged(d.session.req.Input,d.session.original) {
    d.bitmap=nil;d.failed=true;a.refreshPrintPreview(d)
    notice(hwnd,a.previewCaption("Vstupní PDF se změnilo. Připravte tisk znovu.","The source PDF changed. Prepare printing again."),0x30)
    return 1
   }
   user32.NewProc("EndDialog").Call(hwnd,previewPrintOK)
  case previewPrintCancel:
   user32.NewProc("EndDialog").Call(hwnd,previewPrintCancel)
  case previewPrintLegacy:
   if d.setup {user32.NewProc("EndDialog").Call(hwnd,previewPrintLegacy)}
  case previewPrintRetry:
   if d.setup && d.session==nil && !d.listLoading {
    if d.printerIndex>=0 {a.selectPrintPrinter(d,d.printerIndex)} else {a.loadPrintPrinterList(d)}
   } else if d.session!=nil && d.failed && !d.running {a.updatePrintPreview(d)}
  case previewPrintPrev:
   if d.index>0 {d.index--;a.updatePrintPreview(d)}
  case previewPrintNext:
   if d.session!=nil && d.index+1<len(d.session.pages) {d.index++;a.updatePrintPreview(d)}
  default:return 0
  }
  return 1
 case 0x0002: // WM_DESTROY
  user32.NewProc("KillTimer").Call(hwnd,1)
  return 0
 case wmClose:
  if d.opening {return 1}
  user32.NewProc("EndDialog").Call(hwnd,previewPrintCancel)
  return 1
 }
 return 0
}

func (a *app) buildPrintPreview(d *printPreviewDialog) {
 setText(d.hwnd,a.previewCaption("Náhled před tiskem","Print preview"))
 if d.setup {setText(d.hwnd,a.previewCaption("Tisk","Print"))}
 a.applyWindowTheme(d.hwnd)
 // Fit the dialog to the work area, including at high DPI.
 var work rect
 user32.NewProc("SystemParametersInfoW").Call(0x0030,0,uintptr(unsafe.Pointer(&work)),0)
 width,height:=560,590
 if d.setup {height=690}
 if work.right>work.left && work.bottom>work.top {
  width=min(width,int(work.right-work.left)*100/max(1,a.scale(100))-32)
  height=min(height,int(work.bottom-work.top)*100/max(1,a.scale(100))-52)
 }
 width=max(280,width);height=max(240,height)
 if d.setup {height=max(340,height)}
 frame:=rect{right:int32(a.scale(width)),bottom:int32(a.scale(height))}
 user32.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&frame)),interfaceDialogStyle,0,0)
 fw,fh:=int(frame.right-frame.left),int(frame.bottom-frame.top)
 var owner rect
 user32.NewProc("GetWindowRect").Call(a.window,uintptr(unsafe.Pointer(&owner)))
 x,y:=(int(owner.left+owner.right)-fw)/2,(int(owner.top+owner.bottom)-fh)/2
 if work.right>work.left && work.bottom>work.top {x=max(int(work.left),min(x,int(work.right)-fw));y=max(int(work.top),min(y,int(work.bottom)-fh))}
 place(d.hwnd,x,y,fw,fh)
 old:=a.controlParent
 a.controlParent=d.hwnd
 defer func(){a.controlParent=old}()
 button:=func(caption string,id,x,y,w int) uintptr {
  return a.add("BUTTON",caption,id,x,y,w,30,wsTabstop,0,a.labelFont)
 }
 top:=10
 if d.setup {
  a.label(a.previewCaption("Tiskárna","Printer"),12,8,width-24,true)
  // Use native combo: the custom workspace choice registry belongs to
  // permanent controls, not this short-lived modal.
  d.printerCombo=a.add("COMBOBOX","",previewPrintPrinter,12,32,width-24,180,wsTabstop|0x0003|0x00200000,0,a.normalFont)
  d.legacy=button(a.previewCaption("Další nastavení…","More settings…"),previewPrintLegacy,12,66,width-24)
  top=104
 }
 d.details=a.add("STATIC","",0,12,top,width-24,44,0,0,a.normalFont)
 d.canvas=rect{int32(a.scale(12)),int32(a.scale(top+50)),int32(a.scale(width-12)),int32(a.scale(height-90))}
 d.prev=button("‹",previewPrintPrev,12,height-82,42)
 d.next=button("›",previewPrintNext,60,height-82,42)
 d.count=a.label("",110,height-78,max(48,width-218),false)
 d.retry=button(a.previewCaption("Opakovat","Retry"),previewPrintRetry,width-104,height-82,92)
 d.print=button(a.uiText(uiPrint),previewPrintOK,width-216,height-40,98)
 d.cancel=button(a.uiText(uiCancel),previewPrintCancel,width-110,height-40,98)
 if d.print==0 || d.cancel==0 || d.prev==0 || d.next==0 || d.retry==0 || d.details==0 || d.count==0 || (d.setup && (d.printerCombo==0 || d.legacy==0)) {user32.NewProc("EndDialog").Call(d.hwnd,previewPrintCancel);return}
 // Default to cancellation, not printing, on accidental Enter.
 sendMessage.Call(d.hwnd,0x0401,previewPrintCancel,0)
 setFocus.Call(d.cancel)
 timer,_,_:=user32.NewProc("SetTimer").Call(d.hwnd,1,50,0)
 if timer==0 {notice(d.hwnd,a.previewCaption("Náhled nelze inicializovat.","Cannot initialize preview."),0x10);user32.NewProc("EndDialog").Call(d.hwnd,previewPrintCancel);return}
 if d.setup {a.loadPrintPrinterList(d)} else {a.updatePrintPreview(d)}
}

func (a *app) loadPrintPrinterList(d *printPreviewDialog) {
 if !d.setup || d.listLoading || d.opening {return}
 d.listLoading=true
 d.failed=false
 d.setupStatus=a.previewCaption("Načítám seznam tiskáren…","Loading printers…")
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
  sendMessage.Call(d.printerCombo,0x014b,0,0) // CB_RESETCONTENT
  if result.listErr!=nil {
   d.setupStatus=a.previewCaption("Seznam tiskáren nelze načíst.","Cannot load printers.")
   d.failed=true
  } else {
   for _,choice:=range d.printers {
    label:=choice.name
    if choice.isDefault {label+=" ("+a.previewCaption("výchozí","default")+")"}
    index,_,_:=sendMessage.Call(d.printerCombo,0x0143,0,uintptr(unsafe.Pointer(wideString(label)))) // CB_ADDSTRING
    if int32(index)<0 { // Do not allow row/index mismatch.
     sendMessage.Call(d.printerCombo,0x014b,0,0)
     d.printers=nil
     d.failed=true
     d.setupStatus=a.previewCaption("Seznam tiskáren nelze zobrazit.","Cannot display printers.")
     a.refreshPrintPreview(d);return
    }
   }
   if index:=selectedPrinterIndex(d.printers,"");index>=0 {
    sendMessage.Call(d.printerCombo,0x014e,uintptr(index),0) // CB_SETCURSEL
    a.selectPrintPrinter(d,index)
    return
   }
   if len(d.printers)==0 {
    d.setupStatus=a.previewCaption("Žádná nainstalovaná tiskárna.","No installed printers.")
    d.failed=true
   } else if result.defaultErr!=nil && !errors.Is(result.defaultErr,errNoDefaultPrinter) {
    d.setupStatus=a.previewCaption("Výchozí tiskárnu nelze zjistit. Vyberte tiskárnu.","Cannot identify the default printer. Select a printer.")
   } else {d.setupStatus=a.previewCaption("Vyberte tiskárnu.","Select a printer.")}
  }
  a.refreshPrintPreview(d)
 default:
 }
}

func (a *app) selectPrintPrinter(d *printPreviewDialog,index int) {
 if !d.setup || d.opening || d.listLoading || index<0 || index>=len(d.printers) {return}
 d.printerIndex=index
 d.generation++
 d.bitmap=nil
 d.failed=false
 d.index=0
 if d.session!=nil {d.session.close();d.session=nil}
 d.opening=true
 d.setupStatus=a.previewCaption("Načítám parametry tiskárny…","Opening printer…")
 a.refreshPrintPreview(d)
 // Driver DC creation can block for remote queues. Keep the dialog's
 // ownership on this thread; async driver initialization is a later task.
 device,err:=openNamedPrintDevice(d.printers[index].name)
 if err==nil {
  d.session,err=preparePrintSession(device.takeDC(),d.req,d.pages,d.original)
  device.close()
 }
 d.opening=false
 if err!=nil {
  d.failed=true
  d.setupStatus=a.previewCaption("Tiskárnu nebo její parametry nelze načíst.","Cannot open printer or read its settings.")
  a.refreshPrintPreview(d)
  return
 }
 a.updatePrintPreview(d)
}

func (a *app) updatePrintPreview(d *printPreviewDialog) {
 d.generation++
 d.bitmap=nil
 d.failed=false
 a.refreshPrintPreview(d)
 a.schedulePrintPreview(d)
}

func (a *app) refreshPrintPreview(d *printPreviewDialog) {
 s:=d.session
 if d.setup {
  setEnabled(d.printerCombo,!d.listLoading && !d.opening && len(d.printers)>0)
  setEnabled(d.legacy,!d.opening)
  setEnabled(d.cancel,!d.opening)
 }
 if s==nil {
  setText(d.details,d.setupStatus)
  setText(d.count,"")
  setEnabled(d.prev,false);setEnabled(d.next,false);setEnabled(d.print,false)
  setEnabled(d.retry,d.failed && !d.listLoading && !d.opening)
  invalidate(d.hwnd);return
 }
 m,p:=s.metrics,s.placements[d.index]
 status:=a.previewCaption("Načítám tiskový náhled…","Rendering print preview…")
 if d.failed {status=a.previewCaption("Náhled se nepodařilo vykreslit.","Cannot render preview.")} else if d.bitmap!=nil {status=a.previewCaption("Náhled tiskového umístění a obsahu.","Preview of print placement and content.")}
 setText(d.details,fmt.Sprintf("%s · %.1f × %.1f mm · %.0f %%\r\n%s",a.previewCaption("Papír","Paper"),float64(m.paperW)*25.4/float64(m.dpiX),float64(m.paperH)*25.4/float64(m.dpiY),p.scale*100,status))
 setText(d.count,fmt.Sprintf("%s %d / %d",a.previewCaption("List","Sheet"),d.index+1,len(s.pages)))
 setEnabled(d.prev,d.index>0)
 setEnabled(d.next,d.index+1<len(s.pages))
 setEnabled(d.print,printPreviewCanSubmit(d.bitmap!=nil,d.failed,d.running))
 setEnabled(d.retry,d.failed && !d.running)
 invalidate(d.hwnd)
}

func (a *app) paintPrintPreview(dc uintptr,d *printPreviewDialog) {
 b:=d.canvas
 if b.right<=b.left || b.bottom<=b.top {return}
 fillColor(dc,b,editorColor)
 if d.session==nil {return}
 m,p:=d.session.metrics,d.session.placements[d.index]
 pad:=float64(a.scale(12))
 w,h:=float64(m.paperW)/float64(m.dpiX),float64(m.paperH)/float64(m.dpiY)
 scale:=min((float64(b.right-b.left)-2*pad)/w,(float64(b.bottom-b.top)-2*pad)/h)
 if scale<=0 {return}
 pw,ph:=int32(math.Round(w*scale)),int32(math.Round(h*scale))
 x,y:=(b.left+b.right-pw)/2,(b.top+b.bottom-ph)/2
 pointX:=func(n int) int32{return x+int32(math.Round(float64(n)/float64(m.dpiX)*scale))}
 pointY:=func(n int) int32{return y+int32(math.Round(float64(n)/float64(m.dpiY)*scale))}
 paper:=rect{x,y,x+pw,y+ph}
 area:=rect{pointX(m.offsetX),pointY(m.offsetY),pointX(m.offsetX+m.areaW),pointY(m.offsetY+m.areaH)}
 content:=rect{pointX(p.paperX),pointY(p.paperY),pointX(p.paperX+p.width),pointY(p.paperY+p.height)}
 fillColor(dc,paper,paletteColor{255,255,255})
 fillColor(dc,area,paletteColor{225,230,234})
 if d.bitmap!=nil && content.right>content.left && content.bottom>content.top {
  gdi32.NewProc("SetStretchBltMode").Call(dc,4)
  drawBitmap(dc,d.bitmap,int(content.left),int(content.top),int(content.right-content.left),int(content.bottom-content.top))
 } else {
  rounded(dc,content,0,paletteColor{245,239,242},selectionColor)
  label:=a.previewCaption("Načítám…","Loading…")
  if d.failed {label=a.previewCaption("Náhled nedostupný","Preview unavailable")}
  drawText(dc,label,content,a.normalFont,paperInkColor,1)
 }
}


// One worker at a time; rapid navigation only changes the desired generation.
// No HWND or printer DC is accessed by the worker, even after modal close.
func (a *app) schedulePrintPreview(d *printPreviewDialog) {
 if d.running || d.session==nil {return}
 d.running=true
 generation:=d.generation
 req:=d.session.pageRequest(d.index)
 req.View.Pixels=printPreviewRasterTarget(req.View.Pixels)
 original:=d.session.original
 engine,out:=d.engine,d.result
 go func(){
  result:=printPreviewResult{generation:generation}
  if unchanged(req.Input,original) {
   response:=engine.run(req)
   if response.Status=="ok" && response.View!=nil && unchanged(req.Input,original) {
    // Reject oversized PNG dimensions before allocating the decoded bitmap.
    cfg,err:=png.DecodeConfig(bytes.NewReader(response.View.Image))
    if err==nil && validPrintPreviewBitmap(cfg.Width,cfg.Height) {
     bitmap,err:=decodePrintBitmap(response.View.Image)
     if err==nil && bitmap!=nil && validPrintPreviewBitmap(bitmap.width,bitmap.height) && len(bitmap.pixels)==bitmap.width*bitmap.height*4 {result.bitmap=bitmap}
    }
   }
  }
  out<-result
 }()
}

func (a *app) pollPrintPreview(d *printPreviewDialog) {
 select {
 case result:=<-d.result:
  d.running=false
  if result.generation!=d.generation {a.schedulePrintPreview(d);a.refreshPrintPreview(d);return}
  d.bitmap=result.bitmap
  d.failed=d.bitmap==nil
  a.refreshPrintPreview(d)
 default:
 }
}
