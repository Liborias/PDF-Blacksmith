package main

import "math"

// Paint in window coordinates, outside the cached PDF raster. The
// viewport may still be displaying an older complete frame while a
// new camera loads; do not place a new ruler over that stale frame.
func (v *documentView) paintRulers(dc uintptr) {
 plan:=v.rulerStrips
 if !plan.visible{return}
 h,s,c:=nativeRulerRect(plan.horizontal),nativeRulerRect(plan.vertical),nativeRulerRect(plan.corner)
 palette:=layoutRulerPalette(uiColors)
 for _,b:=range []rect{h,s,c}{fillColor(dc,b,palette.background)}
 fillColor(dc,rect{h.left,h.bottom-1,h.right,h.bottom},palette.edge)
 fillColor(dc,rect{s.right-1,s.top,s.right,s.bottom},palette.edge)
 fillColor(dc,rect{c.right-1,c.top,c.right,c.bottom},palette.edge)
 fillColor(dc,rect{c.left,c.bottom-1,c.right,c.bottom},palette.edge)
 tab:=v.rulerTab()
 if tab==nil{return}
 unit:=v.rulerMeasurementUnit()
 a:=v.app
 font:=a.font(rulerLabelFontDIP,400)
 if font==0{return}
 defer gdiDelete.Call(font)
 drawText(dc,rulerUnitLabel(unit),c,font,palette.label,1)
 if !v.ready()||v.overview||v.canvasDirty||!v.canvas.complete||!v.canvasReady(){return}
 _,height:=v.viewportSize()
 pages:=make([]rulerVisiblePage,0)
 maxLabel:=a.captionWidth("0",font)
 for _,sheet:=range v.spread.visible(v.scrollY,height){
  if sheet.index<0||sheet.index>=len(v.order){continue}
  source:=v.order[sheet.index]
  if source<1||source>len(v.sizes)||source>len(v.rotations){continue}
  b:=v.pageBounds(sheet)
  page,ok:=readerLayoutRulerPage(v.geometry,v.order,v.rotations,sheet.index,v.box(),searchRect{float64(b.left),float64(b.top),float64(b.right),float64(b.bottom)},v.pageDimensions(source,v.box()))
  if !ok{continue}
  pages=append(pages,rulerVisiblePage{sheet.index,page})
  // Conservative budget based on the full physical extent, plus
  // decimal room for small subdivisions. Clip individual labels too.
  for _,extent:=range []float64{page.size.width,page.size.height}{
   label:=rulerExtentLabel(unit,extent)
   maxLabel=max(maxLabel,a.captionWidth(label,font))
   if unit!=rulerMillimetre&&unit!=rulerCentimetre{maxLabel=max(maxLabel,a.captionWidth("0.000",font))}
  }
 }
 pad:=a.scale(4)
 majorX:=rulerLabelGap(float64(maxLabel),float64(pad))
 majorY:=rulerLabelGap(float64(a.scale(13)),float64(pad))
 ticks:=planRulerStripTicks(plan,pages,v.page,v.continuous,unit,majorX,majorY,float64(a.scale(rulerMinorGapDIP)))
 for _,group:=range ticks{
  strip:=h
  if group.axis==rulerVertical{strip=s}
  saved,_,_:=gdi32.NewProc("SaveDC").Call(dc)
  if saved==0{continue}
  gdi32.NewProc("IntersectClipRect").Call(dc,uintptr(strip.left),uintptr(strip.top),uintptr(strip.right),uintptr(strip.bottom))
  for _,tick:=range group.ticks{
   pos:=int32(math.Round(tick.pixel))
   tier:=rulerTickTier(unit,tick)
   length:=int32(a.scale(rulerMarkLength(tier)))
   ink:=palette.marks[tier]
   if group.axis==rulerHorizontal{
    if pos<strip.left||pos>=strip.right{continue}
    fillColor(dc,rect{pos,strip.bottom-length,pos+1,strip.bottom},ink)
    if tick.major{
     label:=rulerTickDisplayLabel(tick.value)
     width:=int32(a.captionWidth(label,font))
     box:=rect{pos+2,strip.top,pos+width+4,strip.bottom-length}
     if width>0&&box.right<=strip.right&&box.bottom>box.top{drawText(dc,label,box,font,palette.label,0)}
    }
   }else{
    if pos<strip.top||pos>=strip.bottom{continue}
    fillColor(dc,rect{strip.right-length,pos,strip.right,pos+1},ink)
    if tick.major{
     label:=rulerTickDisplayLabel(tick.value)
     width:=int32(a.captionWidth(label,font))
     box:=rect{strip.left+1,pos,strip.right-length-2,pos+int32(a.scale(13))}
     if width>0&&width<=box.right-box.left&&box.bottom<=strip.bottom{drawText(dc,label,box,font,palette.label,1)}
    }
   }
  }
  gdi32.NewProc("RestoreDC").Call(dc,saved)
 }
 // Use the same clipped centre and colour as the page, including a live drag.
 for _,line:=range v.guidePaintLines(){
  if line.line.Vertical && v.page>=0 && v.page<len(v.order) && line.line.Source!=v.order[v.page] && line.line.Source!=a.guideGesture.drag.source {continue}
  band:=guideRulerBand(line,a.dpi,h,s)
  if band.right>band.left&&band.bottom>band.top{fillColor(dc,band,paletteColor{line.color.R,line.color.G,line.color.B})}
 }
}

func guideRulerBand(line layoutGuideOverlayLine,dpi int,h,s rect)rect{
 _,core:=planGuidePaintBands(line,dpi)
 b:=core.bounds
 if line.line.Vertical{return intersectInlineRect(h,rect{int32(b[0]),h.top,int32(b[2]),h.bottom})}
 return intersectInlineRect(s,rect{s.left,int32(b[1]),s.right,int32(b[3])})
}
