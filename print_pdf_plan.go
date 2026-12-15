package main

// Shared snapshot from printDocument. Number is one-based in the working
// source. Size is the physical CropBox after both intrinsic and draft turns.
// Rotation here is only the working change, as expected by print_page.
type printPage struct {
	number, rotation int
	size             pageSize
}

// Oriented format and independent edge insets, all in points. Zero insets
// give the whole sheet to PDF output, without inventing printer margins.
type printPDFPaper struct {
	size                     pageSize
	left, bottom, right, top float64
}

// Sheet coordinates use the PDF origin at bottom left and positive Y up.
type printPDFRect struct{ left, bottom, right, top float64 }

func (r printPDFRect) valid() bool {
	return finitePositivePrintValue(r.right-r.left) && finitePositivePrintValue(r.top-r.bottom)
}

type printPDFCell struct {
	source, rotation          int        // one-based source number and total clockwise degrees
	crop                      [4]float64 // unrotated source CropBox in raw PDF user units
	bounds, destination, clip printPDFRect
	scale                     float64 // physical scale, excluding UserUnit
	// PDF [a b c d e f] maps raw source content into sheet points.
	// The consumer must clip in sheet space and apply this matrix once.
	matrix [6]float64
}

type printPDFPlan struct {
	paper printPDFPaper
	printSheetPlan[printPDFCell]
}

type printPDFSpan struct{ start, end float64 }

// Keep shared edges identical at zero gap and anchor both outer edges
// exactly. A single column or row retains the setting but consumes no gap.
func printPDFAxis(start, end, gapMM float64, parts int) ([4]printPDFSpan, bool) {
	var spans [4]printPDFSpan
	if parts < 1 || parts > len(spans) {
		return spans, false
	}
	if parts == 1 {
		gapMM = 0
	}
	gap, ok := measureMillimetre.toPoints(gapMM)
	width := (end - start - float64(parts-1)*gap) / float64(parts)
	if !ok || !finitePositivePrintValue(width) {
		return spans, false
	}
	next := start
	for i := range parts {
		edge := end
		if i+1 < parts {
			edge = start + float64(i+1)*width + float64(i)*gap
		}
		if edge <= next {
			return spans, false
		}
		spans[i] = printPDFSpan{next, edge}
		next = edge + gap
	}
	return spans, true
}

// positions comes from printRangePositions, in the same logical order as
// the print preview. Geometry is indexed by source page, not by selection.
// Neither the preview viewport nor a DC is required to build this plan.
func planPrintPDFSheets(paper printPDFPaper, pages []printPage, positions []int, geometry []readerPageGeometry,
	settings printScaleSettings, perSide int, gaps printNUpGaps) (printPDFPlan, bool) {
	size := paper.size
	cols, rows, ok := printSheetGrid(perSide, size.width > size.height)
	if !ok || !gaps.validFor(perSide) ||
		paper.left < 0 || paper.bottom < 0 || paper.right < 0 || paper.top < 0 {
		return printPDFPlan{}, false
	}
	x, okX := printPDFAxis(paper.left, size.width-paper.right, gaps.xMM, cols)
	y, okY := printPDFAxis(paper.bottom, size.height-paper.top, gaps.yMM, rows)
	if !okX || !okY {
		return printPDFPlan{}, false
	}
	plan, ok := planPrintSheets(cols, rows, len(positions), settings, gaps, func(i, slot int) (printPDFCell, bool) {
		pos := positions[i]
		if pos < 0 || pos >= len(pages) || i > 0 && pos <= positions[i-1] {
			return printPDFCell{}, false
		}
		// Slots start at the upper left, even on a partially filled side.
		col, row := x[slot%cols], y[rows-1-slot/cols]
		bounds := printPDFRect{col.start, row.start, col.end, row.end}
		return placePrintPDFPage(pages[pos], geometry, bounds, settings)
	})
	if !ok {
		return printPDFPlan{}, false
	}
	return printPDFPlan{paper, plan}, true
}

func placePrintPDFPage(page printPage, geometry []readerPageGeometry, bounds printPDFRect, settings printScaleSettings) (printPDFCell, bool) {
	box, unit, intrinsic, ok := readerGeometryForPage(geometry, page.number, "crop")
	if !ok || !bounds.valid() || !finitePositivePrintValue(unit) ||
		intrinsic < 0 || intrinsic >= 360 || intrinsic%90 != 0 ||
		page.rotation < 0 || page.rotation >= 360 || page.rotation%90 != 0 {
		return printPDFCell{}, false
	}
	angle := (intrinsic + page.rotation) % 360
	b := box.bounds
	w, h := (b[2]-b[0])*unit, (b[3]-b[1])*unit
	if angle%180 != 0 {
		w, h = h, w
	}
	// The viewer may use fallback dimensions to keep a page visible.
	// They cannot authorize placement without matching source geometry.
	if (pageSize{w, h}) != page.size {
		return printPDFCell{}, false
	}
	bw, bh := bounds.right-bounds.left, bounds.top-bounds.bottom
	factor, ok := printScaleFactor(bw/measurementPointsPerInch, bh/measurementPointsPerInch, w, h, settings)
	if !ok {
		return printPDFCell{}, false
	}
	scale := factor * measurementPointsPerInch
	dx, dy := (bw-w*scale)/2, (bh-h*scale)/2
	if settings.mode == printScaleFit {
		dx, dy = max(0, dx), max(0, dy)
	}
	dst := printPDFRect{bounds.left + dx, bounds.bottom + dy, bounds.right - dx, bounds.top - dy}
	// Negative offsets on an oversized page are intentional. Intersect
	// only the visible area and keep the original destination and scale.
	clip := printPDFRect{max(dst.left, bounds.left), max(dst.bottom, bounds.bottom),
		min(dst.right, bounds.right), min(dst.top, bounds.top)}
	s := unit * scale
	if !dst.valid() || !clip.valid() || !finitePositivePrintValue(s) {
		return printPDFCell{}, false
	}
	x, y := dst.left, dst.bottom
	var matrix [6]float64
	switch angle {
	case 0:
		matrix = [6]float64{s, 0, 0, s, x - s*b[0], y - s*b[1]}
	case 90:
		matrix = [6]float64{0, -s, s, 0, x - s*b[1], y + s*b[2]}
	case 180:
		matrix = [6]float64{-s, 0, 0, -s, x + s*b[2], y + s*b[3]}
	case 270:
		matrix = [6]float64{0, s, -s, 0, x + s*b[3], y - s*b[0]}
	}
	if !readerGeometryFinite(matrix[4]) || !readerGeometryFinite(matrix[5]) {
		return printPDFCell{}, false
	}
	return printPDFCell{source: page.number, rotation: angle, crop: b, bounds: bounds,
		destination: dst, clip: clip, scale: scale, matrix: matrix}, true
}
