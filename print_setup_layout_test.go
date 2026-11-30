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
