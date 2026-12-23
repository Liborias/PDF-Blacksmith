//go:build windows && amd64

package main

import (
 "strconv"
 "syscall"
)

const previewPrintNUpFirst=58

type printNUpControls struct{
 buttons [6]uintptr
 status,hover uintptr
 gapEdit,gapUp,gapDown [2]uintptr
 gapLink,gapReset,gapStatus uintptr
 gaps printNUpGaps
 gapInvalid,gapUpdating,linked bool
 ready bool
}
func (d *printPreviewDialog) nupCount()int{
 if d.pdf.active{return d.pdf.layout.perSide}
 if d.session==nil{return 1}
 return d.session.sidePlan.columns*d.session.sidePlan.rows
}
func (d *printPreviewDialog) nupDriverLocked()bool{
 return d.nupPending.results!=nil||d.nupOriginalMode!=nil
}

// Verified compatible mode changes preserve the active grid. An explicit
// incompatible scale instead leaves N-up through a verified one-up DC.
func (d *printPreviewDialog) printNUpLockedCommand(id int)bool{
 if d.nupScaleChangeAvailable(){
  switch id{case previewPrintScaleFit,previewPrintScaleActual,previewPrintScaleCustom,previewPrintProperties:return false}
 }
 // Revert must never be stranded by an invalid range or capability error.
 if d.nupOriginalMode!=nil&&d.nupPending.results==nil&&id==previewPrintRevertCopies&&printCopiesPending(d){return false}
 if d.nupModeChangeBaseAvailable(){
  switch id{
  case previewPrintCopies,previewPrintCopiesUp,previewPrintCopiesDown,previewPrintApplyCopies:return false
  }
 }
 if d.nupModeChangeAvailable(){
  switch id{
  case previewPrintPaper,previewPrintSource,previewPrintPortrait,previewPrintLandscape,previewPrintColor,previewPrintMono,previewPrintResolution,previewPrintSimplex,previewPrintLongEdge,previewPrintShortEdge,previewPrintCollate:return false
  }
 }
 switch id{
 case previewPrintProperties,previewPrintPaper,previewPrintSource,previewPrintPortrait,previewPrintLandscape,
 previewPrintScaleFit,previewPrintScaleActual,previewPrintScaleCustom,previewPrintScalePercent,previewPrintScaleUp,previewPrintScaleDown,
 previewPrintCopies,previewPrintApplyCopies,previewPrintRevertCopies,previewPrintCopiesUp,previewPrintCopiesDown,previewPrintCollate,previewPrintSimplex,previewPrintLongEdge,previewPrintShortEdge,
 previewPrintColor,previewPrintMono,previewPrintResolution:return true
 }
 return false
}
func (a *app) buildPrintNUpControls(d *printPreviewDialog,top,width int)(int,bool){
 c:=&d.nupControls
 a.label(a.uiText(uiMessage("win32.PrintDialog.NUpHeading")),12,top,width,true)
 top+=32
 for i,n:=range printNUpChoices{
  col,row:=i%3,i/3
  cell:=(width-12)/3
  x:=12+col*(cell+6)
  w:=cell
  if col==2{w=12+width-x}
  c.buttons[i]=a.add("BUTTON",strconv.Itoa(n),previewPrintNUpFirst+i,x,top+row*80,w,74,wsTabstop|bsOwnerDraw,0,a.normalFont)
  if c.buttons[i]==0{return top,false}
  comctl32.NewProc("SetWindowSubclass").Call(c.buttons[i],printNUpButtonSubclass,1,0)
 }
 c.status=a.add("STATIC","",0,12,top+164,width,96,0,0,a.normalFont)
 c.ready=c.status!=0
 if !c.ready{return top,false}
 return a.buildPrintNUpGapControls(d,top+268,width)
}
var printNUpButtonSubclass=syscall.NewCallback(func(hwnd uintptr,msg uint32,wParam,lParam,id,data uintptr)uintptr{
 if d:=activePrintPreview;d!=nil{
  c:=&d.nupControls
  switch msg{
  case 0x0200:
   if c.hover!=hwnd&&trackMouseLeave(hwnd){old:=c.hover;c.hover=hwnd;if old!=0{invalidate(old)};invalidate(hwnd)}
  case 0x02a3,0x0082:
   if c.hover==hwnd{c.hover=0;invalidate(hwnd)}
  }
 }
 r,_,_:=defSubclass.Call(hwnd,uintptr(msg),wParam,lParam);return r
})
func (a *app) drawPrintNUpButton(d *printPreviewDialog,item *buttonDraw)bool{
 c:=&d.nupControls
 i:=int(item.controlID)-previewPrintNUpFirst
 if i<0||i>=len(c.buttons)||item.handle==0||c.buttons[i]!=item.handle{return false}
 n:=printNUpChoices[i]
 disabled:=printChoiceDisabled(item)
 selected:=d.nupCount()==n
 style:=printChoiceStyle(uiColors,selected,disabled,!disabled&&(c.hover==item.handle||item.state&1!=0))
 fill,edge,ink:=style.fill,style.edge,style.ink
 b:=item.bounds
 fillColor(item.dc,b,panelColor)
 rounded(item.dc,b,a.scale(6),fill,edge)
 landscape:=false
 if d.pdf.active{landscape=d.pdf.layout.landscape}
 if d.session!=nil{m:=d.session.metrics;landscape=float64(m.paperW)/float64(m.dpiX)>float64(m.paperH)/float64(m.dpiY)}
 cols,rows,ok:=printNUpIconGrid(n,landscape)
 if ok{
  w,h:=a.scale(34),a.scale(42)
  if landscape{w,h=h,w}
  w=min(w,int(b.right-b.left)-a.scale(10))
  x,y:=int(b.left+b.right)/2-w/2,int(b.top)+a.scale(6)
  stroke:=max(1,a.scale(1))
  frame:=func(l,t,r,b int,col paletteColor){
   if r-l<=2*stroke||b-t<=2*stroke{return}
   fillColor(item.dc,rect{int32(l),int32(t),int32(r),int32(b)},col)
   fillColor(item.dc,rect{int32(l+stroke),int32(t+stroke),int32(r-stroke),int32(b-stroke)},fill)
  }
  frame(x,y,x+w,y+h,ink)
  pad:=max(2,a.scale(3))
  iw,ih:=w-2*pad,h-2*pad
  for k:=0;k<n;k++{
   l,t:=x+pad+(k%cols)*iw/cols,y+pad+(k/cols)*ih/rows
   r,bottom:=x+pad+(k%cols+1)*iw/cols,y+pad+(k/cols+1)*ih/rows
   frame(l,t,r-stroke,bottom-stroke,ink)
  }
 }
 label:=b;label.top+=int32(a.scale(50));label.bottom-=int32(a.scale(4))
 drawText(item.dc,getText(item.handle),label,a.normalFont,ink,1|0x8000)
 if item.state&16!=0&&!disabled{a.drawFocus(item.dc,b)}
 return true
}
func (a *app) refreshPrintNUpControls(d *printPreviewDialog){
 c:=&d.nupControls
 if !c.ready{return}
 if d.pdf.active{
  for i,h:=range c.buttons{setEnabled(h,!d.opening&&(i==0||!c.gapInvalid));invalidate(h)}
  status:=a.uiText("win32.PrintPDF.GridHelp")
  if getText(c.status)!=status{setText(c.status,status)}
  a.refreshPrintNUpGapControls(d)
  return
 }
 active,pending:=d.nupOriginalMode!=nil,d.nupPending.results!=nil
 q:=&d.capabilityQueue
 available:=d.session!=nil&&!d.opening&&!pending&&d.rangeError==nil&&!printCopiesPending(d)&&!c.gapInvalid&&(active||q.ready&&q.capabilities.nupModeSupported)
 for i,h:=range c.buttons{
  setEnabled(h,!d.opening&&d.session!=nil&&!printCopiesPending(d)&&(i==0||available))
  invalidate(h)
 }
 if d.nupDriverLocked(){
  for _,h:=range []uintptr{d.scaleControls.percent,d.scaleControls.up,d.scaleControls.down}{setEnabled(h,false)}
  if !d.nupModeChangeBaseAvailable(){
   for _,h:=range []uintptr{d.copyControls.edit,d.copyControls.up,d.copyControls.down,d.copyControls.apply,d.copyControls.collate}{setEnabled(h,false)}
  }
  if d.nupPending.results!=nil{setEnabled(d.copyControls.revert,false)}
  if !d.nupModeChangeAvailable(){setEnabled(d.copyControls.collate,false)}
  if !d.nupModeChangeAvailable(){
   for _,h:=range []uintptr{d.paperControls.paper,d.paperControls.source,d.paperControls.portrait,d.paperControls.landscape,d.colorControls.color,d.colorControls.mono,d.colorControls.resolution}{setEnabled(h,false)}
   for _,h:=range d.copyControls.duplex{setEnabled(h,false)}
  }
  if !d.nupScaleChangeAvailable(){setEnabled(d.properties,false);for _,h:=range d.scaleControls.buttons{setEnabled(h,false);invalidate(h)}}
 }
 status:=""
 switch{
 case pending:status=a.uiText(uiMessage("win32.PrintDialog.NUpChecking"))
 case d.nupErr!=nil:status=a.uiText(uiMessage("win32.PrintDialog.NUpRejected"))
 case active:status=a.uiText(uiMessage("win32.PrintDialog.NUpActivePreview"))
 case q.ready&&!q.capabilities.nupModeSupported:status=a.uiText(uiMessage("win32.PrintDialog.NUpUnavailable"))
 default:status=a.uiText(uiMessage("win32.PrintDialog.NUpHelp"))
 }
 if getText(c.status)!=status{setText(c.status,status)}
 a.refreshPrintNUpGapControls(d)
}
func (a *app) handlePrintNUpCommand(d *printPreviewDialog,id int,code uintptr)bool{
 i:=id-previewPrintNUpFirst
 if !d.nupControls.ready||i<0||i>=len(printNUpChoices)||code!=0{return false}
 n:=printNUpChoices[i]
 if d.pdf.active{a.setPrintPDFGrid(d,n);return true}
 if d.session==nil||d.opening||printCopiesPending(d)||d.nupControls.gapInvalid&&n!=1{return true}
 d.nupErr=nil
 if n==1{
  if d.nupPending.results!=nil{d.nupPending=printNUpPending{}}
  if d.nupOriginalMode!=nil{d.nupErr=a.restorePrintOneUp(d)}
  if d.nupErr==nil{a.restoreConfirmedPrintGapText(d)}
 }else if d.nupPending.results==nil&&d.rangeError==nil&&!printCopiesPending(d)&&n!=d.nupCount(){
  if d.nupOriginalMode!=nil{
   d.nupErr=a.changePrintNUpGrid(d,n)
  }else if !d.capabilityQueue.ready||!d.capabilityQueue.capabilities.nupModeSupported||!a.beginPrintNUpSession(d,n){d.nupErr=errPrinterCapability}
 }
 a.refreshPrintPreview(d)
 return true
}
func (a *app) changePrintNUpGrid(d *printPreviewDialog,n int)error{
 s:=d.session
 if !unchanged(s.req.Input,s.original){return errPrinterCapability}
 dims:=make([][2]float64,len(s.pages))
 for i,p:=range s.pages{dims[i]=[2]float64{p.size.width,p.size.height}}
 plan,placements,ok:=planVerifiedPrintNUpWithGaps(s.metrics,dims,d.scaleSettings,n,s.nupProof,effectivePrintNUpGaps(n,d.nupControls.gaps))
 if !ok{return errPrintScaleGeometry}
 s.sidePlan,s.placements=plan,placements
 d.index=0;d.clippedPages=0
 a.updatePrintPreview(d)
 return nil
}
func (a *app) restorePrintOneUp(d *printPreviewDialog)error{
 d.opening=true
 defer func(){d.opening=false}()
 return a.exitPrintNUp(d,d.nupOriginalScale,true)
}

const (
 previewPrintGapX=70
 previewPrintGapY=71
 previewPrintGapXUp=72
 previewPrintGapYUp=73
 previewPrintGapXDown=74
 previewPrintGapYDown=75
 previewPrintGapLink=76
 previewPrintGapReset=77
)
func (a *app) buildPrintNUpGapControls(d *printPreviewDialog,top,width int)(int,bool){
 c:=&d.nupControls
 a.label(a.uiText(uiMessage("win32.PrintDialog.NUpGapHeading")),12,top,width,true)
 top+=26
 for i,key:=range []uiMessage{"win32.PrintDialog.NUpGapX","win32.PrintDialog.NUpGapY"}{
  a.label(a.uiText(key)+" ("+a.measurementUnit.symbol()+")",12,top,width,false)
  c.gapEdit[i]=a.add("EDIT","0",previewPrintGapX+i,12,top+22,width-68,28,wsTabstop|esAutoHscroll,wsExEdge,a.normalFont)
  c.gapUp[i]=a.add("BUTTON","▲",previewPrintGapXUp+i,12+width-64,top+22,30,28,wsTabstop|bsOwnerDraw,0,a.normalFont)
  c.gapDown[i]=a.add("BUTTON","▼",previewPrintGapXDown+i,12+width-30,top+22,30,28,wsTabstop|bsOwnerDraw,0,a.normalFont)
  if c.gapEdit[i]==0||c.gapUp[i]==0||c.gapDown[i]==0{return top,false}
  sendMessage.Call(c.gapEdit[i],0x00c5,16,0) // EM_SETLIMITTEXT
  top+=56
 }
 c.gapLink=a.add("BUTTON",a.uiText(uiMessage("win32.PrintDialog.NUpGapLink")),previewPrintGapLink,12,top,width,26,wsTabstop|bsAutoCheck,0,a.normalFont)
 c.gapReset=a.add("BUTTON",a.uiText(uiMessage("win32.PrintDialog.NUpGapReset")),previewPrintGapReset,12,top+32,width,28,wsTabstop|bsOwnerDraw,0,a.normalFont)
 c.gapStatus=a.add("STATIC","",0,12,top+64,width,64,0,0,a.normalFont)
 c.linked=true
 return top+136,c.gapLink!=0&&c.gapReset!=0&&c.gapStatus!=0
}
func (d *printPreviewDialog) printGapEditable()bool{
 if d.pdf.active{return d.nupControls.ready&&d.nupCount()>1&&!d.opening}
 return d.nupControls.ready&&d.nupOriginalMode!=nil&&d.nupCount()>1&&!d.opening&&d.nupPending.results==nil&&!printCopiesPending(d)&&d.rangeError==nil
}
func (a *app) refreshPrintNUpGapControls(d *printPreviewDialog){
 c:=&d.nupControls
 if c.gapStatus==0{return}
 enabled:=d.printGapEditable()
 for i,h:=range c.gapEdit{setEnabled(h,enabled);setEnabled(c.gapUp[i],enabled);setEnabled(c.gapDown[i],enabled)}
 setEnabled(c.gapLink,enabled)
 canReset:=!d.opening&&d.nupPending.results==nil&&d.nupCount()==1&&(c.gaps!=(printNUpGaps{})||c.gapInvalid)
 setEnabled(c.gapReset,enabled||canReset)
 checked:=uintptr(0);if c.linked{checked=1}
 sendMessage.Call(c.gapLink,0x00f1,checked,0)
 status:=a.uiText(uiMessage("win32.PrintDialog.NUpGapHelp"))
 if c.gapInvalid{status=a.uiText(uiMessage("win32.PrintDialog.NUpGapInvalid"))}
 if d.pdf.active&&d.rangeError==errPrintPDFGaps{status=a.uiText("win32.PrintPDF.Gaps")}
 if d.pdf.active&&c.gapInvalid{status=a.uiText("win32.PrintPDF.GapInput")}
 if d.nupCount()==1{status=a.uiText(uiMessage("win32.PrintDialog.NUpGapInactive"))}
 if getText(c.gapStatus)!=status{setText(c.gapStatus,status)}
}
func (a *app) restoreConfirmedPrintGapText(d *printPreviewDialog){
 c:=&d.nupControls
 c.gapUpdating=true
 setText(c.gapEdit[0],printGapUnitText(c.gaps.xMM,a.measurementUnit,a.uiLocale==uiCzech))
 setText(c.gapEdit[1],printGapUnitText(c.gaps.yMM,a.measurementUnit,a.uiLocale==uiCzech))
 c.gapUpdating=false;c.gapInvalid=false
 if c.gaps.xMM!=c.gaps.yMM{c.linked=false}
}
func (a *app) applyPrintGapDraft(d *printPreviewDialog){
 c:=&d.nupControls
 x,okX:=printGapUnitDraft(getText(c.gapEdit[0]),c.gaps.xMM,a.measurementUnit,a.uiLocale==uiCzech)
 y,okY:=printGapUnitDraft(getText(c.gapEdit[1]),c.gaps.yMM,a.measurementUnit,a.uiLocale==uiCzech)
 if c.linked&&okX&&okY&&getText(c.gapEdit[0])==getText(c.gapEdit[1]){y=x}
 g:=printNUpGaps{x,y}
 if d.pdf.active{
  c.gapInvalid=!okX||!okY||c.linked&&x!=y
  if !c.gapInvalid{c.gaps=g}
  a.applyPrintRange(d)
  return
 }
 c.gapInvalid=true
 if okX&&okY&&(!c.linked||x==y)&&unchanged(d.session.req.Input,d.session.original){
  s:=d.session
  dims:=make([][2]float64,len(s.pages))
  for i,p:=range s.pages{dims[i]=[2]float64{p.size.width,p.size.height}}
  plan,placements,ok:=planVerifiedPrintNUpWithGaps(s.metrics,dims,d.scaleSettings,d.nupCount(),s.nupProof,g)
  if ok{
   c.gapInvalid=false;d.nupErr=nil
   if c.gaps!=g{
    c.gaps=g;s.sidePlan,s.placements=plan,placements
    d.clippedPages=0
    a.updatePrintPreview(d)
    return
   }
  }
 }
 a.refreshPrintPreview(d)
}
func (a *app) handlePrintGapCommand(d *printPreviewDialog,id int,code uintptr)bool{
 if id<previewPrintGapX||id>previewPrintGapReset{return false}
 c:=&d.nupControls
 if c.gapUpdating{return true}
 if id==previewPrintGapReset&&code==0&&d.nupCount()==1&&!d.opening&&d.nupPending.results==nil{
  c.gaps=printNUpGaps{}
  a.restoreConfirmedPrintGapText(d)
  d.nupErr=nil
  a.refreshPrintPreview(d)
  return true
 }
 if !d.printGapEditable(){return true}
 axis:=-1
 switch{
 case id>=previewPrintGapX&&id<=previewPrintGapY&&code==0x0300:
  axis=id-previewPrintGapX
 case id>=previewPrintGapXUp&&id<=previewPrintGapYDown&&code==0:
  axis=(id-previewPrintGapXUp)%2
  step:=1;if id>=previewPrintGapXDown{step=-1}
  confirmed:=c.gaps.xMM;if axis==1{confirmed=c.gaps.yMM}
  c.gapUpdating=true
  setText(c.gapEdit[axis],printGapUnitStep(getText(c.gapEdit[axis]),confirmed,a.measurementUnit,step,a.uiLocale==uiCzech))
  c.gapUpdating=false
 case id==previewPrintGapLink&&code==0:
  c.linked=!c.linked
  if c.linked{axis=0}
 case id==previewPrintGapReset&&code==0:
  c.gapUpdating=true
  for _,h:=range c.gapEdit{setText(h,"0")}
  c.gapUpdating=false
 default:return true
 }
 if c.linked&&axis>=0{
  c.gapUpdating=true
  setText(c.gapEdit[1-axis],getText(c.gapEdit[axis]))
  c.gapUpdating=false
 }
 a.applyPrintGapDraft(d)
 return true
}
