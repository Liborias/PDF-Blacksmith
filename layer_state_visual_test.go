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
