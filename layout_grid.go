package main

import "math"

const layoutGridMajorPoints = 5 * 72.0 / 25.4
const layoutGridMinorPoints = layoutGridMajorPoints / 5

// Coarse to fine divisions, in the selected physical unit.
func layoutGridDivisions(unit measurementUnit) [4]float64 {
 switch unit.normalized() {
 case measureCentimetre: return [4]float64{1,.5,.1,.02}
 case measureInch: return [4]float64{1,.5,.125,1.0/32}
 case measurePoint: return [4]float64{72,12,1,.2}
 case measurePica: return [4]float64{6,1,.5,1.0/6}
 case measurePixel: return [4]float64{100,10,5,1}
 default: return [4]float64{10,5,1,.2}
 }
}
func layoutGridSpacingLabels(unit measurementUnit, locale uiLocale) (major, minor string) {
 unit=unit.normalized()
 d:=layoutGridDivisions(unit)
 label:=func(value float64)string{
  points,_:=unit.toPoints(value)
  text,_:=formatMeasurementPoints(points,unit,locale==uiCzech)
  prefix:=""
  if unit==measureInch&&value==1.0/32||unit==measurePica&&value==1.0/6{prefix="≈ "}
  return prefix+text+" "+unit.symbol()
 }
 return label(d[0]),label(d[3])
}

// Select the finest legible subdivision; anchor all levels at page origin.
type layoutGridTier uint8
const (gridFine layoutGridTier=iota; gridSecondary; gridPrimary)

// Shared by drawing and snapping. Round only when painting a pixel.
func adaptiveGridPitch(pixels,points,gap float64,unit measurementUnit)(d [4]float64,scale float64,level int,step float64){
 unit=unit.normalized()
 d=layoutGridDivisions(unit)
 scale=pixels/points*unit.pointsPerUnit()
 if scale<=0||!measurementFinite(scale){return}
 gap=max(1,gap)
 for i:=1;i<len(d);i++{if d[i]*scale>=gap{level=i}}
 step=d[level]*scale
 if step<gap{step*=math.Ceil(gap/step)}
 return
}

func visitAdaptiveLayoutGridLines(start,end,clipStart,clipEnd int32,pagePoints,minimumGap float64,unit measurementUnit,visit func(int32,layoutGridTier)){
 if start>=end||pagePoints<=0||!measurementFinite(pagePoints)||!measurementFinite(minimumGap){return}
 clipStart,clipEnd=max(start+1,clipStart),min(end,clipEnd)
 if clipStart>=clipEnd{return}
 d,scale,level,step:=adaptiveGridPitch(float64(end)-float64(start),pagePoints,minimumGap,unit)
 if step<=0||!measurementFinite(step){return}

 origin:=float64(start)
 first:=max(1,math.Ceil((float64(clipStart)-origin-.5)/step))
 for i:=first;;i++{
  pos:=origin+math.Round(i*step)
  if pos>=float64(clipEnd){break}
  if pos>=float64(clipStart){
   tier:=gridFine
   multiple:=func(interval float64)bool{q:=i*step/(interval*scale);return math.Abs(q-math.Round(q))<1e-7}
   if level==0||multiple(d[0]){tier=gridPrimary}else if multiple(d[1])||(level>1&&multiple(d[level-1])){tier=gridSecondary}
   visit(int32(pos),tier)
  }
 }
}

// Resolve the grid's existing semantic help keys using unit-aware
// catalog patterns. Other controls continue to resolve their own keys.
func layoutGridMeasurementHelp(locale uiLocale, unit measurementUnit, key uiMessage) (string, bool) {
 var pattern uiMessage
 switch key {
 case uiLayoutGridHelp, uiIconHelpGridDefault, uiIconHelpGridToggle:
  pattern = "win32.LayoutHelp.GridSpacing"
 case uiIconHelpGridShown:
  pattern = "win32.LayoutHelp.GridSpacingShown"
 case "win32.LayoutHelp.ShowGrid":
  pattern = "win32.LayoutHelp.ShowGridUnits"
 case "win32.LayoutHelp.HideGrid":
  pattern = "win32.LayoutHelp.HideGridUnits"
 default:
  return "", false
 }
 major, minor := layoutGridSpacingLabels(unit, locale)
 return locale.formatMessage(localizedMessage{key: pattern, args: []any{major, minor}}), true
}

// Visit only the visible interior lines. At low zoom skip dense divisions
// while keeping the grid anchored to the page, even when the page is panned.
func visitLayoutGridLines(start, end, clipStart, clipEnd int32, pagePoints, minimumGap float64, visit func(int32, bool)) {
	if start >= end || pagePoints <= 0 {
		return
	}
	clipStart, clipEnd = max(start+1, clipStart), min(end, clipEnd)
	if clipStart >= clipEnd {
		return
	}
	origin := float64(start)
	step := (float64(end) - origin) * layoutGridMajorPoints / pagePoints
	if step <= 0 || math.IsNaN(step) || math.IsInf(step, 0) {
		return
	}
	minimumGap = max(1, minimumGap)
	majorEvery := 1
	if step/5 >= minimumGap {
		step /= 5
		majorEvery = 5
	} else if step < minimumGap {
		step *= math.Ceil(minimumGap / step)
	}
	first := max(1, int(math.Ceil((float64(clipStart)-origin-0.5)/step)))
	for index := first; ; index++ {
		position := origin + math.Round(float64(index)*step)
		if position >= float64(clipEnd) {
			break
		}
		visit(int32(position), index%majorEvery == 0)
	}
}
