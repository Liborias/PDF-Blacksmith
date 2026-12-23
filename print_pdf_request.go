package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
)

// Version 1 is a plan, never an engine command. Transport the source and
// credentials separately. C5 must verify hashes on the bytes it consumes.
type printPDFRequestV1 struct {
	Version      int                `json:"version"`
	SourceSHA256 string             `json:"source_sha256"`
	Paper        [2]float64         `json:"paper_pt"`
	Grid         [2]int             `json:"grid"`
	Sheets       [][]printPDFSlot   `json:"sheets"`
	Forms        bool               `json:"forms"`
	Notes        bool               `json:"notes"`
	Conversion   printPDFConversion `json:"conversion"`
}

type printPDFConversion struct {
	Mode        string `json:"mode"`
	GrayProfile string `json:"gray_profile,omitempty"`
	ICC         string `json:"gray_custom_icc,omitempty"`
	ICCSHA256   string `json:"icc_sha256,omitempty"`
	KProfile    string `json:"k_profile,omitempty"`
	ProofDPI    int    `json:"proof_dpi,omitempty"`
	AllowRaster bool   `json:"allow_raster"`
	RepairDPI   int    `json:"repair_dpi,omitempty"`
}

// Ordered occupied cells only. Clip in sheet points before applying Matrix
// to raw source coordinates. Rotation and scale are already in Matrix.
type printPDFSlot struct {
	Page        int        `json:"page"`
	Rotation    int        `json:"rotation"`
	Crop        [4]float64 `json:"crop"`
	Bounds      [4]float64 `json:"bounds_pt"`
	Destination [4]float64 `json:"destination_pt"`
	Clip        [4]float64 `json:"clip_pt"`
	Scale       float64    `json:"scale"`
	Matrix      [6]float64 `json:"matrix"`
}

var errPrintPDFVersion = errors.New("missing or changed print PDF input")
var errPrintPDFConversion = errors.New("invalid print PDF conversion")

// Hide File.WriteTo so io.Copy checks cancellation between bounded reads.
type printPDFBlockReader struct {
	ctx context.Context
	src io.Reader
}

func (r printPDFBlockReader) Read(buf []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := r.src.Read(buf)
	if stopped := r.ctx.Err(); stopped != nil {
		return 0, stopped
	}
	return n, err
}

func printPDFDigest(ctx context.Context, path string, original os.FileInfo) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if original == nil || !original.Mode().IsRegular() || original.Size() <= 0 {
		return "", errPrintPDFVersion
	}
	same := func(info os.FileInfo, err error) bool {
		return err == nil && os.SameFile(info, original) && info.Size() == original.Size() &&
			info.ModTime().Equal(original.ModTime())
	}
	if !same(os.Stat(path)) {
		return "", errPrintPDFVersion
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if !same(f.Stat()) {
		return "", errPrintPDFVersion
	}
	h := sha256.New()
	n, err := io.Copy(h, printPDFBlockReader{ctx, f})
	if err != nil {
		return "", err
	}
	if n != original.Size() || !same(f.Stat()) || !same(os.Stat(path)) {
		return "", errPrintPDFVersion
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func printPDFColors(in pdfConversion) (printPDFConversion, error) {
	return printPDFColorsContext(context.Background(), in)
}

func printPDFColorsContext(ctx context.Context, in pdfConversion) (printPDFConversion, error) {
	c, ok := resolvePDFConversion("", false, in)
	if !ok || c != in {
		return printPDFConversion{}, errPrintPDFConversion
	}
	out := printPDFConversion{Mode: c.mode, GrayProfile: c.grayProfile, ICC: c.grayCustomICC,
		KProfile: c.kProfile, ProofDPI: c.proofDPI, AllowRaster: c.allowRaster, RepairDPI: c.repairDPI}
	if c.mode == "" {
		out.Mode = "unchanged"
	}
	if out.ICC != "" {
		info, err := os.Stat(out.ICC)
		if err != nil {
			return printPDFConversion{}, err
		}
		out.ICCSHA256, err = printPDFDigest(ctx, out.ICC, info)
		if err != nil {
			return printPDFConversion{}, err
		}
	}
	return out, nil
}

type printPDFSnapshot struct {
	path         string
	original     os.FileInfo
	layout       printPDFLayout
	pages        []printPage
	positions    []int
	geometry     []readerPageGeometry
	scale        printScaleSettings
	gaps         printNUpGaps
	forms, notes bool
	colors       pdfConversion
}

// Run file IO away from the UI thread after capturing the modal state.
func (s printPDFSnapshot) encode(shown printPDFPreview) ([]byte, error) {
	return s.encodeContext(context.Background(), shown)
}

func (s printPDFSnapshot) encodeContext(ctx context.Context, shown printPDFPreview) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	fresh, ok := s.layout.preview(s.pages, s.positions, s.geometry, s.scale, s.gaps)
	if !ok || len(fresh.plan.sides) == 0 || !reflect.DeepEqual(fresh, shown) {
		return nil, errPrintPDFGeometry
	}
	colors, err := printPDFColorsContext(ctx, s.colors)
	if err != nil {
		return nil, err
	}
	digest, err := printPDFDigest(ctx, s.path, s.original)
	if err != nil {
		return nil, err
	}
	p := fresh.plan
	req := printPDFRequestV1{Version: 1, SourceSHA256: digest, Forms: s.forms, Notes: s.notes,
		Paper: [2]float64{p.paper.size.width, p.paper.size.height}, Grid: [2]int{p.columns, p.rows},
		Conversion: colors}
	rect := func(r printPDFRect) [4]float64 { return [4]float64{r.left, r.bottom, r.right, r.top} }
	for _, side := range p.sides {
		sheet := make([]printPDFSlot, len(side.cells))
		for i, c := range side.cells {
			sheet[i] = printPDFSlot{c.source, c.rotation, c.crop, rect(c.bounds),
				rect(c.destination), rect(c.clip), c.scale, c.matrix}
		}
		req.Sheets = append(req.Sheets, sheet)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	data, err := json.Marshal(req)
	if stopped := ctx.Err(); stopped != nil {
		return nil, stopped
	}
	return data, err
}
