package main

import (
	"slices"
	"testing"
)

func TestInlineFontHistoryAndFilter(t *testing.T) {
	faces := []fontIdentity{{"pdf1", "Čas (z PDF)"}, {"pdf2", "Čas (z PDF)"}, {"a", "Arial"}, {"b", "Calibri"}, {"c", "Times"}, {"d", "Verdana"}, {"e", "Arial Narrow"}}
	var history []fontIdentity
	for _, i := range []int{0, 2, 3, 4, 5, 6, 2} {
		history = rememberFont(history, faces[i])
	}
	recent, list := fontMatches(faces, history, "")
	if !slices.Equal(recent, []int{2, 6, 5, 4, 3}) || len(list) != 7 {
		t.Fatal(recent, list)
	}
	for q, want := range map[string][]int{" čA ": {0, 1}, "riA": {2, 6}, "NARR": {6}, "zzz": nil} {
		r, m := fontMatches(faces, history, q)
		if len(r) != 0 || !slices.Equal(m, want) {
			t.Fatal(q, r, m)
		}
	}
	r, _ := fontMatches(faces[1:], rememberFont(history, faces[0]), "")
	if !slices.Equal(r, []int{1, 5, 4, 3}) {
		t.Fatal(r)
	}
}
