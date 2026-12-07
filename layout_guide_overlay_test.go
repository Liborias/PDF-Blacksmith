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

func TestLayoutGuidesCursorAndHitBand(t *testing.T){
 for _,rotation:=range []int{0,90,180,270}{
  p,ok:=newLayoutRulerPage(searchRect{0,0,200,200},searchRect{0,0,100,100},rotation)
  if !ok{t.Fatal(rotation)}
  for _,axis:=range []layoutGuideAxis{guidePDFX,guidePDFY}{
   var s layoutGuideState
   id,_:=s.add(1,axis,50)
   page:=layoutGuideVisiblePage{1,p}
   selection:=layoutGuideSelection{source:1,ids:[]layoutGuideID{id}}
   for _,dpi:=range []int{96,120,144,192}{
    tol:=layoutGuideHitTolerance(dpi)
    vertical:=(axis==guidePDFX)!=(rotation%180!=0)
    near,far:=textPoint{100,100},textPoint{100,100}
    i:=1;if vertical{i=0}
    near[i]+=tol;far[i]+=tol+1
    e,hit:=layoutGuideOverlayHit(&s,selection,page,p.bounds,near,tol)
    if !hit||e.line.ID!=id||!e.selected||e.line.Vertical!=vertical{t.Fatal(rotation,axis,dpi,e,hit)}
    want:=guideCursorVertical;if vertical{want=guideCursorHorizontal}
    if guideDirectionCursor(e.line.Vertical,e.locked)!=want{t.Fatal("wrong cursor")}
    if _,hit:=layoutGuideOverlayHit(&s,selection,page,p.bounds,far,tol);hit{t.Fatal("selected halo enlarged hit band")}
    if _,hit:=layoutGuideOverlayHit(&s,selection,page,searchRect{0,0,80,80},near,tol);hit{t.Fatal("hit outside viewport")}
   }
   s.setGuideLocked(1,id,true)
   e,hit:=layoutGuideOverlayHit(&s,selection,page,p.bounds,textPoint{100,100},4)
   if !hit||guideDirectionCursor(e.line.Vertical,e.locked)!=guideCursorArrow{t.Fatal("locked guide")}
   s.setGuideHidden(1,id,true)
   if _,hit:=layoutGuideOverlayHit(&s,selection,page,p.bounds,textPoint{100,100},4);hit{t.Fatal("hidden guide")}
  }
 }
}

func TestLayoutGuidesPaintHalo(t *testing.T){
 for _,dpi:=range []int{96,120,144,192}{
  for _,vertical:=range []bool{true,false}{
   line:=layoutGuideLine{ID:1,Source:1,A:textPoint{50,10},B:textPoint{50,90},Vertical:true}
   if !vertical{line=layoutGuideLine{ID:1,Source:1,A:textPoint{10,50},B:textPoint{90,50}}}
   e:=layoutGuideOverlayLine{line:line,color:layoutGuideColor{40,100,190},clip:searchRect{0,0,100,100}}
   h,base:=planGuidePaintBands(e,dpi)
   if len(h)!=0||base.opacity!=255{t.Fatal(h,base)}
   e.selected=true
   halo,selected:=planGuidePaintBands(e,dpi)
   if selected!=base||len(halo)!=4{t.Fatal("selection changes core",base,selected,halo)}
   axis:=1;if vertical{axis=0}
   for _,band:=range halo{
    if band.opacity>=255||band.opacity==0||band.bounds[axis]<selected.bounds[axis+2]&&band.bounds[axis+2]>selected.bounds[axis]{t.Fatal("halo overlaps core",band,selected)}
   }
   e.locked=true
   _,locked:=planGuidePaintBands(e,dpi)
   if locked.bounds!=base.bounds||locked.color!=base.color||locked.opacity!=140{t.Fatal("locked style",locked)}
   e.clip=searchRect{48,48,52,52}
   halo,selected=planGuidePaintBands(e,dpi)
   for _,band:=range append(halo,selected){
    r:=band.bounds
    if r[2]>r[0]&&r[3]>r[1]&&(r[0]<48||r[1]<48||r[2]>52||r[3]>52){t.Fatal("escaped clip",r)}
   }
  }
 }
}


func TestLayoutGuidesPaintAtPageEdge(t *testing.T){
 e:=layoutGuideOverlayLine{line:layoutGuideLine{ID:1,Source:1,A:textPoint{100,0},B:textPoint{100,100},Vertical:true},clip:searchRect{0,0,100,100}}
 _,core:=planGuidePaintBands(e,96)
 if core.bounds!=([4]int{99,0,100,100}){t.Fatal(core)}
}
