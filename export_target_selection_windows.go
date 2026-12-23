package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type pendingExportProbe struct {
	request request
	key     exportProbeKey
	tab     *documentTab
	view    *documentView
	cancel  context.CancelFunc
	ctx     context.Context
	content exportContentSnapshot[int, pdfBookmark]
}

func (a *app) validNoteExportRequest(req request) bool {
	if req.View == nil || req.IncludeNotes == nil {
		return false
	}
	if req.Preset == "print" {
		return !*req.IncludeNotes && a.exportPrintNoteOptionAvailable(req.Preset, len(req.View.Pages) == 0) && len(req.View.Order) == 0 && len(req.View.Rotations) == 0 && len(req.View.Bookmarks) == 0
	}
	if !a.exportNoteOptionAvailable(req.Preset, len(req.View.Pages) == 0) {
		return false
	}
	if a.view.exportRotationOnly() {
		return slices.Equal(req.View.Order, a.view.order) && slices.Equal(req.View.Rotations, a.view.rotations) && len(req.View.Bookmarks) == 0
	}
	return len(req.View.Order) == 0 && len(req.View.Rotations) == 0 && len(req.View.Bookmarks) == 0
}

func (v *documentView) exportContentSnapshot() exportContentSnapshot[int, pdfBookmark] {
	return exportContentSnapshot[int, pdfBookmark]{order: slices.Clone(v.order), rotations: slices.Clone(v.rotations), bookmarks: slices.Clone(v.bookmarks)}
}

func (a *app) startExportSelection(req request, suffix string) {
	if a.busy || a.activeTab == nil || !a.view.ready() {
		return
	}
	base := a.view.path
	selection := &pendingExportProbe{tab: a.activeTab, view: a.view, content: a.view.exportContentSnapshot()}
	// Freeze the explicit rotation plan before the modal target selector.
	if req.IncludeNotes != nil {
		if req.View == nil {
			return
		}
		if req.Preset == "print" {
			if !a.validNoteExportRequest(req) {
				a.reportUI(uiMessage("win32.ExportUI.PrintNotesUnavailable"))
				return
			}
		} else if !a.exportNoteOptionAvailable(req.Preset, len(req.View.Pages) == 0) {
			a.reportUI(uiMessage("win32.ExportUI.NoteCopyUnavailable"))
			return
		}
		if req.Preset == "export" && a.view.exportRotationOnly() {
			req.View.Order = slices.Clone(a.view.order)
			req.View.Rotations = slices.Clone(a.view.rotations)
		}
	}
	req.Output = a.fileDialog(pdfFilter, strings.TrimSuffix(base, filepath.Ext(base))+suffix+".pdf", "pdf", true)
	if req.Output == "" {
		return
	}
	if req.SaveAsCopy && (!selection.matchesSaveAs(a, base, req.Input) || !a.safeSaveAsTarget(req.Output)) {
		a.reportExportFailure(req.Output, a.uiText("win32.SaveAs.Target"))
		return
	}
	info, _ := os.Stat(req.Output)
	if a.openedFile(req.Output, info) != nil {
		notice(a.window, "Cílové PDF je otevřené. Vyberte jiné umístění.", 0x30)
		return
	}
	if req.IncludeNotes != nil && !a.validNoteExportRequest(req) {
		if req.Preset == "print" {
			a.reportUI(uiMessage("win32.ExportUI.PrintNotesUnavailable"))
		} else {
			a.reportUI(uiMessage("win32.ExportUI.NoteCopyUnavailable"))
		}
		return
	}
	if req.IncludeNotes == nil && a.view.changed() {
		a.view.includeEdits(&req)
	}
	a.exportProbeSerial++
	key := exportProbeKey{Generation: a.exportProbeSerial, Document: base, Source: req.Input, Original: base, Destination: req.Output}
	ctx, cancel := context.WithCancel(context.Background())
	probe := request{Action: "export_target_probe", Input: key.Source, Output: key.Destination, ReplaceDocument: key.Original, SaveAsCopy: req.SaveAsCopy}
	locale := a.uiLocale
	if !a.beginJob(probe, a.uiText(exportCheckingTarget)) {
		cancel()
		return
	}
	a.startExportProgress("target")
	selection.request, selection.key, selection.cancel, selection.ctx = req, key, cancel, ctx
	a.exportProbe = selection
	targetUnavailable := a.uiText(exportTargetUnavailable)
	a.launchJob(func() response {
		var sources json.RawMessage
		result := <-startExportTargetProbe(ctx, key, func(ctx context.Context, k exportProbeKey) (json.RawMessage, error) {
			reply := runOperationContext(ctx, probe)
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if reply.Status != "ok" || reply.View == nil {
				if strings.TrimSpace(reply.Message) == "" {
					return nil, errors.New(targetUnavailable)
				}
				return nil, errors.New(reply.Message)
			}
			if probe.SaveAsCopy {
				if msg := saveAsCheckError(reply.View.SaveAsCheck); msg != "" {
					return nil, errors.New(locale.text(msg))
				}
			}
			if len(reply.View.ExportSources) == 0 {
				return nil, errors.New("Chybí identita zdrojového PDF.")
			}
			sources = append(json.RawMessage(nil), reply.View.ExportSources...)
			return reply.View.ExportTarget, nil
		})
		approval, err := result.approvalFor(key)
		if errors.Is(err, context.DeadlineExceeded) {
			return operationError(targetUnavailable)
		}
		if err != nil {
			return operationError(err.Error())
		}
		return response{Status: "ok", View: &viewResponse{ExportTarget: approval.Snapshot, ExportSources: sources}}
	})
}

func (a *app) finishExportSelection(reply response) {
	p := a.exportProbe
	a.exportProbe = nil
	a.stopExportProgress()
	defer p.cancel()
	defer func() { a.updateActions(); a.view.schedule() }()
	a.busy = false
	a.pending = request{}
	valid := func() bool {
		if a.busy || p.ctx.Err() != nil || a.exportProbeSerial != p.key.Generation {
			return false
		}
		if p.request.SaveAsCopy {
			return p.matchesSaveAs(a, p.key.Original, p.key.Source) && a.safeSaveAsTarget(p.key.Destination)
		}
		if a.activeTab != p.tab || a.view != p.view ||
			!p.content.equal(a.view.exportContentSnapshot()) || a.view.path != p.key.Original || !a.view.sourceUnchanged() {
			return false
		}
		if p.request.IncludeNotes != nil && !a.validNoteExportRequest(p.request) {
			return false
		}
		source, _ := a.view.readSource()
		info, _ := os.Stat(p.key.Destination)
		return source == p.key.Source && a.openedFile(p.key.Destination, info) == nil
	}
	if p.ctx.Err() != nil {
		a.reportStatus(a.uiText(exportTargetCanceled))
		return
	}
	if !valid() {
		a.reportExportFailure(p.request.Output, a.uiText(exportTargetStale))
		return
	}
	if reply.Status != "ok" || reply.View == nil {
		detail := reply.Message
		if strings.TrimSpace(detail) == "" {
			detail = a.uiText(exportTargetUnavailable)
		}
		a.reportExportFailure(p.request.Output, detail)
		return
	}
	approval, err := newExportTargetApproval(reply.View.ExportTarget)
	if err != nil {
		a.reportExportFailure(p.request.Output, a.uiText(exportTargetUnavailable))
		return
	}
	if approval.Overwrite && notice(a.window, "Chcete přepsat tento výstupní soubor?\n\n"+p.request.Output, 0x134) != 6 {
		a.reportStatus("Export zrušen.")
		return
	}
	if !valid() {
		a.reportExportFailure(p.request.Output, a.uiText(exportTargetStale))
		return
	}
	// Preserve the approved public target and original document across retries.
	p.request.ReplaceDocument = p.key.Original
	p.request.ExportTarget = approval.Snapshot
	p.request.ExportSources = reply.View.ExportSources
	p.request.Overwrite = approval.Overwrite
	a.run(p.request)
}
