package main

import "math"

// Zoom is relative to fitting the physical sheet inside the preview
// canvas. It never feeds printPlacement or the spool request.
const (
 printPreviewZoomMin=100
 printPreviewZoomMax=300
 printPreviewZoomStep=25
)
type printPreviewViewport struct {
 zoom int
 panX,panY float64
}
type printPreviewTransform struct {
 left,top,scale float64 // screen pixels per inch
 width,height float64
}
func (v *printPreviewViewport) normalize(){
 if v.zoom==0{v.zoom=printPreviewZoomMin}
 v.zoom=max(printPreviewZoomMin,min(printPreviewZoomMax,v.zoom))
 if math.IsNaN(v.panX)||math.IsInf(v.panX,0){v.panX=0}
 if math.IsNaN(v.panY)||math.IsInf(v.panY,0){v.panY=0}
 if v.zoom==printPreviewZoomMin{v.panX,v.panY=0,0}
}
func (v *printPreviewViewport) reset(){*v=printPreviewViewport{zoom:printPreviewZoomMin}}
func (v *printPreviewViewport) transform(m printPaperMetrics,canvas printLayoutRect,pad float64)(printPreviewTransform,bool){
 if !validPrintMetrics(m)||canvas.w<=0||canvas.h<=0||pad<0{return printPreviewTransform{},false}
 v.normalize()
 w,h:=float64(m.paperW)/float64(m.dpiX),float64(m.paperH)/float64(m.dpiY)
 availableW,availableH:=float64(canvas.w)-2*pad,float64(canvas.h)-2*pad
 if availableW<=0||availableH<=0{return printPreviewTransform{},false}
 scale:=min(availableW/w,availableH/h)*float64(v.zoom)/100
 if !finitePositivePrintValue(scale){return printPreviewTransform{},false}
 pw,ph:=w*scale,h*scale
 // Allow every edge to be reached, but never drag a fitting axis
 // off-center or drag the entire sheet out of the viewport.
 limitX,limitY:=max(0.,(pw-availableW)/2),max(0.,(ph-availableH)/2)
 v.panX=max(-limitX,min(limitX,v.panX))
 v.panY=max(-limitY,min(limitY,v.panY))
 return printPreviewTransform{float64(canvas.x)+(float64(canvas.w)-pw)/2+v.panX,float64(canvas.y)+(float64(canvas.h)-ph)/2+v.panY,scale,pw,ph},true
}
func (v *printPreviewViewport) changeZoom(m printPaperMetrics,canvas printLayoutRect,pad float64,next int,anchorX,anchorY float64){
 old,ok:=v.transform(m,canvas,pad)
 if !ok{return}
 next=max(printPreviewZoomMin,min(printPreviewZoomMax,next))
 if v.zoom==next{return}
 if next==printPreviewZoomMin{v.reset();return}
 // Keep the point under the cursor stationary unless edge clamping
 // requires recentering. Buttons pass the center of the canvas.
 x,y:=(anchorX-old.left)/old.width,(anchorY-old.top)/old.height
 ratio:=float64(next)/float64(v.zoom)
 v.zoom=next
 v.panX=anchorX-x*old.width*ratio-float64(canvas.x)-(float64(canvas.w)-old.width*ratio)/2
 v.panY=anchorY-y*old.height*ratio-float64(canvas.y)-(float64(canvas.h)-old.height*ratio)/2
 v.transform(m,canvas,pad)
}

// A fit check is independent of the user's preview zoom/pan. A drawable
// sheet must occupy at least one device pixel along both axes.
func printPreviewRenderable(m printPaperMetrics,canvas printLayoutRect,pad float64)bool {
 var fit printPreviewViewport
 tr,ok:=fit.transform(m,canvas,pad)
 return ok&&tr.width>=1&&tr.height>=1
}
