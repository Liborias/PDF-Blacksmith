package main

import "math"

// The same side plan supplies the preview and the future spool path.
// The current spool still consumes the flat compatibility projection.
func printPlanPlacements(plan printNUpPlan,pageCount int)([]printPlacement,bool){
 if pageCount<=0||len(plan.sides)==0{return nil,false}
 out:=make([]printPlacement,0,pageCount)
 for _,side:=range plan.sides{
  if len(side.cells)==0||len(side.cells)>16{return nil,false}
  for _,cell:=range side.cells{
   if cell.index!=len(out)||len(out)>=pageCount{return nil,false}
   out=append(out,cell.placement)
  }
 }
 if len(out)!=pageCount{return nil,false}
 return out,true
}

type printPreviewCellRequest struct {
 index,pixels int
}

const maxPrintPreviewSidePixels=4194304

func printPreviewCellLimit(n int) (int, bool) {
 switch n{case 1,2,4,6,9,16:default:return 0,false}
 return int(math.Sqrt(float64(maxPrintPreviewSidePixels/n))),true
}

// Cap the long edge for each cell so that even square rasters use
// at most the side budget in aggregate. The final partial side gets
// the same cap as full sides, based on the configured grid size.
func planPrintPreviewSide(plan printNUpPlan,sideIndex,pageCount int)([]printPreviewCellRequest,bool){
 n:=plan.columns*plan.rows
 capPixels,ok:=printPreviewCellLimit(n)
 if !ok{return nil,false}
 if sideIndex<0||sideIndex>=len(plan.sides)||pageCount<=0{return nil,false}
 cells:=plan.sides[sideIndex].cells
 if len(cells)==0||len(cells)>n{return nil,false}
 out:=make([]printPreviewCellRequest,0,len(cells))
 for i,c:=range cells{
  if c.index!=sideIndex*n+i||c.index<0||c.index>=pageCount||c.placement.rasterPixels<400||c.placement.rasterPixels>4096{return nil,false}
  out=append(out,printPreviewCellRequest{c.index,min(capPixels,printPreviewRasterTarget(c.placement.rasterPixels))})
 }
 return out,true
}

// Render all cells, or publish nothing. The caller supplies immutable
// requests, source/generation checks and decoded raster validation.
// The budget is checked on actual dimensions as well as requested ones.
func renderPrintPreviewBatch[T any](cells []printPreviewCellRequest,current func()bool,render func(printPreviewCellRequest)(T,int,int,bool))([]T,bool){
 if len(cells)==0||len(cells)>16{return nil,false}
 result:=make([]T,0,len(cells))
 remaining:=maxPrintPreviewSidePixels
 for _,cell:=range cells{
  if !current(){return nil,false}
  if cell.pixels<400||cell.pixels>1200{return nil,false}
  bitmap,w,h,ok:=render(cell)
  if !ok||!validPrintPreviewBitmap(w,h)||w>cell.pixels||h>cell.pixels||w>remaining/h||!current(){return nil,false}
  remaining-=w*h
  result=append(result,bitmap)
 }
 if !current(){return nil,false}
 return result,true
}


// Shared clipping for preview and the future spool. Keep the original
// destination size: clipping is not a second fit or a resampling step.
func printNUpVisibleBounds(m printPaperMetrics,cell printNUpCell)(printClipBounds,bool){
 b,ok:=printVisibleBounds(m,cell.placement)
 c:=cell.bounds
 if !ok||c.left<0||c.top<0||c.right>m.areaW||c.bottom>m.areaH||c.right<=c.left||c.bottom<=c.top{return printClipBounds{},false}
 b=printClipBounds{max(b.left,c.left),max(b.top,c.top),min(b.right,c.right),min(b.bottom,c.bottom)}
 return b,b.right>b.left&&b.bottom>b.top
}

func printPreviewBatchReady[T any](expected int,bitmaps []*T)bool{
 if expected<=0||expected>16||len(bitmaps)!=expected{return false}
 for _,b:=range bitmaps{if b==nil{return false}}
 return true
}
