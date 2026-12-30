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
	Mode saveEmbedding
	Name, Family string
	Original, Local *saveFontFace
	Embedded, Used, Ambiguous bool
	SubsetHint bool `json:"subset_hint"`
	Subset, Full saveFontStatus
}
type systemFaceFile struct { Key, Label string }
type saveFontReport struct {
	Candidates map[string][]systemFaceFile
	Checks []faceCheck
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
	case "verified": return l.text("win32.Font.Yes")
	case "skipped": return l.text("win32.Font.Skipped")
	case "blocked":
		for _,reason:=range s.Reasons {
			switch reason {
			case "missing_face": return l.text("win32.Font.Install")
			case "ambiguous_face","incomplete_face","unknown_identity": return l.text("win32.Options.NoFace")
			case "version_mismatch","style_mismatch","outline_mismatch","metrics_mismatch","units_mismatch": return l.text("win32.Options.Mismatch")
			case "missing_reference","missing_glyph","missing_gid": return l.text("win32.Subset.Missing")
			case "pdf_width_mismatch","unicode_mismatch","name_mismatch","missing_unicode": return l.text("win32.Subset.Mapping")
			}
		}
		return l.text("win32.Subset.Format")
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
	if len(report.Checks)>0 {
		used:=make([]saveFontRow,0,len(report.Fonts))
		for _,row:=range report.Fonts { if row.Used {used=append(used,row)} }
		for i,entry:=range report.Checks {
			status:=saveFontStatus{Status:entry.Status,Reasons:entry.Reasons}
			prefix:=""
			switch entry.Status {
			case "ready": status.Status="verified"
			case "blocked": prefix=l.text("win32.Font.No")+" – "
				if len(report.Candidates[entry.Name])>0 {prefix=l.text("win32.FilePick.Please")+" · "}
			case "confirm": prefix=l.text("win32.Font.Confirm")+" – "
			}
			usage:=l.text("win32.FontCheck.Used")
			if entry.Unused {usage=l.text("win32.Family.Unused")}
			name:=fontLabel(entry.Name)
			if entry.Family!="" { name=fontLabel(entry.Family)+" · "+name }
			lines=append(lines,"",name+" · "+usage)
			if !entry.Unused && i<len(used) && used[i].Name==entry.Name {
				row:=used[i]
				origin:=l.text("win32.FontCheck.External")
				if row.Embedded {origin=l.text("win32.FontCheck.Embedded")}
				if row.SubsetHint {origin=l.text("win32.FontCheck.SubsetHint")}
				lines=append(lines,origin,l.text("win32.FontCheck.Subset")+" – "+row.Subset.label(l))
			}
			lines=append(lines,l.text("win32.FontCheck.Full")+" – "+prefix+status.label(l))
		}
		lines=append(lines,"",l.text("win32.Font.Advice"))
	}
	if len(report.Warnings) > 0 { lines = append(lines, l.text("win32.FontCheck.Partial")) }
	if len(report.Fonts) == 0 { lines = append(lines, l.text("win32.FontCheck.Empty")) }
	for i, row := range report.Fonts {
		if row.Used && len(report.Checks)>0 {continue}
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
		if len(report.Checks)>0 || seen[row.Family] || len(report.Families[row.Family]) == 0 { continue }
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
	globalScan bool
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
	p.globalScan=false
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
	a.revealPropertyControl(p.button)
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
		a.saveAs.setFamilyList(result.View.FontInventory)
		if !p.globalScan {a.saveAs.populateFaces(a,result.View.FontInventory)}
		value = result.View.FontInventory.summary(a.uiLocale)
	} else {
		a.saveAs.setFamilyList(nil)
	}
	setText(p.report, value)
	a.layoutPanel()
	a.revealPropertyControl(p.button)
}
