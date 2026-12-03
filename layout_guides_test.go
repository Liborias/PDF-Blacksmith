package main
import("testing";"math")
func TestLayoutGuidesModel(t *testing.T){
 var s layoutGuideState
 a,ok:=s.add(2,guidePDFX,-20);if !ok||a==0{t.Fatal(a)}
 s.defaultColor=layoutGuideColor{1,2,3}
 b,ok:=s.add(1,guidePDFY,50);if !ok||a==b{t.Fatal(b)}
 if len(s.page(2))!=1||s.page(2)[0].Color==s.page(1)[0].Color{t.Fatal("page/color isolation")}
 p:=s.page(2);p[0].Coordinate=999
 if s.guides[0].Coordinate!=-20{t.Fatal("snapshot mutation")}
 for _,q:=range []float64{math.NaN(),math.Inf(1)}{if _,ok:=s.add(1,guidePDFX,q);ok{t.Fatal(q)}}
 s.locked=true
 if _,ok:=s.add(1,guidePDFX,0);ok{t.Fatal("global lock")}
 s.locked=false
 s.groups=[]layoutGuideGroup{{ID:1,Source:2,Locked:true,Collapsed:true}}
 s.guides[0].Group=1
 if s.editable(s.guides[0])||!s.visible(s.guides[0]){t.Fatal("collapse is not visibility")}
 s.groups[0].Hidden=true
 if s.visible(s.guides[0]){t.Fatal("group hidden")}
 if !s.editable(s.guides[1])||!s.visible(s.guides[1]){t.Fatal("other page affected")}
}

func TestLayoutGuidesRevisionRemap(t *testing.T){
 var base layoutGuideState
 a,_:=base.add(1,guidePDFX,20);b,_:=base.add(2,guidePDFY,30);c,_:=base.add(3,guidePDFX,40)
 base.groups=[]layoutGuideGroup{{ID:1,Source:3,Name:"g"}}
 base.guides[2].Group=1
 next:=remapLayoutGuides(base,3,[]int{3,1},1,2,4)
 if len(next.guides)!=2||next.find(b)>=0||next.guides[next.find(a)].Source!=4||next.guides[next.find(c)].Source!=1||next.groups[0].Source!=1{t.Fatal(next)}
 if len(next.page(2))+len(next.page(3))!=0{t.Fatal("inserted pages")}
 if base.guides[0].Source!=1||base.guides[2].Source!=3||base.groups[0].Source!=3{t.Fatal("history changed")}
 id,ok:=next.add(2,guidePDFY,0);if !ok||id<=c{t.Fatal("reused ID")}
 for _,order:=range [][]int{{1,1},{4,1},{0,1}}{bad:=remapLayoutGuides(base,3,order,2,0,2);if len(bad.guides)!=0||len(bad.groups)!=0||bad.nextID!=base.nextID{t.Fatal(order)}}
 if len(remapLayoutGuides(base,3,[]int{1,2},1,0,3).guides)!=0{t.Fatal("wrong output count")}
}
func TestLayoutGuidesRevisionCopyOnWrite(t *testing.T){
 var base layoutGuideState
 id,_:=base.add(1,guidePDFX,20)
 next:=base
 p,_:=newLayoutRulerPage(searchRect{0,0,100,100},searchRect{0,0,100,100},0)
 drag,ok:=beginLayoutGuideDrag(&next,id,1,textPoint{20,50},7,false)
 if !ok{t.Fatal("begin")}
 if _,ok:=drag.commit(&next,1,p,textPoint{40,50});!ok{t.Fatal("commit")}
 if base.guides[0].Coordinate!=20||next.guides[0].Coordinate!=40{t.Fatal("shared revision modified")}
}

func TestLayoutGuidesGroupLifecycle(t *testing.T){
 var s layoutGuideState
 a,_:=s.add(1,guidePDFX,10);b,_:=s.add(1,guidePDFY,20);c,_:=s.add(1,guidePDFX,30);d,_:=s.add(2,guidePDFY,40)
 pick:=func(ids ...layoutGuideID)layoutGuideSelection{return layoutGuideSelection{source:1,ids:ids}}
 base:=s
 for _,bad:=range []layoutGuideSelection{pick(a),pick(a,a),pick(a,d),pick(a,999),{source:2,ids:[]layoutGuideID{a,b}}}{
  if _,ok:=s.createGuideGroup(1,bad,"g");ok{t.Fatal("invalid group",bad)}
 }
 if _,ok:=s.createGuideGroup(1,pick(a,b),"  ");ok{t.Fatal("empty name")}
 id,ok:=s.createGuideGroup(1,pick(a,b),"  A  ")
 if !ok||id==0||s.groups[0].Name!="A"||base.guides[0].Group!=0||len(base.groups)!=0{t.Fatal("creation",s)}
 snapshot:=s
 if s.addToGuideGroup(2,id,pick(c))||s.addToGuideGroup(1,id,pick(c,d)){t.Fatal("foreign member")}
 if !s.addToGuideGroup(1,id,pick(a,c))||len(s.groupMembers(1,id))!=3||snapshot.guides[2].Group!=0{t.Fatal("add")}
 if !s.renameGuideGroup(1,id,"B")||snapshot.groups[0].Name!="A"||s.renameGuideGroup(2,id,"C"){t.Fatal("rename")}
 if !s.setGuideHidden(1,a,true)||!s.setGuideLocked(1,b,true){t.Fatal("individual flags")}
 if !s.setGuideGroupHidden(1,id,true)||s.visible(s.guides[2])||!s.visible(s.guides[3]){t.Fatal("hide scope")}
 if !s.setGuideGroupHidden(1,id,false)||s.visible(s.guides[0])||!s.visible(s.guides[2]){t.Fatal("individual visibility lost")}
 if !s.setGuideGroupLocked(1,id,true)||s.editable(s.guides[2])||!s.editable(s.guides[3]){t.Fatal("group lock")}
 if s.deleteGuideGroup(1,id)||s.ungroupGuides(1,id){t.Fatal("group lock bypass")}
 if !s.setGuideGroupLocked(1,id,false)||s.editable(s.guides[1])||!s.editable(s.guides[2]){t.Fatal("individual lock lost")}
 if s.deleteGuideGroup(1,id)||s.ungroupGuides(1,id){t.Fatal("member lock bypass")}
 if !s.setGuideGroupCollapsed(1,id,true)||!s.visible(s.guides[2])||!s.editable(s.guides[2]){t.Fatal("collapse affects page")}
 color:=layoutGuideColor{11,22,33}
 if s.applyGuideGroupColor(1,id,color,false)||!s.applyGuideGroupColor(1,id,color,true)||s.guides[0].Color!=color||s.guides[1].Color!=color||s.guides[3].Color==color{t.Fatal("group color")}
 var sel layoutGuideSelection
 if !sel.selectGuideGroup(&s,1,id,true)||len(sel.ids)!=3||!sel.selectGuideGroup(&s,1,id,false)||len(sel.ids)!=0{t.Fatal("group checkbox")}
 if !s.setGuideLocked(1,b,false){t.Fatal("unlock")}
 s.locked=true
 if s.ungroupGuides(1,id)||s.deleteGuideGroup(1,id)||s.setGuideGroupLocked(1,id,true){t.Fatal("global lock bypass")}
 s.locked=false
 if !s.ungroupGuides(1,id)||len(s.groups)!=0||len(s.guides)!=4||s.guides[0].Group!=0||s.guides[0].Color!=color||!s.guides[0].Hidden{t.Fatal("ungroup preserves lines")}
 next,ok:=s.createGuideGroup(1,pick(a,b),"new")
 if !ok||next<=id{t.Fatal("group ID reused")}
 old:=s
 if !s.deleteGuideGroup(1,next)||len(s.guides)!=2||s.find(c)<0||s.find(d)<0||len(old.guides)!=4||len(old.groups)!=1{t.Fatal("atomic delete")}
}
func TestLayoutGuidesGroupRemapAndPrune(t *testing.T){
 var s layoutGuideState
 a,_:=s.add(1,guidePDFX,10);b,_:=s.add(1,guidePDFY,20);c,_:=s.add(2,guidePDFX,30);d,_:=s.add(2,guidePDFY,40)
 g1,_:=s.createGuideGroup(1,layoutGuideSelection{source:1,ids:[]layoutGuideID{a,b}},"A")
 g2,_:=s.createGuideGroup(2,layoutGuideSelection{source:2,ids:[]layoutGuideID{c,d}},"B")
 if g1==0||g2==0{t.Fatal("setup")}
 next:=remapLayoutGuides(s,2,[]int{2,1},1,1,3)
 if len(next.groupMembers(3,g1))!=2||len(next.groupMembers(1,g2))!=2||len(next.page(2))!=0||next.nextGroup!=g2{t.Fatal("remap",next)}
 if !next.remove(a)||len(next.groupMembers(3,g1))!=1||!next.remove(b)||next.groupIndex(3,g1)>=0||next.groupIndex(1,g2)<0{t.Fatal("prune single deletion")}
 if !next.deleteGuideSelection(layoutGuideSelection{source:1,ids:[]layoutGuideID{c,d}},1)||len(next.groups)!=0||len(s.groups)!=2||len(s.guides)!=4{t.Fatal("prune selection / COW")}
}

func TestLayoutGuidesGlobalMasks(t *testing.T){
 var s layoutGuideState
 a,_:=s.add(1,guidePDFX,20);b,_:=s.add(1,guidePDFY,30);c,_:=s.add(2,guidePDFX,40);d,_:=s.add(2,guidePDFY,50)
 sel:=layoutGuideSelection{source:1,ids:[]layoutGuideID{a,b}}
 group,ok:=s.createGuideGroup(1,sel,"G")
 if !ok||!s.setGuideHidden(1,a,true)||!s.setGuideLocked(1,b,true){t.Fatal("setup")}
 other:=s
 if !s.setAllGuidesHidden(true)||s.setAllGuidesHidden(true)||!s.setAllGuidesLocked(true)||s.setAllGuidesLocked(true){t.Fatal("global change")}
 for _,g:=range s.guides{if s.visible(g)||s.editable(g){t.Fatal("mask",g)}}
 if s.setGuideHidden(1,a,false)||s.setGuideLocked(1,b,false)||s.setGuideGroupHidden(1,group,true)||s.setGuideGroupLocked(1,group,true)||s.remove(c)||s.deleteGuideSelection(sel,1){t.Fatal("global override bypass")}
 if _,ok:=s.add(2,guidePDFX,10);ok{t.Fatal("global creation lock")}
 if applyGuideRowAction(&s,&sel,1,a,guideRowEye,false)||applyGuideRowAction(&s,&sel,1,b,guideRowLock,false){t.Fatal("row bypass")}
 if !applyGuideRowAction(&s,&sel,1,b,guideRowSelect,false){t.Fatal("hidden remains selectable")}
 rows:=planLayoutGuideTree(&s,sel,1)
 for _,r:=range rows{if !r.effectiveHidden||!r.effectiveLocked||r.group.ID==0&&(guideRowActionEnabled(r,guideRowEye)||guideRowActionEnabled(r,guideRowLock)||guideRowActionEnabled(r,guideRowTrash)){t.Fatal("row projection",r)}}
 p,_:=newLayoutRulerPage(searchRect{0,0,100,100},searchRect{0,0,100,100},0)
 pages:=[]layoutGuideVisiblePage{{1,p},{2,p}}
 if len(planLayoutGuideOverlay(&s,sel,pages,p.bounds))!=0{t.Fatal("hidden overlay")}
 if other.hidden||other.locked||!other.visible(other.guides[other.find(c)])||!other.editable(other.guides[other.find(d)]){t.Fatal("document isolation")}
 if !s.setAllGuidesHidden(false)||!s.setAllGuidesLocked(false){t.Fatal("restore")}
 if s.visible(s.guides[s.find(a)])||s.editable(s.guides[s.find(b)])||!s.visible(s.guides[s.find(c)])||!s.editable(s.guides[s.find(d)]){t.Fatal("individual flags lost")}
 s.setGuideGroupHidden(1,group,true);s.setGuideGroupLocked(1,group,true)
 s.setAllGuidesHidden(true);s.setAllGuidesLocked(true)
 next:=remapLayoutGuides(s,2,[]int{2,1},2,0,2)
 if !next.hidden||!next.locked{t.Fatal("remap lost global settings")}
 next.setAllGuidesHidden(false);next.setAllGuidesLocked(false)
 if next.visible(next.guides[next.find(b)])||next.editable(next.guides[next.find(a)])||!next.visible(next.guides[next.find(c)])||!next.editable(next.guides[next.find(d)]){t.Fatal("group flags lost")}
}
