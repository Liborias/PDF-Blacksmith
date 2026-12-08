package main

import "math"

// Screen rectangles use the reader's actual drawn bounds, not nominal
// zoom or system DPI alone. PDF boxes use the same coordinate basis as
// textPointToPDF/pdfPointToText; callers must supply that exact basis.
type layoutRulerPage struct {
 bounds, box searchRect
 rotation int
 size pageSize // physical size in displayed orientation, in PDF points
}

func rulerFinite(v float64)bool{return !math.IsNaN(v)&&!math.IsInf(v,0)}
func rulerRectValid(b searchRect)bool{
 for _,v:=range b{if !rulerFinite(v){return false}}
 return b[2]>b[0]&&b[3]>b[1]&&rulerFinite(b[2]-b[0])&&rulerFinite(b[3]-b[1])
}
func newLayoutRulerPage(bounds,box searchRect,rotation int)(layoutRulerPage,bool){
 return newLayoutRulerPageWithUnit(bounds,box,rotation,1)
}

// The raw box remains in PDF user coordinates; only the physical size
// is multiplied by UserUnit. Existing text coordinate transforms stay raw.
func newLayoutRulerPageWithUnit(bounds,box searchRect,rotation int,userUnit float64)(layoutRulerPage,bool){
 if !rulerRectValid(bounds)||!rulerRectValid(box)||rotation%90!=0||!rulerFinite(userUnit)||userUnit<=0{return layoutRulerPage{},false}
 rotation=(rotation%360+360)%360
 w,h:=(box[2]-box[0])*userUnit,(box[3]-box[1])*userUnit
 if !rulerFinite(w)||!rulerFinite(h)||w<=0||h<=0{return layoutRulerPage{},false}
 if rotation%180!=0{w,h=h,w}
 return layoutRulerPage{bounds,box,rotation,pageSize{w,h}},true
}

// The visual origin is the top-left edge of the displayed box; it
// differs from the native PDF origin. Never save a pixel coordinate.
func (p layoutRulerPage) screenToPDF(s textPoint)(textPoint,bool){
 if !rulerRectValid(p.bounds)||!rulerRectValid(p.box)||!rulerFinite(s[0])||!rulerFinite(s[1]){return textPoint{},false}
 if s[0]<p.bounds[0]||s[0]>p.bounds[2]||s[1]<p.bounds[1]||s[1]>p.bounds[3]{return textPoint{},false}
 n:=textPoint{(s[0]-p.bounds[0])/(p.bounds[2]-p.bounds[0]),(s[1]-p.bounds[1])/(p.bounds[3]-p.bounds[1])}
 q:=textPointToPDF(n,p.box,p.rotation)
 return q,rulerFinite(q[0])&&rulerFinite(q[1])
}
func (p layoutRulerPage) pdfToScreen(q textPoint)(textPoint,bool){
 if !rulerRectValid(p.bounds)||!rulerRectValid(p.box)||!rulerFinite(q[0])||!rulerFinite(q[1]){return textPoint{},false}
 if q[0]<p.box[0]||q[0]>p.box[2]||q[1]<p.box[1]||q[1]>p.box[3]{return textPoint{},false}
 n:=pdfPointToText(q,p.box,p.rotation)
 s:=textPoint{p.bounds[0]+n[0]*(p.bounds[2]-p.bounds[0]),p.bounds[1]+n[1]*(p.bounds[3]-p.bounds[1])}
 return s,rulerFinite(s[0])&&rulerFinite(s[1])
}

// Retain the existing ruler names as aliases of the shared physical model.
// The current per-tab UI is unchanged until global controls are wired.
type layoutRulerUnit = measurementUnit
const (
 rulerMillimetre = measureMillimetre
 rulerCentimetre = measureCentimetre
 rulerInch = measureInch
 rulerPoint = measurePoint
 rulerPica = measurePica
 rulerPixel = measurePixel
)

type layoutRulerAxis uint8
const (
 rulerHorizontal layoutRulerAxis=iota // X scale; a drag from this strip creates a Y guide.
 rulerVertical // Y scale; a drag from this strip creates an X guide.
)
type layoutRulerTick struct{
 pixel float64 // absolute screen coordinate along the axis
 points float64 // physical distance from displayed page origin
 value float64 // label in the selected unit
 major bool
}

const maxLayoutRulerTicks=4096

// Choose readable, unit-native major intervals. Inch intervals use
// binary fractions below one inch; metric/point use a 1/2/5 sequence.
// Avoid enormous indices and unbounded iteration on malformed input.
func rulerMajorInterval(unit layoutRulerUnit,required float64)(float64,int,bool){
 if !rulerFinite(required)||required<=0{return 0,0,false}
 if unit==rulerInch&&required<=1{
  for _,v:=range []float64{1.0/16,1.0/8,1.0/4,1.0/2,1}{if v>=required{return v,4,true}}
 }
 exponent:=math.Floor(math.Log10(required))
 if unit==rulerInch{exponent=max(0,exponent)}
 if exponent < -9 || exponent > 12{return 0,0,false}
 power:=math.Pow10(int(exponent))
 for _,v:=range []struct{n float64;div int}{{1,5},{2,4},{5,5},{10,5}}{
  if step:=v.n*power;step>=required{return step,v.div,true}
 }
 return 0,0,false
}

// Metric scales use a fixed millimetre lattice: short 1 mm marks,
// medium 5 mm marks and long 10 mm marks. Labels start at centimetres
// and thin out independently. Changing mm to cm changes only the label.
func rulerMetricIntervals(unit layoutRulerUnit,required,unitPixels,minPixels float64)(float64,int,bool){
 mmPerUnit:=unit.pointsPerUnit()/rulerMillimetre.pointsPerUnit()
 mmPixels:=unitPixels/mmPerUnit
 majorMm,_,ok:=rulerMajorInterval(rulerMillimetre,max(10,required*mmPerUnit))
 if !ok||!rulerFinite(mmPixels)||mmPixels<=0{return 0,0,false}
 divisions:=layoutGridDivisions(rulerMillimetre)
 for i:=len(divisions)-1;i>=0;i--{
  stepMm:=divisions[i]
  if stepMm*mmPixels>=minPixels&&majorMm/stepMm<=1<<30{
   return stepMm/mmPerUnit,int(math.Round(majorMm/stepMm)),true
  }
 }
 return majorMm/mmPerUnit,1,true
}

type rulerMarkTier uint8
const (
 rulerMarkMinor rulerMarkTier=iota
 rulerMarkHalf
 rulerMarkMajor
)

// The major flag controls text, not the length of an unlabelled
// centimetre mark. Non-metric units retain their existing major/minor style.
func rulerTickTier(unit layoutRulerUnit,tick layoutRulerTick)rulerMarkTier{
 if tick.major{return rulerMarkMajor}
 if unit==rulerMillimetre||unit==rulerCentimetre{
  mm:=tick.value*unit.pointsPerUnit()/rulerMillimetre.pointsPerUnit()
  if rulerFinite(mm)&&mm>=0&&mm<1<<52{
   n:=math.Round(mm)
   if math.Abs(mm-n)<=1e-7{
    if int64(n)%10==0{return rulerMarkMajor}
    if int64(n)%5==0{return rulerMarkHalf}
   }
  }
 }
 return rulerMarkMinor
}

// A scale is tied to one page, clipped to the visible interval, with
// zero at its displayed top/left edge. No ticks in inter-page gaps.
// majorGap/minorGap are caller-supplied device-pixel spacing budgets
// (e.g. scaled label width), not physical measurement units.
func (p layoutRulerPage) ticks(axis layoutRulerAxis,unit layoutRulerUnit,clipStart,clipEnd,majorGap,minorGap float64)[]layoutRulerTick{
 if !rulerRectValid(p.bounds)||!rulerRectValid(p.box)||!rulerFinite(clipStart)||!rulerFinite(clipEnd)||!rulerFinite(majorGap)||!rulerFinite(minorGap)||clipEnd<=clipStart||majorGap<=0||minorGap<=0{return nil}
 origin,end,length:=p.bounds[0],p.bounds[2],p.size.width
 switch axis{
 case rulerHorizontal:
 case rulerVertical:origin,end,length=p.bounds[1],p.bounds[3],p.size.height
 default:return nil
 }
 points:=unit.pointsPerUnit()
 if points<=0||length<=0||!rulerFinite(length){return nil}
 start,stop:=max(origin,clipStart),min(end,clipEnd)
 if stop<start{return nil}
 scale:=(end-origin)/length
 unitPixels:=scale*points
 if !rulerFinite(unitPixels)||unitPixels<=0{return nil}
 required:=max(majorGap,(stop-start)/float64(maxLayoutRulerTicks-2))/unitPixels
 minPixels:=max(minorGap,(stop-start)/float64(maxLayoutRulerTicks-2))
 var step float64
 var sub int
 if unit==rulerMillimetre||unit==rulerCentimetre{
  var ok bool
  step,sub,ok=rulerMetricIntervals(unit,max(required,minPixels/unitPixels),unitPixels,minPixels)
  if !ok{return nil}
 }else{
  divisions:=layoutGridDivisions(unit)
  step=divisions[0]
  for i:=len(divisions)-1;i>=0;i--{
   if divisions[i]*unitPixels>=minPixels{step=divisions[i];break}
  }
  if step*unitPixels<minPixels{step*=math.Ceil(minPixels/(step*unitPixels))}
  ratio:=math.Ceil(required/step)
  if !rulerFinite(ratio)||ratio>1<<30{return nil}
  sub=max(1,int(ratio))
  // Keep labels on primary grid multiples when those are visible.
  primaryRatio:=divisions[0]/step
  if primaryRatio>=1&&primaryRatio<=1<<30&&math.Abs(primaryRatio-math.Round(primaryRatio))<1e-7{
   primary:=int(math.Round(primaryRatio))
   sub=primary*max(1,int(math.Ceil(float64(sub)/float64(primary))))
  }
 }
 pixelStep:=step*unitPixels
 if !rulerFinite(pixelStep)||pixelStep<=0{return nil}
 first:=math.Max(0,math.Ceil((start-origin)/pixelStep-1e-10))
 last:=math.Floor((stop-origin)/pixelStep+1e-10)
 if !rulerFinite(first)||!rulerFinite(last)||last<first||last>1<<52||last-first>=maxLayoutRulerTicks{return nil}
 ticks:=make([]layoutRulerTick,0,int(last-first)+1)
 for i:=int64(first);i<=int64(last);i++{
  value:=float64(i)*step
  distance:=value*points
  pixel:=origin+distance*scale
  if !rulerFinite(pixel)||!rulerFinite(distance){return nil}
  // Small floating errors at an edge must not draw outside clipping.
  if pixel<start-1e-7||pixel>stop+1e-7||distance>length+1e-7{continue}
  ticks=append(ticks,layoutRulerTick{min(stop,max(start,pixel)),min(length,distance),value,i%int64(sub)==0})
 }
 return ticks
}

// Resolve the displayed page through the reader's source order. The
// geometry snapshot has intrinsic rotation; draft rotation is separate.
// No nominal page-size fallback is accepted. Actual painted bounds are
// supplied by the caller so pixel rounding and pan are preserved.
func readerLayoutRulerPage(pages []readerPageGeometry,order,rotations []int,index int,box string,bounds searchRect,expected pageSize)(layoutRulerPage,bool){
 if index<0||index>=len(order){return layoutRulerPage{},false}
 source:=order[index]
 if source<1||source>len(rotations){return layoutRulerPage{},false}
 b,u,intrinsic,ok:=readerGeometryForPage(pages,source,box)
 draft:=rotations[source-1]
 if !ok||draft%90!=0{return layoutRulerPage{},false}
 p,ok:=newLayoutRulerPageWithUnit(bounds,searchRect(b.bounds),(intrinsic+draft%360)%360,u)
 if !ok||p.size!=expected{return layoutRulerPage{},false}
 return p,true
}

// Display-relative physical coordinates, origin at the top-left.
// These are distances in points (72/in), not absolute PDF coordinates.
func (p layoutRulerPage) screenToPhysical(s textPoint)(textPoint,bool){
 if !rulerRectValid(p.bounds)||!rulerFinite(p.size.width)||!rulerFinite(p.size.height)||p.size.width<=0||p.size.height<=0||!rulerFinite(s[0])||!rulerFinite(s[1])||s[0]<p.bounds[0]||s[0]>p.bounds[2]||s[1]<p.bounds[1]||s[1]>p.bounds[3]{return textPoint{},false}
 return textPoint{(s[0]-p.bounds[0])/(p.bounds[2]-p.bounds[0])*p.size.width,(s[1]-p.bounds[1])/(p.bounds[3]-p.bounds[1])*p.size.height},true
}
func (p layoutRulerPage) physicalToScreen(q textPoint)(textPoint,bool){
 if !rulerRectValid(p.bounds)||!rulerFinite(p.size.width)||!rulerFinite(p.size.height)||p.size.width<=0||p.size.height<=0||!rulerFinite(q[0])||!rulerFinite(q[1])||q[0]<0||q[0]>p.size.width||q[1]<0||q[1]>p.size.height{return textPoint{},false}
 return textPoint{p.bounds[0]+q[0]/p.size.width*(p.bounds[2]-p.bounds[0]),p.bounds[1]+q[1]/p.size.height*(p.bounds[3]-p.bounds[1])},true
}
