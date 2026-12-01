package main

import (
 "math"
 "testing"
)

func TestPrintNUpGridAndPlacement(t *testing.T){
 for _,m:=range []printPaperMetrics{
  {2481,3509,40,60,2401,3389,300,300},
  {3509,2481,60,40,3389,2401,300,300},
  {4961,1755,80,30,4801,1695,600,150}, // physical portrait despite pixel aspect
 }{
  for _,n:=range []int{1,2,4,6,9,16}{
   dims:=make([][2]float64,2*n+1)
   for i:=range dims{if i%2==0{dims[i]=[2]float64{595,842}}else{dims[i]=[2]float64{842,595}}}
   plan,ok:=planPrintNUp(m,dims,printScaleSettings{},n)
   if !ok||plan.columns*plan.rows!=n||len(plan.sides)!=3{t.Fatal(m,n,plan,ok)}
   portrait:=float64(m.paperW)/float64(m.dpiX)<=float64(m.paperH)/float64(m.dpiY)
   if n==2||n==6{if (plan.rows>plan.columns)!=portrait{t.Fatal("physical orientation",m,n)}}
   count:=0
   for k,side:=range plan.sides{
    want:=n;if k==2{want=1}
    if len(side.cells)!=want{t.Fatal("last side",n,k)}
    for _,cell:=range side.cells{
     p,b:=cell.placement,cell.bounds
     if cell.index!=count||b.left<0||b.top<0||b.right>m.areaW||b.bottom>m.areaH||b.right<=b.left||b.bottom<=b.top{t.Fatal(cell)}
     if p.x<b.left||p.y<b.top||p.x+p.width>b.right||p.y+p.height>b.bottom||p.paperX!=m.offsetX+p.x||p.paperY!=m.offsetY+p.y{t.Fatal("cell clipping or origin",cell)}
     if printPlacementClipped(m,p)||p.rasterPixels<400||p.rasterPixels>4096{t.Fatal(cell)}
     for _,other:=range side.cells{
      if other.index!=cell.index&&max(b.left,other.bounds.left)<min(b.right,other.bounds.right)&&max(b.top,other.bounds.top)<min(b.bottom,other.bounds.bottom){t.Fatal("overlap")}
     }
     count++
    }
   }
   if count!=len(dims)||plan.sides[2].cells[0].bounds!=plan.sides[0].cells[0].bounds{t.Fatal("sequence or partial side")}
   last:=plan.sides[0].cells[n-1].bounds
   if last.right!=m.areaW||last.bottom!=m.areaH{t.Fatal("lost edge pixels")}
  }
 }
}
func TestPrintNUpSingleCompatibility(t *testing.T){
 m:=printPaperMetrics{2400,1800,100,60,2200,1680,300,150}
 dims:=[][2]float64{{72,144},{1200,144},{595,842}}
 for _,settings:=range []printScaleSettings{{mode:printScaleFit},{mode:printScaleActual},{mode:printScaleCustom,percent:125}}{
  old,ok:=planPrintPagesScaled(m,dims,settings)
  plan,ok2:=planPrintNUp(m,dims,settings,1)
  if !ok||!ok2||len(plan.sides)!=len(old){t.Fatal("single failed")}
  for i,s:=range plan.sides{if len(s.cells)!=1||s.cells[0].placement!=old[i]||s.cells[0].index!=i{t.Fatal("single changed",s,old[i])}}
 }
}
func TestPrintNUpRejectInvalid(t *testing.T){
 m:=printPaperMetrics{2400,1800,100,60,2200,1680,300,150}
 dims:=[][2]float64{{595,842}}
 for _,n:=range []int{-1,0,3,5,8,17,1000000}{if _,ok:=planPrintNUp(m,dims,printScaleSettings{},n);ok{t.Fatal(n)}}
 for _,s:=range []printScaleSettings{{mode:printScaleActual},{mode:printScaleCustom,percent:50},{mode:99}}{if _,ok:=planPrintNUp(m,dims,s,4);ok{t.Fatal(s)}}
 for _,d:=range [][][2]float64{nil,{{595,842},{0,1}},{{math.NaN(),842}},{{595,math.Inf(1)}}}{if p,ok:=planPrintNUp(m,d,printScaleSettings{},4);ok||len(p.sides)!=0{t.Fatal("partial plan accepted",d)}}
 m.areaW=1
 if _,ok:=planPrintNUp(m,dims,printScaleSettings{},16);ok{t.Fatal("empty cell")}
}
