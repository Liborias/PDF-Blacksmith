package main

import (
	"bytes"
	"compress/zlib"
	"slices"
	"testing"
)

func TestProofToneCursorMapsRotationsAndScale(t *testing.T) {
	raster := &proofToneRaster{Width: 5, Height: 3}
	for _, sample := range []struct {
		angle, drawWidth, drawHeight, dx, dy int
		x, y                                 int
	}{
		{0, 5, 3, 3, 0, 3, 0},
		{0, 40, 24, 28, 4, 3, 0},
		{90, 24, 40, 20, 28, 3, 0},
		{180, 40, 24, 12, 20, 3, 0},
		{270, 24, 40, 4, 12, 3, 0},
		{270, 3, 5, 2, 4, 0, 2},
	} {
		x, y, ok := raster.pixelAt(sample.dx, sample.dy, sample.drawWidth, sample.drawHeight, sample.angle)
		if !ok || x != sample.x || y != sample.y {
			t.Errorf("%d° at (%d,%d) yielded (%d,%d,%t), want (%d,%d)",
				sample.angle, sample.dx, sample.dy, x, y, ok, sample.x, sample.y)
		}
	}
	for _, outside := range [][2]int{{-1, 0}, {0, -1}, {40, 0}, {0, 24}} {
		if _, _, ok := raster.pixelAt(outside[0], outside[1], 40, 24, 90); ok {
			t.Fatalf("sampled outside the drawn page at %v", outside)
		}
	}
}

func TestProofToneBufferReadsExactPixelFromBand(t *testing.T) {
	tile := bytes.Repeat([]byte{155, 175, 205, 235}, proofToneBandRows)
	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	if _, err := writer.Write(tile); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	raster := &proofToneRaster{
		Width: 4, Height: proofToneBandRows + 1,
		Bands: [][][]byte{
			{compressed.Bytes(), {245, 180, 25, 55}},
			{{255}},
			{{128}},
			{{255}, {65}},
			{{180}, {50, 0, 5, 6}},
		},
	}
	checks := []struct {
		y    int
		want []byte
	}{
		{0, []byte{80, 0, 127, 0, 75}},
		{31, []byte{80, 0, 127, 0, 75}},
		{32, []byte{75, 0, 127, 190, 255}},
		{0, []byte{80, 0, 127, 0, 75}},
	}
	var buffer proofToneBuffer
	for _, check := range checks {
		if got := buffer.sample(raster, 1, check.y); !slices.Equal(got, check.want) {
			t.Errorf("row %d: ink %v, want %v", check.y, got, check.want)
		}
	}
	if got := buffer.sample(raster, 1, 33); got != nil {
		t.Fatalf("sampled outside the raster: %v", got)
	}
	if got := raster.storedBytes(); got != int64(compressed.Len()+13) {
		t.Fatalf("retained plate data: %d bytes", got)
	}
	raster.Bands[0] = [][]byte{{1, 2}}
	if got := new(proofToneBuffer).sample(raster, 1, 0); got != nil {
		t.Fatalf("accepted a malformed compressed band: %v", got)
	}
}
