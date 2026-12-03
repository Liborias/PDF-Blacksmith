package main

import "math"

// Keep the native overlay dormant until the shared input dispatcher,
// lifecycle checks and controls are ready. No dead user-facing toggle.
const nativeGuideOverlayReady = false

func (v *documentView) visibleGuidePages() []layoutGuideVisiblePage {
 if !v.ready()||v.describing||v.overview||v.proofMode()||v.canvasDirty||!v.canvas.complete||!v.canvasReady(){return nil}
 _,height:=v.viewportSize()
 var pages []layoutGuideVisiblePage
 cache:=v.activeCache()
 for _,sheet:=range v.spread.visible(v.scrollY,height){
  if sheet.index<0||sheet.index>=len(v.order){continue}
  source:=v.order[sheet.index]
  if source<1||source>len(v.sizes)||source>len(v.rotations){continue}
  b:=v.pageBounds(sheet)
  // Never draw on a loading/error placeholder or a pending damaged page.
  if cache.frames[source].image==nil&&!v.hasDetailFrame(source,b){continue}
  damaged:=false
  for tile:=range v.rasterDamage{if tile.page==source{damaged=true;break}}
  if damaged{continue}
  p,ok:=readerLayoutRulerPage(v.geometry,v.order,v.rotations,sheet.index,v.box(),searchRect{float64(b.left),float64(b.top),float64(b.right),float64(b.bottom)},v.pageDimensions(source,v.box()))
  if ok{pages=append(pages,layoutGuideVisiblePage{source,p})}
 }
 return pages
}

func (v *documentView) paintLayoutGuides(dc uintptr){
 if !nativeGuideOverlayReady||len(v.guides.guides)==0{return}
 b:=v.viewport
 canvas:=searchRect{float64(b.left),float64(b.top),float64(b.right),float64(b.bottom)}
 lines:=planLayoutGuideOverlay(&v.guides,v.guideSelection,v.visibleGuidePages(),canvas)
 if len(lines)==0{return}
 saved,_,_:=gdi32.NewProc("SaveDC").Call(dc)
 if saved==0{return}
 defer gdi32.NewProc("RestoreDC").Call(dc,saved)
 gdi32.NewProc("IntersectClipRect").Call(dc,uintptr(b.left),uintptr(b.top),uintptr(b.right),uintptr(b.bottom))
 for _,entry:=range lines{
  l:=entry.line
  x,y:=int32(math.Round(l.A[0])),int32(math.Round(l.A[1]))
  endX,endY:=int32(math.Round(l.B[0])),int32(math.Round(l.B[1]))
  thickness:=int32(max(1,v.app.scale(1)))
  if entry.selected{thickness=int32(max(2,v.app.scale(2)))}
  ink:=paletteColor{entry.color.R,entry.color.G,entry.color.B}
  var line rect
  if l.Vertical{line=rect{x,y,x+thickness,endY}}else{line=rect{x,y,endX,y+thickness}}
  line=intersectInlineRect(line,b)
  if line.right>line.left&&line.bottom>line.top{fillColor(dc,line,ink)}
 }
}
