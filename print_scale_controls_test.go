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
