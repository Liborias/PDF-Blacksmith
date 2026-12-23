package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
)

// Only the UI owns the active probe. Worker fields are read after delivery.
type printPDFProbe struct {
	key exportProbeKey
	content exportContentSnapshot[int, pdfBookmark]
	dest printPDFDestination
	input printPDFSnapshot
	shown printPDFPreview
	cancel context.CancelFunc
	result <-chan exportProbeResult
	sources, plan json.RawMessage
	password string
}

type printPDFVerified struct {
	path string
	prepared request
	approval exportTargetApproval
	sources, plan json.RawMessage
}

func (d *printPreviewDialog) cancelPrintPDFProbe() {
	if p := d.pdfProbe; p != nil {
		d.pdfProbe = nil
		p.cancel()
	}
}

// Keep Python-owned file identities opaque. Check the envelope, paths
// and working digest before displaying any overwrite question.
func printPDFProbeSnapshot(raw json.RawMessage, path string, exists bool) (string, bool) {
	approval, err := newExportTargetApproval(raw)
	var v struct {
		Path string
		Parent, State []string
		SHA256 string
	}
	if err != nil || approval.Overwrite != exists || json.Unmarshal(raw, &v) != nil ||
		len(v.Parent) != 2 || !filepath.IsAbs(v.Path) || !strings.EqualFold(filepath.Clean(v.Path), filepath.Clean(path)) {
		return "", false
	}
	if !exists {
		return "", true
	}
	_, err = hex.DecodeString(v.SHA256)
	return v.SHA256, len(v.State) == 6 && len(v.SHA256) == 64 && err == nil
}

// The save picker runs a nested message loop. A path chosen for one
// document or conversion must never authorize a probe for another.
func (a *app) selectPrintPDFDestination(d *printPreviewDialog, input printPDFSnapshot, shown printPDFPreview,
	initialDir string, pick func(uintptr, string) (string, error)) (printPDFDestination, error) {
	var empty printPDFDestination
	suggestion, err := a.suggestPrintPDF(input.colors.mode, initialDir)
	if err != nil {
		return empty, err
	}
	view, tab := a.view, a.activeTab
	original, draft, content := view.path, view.draft, view.exportContentSnapshot()
	owner, generation, serial := d.hwnd, d.generation, a.exportProbeSerial
	password := d.req.PDFPassword
	if pick == nil {
		pick = choosePrintPDFPath
	}
	path, err := pick(owner, suggestion)
	if err != nil {
		return empty, err
	}
	if path == "" {
		return empty, context.Canceled
	}
	if !d.printPDFPlanReady() || d.hwnd != owner || d.generation != generation ||
		a.exportProbeSerial != serial || d.pdfProbe != nil || d.req.PDFPassword != password ||
		a.view != view || a.activeTab != tab || view.path != original || view.draft != draft ||
		!content.equal(view.exportContentSnapshot()) {
		return empty, errPrintPDFVersion
	}
	current, preview, err := a.capturePrintPDF(d)
	if err != nil || !reflect.DeepEqual(current, input) || !reflect.DeepEqual(preview, shown) {
		return empty, errPrintPDFVersion
	}
	return a.inspectPrintPDFDestination(path)
}

func (a *app) startPrintPDFProbe(d *printPreviewDialog, initialDir string,
	pick func(uintptr, string) (string, error), run func(context.Context, request) response) (*printPDFProbe, error) {
	if d == nil || d != activePrintPreview {
		return nil, errPrintPDFVersion
	}
	d.cancelPrintPDFProbe()
	if !d.printPDFPlanReady() || d.hwnd == 0 {
		return nil, errPrintPDFVersion
	}
	input, shown, err := a.capturePrintPDF(d)
	if err != nil {
		return nil, err
	}
	dest, err := a.selectPrintPDFDestination(d, input, shown, initialDir, pick)
	if err != nil {
		return nil, err
	}
	original := dest.original
	if original == "" {
		original = input.path
	}
	if run == nil {
		run = runOperationContext
	}
	a.exportProbeSerial++
	key := exportProbeKey{Generation: a.exportProbeSerial, Revision: d.generation,
		Document: dest.original, Source: input.path, Original: original, Destination: dest.target.path}
	ctx, cancel := context.WithCancel(context.Background())
	p := &printPDFProbe{key: key, content: a.view.exportContentSnapshot(), password: d.req.PDFPassword, dest: dest, input: input, shown: shown, cancel: cancel}
	d.pdfProbe = p
	p.result = startExportTargetProbe(ctx, key, func(ctx context.Context, k exportProbeKey) (json.RawMessage, error) {
		plan, err := input.encodeContext(ctx, shown)
		if err != nil {
			return nil, err
		}
		reply := run(ctx, request{Action: "export_target_probe", Input: k.Source,
			ReplaceDocument: k.Original, Output: k.Destination})
		if reply.Status != "ok" || reply.View == nil {
			return nil, errors.New("print PDF target probe failed")
		}
		v := reply.View
		if _, ok := printPDFProbeSnapshot(v.ExportTarget, k.Destination, dest.target.existing != nil); !ok {
			return nil, errPrintOutputChanged
		}
		paths := []string{k.Source}
		if k.Source != k.Original {
			paths = append(paths, k.Original)
		}
		var sources []json.RawMessage
		var header struct { Digest string `json:"source_sha256"` }
		if json.Unmarshal(v.ExportSources, &sources) != nil || len(sources) != len(paths) ||
			json.Unmarshal(plan, &header) != nil {
			return nil, errPrintPDFVersion
		}
		for i, path := range paths {
			digest, ok := printPDFProbeSnapshot(sources[i], path, true)
			if !ok || i == 0 && digest != header.Digest {
				return nil, errPrintPDFVersion
			}
		}
		p.sources, p.plan = append(json.RawMessage(nil), v.ExportSources...), plan
		return v.ExportTarget, nil
	})
	return p, nil
}

var errPrintPDFPending = errors.New("print PDF probe pending")

// Consume the matching worker response once, including across modal reentry.
// The returned data still requires C5 transaction checks before publication.
func (a *app) finishPrintPDFProbe(d *printPreviewDialog, p *printPDFProbe, confirm func(string) bool) (printPDFVerified, error) {
	var empty printPDFVerified
	if d == nil || p == nil || d.pdfProbe != p || p.result == nil {
		return empty, errPrintPDFVersion
	}
	var result exportProbeResult
	select {
	case result = <-p.result:
	default:
		return empty, errPrintPDFPending
	}
	p.result = nil
	defer func() {
		if d.pdfProbe == p {
			d.cancelPrintPDFProbe()
		}
	}()
	current := func() bool {
		if d.pdfProbe != p || d.req.PDFPassword != p.password || !d.printPDFPlanReady() || d.generation != p.key.Revision ||
			a.exportProbeSerial != p.key.Generation {
			return false
		}
		input, shown, err := a.capturePrintPDF(d)
		return err == nil && p.content.equal(a.view.exportContentSnapshot()) && reflect.DeepEqual(input, p.input) && reflect.DeepEqual(shown, p.shown)
	}
	approval, err := result.approvalFor(p.key)
	if err != nil {
		return empty, err
	}
	if !current() || len(p.plan) == 0 || len(p.sources) == 0 {
		return empty, errPrintPDFVersion
	}
	path, err := a.confirmPrintPDFDestination(p.dest, approval.Overwrite, confirm)
	if err != nil {
		return empty, err
	}
	if !current() {
		return empty, errPrintPDFVersion
	}
	if path != p.key.Destination || len(approval.Snapshot) == 0 {
		return empty, errPrintOutputChanged
	}
	// Start clean: preview and ordinary export options do not belong to C5.
	prepared := request{
		Action: "print_pdf", Input: p.key.Source, ReplaceDocument: p.key.Original,
		Output: path, PDFPassword: p.password, Overwrite: approval.Overwrite,
		ExportTarget: append(json.RawMessage(nil), approval.Snapshot...),
		ExportSources: append(json.RawMessage(nil), p.sources...),
		PrintPlan: append(json.RawMessage(nil), p.plan...),
	}
	return printPDFVerified{path: path, prepared: prepared, approval: approval, sources: p.sources, plan: p.plan}, nil
}
