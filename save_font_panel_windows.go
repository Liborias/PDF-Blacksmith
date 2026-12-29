package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode"
)

const (
	idSaveFontCheck = 19420
	wmSaveFontReady = 0x8000 + 0x354
)

type saveFontStatus struct {
	Status string
	Reasons []string
}

type saveFontFace struct { Face, Postscript string }
type saveFontRow struct {
	Name, Family string
	Original, Local *saveFontFace
	Embedded, Used, Ambiguous bool
	SubsetHint bool `json:"subset_hint"`
	Subset, Full saveFontStatus
}
type saveFontReport struct {
	Fonts []saveFontRow
	Warnings []string
	Families map[string][]struct {
		Face saveFontFace
		Full saveFontStatus
	}
}

func fontLabel(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) { return ' ' }
		return r
	}, value)
}

func (s saveFontStatus) label(l uiLocale) string {
	switch s.Status {
	case "candidate":
		return l.text("win32.FontCheck.Candidate")
	case "unavailable":
		return l.text("win32.FontCheck.Missing")
	case "confirm":
		var parts []string
		for _, reason := range s.Reasons {
			key := uiMessage("win32.FontCheck." + reason)
			if value := l.text(key); value != "" { parts = append(parts, value) }
		}
		if len(parts) != 0 { return strings.Join(parts, ", ") }
	}
	return l.text("win32.FontCheck.unknown")
}

func (r saveFontRow) title() string {
	name := r.Name
	if r.Local != nil && r.Family != "" && r.Local.Face != "" {
		name = r.Family + " · " + r.Local.Face
	}
	if strings.TrimSpace(name) == "" { name = "—" }
	return fontLabel(name)
}

func (report *saveFontReport) summary(l uiLocale) string {
	lines := []string{l.text("win32.FontCheck.Scope")}
	if len(report.Warnings) > 0 { lines = append(lines, l.text("win32.FontCheck.Partial")) }
	if len(report.Fonts) == 0 { lines = append(lines, l.text("win32.FontCheck.Empty")) }
	for i, row := range report.Fonts {
		usage := l.text("win32.FontCheck.Declared")
		if row.Used { usage = l.text("win32.FontCheck.Used") }
		origin := l.text("win32.FontCheck.External")
		if row.Embedded {
			origin = l.text("win32.FontCheck.Embedded")
			if row.SubsetHint { origin = l.text("win32.FontCheck.SubsetHint") }
		}
		lines = append(lines, "", fmt.Sprintf("%d. %s", i+1, row.title()), usage+" · "+origin)
		if row.Ambiguous { lines = append(lines, l.text("win32.FontCheck.Ambiguous")) }
		lines = append(lines, l.text("win32.FontCheck.Subset")+" – "+row.Subset.label(l),
			l.text("win32.FontCheck.Full")+" – "+row.Full.label(l))
	}
	seen := map[string]bool{}
	for _, row := range report.Fonts {
		if seen[row.Family] || len(report.Families[row.Family]) == 0 { continue }
		seen[row.Family] = true
		lines = append(lines, "", l.text("win32.FontCheck.Local")+" · "+fontLabel(row.Family))
		for _, entry := range report.Families[row.Family] {
			lines = append(lines, fontLabel(entry.Face.Face+" ("+entry.Face.Postscript+")")+" – "+entry.Full.label(l))
		}
	}
	return strings.Join(lines, "\r\n")
}

type saveFontKey struct {
	tab *documentTab
	view *documentView
	generation int
	path, mode string
	locale uiLocale
}

type saveFontPanel struct {
	button, report uintptr
	key saveFontKey
	serial uintptr
	cancel context.CancelFunc
	done chan response
	source os.FileInfo
}

func (a *app) currentFontKey() saveFontKey {
	if a.view == nil || !a.view.ready() || a.activeTab == nil || a.detailsTab() != idSaveDocumentAs { return saveFontKey{} }
	path, _ := a.view.readSource()
	return saveFontKey{a.activeTab, a.view, a.view.generation, path, a.saveAs.colors.mode.key(), a.uiLocale}
}

func (p *saveFontPanel) clear() {
	if p.cancel != nil { p.cancel() }
	p.serial++
	p.cancel, p.done, p.source, p.key = nil, nil, nil, saveFontKey{}
	if p.report != 0 { setText(p.report, "") }
}

func (p *saveFontPanel) refresh(a *app) {
	if p.key.tab != nil && p.key != a.currentFontKey() { p.clear() }
	setEnabled(p.button, !a.busy && p.cancel == nil && a.view.ready())
}

func (a *app) checkSaveFonts() {
	p := &a.saveAs.fonts
	key := a.currentFontKey()
	if a.busy || key.tab == nil || p.cancel != nil { return }
	p.clear()
	p.key = key
	_, p.source = key.view.readSource()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	done := make(chan response, 1)
	p.cancel, p.done = cancel, done
	setText(p.report, a.uiText("win32.FontCheck.Running"))
	a.layoutPanel()
	a.revealPropertyControl(p.report)
	req := request{Action:"save_font_inventory", Input:key.path, PDFPassword:key.view.password}
	hwnd, serial, info := a.window, p.serial, p.source
	go func() {
		var result response
		if unchanged(req.Input, info) { result = runOperationContext(ctx, req) }
		done <- result
		postMessage.Call(hwnd, wmSaveFontReady, serial, 0)
	}()
}

func (a *app) receiveSaveFonts(serial uintptr) {
	p := &a.saveAs.fonts
	if p.serial != serial || p.done == nil { return }
	var result response
	select {
	case result = <-p.done:
	default: return
	}
	p.cancel()
	p.cancel, p.done = nil, nil
	if p.key != a.currentFontKey() {
		p.clear()
		return
	}
	value := a.uiText("win32.FontCheck.Error")
	if result.Status == "ok" && result.View != nil && result.View.FontInventory != nil && unchanged(p.key.path, p.source) {
		value = result.View.FontInventory.summary(a.uiLocale)
	}
	setText(p.report, value)
	a.layoutPanel()
}
