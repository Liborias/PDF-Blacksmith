package main

import (
 "math"
 "testing"
)

func TestLayoutRulerStripReservation(t *testing.T){
 for _,dpi:=range []float64{96,120,144,192}{
  s:=dpi/96
  for _,left:=range []float64{0,340,800}{
   a:=searchRect{left,50,left+320*s,50+240*s}
   p:=planRulerStrips(a,true,false,30*s,22*s,64*s)
   if !p.visible||p.canvas!=(searchRect{left+30*s,50+22*s,a[2],a[3]})||p.horizontal!=(searchRect{p.canvas[0],a[1],a[2],p.canvas[1]})||p.vertical!=(searchRect{a[0],p.canvas[1],p.canvas[0],a[3]})||p.corner!=(searchRect{a[0],a[1],p.canvas[0],p.canvas[1]}){t.Fatal(dpi,left,p)}
   for _,q:=range []rulerStripLayout{
    planRulerStrips(a,false,false,30*s,22*s,64*s),
    planRulerStrips(a,true,true,30*s,22*s,64*s),
    planRulerStrips(a,true,false,300*s,22*s,64*s),
    planRulerStrips(a,true,false,30*s,230*s,64*s),
    planRulerStrips(a,true,false,math.NaN(),22*s,64*s),
   }{if q.visible||q.canvas!=a||q.horizontal!=(searchRect{})||q.vertical!=(searchRect{})||q.corner!=(searchRect{}){t.Fatal(q)}}
  }
 }
 // Separate local rectangles, no shared strip crossing the divider.
 left:=planRulerStrips(searchRect{0,0,350,400},true,false,30,22,64)
 right:=planRulerStrips(searchRect{352,0,700,400},true,false,30,22,64)
 if left.horizontal[2]>=right.corner[0]||left.canvas[2]>=right.canvas[0]{t.Fatal(left,right)}
}
func TestLayoutRulerStripVisiblePages(t *testing.T){
 p:=planRulerStrips(searchRect{0,0,400,400},true,false,30,20,64)
 a,_:=newLayoutRulerPage(searchRect{50,-100,350,120},searchRect{0,0,300,220},0)
 b,_:=newLayoutRulerPage(searchRect{70,140,330,360},searchRect{0,0,260,220},0)
 c,_:=newLayoutRulerPage(searchRect{70,410,330,600},searchRect{0,0,260,190},0)
 pages:=[]rulerVisiblePage{{0,a},{1,b},{2,c},{3,layoutRulerPage{}}}
 result:=planRulerStripTicks(p,pages,1,true,rulerPoint,40,40,5)
 if len(result)!=3{t.Fatal(result)}
 horizontal,vertical:=0,0
 for _,s:=range result{
  if s.axis==rulerHorizontal{horizontal++;if s.index!=1{t.Fatal(s)}}
  if s.axis==rulerVertical{
   vertical++
   for _,tick:=range s.ticks{
    if tick.pixel<20||tick.pixel>400||tick.pixel>120&&tick.pixel<140{t.Fatal(tick)}
    if s.index==1&&tick.pixel==140&&tick.points!=0{t.Fatal(tick)}
   }
   if s.index==1&&(s.ticks[0].pixel!=140||s.ticks[0].points!=0){t.Fatal("second page origin",s)}
  }
 }
 if horizontal!=1||vertical!=2{t.Fatal(horizontal,vertical)}
 if q:=planRulerStripTicks(p,pages,1,false,rulerPoint,40,40,5);len(q)!=2{t.Fatal(q)}
 if q:=planRulerStripTicks(p,pages,2,true,rulerPoint,40,40,5);len(q)!=2{t.Fatal(q)}
 if q:=planRulerStripTicks(p,pages,2,false,rulerPoint,40,40,5);len(q)!=0{t.Fatal(q)}
 if q:=planRulerStripTicks(rulerStripLayout{},pages,1,true,rulerPoint,40,40,5);len(q)!=0{t.Fatal(q)}
}
func TestLayoutRulerLabelBudget(t *testing.T){
 if rulerLabelGap(48,8)!=56||rulerLabelGap(72,12)!=84||rulerLabelGap(math.Inf(1),4)!=0||rulerLabelGap(10,-1)!=0{t.Fatal("invalid budget")}
}

func TestLayoutRulerDisplayLabels(t *testing.T){
 for _,tc:=range []struct{v float64;want string}{{0,"0"},{.125,"0.125"},{.1+.2,"0.3"},{12345,"12345"},{-1,""},{math.NaN(),""}}{
  if got:=rulerTickDisplayLabel(tc.v);got!=tc.want{t.Fatal(tc,got)}
 }
 for i,want:=range []string{"mm","cm","in","pt"}{if rulerUnitLabel(layoutRulerUnit(i))!=want{t.Fatal(i)}}
}
