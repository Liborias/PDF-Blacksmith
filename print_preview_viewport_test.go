package main
import("math";"testing")
func TestPrintPreviewViewportFitAndPan(t *testing.T){
 m:=printPaperMetrics{2400,1800,100,60,2200,1680,300,150}
 canvas:=printLayoutRect{30,40,400,300}
 var v printPreviewViewport
 fit,ok:=v.transform(m,canvas,12)
 if !ok||v.zoom!=100||math.Abs(fit.height-276)>1e-8||math.Abs(fit.width-184)>1e-8{t.Fatal(fit,v,ok)}
 v.changeZoom(m,canvas,12,300,230,190)
 t3,ok:=v.transform(m,canvas,12)
 if !ok||math.Abs(t3.width-fit.width*3)>1e-8||math.Abs(t3.height-fit.height*3)>1e-8{t.Fatal(t3)}
 v.panX,v.panY=1e6,-1e6
 v.transform(m,canvas,12)
 if math.Abs(v.panX-(t3.width-376)/2)>1e-8||math.Abs(v.panY+(t3.height-276)/2)>1e-8{t.Fatal(v)}
 v.changeZoom(m,canvas,12,100,100,100)
 back,ok:=v.transform(m,canvas,12)
 if !ok||back!=fit||v.panX!=0||v.panY!=0{t.Fatal(back,v)}
}
func TestPrintPreviewZoomAnchor(t *testing.T){
 m:=printPaperMetrics{2000,2000,0,0,2000,2000,300,300}
 canvas:=printLayoutRect{0,0,400,400}
 var v printPreviewViewport
 v.changeZoom(m,canvas,12,200,200,200)
 old,_:=v.transform(m,canvas,12)
 x,y:=240.,230.
 fx,fy:=(x-old.left)/old.width,(y-old.top)/old.height
 v.changeZoom(m,canvas,12,250,x,y)
 next,_:=v.transform(m,canvas,12)
 if math.Abs(next.left+fx*next.width-x)>1e-8||math.Abs(next.top+fy*next.height-y)>1e-8{t.Fatal(old,next)}
}
