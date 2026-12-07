package main
import "testing"
func TestLayoutGuidesActions(t *testing.T){
 var s layoutGuideState
 a,_:=s.add(1,guidePDFX,20);b,_:=s.add(1,guidePDFY,30);c,_:=s.add(2,guidePDFX,40)
 var selection layoutGuideSelection
 if !selection.click(&s,1,a,false)||!selection.click(&s,1,b,true)||len(selection.ids)!=2{t.Fatal(selection)}
 if !selection.click(&s,1,a,true)||len(selection.ids)!=1{t.Fatal(selection)}
 if !selection.click(&s,2,c,true)||len(selection.ids)!=1||selection.ids[0]!=c{t.Fatal(selection)}
 p,_:=newLayoutRulerPage(searchRect{0,0,100,100},searchRect{0,0,100,100},0)
 d,ok:=beginLayoutGuideDrag(&s,a,1,textPoint{20,50},7,true)
 if !ok{t.Fatal("begin")}
 if _,ok:=d.commit(&s,1,p,textPoint{23,50});ok{t.Fatal("below threshold")}
 if _,ok:=d.commit(&s,2,p,textPoint{50,50});ok{t.Fatal("other source")}
 if g,ok:=d.preview(&s,1,p,textPoint{50,50});!ok||g.ID!=0||s.guides[0].Coordinate!=20{t.Fatal("preview mutated")}
 id,ok:=d.commit(&s,1,p,textPoint{50,50})
 if !ok||id==a||s.guides[0].Coordinate!=20||s.guides[s.find(id)].Coordinate!=50{t.Fatal("duplicate")}
 d,ok=beginLayoutGuideDrag(&s,a,1,textPoint{20,50},7,false)
 if !ok{t.Fatal("move begin")}
 s.guides[0].Locked=true
 if _,ok:=d.commit(&s,1,p,textPoint{60,50});ok||s.remove(a){t.Fatal("lock bypass")}
 s.guides[0].Locked=false
 if id,ok:=d.commit(&s,1,p,textPoint{60,50});!ok||id!=a||s.guides[0].Coordinate!=60{t.Fatal("move")}
 create,ok:=beginLayoutGuideCreation(&s,1,p,rulerHorizontal,textPoint{40,-10},7)
 if !ok{t.Fatal("create begin")}
 if _,ok:=create.commit(&s,1,p,textPoint{40,-5});ok{t.Fatal("outside")}
 id,ok=create.commit(&s,1,p,textPoint{40,70})
 if !ok||s.guides[s.find(id)].Axis!=guidePDFY||!rulerNear(s.guides[s.find(id)].Coordinate,30){t.Fatal("create")}
}

func TestLayoutGuidesGrabOffsetAndThreshold(t *testing.T){
 var s layoutGuideState
 id,_:=s.add(1,guidePDFX,20)
 p,_:=newLayoutRulerPage(searchRect{0,0,200,200},searchRect{0,0,100,100},0)
 d,ok:=beginLayoutGuideDrag(&s,id,1,textPoint{43,80},7,false)
 if !ok||!d.setGrabOffset(p){t.Fatal("grab")}
 d.updateThreshold(textPoint{83,80})
 g,ok:=d.preview(&s,1,p,textPoint{83,80})
 if !ok||!rulerNear(g.Coordinate,40)||s.guides[0].Coordinate!=20{t.Fatal(g,ok)}
 d.updateThreshold(textPoint{45,80})
 if g,ok:=d.preview(&s,1,p,textPoint{45,80});!ok||!rulerNear(g.Coordinate,21){t.Fatal("threshold latch",g,ok)}
 if _,ok:=d.commit(&s,1,p,textPoint{0,80});ok{t.Fatal("offset beyond edge")}
 if _,ok:=d.commit(&s,1,p,textPoint{83,80});!ok||!rulerNear(s.guides[0].Coordinate,40){t.Fatal("commit")}
}

func TestLayoutGuidesContextTarget(t *testing.T){
 var s layoutGuideState
 a,_:=s.add(1,guidePDFX,20);b,_:=s.add(1,guidePDFY,30);c,_:=s.add(2,guidePDFX,40)
 sel:=layoutGuideSelection{source:1,ids:[]layoutGuideID{a,b}}
 if _,ok:=beginLayoutGuideContext(&s,2,a);ok{t.Fatal("wrong page")}
 ctx,ok:=beginLayoutGuideContext(&s,1,a)
 if !ok||!ctx.enabled(&s,1,guideContextDelete){t.Fatal("context")}
 color:=layoutGuideColor{11,22,33}
 old:=s
 if ctx.apply(&s,&sel,1,guideContextColor,color,false)||!ctx.apply(&s,&sel,1,guideContextColor,color,true){t.Fatal("confirmation")}
 if s.guides[s.find(a)].Color!=color||s.guides[s.find(b)].Color==color||old.guides[old.find(a)].Color==color||len(sel.ids)!=2{t.Fatal("scope/COW")}
 if ctx.apply(&s,&sel,1,guideContextDelete,color,true){t.Fatal("stale color snapshot")}
 ctx,_=beginLayoutGuideContext(&s,1,a)
 if !ctx.apply(&s,&sel,1,guideContextLock,color,true){t.Fatal("lock")}
 ctx,_=beginLayoutGuideContext(&s,1,a)
 if ctx.enabled(&s,1,guideContextDelete)||!ctx.enabled(&s,1,guideContextColor)||!ctx.enabled(&s,1,guideContextLock){t.Fatal("locked actions")}
 if !ctx.apply(&s,&sel,1,guideContextLock,color,true){t.Fatal("unlock")}
 group,ok:=s.createGuideGroup(1,sel,"G")
 if !ok||!s.setGuideGroupLocked(1,group,true){t.Fatal("group")}
 ctx,_=beginLayoutGuideContext(&s,1,a)
 if ctx.enabled(&s,1,guideContextLock)||ctx.enabled(&s,1,guideContextDelete){t.Fatal("inherited lock")}
 s.setGuideGroupLocked(1,group,false)
 if ctx.valid(&s,1){t.Fatal("stale effective lock")}
 ctx,_=beginLayoutGuideContext(&s,1,a)
 s.setGuideGroupHidden(1,group,true)
 if ctx.valid(&s,1){t.Fatal("hidden target")}
 if _,ok:=beginLayoutGuideContext(&s,1,a);ok{t.Fatal("hidden hit")}
 s.setGuideGroupHidden(1,group,false)
 ctx,_=beginLayoutGuideContext(&s,1,a)
 if !ctx.apply(&s,&sel,1,guideContextDelete,color,true)||s.find(a)>=0||s.find(c)<0||len(sel.ids)!=1||sel.ids[0]!=b{t.Fatal("single target deletion")}
 if ctx.valid(&s,1){t.Fatal("removed identity")}
}

func TestLayoutGuidesContextStrip(t *testing.T){
 work:=guideContextStripBounds{20,30,320,230}
 for _,p:=range [][2]int{{20,30},{319,229},{170,110},{-5,-5}}{
  b,ok:=planGuideContextStrip(work,p[0],p[1],32,4,6)
  if !ok||b.left<work.left||b.top<work.top||b.right>work.right||b.bottom>work.bottom||b.right-b.left!=136||b.bottom-b.top!=40{t.Fatal(p,b,ok)}
 }
 if _,ok:=planGuideContextStrip(guideContextStripBounds{0,0,100,100},1,1,32,4,6);ok{t.Fatal("clipped controls")}
 original:=layoutGuideColor{0,139,182}
 pending:=layoutGuideColor{200,10,20}
 s:=guideContextColorStage{original,original}
 s.choose(pending,false)
 if s.changed(){t.Fatal("cancel stages color")}
 s.choose(pending,true)
 if !s.changed()||s.original!=original{t.Fatal("stage")}
 s.choose(original,true)
 if s.changed(){t.Fatal("restore original")}
}

func TestLayoutGuidesInspectorScope(t *testing.T){
 scope:=guideInspectorScope{source:7,anchor:2,generation:4}
 sel:=layoutGuideSelection{source:7,ids:[]layoutGuideID{1}}
 if !scope.valid(7,2,4,sel){t.Fatal("visible non-centered source")}
 if scope.valid(8,2,4,sel)||scope.valid(7,3,4,sel)||scope.valid(7,2,5,sel)||scope.valid(7,2,4,layoutGuideSelection{}){t.Fatal("stale scope")}
}

func TestLayoutGuidesInspectorDismiss(t *testing.T){
 for _,c:=range []struct{
  temporary,selected,canvasLeft,excluded bool
  want guideInspectorDismiss
 }{
  {true,true,true,true,guideInspectorKeep}, // owned release
  {true,true,false,true,guideInspectorKeep}, // inspector child or context strip
  {true,true,true,false,guideInspectorClose},
  {true,false,false,false,guideInspectorClose}, // grid temporary
  {false,true,true,false,guideInspectorClear}, // explicit panel stays open
  {false,true,false,false,guideInspectorKeep},
  {false,false,true,false,guideInspectorKeep},
 }{if got:=guideInspectorOutside(c.temporary,c.selected,c.canvasLeft,c.excluded);got!=c.want{t.Fatal(c,got)}}
}

func TestLayoutGuidesCanvasDeleteAndCaret(t *testing.T){
 var s layoutGuideState
 a,_:=s.add(1,guidePDFX,20);b,_:=s.add(1,guidePDFY,30);c,_:=s.add(2,guidePDFX,40)
 sel:=layoutGuideSelection{source:1,ids:[]layoutGuideID{a,b}}
 if owned,changed:=deleteCanvasGuideSelection(&s,&sel,2);owned||changed{t.Fatal("foreign page")}
 s.setGuideLocked(1,b,true)
 if owned,changed:=deleteCanvasGuideSelection(&s,&sel,1);!owned||changed||s.find(a)<0{t.Fatal("locked mixed selection must consume without partial deletion")}
 s.setGuideLocked(1,b,false)
 s.setAllGuidesLocked(true)
 if owned,changed:=deleteCanvasGuideSelection(&s,&sel,1);!owned||changed{t.Fatal("global lock")}
 s.setAllGuidesLocked(false)
 if owned,changed:=deleteCanvasGuideSelection(&s,&sel,1);!owned||!changed||s.find(a)>=0||s.find(b)>=0||s.find(c)<0||len(sel.ids)!=0{t.Fatal("guide only deletion")}
 if owned,changed:=deleteCanvasGuideSelection(&s,&sel,1);owned||changed{t.Fatal("empty selection")}
 rows:=[]layoutGuidePanelRow{{guide:layoutGuide{ID:b}},{group:layoutGuideGroup{ID:5}},{guide:layoutGuide{ID:a}}}
 if guidePanelCaret(rows,a,0,0)!=2||guidePanelCaret(rows,0,5,0)!=1||guidePanelCaret(rows,c,0,9)!=2||guidePanelCaret(nil,a,0,0)!=-1{t.Fatal("caret identity/fallback")}
}

func TestLayoutGuidesAuditIsolationAndFocus(t *testing.T){
 var s layoutGuideState
 a,_:=s.add(1,guidePDFX,20);b,_:=s.add(2,guidePDFY,30)
 var sel layoutGuideSelection
 if !sel.click(&s,1,a,false){t.Fatal("selection")}
 ctx,ok:=beginLayoutGuideContext(&s,2,b)
 if !ok||!ctx.apply(&s,&sel,2,guideContextDelete,layoutGuideColor{},true)||sel.source!=1||len(sel.ids)!=1||sel.ids[0]!=a||s.find(a)<0{t.Fatal("foreign-page context changed selection")}
 if !sel.click(&s,1,a,true)||sel.source!=0||len(sel.ids)!=0{t.Fatal("last toggle must clear scope")}
 for _,tc:=range []struct{enabled [4]bool;index,step,want int}{
  {[4]bool{true,false,true,false},0,1,2},
  {[4]bool{true,false,true,false},0,-1,2},
  {[4]bool{true,true,false,false},1,1,0},
  {[4]bool{true,false,false,false},0,1,0},
  {[4]bool{false,true,false,false},-1,1,1},
  {[4]bool{},0,1,-1},
 }{if got:=nextGuideStripFocus(tc.enabled,tc.index,tc.step);got!=tc.want{t.Fatal(tc,got)}}
}


func TestLayoutGuidesInspectorActivation(t *testing.T){
 for _,c:=range []struct{explicit,visible,want bool}{
  {false,false,true},{false,true,true},{true,false,true},{true,true,false},
 }{if got:=guideInspectorNeedsTemporary(c.explicit,c.visible);got!=c.want{t.Fatal(c,got)}}
 for _,c:=range []struct{primary,visible,sameWidth,temporary,full,busy,want bool}{
  {true,true,true,false,false,false,true},
  {false,true,true,false,false,false,false}, // dual secondary: keep original role during capture
  {true,false,true,false,false,false,false}, // collapsed: reveal after release
  {true,true,false,false,false,false,false}, // compact file slot: cannot resize during capture
  {true,true,true,true,false,false,false}, // already open
  {true,true,true,false,true,false,false},
  {true,true,true,false,false,true,false},
 }{if got:=guideInspectorCanPreview(c.primary,c.visible,c.sameWidth,c.temporary,c.full,c.busy);got!=c.want{t.Fatal(c,got)}}
}

func TestLayoutGuidesInspectorRoleSelection(t *testing.T){
 var s layoutGuideState
 a,_:=s.add(1,guidePDFX,10)
 b,_:=s.add(1,guidePDFY,20)
 c,_:=s.add(2,guidePDFX,30)
 d,_:=s.add(1,guidePDFX,40)
 s.setGuideHidden(1,b,true)
 s.setGuideLocked(1,d,true)
 old:=layoutGuideSelection{source:1,ids:[]layoutGuideID{a,b,c,d,a,999}}
 got:=restoreGuideCanvasSelection(&s,old)
 if got.source!=1||len(got.ids)!=2||got.ids[0]!=a||got.ids[1]!=d{t.Fatal(got)}
 if len(old.ids)!=6{t.Fatal("source selection changed")}
 s.setAllGuidesHidden(true)
 if got:=restoreGuideCanvasSelection(&s,old);got.source!=0||len(got.ids)!=0{t.Fatal(got)}
}

func TestLayoutGuidesNoOpDragSelects(t *testing.T){
 var s layoutGuideState
 id,_:=s.add(1,guidePDFX,50)
 p,_:=newLayoutRulerPage(searchRect{0,0,100,100},searchRect{0,0,100,100},0)
 start,end:=textPoint{50,30},textPoint{50,60}
 d,ok:=beginLayoutGuideDrag(&s,id,1,start,7,false)
 if !ok||!d.setGrabOffset(p){t.Fatal("start")}
 d.updateThreshold(end)
 before:=s.guides[0]
 if got,ok:=d.finishSelection(&s,1,p,end);!ok||got!=id||len(s.guides)!=1||s.guides[0]!=before{t.Fatal("no-op changed guide",got,ok,s.guides)}
 d.duplicate=true
 if got,ok:=d.finishSelection(&s,1,p,end);!ok||got==id||len(s.guides)!=2{t.Fatal("Ctrl drag did not duplicate",got,ok)}
 s.setAllGuidesLocked(true)
 if _,ok:=d.finishSelection(&s,1,p,end);ok{t.Fatal("global lock bypass")}
}
