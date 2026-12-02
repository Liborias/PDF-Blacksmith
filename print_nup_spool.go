package main

import "errors"

var errPrintSpoolPlan=errors.New("Neplatný plán tiskových stran.")

// Validate the complete plan before starting the print job. The flat
// projection remains for existing raster requests, but cannot disagree
// with the cell geometry that both preview and spool consume.
func validPrintSpoolPlan(m printPaperMetrics,plan printNUpPlan,placements []printPlacement,pageCount int)bool{
 if pageCount<=0||len(placements)!=pageCount||plan.columns<1||plan.columns>4||plan.rows<1||plan.rows>4{return false}
 n:=plan.columns*plan.rows
 geometry,ok:=printNUpGeometry(m,n,plan.gaps)
 if !ok||geometry.cols!=plan.columns||geometry.rows!=plan.rows||len(plan.sides)!=(pageCount-1)/n+1{return false}
 index:=0
 for _,side:=range plan.sides{
  if len(side.cells)!=min(n,pageCount-index){return false}
  for slot,cell:=range side.cells{
   p:=cell.placement
   if cell.index!=index||p!=placements[index]||cell.bounds!=geometry.cell(slot){return false}
   if !finitePositivePrintValue(p.scale)||p.rasterPixels<400||p.rasterPixels>4096{return false}
   b,ok:=printNUpVisibleBounds(m,cell)
   if !ok||p.paperX!=m.offsetX+p.x||p.paperY!=m.offsetY+p.y{return false}
   if n>1&&(b.right-b.left!=p.width||b.bottom-b.top!=p.height){return false}
   index++
  }
 }
 return index==pageCount
}

// Caller owns StartDoc/EndDoc/AbortDoc. Each logical printed side gets
// one StartPage/EndPage, regardless of occupancy. Render just one raster
// at a time; the first is prepared before StartPage as in one-up printing.
// Stop on the first failure without ending an incomplete side.
func runPrintSpoolSides[T any](plan printNUpPlan,current func()bool,render func(printNUpCell)(T,error),start func()error,draw func(printNUpCell,T)error,end func()error)error{
 stale:=errors.New("Vstupní PDF se při tisku změnilo. Otevřete je znovu.")
 if len(plan.sides)==0{return errPrintSpoolPlan}
 for _,side:=range plan.sides{
  if len(side.cells)==0||len(side.cells)>16{return errPrintSpoolPlan}
  for i,cell:=range side.cells{
   if !current(){return stale}
   bitmap,err:=render(cell)
   if err!=nil{return err}
   if !current(){return stale}
   if i==0{if err:=start();err!=nil{return err}}
   if !current(){return stale}
   if err:=draw(cell,bitmap);err!=nil{return err}
  }
  if !current(){return stale}
  if err:=end();err!=nil{return err}
 }
 if !current(){return stale}
 return nil
}
