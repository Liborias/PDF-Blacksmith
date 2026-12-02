package main

import "testing"

func TestPrintNUpPreviewBatchPlan(t *testing.T){
 m:=printPaperMetrics{2481,3509,40,60,2401,3389,300,300}
 for _,n:=range []int{1,2,4,6,9,16}{
  dims:=make([][2]float64,n+1)
  for i:=range dims{dims[i]=[2]float64{595,842}}
  plan,ok:=planPrintNUp(m,dims,printScaleSettings{},n)
  if !ok{t.Fatal(n)}
  placements,ok:=printPlanPlacements(plan,len(dims))
  if !ok||len(placements)!=len(dims){t.Fatal(n)}
  for side:=0;side<2;side++{
   batch,ok:=planPrintPreviewSide(plan,side,len(dims))
   want:=n;if side==1{want=1}
   if !ok||len(batch)!=want{t.Fatal(n,side,batch)}
   pixels:=0
   for i,c:=range batch{
    if c.index!=side*n+i||c.pixels<400||c.pixels>1200{t.Fatal(c)}
    pixels+=c.pixels*c.pixels
    if n==1&&c.pixels!=printPreviewRasterTarget(placements[c.index].rasterPixels){t.Fatal("single target changed")}
   }
   if pixels>maxPrintPreviewSidePixels{t.Fatal("budget",pixels)}
  }
  if _,ok:=planPrintPreviewSide(plan,2,len(dims));ok{t.Fatal("invalid side")}
  if _,ok:=printPlanPlacements(plan,len(dims)+1);ok{t.Fatal("incomplete projection")}
  plan.sides[0].cells[0].index=1
  if _,ok:=printPlanPlacements(plan,len(dims));ok{t.Fatal("wrong order")}
  if _,ok:=planPrintPreviewSide(plan,0,len(dims));ok{t.Fatal("wrong cell")}
 }
}

func TestPrintNUpPreviewBatchAtomic(t *testing.T){
 cells:=[]printPreviewCellRequest{{0,600},{1,600},{2,600}}
 current:=true
 calls:=0
 render:=func(c printPreviewCellRequest)(int,int,int,bool){calls++;return c.index,600,400,true}
 result,ok:=renderPrintPreviewBatch(cells,func()bool{return current},render)
 if !ok||calls!=3||len(result)!=3||result[2]!=2{t.Fatal(result,calls)}
 calls=0
 result,ok=renderPrintPreviewBatch(cells,func()bool{return current},func(c printPreviewCellRequest)(int,int,int,bool){
  calls++;if c.index==1{current=false};return c.index,600,400,true
 })
 if ok||result!=nil||calls!=2{t.Fatal("partial stale batch",result,calls)}
 current=true
 for _,bad:=range []struct{w,h int;ok bool}{{601,400,true},{600,0,true},{600,400,false}}{
  result,ok=renderPrintPreviewBatch(cells,func()bool{return current},func(c printPreviewCellRequest)(int,int,int,bool){
   if c.index==1{return c.index,bad.w,bad.h,bad.ok};return c.index,600,400,true
  })
  if ok||result!=nil{t.Fatal("partial invalid batch",bad)}
 }
 large:=make([]printPreviewCellRequest,16)
 for i:=range large{large[i]=printPreviewCellRequest{i,1200}}
 result,ok=renderPrintPreviewBatch(large,func()bool{return true},func(c printPreviewCellRequest)(int,int,int,bool){return c.index,1200,1200,true})
 if ok||result!=nil{t.Fatal("aggregate budget bypass")}
}


func TestPrintNUpCellClip(t *testing.T){
 m:=printPaperMetrics{2400,1800,100,60,2200,1680,300,150}
 p:=printPlacement{x:-10,y:15,width:1200,height:900}
 c:=printNUpCell{bounds:printClipBounds{0,0,1100,840},placement:p}
 b,ok:=printNUpVisibleBounds(m,c)
 if !ok||b!=(printClipBounds{0,15,1100,840}){t.Fatal(b,ok)}
 // The destination extends to (1190,915), so this cell still intersects.
 c.bounds=printClipBounds{1100,840,2200,1680}
 b,ok=printNUpVisibleBounds(m,c)
 if !ok||b!=(printClipBounds{1100,840,1190,915}){t.Fatal("partial intersection",b,ok)}
 // Move the cell beyond both destination edges for a true disjoint case.
 c.bounds=printClipBounds{1200,920,2200,1680}
 if _,ok:=printNUpVisibleBounds(m,c);ok{t.Fatal("content outside cell")}
 // A touching boundary alone has zero drawable area.
 c.bounds=printClipBounds{1190,840,2200,1680}
 if _,ok:=printNUpVisibleBounds(m,c);ok{t.Fatal("edge contact is not visible")}
 c.bounds=printClipBounds{-1,0,1100,840}
 if _,ok:=printNUpVisibleBounds(m,c);ok{t.Fatal("invalid cell")}
 for _,settings:=range []printScaleSettings{{mode:printScaleFit},{mode:printScaleActual},{mode:printScaleCustom,percent:125}}{
  plan,ok:=planPrintNUp(m,[][2]float64{{595,842}},settings,1)
  if !ok{t.Fatal(settings)}
  cell:=plan.sides[0].cells[0]
  want,valid:=printVisibleBounds(m,cell.placement)
  got,valid2:=printNUpVisibleBounds(m,cell)
  if got!=want||valid!=valid2{t.Fatal("single clipping changed",settings,got,want)}
 }
}
func TestPrintNUpPreviewReady(t *testing.T){
 a,b:=1,2
 for _,c:=range []struct{n int; data []*int;want bool}{
  {0,nil,false},{1,nil,false},{2,[]*int{&a},false},{2,[]*int{&a,nil},false},
  {1,[]*int{&a,&b},false},{1,[]*int{&a},true},{2,[]*int{&a,&b},true},
  {17,make([]*int,17),false},
 }{if printPreviewBatchReady(c.n,c.data)!=c.want{t.Fatal(c)}}
}
