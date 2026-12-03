package main

import "testing"

func TestLayoutGuidesOverlay(t *testing.T){
 var s layoutGuideState
 a,_:=s.add(1,guidePDFX,20)
 b,_:=s.add(2,guidePDFY,30)
 c,_:=s.add(1,guidePDFX,40)
 s.guides[s.find(c)].Hidden=true
 s.groups=[]layoutGuideGroup{{ID:1,Source:2,Collapsed:true,Locked:true}}
 s.guides[s.find(b)].Group=1
 p,_:=newLayoutRulerPage(searchRect{0,0,100,100},searchRect{0,0,100,100},0)
 q,_:=newLayoutRulerPage(searchRect{0,120,100,220},searchRect{0,0,100,100},0)
 pages:=[]layoutGuideVisiblePage{{1,p},{2,q}}
 sel:=layoutGuideSelection{source:1,ids:[]layoutGuideID{a}}
 lines:=planLayoutGuideOverlay(&s,sel,pages,searchRect{10,10,90,200})
 if len(lines)!=2||lines[0].line.ID!=a||!lines[0].selected||lines[1].line.ID!=b||!lines[1].locked{t.Fatal(lines)}
 if lines[0].line.A!=(textPoint{20,10})||lines[0].line.B!=(textPoint{20,100}){t.Fatal("clip",lines[0])}
 s.groups[0].Hidden=true
 if lines:=planLayoutGuideOverlay(&s,sel,pages,searchRect{0,0,100,220});len(lines)!=1{t.Fatal(lines)}
 s.hidden=true
 if len(planLayoutGuideOverlay(&s,sel,pages,searchRect{0,0,100,220}))!=0{t.Fatal("global hidden")}
}
