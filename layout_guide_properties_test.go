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
