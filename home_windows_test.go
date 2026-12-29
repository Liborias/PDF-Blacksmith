package main

import (
	"path/filepath"
	"testing"
)

func TestHomePages(t *testing.T) {
	for _, tc := range [][6]int{
		{0,6,0,0,0,0}, {12,6,2,1,6,12}, {13,6,2,2,12,13},
		{13,12,2,1,12,13}, {4,6,-1,0,0,4}, {31,1,30,30,30,31},
	} {
		p, start, end := homePageRange(tc[0],tc[1],tc[2])
		if p != tc[3] || start != tc[4] || end != tc[5] { t.Fatalf("%v: %d %d %d",tc,p,start,end) }
	}
}

func TestHomeMissingPreview(t *testing.T) {
	r := renderHomePreview(nil, 2, filepath.Join(t.TempDir(), "missing.pdf"))
	if !r.missing || r.index != 2 || r.image != nil { t.Fatal("missing PDF must keep its own slot") }
}

func TestHomeControls(t *testing.T) {
	n := len(headerButtons)
	if headerButtons[n-2].id != idHeaderSave || headerButtons[n-1].id != idHeaderHome || len(uiIcons.mask("i-home", 18)) != 324 {
		t.Fatal("expected Save followed by Home")
	}
	var a app
	a.home.visible = true
	a.home.serial = 9
	a.home.results = make(chan homePreview, 1)
	a.home.results <- homePreview{index: 0}
	a.receiveHomePreview(8)
	if a.home.answered[0] { t.Fatal("stale preview applied") }
	a.home.stop()
	if a.home.results != nil || len(a.home.paths) != 0 { t.Fatal("stale results retained") }
}
