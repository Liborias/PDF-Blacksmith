package main

import "math"

// Enable the overlay together with its input dispatcher for the
// coordinated review build. Not a production release acceptance.
const nativeGuideOverlayReady = true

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
  if v.guideRasterPending(source){continue}
  p,ok:=readerLayoutRulerPage(v.geometry,v.order,v.rotations,sheet.index,v.box(),searchRect{float64(b.left),float64(b.top),float64(b.right),float64(b.bottom)},v.pageDimensions(source,v.box()))
  if ok{pages=append(pages,layoutGuideVisiblePage{source,p})}
 }
 return pages
}

// Offscreen detail tiles can remain dirty until they are next scrolled into view.
func (v *documentView) guideRasterPending(page int) bool {
	if _, pending := v.rasterDamage[screenTile{page: page}]; pending {
		return true
	}
	for _, tile := range v.visibleDetails {
		if tile.page != page {
			continue
		}
		if _, pending := v.rasterDamage[tile]; pending {
			return true
		}
	}
	return false
}

func (v *documentView) invalidateRestoredGuides(page int) {
	if v.guides.hidden || len(v.guides.guides) == 0 || v.guideRasterPending(page) {
		return
	}
	if bounds, source := v.textSheetAt(0, 0, page); source != 0 {
		bounds := intersectInlineRect(v.viewport, bounds)
		if bounds.right > bounds.left && bounds.bottom > bounds.top {
			v.invalidateOverlay(bounds)
		}
	}
}

func (v *documentView) paintLayoutGuides(dc uintptr){
 if !nativeGuideOverlayReady{return}
 b:=v.viewport
 canvas:=searchRect{float64(b.left),float64(b.top),float64(b.right),float64(b.bottom)}
 pages:=v.visibleGuidePages()
 lines:=planLayoutGuideOverlay(&v.guides,v.guideSelection,pages,canvas)
 g:=v.app.guideGesture
 if g.view==v&&g.hasPreview&&v.app.guideOwnerValid(g){
  for _,p:=range pages{
   if p.source!=g.drag.source||p.page!=g.page{continue}
   preview:=g.preview
   // A preview-only identity never enters the guide model.
   if preview.ID==0{preview.ID=^layoutGuideID(0)}
   if line,ok:=projectLayoutGuide(preview,p.page,canvas);ok{
    if !g.drag.create&&!g.drag.duplicate{
     for i:=range lines{if lines[i].line.ID==g.drag.original.ID{lines=append(lines[:i:i],lines[i+1:]...);break}}
    }
    lines=append(lines,layoutGuideOverlayLine{line:line,color:preview.Color,selected:true})
   }
  }
 }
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
