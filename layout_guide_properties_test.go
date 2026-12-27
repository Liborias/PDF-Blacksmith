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

func TestLayoutGuidesTreeProjection(t *testing.T){
 var s layoutGuideState
 a,_:=s.add(1,guidePDFX,10);b,_:=s.add(1,guidePDFY,20);c,_:=s.add(1,guidePDFX,30);d,_:=s.add(2,guidePDFY,40)
 id,ok:=s.createGuideGroup(1,layoutGuideSelection{source:1,ids:[]layoutGuideID{a,b}},"A")
 if !ok{t.Fatal("setup")}
 sel:=layoutGuideSelection{source:1,ids:[]layoutGuideID{a,c}}
 s.applySelectedGuideColor(layoutGuideSelection{source:1,ids:[]layoutGuideID{b}},1,layoutGuideColor{1,2,3},true)
 rows:=planLayoutGuideTree(&s,sel,1)
 if len(rows)!=4||rows[0].group.ID!=id||!rows[0].mixedSelection||!rows[0].mixedColor||!rows[0].canRemove||!rows[1].member||rows[1].guide.ID!=a||!rows[2].member||rows[3].member||rows[3].guide.ID!=c{t.Fatal(rows)}
 if len(planLayoutGuideTree(&s,sel,2))!=1||planLayoutGuideTree(&s,sel,2)[0].guide.ID!=d{t.Fatal("source isolation")}
 if !applyGuideGroupRowAction(&s,&sel,1,id,guideRowExpand,false){t.Fatal("collapse")}
 rows=planLayoutGuideTree(&s,sel,1)
 if len(rows)!=2||!rows[0].group.Collapsed||!rows[0].mixedSelection||!s.visible(s.guides[0])||len(sel.ids)!=2{t.Fatal("collapse semantics",rows)}
 if !applyGuideGroupRowAction(&s,&sel,1,id,guideRowCheck,false)||len(sel.ids)!=3||!planLayoutGuideTree(&s,sel,1)[0].selected{t.Fatal("select collapsed members")}
 if !applyGuideGroupRowAction(&s,&sel,1,id,guideRowCheck,false)||len(sel.ids)!=1||sel.ids[0]!=c{t.Fatal("unselect only group")}
 if !applyGuideGroupRowAction(&s,&sel,1,id,guideRowLock,false)||applyGuideGroupRowAction(&s,&sel,1,id,guideRowTrash,false){t.Fatal("locked group delete")}
 if applyGuideGroupRowAction(&s,&sel,2,id,guideRowEye,false){t.Fatal("foreign group")}
 if !applyGuideGroupRowAction(&s,&sel,1,id,guideRowLock,false)||!applyGuideGroupRowAction(&s,&sel,1,id,guideRowTrash,false)||len(s.guides)!=2||sel.ids[0]!=c{t.Fatal("delete")}
}
func TestLayoutGuidesTreeRowHit(t *testing.T){
 group:=layoutGuidePanelRow{group:layoutGuideGroup{ID:1}}
 member:=layoutGuidePanelRow{member:true}
 for _,cell:=range []int{20,24,36}{
  width:=12*cell
  for _,tc:=range []struct{row layoutGuidePanelRow;x int;want guideRowAction}{
   {group,0,guideRowExpand},{group,cell,guideRowCheck},{group,2*cell,guideRowColor},{group,3*cell,guideRowSelect},{group,9*cell,guideRowEye},{group,10*cell,guideRowLock},{group,11*cell,guideRowTrash},
   {member,0,guideRowSelect},{member,cell,guideRowCheck},{member,2*cell,guideRowColor},{member,3*cell,guideRowPosition},{member,11*cell,guideRowTrash},
  }{if got:=guideTreeRowHit(width,cell,tc.x,tc.row);got!=tc.want{t.Fatal(cell,tc,got)}}
  if guideTreeRowHit(6*cell,cell,0,group)!=guideRowSelect{t.Fatal("narrow header")}
 }
}

func TestLayoutGuidesGroupToolbar(t *testing.T){
 var s layoutGuideState
 a,_:=s.add(1,guidePDFX,10);b,_:=s.add(1,guidePDFY,20);c,_:=s.add(1,guidePDFX,30);d,_:=s.add(1,guidePDFY,40);e,_:=s.add(2,guidePDFX,50)
 pick:=func(ids ...layoutGuideID)layoutGuideSelection{return layoutGuideSelection{source:1,ids:ids}}
 if !planGuideGroupToolbar(&s,pick(a,b),1).create||planGuideGroupToolbar(&s,pick(a,a),1).create||planGuideGroupToolbar(&s,pick(a,e),1).create{t.Fatal("create plan")}
 g,ok:=s.createGuideGroup(1,pick(a,b),"A");if !ok{t.Fatal("create")}
 plan:=planGuideGroupToolbar(&s,pick(a,c),1)
 if !plan.add||plan.rename||plan.ungroup||plan.target!=g||plan.create{t.Fatal(plan)}
 if !s.addToGuideGroup(1,g,pick(a,c)){t.Fatal("add")}
 plan=planGuideGroupToolbar(&s,pick(b),1)
 if !plan.rename||!plan.ungroup||plan.add||plan.target!=g{t.Fatal(plan)}
 if !s.setGuideGroupLocked(1,g,true)||s.detachSelectedGuides(1,pick(b)){t.Fatal("locked group detach")}
 s.setGuideGroupLocked(1,g,false)
 s.setGuideLocked(1,b,true)
 if s.detachSelectedGuides(1,pick(b,c)){t.Fatal("locked member detach")}
 s.setGuideLocked(1,b,false)
 old:=s
 if !s.detachSelectedGuides(1,pick(b))||s.guides[s.find(b)].Group!=0||len(s.groupMembers(1,g))!=2||old.guides[old.find(b)].Group!=g{t.Fatal("detach only selected, COW")}
 g2,ok:=s.createGuideGroup(1,pick(b,d),"B");if !ok||g2==g{t.Fatal("second group")}
 if p:=planGuideGroupToolbar(&s,pick(a,b),1);p!=(guideGroupToolbar{}){t.Fatal("ambiguous target",p)}
 if !s.detachSelectedGuides(1,pick(a,c))||s.groupIndex(1,g)>=0||s.groupIndex(1,g2)<0{t.Fatal("prune scope")}
}
