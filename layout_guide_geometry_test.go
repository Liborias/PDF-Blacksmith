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
   axis,points,ok:=guidePanelPhysicalCoordinate(layoutGuide{Axis:g.axis,Coordinate:g.raw},p)
   if !ok||axis!=g.display||!rulerNear(points,g.points){t.Fatal(tc,g,axis,points,ok)}
  }
  if _,_,ok:=guidePanelPhysicalCoordinate(layoutGuide{Axis:guidePDFX,Coordinate:999},p);ok{t.Fatal("out of box")}
 }
}

func TestLayoutGuidesPanelMeasurementLabels(t *testing.T){
 // Nonzero CropBox origin, UserUnit 2, and non-square painted bounds.
 p,ok:=newLayoutRulerPageWithUnit(searchRect{17,23,417,623},searchRect{-10,30,190,330},0,2)
 if !ok{t.Fatal("geometry")}
 row:=layoutGuidePanelRow{guide:layoutGuide{ID:7,Source:2,Axis:guidePDFX,Coordinate:26.125},selected:true}
 before:=row
 for _,tc:=range []struct{unit measurementUnit;en,cs string}{
  {measureMillimetre,"X 25.488 mm","X 25,488 mm"},
  {measureCentimetre,"X 2.5488 cm","X 2,5488 cm"},
  {measureInch,"X 1.0035 in","X 1,0035 in"},
  {measurePoint,"X 72.25 pt","X 72,25 pt"},
  {measurePica,"X 6.0208 pc","X 6,0208 pc"},
  {measurePixel,"X 96.333 px","X 96,333 px"},
 }{
  if got:=guidePanelRowLabel(row,p,true,tc.unit,false);got!=tc.en{t.Fatal(tc.unit,got,tc.en)}
  if got:=guidePanelRowLabel(row,p,true,tc.unit,true);got!=tc.cs{t.Fatal(tc.unit,got,tc.cs)}
  if got:=guidePanelRowLabel(row,p,false,tc.unit,false);got!="PDF X 26.125"{t.Fatal("raw fallback",got)}
  if got:=guidePanelRowLabel(row,p,false,tc.unit,true);got!="PDF X 26,125"{t.Fatal("raw fallback locale",got)}
 }
 rotated,ok:=newLayoutRulerPageWithUnit(p.bounds,p.box,90,2)
 if !ok{t.Fatal("rotated geometry")}
 if got:=guidePanelRowLabel(row,rotated,true,measurePoint,false);got!="Y 72.25 pt"{t.Fatal(got)}
 if row!=before{t.Fatal("label changed selection or raw coordinate")}
 outside:=row;outside.guide.Coordinate=999.125
 if got:=guidePanelRowLabel(outside,p,true,measurePoint,false);got!="PDF X 999.125"{t.Fatal("outside fallback",got)}
 group:=layoutGuidePanelRow{group:layoutGuideGroup{ID:3,Name:"Group 3.5"}}
 if got:=guidePanelRowLabel(group,p,true,measurePixel,true);got!="Group 3.5"{t.Fatal("group name",got)}
 if got:=guidePanelRowLabel(row,p,true,measurementUnit(255),false);got!="X 25.488 mm"{t.Fatal("invalid preference",got)}
}
