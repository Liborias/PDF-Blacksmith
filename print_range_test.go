package main

import (
 "errors"
 "slices"
 "testing"
)
func TestPrintRangeLogicalPositions(t *testing.T) {
 for _,tc:=range []struct{
  scope printScope
  parity printParity
  text string
  want []int
 }{
  {printScopeAll,printParityAll,"",[]int{0,1,2,3,4,5}},
  {printScopeAll,printParityOdd,"",[]int{0,2,4}},
  {printScopeAll,printParityEven,"",[]int{1,3,5}},
  {printScopeCurrent,printParityEven,"",[]int{3}},
  {printScopeSelected,printParityOdd,"",[]int{0,4}},
  {printScopeCustom,printParityEven,"4–6, 2, 4",[]int{1,3,5}},
 }{
  got,err:=printRangePositions(6,3,[]int{4,0,1,4},tc.scope,tc.text,tc.parity)
  if err!=nil || !slices.Equal(got,tc.want){t.Fatalf("%+v: %v %v",tc,got,err)}
 }
 // Reordering source pages does not alter parity.
 source:=[]int{6,1,5,2,4,3}
 got,err:=printRangePositions(len(source),0,nil,printScopeCustom,"2-5",printParityOdd)
 if err!=nil || len(got)!=2 || source[got[0]]!=5 || source[got[1]]!=4 {t.Fatal("parity followed source indexes",got,err)}
}
func TestPrintRangeRejectsEmptyOrInvalid(t *testing.T) {
 for _,text:=range []string{"","0","7","5-2","1,,3","1-7","x"}{
  if got,err:=printRangePositions(6,0,nil,printScopeCustom,text,printParityAll);err==nil || len(got)!=0{t.Fatal("accepted",text,got)}
 }
 for _,scope:=range []printScope{printScopeCurrent,printScopeSelected,printScopeCustom}{
  if got,err:=printRangePositions(6,0,nil,scope,"1",printParityEven);!errors.Is(err,errEmptyPrintRange)||len(got)!=0{t.Fatal("empty accepted",scope,got,err)}
 }
 if _,err:=printRangePositions(6,0,[]int{6},printScopeSelected,"",printParityAll);!errors.Is(err,errInvalidPrintRange){t.Fatal("invalid position")}
}
