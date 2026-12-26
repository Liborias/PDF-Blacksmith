package main

import "testing"

// The reader and inline preview must agree on valid device scales and crops.
func TestInlineZoomTiles(t *testing.T) {
	a := &app{mode: idTextTab}
	for _, dpi := range []int{96, 144, 192, 288, 480} {
		for _, secondary := range []bool{false, true} {
			v := &documentView{app: a, secondary: secondary, viewport: rect{0, 0, 5120, 2880}}
			v.order = []int{1}
			v.zoom = readingPresetScale(3200, dpi)
			v.spread = layoutPage(pageSize{595, 842}, 0, v.zoom, 18)
			v.scrollX, v.scrollY = v.spread.width/2, v.spread.height/2
			v.syncDetails()
			total := 0
			for _, tile := range v.visibleDetails {
				if !inlinePreviewFits(tile.Zoom, tile.X, tile.Y, tile.Width, tile.Height) || tile.Width*tile.Height > 4<<20 {
					t.Fatal(tile)
				}
				total += tile.Width * tile.Height
			}
			if total < 5120*2880 || total*4 > detailCacheCeiling {
				t.Fatal(dpi, secondary, total)
			}
		}
	}
}
