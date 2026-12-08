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
 for _,unit:=range []layoutRulerUnit{rulerMillimetre,rulerCentimetre,rulerInch,rulerPoint,rulerPica,rulerPixel}{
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

func TestLayoutRulerPhysicalUserUnit(t *testing.T){
 box:=searchRect{-30,45,570,845}
 for _,u:=range []float64{.5,1,2,10}{
  for _,intrinsic:=range []int{0,90,180,270}{
   for _,draft:=range []int{0,90,180,270}{
    rotation:=(intrinsic+draft)%360
    w,h:=600*u,800*u
    if rotation%180!=0{w,h=h,w}
    g:=readerPageGeometry{userUnit:u,rotation:intrinsic}
    g.boxes[1]=readerGeometryBox{bounds:[4]float64(box),valid:true}
    pages:=[]readerPageGeometry{{},g}
    for _,zoom:=range []float64{.4,1,1.3333333333,12}{
     bounds:=searchRect{-123.25,87.5,-123.25+math.Round(w*zoom),87.5+math.Round(h*zoom)}
     p,ok:=readerLayoutRulerPage(pages,[]int{2,1},[]int{0,draft},0,"crop",bounds,pageSize{w,h})
     if !ok||p.rotation!=rotation{t.Fatal(u,intrinsic,draft,zoom,p)}
     for _,raw:=range []textPoint{{-30,45},{570,845},{100,234}}{
      s,ok:=p.pdfToScreen(raw);q,ok2:=p.screenToPDF(s);d,ok3:=p.screenToPhysical(s);back,ok4:=p.physicalToScreen(d)
      if !ok||!ok2||!ok3||!ok4||!rulerNear(q[0],raw[0])||!rulerNear(q[1],raw[1])||!rulerNear(back[0],s[0])||!rulerNear(back[1],s[1]){t.Fatal(u,rotation,raw,s,q,d,back)}
     }
     origin,ok:=p.screenToPhysical(textPoint{bounds[0],bounds[1]})
     end,ok2:=p.screenToPhysical(textPoint{bounds[2],bounds[3]})
     if !ok||!ok2||origin!=(textPoint{})||end!=(textPoint{w,h}){t.Fatal(origin,end)}
     raw,ok:=p.screenToPDF(textPoint{bounds[0],bounds[1]})
     want:=map[int]textPoint{0:{-30,845},90:{-30,45},180:{570,45},270:{570,845}}[rotation]
     if !ok||raw!=want{t.Fatal(rotation,raw,want)}
    }
   }
  }
 }
 // At a physical point per pixel, a raw width of 360 with UserUnit=2
 // spans 10 inches; a one-inch tick is 72 pixels, not 36.
 p,ok:=newLayoutRulerPageWithUnit(searchRect{0,0,720,360},searchRect{10,20,370,200},0,2)
 if !ok{t.Fatal("valid page")}
 found:=false
 for _,tick:=range p.ticks(rulerHorizontal,rulerInch,0,720,30,4){if tick.value==1&&rulerNear(tick.pixel,72){found=true}}
 if !found{t.Fatal("physical inch")}
 for _,bad:=range []float64{0,-1,math.NaN(),math.Inf(1),math.MaxFloat64}{
  if _,ok:=newLayoutRulerPageWithUnit(p.bounds,p.box,0,bad);ok{t.Fatal("invalid unit",bad)}
 }
 if _,ok:=p.physicalToScreen(textPoint{-1,0});ok{t.Fatal("outside")}
 if _,ok:=p.screenToPhysical(textPoint{math.NaN(),0});ok{t.Fatal("invalid")}
}

func TestLayoutRulerReaderAdapterRejectsUnprovenGeometry(t *testing.T){
 g:=readerPageGeometry{userUnit:2,rotation:90}
 g.boxes[0]=readerGeometryBox{bounds:[4]float64{0,0,100,200},valid:true}
 pages:=[]readerPageGeometry{g}
 b:=searchRect{0,0,400,200}
 for _,tc:=range []struct{order,rotation []int;index int;box string;size pageSize}{
  {[]int{1},[]int{0},0,"media",pageSize{200,400}},
  {[]int{1},[]int{45},0,"media",pageSize{400,200}},
  {[]int{1},nil,0,"media",pageSize{400,200}},
  {[]int{2},[]int{0},0,"media",pageSize{400,200}},
  {[]int{1},[]int{0},1,"media",pageSize{400,200}},
  {[]int{1},[]int{0},0,"crop",pageSize{400,200}},
 }{if _,ok:=readerLayoutRulerPage(pages,tc.order,tc.rotation,tc.index,tc.box,b,tc.size);ok{t.Fatal(tc)}}
 if _,ok:=readerLayoutRulerPage(nil,[]int{1},[]int{0},0,"media",b,pageSize{400,200});ok{t.Fatal("missing metadata")}
}

// The same physical lattice is used for both metric units and both axes,
// regardless of device DPI, zoom, pan or the label-density budget.
func TestLayoutRulerMetricLattice(t *testing.T){
 mm:=rulerMillimetre.pointsPerUnit()
 for _,dpi:=range []float64{96,120,144,192}{
  d:=dpi/96
  for _,tc:=range []struct{zoom,step float64}{{1,1},{.4,5},{.12,10},{2,1}}{
   pixelsPerMm:=tc.zoom*dpi/25.4
   origin:=17.25
   end:=origin+300*pixelsPerMm
   p,ok:=newLayoutRulerPageWithUnit(searchRect{origin,origin,end,end},searchRect{10,20,10+150*mm,20+150*mm},90,2)
   if !ok{t.Fatal("page")}
   for _,axis:=range []layoutRulerAxis{rulerHorizontal,rulerVertical}{
    ticks:=p.ticks(axis,rulerMillimetre,origin-1,end+1,45*d,3*d)
    cm:=p.ticks(axis,rulerCentimetre,origin-1,end+1,45*d,3*d)
    if len(ticks)<2||len(cm)!=len(ticks){t.Fatal(dpi,tc,axis,len(ticks),len(cm))}
    labelPos:=-math.MaxFloat64
    for i,tick:=range ticks{
     value:=float64(i)*tc.step
     if !rulerNear(tick.value,value)||!rulerNear(tick.pixel,origin+value*pixelsPerMm)||!rulerNear(tick.points,value*mm)||
       !rulerNear(tick.pixel,cm[i].pixel)||!rulerNear(tick.value,cm[i].value*10)||tick.major!=cm[i].major{
      t.Fatal(dpi,tc,axis,tick,cm[i])
     }
     tier:=rulerMarkMinor
     if int(value)%10==0{tier=rulerMarkMajor}else if int(value)%5==0{tier=rulerMarkHalf}
     if rulerTickTier(rulerMillimetre,tick)!=tier||rulerTickTier(rulerCentimetre,cm[i])!=tier{t.Fatal("tier",tick,cm[i],tier)}
     if tick.major{
      if tier!=rulerMarkMajor||tick.pixel-labelPos<45*d-1e-7{t.Fatal("label spacing",tick)}
      labelPos=tick.pixel
     }
    }
    clipped:=p.ticks(axis,rulerMillimetre,origin+13.3*pixelsPerMm,end-1,45*d,3*d)
    for _,tick:=range clipped{
     if tick.pixel<origin+13.3*pixelsPerMm||tick.pixel>end-1||!rulerNear(tick.value/tc.step,math.Round(tick.value/tc.step)){t.Fatal("clipped lattice",tick)}
    }
   }
  }
 }
 // A wider label budget must not suppress the centimetre marks themselves.
 p,_:=newLayoutRulerPage(searchRect{0,0,1134,1134},searchRect{0,0,300*mm,300*mm},0)
 ticks:=p.ticks(rulerHorizontal,rulerMillimetre,0,1134,80,3)
 for _,tick:=range ticks{
  if rulerNear(tick.value,10){
   if tick.major||rulerTickTier(rulerMillimetre,tick)!=rulerMarkMajor{t.Fatal("unlabelled centimetre",tick)}
   return
  }
 }
 t.Fatal("missing unlabelled centimetre")
}

func TestLayoutRulerMetricFineGrid(t *testing.T){
 mm:=rulerMillimetre.pointsPerUnit()
 p,ok:=newLayoutRulerPage(searchRect{0,0,1000,1000},searchRect{0,0,10*mm,10*mm},0)
 if !ok{t.Fatal("page")}
 ticks:=p.ticks(rulerHorizontal,rulerMillimetre,0,1000,45,5)
 if len(ticks)<2||!rulerNear(ticks[1].value,.2){t.Fatal("missing fine metric tick")}
}

func TestLayoutRulerNonmetricFineGrid(t *testing.T){
 for _,unit:=range []layoutRulerUnit{rulerInch,rulerPoint,rulerPica,rulerPixel}{
  d:=layoutGridDivisions(unit)
  // Ensure the finest division is at least 10 screen pixels.
  extent:=d[3]*unit.pointsPerUnit()*200
  p,ok:=newLayoutRulerPage(searchRect{0,0,2000,2000},searchRect{0,0,extent,extent},0)
  if !ok{t.Fatal(unit)}
  ticks:=p.ticks(rulerHorizontal,unit,0,2000,45,5)
  if len(ticks)<2||!rulerNear(ticks[1].value,d[3]){t.Fatal(unit,"fine subdivision missing")}
 }
}
