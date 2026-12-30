package main

import (
	"strings"
	"testing"
)

func TestInlineFaceCheckSummary(t *testing.T) {
	r := fontSwapReport{Selected:faceUsage{"Demo-Bold",4,[]int{1,2,3,7}},Missing:[]string{"ř","?"},Required:15}
	for _, l := range []uiLocale{uiCzech,uiEnglish} {
		s := r.report(l,"Demo Regular")
		for _, v := range []string{"1–3, 7","Demo-Bold","Demo Regular","ř","?",l.text("win32.swap.failed")} {
			if !strings.Contains(s,v) { t.Fatal(s,v) }
		}
	}
	a := &app{}
	p := &fontPicker{swap:&faceCheckSession{serial:9,done:make(chan response,1)}}
	a.fontPicker=p
	p.swap.done <- response{}
	a.receiveFaceCheck(8)
	if len(p.swap.done)!=1 { t.Fatal("stale result consumed") }
}
