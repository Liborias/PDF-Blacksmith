package main

import (
 "fmt"
 "unsafe"
)

// One owner in the existing application pointer dispatcher. It is
// deliberately dormant until preview and commit are connected.
const nativeGuideInputReady = false

type nativeGuideGesture struct {
 view *documentView
 tab *documentTab
 generation int
 page layoutRulerPage
 drag layoutGuideDrag
 preview layoutGuide
 hasPreview bool
}
func (a *app) cancelNativeGuide() bool {
 g:=a.guideGesture
 if g.view==nil{return false}
 a.guideGesture=nativeGuideGesture{}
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
func (a *app) guidePointer(message uint32,param uintptr) bool {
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
   cursor:=textPoint{float64(int16(param)),float64(int16(param>>16))}
   // Pin geometry, including the painted bounds, until release.
   valid:=false
   for _,p:=range v.visibleGuidePages(){if p.source==g.drag.source&&p.page==g.page{valid=true;break}}
   if !valid{a.cancelNativeGuide();return true}
   g.drag.updateThreshold(cursor)
   inside:=contains(v.viewport,int32(cursor[0]),int32(cursor[1]))
   g.preview,g.hasPreview=layoutGuide{},false
   if inside{g.preview,g.hasPreview=g.drag.preview(&v.guides,g.drag.source,g.page,cursor)}
   if message==0x0200{
    a.guideGesture=g
    v.invalidateOverlay(v.viewport)
    return true
   }
   if inside{
    if g.drag.crossed{
     if id,ok:=g.drag.commit(&v.guides,g.drag.source,g.page,cursor);ok{v.guideSelection.click(&v.guides,g.drag.source,id,false)}
    }else if !g.drag.create{
     if _,ok:=guideCoordinateAt(g.page,g.drag.axis,cursor);ok{v.guideSelection.click(&v.guides,g.drag.source,g.drag.original.ID,g.drag.duplicate)}
    }
   }
   a.cancelNativeGuide()
   return true
  case 0x0201,0x0204,0x0207:
   return true
  }
  return false
 }
 if !nativeGuideInputReady||!nativeGuideOverlayReady||message!=0x0201||a.busy||a.inlineDirty()||a.comparisonWheelBlocked()||keyDown(0x20){return false}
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
    if cursor[0]<p.page.bounds[0]||cursor[0]>=p.page.bounds[2]||cursor[1]<p.page.bounds[1]||cursor[1]>=p.page.bounds[3]{continue}
    b:=v.viewport
    lines:=planLayoutGuideOverlay(&v.guides,v.guideSelection,[]layoutGuideVisiblePage{p},searchRect{float64(b.left),float64(b.top),float64(b.right),float64(b.bottom)})
    hit:=make([]layoutGuideLine,0,len(lines))
    for _,l:=range lines{hit=append(hit,l.line)}
    id,found:=layoutGuideHit(hit,p.source,cursor,float64(max(2,a.scale(4))))
    if !found{continue}
    i:=v.guides.find(id)
    if i<0{continue}
    route:=routeLayoutGuideInput(layoutGuideInput{event:guideDown,enabled:true,validReader:true,validPage:true,hit:true,locked:!v.guides.editable(v.guides.guides[i])})
    if route==guideSelectLocked{
     v.guideSelection.click(&v.guides,p.source,id,keyDown(0x11))
     v.invalidateOverlay(v.viewport)
     return true
    }
    if route==guideStartExisting{drag,ok=beginLayoutGuideDrag(&v.guides,id,p.source,cursor,float64(max(1,a.scale(7))),keyDown(0x11))}
   }
   if !ok||!drag.setGrabOffset(p.page){continue}
   setFocus.Call(a.window)
   a.guideGesture=nativeGuideGesture{view:v,tab:v.rulerTab(),generation:v.generation,page:p.page,drag:drag}
   user32.NewProc("SetCapture").Call(a.window)
   if capture,_,_:=user32.NewProc("GetCapture").Call();capture!=a.window{a.cancelNativeGuide()}
   return true
  }
 }
 return false
}

// Resolve the same clipped overlay geometry as painting. Only genuine
// visible guide hits supersede the existing document context menu.
func (a *app) guideContextReady(v *documentView)bool{
 if !nativeGuideOverlayReady||!nativeGuideInputReady||v==nil||a.busy||a.fileDialogActive||a.inlineDirty()||a.inlineCurrent()!=nil||a.comparisonWheelBlocked()||a.guideGesture.view!=nil||a.popup!=nil||!v.ready()||v.overview||v.rulerTab()==nil||v.guides.hidden{return false}
 if v!=a.view&&(!a.comparisonVisible()||v!=a.comparison.view){return false}
 capture,_,_:=user32.NewProc("GetCapture").Call()
 return capture==0
}
func (a *app) guideMouseContext(v *documentView,pos point)bool{
 if !a.guideContextReady(v)||!contains(v.viewport,pos.x,pos.y){return false}
 cursor:=textPoint{float64(pos.x),float64(pos.y)}
 b:=v.viewport
 for _,p:=range v.visibleGuidePages(){
  if cursor[0]<p.page.bounds[0]||cursor[0]>=p.page.bounds[2]||cursor[1]<p.page.bounds[1]||cursor[1]>=p.page.bounds[3]{continue}
  overlays:=planLayoutGuideOverlay(&v.guides,v.guideSelection,[]layoutGuideVisiblePage{p},searchRect{float64(b.left),float64(b.top),float64(b.right),float64(b.bottom)})
  lines:=make([]layoutGuideLine,0,len(overlays))
  for _,l:=range overlays{lines=append(lines,l.line)}
  id,hit:=layoutGuideHit(lines,p.source,cursor,float64(max(2,a.scale(4))))
  if routeLayoutGuideInput(layoutGuideInput{event:guideRight,enabled:true,validReader:true,validPage:true,hit:hit})!=guideContext{continue}
  ctx,ok:=beginLayoutGuideContext(&v.guides,p.source,id)
  if !ok{continue}
  tab,generation:=v.rulerTab(),v.generation
  valid:=func()bool{
   if !a.guideContextReady(v)||v.rulerTab()!=tab||v.generation!=generation||!ctx.valid(&v.guides,p.source){return false}
   for _,current:=range v.visibleGuidePages(){if current==p{return true}}
   return false
  }
  screen:=pos
  if ok,_,_:=user32.NewProc("ClientToScreen").Call(a.window,uintptr(unsafe.Pointer(&screen)));ok==0{return true}
  // Keep selection changes separate from a cancelled context operation.
  // Temporary native menu until the compact icon-strip presentation lands.
  lockLabel,lockIcon:=uiMessage("ui.zamknout.voditko.15d1866047"),"i-guide_lock"
  if ctx.original.Locked{lockLabel,lockIcon="ui.odemknout.voditko.4ef4cd09a1","i-guide_unlock"}
  col:=ctx.original.Color
  items:=[]popupItem{
   {label:fmt.Sprintf("%s  #%02X%02X%02X",a.uiText(uiMessage("ui.barva.voditka.34219a4a1d")),col.R,col.G,col.B)},
   {label:a.uiText(lockLabel),disabled:!ctx.enabled(&v.guides,p.source,guideContextLock)},
   {label:a.uiText(uiMessage("ui.smazat.voditko.9af96e1638")),disabled:!ctx.enabled(&v.guides,p.source,guideContextDelete)},
  }
  width:=180
  for _,item:=range items{width=max(width,(a.captionWidth(item.label,a.normalFont)*96+a.dpi-1)/a.dpi+44)}
  index:=a.trackPopupAt(screen,width,items,"",lockIcon,"i-guide_trash")
  if index<0||index>=len(items)||!valid(){return true}
  action:=guideContextAction(index)
  if !ctx.enabled(&v.guides,p.source,action){return true}
  if action==guideContextColor{
   chosen,confirmed:=guideColorDialog(a.window,col)
   if !confirmed||!valid(){return true}
   col=chosen
  }
  if ctx.apply(&v.guides,&v.guideSelection,p.source,action,col,true){
   v.invalidateOverlay(v.viewport)
   if v==a.view{a.syncGuidePanel()}
  }
  return true
 }
 return false
}
