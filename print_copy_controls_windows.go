package main

import (
 "fmt"
 "strconv"
 "syscall"
)

const (
 previewPrintCopies=38
 previewPrintApplyCopies=39
 previewPrintCollate=40
 previewPrintSimplex=41
 previewPrintLongEdge=42
 previewPrintShortEdge=43
 previewPrintRevertCopies=52
 previewPrintCopiesUp=55
 previewPrintCopiesDown=56
)
type printCopyControls struct {
 edit,apply,revert,collate,status,duplexStatus,up,down uintptr
 duplex [3]uintptr
 hover uintptr
 ready,updating,dirty bool
 printerIndex int
}
func (a *app) buildPrintCopyControls(d *printPreviewDialog,top,width int)(int,bool){
 c:=&d.copyControls
 c.printerIndex=-1
 a.label(a.uiText(uiMessage("win32.PrintDialog.CopiesAndDuplex")),12,top,width,true)
 top+=26
 a.label(a.uiText(uiMessage("ui.pocet.kopii.bae0620ea7")),12,top,width,false)
 half:=(width-8)/2
 c.edit=a.add("EDIT","",previewPrintCopies,12,top+24,width-68,28,wsTabstop|esAutoHscroll|0x2000,wsExEdge,a.normalFont)
 c.up=a.add("BUTTON","▲",previewPrintCopiesUp,12+width-64,top+24,30,28,wsTabstop|bsOwnerDraw,0,a.normalFont)
 c.down=a.add("BUTTON","▼",previewPrintCopiesDown,12+width-30,top+24,30,28,wsTabstop|bsOwnerDraw,0,a.normalFont)
 c.apply=a.add("BUTTON",a.uiText(uiMessage("ui.pouzit.190439bbc3")),previewPrintApplyCopies,12,top+60,half,28,wsTabstop|bsOwnerDraw,0,a.normalFont)
 c.revert=a.add("BUTTON",a.uiText(uiMessage("win32.PrintDialog.Revert")),previewPrintRevertCopies,20+half,top+60,width-half-8,28,wsTabstop|bsOwnerDraw,0,a.normalFont)
 c.collate=a.add("BUTTON",a.uiText(uiMessage("win32.PrintDialog.CollateCopies")),previewPrintCollate,12,top+96,width,26,wsTabstop|bsAutoCheck,0,a.normalFont)
 c.status=a.add("STATIC","",0,12,top+126,width,56,0,0,a.normalFont)
 top+=192
 a.label(a.uiText(uiMessage("win32.PrintDialog.DuplexPrinting")),12,top,width,true)
 top+=26
 labels:=[]string{a.uiText(uiMessage("win32.PrintDialog.SingleSided")),a.uiText(uiMessage("win32.PrintDialog.DuplexLongLabel")),a.uiText(uiMessage("win32.PrintDialog.DuplexShortLabel"))}
 // Two-line labels can remain readable in a full-width narrow row.
 horizontal:=width>=318
 for i,label:=range labels{
  x,y,w,height:=12,top,width,54
  if horizontal{
   cell:=(width-12)/3
   x=12+i*(cell+6);w=cell;height=122
   if i==2{w=12+width-x}
  }else{y+=i*60}
  c.duplex[i]=a.add("BUTTON",label,previewPrintSimplex+i,x,y,w,height,wsTabstop|bsOwnerDraw,0,a.normalFont)
  if c.duplex[i]==0{return top,false}
  comctl32.NewProc("SetWindowSubclass").Call(c.duplex[i],printDuplexButtonSubclass,1,0)
 }
  end:=top+184
 if horizontal{end=top+134}
 c.duplexStatus=a.add("STATIC","",0,12,end,width,112,0,0,a.normalFont)
 if c.edit==0||c.apply==0||c.revert==0||c.collate==0||c.status==0||c.duplexStatus==0||c.up==0||c.down==0{return top,false}
 c.ready=true
 a.refreshPrintCopyControls(d)
 return end+120,true
}
var printDuplexButtonSubclass=syscall.NewCallback(func(hwnd uintptr,msg uint32,wParam,lParam,id,data uintptr)uintptr{
 if d:=activePrintPreview;d!=nil{
  c:=&d.copyControls
  switch msg{
  case 0x0200:
   if c.hover!=hwnd&&trackMouseLeave(hwnd){old:=c.hover;c.hover=hwnd;if old!=0{invalidate(old)};invalidate(hwnd)}
  case 0x02a3,0x0082:
   if c.hover==hwnd{c.hover=0;invalidate(hwnd)}
  }
 }
 r,_,_:=defSubclass.Call(hwnd,uintptr(msg),wParam,lParam);return r
})
func (a *app) refreshPrintCopyControls(d *printPreviewDialog){
 c:=&d.copyControls
 if !c.ready{return}
 if c.printerIndex!=d.printerIndex||d.session==nil{c.dirty=false;c.printerIndex=d.printerIndex}
 q:=&d.capabilityQueue
 ready:=d.session!=nil&&q.ready&&!d.opening
 limit:=printCopyLimit(d.printerMode,q.capabilities)
 actual,known:=printerModeValue(d.printerMode,printerFieldCopies)
 if !c.dirty{
  value:=""
  if d.session!=nil&&known{value=strconv.Itoa(actual)}
  if getText(c.edit)!=value{
   c.updating=true;setText(c.edit,value);c.updating=false
  }
 }
 _,valid:=parsePrintCopies(getText(c.edit),limit)
 pending:=c.dirty&&printCopyDraftPending(getText(c.edit),actual,known)
 if c.dirty&&!pending{c.dirty=false}
 setEnabled(c.edit,ready&&limit>1)
 setEnabled(c.up,ready&&limit>1)
 setEnabled(c.down,ready&&limit>1)
 setEnabled(c.apply,ready&&pending&&valid)
 // Never strand a dirty draft when the driver query fails or changes.
 setEnabled(c.revert,pending&&!d.opening&&d.session!=nil)
 setEnabled(c.collate,ready&&printCollateAvailable(d.printerMode,q.capabilities)&&!pending)
 checked:=uintptr(0)
 if d.session!=nil&&printerModeMatches(d.printerMode,printerFieldCollate,1){checked=1}
 sendMessage.Call(c.collate,0x00f1,checked,0)
 duplexState:=printerFeatureChoice(d.printerMode,q.capabilities,printerFieldDuplex,2)
 for i,hwnd:=range c.duplex{
  setEnabled(hwnd,ready&&!pending&&printDriverFeatureWritable(d.printerMode,q.capabilities,printerFieldDuplex,i+1))
  invalidate(hwnd)
 }
 status:=""
 if pending{
  if q.err!=nil{status=a.uiText(uiMessage("win32.PrintDialog.CannotReadCapabilitiesRevertTheCopyCount"))} else if !q.ready{status=a.uiText(uiMessage("win32.PrintDialog.WaitingForPrinterCapabilitiesYouCanRevertTheCount"))} else if !valid{status=fmt.Sprintf(a.uiText(uiMessage("win32.PrintDialog.Enter1ValueCopiesOrRevertTheCount")),limit)} else{status=a.uiText(uiMessage("win32.PrintDialog.ApplyOrRevertTheCopyCount"))}
 }else if d.nupPending.change.field==printerFieldCopies||d.nupPending.change.field==printerFieldCollate{
  status=a.uiText(uiMessage("win32.PrintDialog.NUpChecking"))
 }else if ready&&limit<=1{status=a.uiText(uiMessage("win32.PrintDialog.MultipleCopiesCannotBeSetHere"))}
 if getText(c.status)!=status{setText(c.status,status)}
 duplexStatus:=""
 switch{
 case pending:duplexStatus=a.uiText(uiMessage("win32.PrintDialog.ApplyOrRevertTheCopyCount"))
 case d.nupPending.results!=nil:duplexStatus=a.uiText(uiMessage("win32.PrintDialog.NUpChecking"))
 case q.err!=nil:duplexStatus=a.uiText(uiMessage("win32.PrintDialog.CannotReadCapabilitiesUsePrinterProperties"))
 case q.loading():duplexStatus=a.uiText(uiMessage("win32.PrintDialog.LoadingPrinterCapabilities"))
 case ready&&duplexState!=printDriverAvailable:
  duplexStatus=a.uiText(printDriverStateMessage(duplexState))
 }
 if ready{
  raw:=q.capabilities.diagnostics
  if duplexStatus!=""{duplexStatus+="\r\n"}
  duplexStatus+=fmt.Sprintf("DC_DUPLEX=%d · DC_FIELDS=%08X",raw.duplex,raw.fields)
 }
 if getText(c.duplexStatus)!=duplexStatus{setText(c.duplexStatus,duplexStatus)}
}
func printCopiesPending(d *printPreviewDialog)bool{return d.setup&&d.copyControls.ready&&d.copyControls.dirty}
func (a *app) handlePrintCopyCommand(d *printPreviewDialog,id int,code uintptr)bool{
 c:=&d.copyControls
 if !c.ready{return false}
 switch{
 case (id==previewPrintCopiesUp||id==previewPrintCopiesDown)&&code==0:
  if d.opening||d.session==nil||!d.capabilityQueue.ready{return true}
  limit:=printCopyLimit(d.printerMode,d.capabilityQueue.capabilities)
  actual,_:=printerModeValue(d.printerMode,printerFieldCopies)
  step:=1;if id==previewPrintCopiesDown{step=-1}
  if value,ok:=stepPrintCopies(getText(c.edit),actual,limit,step);ok{setText(c.edit,strconv.Itoa(value))}
  return true
 case id==previewPrintCopies&&code==0x0300:
  if c.updating{return true}
  c.dirty=true;a.refreshPrintPreview(d);return true
 case id==previewPrintRevertCopies&&code==0:
  c.dirty=false;a.refreshPrintPreview(d);return true
 case id==previewPrintApplyCopies&&code==0:
  if !d.capabilityQueue.ready||d.session==nil||d.nupDriverLocked()&&!d.nupModeChangeBaseAvailable(){return true}
  value,ok:=parsePrintCopies(getText(c.edit),printCopyLimit(d.printerMode,d.capabilityQueue.capabilities))
  if !ok{return true}
  // Consume the validated draft only at Apply. The confirmed value is
  // displayed while the worker runs; pending blocks submission.
  c.dirty=false
  a.applyPrintModeField(d,printerFieldCopies,value)
  a.refreshPrintPreview(d);return true
 case id==previewPrintCollate&&code==0:
  if !d.capabilityQueue.ready||printCopiesPending(d)||!printCollateAvailable(d.printerMode,d.capabilityQueue.capabilities){a.refreshPrintPreview(d);return true}
  value:=0
  if !printerModeMatches(d.printerMode,printerFieldCollate,1){value=1}
  a.applyPrintModeField(d,printerFieldCollate,value);return true
 case id>=previewPrintSimplex&&id<=previewPrintShortEdge&&code==0:
  if !printCopiesPending(d)&&printDriverFeatureWritable(d.printerMode,d.capabilityQueue.capabilities,printerFieldDuplex,id-previewPrintSimplex+1){a.applyPrintModeField(d,printerFieldDuplex,id-previewPrintSimplex+1)}
  return true
 }
 return false
}
func (a *app) drawPrintDuplexButton(d *printPreviewDialog,item *buttonDraw)bool{
 c:=&d.copyControls
 index:=int(item.controlID)-previewPrintSimplex
 if index<0||index>=len(c.duplex)||item.handle==0||item.handle!=c.duplex[index]{return false}
 selected:=d.session!=nil&&printerModeMatches(d.printerMode,printerFieldDuplex,index+1)
 disabled:=printChoiceDisabled(item)
 hovered:=!disabled&&(c.hover==item.handle||item.state&1!=0)
 style:=printChoiceStyle(uiColors,selected,disabled,hovered)
 fill,edge,ink:=style.fill,style.edge,style.ink
 accent:=selectionColor;if disabled{accent=mutedColor}
 b:=item.bounds
 fillColor(item.dc,b,panelColor)
 rounded(item.dc,b,a.scale(6),fill,edge)
 landscape:=printerModeMatches(d.printerMode,printerFieldOrientation,2)
 if _,known:=printerModeValue(d.printerMode,printerFieldOrientation);!known&&d.session!=nil{m:=d.session.metrics;landscape=float64(m.paperW)/float64(m.dpiX)>float64(m.paperH)/float64(m.dpiY)}
 symbol:=printPictogramDuplexSymbol(landscape,index+1)
 label:=b
 if int(b.bottom-b.top)>=a.scale(90){
  w:=min(a.scale(76),int(b.right-b.left)-a.scale(10));height:=a.scale(65)
  if w>0{drawPrintPictogramState(item.dc,symbol,int(b.left+b.right)/2-w/2,int(b.top)+a.scale(4),w,height,ink,accent,fill,disabled)}
  label.top+=int32(a.scale(70))
 }else{
  w,height:=a.scale(52),a.scale(46)
  drawPrintPictogramState(item.dc,symbol,int(b.left)+a.scale(5),int(b.top+b.bottom)/2-height/2,w,height,ink,accent,fill,disabled)
  label.left+=int32(a.scale(64))
 }
 // DrawText wrapping is intentional for the compact three-column cells.
 label.bottom-=int32(a.scale(4))
 drawText(item.dc,getText(item.handle),label,a.normalFont,ink,1|0x10)
 if item.state&16!=0&&!disabled{a.drawFocus(item.dc,b)}
 return true
}
