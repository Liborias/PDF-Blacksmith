package main
import("math";"testing")
func TestPrintPhysicalScale(t *testing.T){
 m:=printPaperMetrics{2400,1800,100,60,2200,1680,300,150}
 for _,tc:=range []struct{s printScaleSettings; w,h int; scale float64; clipped bool}{
  {printScaleSettings{mode:printScaleActual},300,300,1,false},
  {printScaleSettings{mode:printScaleCustom,percent:50},150,150,.5,false},
  {printScaleSettings{mode:printScaleCustom,percent:1000},3000,3000,10,true},
 }{
  p,ok:=planPrintScaled(m,72,144,tc.s)
  if !ok||p.width!=tc.w||p.height!=tc.h||math.Abs(p.scale-tc.scale)>1e-10||printPlacementClipped(m,p)!=tc.clipped{t.Fatal(tc,p,ok)}
  if p.paperX!=m.offsetX+p.x||p.paperY!=m.offsetY+p.y{t.Fatal("wrong origin",p)}
  b,ok:=printVisibleBounds(m,p);if !ok||b.left<0||b.top<0||b.right>m.areaW||b.bottom>m.areaH{t.Fatal(b,ok)}
  if tc.clipped&&(p.x>=0||p.y>=0||b!=(printClipBounds{0,0,m.areaW,m.areaH})){t.Fatal("oversized page was shrunk or not clipped",p,b)}
 }
}
func TestPrintScaleRejectsInvalid(t *testing.T){
 m:=printPaperMetrics{2400,1800,100,60,2200,1680,300,150}
 for _,v:=range []float64{0,-1,.99,1000.01,math.NaN(),math.Inf(1)}{if _,ok:=planPrintScaled(m,72,144,printScaleSettings{printScaleCustom,v});ok{t.Fatal(v)}}
 if _,ok:=planPrintScaled(m,math.MaxFloat64,144,printScaleSettings{mode:printScaleActual});ok{t.Fatal("overflow accepted")}
 if _,ok:=planPrintScaled(m,72,144,printScaleSettings{mode:99});ok{t.Fatal("unknown mode")}
 if _,ok:=planPrintPagesScaled(m,[][2]float64{{72,144},{0,144}},printScaleSettings{mode:printScaleActual});ok{t.Fatal("invalid page sequence")}
}
func TestPrintFitCompatibility(t *testing.T){
 for _,m:=range []printPaperMetrics{{2480,3508,40,60,2400,3388,300,300},{3508,2480,50,40,3408,2400,300,300},{4960,3508,80,60,4800,3388,600,300}}{
  for _,d:=range [][2]float64{{595,842},{842,595},{842,1191},{100,100}}{
   p,ok:=planPrintFit(m,d[0],d[1]);factor:=min(float64(m.areaW)/float64(m.dpiX)/d[0],float64(m.areaH)/float64(m.dpiY)/d[1]);w,h:=max(1,int(math.Round(min(d[0]*factor*float64(m.dpiX),float64(m.areaW))))),max(1,int(math.Round(min(d[1]*factor*float64(m.dpiY),float64(m.areaH)))))
   if !ok||p.width!=w||p.height!=h||p.x!=(m.areaW-w)/2||p.y!=(m.areaH-h)/2||p.scale!=factor*72||printPlacementClipped(m,p){t.Fatal(m,d,p)}
  }
 }
}
