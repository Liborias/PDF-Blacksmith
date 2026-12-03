package main
import "testing"
func TestLayoutGuidesProjection(t *testing.T){
 for _,rotation:=range []int{0,90,180,270}{
  for _,unit:=range []float64{1,2}{
   p,ok:=newLayoutRulerPageWithUnit(searchRect{20,40,420,640},searchRect{-10,30,190,330},rotation,unit)
   if !ok{t.Fatal(rotation)}
   for _,strip:=range []layoutRulerAxis{rulerHorizontal,rulerVertical}{
    axis,ok:=guideAxisFromRuler(p,strip);if !ok{t.Fatal(strip)}
    q:=textPoint{200,300}
    coordinate,ok:=guideCoordinateAt(p,axis,q);if !ok{t.Fatal(q)}
    g:=layoutGuide{ID:1,Source:2,Axis:axis,Coordinate:coordinate}
    line,ok:=projectLayoutGuide(g,p,searchRect{100,100,350,500})
    if !ok||line.Vertical!=(strip==rulerVertical){t.Fatal(rotation,strip,line)}
    if id,ok:=layoutGuideHit([]layoutGuideLine{line},2,q,1);!ok||id!=1{t.Fatal(rotation,strip,id)}
    if _,ok:=layoutGuideHit([]layoutGuideLine{line},1,q,20);ok{t.Fatal("wrong source")}
    g.Coordinate=999
    if _,ok:=projectLayoutGuide(g,p,p.bounds);ok{t.Fatal("outside box")}
   }
  }
 }
}
func TestLayoutGuidesHitTie(t *testing.T){
 lines:=[]layoutGuideLine{{ID:1,Source:1,A:textPoint{20,0},B:textPoint{20,100},Vertical:true},{ID:2,Source:1,A:textPoint{0,50},B:textPoint{100,50}}}
 if id,ok:=layoutGuideHit(lines,1,textPoint{20,50},5);!ok||id!=2{t.Fatal(id)}
 if _,ok:=layoutGuideHit(lines,1,textPoint{20,101},5);ok{t.Fatal("outside line")}
}

func TestLayoutGuidesPhysicalPanelCoordinate(t *testing.T){
 for _,tc:=range []struct{rotation int;xAxis,yAxis layoutRulerAxis;xPt,yPt float64}{
  {0,rulerHorizontal,rulerVertical,100,500},
  {90,rulerVertical,rulerHorizontal,100,100},
  {180,rulerHorizontal,rulerVertical,300,100},
  {270,rulerVertical,rulerHorizontal,300,500},
 }{
  p,ok:=newLayoutRulerPageWithUnit(searchRect{17,23,417,623},searchRect{-10,30,190,330},tc.rotation,2)
  if !ok{t.Fatal(tc)}
  for _,g:=range []struct{axis layoutGuideAxis;raw float64;display layoutRulerAxis;points float64}{{guidePDFX,40,tc.xAxis,tc.xPt},{guidePDFY,80,tc.yAxis,tc.yPt}}{
   axis,mm,ok:=guidePanelPhysicalCoordinate(layoutGuide{Axis:g.axis,Coordinate:g.raw},p)
   if !ok||axis!=g.display||!rulerNear(mm,g.points/rulerMillimetre.pointsPerUnit()){t.Fatal(tc,g,axis,mm,ok)}
  }
  if _,_,ok:=guidePanelPhysicalCoordinate(layoutGuide{Axis:guidePDFX,Coordinate:999},p);ok{t.Fatal("out of box")}
 }
}
