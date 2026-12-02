package main
import (
 "math"
 "testing"
)
func TestPrintPreviewFit(t *testing.T) {
 for _,m:=range []printPaperMetrics{
 {2480,3508,40,60,2400,3388,300,300},
 {3508,2480,50,40,3408,2400,300,300},
 {4960,3508,80,60,4800,3388,600,300},
 {3508,4960,10,20,3450,4900,300,300},
 } {
 for _,p:=range [][2]float64{{595,842},{842,595},{842,1191},{1191,842},{100,100}} {
 g,ok:=planPrintFit(m,p[0],p[1])
 if !ok || g.width<1 || g.height<1 || g.x<0 || g.y<0 || g.x+g.width>m.areaW || g.y+g.height>m.areaH || g.paperX!=m.offsetX+g.x || g.paperY!=m.offsetY+g.y {t.Fatalf("invalid placement: %+v %+v",m,g)}
 fit:=min(float64(m.areaW)/float64(m.dpiX)/p[0],float64(m.areaH)/float64(m.dpiY)/p[1])
 if g.width!=max(1,int(math.Round(p[0]*fit*float64(m.dpiX)))) || g.height!=max(1,int(math.Round(p[1]*fit*float64(m.dpiY)))) || g.rasterPixels<400 || g.rasterPixels>4096 {t.Fatalf("legacy fit differs: %+v",g)}
 }
 }
}
func TestPrintPreviewInvalidMetrics(t *testing.T) {
 good:=printPaperMetrics{100,100,10,10,80,80,300,300}
 for _,p:=range [][2]float64{{0,1},{1,-1},{math.NaN(),1},{1,math.Inf(1)}} {if _,ok:=planPrintFit(good,p[0],p[1]);ok {t.Fatal("invalid PDF dimensions accepted")}}
 for _,m:=range []printPaperMetrics{{},{100,100,90,10,80,80,300,300},{100,100,-1,0,80,80,300,300},{100,100,0,0,80,80,0,300}} {if _,ok:=planPrintFit(m,595,842);ok {t.Fatal("invalid paper accepted")}}
}

func TestPrintPageSequence(t *testing.T) {
 m:=printPaperMetrics{2480,3508,40,60,2400,3388,300,300}
 dimensions:=[][2]float64{{595,842},{842,595},{842,1191}}
 got,ok:=planPrintPages(m,dimensions)
 if !ok || len(got)!=len(dimensions) {t.Fatal("valid sequence rejected")}
 for i,p:=range dimensions {want,_:=planPrintFit(m,p[0],p[1]);if got[i]!=want {t.Fatalf("placement %d differs",i)}}
 for _,bad:=range [][][2]float64{nil,{{595,842},{0,842}},{{595,842},{math.NaN(),1}}} {if got,ok:=planPrintPages(m,bad);ok || got!=nil {t.Fatal("invalid sequence accepted")}}
}

func TestPrintPreviewRasterTarget(t *testing.T) {
 for _,c:=range [][2]int{{0,400},{399,400},{400,400},{850,850},{1200,1200},{4096,1200}} {if got:=printPreviewRasterTarget(c[0]);got!=c[1] {t.Fatalf("target %d: %d != %d",c[0],got,c[1])}}
}

func TestPrintPreviewConfirmation(t *testing.T) {
 for i:=0;i<8;i++ {ready,failed,running:=i&1!=0,i&2!=0,i&4!=0;if printPreviewCanSubmit(ready,failed,running)!=(i==1) {t.Fatalf("invalid confirmation state %d",i)}}
}
func TestPrintPreviewBitmapBounds(t *testing.T) {
 for _,p:=range [][2]int{{1200,850},{2048,2048},{1,4096}} {if !validPrintPreviewBitmap(p[0],p[1]) {t.Fatalf("valid rejected %v",p)}}
 for _,p:=range [][2]int{{0,1},{1,0},{-1,2},{4097,1},{4096,4096},{2048,2049}} {if validPrintPreviewBitmap(p[0],p[1]) {t.Fatalf("invalid accepted %v",p)}}
}
