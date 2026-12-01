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
