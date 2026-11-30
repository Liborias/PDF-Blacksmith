package main

import "testing"

func TestPrintSetupLayout(t *testing.T) {
 for _,s:=range [][2]int{{960,690},{820,400},{600,330},{599,400},{390,360},{260,300}} {
  l,ok:=planPrintSetupLayout(s[0],s[1]);if !ok{t.Fatal(s)}
  all:=[]printLayoutRect{l.settings,l.preview,l.details,l.previous,l.next,l.count,l.retry,l.print,l.cancel,l.zoomOut,l.zoomIn,l.zoomLabel,l.zoomFit}
  for i,r:=range all {
   if r.x<0||r.y<0||r.w<=0||r.h<=0||r.x+r.w>s[0]||r.y+r.h>s[1]{t.Fatal(s,r)}
   for _,q:=range all[:i] {
    if r.x<q.x+q.w&&q.x<r.x+r.w&&r.y<q.y+q.h&&q.y<r.y+r.h {t.Fatal("overlap",s,r,q)}
   }
  }
  if l.stacked!=(s[0]<600){t.Fatal("wrong layout",s)}
 }
 if _,ok:=planPrintSetupLayout(200,200);ok{t.Fatal("unusable work area accepted")}
}
func TestPrintSettingsScroll(t *testing.T) {
 if clampPrintSettingsScroll(500,200,999)!=300||clampPrintSettingsScroll(100,200,100)!=0{t.Fatal("clamp")}
 if revealPrintSettingsControl(500,200,0,330,360)!=160{t.Fatal("reveal below")}
 if revealPrintSettingsControl(500,200,200,90,120)!=90{t.Fatal("reveal above")}
 if revealPrintSettingsControl(500,200,120,150,180)!=120{t.Fatal("unneeded move")}
}

func TestPrintSetupDrawablePreview(t *testing.T){
 m:=printPaperMetrics{2400,1800,100,60,2200,1680,300,150}
 for w:=260;w<=1000;w+=5{for h:=260;h<=700;h+=5{
  l,ok:=planPrintSetupLayout(w,h)
  if ok&&!printPreviewRenderable(m,l.preview,12){t.Fatalf("accepted non-drawable layout %dx%d: %+v",w,h,l.preview)}
 }}
 l,ok:=planPrintSetupLayout(260,300)
 if !ok||!printPreviewRenderable(m,l.preview,12){t.Fatal("compact 260x300 regression",l)}
 if printPreviewRenderable(m,printLayoutRect{0,0,200,24},12){t.Fatal("zero inner height accepted")}
}
func TestPrintWheelTarget(t *testing.T){
 settings:=printLayoutRect{12,12,240,100};preview:=printLayoutRect{12,170,240,80}
 for _,c:=range []struct{x,y int;dropped bool;want printWheelRegion}{
  {12,12,false,printWheelSettings},{251,111,false,printWheelSettings},
  {252,111,false,printWheelOutside},{12,170,false,printWheelPreview},
  {12,250,false,printWheelOutside},{12,170,true,printWheelNative},
  {15,20,true,printWheelNative},{-1,-1,false,printWheelOutside},
 }{if got:=printWheelTarget(settings,preview,c.x,c.y,c.dropped);got!=c.want{t.Fatal(c,got)}}
}
