package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// The modal dialog owns one save from the picker through publication. A
// nested message loop (picker, overwrite prompt) must not advance it twice.
type printPDFSave struct {
	modal bool
	probe *printPDFProbe
	write *printPDFWrite
}

// The worker has no handles or app pointers. The timer displays the latest
// complete event, even when the engine reports faster than Win32 repaints.
type printPDFWrite struct {
	mu       sync.Mutex
	progress exportProgressEvent
	marker   string
	stopping bool
	done     chan response
	path     string
}

type printPDFRunner func(context.Context, request, func(exportProgressEvent)) response

func startPrintPDFWrite(verified printPDFVerified, run printPDFRunner) (*printPDFWrite, error) {
	dir, err := os.MkdirTemp("", "blacksmith-print-")
	if err != nil {
		return nil, err
	}
	w := &printPDFWrite{marker: filepath.Join(dir, "cancel"), path: verified.path,
		progress: exportProgressEvent{Stage: "prepare"}, done: make(chan response, 1)}
	req := verified.prepared
	req.CancelFile = w.marker
	if run == nil {
		run = runOperationWithProgress
	}
	go func() {
		// Killing the process can interrupt replacement and strand temporary
		// PDFs. C5 checks the marker at each stage and before publication.
		reply := run(context.Background(), req, func(e exportProgressEvent) {
			w.mu.Lock()
			w.progress = e
			w.mu.Unlock()
		})
		if reply.Status == "ok" {
			if info, err := os.Lstat(req.Output); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
				reply = response{Status: "missing"}
			}
		}
		w.mu.Lock()
		os.Remove(w.marker)
		os.Remove(dir)
		w.marker = ""
		w.mu.Unlock()
		w.done <- reply
	}()
	return w, nil
}

func (w *printPDFWrite) cancel() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.marker == "" || w.stopping {
		return nil
	}
	file, err := os.OpenFile(w.marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	w.stopping = true
	return file.Close()
}

func (a *app) printPDFProgress(d *printPreviewDialog, w *printPDFWrite) {
	w.mu.Lock()
	e, stopping := w.progress, w.stopping
	w.mu.Unlock()
	label := a.uiText(exportProgressLabels[e.Stage])
	if e.Total > 0 {
		label = fmt.Sprintf(a.uiText(exportPageProgress), label, e.Done, e.Total)
	}
	if stopping {
		label = a.uiText("win32.PrintPDF.Stopping")
	}
	if getText(d.details) != label {
		setText(d.details, label)
	}
}

func (a *app) printPDFCanSave(d *printPreviewDialog) bool {
	return d.printPDFPlanReady() && d.pdf.saving == nil && d.pdfProbe == nil &&
		!a.busy && d.pdf.host != nil && !d.pdf.host.fileDialogActive &&
		printPreviewRenderable(d.previewMetrics(), d.previewCanvasRect(), float64(a.scale(12)))
}

func (a *app) beginPrintPDFSave(d *printPreviewDialog, pick func(uintptr, string) (string, error),
	probe func(context.Context, request) response) error {
	if !a.printPDFCanSave(d) {
		return errPrintPDFVersion
	}
	p := &d.pdf
	state := p.colors.state(p.host)
	if state.context.gray && p.colors.gray.key() == "custom" {
		choice, ok := p.colors.selection(p.host, state)
		if !ok || !validExportICCFile(choice.grayCustomICC) {
			return errPrintPDFProfile
		}
	}
	save := &printPDFSave{modal: true}
	p.saving = save
	a.stopPrintPreviewDrag(d)
	setFocus.Call(d.cancel)
	for _, h := range []uintptr{d.settingsViewport, d.prev, d.next, d.print, d.retry,
		d.zoomControls.minus, d.zoomControls.plus, d.zoomControls.fit} {
		setEnabled(h, false)
	}
	s, err := a.startPrintPDFProbe(d, "", pick, probe)
	save.modal = false
	if err != nil {
		a.resetPrintPDFSave(d)
		return err
	}
	save.probe = s
	setText(d.details, a.uiText(exportCheckingTarget))
	return nil
}

func (a *app) resetPrintPDFSave(d *printPreviewDialog) {
	d.cancelPrintPDFProbe()
	d.pdf.saving = nil
	setEnabled(d.settingsViewport, true)
	// Consent is for one attempt, including a dismissed file dialog.
	d.pdf.colors.clearConsent(d.pdf.host)
	a.layoutPrintSettings(d)
	a.refreshPrintPreview(d)
}

func (a *app) stopPrintPDFSave(d *printPreviewDialog) {
	save := d.pdf.saving
	if save == nil || save.modal {
		return
	}
	if save.write == nil {
		a.resetPrintPDFSave(d)
		return
	}
	if err := save.write.cancel(); err != nil {
		save.modal = true
		notice(d.hwnd, a.uiText("win32.PrintPDF.CancelFailed"), 0x30)
		save.modal = false
		return
	}
	a.printPDFProgress(d, save.write)
}

var errPrintPDFProfile = errors.New("invalid print ICC profile")
var errPrintPDFMissing = errors.New("missing print output")

type printPDFEngineError struct{ detail string }

func (e printPDFEngineError) Error() string { return e.detail }

// Nonblocking, UI thread only. Only a verified target can reach the writer.
// A late Cancel cannot turn a successfully published file into a failure.
func (a *app) advancePrintPDFSave(d *printPreviewDialog, confirm func(string) bool, run printPDFRunner) (string, error) {
	save := d.pdf.saving
	if save == nil || save.modal {
		return "", errPrintPDFPending
	}
	if save.write == nil {
		save.modal = true
		verified, err := a.finishPrintPDFProbe(d, save.probe, confirm)
		save.modal = false
		if err != nil {
			if !errors.Is(err, errPrintPDFPending) {
				a.resetPrintPDFSave(d)
			}
			return "", err
		}
		save.probe = nil
		save.write, err = startPrintPDFWrite(verified, run)
		if err != nil {
			a.resetPrintPDFSave(d)
			return "", err
		}
	}
	w := save.write
	a.printPDFProgress(d, w)
	select {
	case reply := <-w.done:
		if reply.Status == "ok" {
			return w.path, nil
		}
		a.resetPrintPDFSave(d)
		if reply.Status == "missing" {
			return "", errPrintPDFMissing
		}
		if w.stopping && reply.Message == "Tisk do PDF byl zrušen." {
			return "", context.Canceled
		}
		return "", printPDFEngineError{strings.TrimSpace(reply.Message)}
	default:
		return "", errPrintPDFPending
	}
}

func (a *app) printPDFSaveError(d *printPreviewDialog, err error) {
	var key uiMessage
	var engineErr printPDFEngineError
	switch {
	case err == nil, errors.Is(err, context.Canceled), errors.Is(err, errPrintPDFPending):
		return
	case errors.As(err, &engineErr):
		notice(d.hwnd, strings.TrimSpace(a.uiText(exportFailed)+"\n\n"+engineErr.detail), 0x30)
		return
	case errors.Is(err, errPrintPDFMissing):
		key = exportOutputMissing
	case errors.Is(err, errPrintOutputConflict), errors.Is(err, errPrintOutputInvalid):
		key = "win32.PrintDialog.ChooseAnotherOutputPDFInputOrOpenDocumentsCannotBe"
	case errors.Is(err, errPrintOutputChanged), errors.Is(err, errPrintPDFVersion):
		key = exportTargetStale
	case errors.Is(err, errPrintPDFProfile):
		key = "win32.ExportUI.SelectGrayFile"
	case errors.Is(err, errPrintPDFConversion):
		key = "win32.ExportUI.InvalidSelection"
	case errors.Is(err, errPrintPDFGeometry):
		key = "win32.PrintPDF.Geometry"
	default:
		key = exportTargetUnavailable
	}
	notice(d.hwnd, a.uiText(key), 0x30)
}

func (a *app) pollPrintPDFSave(d *printPreviewDialog) {
	path, err := a.advancePrintPDFSave(d, func(path string) bool {
		return notice(d.hwnd, a.uiText("win32.PrintDialog.OverwriteThisOutputFile")+"\n\n"+path, 0x134) == 6
	}, nil)
	if err != nil {
		a.printPDFSaveError(d, err)
		return
	}
	a.reportStatus(fmt.Sprintf(a.uiText("win32.PrintPDF.Saved"), path))
	// The driver path takes ownership of a session only on previewPrintOK.
	user32.NewProc("EndDialog").Call(d.hwnd, previewPDFSaved)
}
