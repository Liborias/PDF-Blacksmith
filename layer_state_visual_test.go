package main

import (
	"slices"
	"testing"
)

func TestLayerStateIcons(t *testing.T) {
	for _,tt:=range []struct{state string;locked bool;want []string}{
		{"on",false,[]string{"i-guide_eye"}},
		{"off",false,[]string{"i-guide_eye_off"}},
		{"on",true,[]string{"i-guide_eye","i-guide_lock"}},
		{"off",true,[]string{"i-guide_eye_off","i-guide_lock"}},
		{"unknown",true,[]string{"i-guide_lock"}},
		{"unknown",false,nil},{"",false,nil},
	} {
		if got:=layerStateIcons(tt.state,tt.locked); !slices.Equal(got,tt.want) { t.Fatalf("%s/%t: %v",tt.state,tt.locked,got) }
	}
}

func TestLayerTypeIcon(t *testing.T) {
	for kind,want:=range map[string]string{
		"path":"i-nav_objects", "shading":"i-nav_objects", "image":"i-image_edit",
		"form":"i-group_objects", "group":"i-group_objects", "object_group":"i-group_objects",
		"widget":"i-nav_forms", "text":"i-nav_text", "hidden_text":"i-nav_text",
		"unknown":"i-nav_objects", "":"i-nav_objects",
	} {
		if got:=layerTypeIcon(kind);got!=want { t.Fatalf("%s: %s != %s",kind,got,want) }
	}
}

func TestLayerUnavailable(t *testing.T) {
	for _,tt:=range []struct{branch bool;object,text int;want bool}{
		{false,0,0,true},{true,0,0,false},{false,-1,0,false},
		{false,2,0,false},{false,0,3,false},{true,2,0,false},
	} {
		if got:=layerItemUnavailable(tt.branch,tt.object,tt.text);got!=tt.want { t.Fatalf("%+v: %t",tt,got) }
	}
}

func TestLayerRowTooltipText(t *testing.T) {
	for _,tt:=range []struct{label,defaultState string;ocg bool;want string}{
		{"Kóty · vypnuto · uzamčeno","Vrstvy PDF · výchozí stav",true,"Kóty · vypnuto · uzamčeno\r\nVrstvy PDF · výchozí stav"},
		{"Dimensions · unspecified","PDF layers · default state",true,"Dimensions · unspecified\r\nPDF layers · default state"},
		{"Neviditelný text 1","Vrstvy PDF · výchozí stav",false,"Neviditelný text 1"},
		{"Form field 1 · Field name","",false,"Form field 1 · Field name"},
		{"","PDF layers · default state",true,""},
	} {
		if got:=layerRowTooltipText(tt.label,tt.defaultState,tt.ocg);got!=tt.want { t.Fatalf("%q != %q",got,tt.want) }
	}
}

func TestLayerCanvasSelected(t *testing.T) {
	objects,texts:=map[int]bool{0:true,-1:true,3:true},map[int]bool{0:true,7:true}
	for _,tt:=range []struct{object,text int;want bool}{
		{0,0,false},{-1,0,true},{3,0,true},{0,7,true},{1,0,false},{0,1,false},
	} {
		if got:=layerCanvasSelected(tt.object,tt.text,objects,texts);got!=tt.want { t.Fatalf("%+v: %t",tt,got) }
	}
}
func TestLayerChevronHit(t *testing.T) {
	for width:=0;width<=500;width++ {
		for depth:=0;depth<=20;depth++ {
			indent:=min(4+min(depth,12)*12,max(4,width-70))
			paint:=layoutBookmarkRow(width,indent,17,14,5,4,24,33)
			hit:=layoutBookmarkRow(width,indent,17,0,5,4,24,0)
			if paint.branchLeft!=hit.branchLeft || paint.branchRight!=hit.branchRight { t.Fatal("paint and hit differ") }
			for _,x:=range []int{hit.branchLeft-1,hit.branchLeft,hit.branchRight-1,hit.branchRight} {
				want:=paint.branchRight-paint.branchLeft>=12 && x>=paint.branchLeft && x<paint.branchRight
				if layerChevronHit(hit,x,12)!=want { t.Fatalf("width=%d depth=%d x=%d",width,depth,x) }
			}
		}
	}
}

func TestLayerHelpForRow(t *testing.T) {
	for _,tt:=range []struct{
		ocg,branch,hidden,hasItem bool
		object,text int
		want layerHelpKind
	}{
		{false,false,false,false,0,0,layerHelpDefault},
		{true,false,false,false,0,0,layerHelpOCG},
		{false,true,false,false,0,0,layerHelpBranch},
		{false,true,false,true,0,7,layerHelpBranch},
		{false,true,false,true,2,0,layerHelpSelectableBranch},
		{false,false,false,true,-1,0,layerHelpObject},
		{false,false,false,true,0,7,layerHelpObject},
		{false,false,false,true,0,0,layerHelpUnavailable},
		{false,false,true,true,0,7,layerHelpHiddenText},
		{false,false,true,true,0,0,layerHelpHiddenTextUnavailable},
	} {
		if got:=layerHelpForRow(tt.ocg,tt.branch,tt.hidden,tt.hasItem,tt.object,tt.text);got!=tt.want {
			t.Fatalf("%+v: %v != %v",tt,got,tt.want)
		}
	}
}

// At short heights keep the list instead of a fixed explanation band.
func TestLayerHelpLayout(t *testing.T) {
	for _,dpi:=range []int{96,120,144,192} {
		d:=func(n int)int{return n*dpi/96}
		for width:=0;width<=d(320);width++ {
			for height:=0;height<=d(600);height+=7 {
				top,shown:=layerHelpLayout(width,height,d(62),d(60),d(24),d(120))
				if top<d(62) || (!shown && top!=d(62)) || (shown && (width<d(120) || height-top<d(24))) {
					t.Fatalf("width=%d height=%d dpi=%d top=%d shown=%v",width,height,dpi,top,shown)
				}
			}
		}
	}
}
