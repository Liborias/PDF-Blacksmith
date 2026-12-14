package main

import (
	"bytes"
	"compress/zlib"
	"io"
)

// Keep in sync with TONE_BAND_ROWS in proof.py. The raster uses the
// orientation of the Ghostscript plates, before the reader's rotation.
const proofToneBandRows = 32

type proofToneRaster struct {
	Width  int        `json:"width"`
	Height int        `json:"height"`
	Bands  [][][]byte `json:"bands"`
}

func (r *proofToneRaster) storedBytes() (size int64) {
	if r == nil {
		return 0
	}
	for _, plate := range r.Bands {
		for _, band := range plate {
			size += int64(len(band))
		}
	}
	return size
}

// Map a pixel center in the drawn page rectangle back to an exact sample
// of the unrotated plate. Both user zoom and monitor DPI affect drawWidth
// and drawHeight, and never change the plate data.
func (r *proofToneRaster) pixelAt(dx, dy, drawWidth, drawHeight, rotation int) (x, y int, ok bool) {
	if r == nil || r.Width <= 0 || r.Height <= 0 ||
		dx < 0 || dx >= drawWidth || dy < 0 || dy >= drawHeight {
		return 0, 0, false
	}
	width, height := r.Width, r.Height
	if rotation == 90 || rotation == 270 {
		width, height = height, width
	}
	u := int((2*int64(dx) + 1) * int64(width) / (2 * int64(drawWidth)))
	v := int((2*int64(dy) + 1) * int64(height) / (2 * int64(drawHeight)))
	switch rotation {
	case 0:
		return u, v, true
	case 90:
		return v, r.Height - 1 - u, true
	case 180:
		return r.Width - 1 - u, r.Height - 1 - v, true
	case 270:
		return r.Width - 1 - v, u, true
	default:
		return 0, 0, false
	}
}

type proofToneBuffer struct {
	raster *proofToneRaster
	band   int
	plates [][]byte
}

func (buffer *proofToneBuffer) sample(r *proofToneRaster, x, y int) []byte {
	if r == nil || x < 0 || x >= r.Width || y < 0 || y >= r.Height {
		return nil
	}
	band, offset := y/proofToneBandRows, y%proofToneBandRows*r.Width+x
	if r != buffer.raster || band != buffer.band {
		size := min(proofToneBandRows, r.Height-band*proofToneBandRows) * r.Width
		plates := make([][]byte, len(r.Bands))
		for i, bands := range r.Bands {
			if len(bands) == 1 && len(bands[0]) == 1 {
				plates[i] = bands[0] // The entire plate has one tone.
			} else if band < len(bands) {
				plates[i] = decodeProofToneBand(bands[band], size)
			}
			if len(plates[i]) == 0 {
				return nil
			}
		}
		*buffer = proofToneBuffer{r, band, plates}
	}
	ink := make([]byte, len(buffer.plates))
	for i, plate := range buffer.plates {
		index := offset
		if len(plate) == 1 {
			index = 0
		}
		ink[i] = 255 - plate[index]
	}
	return ink
}

func decodeProofToneBand(data []byte, size int) []byte {
	switch {
	case len(data) == 1, len(data) == size:
		return data
	case len(data) == 0, len(data) > size:
		return nil
	}
	reader, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	defer reader.Close()
	samples := make([]byte, size)
	if _, err := io.ReadFull(reader, samples); err != nil {
		return nil
	}
	var extra [1]byte
	if n, err := reader.Read(extra[:]); n != 0 || err != io.EOF {
		return nil
	}
	return samples
}
