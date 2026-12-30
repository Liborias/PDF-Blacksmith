package main

import (
 "unsafe"
)

// One owner in the existing application pointer dispatcher.
// Enabled for the coordinated review build after step 289 audit;
// real Windows interaction and PDF integrity smoke tests remain required.
const nativeGuideInputReady = true

type nativeGuideGesture struct {
 snap guideSnapSession
 view *documentView
 tab *documentTab
 generation int
 page layoutRulerPage
 drag layoutGuideDrag
 preview layoutGuide
 hasPreview bool
 inspectorRevision uint64 // provisional panel opened in an unchanged dock slot
}
func (a *app) cancelNativeGuide() bool {
 g:=a.guideGesture
 if g.view==nil{return false}
 a.guideGesture=nativeGuideGesture{}
 // A canceled capture still owns the pending left release. The normal
 // finish path clears this guard once it has consumed that release.
 a.layoutAids.guideClickRelease=true
 a.cancelGuideInspectorPreview(g.inspectorRevision)
 g.view.invalidateOverlay(g.view.viewport)
 if capture,_,_:=user32.NewProc("GetCapture").Call();capture==a.window{
  user32.NewProc("ReleaseCapture").Call()
 }
 return true
}
func (a *app) guideOwnerValid(g nativeGuideGesture) bool {
 v:=g.view
 return v!=nil&&g.tab!=nil&&v.rulerTab()==g.tab&&v.generation==g.generation&&v.ready()&&!v.overview&&(!v.secondary||a.comparisonVisible())
}
// The same projected line and DPI-scaled hit band drive every pointer path.
func (v *documentView) guideHitOnPage(p layoutGuideVisiblePage,cursor textPoint)(layoutGuideOverlayLine,bool){
 b:=v.viewport
 return layoutGuideOverlayHit(&v.guides,v.guideSelection,p,searchRect{float64(b.left),float64(b.top),float64(b.right),float64(b.bottom)},cursor,layoutGuideHitTolerance(v.app.dpi))
}
func applyLayoutGuideCursor(kind layoutGuideCursor)bool{
 var id uintptr
 switch kind{
 case guideCursorArrow:id=32512 // IDC_ARROW, locked lines remain selectable
 case guideCursorHorizontal:id=32644 // IDC_SIZEWE
 case guideCursorVertical:id=32645 // IDC_SIZENS
 default:return false
 }
 h,_,_:=user32.NewProc("LoadCursorW").Call(0,id)
 if h==0{return false}
 user32.NewProc("SetCursor").Call(h)
 return true
}
func (a *app) setGuideCursor()bool{
 if a.view==nil{return false}
 if g:=a.guideGesture;g.view!=nil{
  if !a.guideOwnerValid(g)||a.busy||g.view.guides.hidden||g.view.guides.locked{return false}
  return applyLayoutGuideCursor(guideDirectionCursor((g.drag.axis==guidePDFX)!=(g.page.rotation%180!=0),false))
 }
 if keyDown(0x20){return false}
 if capture,_,_:=user32.NewProc("GetCapture").Call();capture!=0{return false}
 var p point
 if ok,_,_:=user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p)));ok==0{return false}
 if ok,_,_:=user32.NewProc("ScreenToClient").Call(a.window,uintptr(unsafe.Pointer(&p)));ok==0{return false}
 v:=a.view
 if a.comparisonVisible()&&contains(a.comparison.view.viewport,p.x,p.y){v=a.comparison.view}
 if v.handAt(p.x,p.y){
  cursor,_,_:=user32.NewProc("LoadCursorW").Call(0,32649) // IDC_HAND
  if cursor==0{return false}
  user32.NewProc("SetCursor").Call(cursor)
  return true
 }
 if !a.guideContextReaderValid(v)||len(v.guides.guides)==0||!contains(v.viewport,p.x,p.y){return false}
 for _,page:=range v.visibleGuidePages(){
  if e,ok:=v.guideHitOnPage(page,textPoint{float64(p.x),float64(p.y)});ok{
   return applyLayoutGuideCursor(guideDirectionCursor(e.line.Vertical,e.locked))
  }
 }
 return false
}
func (a *app) guidePointer(message uint32,param uintptr) bool {
 if a.readOnly {return false}
 if message==0x0202&&a.layoutAids.guideClickRelease{a.layoutAids.guideClickRelease=false;return true}
 if a.guideGesture.view!=nil{
  g:=a.guideGesture
  switch message{
  case 0x001f,0x0215:
   a.cancelNativeGuide()
   return false // allow other cleanup; no guide replay
  case 0x0200,0x0202:
   if !a.guideOwnerValid(g)||a.busy||!nativeGuideInputReady||!nativeGuideOverlayReady||a.comparisonWheelBlocked(){
    a.cancelNativeGuide()
    return true
   }
   v:=g.view
   if v.guides.hidden||v.guides.locked{a.cancelNativeGuide();return true}
   cursor:=textPoint{float64(int16(param)),float64(int16(param>>16))}
   // Pin geometry, including the painted bounds, until release.
   valid:=false
   for _,p:=range v.visibleGuidePages(){if p.source==g.drag.source&&p.page==g.page{valid=true;break}}
   if !valid{a.cancelNativeGuide();return true}
   g.drag.updateThreshold(cursor)
   inside:=contains(v.viewport,int32(cursor[0]),int32(cursor[1]))
   g.updatePreview(cursor,inside)
   if message==0x0200{
    a.guideGesture=g
    applyLayoutGuideCursor(guideDirectionCursor((g.drag.axis==guidePDFX)!=(g.page.rotation%180!=0),false))
    if g.hasPreview{a.previewGuideInspector(&a.guideGesture)}
    v.invalidateOverlay(v.viewport)
    return true
   }
   changed:=false
   if inside{
    if g.drag.crossed{
     if id,ok:=g.finishPreview(cursor);ok{changed=v.guideSelection.click(&v.guides,g.drag.source,id,false)}
    }else if !g.drag.create{
     if _,ok:=guideCoordinateAt(g.page,g.drag.axis,cursor);ok{changed=v.guideSelection.click(&v.guides,g.drag.source,g.drag.original.ID,g.drag.duplicate)}
    }
   }
   if changed&&len(v.guideSelection.ids)>0{a.guideGesture.inspectorRevision=0} // retain provisional panel after successful selection
   a.cancelNativeGuide()
   a.layoutAids.guideClickRelease=false
   if changed{a.guideCanvasSelectionChanged(v)}
   return true
  case 0x0201,0x0204,0x0207:
   return true
  }
  return false
 }
 if a.readOnly||!nativeGuideInputReady||!nativeGuideOverlayReady||message!=0x0201||a.busy||a.fileDialogActive||a.inlineDirty()||a.inlineCurrent()!=nil||a.popup!=nil||a.comparisonWheelBlocked()||keyDown(0x20){return false}
 if capture,_,_:=user32.NewProc("GetCapture").Call();capture!=0{return false}
 x,y:=int32(int16(param)),int32(int16(param>>16))
 cursor:=textPoint{float64(x),float64(y)}
 readers:=[]*documentView{a.view}
 if a.comparisonVisible(){readers=append(readers,a.comparison.view)}
 for _,v:=range readers{
  if v==nil||!v.ready()||v.rulerTab()==nil||v.guides.hidden{continue}
  strips:=v.rulerStrips
  corner:=strips.visible&&contains(nativeRulerRect(strips.corner),x,y)
  if corner{continue}
  horizontal:=strips.visible&&contains(nativeRulerRect(strips.horizontal),x,y)
  vertical:=strips.visible&&contains(nativeRulerRect(strips.vertical),x,y)
  if !horizontal&&!vertical&&!contains(v.viewport,x,y){continue}
  if !horizontal&&!vertical&&v.handAt(x,y){continue}
  for _,p:=range v.visibleGuidePages(){
   // Top/left strips use the active displayed page for creation.
   strip:=horizontal||vertical
   if strip&&(v.page<0||v.page>=len(v.order)||p.source!=v.order[v.page]){continue}
   var drag layoutGuideDrag
   var ok bool
   if strip{
    if routeLayoutGuideInput(layoutGuideInput{event:guideDown,enabled:true,validReader:true,validPage:true,strip:true,locked:v.guides.locked})!=guideStartCreation{continue}
    axis:=rulerHorizontal
    if vertical{axis=rulerVertical}
    drag,ok=beginLayoutGuideCreation(&v.guides,p.source,p.page,axis,cursor,float64(max(1,a.scale(7))))
   }else{
    entry,found:=v.guideHitOnPage(p,cursor)
    if !found{continue}
    id:=entry.line.ID
    route:=routeLayoutGuideInput(layoutGuideInput{event:guideDown,enabled:true,validReader:true,validPage:true,hit:true,locked:entry.locked})
    if route==guideSelectLocked{
     a.layoutAids.guideClickRelease=true
     setFocus.Call(a.window)
     a.comparison.canvasFocused=false
     v.guideSelection.click(&v.guides,p.source,id,keyDown(0x11))
     a.guideCanvasSelectionChanged(v)
     a.layoutAids.guideClickRelease=true
     return true
    }
    if route==guideStartExisting{drag,ok=beginLayoutGuideDrag(&v.guides,id,p.source,cursor,float64(max(1,a.scale(7))),keyDown(0x11))}
   }
   if !ok||!drag.setGrabOffset(p.page){continue}
   setFocus.Call(a.window)
   a.comparison.canvasFocused=false
   a.guideGesture=nativeGuideGesture{view:v,tab:v.rulerTab(),generation:v.generation,page:p.page,drag:drag}
   user32.NewProc("SetCapture").Call(a.window)
   if capture,_,_:=user32.NewProc("GetCapture").Call();capture!=a.window{a.cancelNativeGuide()}else{
    applyLayoutGuideCursor(guideDirectionCursor((drag.axis==guidePDFX)!=(p.page.rotation%180!=0),false))
    if !drag.create{a.previewGuideInspector(&a.guideGesture)}
    if a.guideGesture.tab!=nil && a.guideGesture.tab.snap.enabled && a.guideGesture.tab.snap.objects(){v.schedule()}
   }
   return true
  }
 }
 return false
}

// Resolve the same clipped overlay geometry as painting. Only genuine
// visible guide hits supersede the existing document context menu.
func (a *app) guideContextReady(v *documentView)bool{
 if !a.guideContextReaderValid(v){return false}
 capture,_,_:=user32.NewProc("GetCapture").Call()
 return capture==0
}
func (a *app) guideContextReaderValid(v *documentView)bool{
 if a.readOnly||!nativeGuideOverlayReady||!nativeGuideInputReady||v==nil||a.busy||a.fileDialogActive||a.inlineDirty()||a.inlineCurrent()!=nil||a.comparisonWheelBlocked()||a.guideGesture.view!=nil||a.popup!=nil||!v.ready()||v.overview||v.rulerTab()==nil||v.guides.hidden{return false}
 return v==a.view||(a.comparisonVisible()&&v==a.comparison.view)
}
func (a *app) guideMouseContext(v *documentView,pos point)bool{
 if !a.guideContextReady(v)||!contains(v.viewport,pos.x,pos.y){return false}
 cursor:=textPoint{float64(pos.x),float64(pos.y)}
 for _,p:=range v.visibleGuidePages(){
  entry,hit:=v.guideHitOnPage(p,cursor)
  if routeLayoutGuideInput(layoutGuideInput{event:guideRight,enabled:true,validReader:true,validPage:true,hit:hit})!=guideContext{continue}
  id:=entry.line.ID
  ctx,ok:=beginLayoutGuideContext(&v.guides,p.source,id)
  if !ok{continue}
  session:=guideContextStripSession{view:v,tab:v.rulerTab(),generation:v.generation,page:p,context:ctx,anchor:pos,color:guideContextColorStage{ctx.original.Color,ctx.original.Color}}
  a.layoutAids.revision++ // preserve any inspector through this right release
  if !a.showGuideContextStrip(session){a.trackGuideContextFallback(session)}
  return true
 }
 return false
}

// Persistent child controls, but only a validated session makes them visible.
// No nested message loop or global hook; normal HWND button semantics.
const idGuideContextFirst = 19330
const (
 guideStripColor = iota
 guideStripApply
 guideStripLock
 guideStripTrash
)
type guideContextStripSession struct{
 view *documentView
 tab *documentTab
 generation int
 page layoutGuideVisiblePage
 context layoutGuideContext
 anchor point
 color guideContextColorStage
}
type nativeGuideContextStrip struct{
 handle uintptr
 buttons [4]uintptr
 session guideContextStripSession
}
func (a *app) guideStripValid(s guideContextStripSession)bool{
 v:=s.view
 if !a.guideContextReaderValid(v)||v.rulerTab()!=s.tab||v.generation!=s.generation||!s.context.valid(&v.guides,s.page.source){return false}
 for _,p:=range v.visibleGuidePages(){if p==s.page{return true}}
 return false
}
func (a *app) buildGuideContextStrip()bool{
 p:=&a.guideContextStrip
 if p.handle!=0{
  for _,h:=range p.buttons{if h==0{return false}}
  return true
 }
 p.handle,_,_=createWindow.Call(0,uintptr(unsafe.Pointer(wideString("PDFBlaksmithSidebar"))),0,wsChild|0x06000000,0,0,1,1,a.window,0,a.instance,0)
 if p.handle==0{return false}
 for i:=range p.buttons{
  h,_,_:=createWindow.Call(0,uintptr(unsafe.Pointer(wideString("BUTTON"))),0,wsChild|wsTabstop|bsOwnerDraw|wsVisible,0,0,1,1,p.handle,uintptr(idGuideContextFirst+i),a.instance,0)
  if h==0{
   user32.NewProc("DestroyWindow").Call(p.handle)
   p.handle=0;p.buttons=[4]uintptr{}
   return false
  }
  p.buttons[i]=h
 }
 for _,h:=range p.buttons{watchNavigationHover(h)}
 return true
}
func (a *app) showGuideContextStrip(s guideContextStripSession)bool{
 a.hideGuideContextStrip(false)
 if !a.guideStripValid(s){return false}
 a.hideViewHover()
 a.hideFileMenu(false)
 a.hidePropertyHelp(false)
 if !a.guideStripValid(s)||!a.buildGuideContextStrip(){return false}
 v:=s.view;b:=v.viewport
 cell,pad:=a.scale(32),a.scale(4)
 box,ok:=planGuideContextStrip(guideContextStripBounds{int(b.left),int(b.top),int(b.right),int(b.bottom)},int(s.anchor.x),int(s.anchor.y),cell,pad,a.scale(6))
 if !ok{return false}
 p:=&a.guideContextStrip
 p.session=s
 lock:=uiMessage("ui.zamknout.voditko.15d1866047")
 if s.context.original.Locked{lock="ui.odemknout.voditko.4ef4cd09a1"}
 keys:=[]uiMessage{"ui.barva.voditka.34219a4a1d","ui.pouzit.barvu.7190356511",lock,"ui.smazat.voditko.9af96e1638"}
 for i,h:=range p.buttons{
  label:=a.uiText(keys[i])
  setText(h,label)
  a.setTooltip(h,label)
  place(h,pad+i*cell,pad,cell,cell)
  setEnabled(h,a.guideStripEnabled(s,i))
 }
 if ok,_,_:=user32.NewProc("SetWindowPos").Call(p.handle,0,uintptr(box.left),uintptr(box.top),uintptr(box.right-box.left),uintptr(box.bottom-box.top),0x0040);ok==0{
  a.hideGuideContextStrip(false);return false
 }
 invalidate(p.handle)
 for _,h:=range p.buttons{invalidate(h)}
 focus:=guideStripColor
 if s.color.changed(){focus=guideStripApply}
 setFocus.Call(p.buttons[focus])
 return true
}
func (a *app) guideStripEnabled(s guideContextStripSession,i int)bool{
 if s.view==nil{return false}
 state,source:=&s.view.guides,s.page.source
 switch i{
 case guideStripColor:return s.context.enabled(state,source,guideContextColor)
 case guideStripApply:return s.color.changed()&&s.context.enabled(state,source,guideContextColor)
 case guideStripLock:return s.context.enabled(state,source,guideContextLock)
 case guideStripTrash:return s.context.enabled(state,source,guideContextDelete)
 }
 return false
}
func (a *app) hideGuideContextStrip(restoreFocus bool){
 p:=&a.guideContextStrip
 if p.session.view==nil{return}
 focus,_,_:=user32.NewProc("GetFocus").Call()
 hadFocus:=focus==p.handle||slicesContainsGuideButton(p.buttons,focus)
 p.session=guideContextStripSession{}
 if p.handle!=0{showControl(p.handle,false)}
 if a.tooltip!=0{sendMessage.Call(a.tooltip,0x0400+28,0,0)}
 if restoreFocus||hadFocus{setFocus.Call(a.window)}
}
func (a *app) guideContextStripCommand(id,notification int)bool{
 i:=id-idGuideContextFirst
 if i<0||i>=4{return false}
 p:=&a.guideContextStrip
 s:=p.session
 if notification!=0{return true}
 if !a.guideStripValid(s){a.hideGuideContextStrip(false);return true}
 if !a.guideStripEnabled(s,i){return true}
 // Hide before opening a modal picker, and only reopen for a still valid
 // target. Cancelling the picker discards the staged session.
 a.hideGuideContextStrip(true)
 if i==guideStripColor{
  chosen,ok:=guideColorDialog(a.window,s.color.pending)
  if ok&&a.guideStripValid(s){s.color.choose(chosen,true);a.showGuideContextStrip(s)}
  return true
 }
 action:=guideContextColor
 if i==guideStripLock{action=guideContextLock}else if i==guideStripTrash{action=guideContextDelete}
 v:=s.view
 if a.guideStripValid(s)&&s.context.apply(&v.guides,&v.guideSelection,s.page.source,action,s.color.pending,true){
  if action==guideContextDelete&&(v.guideSelection.source==s.page.source||len(v.guideSelection.ids)==0){a.guideSelectionChanged(v)}else{v.invalidateOverlay(v.viewport);if v==a.view{a.syncGuidePanel()}}
 }
 return true
}
func (a *app) drawGuideContextStrip(item *buttonDraw)bool{
 p:=&a.guideContextStrip
 i:=int(item.controlID)-idGuideContextFirst
 if item.controlType!=4||i<0||i>=4||item.handle==0||item.handle!=p.buttons[i]{return false}
 s:=p.session
 b:=item.bounds
 disabled:=item.state&4!=0
 base:=uiColors["popoverBg"]
 style:=a.paintNavigation(item.dc,b,base,disabled,false,!disabled&&a.navigationHot(item))
 size:=a.scale(18)
 x,y:=int(b.left+b.right)/2-size/2,int(b.top+b.bottom)/2-size/2
 symbol:=""
 switch i{
 case guideStripColor:
  swatch:=rect{int32(x),int32(y),int32(x+size),int32(y+size)}
  fillColor(item.dc,swatch,divider)
  c:=s.color.pending
  fillColor(item.dc,rect{swatch.left+1,swatch.top+1,swatch.right-1,swatch.bottom-1},paletteColor{c.R,c.G,c.B})
 case guideStripApply:drawCheck(item.dc,rect{int32(x),int32(y),int32(x+size),int32(y+size)},style.ink)
 case guideStripLock:
  symbol="i-guide_unlock";if s.context.locked{symbol="i-guide_lock"}
 case guideStripTrash:symbol="i-guide_trash"
 }
 if symbol!=""{drawUIIcon(item.dc,symbol,x,y,size,style.ink,style.fill)}
 if item.state&16!=0&&!disabled{a.drawFocus(item.dc,b)}
 return true
}
func (a *app) guideContextStripInput(msg *winMessage)bool{
 p:=&a.guideContextStrip
 if p.session.view==nil{return false}
 if !a.guideStripValid(p.session){a.hideGuideContextStrip(false);return false}
 inside:=msg.window==p.handle
 index:=-1
 for i,h:=range p.buttons{if msg.window==h{inside=true;index=i;break}}
 switch msg.message{
 case 0x0201,0x0204,0x0207,0x00a1,0x00a4,0x00a7:
  if !inside{a.hideGuideContextStrip(false)}
 case 0x020a,0x020e:
  a.hideGuideContextStrip(true)
  return inside
 case 0x0100:
  if msg.wParam==0x1b{a.hideGuideContextStrip(true);return true}
  if inside&&(msg.wParam==9||msg.wParam==0x25||msg.wParam==0x27){
   step:=1
   if msg.wParam==0x25||msg.wParam==9&&keyDown(0x10){step=-1}
   var enabled [4]bool
   for i:=range enabled{enabled[i]=a.guideStripEnabled(p.session,i)}
   if i:=nextGuideStripFocus(enabled,index,step);i>=0{setFocus.Call(p.buttons[i])}
   return true
  }
  if inside&&index>=0&&msg.wParam==0x0d{a.guideContextStripCommand(idGuideContextFirst+index,0);return true}
  if !inside{a.hideGuideContextStrip(false)}
 }
 return false
}

// Narrow viewport or native strip allocation failure: retain accessible
// guide actions via the existing themed menu, with the same pinned target.
func (a *app) trackGuideContextFallback(s guideContextStripSession){
 if !a.guideStripValid(s){return}
 v:=s.view
 lock,icon:=uiMessage("ui.zamknout.voditko.15d1866047"),"i-guide_lock"
 if s.context.original.Locked{lock,icon="ui.odemknout.voditko.4ef4cd09a1","i-guide_unlock"}
 items:=[]popupItem{
  {label:a.uiText(uiMessage("ui.barva.voditka.34219a4a1d"))},
  {label:a.uiText(lock),disabled:!s.context.enabled(&v.guides,s.page.source,guideContextLock)},
  {label:a.uiText(uiMessage("ui.smazat.voditko.9af96e1638")),disabled:!s.context.enabled(&v.guides,s.page.source,guideContextDelete)},
 }
 width:=180
 for _,item:=range items{width=max(width,(a.captionWidth(item.label,a.normalFont)*96+a.dpi-1)/a.dpi+44)}
 pos:=s.anchor
 if ok,_,_:=user32.NewProc("ClientToScreen").Call(a.window,uintptr(unsafe.Pointer(&pos)));ok==0{return}
 index:=a.trackPopupAt(pos,width,items,"",icon,"i-guide_trash")
 if index<0||index>=len(items)||!a.guideStripValid(s){return}
 action:=guideContextAction(index)
 color:=s.color.original
 if action==guideContextColor{
  var ok bool
  color,ok=guideColorDialog(a.window,color)
  if !ok||!a.guideStripValid(s){return}
 }
 if s.context.apply(&v.guides,&v.guideSelection,s.page.source,action,color,true){
  if action==guideContextDelete&&(v.guideSelection.source==s.page.source||len(v.guideSelection.ids)==0){a.guideSelectionChanged(v)}else{v.invalidateOverlay(v.viewport);if v==a.view{a.syncGuidePanel()}}
 }
}
func (a *app) guideCanvasDelete(msg *winMessage)bool{
 if a.readOnly||!nativeGuideOverlayReady||!nativeGuideInputReady||msg.window!=a.window||msg.message!=0x0100||msg.wParam!=0x2e||
  keyDown(0x11)||keyDown(0x12)||keyDown(0x10)||a.busy||a.fileDialogActive||a.inlineDirty()||a.inlineCurrent()!=nil||a.guideGesture.view!=nil||!a.guideInspectorValid(){return false}
 v:=a.view
 if a.comparisonVisible()&&a.comparison.canvasFocused{return false}
 owned,changed:=deleteCanvasGuideSelection(&v.guides,&v.guideSelection,a.layoutAids.guideScope.source)
 if changed{a.guideSelectionChanged(v)}
 return owned
}
