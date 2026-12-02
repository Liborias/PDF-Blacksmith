package main

import (
 "errors"
 "math"
 "strconv"
 "strings"
)
var errPrintScaleValue=errors.New("invalid print scale percentage")
var errPrintScaleGeometry=errors.New("print scale geometry unavailable")

// Decimal comma or dot, no scientific notation, grouping or percent suffix.
func parsePrintScalePercent(raw string)(float64,error){
 s:=strings.TrimSpace(raw)
 if len(s)==0||len(s)>16{return 0,errPrintScaleValue}
 dots,digits:=0,0
 for _,c:=range s{
  switch {
  case c=='.'||c==',':dots++
  case c>='0'&&c<='9':digits++
  default:return 0,errPrintScaleValue
  }
 }
 if dots>1||digits==0{return 0,errPrintScaleValue}
 v,err:=strconv.ParseFloat(strings.ReplaceAll(s,",","."),64)
 if err!=nil||!finitePositivePrintValue(v)||v<1||v>1000{return 0,errPrintScaleValue}
 return v,nil
}
func printClippedPageCount(m printPaperMetrics,placements []printPlacement)int{
 count:=0
 for _,p:=range placements{if printPlacementClipped(m,p){count++}}
 return count
}


// Keep validation/clipping status visible; only the custom field's row
// is removed. All positions are in the same scaled pixel coordinates.
func printScaleLayoutOffset(custom bool,delta int)int{
 if custom{return 0}
 return max(0,delta)
}


// Arrow steps are percentage points, not a rescaling multiplier.
func stepPrintScalePercent(raw string,step int)string{
 v,err:=parsePrintScalePercent(raw)
 if err!=nil{v=100}
 v=max(1,min(1000,v+float64(step)))
 v=math.Round(v*1000000)/1000000
 return strconv.FormatFloat(v,'f',-1,64)
}


// Common manual reproduction ratios; the decimal ISO A-series ratios
// are rounded linear approximations, not an automatic fit-to-paper mode.
// Helpers use one-based preset IDs; native editable combo rows are zero-based.
var printScalePresets = [...]float64{25,50,70.7,75,90,95,100,110,125,141.4,150,200,300,400}

func printScalePresetIndex(raw string)int{
 v,err:=parsePrintScalePercent(raw)
 if err!=nil{return 0}
 for i,p:=range printScalePresets{if v==p{return i+1}}
 return 0
}

func printScalePresetText(index int,decimalComma bool)(string,bool){
 if index<1||index>len(printScalePresets){return "",false}
 s:=strconv.FormatFloat(printScalePresets[index-1],'f',-1,64)
 if decimalComma{s=strings.ReplaceAll(s,".",",")}
 return s,true
}

func printScaleDraftValue(raw string)float64{
 v,err:=parsePrintScalePercent(raw)
 if err!=nil{return 0}
 return v
}
func localizedPrintScaleStep(raw string,step int,decimalComma bool)string{
 s:=stepPrintScalePercent(raw,step)
 if decimalComma{s=strings.ReplaceAll(s,".",",")}
 return s
}

// Explicit scale selection has priority over the grid. A remembered
// valid custom percentage survives temporary invalid edit text.
func printNUpScaleSelection(perSide int,mode printScaleMode,raw string,lastValid float64)(printScaleSettings,int,bool){
 switch perSide{case 1,2,4,6,9,16:default:return printScaleSettings{},0,false}
 switch mode{
 case printScaleFit:return printScaleSettings{mode:mode},perSide,true
 case printScaleActual:return printScaleSettings{mode:mode},1,true
 case printScaleCustom:
  v:=printScaleDraftValue(raw)
  if v==0{v=lastValid}
  if !finitePositivePrintValue(v)||v<1||v>1000{return printScaleSettings{},0,false}
  return printScaleSettings{mode:mode,percent:v},1,true
 }
 return printScaleSettings{},0,false
}
func localizedPrintScaleValue(value float64,decimalComma bool)string{
 s:=strconv.FormatFloat(value,'f',-1,64)
 if decimalComma{s=strings.ReplaceAll(s,".",",")}
 return s
}
