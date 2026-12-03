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
