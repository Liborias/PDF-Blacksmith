package main

import "math"

// A line is clipped to the displayed page and its local canvas. Raw
// coordinates remain unchanged when the page rotates or the box changes.
type layoutGuideLine struct {
 ID layoutGuideID
 Source int
 A,B textPoint
 Vertical bool
}

func guideAxisFromRuler(p layoutRulerPage,strip layoutRulerAxis)(layoutGuideAxis,bool){
 if strip!=rulerHorizontal&&strip!=rulerVertical{return 0,false}
 // The top strip creates a horizontal displayed line, left creates vertical.
 x:=strip==rulerVertical
 if p.rotation%180!=0{x=!x}
 if x{return guidePDFX,true}
 return guidePDFY,true
}
func guideCoordinateAt(p layoutRulerPage,axis layoutGuideAxis,point textPoint)(float64,bool){
 q,ok:=p.screenToPDF(point)
 if !ok||axis>guidePDFY{return 0,false}
 return q[int(axis)],true
}
func projectLayoutGuide(g layoutGuide,p layoutRulerPage,canvas searchRect)(layoutGuideLine,bool){
 if g.ID==0||g.Source<1||g.Axis>guidePDFY||!rulerFinite(g.Coordinate)||!rulerRectValid(canvas)||!rulerRectValid(p.box)||!rulerRectValid(p.bounds){return layoutGuideLine{},false}
 a,b:=textPoint{p.box[0],p.box[1]},textPoint{p.box[2],p.box[3]}
 if g.Axis==guidePDFX {a[0],b[0]=g.Coordinate,g.Coordinate}else{a[1],b[1]=g.Coordinate,g.Coordinate}
 a,ok:=p.pdfToScreen(a);b,ok2:=p.pdfToScreen(b)
 if !ok||!ok2{return layoutGuideLine{},false}
 vertical:=(g.Axis==guidePDFX)!=(p.rotation%180!=0)
 if vertical{
  if a[0]<canvas[0]||a[0]>canvas[2]{return layoutGuideLine{},false}
  lo,hi:=max(min(a[1],b[1]),canvas[1]),min(max(a[1],b[1]),canvas[3])
  if hi<=lo{return layoutGuideLine{},false}
  a,b=textPoint{a[0],lo},textPoint{a[0],hi}
 }else{
  if a[1]<canvas[1]||a[1]>canvas[3]{return layoutGuideLine{},false}
  lo,hi:=max(min(a[0],b[0]),canvas[0]),min(max(a[0],b[0]),canvas[2])
  if hi<=lo{return layoutGuideLine{},false}
  a,b=textPoint{lo,a[1]},textPoint{hi,a[1]}
 }
 return layoutGuideLine{g.ID,g.Source,a,b,vertical},true
}
func layoutGuideHit(lines []layoutGuideLine,source int,point textPoint,tolerance float64)(layoutGuideID,bool){
 if source<1||!rulerFinite(point[0])||!rulerFinite(point[1])||!rulerFinite(tolerance)||tolerance<0{return 0,false}
 best:=math.Inf(1)
 var id layoutGuideID
 for _,l:=range lines{
  if l.Source!=source||l.ID==0{continue}
  d:=math.Inf(1)
  if l.Vertical&&point[1]>=l.A[1]&&point[1]<=l.B[1]{d=math.Abs(point[0]-l.A[0])}
  if !l.Vertical&&point[0]>=l.A[0]&&point[0]<=l.B[0]{d=math.Abs(point[1]-l.A[1])}
  if d<=tolerance&&(d<best||d==best&&l.ID>id){best,id=d,l.ID}
 }
 return id,id!=0
}

// Distance from the displayed ruler origin, in millimetres.
func guidePanelPhysicalCoordinate(g layoutGuide,p layoutRulerPage)(layoutRulerAxis,float64,bool){
 if g.Axis>guidePDFY{return 0,0,false}
 q:=textPoint{p.box[0],p.box[1]}
 q[int(g.Axis)]=g.Coordinate
 screen,ok:=p.pdfToScreen(q)
 if !ok{return 0,0,false}
 physical,ok:=p.screenToPhysical(screen)
 if !ok{return 0,0,false}
 axis:=rulerHorizontal
 if (g.Axis==guidePDFX)==(p.rotation%180!=0){axis=rulerVertical}
 mm:=physical[int(axis)]/rulerMillimetre.pointsPerUnit()
 return axis,mm,rulerFinite(mm)
}
