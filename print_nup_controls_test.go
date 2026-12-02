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
