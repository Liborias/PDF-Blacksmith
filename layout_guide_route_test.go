package main
import "testing"
func TestLayoutGuidesRouting(t *testing.T){
 base:=layoutGuideInput{enabled:true,validReader:true,validPage:true}
 cases:=[]struct{name string; edit func(*layoutGuideInput);want layoutGuideRoute}{
 {"ordinary canvas",func(i *layoutGuideInput){},guidePass},
 {"ruler",func(i *layoutGuideInput){i.strip=true},guideStartCreation},
 {"corner",func(i *layoutGuideInput){i.strip=true;i.corner=true},guidePass},
 {"guide before object",func(i *layoutGuideInput){i.hit=true},guideStartExisting},
 {"locked guide",func(i *layoutGuideInput){i.hit=true;i.locked=true},guideSelectLocked},
 {"locked ruler",func(i *layoutGuideInput){i.strip=true;i.locked=true},guidePass},
 {"right context",func(i *layoutGuideInput){i.event=guideRight;i.hit=true},guideContext},
 {"foreign capture",func(i *layoutGuideInput){i.hit=true;i.foreignGesture=true},guidePass},
 {"modal",func(i *layoutGuideInput){i.hit=true;i.blocked=true},guidePass},
 {"disabled",func(i *layoutGuideInput){i.hit=true;i.enabled=false},guidePass},
 {"no geometry",func(i *layoutGuideInput){i.hit=true;i.validPage=false},guidePass},
 {"move outside page",func(i *layoutGuideInput){i.owned=true;i.event=guideMove;i.validPage=false},guideContinue},
 {"release outside page",func(i *layoutGuideInput){i.owned=true;i.event=guideUp;i.validPage=false},guideFinish},
 {"escape",func(i *layoutGuideInput){i.owned=true;i.event=guideCancel},guideAbort},
 {"reader changed",func(i *layoutGuideInput){i.owned=true;i.validReader=false;i.event=guideUp},guideAbort},
 {"modal during drag",func(i *layoutGuideInput){i.owned=true;i.blocked=true},guideAbort},
 {"no duplicate down",func(i *layoutGuideInput){i.owned=true},guideConsume},
 }
 for _,c:=range cases{t.Run(c.name,func(t *testing.T){i:=base;c.edit(&i);if got:=routeLayoutGuideInput(i);got!=c.want{t.Fatal(got,c.want)}})}
}
