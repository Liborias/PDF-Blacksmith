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
