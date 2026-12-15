package main

import (
	"context"
	"io"
	"time"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestPrintNUpPDFRequest(t *testing.T) {
	source := []byte("working revision")
	s := printPDFSnapshot{path: filepath.Join(t.TempDir(), "source.pdf"),
		layout: printPDFLayout{perSide: 2}, positions: []int{0, 2, 3}, notes: true}
	if err := os.WriteFile(s.path, source, 0600); err != nil {
		t.Fatal(err)
	}
	s.original, _ = os.Stat(s.path)
	for i := range 4 {
		page, geo := printPDFSample(i+1, 90, 90, 1.25, [4]float64{-11, 12, 300, 450})
		s.pages = append(s.pages, page)
		s.geometry = append(s.geometry, geo)
	}
	preview := func() printPDFPreview {
		p, ok := s.layout.preview(s.pages, s.positions, s.geometry, s.scale, s.gaps)
		if !ok {
			t.Fatal("fixture")
		}
		return p
	}
	p := preview()
	data, err := s.encode(p)
	var r printPDFRequestV1
	if err != nil || json.Unmarshal(data, &r) != nil || r.Version != 1 || r.Forms || !r.Notes ||
		r.SourceSHA256 != fmt.Sprintf("%x", sha256.Sum256(source)) || bytes.Contains(data, []byte("source.pdf")) ||
		r.Conversion.Mode != "unchanged" || len(r.Sheets) != 2 || len(r.Sheets[0]) != 2 ||
		len(r.Sheets[1]) != 1 || r.Sheets[0][1].Page != 3 || r.Sheets[1][0].Page != 4 ||
		r.Sheets[0][0].Matrix != p.plan.sides[0].cells[0].matrix {
		t.Fatalf("request %s: %v", data, err)
	}
	reject := func(label string, shown printPDFPreview) {
		t.Helper()
		if b, err := s.encode(shown); err == nil || b != nil {
			t.Error(label)
		}
	}
	reject("empty", printPDFPreview{})
	bad := preview()
	bad.plan.sides = bad.plan.sides[:1]
	reject("missing sheet", bad)
	bad = preview()
	bad.plan.sides[0].cells[1].matrix[4]++
	reject("altered placement", bad)
	s.positions[1] = 1
	reject("changed selection", p)
	s.positions[1] = 2
	s.layout.landscape = true
	reject("stale orientation", p)
	s.layout.landscape = false
	s.colors = pdfConversion{mode: "gray", grayProfile: "custom", proofDPI: 150,
		grayCustomICC: filepath.Join(t.TempDir(), "missing.icc")}
	reject("missing ICC", p)
	s.colors = pdfConversion{}
	if err := os.WriteFile(s.path, []byte("different"), 0600); err != nil {
		t.Fatal(err)
	}
	reject("replaced working version", p)
}

func TestPrintNUpPDFRequestColors(t *testing.T) {
	for _, c := range []pdfConversion{
		{mode: "rich_black"},
		{mode: "gray", grayProfile: "automatic", proofDPI: 150, allowRaster: true, repairDPI: 600},
		{mode: "k_cmyk", grayProfile: "gamma22", proofDPI: 300, kProfile: "fogra39"},
	} {
		if got, err := printPDFColors(c); err != nil || got.Mode != c.mode ||
			got.AllowRaster != c.allowRaster || got.KProfile != c.kProfile || got.RepairDPI != c.repairDPI {
			t.Error(c, got, err)
		}
	}
	for _, c := range []pdfConversion{
		{mode: "unknown"}, {kProfile: "fogra39"}, {mode: "rich_black", allowRaster: true},
		{mode: "gray", grayProfile: "automatic", proofDPI: 42},
		{mode: "gray", grayProfile: "automatic", proofDPI: 150, repairDPI: 600},
		{mode: "k_cmyk", grayProfile: "automatic", proofDPI: 150},
		{mode: "k_cmyk", grayProfile: "automatic", proofDPI: 150, kProfile: "fogra39", allowRaster: true, repairDPI: 300},
	} {
		if _, err := printPDFColors(c); err == nil {
			t.Error("accepted", c)
		}
	}
	path := filepath.Join(t.TempDir(), "profile.icm")
	payload := []byte("digest fixture only, C5 validates ICC data")
	if err := os.WriteFile(path, payload, 0600); err != nil {
		t.Fatal(err)
	}
	got, err := printPDFColors(pdfConversion{mode: "gray", grayProfile: "custom", grayCustomICC: path, proofDPI: 75})
	if err != nil || got.ICC != path || got.ICCSHA256 != fmt.Sprintf("%x", sha256.Sum256(payload)) {
		t.Fatal(got, err)
	}
}

type printPDFPausedReader struct {
	started chan struct{}
	resume  chan struct{}
	reads   int
}

func (r *printPDFPausedReader) Read(p []byte) (int, error) {
	r.reads++
	if r.reads > 1 {
		return 0, io.EOF
	}
	close(r.started)
	<-r.resume
	return copy(p, "first block"), nil
}

func TestPrintNUpPDFCancelDigest(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	src := &printPDFPausedReader{started: make(chan struct{}), resume: make(chan struct{})}
	done := make(chan error, 1)
	h := sha256.New()
	go func() {
		_, err := io.Copy(h, printPDFBlockReader{ctx, src})
		done <- err
	}()
	select {
	case <-src.started:
	case <-time.After(5 * time.Second):
		close(src.resume)
		t.Fatal("read never started")
	}
	cancel()
	close(src.resume)
	select {
	case err := <-done:
		if err != context.Canceled || src.reads != 1 || !bytes.Equal(h.Sum(nil), sha256.New().Sum(nil)) {
			t.Fatal("processed canceled block", err, src.reads)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("reader did not stop")
	}
}
