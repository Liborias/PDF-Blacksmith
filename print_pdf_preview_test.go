package main

import (
	"math"
	"testing"
)

func TestPrintNUpPDFPreviewSheets(t *testing.T) {
	var pages []printPage
	var geo []readerPageGeometry
	var positions []int
	for i := range 17 {
		page, g := printPDFSample(i+1, i%4*90, i/4%4*90, 1.25, [4]float64{-20, 11, 490, 710})
		pages = append(pages, page)
		geo = append(geo, g)
		positions = append(positions, i)
	}
	for format, medium := range printPDFFormats {
		for _, landscape := range []bool{false, true} {
			for _, n := range printNUpChoices {
				l := printPDFLayout{format: format, landscape: landscape, perSide: n}
				preview, ok := l.preview(pages, positions, geo, printScaleSettings{}, printNUpGaps{2.25, 4.5})
				if !ok || preview.clipped != 0 || len(preview.plan.sides) != (16+n)/n {
					t.Fatal(medium, n, landscape)
				}
				size := preview.plan.paper.size
				if (size.width > size.height) != landscape || math.Abs(min(size.width, size.height)*254/72-float64(medium.width10mm)) > 1e-8 {
					t.Fatal("paper", medium, size)
				}
				for _, zoom := range []int{100, 175, 300} {
					v := printPreviewViewport{zoom: zoom, panX: 18, panY: -40}
					tr, ok := v.transform(l.viewportMetrics(), printLayoutRect{17, 32, 701, 553}, 12)
					if !ok {
						t.Fatal("viewport")
					}
					seen := 0
					for i, side := range preview.plan.sides {
						batch, ok := preview.batch(i)
						if !ok || len(batch) != len(side.cells) {
							t.Fatal("batch", i)
						}
						budget := 0
						for j, r := range batch {
							cell := side.cells[j]
							if r.index != seen || r.pixels < 400 || r.pixels > 1200 || cell.source != seen+1 {
								t.Fatal("order", r, seen)
							}
							budget += r.pixels * r.pixels
							dst, ok := tr.pdfScreenRect(cell.destination)
							clip, visible := tr.pdfScreenRect(cell.clip)
							if !ok || !visible || dst != clip || dst.w <= 0 || dst.h <= 0 {
								t.Fatal("fit", cell, dst, clip)
							}
							left := tr.left + cell.destination.left*tr.width/size.width
							top := tr.top + (size.height-cell.destination.top)*tr.height/size.height
							if math.Abs(left-float64(dst.x)) > .5000001 || math.Abs(top-float64(dst.y)) > .5000001 {
								t.Fatal("wrong origin or rounding", tr, dst)
							}
							seen++
						}
						if budget > maxPrintPreviewSidePixels {
							t.Fatal("budget", budget)
						}
					}
					if seen != len(positions) {
						t.Fatal("lost pages")
					}
				}
			}
		}
	}
}

func TestPrintNUpPDFPreviewBoundaries(t *testing.T) {
	page, g := printPDFSample(1, 90, 90, 2, [4]float64{0, 0, 500, 700})
	l := printPDFLayout{perSide: 1}
	p, ok := l.preview([]printPage{page}, []int{0}, []readerPageGeometry{g}, printScaleSettings{mode: printScaleActual}, printNUpGaps{})
	if !ok || p.clipped != 1 {
		t.Fatal("actual size")
	}
	c := p.plan.sides[0].cells[0]
	var v printPreviewViewport
	tr, _ := v.transform(l.viewportMetrics(), printLayoutRect{0, 0, 444, 618}, 12)
	clip, ok := tr.pdfScreenRect(c.clip)
	dst, ok2 := tr.pdfScreenRect(c.destination)
	if !ok || !ok2 || clip != (printLayoutRect{12, 12, 420, 594}) || dst.x >= clip.x || dst.y >= clip.y || dst.w <= clip.w || dst.h <= clip.h {
		t.Fatal("oversize", dst, clip)
	}
	if _, ok := p.batch(1); ok {
		t.Fatal("side outside plan")
	}
	p.pages[0].number = 2
	if _, ok := p.batch(0); ok {
		t.Fatal("stale source mapping")
	}
	if _, ok := tr.pdfScreenRect(printPDFRect{0, 0, math.Inf(1), 5}); ok {
		t.Fatal("nonfinite bounds")
	}
	if _, ok := tr.pdfScreenRect(printPDFRect{0, 0, 1e15, 5}); ok {
		t.Fatal("unsafe draw")
	}
	l.perSide = 4
	if l.gapsFit(printNUpGaps{240, 0}) || !l.gapsFit(printNUpGaps{4, 5}) {
		t.Fatal("unusable gap")
	}
	l.format = -1
	if _, ok := l.paper(); ok {
		t.Fatal("unknown format")
	}
}

func TestPrintNUpPDFPreviewLocalization(t *testing.T) {
	for _, key := range []string{"Heading", "Target", "TargetHelp", "Reload", "PreviewOnly", "PreviewTitle", "PaperHelp", "GridHelp", "Geometry", "Gaps", "GapInput"} {
		id := uiMessage("win32.PrintPDF." + key)
		if uiCzech.text(id) == uiEnglish.text(id) || uiEnglish.text(id) == "" || uiCzech.text(id) == "" {
			t.Error(id)
		}
	}
}
