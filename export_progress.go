package main

import (
	"bytes"
	"encoding/json"
)

const exportProgressPrefix = "export-progress "

const (
	exportCheckingTarget    uiMessage = "win32.ExportProgress.CheckTarget"
	exportPreparing         uiMessage = "win32.ExportProgress.Prepare"
	exportConverting        uiMessage = "win32.ExportProgress.Convert"
	exportProcessingOutput  uiMessage = "win32.ExportProgress.Postprocess"
	exportCheckingPlates    uiMessage = "win32.ExportProgress.Verify"
	exportFixingBlending    uiMessage = "win32.ExportProgress.Blend"
	exportRecheckingPlates  uiMessage = "win32.ExportProgress.VerifyRetry"
	exportRepairingRaster   uiMessage = "win32.ExportProgress.Raster"
	exportSaving            uiMessage = "win32.ExportProgress.Save"
	exportPageProgress      uiMessage = "win32.ExportProgress.PageCount"
	exportFailed            uiMessage = "win32.ExportProgress.Failure"
	exportTargetUnavailable uiMessage = "win32.ExportProgress.TargetUnavailable"
	exportTargetCanceled    uiMessage = "win32.ExportProgress.TargetCanceled"
	exportTargetStale       uiMessage = "win32.ExportProgress.TargetStale"
	exportOutputMissing     uiMessage = "win32.ExportProgress.OutputMissing"
)

var exportProgressLabels = map[string]uiMessage{
	"target": exportCheckingTarget, "prepare": exportPreparing, "convert": exportConverting,
	"postprocess": exportProcessingOutput, "verify": exportCheckingPlates, "blend": exportFixingBlending,
	"verify_retry": exportRecheckingPlates, "raster": exportRepairingRaster, "save": exportSaving,
}

type exportProgressEvent struct {
	Stage string `json:"stage"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

// Read tagged events from the engine's stderr without disturbing the single
// result on stdout. A diagnostic line can be fragmented or arbitrarily long.
type exportProgressWriter struct {
	report      func(exportProgressEvent)
	line        []byte
	diagnostics []byte
	overflow    bool
}

func (w *exportProgressWriter) Write(data []byte) (int, error) {
	size := len(data)
	for len(data) > 0 {
		part, rest, complete := bytes.Cut(data, []byte{'\n'})
		data = rest
		if len(part) > 512-len(w.line) {
			w.overflow = true
		}
		if !w.overflow {
			w.line = append(w.line, part...)
		}
		if !complete {
			break
		}
		if !w.overflow {
			if bytes.HasPrefix(w.line, []byte(exportProgressPrefix)) {
				var event exportProgressEvent
				if json.Unmarshal(w.line[len(exportProgressPrefix):], &event) == nil &&
					exportProgressLabels[event.Stage] != "" && event.Done >= 0 && event.Total >= event.Done {
					w.report(event)
				}
			} else if len(w.line) > 0 {
				trim := max(0, len(w.diagnostics)+len(w.line)+1-2048)
				w.diagnostics = append(w.diagnostics[:0], w.diagnostics[trim:]...)
				w.diagnostics = append(append(w.diagnostics, w.line...), '\n')
			}
		}
		w.line, w.overflow = w.line[:0], false
	}
	return size, nil
}
