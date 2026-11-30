package main

import "math"

// Printer metrics are device pixels; PDF dimensions are points (1/72 inch).
// The physical paper origin differs from the printable DC origin.
type printPaperMetrics struct {
 paperW, paperH, offsetX, offsetY, areaW, areaH, dpiX, dpiY int
}
type printPlacement struct {
 x, y, width, height int // relative to printable DC
 paperX, paperY int // relative to physical paper
 scale float64 // physical scale relative to PDF points
 rasterPixels int
}
func planPrintFit(m printPaperMetrics, widthPt, heightPt float64) (printPlacement, bool) {
 if m.paperW<=0 || m.paperH<=0 || m.areaW<=0 || m.areaH<=0 || m.dpiX<=0 || m.dpiY<=0 || m.offsetX<0 || m.offsetY<0 ||
 m.offsetX>m.paperW || m.offsetY>m.paperH || m.areaW>m.paperW-m.offsetX || m.areaH>m.paperH-m.offsetY ||
 widthPt<=0 || heightPt<=0 || math.IsNaN(widthPt) || math.IsNaN(heightPt) || math.IsInf(widthPt,0) || math.IsInf(heightPt,0) { return printPlacement{},false }
 fit:=min(float64(m.areaW)/float64(m.dpiX)/widthPt,float64(m.areaH)/float64(m.dpiY)/heightPt)
 w:=widthPt*fit*float64(m.dpiX)
 h:=heightPt*fit*float64(m.dpiY)
 if fit<=0 || math.IsInf(fit,0) || math.IsNaN(w) || math.IsNaN(h) || math.IsInf(w,0) || math.IsInf(h,0) {return printPlacement{},false}
 iw:=max(1,int(math.Round(min(w,float64(m.areaW)))))
 ih:=max(1,int(math.Round(min(h,float64(m.areaH)))))
 x,y:=(m.areaW-iw)/2,(m.areaH-ih)/2
 raster:=max(widthPt,heightPt)*fit*float64(min(300,m.dpiX,m.dpiY))
 return printPlacement{x:x,y:y,width:iw,height:ih,paperX:m.offsetX+x,paperY:m.offsetY+y,scale:fit*72,rasterPixels:int(math.Ceil(max(400,min(4096,raster))))},true
}

// Validate the entire selected sequence before any print job is opened.
func planPrintPages(m printPaperMetrics, dimensions [][2]float64) ([]printPlacement,bool) {
 if len(dimensions)==0 {return nil,false}
 placements:=make([]printPlacement,len(dimensions))
 for i,p:=range dimensions {g,ok:=planPrintFit(m,p[0],p[1]);if !ok {return nil,false};placements[i]=g}
 return placements,true
}

// The preview uses the same printed-content path at a bounded resolution.
func printPreviewRasterTarget(printPixels int) int {return max(400,min(1200,printPixels))}

func printPreviewCanSubmit(ready,failed,running bool) bool {return ready && !failed && !running}
func validPrintPreviewBitmap(width,height int) bool {return width>0 && height>0 && width<=4096 && height<=4096 && width<=4194304/height}
