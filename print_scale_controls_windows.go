package main

import (
 "fmt"
 "syscall"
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
 label,percent,status,up,down uintptr
 compactDelta,fullHeight int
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
 c.percent=a.add("EDIT","100",previewPrintScalePercent,12,top+24,width-68,28,wsTabstop|esAutoHscroll,wsExEdge,a.normalFont)
 c.up=a.add("BUTTON","▲",previewPrintScaleUp,12+width-64,top+24,30,28,wsTabstop|bsOwnerDraw,0,a.normalFont)
 c.down=a.add("BUTTON","▼",previewPrintScaleDown,12+width-30,top+24,30,28,wsTabstop|bsOwnerDraw,0,a.normalFont)
 c.status=a.add("STATIC","",0,12,top+58,width,48,0,0,a.normalFont)
 if c.label==0||c.percent==0||c.status==0||c.up==0||c.down==0{return top,false}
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
 disabled:=item.state&4!=0
 selected:=d.scaleSettings.mode==mode
 hovered:=!disabled&&(c.hover==item.handle||item.state&1!=0)
 fill,edge,ink:=uiColors["control"],divider,textColor
 if selected{fill,edge=uiColors["selected"],selectionColor}else if hovered{fill=uiColors["hover"]}
 if disabled{ink=mutedColor;if !selected{fill=panelColor}}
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
 case printScaleCustom:drawPrintPictogram(item.dc,"i-print_scale_custom",x,y,size,size,ink,selectionColor,fill)
 }
 drawText(item.dc,getText(item.handle),label,a.normalFont,ink,1|0x8000)
 if item.state&16!=0{a.drawFocus(item.dc,b)}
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
 status:=""
 if d.scaleSettings.mode==printScaleCustom&&d.scaleSettings.percent==0 {
  status=a.uiText(uiMessage("win32.PrintDialog.EnterAValueFrom1To1000"))
 }else if d.rangeError==errPrintScaleGeometry{
  status=a.uiText(uiMessage("win32.PrintDialog.ThisScaleCannotBeUsedForTheSelectedRange"))
 }else if d.clippedPages>0{
  status=fmt.Sprintf(a.uiText(uiMessage("win32.PrintDialog.ClippingValueOfValuePagesContentOutsideThePrintableArea")),d.clippedPages,len(d.session.pages))
 }
 if getText(c.status)!=status{setText(c.status,status)}
}
func (a *app) handlePrintScaleCommand(d *printPreviewDialog,id int,code uintptr)bool{
 c:=&d.scaleControls
 if !c.ready{return false}
 focusPercent:=false
 switch{
 case id>=previewPrintScaleFit&&id<=previewPrintScaleCustom&&code==0:
  mode:=printScaleMode(id-previewPrintScaleFit)
  if d.scaleSettings.mode==mode{
   if mode==printScaleCustom{setFocus.Call(c.percent);sendMessage.Call(c.percent,0x00b1,0,^uintptr(0))}
   return true
  }
  d.scaleSettings.mode=mode
  focusPercent=mode==printScaleCustom
 case (id==previewPrintScaleUp||id==previewPrintScaleDown)&&code==0:
  if d.scaleSettings.mode!=printScaleCustom||d.opening{return true}
  step:=1;if id==previewPrintScaleDown{step=-1}
  setText(c.percent,stepPrintScalePercent(getText(c.percent),step))
  return true
 case id==previewPrintScalePercent&&code==0x0300:
  if d.scaleSettings.mode!=printScaleCustom{return true}
 default:return false
 }
 if d.scaleSettings.mode==printScaleCustom{
  value,err:=parsePrintScalePercent(getText(c.percent))
  if err!=nil{value=0}
  d.scaleSettings.percent=value
 }
 a.applyPrintRange(d)
 if focusPercent{setFocus.Call(c.percent);sendMessage.Call(c.percent,0x00b1,0,^uintptr(0))}
 return true
}
