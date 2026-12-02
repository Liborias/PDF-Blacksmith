package main

import (
 "math"
 "testing"
)

func rulerNear(a,b float64)bool{return math.Abs(a-b)<1e-7}
func TestLayoutRulerPageTransform(t *testing.T){
 box:=searchRect{-30,45,570,845}
 for _,rotation:=range []int{0,90,180,270,-90,450}{
  w,h:=600.,800.
  if rotation%180!=0{w,h=h,w}
  for _,z:=range []float64{.4,1,1.3333333333,2,12}{
   // Fractional pan and non-uniform pixel rounding as in the actual reader.
   bounds:=searchRect{-123.25,87.5,-123.25+math.Round(w*z),87.5+math.Round(h*z)}
   p,ok:=newLayoutRulerPage(bounds,box,rotation)
   if !ok||p.size!=(pageSize{w,h}){t.Fatal(rotation,z,p)}
   for _,q:=range []textPoint{{-30,45},{570,845},{-30,845},{570,45},{100,234}}{
    s,ok:=p.pdfToScreen(q);back,ok2:=p.screenToPDF(s)
    if !ok||!ok2||!rulerNear(back[0],q[0])||!rulerNear(back[1],q[1]){t.Fatal(rotation,z,q,s,back,ok,ok2)}
   }
   origin,ok:=p.screenToPDF(textPoint{bounds[0],bounds[1]})
   expected:=map[int]textPoint{0:{-30,845},90:{-30,45},180:{570,45},270:{570,845}}[p.rotation]
   if !ok||origin!=expected{t.Fatal(rotation,origin,expected)}
   if _,ok=p.screenToPDF(textPoint{bounds[0]-1,bounds[1]});ok{t.Fatal("outside page")}
  }
 }
 for _,rotation:=range []int{1,45,91}{if _,ok:=newLayoutRulerPage(box,box,rotation);ok{t.Fatal(rotation)}}
 for _,bad:=range []searchRect{{0,0,0,4},{1,0,0,3},{0,0,math.NaN(),3},{0,0,4,math.Inf(1)}}{
  if _,ok:=newLayoutRulerPage(bad,box,0);ok{t.Fatal(bad)}
  if _,ok:=newLayoutRulerPage(box,bad,0);ok{t.Fatal(bad)}
 }
}

func TestLayoutRulerTicksUnitsPanAndClip(t *testing.T){
 // Exactly 10 inches by 5 inches, with the displayed origin panned.
 p,ok:=newLayoutRulerPage(searchRect{-100,70,620,430},searchRect{15,20,735,380},0)
 if !ok{t.Fatal("page")}
 for _,unit:=range []layoutRulerUnit{rulerMillimetre,rulerCentimetre,rulerInch,rulerPoint}{
  for _,axis:=range []layoutRulerAxis{rulerHorizontal,rulerVertical}{
   origin,end:=-100.,620.
   if axis==rulerVertical{origin,end=70,430}
   ticks:=p.ticks(axis,unit,origin-10,end+10,45,5)
   if len(ticks)<2||ticks[0]!=(layoutRulerTick{origin,0,0,true}){t.Fatal(unit,axis,ticks)}
   last,major:=-math.MaxFloat64,-math.MaxFloat64
   for _,tick:=range ticks{
    if tick.pixel<=last||tick.pixel<origin||tick.pixel>end||!rulerNear(tick.pixel-origin,tick.value*unit.pointsPerUnit())||!rulerNear(tick.points,tick.pixel-origin){t.Fatal(tick)}
    if tick.major{if tick.pixel-major<45-1e-7{t.Fatal("crowded major")};major=tick.pixel}
    last=tick.pixel
   }
   clipped:=p.ticks(axis,unit,origin+117,end-13,45,5)
   for _,tick:=range clipped{
    if tick.pixel<origin+117||tick.pixel>end-13{t.Fatal("clip",tick)}
    found:=false;for _,full:=range ticks{if rulerNear(full.pixel,tick.pixel)&&full.major==tick.major&&full.value==tick.value{found=true}}
    if !found{t.Fatal("pan changed lattice",tick)}
   }
  }
 }
 inch:=p.ticks(rulerHorizontal,rulerInch,-100,620,30,4)
 found:=false
 for _,tick:=range inch{if rulerNear(tick.value,1)&&rulerNear(tick.pixel,-28){found=true}}
 if !found{t.Fatal("one inch must be 72 points")}
}
func TestLayoutRulerTicksExtremeZoom(t *testing.T){
 for _,z:=range []float64{.0001,.02,.4,1,4,24,10000}{
  p,ok:=newLayoutRulerPage(searchRect{0,0,10000*z,10000*z},searchRect{0,0,10000,10000},0)
  if !ok{t.Fatal(z)}
  ticks:=p.ticks(rulerHorizontal,rulerMillimetre,0,1000,48,4)
  if len(ticks)>maxLayoutRulerTicks{t.Fatal(z,len(ticks))}
  for i,tick:=range ticks{if !rulerFinite(tick.pixel)||tick.pixel>1000||i>0&&tick.pixel<=ticks[i-1].pixel{t.Fatal(z,tick)}}
 }
 p,_:=newLayoutRulerPage(searchRect{0,0,600,800},searchRect{0,0,600,800},0)
 for _,ticks:=range [][]layoutRulerTick{p.ticks(2,rulerMillimetre,0,600,40,5),p.ticks(rulerHorizontal,99,0,600,40,5),p.ticks(rulerHorizontal,rulerMillimetre,0,600,0,5),p.ticks(rulerHorizontal,rulerMillimetre,700,800,40,5),p.ticks(rulerHorizontal,rulerMillimetre,0,math.NaN(),40,5)}{if len(ticks)!=0{t.Fatal("invalid input")}}
}
