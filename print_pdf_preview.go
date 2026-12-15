package main

import (
	"errors"
	"math"
)

// The print dialog already uses tenths of a millimetre for paper labels.
// These are physical sizes, independent of the installed printer list.
var printPDFFormats = []printerMediaOption{
	{name: "A4", width10mm: 2100, height10mm: 2970},
	{name: "A3", width10mm: 2970, height10mm: 4200},
	{name: "A5", width10mm: 1480, height10mm: 2100},
	{name: "A6", width10mm: 1050, height10mm: 1480},
	{name: "A2", width10mm: 4200, height10mm: 5940},
	{name: "Letter", width10mm: 2159, height10mm: 2794},
	{name: "Legal", width10mm: 2159, height10mm: 3556},
	{name: "Tabloid", width10mm: 2794, height10mm: 4318},
}

var errPrintPDFGeometry = errors.New("unverified PDF sheet geometry")
var errPrintPDFGaps = errors.New("PDF sheet gaps too large")

func (l printPDFLayout) gapsFit(g printNUpGaps) bool {
	paper, ok := l.paper()
	cols, rows, grid := printSheetGrid(l.perSide, l.landscape)
	if !ok || !grid || !g.valid() {
		return false
	}
	_, x := printPDFAxis(0, paper.size.width, g.xMM, cols)
	_, y := printPDFAxis(0, paper.size.height, g.yMM, rows)
	return x && y
}

type printPDFLayout struct {
	format    int
	landscape bool
	perSide   int
	oneUp     printScaleSettings
}

// One inch is exactly 254 tenths of a millimetre. This adapter lets
// the common zoom and pan code use physical units without a printer DC.
func (l printPDFLayout) viewportMetrics() printPaperMetrics {
	if l.format < 0 || l.format >= len(printPDFFormats) {
		return printPaperMetrics{}
	}
	f := printPDFFormats[l.format]
	w, h := f.width10mm, f.height10mm
	if l.landscape {
		w, h = h, w
	}
	return printPaperMetrics{paperW: w, paperH: h, areaW: w, areaH: h, dpiX: 254, dpiY: 254}
}

func (l printPDFLayout) paper() (printPDFPaper, bool) {
	m := l.viewportMetrics()
	if !validPrintMetrics(m) {
		return printPDFPaper{}, false
	}
	return printPDFPaper{size: pageSize{float64(m.paperW) * measurementPointsPerInch / 254, float64(m.paperH) * measurementPointsPerInch / 254}}, true
}

// The preview holds the exact plan. Only the screen transform needs an
// aspect ratio. It never feeds rounded screen positions back to the plan.
type printPDFPreview struct {
	plan    printPDFPlan
	pages   []printPage
	clipped int
}

func (l printPDFLayout) preview(pages []printPage, positions []int, geometry []readerPageGeometry, scale printScaleSettings, gaps printNUpGaps) (printPDFPreview, bool) {
	paper, ok := l.paper()
	if !ok {
		return printPDFPreview{}, false
	}
	plan, ok := planPrintPDFSheets(paper, pages, positions, geometry, scale, l.perSide, effectivePrintNUpGaps(l.perSide, gaps))
	if !ok {
		return printPDFPreview{}, false
	}
	result := printPDFPreview{plan: plan, pages: make([]printPage, len(positions))}
	for i, pos := range positions {
		result.pages[i] = pages[pos]
		cell := plan.sides[i/l.perSide].cells[i%l.perSide]
		if cell.destination != cell.clip {
			result.clipped++
		}
	}
	return result, true
}

// The renderer already reads the source /Rotate, CropBox and UserUnit.
// It receives the working rotation only. The matrix in the output plan
// is for raw PDF content, not for rendering the preview bitmap again.
func (p printPDFPreview) batch(index int) ([]printPreviewCellRequest, bool) {
	n := p.plan.columns * p.plan.rows
	limit, ok := printPreviewCellLimit(n)
	if !ok || index < 0 || index >= len(p.plan.sides) {
		return nil, false
	}
	cells := p.plan.sides[index].cells
	if len(cells) == 0 || len(cells) != min(n, len(p.pages)-index*n) {
		return nil, false
	}
	requests := make([]printPreviewCellRequest, len(cells))
	for slot, cell := range cells {
		i := index*n + slot
		if cell.source != p.pages[i].number || !cell.destination.valid() || !cell.clip.valid() {
			return nil, false
		}
		edge := max(cell.destination.right-cell.destination.left, cell.destination.top-cell.destination.bottom)
		// Match the existing preview budget even for a partial last side.
		pixels := int(math.Ceil(min(float64(limit), edge*300/measurementPointsPerInch)))
		requests[slot] = printPreviewCellRequest{i, min(limit, printPreviewRasterTarget(pixels))}
	}
	return requests, true
}

// PDF has Y up. Round only the final screen edges so adjacent cells meet.
// Extremely large custom placements must not overflow native GDI bounds.
func (tr printPreviewTransform) pdfScreenRect(r printPDFRect) (printLayoutRect, bool) {
	if !r.valid() || !finitePositivePrintValue(tr.scale) {
		return printLayoutRect{}, false
	}
	k := tr.scale / measurementPointsPerInch
	x1, x2 := tr.left+r.left*k, tr.left+r.right*k
	y1, y2 := tr.top+tr.height-r.top*k, tr.top+tr.height-r.bottom*k
	for _, v := range [...]float64{x1, x2, y1, y2} {
		if !readerGeometryFinite(v) || math.Abs(v) > maxPrintCoordinate {
			return printLayoutRect{}, false
		}
	}
	l, t := int(math.Round(x1)), int(math.Round(y1))
	return printLayoutRect{l, t, int(math.Round(x2)) - l, int(math.Round(y2)) - t}, true
}
