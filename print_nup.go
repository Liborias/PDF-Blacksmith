package main

// Each sheet is one logical printed side, not a physical duplex leaf.
// Index refers to the selected logical page sequence, not a PDF page ID.
type printNUpCell struct {
 index int
 bounds printClipBounds // relative to printable DC
 placement printPlacement
}
type printNUpSide struct {
 cells []printNUpCell
}
type printNUpPlan struct {
 columns,rows int
 sides []printNUpSide
}

// Grid orientation uses physical paper dimensions, not device pixel aspect.
// No implicit page rotation: callers supply the already rotated PDF geometry.
func printNUpGrid(m printPaperMetrics,perSide int)(cols,rows int,ok bool){
 if !validPrintMetrics(m){return 0,0,false}
 switch perSide{
 case 1:cols,rows=1,1
 case 2:cols,rows=1,2
 case 4:cols,rows=2,2
 case 6:cols,rows=2,3
 case 9:cols,rows=3,3
 case 16:cols,rows=4,4
 default:return 0,0,false
 }
 if float64(m.paperW)/float64(m.dpiX)>float64(m.paperH)/float64(m.dpiY){cols,rows=rows,cols}
 if m.areaW<cols||m.areaH<rows{return 0,0,false}
 return cols,rows,true
}

// Partition the printable rectangle exactly, including odd device pixels.
// Bounds never overlap and retain the same grid on an incomplete last side.
func printNUpCellBounds(m printPaperMetrics,cols,rows,slot int)printClipBounds{
 col,row:=slot%cols,slot/cols
 return printClipBounds{
  m.areaW*col/cols,m.areaH*row/rows,
  m.areaW*(col+1)/cols,m.areaH*(row+1)/rows,
 }
}

// Pure geometry only. Multiple pages require fit-to-cell; an actual/custom
// scale cannot silently become a different physical scale. The UI must
// explicitly switch to fit or disallow the incompatible combination.
// No copies, blank duplex sides, driver N-up or spooling are introduced here.
func planPrintNUp(m printPaperMetrics,dimensions [][2]float64,settings printScaleSettings,perSide int)(printNUpPlan,bool){
 cols,rows,ok:=printNUpGrid(m,perSide)
 if !ok||len(dimensions)==0||perSide>1&&settings.mode!=printScaleFit{return printNUpPlan{},false}
 result:=printNUpPlan{columns:cols,rows:rows}
 for i,d:=range dimensions{
  slot:=i%perSide
  if slot==0{result.sides=append(result.sides,printNUpSide{})}
  b:=printNUpCellBounds(m,cols,rows,slot)
  // Reuse the single-page physical scale and raster budget with a cell
  // as the printable area. Translate back to the original DC coordinates.
  local:=m
  local.offsetX+=b.left
  local.offsetY+=b.top
  local.areaW=b.right-b.left
  local.areaH=b.bottom-b.top
  p,ok:=planPrintScaled(local,d[0],d[1],settings)
  if !ok{return printNUpPlan{},false}
  p.x+=b.left
  p.y+=b.top
  // paperX/paperY already include the cell offset via local metrics.
  side:=&result.sides[len(result.sides)-1]
  side.cells=append(side.cells,printNUpCell{index:i,bounds:b,placement:p})
 }
 return result,true
}
