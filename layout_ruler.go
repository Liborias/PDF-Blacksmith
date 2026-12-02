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
 if !rulerRectValid(bounds)||!rulerRectValid(box)||rotation%90!=0{return layoutRulerPage{},false}
 rotation=(rotation%360+360)%360
 w,h:=box[2]-box[0],box[3]-box[1]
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

type layoutRulerUnit uint8
const (
 rulerMillimetre layoutRulerUnit=iota
 rulerCentimetre
 rulerInch
 rulerPoint
)
func (u layoutRulerUnit) pointsPerUnit()float64{
 switch u{
 case rulerMillimetre:return 72.0/25.4
 case rulerCentimetre:return 72.0/2.54
 case rulerInch:return 72
 case rulerPoint:return 1
 }
 return 0
}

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
 major,sub,ok:=rulerMajorInterval(unit,required)
 if !ok{return nil}
 step:=major/float64(sub)
 // Preserve major ticks and omit crowded subdivisions rather than
 // independently rounding ticks and allowing their positions to drift.
 if step*unitPixels<minorGap||(stop-start)/(step*unitPixels)>float64(maxLayoutRulerTicks-2){step,sub=major,1}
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
