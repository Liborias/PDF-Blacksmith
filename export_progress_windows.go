package main

import (
	"strings"
	"sync"
	"time"
)

const (
	wmExportProgress    = 0x801c
	exportProgressTimer = 8
)

type exportProgressSession struct {
	window, serial uintptr
	mu             sync.Mutex
	event          exportProgressEvent
	posted         bool
}

func (p *exportProgressSession) publish(event exportProgressEvent) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.event = event
	if !p.posted {
		posted, _, _ := postMessage.Call(p.window, wmExportProgress, p.serial, 0)
		p.posted = posted != 0
	}
}

type exportProgressControls struct {
	label, bar, serial uintptr
	session            *exportProgressSession
	event              exportProgressEvent
	started            time.Time
	moving             bool
}

func (a *app) buildExportProgress() {
	p := &a.exportProgress
	p.label = a.add("STATIC", "", 0, 0, 0, 1, 22, 0x4000|0x80, 0, a.normalFont)
	p.bar = a.add("STATIC", "", 0, 0, 0, 1, 1, 0x0d, 0, a.normalFont) // SS_OWNERDRAW
}

func (a *app) startExportProgress(stage string) *exportProgressSession {
	p := &a.exportProgress
	p.serial++
	p.session = &exportProgressSession{window: a.window, serial: p.serial}
	a.setExportProgress(exportProgressEvent{Stage: stage})
	a.layoutFooterInfo()
	return p.session
}

func (a *app) receiveExportProgress(serial uintptr) {
	p := a.exportProgress.session
	if p == nil || p.serial != serial {
		return
	}
	p.mu.Lock()
	event := p.event
	p.posted = false
	p.mu.Unlock()
	a.setExportProgress(event)
}

func (a *app) setExportProgress(event exportProgressEvent) {
	p := &a.exportProgress
	if event == p.event {
		return
	}
	if event.Stage != p.event.Stage {
		p.started = time.Now()
	}
	p.event = event
	key := exportProgressLabels[event.Stage]
	if event.Total > 0 {
		a.setUIMessage(p.label, exportPageProgress, a.uiText(key), event.Done, event.Total)
	} else {
		a.setUIMessage(p.label, key)
	}
	invalidate(p.label)
	invalidate(p.bar)
	moving := event.Done == 0
	if moving != p.moving {
		p.moving = moving
		if moving {
			user32.NewProc("SetTimer").Call(a.window, exportProgressTimer, 65, 0)
		} else {
			user32.NewProc("KillTimer").Call(a.window, exportProgressTimer)
		}
	}
}

func (a *app) stopExportProgress() {
	p := &a.exportProgress
	if p.session == nil {
		return
	}
	if p.moving {
		user32.NewProc("KillTimer").Call(a.window, exportProgressTimer)
	}
	p.session, p.event, p.moving = nil, exportProgressEvent{}, false
	a.setUIMessage(p.label, "")
	a.layoutFooterInfo()
}

func (a *app) layoutExportProgress(x, y, width int) bool {
	p := &a.exportProgress
	active := p.session != nil
	showControl(p.label, active)
	showControl(p.bar, active)
	if active {
		d := a.scale
		labelWidth := min(d(350), width*3/4)
		place(p.label, x, y, labelWidth, d(22))
		place(p.bar, x+labelWidth+d(8), y+d(6), max(1, min(d(220), width-labelWidth-d(8))), d(7))
	}
	return active
}

func (a *app) drawExportProgress(item *buttonDraw) bool {
	p := &a.exportProgress
	if item.handle == 0 || item.handle != p.bar {
		return false
	}
	bounds := item.bounds
	radius, width := int(bounds.bottom-bounds.top), int(bounds.right-bounds.left)
	if p.session == nil || radius < 1 || width < 1 {
		return true
	}
	fillColor(item.dc, bounds, canvasColor)
	rounded(item.dc, bounds, radius, divider, divider)
	if p.moving {
		length := max(1, width/4)
		phase := time.Since(p.started).Milliseconds() % 1600
		start := int(min(phase, 1600-phase)) * (width - length) / 800
		bounds.left += int32(start)
		bounds.right = bounds.left + int32(length)
	} else {
		bounds.right = bounds.left + int32(int64(width)*int64(p.event.Done)/int64(p.event.Total))
	}
	if bounds.right > bounds.left {
		rounded(item.dc, bounds, radius, selectionColor, selectionColor)
	}
	return true
}

func (a *app) showExportFailure(output, detail string) {
	text := a.uiText(exportFailed)
	if detail = strings.TrimSpace(detail); detail != "" {
		text += "\n\n" + detail
	}
	if output != "" {
		text += "\n\n" + output
	}
	notice(a.window, text, 0x10)
}

func (a *app) reportExportFailure(output, detail string) {
	a.report(detail)
	a.showExportFailure(output, detail)
}
