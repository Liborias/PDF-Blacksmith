package main

import (
	"fmt"
	"math"
	"testing"
)

func printPDFSample(source, intrinsic, draft int, unit float64, box [4]float64) (printPage, readerPageGeometry) {
	w, h := (box[2]-box[0])*unit, (box[3]-box[1])*unit
	if (intrinsic+draft)%180 != 0 {
		w, h = h, w
	}
	g := readerPageGeometry{rotation: intrinsic, userUnit: unit}
	g.boxes[0] = readerGeometryBox{[4]float64{box[0] - 7, box[1] - 2, box[2] + 9, box[3] + 11}, true}
	g.boxes[1] = readerGeometryBox{box, true}
	return printPage{source, draft, pageSize{w, h}}, g
}

func checkPrintPDFRect(t *testing.T, got, want printPDFRect, tolerance float64) {
	t.Helper()
	if !got.valid() || math.Abs(got.left-want.left) > tolerance || math.Abs(got.right-want.right) > tolerance ||
		math.Abs(got.top-want.top) > tolerance || math.Abs(got.bottom-want.bottom) > tolerance {
		t.Fatalf("got %+v, want %+v within %g pt", got, want, tolerance)
	}
}

// Use the same printable box for both projections. Only the device side
// rounds gaps, partitions, centered offsets and output sizes to pixels.
func TestPrintNUpPDFPreviewAgreement(t *testing.T) {
	pages := make([]printPage, 17)
	geometry := make([]readerPageGeometry, len(pages))
	var positions []int
	var dimensions [][2]float64
	for i := range pages {
		source := len(pages) - i
		pages[i], geometry[source-1] = printPDFSample(source, i%4*90, i/4%4*90, 1.25, [4]float64{-11, 30, 410 + float64(i), 630})
		positions = append(positions, i)
		dimensions = append(dimensions, [2]float64{pages[i].size.width, pages[i].size.height})
	}
	for _, tc := range []struct {
		name string
		m    printPaperMetrics
	}{
		{"A4", printPaperMetrics{2100, 2970, 0, 0, 2100, 2970, 254, 254}},
		{"A3-landscape", printPaperMetrics{4200, 2970, 17, 28, 4128, 2891, 254, 254}},
		{"Letter", printPaperMetrics{2550, 3300, 39, 62, 2451, 3179, 300, 300}},
		{"A4-unequal-DPI", printPaperMetrics{4200, 2970, 81, 46, 4043, 2859, 508, 254}},
	} {
		m := tc.m
		px, py := 72/float64(m.dpiX), 72/float64(m.dpiY)
		paper := printPDFPaper{size: pageSize{float64(m.paperW) * px, float64(m.paperH) * py},
			left: float64(m.offsetX) * px, top: float64(m.offsetY) * py,
			right: float64(m.paperW-m.offsetX-m.areaW) * px, bottom: float64(m.paperH-m.offsetY-m.areaH) * py}
		fromDC := func(b printClipBounds) printPDFRect {
			return printPDFRect{float64(m.offsetX+b.left) * px, float64(m.paperH-m.offsetY-b.bottom) * py,
				float64(m.offsetX+b.right) * px, float64(m.paperH-m.offsetY-b.top) * py}
		}
		for _, n := range []int{1, 2, 4, 6, 9, 16} {
			gaps := printNUpGaps{2.35, 4.27}
			scales := []printScaleSettings{{mode: printScaleFit}}
			if n == 1 {
				gaps = printNUpGaps{}
				scales = append(scales, printScaleSettings{mode: printScaleActual}, printScaleSettings{printScaleCustom, 137.5})
			}
			for _, settings := range scales {
				t.Run(fmt.Sprintf("%s/%d-up/scale-%d", tc.name, n, settings.mode), func(t *testing.T) {
					preview, ok := planPrintNUpWithGaps(m, dimensions, settings, n, gaps)
					pdf, okPDF := planPrintPDFSheets(paper, pages, positions, geometry, settings, n, gaps)
					if !ok || !okPDF || pdf.paper != paper || preview.columns != pdf.columns || preview.rows != pdf.rows ||
						len(preview.sides) != len(pdf.sides) || len(pdf.sides) != (len(pages)+n-1)/n {
						t.Fatal("inconsistent plans")
					}
					for i, side := range pdf.sides {
						requests, ok := planPrintPreviewSide(preview, i, len(pages))
						if !ok || len(requests) != len(side.cells) {
							t.Fatal("preview requests", i)
						}
						for slot, c := range side.cells {
							p := preview.sides[i].cells[slot]
							v, ok := printNUpVisibleBounds(m, p)
							if !ok || c.source != pages[requests[slot].index].number || c.bounds != pdf.sides[0].cells[slot].bounds {
								t.Fatal("visible page or slot", i, slot)
							}
							d := p.placement
							dst := printClipBounds{d.x, d.y, d.x + d.width, d.y + d.height}
							pitch := max(px, py)
							checkPrintPDFRect(t, c.bounds, fromDC(p.bounds), 1.5*pitch)
							checkPrintPDFRect(t, c.destination, fromDC(dst), 2.5*pitch)
							checkPrintPDFRect(t, c.clip, fromDC(v), 2.5*pitch)
						}
					}
				})
			}
		}
	}
}

func TestPrintNUpPDFRotationAndCrop(t *testing.T) {
	// The media box is larger. Include a negative origin, /UserUnit and
	// an asymmetric interior point to catch mirroring or a double rotation.
	box := [4]float64{-30.5, 17, 89.5, 217}
	paper := printPDFPaper{size: pageSize{612, 792}}
	for intrinsic := 0; intrinsic < 360; intrinsic += 90 {
		for draft := 0; draft < 360; draft += 90 {
			page, g := printPDFSample(1, intrinsic, draft, 2.5, box)
			pdf, ok := planPrintPDFSheets(paper, []printPage{page}, []int{0}, []readerPageGeometry{g},
				printScaleSettings{mode: printScaleActual}, 1, printNUpGaps{})
			if !ok {
				t.Fatal(intrinsic, draft)
			}
			c := pdf.sides[0].cells[0]
			angle := (intrinsic + draft) % 360
			if c.rotation != angle || c.crop != box || c.scale != 1 || c.clip != c.destination {
				t.Fatal(c)
			}
			want := printPDFRect{156, 146, 456, 646}
			if angle == 90 || angle == 270 {
				want = printPDFRect{56, 246, 556, 546}
			}
			checkPrintPDFRect(t, c.destination, want, 1e-10)
			m := c.matrix
			for _, p := range []textPoint{{box[0], box[1]}, {box[2], box[1]}, {box[2], box[3]}, {box[0], box[3]}, {5.25, 163}} {
				// Independently compare to the reader's normalized visual coordinates.
				visual := pdfPointToText(p, box, angle)
				x, y := m[0]*p[0]+m[2]*p[1]+m[4], m[1]*p[0]+m[3]*p[1]+m[5]
				if math.Abs(x-(want.left+visual[0]*(want.right-want.left))) > 1e-10 ||
					math.Abs(y-(want.top-visual[1]*(want.top-want.bottom))) > 1e-10 {
					t.Fatal("corner", intrinsic, draft, p, x, y)
				}
			}
		}
	}
}

func TestPrintNUpPDFScaleAndClip(t *testing.T) {
	paper := printPDFPaper{size: pageSize{480, 350}, left: 30, bottom: 15, right: 50, top: 35}
	raw := []byte(`[{"boxes":{"media":[0,-30,600,200],"crop":[25,-12,525,188]},"user_unit":1,"rotation":0}]`)
	geo := decodeReaderGeometry(raw, []map[string][2]float64{{"media": {600, 230}, "crop": {500, 200}}})
	page := printPage{1, 0, pageSize{500, 200}}
	for _, tc := range []struct {
		settings  printScaleSettings
		scale     float64
		dst, clip printPDFRect
	}{
		{printScaleSettings{mode: printScaleFit}, .8, printPDFRect{30, 85, 430, 245}, printPDFRect{30, 85, 430, 245}},
		{printScaleSettings{mode: printScaleActual}, 1, printPDFRect{-20, 65, 480, 265}, printPDFRect{30, 65, 430, 265}},
		{printScaleSettings{printScaleCustom, 175}, 1.75, printPDFRect{-207.5, -10, 667.5, 340}, printPDFRect{30, 15, 430, 315}},
	} {
		pdf, ok := planPrintPDFSheets(paper, []printPage{page}, []int{0}, geo, tc.settings, 1, printNUpGaps{})
		if !ok {
			t.Fatal(tc)
		}
		c := pdf.sides[0].cells[0]
		checkPrintPDFRect(t, c.bounds, printPDFRect{30, 15, 430, 315}, 0)
		checkPrintPDFRect(t, c.destination, tc.dst, 1e-10)
		checkPrintPDFRect(t, c.clip, tc.clip, 1e-10)
		if math.Abs(c.scale-tc.scale) > 1e-12 || math.Abs(c.matrix[0]-tc.scale) > 1e-12 ||
			math.Abs(c.matrix[4]+25*tc.scale-tc.dst.left) > 1e-10 {
			t.Fatal("rescaled after clip", c)
		}
	}
}

func TestPrintNUpPDFLogicalRange(t *testing.T) {
	pages := make([]printPage, 6)
	geo := make([]readerPageGeometry, 6)
	for i, source := range []int{6, 1, 4, 3, 2, 5} {
		pages[i], geo[source-1] = printPDFSample(source, 0, i%4*90, 1, [4]float64{0, 0, 200 + float64(source), 300})
	}
	positions, err := printRangePositions(6, 1, nil, printScopeCustom, "1,3-6", printParityOdd)
	if err != nil {
		t.Fatal(err)
	}
	geo[0] = readerPageGeometry{} // unselected, does not invalidate this range
	paper := printPDFPaper{size: pageSize{792, 612}}
	gaps := printNUpGaps{12.7, 900}
	pdf, ok := planPrintPDFSheets(paper, pages, positions, geo, printScaleSettings{}, 2, gaps)
	if !ok || pdf.columns != 2 || pdf.rows != 1 || pdf.gaps != gaps || len(pdf.sides) != 2 ||
		len(pdf.sides[0].cells) != 2 || len(pdf.sides[1].cells) != 1 {
		t.Fatal("range")
	}
	pages[0] = printPage{}
	geo[5] = readerPageGeometry{}
	positions[0] = 3
	a, b, c := pdf.sides[0].cells[0], pdf.sides[0].cells[1], pdf.sides[1].cells[0]
	if a.source != 6 || b.source != 4 || c.source != 2 || a.crop[2] != 206 || b.rotation != 180 || a.bounds != c.bounds {
		t.Fatal("snapshot or order", pdf)
	}
	checkPrintPDFRect(t, a.bounds, printPDFRect{0, 0, 378, 612}, 1e-10)
	checkPrintPDFRect(t, b.bounds, printPDFRect{414, 0, 792, 612}, 1e-10)
}

func TestPrintNUpPDFExactGaps(t *testing.T) {
	paper := printPDFPaper{size: pageSize{210 * 72 / 25.4, 297 * 72 / 25.4}, left: 3.71, bottom: 0.21, right: 10.23, top: 11.92}
	var pages []printPage
	var geo []readerPageGeometry
	var positions []int
	for i := range 16 {
		page, g := printPDFSample(i+1, 0, 0, 1, [4]float64{0, 0, 18, 24})
		pages = append(pages, page)
		geo = append(geo, g)
		positions = append(positions, i)
	}
	for _, n := range []int{2, 4, 6, 9, 16} {
		for _, gaps := range []printNUpGaps{{}, {.0123, .0567}} {
			pdf, ok := planPrintPDFSheets(paper, pages, positions, geo, printScaleSettings{}, n, gaps)
			if !ok {
				t.Fatal(n, gaps)
			}
			cells := pdf.sides[0].cells
			first, last := cells[0].bounds, cells[n-1].bounds
			if first.left != paper.left || first.top != paper.size.height-paper.top ||
				last.right != paper.size.width-paper.right || last.bottom != paper.bottom {
				t.Fatal("outer edges", first, last)
			}
			checkGap := func(delta, mm float64) {
				t.Helper()
				if delta < 0 || mm == 0 && delta != 0 || math.Abs(delta-mm*72/25.4) > 1e-10 {
					t.Fatal("gap", delta, mm)
				}
			}
			for i, c := range cells {
				if i%pdf.columns != 0 {
					checkGap(c.bounds.left-cells[i-1].bounds.right, gaps.xMM)
				}
				if i >= pdf.columns {
					checkGap(cells[i-pdf.columns].bounds.bottom-c.bounds.top, gaps.yMM)
				}
				if c.destination != c.clip {
					t.Fatal("unexpected fit clipping", c)
				}
			}
		}
	}
}

func TestPrintNUpPDFRejectInvalid(t *testing.T) {
	paper := printPDFPaper{size: pageSize{612, 792}}
	page, g := printPDFSample(1, 0, 0, 1, [4]float64{0, 0, 100, 180})
	page2, g2 := printPDFSample(2, 90, 90, 2, [4]float64{7, 18, 157, 258})
	pages, geometry := []printPage{page, page2}, []readerPageGeometry{g, g2}
	positions, settings, gaps := []int{0, 1}, printScaleSettings{}, printNUpGaps{}
	reject := func(n int) {
		t.Helper()
		p, ok := planPrintPDFSheets(paper, pages, positions, geometry, settings, n, gaps)
		if ok || p.sides != nil || p.columns != 0 || p.paper != (printPDFPaper{}) {
			t.Fatal("invalid or partial plan", p)
		}
	}
	for _, n := range []int{-1, 0, 3, 8, 17} {
		reject(n)
	}
	for _, positions = range [][]int{nil, {-1}, {0, 1, 2}, {0, 0}, {1, 0}} {
		reject(1)
	}
	positions = []int{0, 1}
	for _, settings = range []printScaleSettings{{mode: 42}, {printScaleCustom, 0}, {printScaleCustom, 1001}, {printScaleCustom, math.Inf(1)}, {printScaleCustom, math.NaN()}} {
		reject(1)
	}
	for _, settings = range []printScaleSettings{{mode: printScaleActual}, {printScaleCustom, 100}} {
		reject(2)
	}
	settings = printScaleSettings{}
	for _, gaps = range []printNUpGaps{{0, -1}, {math.NaN(), 0}, {1, math.Inf(1)}, {220, 0}, {0, 290}} {
		reject(4)
	}
	gaps = printNUpGaps{1, 1}
	reject(1)
	gaps = printNUpGaps{}
	for _, paper = range []printPDFPaper{{}, {size: pageSize{math.Inf(1), 100}}, {size: pageSize{80, 100}, left: -1},
		{size: pageSize{70, 100}, top: math.NaN()}, {size: pageSize{80, 100}, bottom: 40, top: 60}} {
		reject(1)
	}
	paper = printPDFPaper{size: pageSize{612, 792}}
	// Invalid second page must also discard the completed first sheet.
	pages[1].size.width++
	reject(1)
	pages[1] = page2
	pages[1].rotation = 45
	reject(1)
	pages[1] = page2
	geometry[1].rotation = -90
	reject(1)
	geometry[1] = g2
	geometry[1].userUnit = math.NaN()
	reject(1)
	geometry[1] = g2
	geometry[1].boxes[1].valid = false
	reject(1)
	geometry = geometry[:1]
	reject(1)
}
