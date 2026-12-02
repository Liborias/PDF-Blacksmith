package main

import "testing"

func TestPrintScalePercentInput(t *testing.T){
 for s,want:=range map[string]float64{"1":1,"1000":1000,"100":100," 75,5 ":75.5,"125.25":125.25}{
  got,err:=parsePrintScalePercent(s);if err!=nil||got!=want{t.Fatal(s,got,err)}
 }
 for _,s:=range []string{"","0","0,9","1000.1","NaN","Inf","1e2","-10","+100","100%","1,2.3","1 000",".",","}{
  if _,err:=parsePrintScalePercent(s);err==nil{t.Fatal("invalid accepted",s)}
 }
}
func TestPrintClippedPageCount(t *testing.T){
 m:=printPaperMetrics{2400,1800,100,60,2200,1680,300,150}
 pages:=[][2]float64{{72,144},{1200,144},{72,1000},{72,144}}
 placements,ok:=planPrintPagesScaled(m,pages,printScaleSettings{mode:printScaleActual})
 if !ok||printClippedPageCount(m,placements)!=2{t.Fatal(placements,ok)}
 placements,ok=planPrintPages(m,pages)
 if !ok||printClippedPageCount(m,placements)!=0{t.Fatal("fit clipped")}
}


func TestPrintScaleLayoutOffset(t *testing.T){
 for _,delta:=range []int{58,73,87,116}{
  if printScaleLayoutOffset(true,delta)!=0||printScaleLayoutOffset(false,delta)!=delta{t.Fatal(delta)}
 }
 if printScaleLayoutOffset(false,-1)!=0{t.Fatal("negative offset")}
}


func TestPrintScaleStep(t *testing.T){
 for _,c:=range []struct{raw string;step int;want string}{{"100",1,"101"},{"100",-1,"99"},{"75,5",1,"76.5"},{"1",-1,"1"},{"1000",1,"1000"},{"",1,"101"}}{
  if got:=stepPrintScalePercent(c.raw,c.step);got!=c.want{t.Fatal(c,got)}
 }
}


func TestPrintScalePresets(t *testing.T){
 if len(printScalePresets)!=14{t.Fatal("unexpected presets")}
 for i,v:=range printScalePresets{
  if i>0&&v<=printScalePresets[i-1]{t.Fatal("unordered or duplicate",v)}
  for _,comma:=range []bool{false,true}{
   s,ok:=printScalePresetText(i+1,comma)
   parsed,err:=parsePrintScalePercent(s)
   if !ok||err!=nil||parsed!=v||printScalePresetIndex(s)!=i+1{t.Fatal(i,s,parsed,err)}
  }
 }
 for _,raw:=range []string{"","97.5","1000","100%","0","NaN"}{if printScalePresetIndex(raw)!=0{t.Fatal(raw)}}
 for _,i:=range []int{-1,0,len(printScalePresets)+1}{if _,ok:=printScalePresetText(i,false);ok{t.Fatal(i)}}
 if s,_:=printScalePresetText(3,true);s!="70,7"{t.Fatal(s)}
 if s,_:=printScalePresetText(10,false);s!="141.4"{t.Fatal(s)}
}

func TestPrintScaleEditableDraft(t *testing.T){
 for _,c:=range []struct{raw string;want float64}{{"70,7",70.7},{"141.4",141.4},{"97,25",97.25},{"",0},{"1001",0},{"100 %",0}}{
  if got:=printScaleDraftValue(c.raw);got!=c.want{t.Fatal(c,got)}
 }
 for _,c:=range []struct{raw string;step int;comma bool;want string}{{"70,7",1,true,"71,7"},{"70.7",-1,false,"69.7"},{"1000",1,true,"1000"},{"1",-1,true,"1"}}{
  if got:=localizedPrintScaleStep(c.raw,c.step,c.comma);got!=c.want{t.Fatal(c,got)}
 }
}
