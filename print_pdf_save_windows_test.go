package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

func printPDFEnabled(hwnd uintptr) bool {
	value, _, _ := user32.NewProc("IsWindowEnabled").Call(hwnd)
	return value != 0
}

func TestPrintNUpPDFRuntime(t *testing.T) {
	dir := t.TempDir()
	for _, name := range printPDFModules {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, nil, 0600); err != nil || printPDFModulesReady(dir) {
			t.Fatal("missing or empty module accepted", err)
		}
		if err := os.WriteFile(path, []byte("# module\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if !printPDFModulesReady(dir) {
		t.Fatal("incomplete runtime")
	}
}

// Called inside the real Win32 window test for each DPI and language.
func testPrintPDFSave(t *testing.T, a *app, d *printPreviewDialog) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "listy.pdf")
	if err := os.WriteFile(path, []byte("prior"), 0600); err != nil {
		t.Fatal(err)
	}
	pick := func(owner uintptr, _ string) (string, error) {
		if owner != d.hwnd || a.printPDFCanSave(d) {
			t.Fatal("picker reentry")
		}
		printPreviewProc(d.hwnd, 0x0113, 1, 0)
		return path, nil
	}
	// Cancel in the picker consumes one-shot raster consent.
	p, h := &d.pdf.colors, d.pdf.host
	p.mode.selectKey("k")
	h.setChecked(p.raster, true)
	if err := a.beginPrintPDFSave(d, func(uintptr, string) (string, error) { return "", nil }, nil); err != context.Canceled ||
		h.checked(p.raster) || !printPDFEnabled(d.print) || d.pdf.saving != nil {
		t.Fatal("picker cancel", err)
	}
	p.mode.selectKey("k_cmyk")
	started := make(chan struct{})
	canceled := make(chan struct{})
	if err := a.beginPrintPDFSave(d, pick, func(ctx context.Context, _ request) response {
		close(started)
		<-ctx.Done()
		close(canceled)
		return operationError("probe canceled")
	}); err != nil {
		t.Fatal(err)
	}
	if printPDFEnabled(d.settingsViewport) || printPDFEnabled(d.print) || printPDFEnabled(d.prev) ||
		!printPDFEnabled(d.cancel) || getText(d.details) != a.uiText(exportCheckingTarget) {
		t.Fatal("probe controls")
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("probe did not start")
	}
	printPreviewProc(d.hwnd, wmCommand, previewPrintOK, d.print)
	printPreviewProc(d.hwnd, wmCommand, previewPrintCancel, d.cancel)
	select {
	case <-canceled:
	case <-time.After(5 * time.Second):
		t.Fatal("probe not canceled")
	}
	if !a.printPDFCanSave(d) || d.pdfProbe != nil || !printPDFEnabled(d.settingsViewport) {
		t.Fatal("canceled probe still active")
	}

	// The probe runs without PDF packages, as in the main window suite.
	const script = "import json,sys; from export_target_probe import probe_export_transaction as probe; print(json.dumps(dict(status='ok',view=probe(json.load(sys.stdin.buffer)))))"
	probe := func(ctx context.Context, req request) response {
		return executeEngineOperation(ctx, exec.CommandContext(ctx, "python", "-B", "-c", script), req, nil)
	}
	if err := a.beginPrintPDFSave(d, pick, probe); err != nil {
		t.Fatal(err)
	}
	sent := make(chan request, 1)
	release := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()
	run := func(_ context.Context, req request, report func(exportProgressEvent)) response {
		report(exportProgressEvent{"verify", 1, 2})
		sent <- req
		<-release
		if _, err := os.Stat(req.CancelFile); err != nil {
			return operationError("cancel marker missing")
		}
		return operationError("Tisk do PDF byl zrušen.")
	}
	calls := 0
	confirm := func(target string) bool {
		calls++
		printPreviewProc(d.hwnd, 0x0113, 1, 0)
		return target == path
	}
	var req request
	until := time.Now().Add(20 * time.Second)
	for req.Action == "" && time.Now().Before(until) {
		if _, err := a.advancePrintPDFSave(d, confirm, run); err != errPrintPDFPending {
			t.Fatal("start writer", err)
		}
		select {
		case req = <-sent:
		default:
			time.Sleep(time.Millisecond)
		}
	}
	if calls != 1 || req.Action != "print_pdf" || !req.Overwrite || req.Output != path || req.CancelFile == "" ||
		len(req.PrintPlan) == 0 || len(req.ExportSources) == 0 || len(req.ExportTarget) == 0 || req.View != nil || req.Export != nil {
		t.Fatal("wrong write request", calls, req.Action)
	}
	if _, err := os.Stat(req.CancelFile); !os.IsNotExist(err) {
		t.Fatal("premature marker")
	}
	printPreviewProc(d.hwnd, 0x0113, 1, 0)
	if getText(d.details) != fmt.Sprintf(a.uiText(exportPageProgress), a.uiText(exportCheckingPlates), 1, 2) {
		t.Fatal("progress", getText(d.details))
	}
	printPreviewProc(d.hwnd, wmClose, 0, 0)
	printPreviewProc(d.hwnd, wmCommand, previewPrintCancel, d.cancel)
	if d.pdf.saving == nil || getText(d.details) != a.uiText("win32.PrintPDF.Stopping") {
		t.Fatal("unsafe early close")
	}
	unblock()
	for {
		_, err := a.advancePrintPDFSave(d, confirm, run)
		if err == context.Canceled {
			break
		}
		if err != errPrintPDFPending || time.Now().After(until) {
			t.Fatal("writer cancellation", err)
		}
		time.Sleep(time.Millisecond)
	}
	if _, err := os.Stat(filepath.Dir(req.CancelFile)); !os.IsNotExist(err) {
		t.Fatal("leaked marker")
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "prior" || !a.printPDFCanSave(d) || d.previewCanSubmit() {
		t.Fatal("damaged target or state", err)
	}
}

// Exercise the pinned C5 process with the Win32 panel, not a second JSON encoder.
// Only the native file chooser and the final dialog close are replaced.
func testPrintPDFEngine(t *testing.T, a *app, d *printPreviewDialog, engine string) {
	t.Helper()
	ref := printPDFReferenceSnapshot(t)
	data, err := os.ReadFile(ref.path)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "Tisková kopie.pdf")
	v := a.view
	v.path = filepath.Join(dir, "Zdroj.pdf")
	v.draft = filepath.Join(dir, "Pracovní.pdf")
	source := bytes.Replace(data, []byte("(5) Tj"), []byte("(9) Tj"), 1)
	if err := os.WriteFile(v.path, source, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(v.draft, data, 0600); err != nil {
		t.Fatal(err)
	}
	v.original, err = os.Stat(v.path)
	if err != nil {
		t.Fatal(err)
	}
	v.draftInfo, err = os.Stat(v.draft)
	if err != nil {
		t.Fatal(err)
	}
	v.order = []int{1, 2, 3, 4, 5}
	d.req.Input, d.original, d.pages = v.draft, v.draftInfo, ref.pages
	d.scope, d.rangeText, d.parity = printScopeAll, "", 0
	d.printContent = printContentOptions{Forms: true}
	*d.req.View.PrintContent = d.printContent
	d.pdf.layout, d.pdf.geometry, d.scaleSettings, d.nupControls.gaps = ref.layout, ref.geometry, ref.scale, ref.gaps
	p := &d.pdf.colors
	p.mode.selectKey("k")
	p.gray.selectKey("gamma22")
	d.pdf.host.choices[p.proof].selectIndex(slices.Index(proofDPIs, 150))
	d.running = true
	a.applyPrintRange(d)
	if d.rangeError != nil || d.previewSideCount() != 2 {
		t.Fatal("reference geometry", d.rangeError)
	}
	run := func(ctx context.Context, req request, report func(exportProgressEvent)) response {
		args := []string{"-B", "-X", "utf8", engine}
		if req.Action == "print_page" {
			args = append(args, "--reader-stream")
		}
		if report != nil {
			args = append(args, "--export-progress")
		}
		return executeEngineOperation(ctx, exec.CommandContext(ctx, "python", args...), req, report)
	}
	for i := 0; i < 2; i++ {
		d.index = i
		cells, reqs, ok := d.previewRequests()
		if !ok {
			t.Fatal("preview requests")
		}
		var support printPDFSupport
		var images []*printBitmap
		for _, req := range reqs {
			r := run(context.Background(), req, nil)
			if r.Status != "ok" || r.View == nil {
				t.Fatal("preview", r.Message)
			}
			support.observe(r.View)
			bitmap, err := decodePrintBitmap(r.View.Image)
			if err != nil {
				t.Fatal(err)
			}
			images = append(images, bitmap)
		}
		d.result <- printPreviewResult{generation: d.generation, planV1: support.confirmed(len(cells)), bitmaps: images}
		a.pollPrintPreview(d)
		if !a.printPDFCanSave(d) || !printPDFEnabled(d.print) || d.previewCanSubmit() {
			t.Fatal("reader capability")
		}
	}
	probe := func(ctx context.Context, req request) response { return run(ctx, req, nil) }
	pick := func(uintptr, string) (string, error) { return path, nil }
	want, err := os.ReadFile("testdata/print_pdf_v1/request.json")
	if err != nil {
		t.Fatal(err)
	}
	var compact bytes.Buffer
	if err := json.Compact(&compact, want); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"gray", "unchanged"} {
		if mode == "unchanged" {
			p.mode.selectKey("")
		}
		if err := a.beginPrintPDFSave(d, pick, probe); err != nil {
			t.Fatal(err)
		}
		var events []string
		write := func(ctx context.Context, req request, report func(exportProgressEvent)) response {
			if mode == "gray" && !bytes.Equal(req.PrintPlan, compact.Bytes()) {
				return operationError("layout differs from 4 + 1 reference")
			}
			return run(ctx, req, func(e exportProgressEvent) { events = append(events, e.Stage); report(e) })
		}
		prompts := 0
		until := time.Now().Add(90 * time.Second)
		for {
			got, err := a.advancePrintPDFSave(d, func(s string) bool { prompts++; return s == path }, write)
			if errors.Is(err, errPrintPDFPending) && time.Now().Before(until) {
				time.Sleep(10 * time.Millisecond)
				continue
			}
			if err != nil || got != path || len(events) < 2 || events[0] != "prepare" || events[len(events)-1] != "save" ||
				(mode == "gray" && (prompts != 0 || !slices.Contains(events, "verify"))) ||
				(mode == "unchanged" && (prompts != 1 || slices.Contains(events, "convert"))) {
				t.Fatal(mode, err, got, prompts, events)
			}
			break
		}
		check := `import pikepdf as p,sys
with p.open(sys.argv[1],attempt_recovery=False) as doc:
 assert len(doc.pages)==2 and not doc.check_pdf_syntax()
 assert all(abs(float(pg.mediabox[2])-1190.551)<.01 and abs(float(pg.mediabox[3])-841.890)<.01 for pg in doc.pages)
 assert ('/OutputIntents' in doc.Root)==(sys.argv[2]=='gray')
 assert all('/Annots' not in pg.obj for pg in doc.pages)`
		if out, err := exec.Command("python", "-c", check, path, mode).CombinedOutput(); err != nil {
			t.Fatal("output", err, string(out))
		}
		t.Log("C5", mode, "A3 4+1", events)
		a.resetPrintPDFSave(d)
	}
	for file, want := range map[string][]byte{v.path: source, v.draft: data} {
		if got, err := os.ReadFile(file); err != nil || !bytes.Equal(got, want) {
			t.Fatal("input modified")
		}
	}
}
