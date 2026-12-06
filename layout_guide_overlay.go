package main

import "math"

// Only confirmed, visible source pages are eligible for the overlay.
// Keep the same projected line for painting and future pointer hit tests.
type layoutGuideVisiblePage struct {
 source int
 page layoutRulerPage
}
type layoutGuideOverlayLine struct {
 line layoutGuideLine
 color layoutGuideColor
 selected,locked bool
 clip searchRect
}
func planLayoutGuideOverlay(state *layoutGuideState,selection layoutGuideSelection,pages []layoutGuideVisiblePage,canvas searchRect) []layoutGuideOverlayLine {
 if state==nil||state.hidden||!rulerRectValid(canvas){return nil}
 var result []layoutGuideOverlayLine
 for _,p:=range pages{
  if p.source<1{continue}
  for _,g:=range state.guides{
   if g.Source!=p.source||!state.visible(g){continue}
   line,ok:=projectLayoutGuide(g,p.page,canvas)
   if !ok{continue}
   selected:=false
   if selection.source==g.Source{
    for _,id:=range selection.ids{if id==g.ID{selected=true;break}}
   }
   result=append(result,layoutGuideOverlayLine{line,g.Color,selected,!state.editable(g),searchRect{max(canvas[0],p.page.bounds[0]),max(canvas[1],p.page.bounds[1]),min(canvas[2],p.page.bounds[2]),min(canvas[3],p.page.bounds[3])}})
  }
 }
 return result
}

// Match the same clipped projected geometry for hover, click and context.
// Hit tolerance is independent of paint width and selection.
func layoutGuideOverlayHit(state *layoutGuideState,selection layoutGuideSelection,p layoutGuideVisiblePage,canvas searchRect,point textPoint,tolerance float64)(layoutGuideOverlayLine,bool){
 b:=p.page.bounds
 if point[0]<b[0]||point[0]>=b[2]||point[1]<b[1]||point[1]>=b[3]||
    point[0]<canvas[0]||point[0]>=canvas[2]||point[1]<canvas[1]||point[1]>=canvas[3]{return layoutGuideOverlayLine{},false}
 entries:=planLayoutGuideOverlay(state,selection,[]layoutGuideVisiblePage{p},canvas)
 lines:=make([]layoutGuideLine,0,len(entries))
 for _,e:=range entries{lines=append(lines,e.line)}
 id,ok:=layoutGuideHit(lines,p.source,point,tolerance)
 if ok{for _,e:=range entries{if e.line.ID==id{return e,true}}}
 return layoutGuideOverlayLine{},false
}
func layoutGuideHitTolerance(dpi int)float64{
 return float64(max(2,(4*dpi+48)/96))
}
type layoutGuideCursor uint8
const (
 guideCursorNone layoutGuideCursor=iota
 guideCursorArrow
 guideCursorHorizontal
 guideCursorVertical
)
func guideDirectionCursor(vertical,locked bool)layoutGuideCursor{
 if locked{return guideCursorArrow}
 if vertical{return guideCursorHorizontal}
 return guideCursorVertical
}

// No selected-state thickness change. The halo uses separate translucent
// white and burgundy bands, clipped to the same page and canvas.
type layoutGuidePaintBand struct{
 bounds [4]int
 color layoutGuideColor
 opacity uint8
}
func planGuidePaintBands(e layoutGuideOverlayLine,dpi int)(halo []layoutGuidePaintBand,core layoutGuidePaintBand){
 l:=e.line
 n:=max(1,(dpi+48)/96)
 x,y:=int(math.Round(l.A[0])),int(math.Round(l.A[1]))
 ex,ey:=int(math.Round(l.B[0])),int(math.Round(l.B[1]))
 start,end:=x,x+n
 if !l.Vertical{start,end=y,y+n}
 // Center even-width lines on the projected coordinate.
 start-=n/2;end-=n/2
 // A guide exactly on the far page/viewport edge must still have a
 // visible pixel inside the clip, rather than being entirely clipped.
 axis:=0;if !l.Vertical{axis=1}
 lo,hi:=int(math.Ceil(e.clip[axis])),int(math.Ceil(e.clip[axis+2]))
 if start>=hi{start,end=hi-n,hi}else if end<=lo{start,end=lo,lo+n}
 band:=func(lo,hi int,c layoutGuideColor,opacity uint8)layoutGuidePaintBand{
  r:=[4]int{lo,y,hi,ey}
  if !l.Vertical{r=[4]int{x,lo,ex,hi}}
  r[0]=max(r[0],int(math.Ceil(e.clip[0])));r[1]=max(r[1],int(math.Ceil(e.clip[1])))
  r[2]=min(r[2],int(math.Ceil(e.clip[2])));r[3]=min(r[3],int(math.Ceil(e.clip[3])))
  return layoutGuidePaintBand{r,c,opacity}
 }
 opacity:=uint8(255)
 if e.locked{opacity=140}
 core=band(start,end,e.color,opacity)
 if e.selected{
  white,wine:=layoutGuideColor{255,255,255},layoutGuideColor{125,34,76}
  halo=[]layoutGuidePaintBand{
   band(start-2*n,start-n,wine,48),band(end+n,end+2*n,wine,48),
   band(start-n,start,white,85),band(end,end+n,white,85),
  }
 }
 return
}
