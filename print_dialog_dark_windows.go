package main

import (
 "syscall"
 "unsafe"
)

const printRangeCue="1–5, 8, 12–16"

// Keep native ComboBox input and string storage. Only dark-mode item
// painting is owned by this temporary dialog; no workspace registration.
func (a *app) printComboStyle()uintptr{
 style:=uintptr(wsTabstop|0x0003|0x00200000)
 if a.uiTheme.Mode=="dark"{style|=0x0010|0x0200} // CBS_OWNERDRAWFIXED | CBS_HASSTRINGS
 return style
}
func isPrintComboID(id uint32)bool{
 switch id{case previewPrintPrinter,previewPrintParity,previewPrintPaper,previewPrintSource,previewPrintResolution,previewPrintScalePercent:return true}
 return false
}
func (a *app) measurePrintCombo(param uintptr)bool{
 if a.uiTheme.Mode!="dark"||param==0{return false}
 m:=(*menuMeasure)(unsafe.Pointer(param))
 if m.controlType!=3||!isPrintComboID(m.controlID){return false}
 m.height=uint32(a.scale(22))
 return true
}
func printComboItemText(hwnd uintptr,index uint32)string{
 if index==^uint32(0){return ""}
 n,_,_:=sendMessage.Call(hwnd,0x0149,uintptr(index),0) // CB_GETLBTEXTLEN
 if int32(n)<0||n>32767{return ""}
 buf:=make([]uint16,int(n)+1)
 r,_,_:=sendMessage.Call(hwnd,0x0148,uintptr(index),uintptr(unsafe.Pointer(&buf[0])))
 if int32(r)<0{return ""}
 return syscall.UTF16ToString(buf)
}
func (a *app) drawPrintCombo(item *buttonDraw)bool{
 if a.uiTheme.Mode!="dark"||item.controlType!=3||!isPrintComboID(item.controlID){return false}
 enabled,_,_:=user32.NewProc("IsWindowEnabled").Call(item.handle)
 disabled:=enabled==0||item.state&4!=0
 closed:=item.state&0x1000!=0 // ODS_COMBOBOXEDIT
 s:=printDialogFieldStyle(uiColors,true,disabled,!closed&&item.state&1!=0)
 fillColor(item.dc,item.bounds,s.fill)
 b:=item.bounds;b.left+=int32(a.scale(4));b.right-=int32(a.scale(3))
 if b.right>b.left{drawText(item.dc,printComboItemText(item.handle,item.itemID),b,a.normalFont,s.ink,0x8000)}
 if item.state&16!=0&&!disabled{a.drawFocus(item.dc,item.bounds)}
 return true
}

func (d *printPreviewDialog) isPrintEdit(hwnd uintptr)bool{
 return hwnd!=0&&(hwnd==d.rangeEdit||hwnd==d.scaleControls.percentEdit||hwnd==d.copyControls.edit||hwnd==d.nupControls.gapEdit[0]||hwnd==d.nupControls.gapEdit[1])
}
func (a *app) printNativeFieldColor(d *printPreviewDialog,msg uint32,dc,hwnd uintptr)(uintptr,bool){
 if a.uiTheme.Mode!="dark"{return 0,false}
 if msg!=wmCtlColorList&&msg!=wmCtlColorEdit&&!d.isPrintEdit(hwnd){return 0,false}
 enabled,_,_:=user32.NewProc("IsWindowEnabled").Call(hwnd)
 s:=printDialogFieldStyle(uiColors,true,enabled==0,false)
 gdiTextColor.Call(dc,s.ink.win())
 gdiBkColor.Call(dc,s.fill.win())
 gdiBkMode.Call(dc,2)
 return a.inputBrush,true
}

// Native auto-radio/check buttons retain the actual HWND, text, checked
// state, click, tab and arrow navigation, accessibility and notifications.
// Only paint is replaced in the dark theme where themed labels ignore
// WM_CTLCOLORBTN. No synthetic command or manual toggle is generated.
func (d *printPreviewDialog) printToggleKind(hwnd uintptr)(radio,ok bool){
 if hwnd==0{return false,false}
 for _,h:=range d.scopeButtons{if hwnd==h{return true,true}}
 return false,hwnd==d.copyControls.collate||hwnd==d.contentControls.forms||hwnd==d.contentControls.notes||hwnd==d.nupControls.gapLink
}
func (a *app) paintPrintToggle(hwnd,dc uintptr,radio bool){
 var b rect
 getClientRect.Call(hwnd,uintptr(unsafe.Pointer(&b)))
 enabled,_,_:=user32.NewProc("IsWindowEnabled").Call(hwnd)
 checked,_,_:=sendMessage.Call(hwnd,0x00f0,0,0) // BM_GETCHECK
 focus,_,_:=user32.NewProc("GetFocus").Call()
 s:=printDialogFieldStyle(uiColors,false,enabled==0,false)
 fillColor(dc,b,s.fill)
 size:=int32(a.scale(16));y:=b.top+(b.bottom-b.top-size)/2
 mark:=rect{b.left+int32(a.scale(1)),y,b.left+int32(a.scale(1))+size,y+size}
 edge:=s.ink
 if checked!=0&&enabled!=0{edge=uiColors["accent"]}
 if focus==hwnd&&enabled!=0{edge=uiColors["focus"]}
 radius:=a.scale(4)
 if radio{radius=int(size)}
 rounded(dc,mark,radius,inputColor,edge)
 if checked!=0{
  if radio{inset:=max(int32(2),size/4);dot:=rect{mark.left+inset,mark.top+inset,mark.right-inset,mark.bottom-inset};rounded(dc,dot,int(dot.right-dot.left),edge,edge)}else{drawCheck(dc,mark,edge)}
 }
 b.left+=int32(a.scale(25));b.right-=int32(a.scale(2))
 if b.right>b.left{
  old,_,_:=gdiSelect.Call(dc,a.normalFont)
  gdiTextColor.Call(dc,s.ink.win());gdiBkMode.Call(dc,1)
  label:=wideString(getText(hwnd));measure:=b
  winDrawText.Call(dc,uintptr(unsafe.Pointer(label)),^uintptr(0),uintptr(unsafe.Pointer(&measure)),0x0c10) // DT_CALCRECT | DT_NOPREFIX | DT_WORDBREAK
  b.top+=max(int32(0),(b.bottom-b.top-(measure.bottom-measure.top))/2)
  winDrawText.Call(dc,uintptr(unsafe.Pointer(label)),^uintptr(0),uintptr(unsafe.Pointer(&b)),0x0810)
  gdiSelect.Call(dc,old)
 }
 if focus==hwnd&&enabled!=0{getClientRect.Call(hwnd,uintptr(unsafe.Pointer(&b)));a.drawFocus(dc,b)}
}
func printEditOverlay(d *printPreviewDialog,hwnd uintptr)(string,bool){
 enabled,_,_:=user32.NewProc("IsWindowEnabled").Call(hwnd)
 value:=getText(hwnd)
 if enabled==0{if value==""&&hwnd==d.rangeEdit{value=printRangeCue};return value,true}
 focus,_,_:=user32.NewProc("GetFocus").Call()
 if hwnd==d.rangeEdit&&value==""&&focus!=hwnd{return printRangeCue,true}
 return "",false
}
func (a *app) paintPrintEditOverlay(hwnd,dc uintptr,label string){
 var b rect
 getClientRect.Call(hwnd,uintptr(unsafe.Pointer(&b)))
 s:=printDialogFieldStyle(uiColors,true,true,false)
 fillColor(dc,b,s.fill)
 margins,_,_:=sendMessage.Call(hwnd,0x00d4,0,0) // EM_GETMARGINS
 b.left+=int32(uint16(margins));b.right-=int32(uint16(margins>>16))
 if b.right>b.left{drawText(dc,label,b,a.normalFont,s.ink,0x8000)}
}
var printDarkControlSubclass uintptr
func init(){printDarkControlSubclass=syscall.NewCallback(printDarkControlProc)}
func printDarkControlProc(hwnd uintptr,msg uint32,wParam,lParam,id,data uintptr)uintptr{
 d:=activePrintPreview
 if d!=nil{
  radio,toggle:=d.printToggleKind(hwnd)
  edit:=d.isPrintEdit(hwnd)
  label,overlay:="",false
  if edit&&(msg==wmPaint||msg==wmEraseBkgnd||msg==0x0318){label,overlay=printEditOverlay(d,hwnd)}
  if toggle||overlay{
   if msg==wmEraseBkgnd{return 1}
   if msg==wmPaint||msg==0x0318{ // WM_PRINTCLIENT
    dc:=wParam
    var pi paintInfo
    if msg==wmPaint{dc,_,_=user32.NewProc("BeginPaint").Call(hwnd,uintptr(unsafe.Pointer(&pi)))}
    if dc!=0{if toggle{window.paintPrintToggle(hwnd,dc,radio)}else{window.paintPrintEditOverlay(hwnd,dc,label)}}
    if msg==wmPaint{user32.NewProc("EndPaint").Call(hwnd,uintptr(unsafe.Pointer(&pi)))}
    return 0
   }
  }
  r,_,_:=defSubclass.Call(hwnd,uintptr(msg),wParam,lParam)
  switch msg{
  case 0x0082:comctl32.NewProc("RemoveWindowSubclass").Call(hwnd,printDarkControlSubclass,id)
  case 0x0007,0x0008,0x000a,0x000c,0x00f1,0x00f3,0x0201,0x0202,0x0100,0x0101,0x0102,0x0302,0x0303,0x0304,0x0300:
   if toggle||edit{invalidate(hwnd)}
  }
  return r
 }
 r,_,_:=defSubclass.Call(hwnd,uintptr(msg),wParam,lParam);return r
}
func (a *app) installPrintDarkControls(d *printPreviewDialog)bool{
 if a.uiTheme.Mode!="dark"{return true}
 handles:=[]uintptr{d.copyControls.collate,d.contentControls.forms,d.contentControls.notes,d.rangeEdit,d.scaleControls.percentEdit,d.copyControls.edit}
 handles=append(handles,d.scopeButtons[:]...)
 handles=append(handles,d.nupControls.gapEdit[:]...)
 handles=append(handles,d.nupControls.gapLink)
 for _,h:=range handles{
  if h==0{continue}
  ok,_,_:=comctl32.NewProc("SetWindowSubclass").Call(h,printDarkControlSubclass,178,0)
  if ok==0{return false}
  invalidate(h)
 }
 // Disable visual theming on these native combos, so their list background
 // honors WM_CTLCOLORLISTBOX. Native frame/arrow remains OS-controlled.
 empty:=wideString("")
 theme:=syscall.NewLazyDLL("uxtheme.dll").NewProc("SetWindowTheme")
 for _,h:=range []uintptr{d.printerCombo,d.parityCombo,d.paperControls.paper,d.paperControls.source,d.colorControls.resolution,d.scaleControls.percent}{
  if h==0{continue}
  theme.Call(h,uintptr(unsafe.Pointer(empty)),uintptr(unsafe.Pointer(empty)))
  // Apply item heights explicitly as some drivers/Windows versions
  // create the owner-draw combo before the parent can measure it.
  sendMessage.Call(h,0x0153,^uintptr(0),uintptr(a.scale(20))) // CB_SETITEMHEIGHT selection
  sendMessage.Call(h,0x0153,0,uintptr(a.scale(22)))
  invalidate(h)
 }
 return true
}
