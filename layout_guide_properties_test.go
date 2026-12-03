package main
import "testing"
func TestLayoutGuidesProperties(t *testing.T){
 var s layoutGuideState
 a,_:=s.add(1,guidePDFX,20);b,_:=s.add(1,guidePDFY,30);c,_:=s.add(2,guidePDFX,40)
 original:=s
 var sel layoutGuideSelection
 if !s.setGuideHidden(1,a,true)||!sel.panelClick(&s,1,a,false)||!sel.panelClick(&s,1,b,true){t.Fatal("hidden panel selection")}
 if original.guides[0].Hidden{t.Fatal("shared snapshot")}
 if s.setGuideLocked(1,c,true){t.Fatal("wrong page")}
 s.setGuideLocked(1,b,true)
 if s.deleteGuideSelection(sel,1){t.Fatal("partial delete through lock")}
 rows:=planLayoutGuidePanel(&s,sel,1)
 if len(rows)!=2||!rows[0].selected||!rows[0].effectiveHidden||!rows[1].effectiveLocked{t.Fatal(rows)}
 color:=layoutGuideColor{120,40,90}
 if s.applySelectedGuideColor(sel,1,color,false)||s.guides[0].Color==color{t.Fatal("unconfirmed")}
 if !s.applySelectedGuideColor(sel,1,color,true)||s.guides[1].Color!=color||s.guides[2].Color==color{t.Fatal("selected color scope")}
 if !s.applyNewGuideColor(layoutGuideColor{1,2,3},true)||s.guides[0].Color!=color{t.Fatal("default changed existing")}
 s.setGuideLocked(1,b,false)
 if !s.deleteGuideSelection(sel,1)||len(s.guides)!=1||s.guides[0].ID!=c{t.Fatal("delete")}
 sel.reconcile(&s,1)
 if len(sel.ids)!=0||sel.source!=0{t.Fatal("stale selection")}
 if len(original.guides)!=3||original.guides[0].Color==color{t.Fatal("history changed")}
}

func TestLayoutGuidesRowActions(t *testing.T){
 for _,cell:=range []int{20,25,30,40}{
  l:=planGuideRow(10*cell,cell)
  for _,tc:=range []struct{x int;want guideRowAction}{{-1,guideRowNone},{0,guideRowCheck},{cell-1,guideRowCheck},{cell,guideRowSelect},{7*cell-1,guideRowSelect},{7*cell,guideRowEye},{8*cell,guideRowLock},{9*cell,guideRowTrash},{10*cell,guideRowNone}}{
   if got:=l.hit(tc.x);got!=tc.want{t.Fatal(cell,tc,got)}
  }
  for _,action:=range []guideRowAction{guideRowCheck,guideRowEye,guideRowLock,guideRowTrash}{if l.hit(l.left(action)+cell/2)!=action{t.Fatal("paint/hit mismatch",action)}}
  if planGuideRow(6*cell,cell).hit(5*cell)!=guideRowSelect{t.Fatal("clipped action")}
 }
 var s layoutGuideState
 a,_:=s.add(1,guidePDFX,20);b,_:=s.add(1,guidePDFY,30);c,_:=s.add(2,guidePDFY,40)
 var sel layoutGuideSelection
 if !applyGuideRowAction(&s,&sel,1,a,guideRowSelect,false)||!applyGuideRowAction(&s,&sel,1,b,guideRowCheck,false)||len(sel.ids)!=2{t.Fatal("checkbox multiselect")}
 if !applyGuideRowAction(&s,&sel,1,b,guideRowCheck,false)||len(sel.ids)!=1{t.Fatal("checkbox toggle")}
 if !applyGuideRowAction(&s,&sel,1,b,guideRowEye,false)||!s.guides[1].Hidden||len(sel.ids)!=1||sel.ids[0]!=a{t.Fatal("eye changes selection")}
 if !applyGuideRowAction(&s,&sel,1,b,guideRowLock,false)||applyGuideRowAction(&s,&sel,1,b,guideRowTrash,false){t.Fatal("locked delete")}
 if applyGuideRowAction(&s,&sel,1,c,guideRowTrash,false){t.Fatal("wrong source")}
 if !applyGuideRowAction(&s,&sel,1,b,guideRowLock,false)||!applyGuideRowAction(&s,&sel,1,b,guideRowTrash,false)||len(s.guides)!=2||sel.ids[0]!=a{t.Fatal("row delete")}
 s.locked=true
 if applyGuideRowAction(&s,&sel,1,a,guideRowTrash,false)||applyGuideRowAction(&s,&sel,1,a,guideRowLock,false){t.Fatal("inherited lock")}
}
