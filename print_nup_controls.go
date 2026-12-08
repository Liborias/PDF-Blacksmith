package main

import("strconv";"strings";"math")

var printNUpChoices=[6]int{1,2,4,6,9,16}
func printNUpIconGrid(n int,landscape bool)(int,int,bool){
 m:=printPaperMetrics{paperW:600,paperH:840,offsetX:0,offsetY:0,areaW:600,areaH:840,dpiX:72,dpiY:72}
 if landscape{m.paperW,m.paperH=m.paperH,m.paperW;m.areaW,m.areaH=m.areaH,m.areaW}
 return printNUpGrid(m,n)
}

// A bounded decimal editor: physical millimetres, no suffix or grouping.
func parsePrintNUpGap(raw string)(float64,bool){
 s:=strings.TrimSpace(raw)
 if len(s)==0||len(s)>16{return 0,false}
 dots,digits:=0,0
 for _,c:=range s{
  switch{case c=='.'||c==',':dots++;case c>='0'&&c<='9':digits++;default:return 0,false}
 }
 if dots>1||digits==0{return 0,false}
 v,err:=strconv.ParseFloat(strings.ReplaceAll(s,",","."),64)
 return v,err==nil&&!math.IsNaN(v)&&!math.IsInf(v,0)&&v>=0
}
func printNUpGapText(v float64,comma bool)string{
 s:=strconv.FormatFloat(v,'f',-1,64)
 if comma{s=strings.ReplaceAll(s,".",",")}
 return s
}
func printNUpGapStep(raw string,confirmed float64,step int,comma bool)string{
 v,ok:=parsePrintNUpGap(raw);if !ok{v=confirmed}
 v=math.Max(0,math.Round((v+float64(step))*1000000)/1000000)
 return printNUpGapText(v,comma)
}
func effectivePrintNUpGaps(n int,g printNUpGaps)printNUpGaps{
 if n<=1{return printNUpGaps{}}
 return g
}

func printGapUnitText(mm float64,u measurementUnit,comma bool)string{
 v,ok:=u.fromPoints(mm*measurementPointsPerInch/measurementMMPerInch)
 if !ok{return ""}
 s,ok:=formatMeasurementPoints(mm*measurementPointsPerInch/measurementMMPerInch,u,comma);if !ok{return ""};_ = v;return s
}
func parsePrintGapUnit(raw string,u measurementUnit)(float64,bool){
 v,ok:=parsePrintNUpGap(raw);if !ok{return 0,false}
 p,ok:=u.toPoints(v);if !ok{return 0,false}
 mm:=p*measurementMMPerInch/measurementPointsPerInch
 return mm,measurementFinite(mm)
}
func printGapUnitDraft(raw string,confirmed float64,u measurementUnit,comma bool)(float64,bool){
 if raw==printGapUnitText(confirmed,u,comma){return confirmed,true}
 return parsePrintGapUnit(raw,u)
}
func printGapUnitStep(raw string,confirmed float64,u measurementUnit,step int,comma bool)string{
 v,ok:=parsePrintNUpGap(raw);if !ok{v,_=u.fromPoints(confirmed*measurementPointsPerInch/measurementMMPerInch)}
 delta:=1.0
 switch u{case measureCentimetre,measureInch:delta=0.1;case measurePica:delta=0.5}
 return printNUpGapText(math.Max(0,math.Round((v+float64(step)*delta)*1000000)/1000000),comma)
}
