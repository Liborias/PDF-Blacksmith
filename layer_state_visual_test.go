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
		"form":"i-group_objects", "group":"i-group_objects",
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
