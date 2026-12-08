package main

import "testing"

func TestPrintNUpIconGrid(t *testing.T){
 for _,n:=range printNUpChoices{
  c,r,ok:=printNUpIconGrid(n,false)
  lc,lr,ok2:=printNUpIconGrid(n,true)
  if !ok||!ok2||c*r!=n||lc!=r||lr!=c{t.Fatal(n,c,r,lc,lr)}
 }
 for _,n:=range []int{0,3,5,17}{if _,_,ok:=printNUpIconGrid(n,false);ok{t.Fatal(n)}}
}

func TestPrintNUpGapDraft(t *testing.T){
 for _,tc:=range []struct{raw string;want float64;ok bool}{{"0",0,true},{"4,5",4.5,true},{" 7.25 ",7.25,true},{"",0,false},{"-1",0,false},{"NaN",0,false},{"1e2",0,false},{"2 mm",0,false},{"1,2.3",0,false}}{
  v,ok:=parsePrintNUpGap(tc.raw);if ok!=tc.ok||ok&&v!=tc.want{t.Fatal(tc,v,ok)}
 }
 if printNUpGapStep("4,5",0,1,true)!="5,5"||printNUpGapStep("0",0,-1,false)!="0"||printNUpGapStep("bad",2,1,false)!="3"{t.Fatal("step")}
 g:=printNUpGaps{4,5}
 if effectivePrintNUpGaps(1,g)!=(printNUpGaps{})||effectivePrintNUpGaps(4,g)!=g{t.Fatal("remembered gap")}
}

func TestPrintNUpGapUnits(t *testing.T){
 for _,u:=range measurementUnitChoices(){
  raw:=printGapUnitText(25.4,u,true)
  if v,ok:=parsePrintGapUnit(raw,u);!ok||v<25.399999||v>25.400001{t.Fatal(u,raw,v,ok)}
  mm:=1.23456789
  if v,ok:=printGapUnitDraft(printGapUnitText(mm,u,true),mm,u,true);!ok||v!=mm{t.Fatal(u,v,ok)}
 }
 if _,ok:=parsePrintGapUnit("-1",measureInch);ok{t.Fatal("negative")}
}
