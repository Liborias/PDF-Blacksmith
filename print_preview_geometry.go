package main

import "math"

// Printer metrics are device pixels; PDF dimensions are points (1/72 inch).
type printPaperMetrics struct {
 paperW, paperH, offsetX, offsetY, areaW, areaH, dpiX, dpiY int
}
type printPlacement struct {
 x, y, width, height int // relative to printable DC
 paperX, paperY int // relative to physical paper
 scale float64 // physical scale relative to PDF points
 rasterPixels int
}
type printScaleMode int
const (
 printScaleFit printScaleMode=iota
 printScaleActual
 printScaleCustom
)
type printScaleSettings struct {mode printScaleMode; percent float64}
type printClipBounds struct {left,top,right,bottom int}
// Keep GDI destination coordinates bounded, including very large PDFs.
const maxPrintCoordinate=1<<24
func validPrintMetrics(m printPaperMetrics) bool {
 return m.paperW>0 && m.paperH>0 && m.paperW<=maxPrintCoordinate && m.paperH<=maxPrintCoordinate && m.areaW>0 && m.areaH>0 && m.dpiX>0 && m.dpiY>0 && m.offsetX>=0 && m.offsetY>=0 && m.offsetX<=m.paperW && m.offsetY<=m.paperH && m.areaW<=m.paperW-m.offsetX && m.areaH<=m.paperH-m.offsetY
}
func finitePositivePrintValue(v float64)bool{return v>0&&!math.IsNaN(v)&&!math.IsInf(v,0)}

// Shared by preview, printer and PDF. Convert to device pixels only after
// choosing a single physical scale for both axes (inches per source point).
func printScaleFactor(areaWidthIn, areaHeightIn, widthPt, heightPt float64, settings printScaleSettings) (float64, bool) {
	if !finitePositivePrintValue(areaWidthIn) || !finitePositivePrintValue(areaHeightIn) ||
		!finitePositivePrintValue(widthPt) || !finitePositivePrintValue(heightPt) {
		return 0, false
	}
	switch settings.mode {
	case printScaleFit:
		factor := min(areaWidthIn/widthPt, areaHeightIn/heightPt)
		return factor, finitePositivePrintValue(factor)
	case printScaleActual:
		return 1.0 / measurementPointsPerInch, true
	case printScaleCustom:
		if finitePositivePrintValue(settings.percent) && settings.percent >= 1 && settings.percent <= 1000 {
			return settings.percent / (100 * measurementPointsPerInch), true
		}
	}
	return 0, false
}

func planPrintScaled(m printPaperMetrics,widthPt,heightPt float64,settings printScaleSettings)(printPlacement,bool) {
 if !validPrintMetrics(m){return printPlacement{},false}
 factor,ok:=printScaleFactor(float64(m.areaW)/float64(m.dpiX),float64(m.areaH)/float64(m.dpiY),widthPt,heightPt,settings)
 if !ok{return printPlacement{},false}
 w,h:=widthPt*factor*float64(m.dpiX),heightPt*factor*float64(m.dpiY)
 if !finitePositivePrintValue(w)||!finitePositivePrintValue(h)||w>maxPrintCoordinate||h>maxPrintCoordinate{return printPlacement{},false}
 // Prevent impractically huge stretch coordinates in screen previews.
 if w/float64(m.areaW)>4096||h/float64(m.areaH)>4096{return printPlacement{},false}
 if settings.mode==printScaleFit {w=min(w,float64(m.areaW));h=min(h,float64(m.areaH))}
 iw,ih:=max(1,int(math.Round(w))),max(1,int(math.Round(h)))
 x,y:=(m.areaW-iw)/2,(m.areaH-ih)/2
 raster:=max(widthPt,heightPt)*factor*float64(min(300,m.dpiX,m.dpiY))
 p:=printPlacement{x:x,y:y,width:iw,height:ih,paperX:m.offsetX+x,paperY:m.offsetY+y,scale:factor*72,rasterPixels:int(math.Ceil(max(400,min(4096,raster))))}
 return p,true
}
func planPrintFit(m printPaperMetrics,widthPt,heightPt float64)(printPlacement,bool){return planPrintScaled(m,widthPt,heightPt,printScaleSettings{})}
// Intersection in printable-DC coordinates. Destination stays full size;
// only clipping changes, so an oversized page is not squeezed to fit.
func printVisibleBounds(m printPaperMetrics,p printPlacement)(printClipBounds,bool){
 if !validPrintMetrics(m)||p.width<=0||p.height<=0||p.width>maxPrintCoordinate||p.height>maxPrintCoordinate||p.x < -maxPrintCoordinate||p.y < -maxPrintCoordinate||p.x>maxPrintCoordinate||p.y>maxPrintCoordinate{return printClipBounds{},false}
 b:=printClipBounds{max(0,p.x),max(0,p.y),min(m.areaW,p.x+p.width),min(m.areaH,p.y+p.height)}
 return b,b.right>b.left&&b.bottom>b.top
}
func printPlacementClipped(m printPaperMetrics,p printPlacement)bool{
 b,ok:=printVisibleBounds(m,p)
 return !ok||b.right-b.left!=p.width||b.bottom-b.top!=p.height
}
func planPrintPagesScaled(m printPaperMetrics, dimensions [][2]float64,settings printScaleSettings) ([]printPlacement,bool) {
 if len(dimensions)==0 {return nil,false}
 placements:=make([]printPlacement,len(dimensions))
 for i,p:=range dimensions {g,ok:=planPrintScaled(m,p[0],p[1],settings);if !ok {return nil,false};placements[i]=g}
 return placements,true
}
func planPrintPages(m printPaperMetrics,dimensions [][2]float64)([]printPlacement,bool){return planPrintPagesScaled(m,dimensions,printScaleSettings{})}
func printPreviewRasterTarget(printPixels int) int {return max(400,min(1200,printPixels))}
func printPreviewCanSubmit(ready,failed,running bool) bool {return ready && !failed && !running}
func validPrintPreviewBitmap(width,height int) bool {return width>0 && height>0 && width<=4096 && height<=4096 && width<=4194304/height}
