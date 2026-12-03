package main

import "testing"

func TestGuideDamageTracksOnlyDisplayedTiles(t *testing.T) {
	visible := screenTile{page: 1, screenRegion: screenRegion{Zoom: 2, Width: 320, Height: 320}}
	offscreen := screenTile{page: 1, screenRegion: screenRegion{Zoom: 2, X: 500, Width: 320, Height: 320}}
	v := documentView{visibleDetails: []screenTile{visible}, rasterDamage: map[screenTile]searchRect{offscreen: {}}}
	if v.guideRasterPending(1) {
		t.Fatal("an offscreen tile suppressed page guides")
	}
	v.rasterDamage[visible] = searchRect{}
	if !v.guideRasterPending(1) || v.guideRasterPending(2) {
		t.Fatal("a pending visible tile should suppress guides on its own page")
	}
	delete(v.rasterDamage, visible)
	v.rasterDamage[screenTile{page: 1}] = searchRect{}
	if !v.guideRasterPending(1) {
		t.Fatal("a pending base frame should suppress guides")
	}
}
