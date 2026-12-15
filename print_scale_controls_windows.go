package main

import (
 "fmt"
 "syscall"
 "unsafe"
)

const (
 previewPrintScaleFit=34
 previewPrintScaleActual=35
 previewPrintScaleCustom=36
 previewPrintScalePercent=37
 previewPrintScaleUp=53
 previewPrintScaleDown=54
)
type printScaleControls struct {
 buttons [3]uintptr // indexed by printScaleMode
 label,percent,percentEdit,status,up,down uintptr
 updating bool
 lastValidPercent float64
 compactDelta,fullHeight,statusTop int
 downstream []printScaleChildPosition
 layoutReady,expanded bool
 hover uintptr
 ready bool
}
func (a *app) buildPrintScaleControls(d *printPreviewDialog,top,width int)(int,bool){
 c:=&d.scaleControls
 a.label(a.uiText(uiMessage("win32.PrintDialog.LayoutAndScale")),12,top,width,true)
 top+=26
 labels:=[3]string{a.uiText(uiMessage("win32.PrintDialog.Fit")),"100 %",a.uiText(uiMessage("ui.vlastni.7d9a55ddf0"))}
 // Keep the approved three visual choices. Narrow panels use full-width
 // rows so the label is not clipped by the icon or the next choice.
 horizontal:=width>=264
 for _,mode:=range []printScaleMode{printScaleActual,printScaleFit,printScaleCustom}{
  order:=0
  if mode==printScaleFit{order=1}else if mode==printScaleCustom{order=2}
  x,y,w,height:=12,top,width,44
  if horizontal{
   cell:=(width-12)/3
   x=12+order*(cell+6);w=cell;height=74
   if order==2{w=12+width-x}
  }else{y+=order*50}
  c.buttons[mode]=a.add("BUTTON",labels[mode],previewPrintScaleFit+int(mode),x,y,w,height,wsTabstop|bsOwnerDraw,0,a.normalFont)
  if c.buttons[mode]==0{return top,false}
  comctl32.NewProc("SetWindowSubclass").Call(c.buttons[mode],printScaleButtonSubclass,1,0)
 }
 if horizontal{top+=82}else{top+=150}
 c.label=a.label(a.uiText(uiMessage("win32.PrintDialog.CustomScale")),12,top,width,true)
 c.compactDelta=a.scale(top+58)-a.scale(top)
 // One native CBS_DROPDOWN with editable text, no duplicate preset field.
 c.percent=a.add("COMBOBOX","",previewPrintScalePercent,12,top+24,width-68,220,(a.printComboStyle() &^ 3)|2,0,a.normalFont)
 c.up=a.add("BUTTON","▲",previewPrintScaleUp,12+width-64,top+24,30,28,wsTabstop|bsOwnerDraw,0,a.normalFont)
 c.down=a.add("BUTTON","▼",previewPrintScaleDown,12+width-30,top+24,30,28,wsTabstop|bsOwnerDraw,0,a.normalFont)
 c.status=a.add("STATIC","",0,12,top+58,width,48,0,0,a.normalFont)
 if c.label==0||c.percent==0||c.status==0||c.up==0||c.down==0{return top,false}
 // COMBOBOXINFO exposes the real edit child for native text/focus and dark theme.
 info:=struct{
  size uint32
  item,button rect
  buttonState uint32
  combo,edit,list uintptr
 }{}
 info.size=uint32(unsafe.Sizeof(info))
 if ok,_,_:=user32.NewProc("GetComboBoxInfo").Call(c.percent,uintptr(unsafe.Pointer(&info)));ok==0||info.edit==0{return top,false}
 c.percentEdit=info.edit
 sendMessage.Call(c.percent,0x0141,16,0) // CB_LIMITTEXT
 for i:=range printScalePresets{
  label,_:=printScalePresetText(i+1,a.uiLocale!=uiEnglish)
  idx,_,_:=sendMessage.Call(c.percent,0x0143,0,uintptr(unsafe.Pointer(wideString(label))))
  if int32(idx)!=int32(i){return top,false}
 }
 c.lastValidPercent=100
 c.setPercentText("100")
 c.ready=true
 a.refreshPrintScaleControls(d)
 return top+112,true
}
var printScaleButtonSubclass=syscall.NewCallback(func(hwnd uintptr,msg uint32,wParam,lParam,id,data uintptr)uintptr{
 if d:=activePrintPreview;d!=nil{
  c:=&d.scaleControls
  switch msg{
  case 0x0200:
   if c.hover!=hwnd&&trackMouseLeave(hwnd){old:=c.hover;c.hover=hwnd;if old!=0{invalidate(old)};invalidate(hwnd)}
  case 0x02a3,0x0082:
   if c.hover==hwnd{c.hover=0;invalidate(hwnd)}
  }
 }
 r,_,_:=defSubclass.Call(hwnd,uintptr(msg),wParam,lParam);return r
})
func (a *app) drawPrintScaleButton(d *printPreviewDialog,item *buttonDraw)bool{
 c:=&d.scaleControls
 mode:=printScaleMode(int(item.controlID)-previewPrintScaleFit)
 if mode<printScaleFit||mode>printScaleCustom||item.handle==0||c.buttons[mode]!=item.handle{return false}
 disabled:=printChoiceDisabled(item)
 selected:=d.scaleSettings.mode==mode
 hovered:=!disabled&&(c.hover==item.handle||item.state&1!=0)
 style:=printChoiceStyle(uiColors,selected,disabled,hovered)
 fill,edge,ink:=style.fill,style.edge,style.ink
 b:=item.bounds
 fillColor(item.dc,b,panelColor)
 rounded(item.dc,b,a.scale(6),fill,edge)
 size:=a.scale(28)
 label:=b
 x,y:=int(b.left+b.right)/2-size/2,int(b.top)+a.scale(8)
 if int(b.bottom-b.top)<a.scale(60){
  x,y=int(b.left)+a.scale(10),int(b.top+b.bottom)/2-size/2
  label.left+=int32(a.scale(45))
 }else{label.top+=int32(a.scale(40))}
 label.bottom-=int32(a.scale(4))
 switch mode{
 case printScaleActual:drawUIIcon(item.dc,"i-zoom_1_1",x,y,size,ink,fill)
 case printScaleFit:drawUIIcon(item.dc,"i-fit_page",x,y,size,ink,fill)
 case printScaleCustom:drawPrintPictogramState(item.dc,"i-print_scale_custom",x,y,size,size,ink,selectionColor,fill,disabled)
 }
 drawText(item.dc,getText(item.handle),label,a.normalFont,ink,1|0x8000)
 if item.state&16!=0&&!disabled{a.drawFocus(item.dc,b)}
 return true
}
func (a *app) refreshPrintScaleControls(d *printPreviewDialog){
 c:=&d.scaleControls
 if !c.ready{return}
 for _,hwnd:=range c.buttons{setEnabled(hwnd,!d.opening);invalidate(hwnd)}
 custom:=d.scaleSettings.mode==printScaleCustom
 showControl(c.label,custom)
 for _,h:=range []uintptr{c.percent,c.up,c.down}{
  showControl(h,custom)
  setEnabled(h,!d.opening&&custom)
 }
 a.relayoutPrintScaleControls(d,custom)
 // The edit owns the draft. Never select a list row during refresh:
 // that would overwrite arbitrary typed text or move the caret.
 status:=""
 if d.scaleSettings.mode==printScaleCustom&&d.scaleSettings.percent==0 {
  status=a.uiText(uiMessage("win32.PrintDialog.EnterAValueFrom1To1000"))
 }else if d.rangeError==errPrintScaleGeometry{
  status=a.uiText(uiMessage("win32.PrintDialog.ThisScaleCannotBeUsedForTheSelectedRange"))
 }else if d.clippedPages>0{
  status=fmt.Sprintf(a.uiText(uiMessage("win32.PrintDialog.ClippingValueOfValuePagesContentOutsideThePrintableArea")),d.clippedPages,d.previewPageCount())
 }
 if getText(c.status)!=status{setText(c.status,status)}
}
func (c *printScaleControls) setPercentText(raw string){
 c.updating=true
 setText(c.percentEdit,raw)
 c.updating=false
}
func (c *printScaleControls) focusPercent(){
 setFocus.Call(c.percentEdit)
 sendMessage.Call(c.percentEdit,0x00b1,0,^uintptr(0)) // EM_SETSEL
}
func (a *app) handlePrintScaleCommand(d *printPreviewDialog,id int,code uintptr)bool{
 c:=&d.scaleControls
 if !c.ready{return false}
 focusPercent:=false
 previous:=d.scaleSettings
 switch{
 case id>=previewPrintScaleFit&&id<=previewPrintScaleCustom&&code==0:
  if d.opening{return true}
  mode:=printScaleMode(id-previewPrintScaleFit)
  if d.pdf.active&&d.nupCount()>1{
   next,n,ok:=printNUpScaleSelection(d.nupCount(),mode,getText(c.percentEdit),c.lastValidPercent)
   if !ok||n!=1{return true}
   d.pdf.layout.perSide=1
   a.restoreConfirmedPrintGapText(d)
   d.scaleSettings=next
   if mode==printScaleCustom{
    c.lastValidPercent=next.percent
    c.setPercentText(localizedPrintScaleValue(next.percent,a.uiLocale!=uiEnglish))
   }
   a.applyPrintRange(d)
   if mode==printScaleCustom{c.focusPercent()}
   return true
  }
  if d.nupOriginalMode!=nil{
   if !d.nupScaleChangeAvailable(){return true}
   next,n,ok:=printNUpScaleSelection(d.nupCount(),mode,getText(c.percentEdit),c.lastValidPercent)
   if !ok{d.nupErr=errPrintScaleValue;a.refreshPrintPreview(d);return true}
   if n>1{return true} // Fit already applies to each cell.
   d.opening=true
   d.nupErr=a.exitPrintNUpForScale(d,next)
   d.opening=false
   if d.nupErr==nil&&mode==printScaleCustom{
    c.lastValidPercent=next.percent
    c.setPercentText(localizedPrintScaleValue(next.percent,a.uiLocale!=uiEnglish))
   }
   a.refreshPrintPreview(d)
   if d.nupErr==nil&&mode==printScaleCustom{c.focusPercent()}
   return true
  }
  if previous.mode==mode{
   if mode==printScaleCustom{c.focusPercent()}
   return true
  }
  d.scaleSettings.mode=mode
  focusPercent=mode==printScaleCustom
 case (id==previewPrintScaleUp||id==previewPrintScaleDown)&&code==0:
  if previous.mode!=printScaleCustom||d.opening{return true}
  step:=1;if id==previewPrintScaleDown{step=-1}
  c.setPercentText(localizedPrintScaleStep(getText(c.percentEdit),step,a.uiLocale!=uiEnglish))
 case id==previewPrintScalePercent:
  if c.updating||previous.mode!=printScaleCustom||d.opening{return true}
  switch code{
  case 1: // CBN_SELCHANGE can precede the native edit update.
   i,_,_:=sendMessage.Call(c.percent,0x0147,0,0)
   if raw,ok:=printScalePresetText(int(int32(i))+1,a.uiLocale!=uiEnglish);ok{c.setPercentText(raw)}else{return true}
  case 5: // CBN_EDITCHANGE
  case 8,9,10: // CLOSEUP / SELENDOK / SELENDCANCEL: read final native text.
  default:return true
  }
 default:return false
 }
 if d.scaleSettings.mode==printScaleCustom{
  d.scaleSettings.percent=printScaleDraftValue(getText(c.percentEdit))
  if d.scaleSettings.percent!=0{c.lastValidPercent=d.scaleSettings.percent}
 }
 // Native combo notifications can repeat for one gesture; do not
 // invalidate the raster or re-enter the planner if nothing changed.
 if previous!=d.scaleSettings{a.applyPrintRange(d)}
 if focusPercent{c.focusPercent()}
 return true
}
