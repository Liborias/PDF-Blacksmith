package main

import "errors"

type printScope int
const (
 printScopeAll printScope=iota
 printScopeCurrent
 printScopeSelected
 printScopeCustom
)
type printParity int
const (
 printParityAll printParity=iota
 printParityOdd
 printParityEven
)
var errEmptyPrintRange=errors.New("no pages in print range")
var errInvalidPrintRange=errors.New("invalid print range")

// Returns logical zero-based positions in document order, not source page
// numbers. Parity is evaluated before mapping to the PDF's source order.
func printRangePositions(count,current int,selected []int,scope printScope,custom string,parity printParity) ([]int,error) {
 if count<=0 || parity<printParityAll || parity>printParityEven {return nil,errInvalidPrintRange}
 included:=make([]bool,count)
 add:=func(i int)bool {if i<0 || i>=count{return false};included[i]=true;return true}
 switch scope {
 case printScopeAll:
  for i:=range included {included[i]=true}
 case printScopeCurrent:
  if !add(current){return nil,errInvalidPrintRange}
 case printScopeSelected:
  for _,i:=range selected {if !add(i){return nil,errInvalidPrintRange}}
 case printScopeCustom:
  pages,err:=parseExportPages(custom,count)
  if err!=nil {return nil,err}
  for _,n:=range pages {if !add(n-1){return nil,errInvalidPrintRange}}
 default:return nil,errInvalidPrintRange
 }
 var result []int
 for i,yes:=range included {
  if !yes || parity==printParityOdd && (i+1)%2==0 || parity==printParityEven && (i+1)%2!=0 {continue}
  result=append(result,i)
 }
 if len(result)==0 {return nil,errEmptyPrintRange}
 return result,nil
}
