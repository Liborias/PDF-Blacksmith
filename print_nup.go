package main

import "math"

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
 gaps printNUpGaps // physical inter-cell spacing, not outer margins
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

// Gap values are physical millimetres, independent of screen zoom,
// paper orientation and anisotropic printer DPI. A single-column or
// single-row grid has no gap on that axis, but retains the requested
// setting for future grid/orientation changes.
type printNUpGaps struct{xMM,yMM float64}

func (g printNUpGaps) valid()bool{
 return !math.IsNaN(g.xMM)&&!math.IsInf(g.xMM,0)&&g.xMM>=0&&
  !math.IsNaN(g.yMM)&&!math.IsInf(g.yMM,0)&&g.yMM>=0
}

// Reserve inter-cell gutters before partitioning the remaining pixels.
// Require at least one device pixel per cell, check the float before
// converting to int, and round each gap once (nearest device pixel).
func printNUpAxisGap(area,parts,dpi int,mm float64)(int,bool){
 if parts<1||parts>4||area<parts||dpi<=0||math.IsNaN(mm)||math.IsInf(mm,0)||mm<0{return 0,false}
 if parts==1{return 0,true}
 maxGap:=(area-parts)/(parts-1)
 pixels:=math.Round(mm*float64(dpi)/25.4)
 if math.IsInf(pixels,0)||pixels<0||pixels>float64(maxGap)||pixels>=float64(int(^uint(0)>>1)){return 0,false}
 return int(pixels),true
}

type printNUpGridGeometry struct{width,height,cols,rows,gapX,gapY int}
func printNUpGeometry(m printPaperMetrics,perSide int,gaps printNUpGaps)(printNUpGridGeometry,bool){
 cols,rows,ok:=printNUpGrid(m,perSide)
 if !ok||!gaps.valid()||perSide==1&&gaps!=(printNUpGaps{}){return printNUpGridGeometry{},false}
 x,okX:=printNUpAxisGap(m.areaW,cols,m.dpiX,gaps.xMM)
 y,okY:=printNUpAxisGap(m.areaH,rows,m.dpiY,gaps.yMM)
 if !okX||!okY{return printNUpGridGeometry{},false}
 return printNUpGridGeometry{m.areaW,m.areaH,cols,rows,x,y},true
}
func printNUpPartition(total,parts,index int)int{
 // Equivalent to floor(total*index/parts) without overflowing the product.
 return total/parts*index+(total%parts)*index/parts
}
func (g printNUpGridGeometry) cell(slot int)printClipBounds{
 col,row:=slot%g.cols,slot/g.cols
 w,h:=g.width-g.gapX*(g.cols-1),g.height-g.gapY*(g.rows-1)
 return printClipBounds{
  printNUpPartition(w,g.cols,col)+col*g.gapX,
  printNUpPartition(h,g.rows,row)+row*g.gapY,
  printNUpPartition(w,g.cols,col+1)+col*g.gapX,
  printNUpPartition(h,g.rows,row+1)+row*g.gapY,
 }
}

// Pure geometry only. Multiple pages require fit-to-cell; an actual/custom
// scale cannot silently become a different physical scale. The UI must
// explicitly switch to fit or disallow the incompatible combination.
// No copies, blank duplex sides, driver N-up or spooling are introduced here.
func planPrintNUp(m printPaperMetrics,dimensions [][2]float64,settings printScaleSettings,perSide int)(printNUpPlan,bool){
 return planPrintNUpWithGaps(m,dimensions,settings,perSide,printNUpGaps{})
}

func planPrintNUpWithGaps(m printPaperMetrics,dimensions [][2]float64,settings printScaleSettings,perSide int,gaps printNUpGaps)(printNUpPlan,bool){
 geometry,ok:=printNUpGeometry(m,perSide,gaps)
 if !ok||len(dimensions)==0||perSide>1&&settings.mode!=printScaleFit{return printNUpPlan{},false}
 result:=printNUpPlan{columns:geometry.cols,rows:geometry.rows,gaps:gaps}
 for i,d:=range dimensions{
  slot:=i%perSide
  if slot==0{result.sides=append(result.sides,printNUpSide{})}
  b:=geometry.cell(slot)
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
