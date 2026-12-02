package main

import "testing"

func TestPropertyIconHelpPriority(t *testing.T) {
	for _,tc:=range []struct{states []propertyIconHelpState;want int}{
		{nil,-1},
		{[]propertyIconHelpState{{active:true,enabled:true},{hovered:true,enabled:true}},1},
		{[]propertyIconHelpState{{active:true,enabled:true},{focused:true,enabled:true}},0},
		{[]propertyIconHelpState{{active:true},{hovered:true}},0},
		{[]propertyIconHelpState{{focused:true,enabled:true}},0},
		{[]propertyIconHelpState{{hovered:true},{focused:true}},-1},
	} {
		if got:=propertyIconHelpChoice(tc.states);got!=tc.want {t.Fatalf("states %+v: %d want %d",tc.states,got,tc.want)}
	}
}
