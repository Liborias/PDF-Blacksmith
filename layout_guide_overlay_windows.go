package main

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

func (v *documentView) guidePaintLines() []layoutGuideOverlayLine{
 if v.app.readOnly||!nativeGuideOverlayReady{return nil}
 b:=v.viewport
 canvas:=searchRect{float64(b.left),float64(b.top),float64(b.right),float64(b.bottom)}
 pages:=v.visibleGuidePages()
 state:=v.dragGuideState()
 lines:=planLayoutGuideOverlay(&state,v.guideSelection,pages,canvas)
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
    lines=append(lines,layoutGuideOverlayLine{line:line,color:preview.Color,selected:true,clip:searchRect{max(canvas[0],p.page.bounds[0]),max(canvas[1],p.page.bounds[1]),min(canvas[2],p.page.bounds[2]),min(canvas[3],p.page.bounds[3])}})
   }
  }
 }
 return lines
}
func (v *documentView) paintLayoutGuides(dc uintptr){
 if v.app.readOnly{return}
 b:=v.viewport
 lines:=v.guidePaintLines()
 if g:=v.app.guideGesture;g.view==v&&g.hasPreview&&v.app.guideOwnerValid(g){
  if grid,_:=v.dragAids();grid&&!v.layoutGridVisible(){v.paintLayoutGrid(dc,g.screenPage(),g.page.size)}
  v.paintSnapDimensions(dc,g.snap.feedback)
 }
 if len(lines)==0{return}
 saved,_,_:=gdi32.NewProc("SaveDC").Call(dc)
 if saved==0{return}
 defer gdi32.NewProc("RestoreDC").Call(dc,saved)
 gdi32.NewProc("IntersectClipRect").Call(dc,uintptr(b.left),uintptr(b.top),uintptr(b.right),uintptr(b.bottom))
 // A single compatible 1px mask serves every translucent band.
 mask,_,_:=createSurfaceDC.Call(dc)
 var bitmap,old uintptr
 if mask!=0{
  bitmap,_,_=createSurfaceBitmap.Call(dc,1,1)
  if bitmap!=0{old,_,_=gdiSelect.Call(mask,bitmap)}
  defer deleteSurfaceDC.Call(mask)
  if bitmap!=0{defer gdiDelete.Call(bitmap)}
  if old!=0&&old!=^uintptr(0){defer gdiSelect.Call(mask,old)}
 }
 blendOK:=mask!=0&&bitmap!=0&&old!=0&&old!=^uintptr(0)
 paint:=func(p layoutGuidePaintBand){
  q:=p.bounds
  if q[2]<=q[0]||q[3]<=q[1]{return}
  r:=rect{int32(q[0]),int32(q[1]),int32(q[2]),int32(q[3])}
  ink:=paletteColor{p.color.R,p.color.G,p.color.B}
  if p.opacity==255{fillColor(dc,r,ink);return}
  if !blendOK{return}
  fillColor(mask,rect{right:1,bottom:1},ink)
  alphaBlend.Call(dc,uintptr(r.left),uintptr(r.top),uintptr(r.right-r.left),uintptr(r.bottom-r.top),mask,0,0,1,1,uintptr(p.opacity)<<16)
 }
 // Paint halo first so crossing guides retain their true core color.
 cores:=make([]layoutGuidePaintBand,0,len(lines))
 for _,entry:=range lines{
  halo,core:=planGuidePaintBands(entry,v.app.dpi)
  for _,band:=range halo{paint(band)}
  cores=append(cores,core)
 }
 for _,core:=range cores{
  if !blendOK{core.opacity=255} // keep the guide visible on GDI allocation failure
  paint(core)
 }
}
