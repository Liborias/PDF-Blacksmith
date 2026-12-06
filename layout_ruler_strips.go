package main

import (
 "math"
 "strconv"
)

// Each reader receives its own available rectangle, after toolbars,
// thumbnails and dock reservations. All coordinates are device pixels.
type rulerStripLayout struct {
 canvas, horizontal, vertical, corner searchRect
 visible bool
}
func planRulerStrips(available searchRect, enabled, overview bool, stripWidth, stripHeight, minCanvas float64) rulerStripLayout {
 p:=rulerStripLayout{canvas:available}
 if !enabled||overview||!rulerRectValid(available)||!rulerFinite(stripWidth)||!rulerFinite(stripHeight)||!rulerFinite(minCanvas)||stripWidth<=0||stripHeight<=0||minCanvas<=0{return p}
 l,t,r,b:=available[0],available[1],available[2],available[3]
 x,y:=l+stripWidth,t+stripHeight
 if !rulerFinite(x)||!rulerFinite(y)||x<=l||y<=t||r-x<minCanvas||b-y<minCanvas{return p}
 return rulerStripLayout{canvas:searchRect{x,y,r,b},horizontal:searchRect{x,t,r,y},vertical:searchRect{l,y,x,b},corner:searchRect{l,t,x,y},visible:true}
}

type rulerVisiblePage struct {
 index int // display index, not source number
 page layoutRulerPage
}
type rulerStripTicks struct {
 index int
 axis layoutRulerAxis
 ticks []layoutRulerTick
}

// The native caller supplies only visible pages, with verified geometry
// and actual painted bounds. Horizontal scale belongs to the active
// page; vertical scale restarts at each visible page in continuous mode.
// No fallback to a different page when the active one is not visible.
func planRulerStripTicks(plan rulerStripLayout,pages []rulerVisiblePage,active int,continuous bool,unit layoutRulerUnit,majorX,majorY,minorGap float64) []rulerStripTicks {
 if !plan.visible||!rulerRectValid(plan.canvas){return nil}
 var result []rulerStripTicks
 for _,entry:=range pages{
  p:=entry.page
  if !rulerRectValid(p.bounds)||p.bounds[2]<=plan.canvas[0]||p.bounds[0]>=plan.canvas[2]||p.bounds[3]<=plan.canvas[1]||p.bounds[1]>=plan.canvas[3]{continue}
  if entry.index==active{
   if ticks:=p.ticks(rulerHorizontal,unit,plan.canvas[0],plan.canvas[2],majorX,minorGap);len(ticks)>0{result=append(result,rulerStripTicks{entry.index,rulerHorizontal,ticks})}
  }
  if continuous||entry.index==active{
   if ticks:=p.ticks(rulerVertical,unit,plan.canvas[1],plan.canvas[3],majorY,minorGap);len(ticks)>0{result=append(result,rulerStripTicks{entry.index,rulerVertical,ticks})}
  }
 }
 return result
}

// Label budgets are measured in device pixels by the native font
// caller. Padding scales with DPI; no assumed fixed character width.
func rulerLabelGap(measuredExtent,scaledPadding float64) float64 {
 if !rulerFinite(measuredExtent)||!rulerFinite(scaledPadding)||measuredExtent<=0||scaledPadding<0{return 0}
 gap:=measuredExtent+scaledPadding
 if !rulerFinite(gap){return 0}
 return gap
}

// Fixed decimal representation avoids exponent notation and negative zero.
// The tick generator uses decimal steps down to 1e-9 and inch fractions.
func rulerTickLabel(value float64) string {
 if !rulerFinite(value)||value<0{return ""}
 if value==0{return "0"}
 return strconv.FormatFloat(value,'f',-1,64)
}

func rulerTickDisplayLabel(value float64) string {
 if !rulerFinite(value)||value<0{return ""}
 // Suppress binary floating-point noise in 1/2/5 subdivisions.
 if value<1e6 {value=math.Round(value*1e10)/1e10}
 return rulerTickLabel(value)
}

func rulerUnitLabel(unit layoutRulerUnit) string {
 switch unit {
 case rulerMillimetre:return "mm"
 case rulerCentimetre:return "cm"
 case rulerInch:return "in"
 case rulerPoint:return "pt"
 }
 return ""
}

// Logical dimensions follow the slim HTML ruler. The left strip is
// slightly wider to keep native horizontal three-digit labels readable.
const (
 rulerStripWidthDIP=30
 rulerStripHeightDIP=20
 rulerLabelFontDIP=10
 rulerMinorGapDIP=3
)

func rulerMarkLength(tier rulerMarkTier)int{
 switch tier{
 case rulerMarkMajor:return 8
 case rulerMarkHalf:return 5
 default:return 3
 }
}

type rulerPaintPalette struct{
 background,edge,label paletteColor
 marks [3]paletteColor
}

// Keep the strip close to the editor surround; no accent colour or
// fixed light background. Small ticks recede, long marks are stronger,
// and the numeric labels retain the approved muted-text role.
func layoutRulerPalette(colors uiPalette)rulerPaintPalette{
 blend:=func(a,b paletteColor,w float64)paletteColor{
  mix:=func(x,y uint8)uint8{return uint8(float64(x)*(1-w)+float64(y)*w+0.5)}
  return paletteColor{mix(a.red,b.red),mix(a.green,b.green),mix(a.blue,b.blue)}
 }
 bg:=blend(colors["editor"],colors["panel"],.30)
 ink:=colors["text"]
 return rulerPaintPalette{bg,blend(bg,ink,.18),colors["muted"],[3]paletteColor{
  blend(bg,ink,.55),blend(bg,ink,.65),blend(bg,ink,.76),
 }}
}

// Metric labels are integers, even when zoom is very high.
func rulerExtentLabel(unit layoutRulerUnit,extentPoints float64)string{
 value:=extentPoints/unit.pointsPerUnit()
 if unit==rulerMillimetre||unit==rulerCentimetre{value=math.Ceil(value)}
 return rulerTickDisplayLabel(value)
}
