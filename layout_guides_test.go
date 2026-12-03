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
