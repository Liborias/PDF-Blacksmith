package main

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	txType = 19601 + iota
	txFont
	txWords
	txFind
	txAll
	txUnique
	txApply
	txCollision
	txMissing
	txSelectedOnly
	txOCR
	txOCRAll
	txSource
	txScope
	txWhole
	txBulk
	wmOCRIndex  = 0x83a6
	txRow       = 24000
	wmTextPanel = 0x83a5
)

type textTerm struct {
	Source    int          `json:"source,omitempty"`
	Rects     []searchRect `json:"rects,omitempty"`
	Whole     bool         `json:"whole,omitempty"`
	Part      string       `json:"part,omitempty"`
	marked    bool
	Word      string `json:"word"`
	Count     int    `json:"count"`
	Black     bool   `json:"black,omitempty"`
	Value     string `json:"value,omitempty"`
	replacing bool
}
type fontChange struct{ original, current, backup string }
type spacingPlan struct {
	WidthDelta  float64 `json:"widthDelta,omitempty"`
	SizeDelta   float64 `json:"sizeDelta,omitempty"`
	MatchHeight bool    `json:"matchHeight,omitempty"`
	priority    string
	recent      fontIdentity
	Auto        bool    `json:"auto"`
	Tracking    float64 `json:"tracking"`
	Fit         bool    `json:"fit"`
}
type textToolsRow struct {
	zoom                                  uintptr
	isOCR                                 bool
	label, black, replace, value, restore uintptr
	state                                 int
}
type termCollision struct {
	Word, Value                string
	Position, Source, Rotation int
	Bounds                     searchRect
	Boxes                      map[string]searchRect
	shown                      bool
}

type termCursor struct {
	chosen []bool
	check  *ocrCheckResult
	word   string
	rows   []searchRow
	at     int
}

type textToolsPanel struct {
	source, scope, whole, bulk                       uintptr
	pageOnly, sourceKind                             int
	entries                                          []panelEntry
	drafts                                           map[string]*textTerm
	pool                                             [60]textToolsRow
	ocr                                              panelOCRIndex
	bar                                              *panelScrollbar
	total                                            int
	heading                                          uintptr
	marked                                           string
	marks                                            map[int]searchPage
	cursor                                           termCursor
	filter                                           uintptr
	selectedOnly                                     bool
	unfilteredOffset                                 int
	selectedIndices                                  []int
	missing                                          uintptr
	missingCount, firstMissing                       int
	summaryLabels, summaryCounts                     [4]uintptr
	collision                                        *termCollision
	jump                                             uintptr
	mode, offset, otherOffset                        int
	started, termsReady                              bool
	unique, setting                                  bool
	erase, query, find, all, distinct, apply, status uintptr
	rows                                             []textToolsRow
	terms                                            []textTerm
	fonts                                            *fontSwapReport
	tab                                              *documentTab
	generation                                       int
	path, queryText, order                           string
	cancel                                           context.CancelFunc
	serial                                           uintptr
	done                                             chan response
	request                                          request
}

func (p *textToolsPanel) build(a *app) {
	p.source = a.uiCombo(txSource, 16, 16, 142, []uiMessage{"tx.sourceText", "tx.sourceOCR", "tx.both"})
	p.scope = a.uiCombo(txScope, 164, 16, 150, []uiMessage{"tx.doc", "tx.page"})
	p.whole = a.uiCombo(txWhole, 16, 130, 142, []uiMessage{"tx.part", "tx.word"})
	p.bulk = a.uiButton("tx.erase", txBulk, 164, 130, 150, 0)
	p.query = a.edit(16, 54, 192, false)
	a.bindUIHelp(p.query, "tx.hint")
	p.find = a.uiButton("tx.search", txFind, 214, 54, 100, 0)
	p.ocr.button = a.uiButton("tx.ocr", txOCR, 116, 90, 96, 0)
	p.ocr.allButton = a.uiButton("tx.ocrAll", txOCRAll, 218, 90, 96, 0)
	a.bindUIHelp(p.ocr.allButton, "tx.ocrAllHelp")
	a.bindUIHelp(p.ocr.button, "tx.ocrHelp")
	p.filter = a.uiButton("tx.selectedOnly", txSelectedOnly, 168, 90, 146, 0)
	p.all = a.uiButton("tx.all", txAll, 16, 92, 146, 0)
	p.distinct = a.uiButton("tx.unique", txUnique, 168, 92, 146, 0)
	p.status = a.label("", 16, 166, 298, false)
	p.jump = a.button("", txCollision, 16, 166, 298, 0)
	p.rows = p.pool[:7]
	for i := range p.pool {
		r := &p.pool[i]
		y := 242 + 76*i
		id := txRow + i*5
		r.zoom = a.button("⊕", id+4, 204, y, 34, 0)
		a.bindUIHelp(r.zoom, "tx.ocrZoom")
		r.label = a.button("", id, 16, y, 298, 0)
		r.black = a.button("█", id+1, 242, y, 34, 0)
		r.replace = a.button("⇄", id+2, 280, y, 34, 0)
		a.bindUIHelp(r.black, "tx.black")
		a.bindUIHelp(r.replace, "tx.replace")
		r.value = a.edit(16, y+36, 298, false)
		r.restore = a.button("", id+3, 16, y+36, 298, 0)
	}
	p.summaryLabels = [4]uintptr{
		a.uiLabel("tx.batch.terms", 146, 734, 76, true),
		a.uiLabel("tx.batch.hits", 224, 734, 90, true),
		a.uiLabel("tx.batch.replace", 16, 760, 128, false),
		a.uiLabel("tx.batch.redact", 16, 786, 128, false),
	}
	for i := range p.summaryCounts {
		p.summaryCounts[i] = a.label("0", 146+78*(i%2), 760+26*(i/2), 76, false)
	}
	p.missing = a.button("", txMissing, 16, 204, 298, 0)
	p.heading = a.uiLabel("tx.embedded", 16, 16, 298, true)
	p.bar = a.addPanelScrollbar(a.sidebar, func(pos int) {
		if a.busy || p.mode == 0 || a.detailsTab() != idTextTab {
			return
		}
		if focus, _, _ := user32.NewProc("GetFocus").Call(); p.listControl(focus) {
			setFocus.Call(a.sidebar)
		}
		p.offset = pos
		p.render(a)
		a.layoutPanel()
	})
	p.apply = a.uiButton("tx.apply", txApply, 168, 166, 146, 0)
}
func (p *textToolsPanel) listControl(h uintptr) bool {
	for _, r := range p.rows {
		if h != 0 && (h == r.zoom || h == r.label || h == r.restore || h == r.value || h == r.black || h == r.replace) {
			return true
		}
	}
	return false
}
func (p *textToolsPanel) selected(h uintptr) bool {
	if p.mode == 1 && p.fonts != nil && h != 0 {
		for i, r := range p.rows {
			if h == r.black && p.offset+i < len(p.fonts.Sources) {
				return p.marked == p.fonts.Sources[p.offset+i].Name
			}
		}
	}
	if h == 0 || p.mode != 2 {
		return false
	}
	if h == p.ocr.button || h == p.ocr.allButton {
		return p.ocr.position > 0 && (h == p.ocr.allButton) == p.ocr.all
	}
	if h == p.filter {
		return p.unique && p.selectedOnly
	}
	if h == p.all {
		return !p.unique
	}
	if h == p.distinct {
		return p.unique
	}
	for _, r := range p.rows {
		if h == r.black {
			return r.state == 2
		}
		if h == r.replace {
			return r.state == 3
		}
	}
	return false
}
func (p *textToolsPanel) visible(it panelItem, report uintptr) bool {
	h := it.handle
	if h == report {
		return true
	}
	switch h {
	case p.erase, p.filter, p.ocr.button, p.ocr.allButton:
		return false
	case p.source, p.scope, p.whole, p.bulk, p.query, p.find, p.all, p.distinct, p.apply:
		return p.mode == 2
	case p.jump:
		return p.mode == 2 && p.unique && p.collision != nil
	case p.status:
		return p.mode != 0 && (!p.unique || p.collision == nil)
	case p.heading:
		return p.mode == 1
	case p.missing:
		return p.mode == 2 && p.missingCount > 0
	}
	if slices.Contains(p.summaryLabels[:], h) || slices.Contains(p.summaryCounts[:], h) {
		return false
	}
	for i, r := range p.pool {
		switch h {
		case r.zoom, r.label, r.restore, r.black, r.replace, r.value:
			if i >= len(p.rows) || r.state == 0 || p.mode == 0 {
				return false
			}
			if p.mode == 1 {
				return h == r.label || h == r.black || h == r.restore && r.state == 4
			}
			return (h != r.zoom || r.isOCR) && (h != r.value || r.state == 3)
		}
	}
	return p.mode == 0 && (it.y < 701 || it.y >= 897)
}
func (p *textToolsPanel) stop() {
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
	p.serial++
	p.done = nil
}
func (a *app) syncTextPanel(active int) {
	p, v := &a.textTool.tools, a.view
	if active != idTextTab || p.mode == 0 || a.readOnly || v == nil || !v.ready() || a.busy || p.query == 0 {
		return
	}
	path, _ := v.readSource()
	order := fmt.Sprint(v.order)
	if p.tab == a.activeTab && p.generation == v.generation && path == p.path && order == p.order && (p.mode != 2 || p.pageOnly == 0 || p.pageOnly == v.page+1) {
		return
	}
	p.ocr.stop()
	p.stop()
	if p.tab != a.activeTab {
		p.setting = true
		setText(p.query, "")
		p.setting = false
	}
	p.tab, p.generation, p.path, p.order = a.activeTab, v.generation, path, order
	p.collision = nil
	p.terms, p.fonts, p.offset = nil, nil, 0
	p.marked, p.marks = "", nil
	if p.mode == 1 {
		p.scan(a, request{Action: "font_replacement_check", SwapOrder: slices.Clone(v.order)})
	} else {
		p.resetSearch(a)
	}
	p.render(a)
}
func (p *textToolsPanel) scan(a *app, req request) {
	p.stop()
	req.Input, req.PDFPassword = p.path, a.view.password
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	p.request, p.cancel, p.done = req, cancel, make(chan response, 1)
	done, serial, hwnd := p.done, p.serial, a.window
	run := runOperationContext
	if req.OCRVerify != nil {
		run = runOCRVerification
	}
	setText(p.status, a.uiText("tx.running"))
	go func() {
		defer cancel()
		if req.Action == "text_terms" {
			select {
			case <-ctx.Done():
				return
			case <-time.After(180 * time.Millisecond):
			}
		}
		done <- run(ctx, req)
		postMessage.Call(hwnd, wmTextPanel, serial, 0)
	}()
}
func (a *app) receiveTextPanel(serial uintptr) {
	p := &a.textTool.tools
	if serial != p.serial || p.done == nil {
		return
	}
	res := <-p.done
	req := p.request
	p.stop()
	path, _ := a.view.readSource()
	if a.activeTab != p.tab || path != p.path || a.view.generation != p.generation || a.busy || a.readOnly || a.detailsTab() != idTextTab {
		p.path = ""
		return
	}
	if req.OCRCrop != nil {
		if !p.matchesOCRSource(a.view) {
			return
		}
		p.render(a)
		if res.Status != "ok" || res.View == nil || res.View.OCRCrop == nil {
			a.reportStatus(res.Message)
			return
		}
		p.openOCRDetail(a, res.View.OCRCrop)
		return
	}
	if req.OCRVerify != nil {
		if !p.matchesOCRSource(a.view) || p.cursor.at >= len(p.cursor.rows) || p.cursor.rows[p.cursor.at].page.Number != req.View.Page {
			return
		}
		result := &ocrCheckResult{Message: res.Message}
		if res.Status == "ok" && res.View != nil && res.View.OCRCheck != nil {
			result = res.View.OCRCheck
		}
		if result.Message == "" {
			result.Message = a.uiText("tx.ocrFailed")
		}
		p.finishOCRCheck(a, result)
		return
	}
	if res.Status != "ok" || res.View == nil {
		setText(p.status, res.Message)
		a.reportStatus(res.Message)
		return
	}
	if req.FontMark != "" {
		if p.mode != 1 || !slices.Equal(req.TermOrder, a.view.order) || !a.view.sourceUnchanged() {
			return
		}
		p.marks = make(map[int]searchPage)
		for _, page := range res.View.TermPages {
			p.marks[page.Number] = page
		}
		if len(p.marks) > 0 {
			p.marked = req.FontMark
			if _, ok := p.marks[a.view.order[a.view.page]]; !ok {
				a.view.gotoPage(res.View.TermPages[0].Position-1, false)
			}
		} else {
			a.reportStatus(a.uiText("tx.empty"))
		}
		a.view.invalidateCanvas()
	} else if req.TermWord != "" {
		if !p.unique || p.mode != 2 || !slices.Equal(req.TermOrder, a.view.order) || !a.view.sourceUnchanged() {
			return
		}
		for i := range res.View.TermPages {
			page := &res.View.TermPages[i]
			if p.pageOnly > 0 && page.Position != p.pageOnly || page.Position < 1 || page.Position > len(a.view.order) || a.view.order[page.Position-1] != page.Number {
				continue
			}
			for j := range page.Hits {
				p.cursor.rows = append(p.cursor.rows, searchRow{page: page, index: j})
			}
		}
		if len(p.cursor.rows) == 0 {
			setText(p.status, a.uiText("tx.empty"))
			return
		}
		p.showOccurrence(a)
		return
	} else if req.Action == "text_terms" {
		p.terms = res.View.Terms
		p.termsReady = true
	} else if r := res.View.Swap; r != nil {
		if req.SwapSource == "" {
			p.fonts = r
			// Retain the former place in the alphabetic list for this tab.
			original := func(name string) string {
				for _, h := range a.view.fontHistory {
					if h.current == name {
						return h.original
					}
				}
				return name
			}
			slices.SortStableFunc(r.Sources, func(x, y faceUsage) int {
				return strings.Compare(strings.ToLower(original(x.Name)), strings.ToLower(original(y.Name)))
			})
		} else if req.SwapTarget == "" {
			if len(r.Targets) == 0 {
				r.Targets = p.fonts.Targets
			}
			a.openFontComparison(req, r)
		} else if !r.Ready || r.PlanID == "" {
			notice(a.window, r.report(a.uiLocale, req.SwapSource), 0x30)
		} else if !a.inlineDirty() && a.view.sourceUnchanged() {
			req.Action = "text_edit"
			req.SwapPlanID = r.PlanID
			req.View = &viewRequest{Page: req.SwapOrder[0]}
			a.runDocumentDraft(req, a.uiText("win32.swap.running"), a.textTool.report)
			return
		}
	}
	p.render(a)
	a.layoutPanel()
}
func (p *textToolsPanel) resetSearch(a *app) {
	p.stop()
	p.clearOccurrence(a.view)
	p.clearCollision(a)
	p.terms, p.termsReady = nil, false
	p.drafts = make(map[string]*textTerm)
	p.entries = nil
	p.pageOnly = 0
	if comboIndex(p.scope) == 1 {
		p.pageOnly = a.view.page + 1
	}
	if p.ocr.position != 0 && p.pageOnly > 0 && p.ocr.position != p.pageOnly {
		p.ocr.stop()
	}
	p.offset, p.otherOffset = 0, 0
	p.selectedOnly, p.unfilteredOffset, p.selectedIndices = false, 0, nil
	q := strings.TrimSpace(getText(p.query))
	p.queryText = q
	n := utf8.RuneCountInString(q)
	setEnabled(p.find, n > 0 && n < 3)
	p.started = n >= 3
	p.showResults(a)
}

func (p *textToolsPanel) matchesSearch(v *documentView) bool {
	return p.sourceKind != 1 && p.started && v.search.query == strings.Join(strings.Fields(p.queryText), " ")
}

// Changing the result view keeps the draft and the page in each list.
func (p *textToolsPanel) showResults(a *app) {
	if !p.started {
		if !p.unique && a.view.search.query != "" {
			a.view.queueSearch("")
		}
		return
	}
	if p.sourceKind != 0 && p.ocr.position == 0 && !a.inlineDirty() {
		a.toggleOCRIndex(p.pageOnly == 0)
	}
	if p.sourceKind == 1 {
		p.termsReady = true
		return
	}
	if p.unique {
		if p.termsReady || p.done != nil {
			return
		}
		p.scan(a, request{Action: "text_terms", TermQuery: p.queryText, TermOrder: p.searchOrder(a.view)})
	} else if !p.matchesSearch(a.view) || !a.view.searchIdentityCurrent() {
		a.view.queueSearch(p.queryText)
	}
}
func (a *app) textPanelChange(h uintptr) bool {
	p := &a.textTool.tools
	if h == 0 || p.mode != 2 || p.setting {
		return false
	}
	if h == p.query {
		p.resetSearch(a)
		p.render(a)
		a.layoutPanel()
		return true
	}
	for i, r := range p.rows {
		if h == r.value && r.state == 3 {
			index := p.offset + i
			if index >= len(p.entries) {
				return true
			}
			t := p.entries[index].term
			if p.collision != nil && t.Word == p.collision.Word {
				p.clearCollision(a)
				setText(a.textTool.report, "")
				a.layoutPanel()
			}
			t.Value = getText(h)
			wasMissing := p.missingCount > 0
			p.enableApply(a)
			if wasMissing != (p.missingCount > 0) {
				a.layoutPanel()
			}
			return true
		}
	}
	return false
}
func (p *textToolsPanel) enableApply(a *app) {
	// Count selected actions across the whole result set, including unfinished edits.
	var replacements, replacedHits, redactions, redactedHits int
	p.firstMissing, p.missingCount = -1, 0
	marked := 0
	for i, e := range p.entries {
		t := e.term
		if t.marked {
			marked++
		}
		switch {
		case t.Black:
			redactions++
			redactedHits += t.Count
		case t.replacing:
			replacements++
			replacedHits += t.Count
			if strings.TrimSpace(t.Value) == "" {
				if p.firstMissing < 0 {
					p.firstMissing = i
				}
				p.missingCount++
			}
		}
	}
	for i, count := range [...]int{replacements, replacedHits, redactions, redactedHits} {
		h := p.summaryCounts[i]
		if value := fmt.Sprint(count); h != 0 && getText(h) != value {
			setText(h, value)
		}
	}
	if p.missingCount > 0 {
		label := fmt.Sprintf(a.uiText("tx.batch.missing"), p.missingCount)
		if getText(p.missing) != label {
			setText(p.missing, label)
		}
	}
	setEnabled(p.bulk, marked > 0)
	setEnabled(p.apply, p.ocr.done == nil && (!p.unique || p.termsReady) && p.missingCount == 0 && replacements+redactions > 0)
}

// Keep a single editable batch. Only the displayed positions change under the filter.
func (p *textToolsPanel) termIndex(position int) int {
	if !p.selectedOnly {
		return position
	}
	if position < 0 || position >= len(p.selectedIndices) {
		return -1
	}
	return p.selectedIndices[position]
}

func (p *textToolsPanel) termPosition(index int) int {
	if !p.selectedOnly {
		return index
	}
	return slices.Index(p.selectedIndices, index)
}

func (p *textToolsPanel) toggleFilter() {
	if p.selectedOnly {
		p.offset = p.unfilteredOffset
	} else {
		p.unfilteredOffset, p.offset = p.offset, 0
	}
	p.selectedOnly = !p.selectedOnly
}

func (p *textToolsPanel) render(a *app) {
	p.setting = true
	defer func() { p.setting = false }()
	count := 0
	if p.mode == 1 {
		if p.fonts != nil {
			count = len(p.fonts.Sources)
		}
	} else if p.unique {
		count = len(p.terms)
		p.selectedIndices = p.selectedIndices[:0]
		for i, t := range p.terms {
			if t.Black || t.replacing {
				p.selectedIndices = append(p.selectedIndices, i)
			}
		}
		if p.selectedOnly && len(p.selectedIndices) == 0 {
			p.toggleFilter()
		}
		if p.selectedOnly {
			count = len(p.selectedIndices)
			if p.offset >= count {
				p.offset = (count - 1) / len(p.rows) * len(p.rows)
			}
		}
		setEnabled(p.filter, len(p.selectedIndices) > 0)
		invalidate(p.filter)
	}
	if p.mode == 2 {
		p.buildEntries(a.view)
		count = len(p.entries)
		label := a.uiText("tx.search")
		if p.ocr.done != nil {
			label = a.uiText("tx.ocrStop")
		}
		setText(p.find, label)
		setEnabled(p.find, p.ocr.done != nil || p.queryText != "" && (utf8.RuneCountInString(p.queryText) < 3 || p.sourceKind != 0 && p.ocr.position == 0))
	}
	p.total = count
	p.offset = max(0, min(p.offset, count-len(p.rows)))
	if p.done == nil {
		msg := a.uiText("tx.empty")
		if count > 0 {
			msg = fmt.Sprintf("%d–%d / %d", p.offset+1, min(count, p.offset+len(p.rows)), count)
		} else if p.mode == 2 && utf8.RuneCountInString(p.queryText) < 3 {
			msg = a.uiText("tx.hint")
		}
		if o := &p.ocr; p.mode == 2 && o.all {
			msg = fmt.Sprintf("OCR %d/%d · %s", len(o.pages), len(a.view.order), msg)
		}
		if p.mode == 2 && p.cursor.check != nil {
			msg = p.cursor.check.Message

		}
		setText(p.status, msg)
		a.setTooltip(p.status, msg)
	}
	for i := range p.rows {
		r := &p.rows[i]
		r.state = 0
		r.isOCR = false
		j := i + p.offset
		if j >= count {
			continue
		}
		r.state = 1
		label := ""
		if p.mode == 1 {
			setText(r.black, "◉")
			a.setTooltip(r.black, a.uiText("tx.markFont"))
			f := p.fonts.Sources[j]
			label = f.Name
			a.setTooltip(r.label, f.Name+" · "+f.summary(a.uiLocale))
			for _, hist := range a.view.fontHistory {
				if hist.current == f.Name {
					r.state = 4
					setText(r.restore, a.uiText("tx.restore")+" · "+hist.original)
					a.setTooltip(r.restore, hist.original)
					break
				}
			}
		} else {
			e := p.entries[j]
			t := e.term
			r.isOCR = len(e.ocr) > 0
			label = e.label
			if t.Black {
				r.state = 2
			} else if t.replacing {
				r.state = 3
			}
			setText(r.black, "█")
			setText(r.replace, "⇄")
			black, replace := uiMessage("tx.black"), uiMessage("tx.replace")
			if !p.unique {
				black, replace = "tx.oneBlack", "tx.oneReplace"
			}
			a.setTooltip(r.black, a.uiText(black)+" · "+getText(p.whole))
			a.setTooltip(r.replace, a.uiText(replace))
			a.setTooltip(r.restore, a.uiText("tx.mark"))
			if t.marked {
				setText(r.restore, "☑")
			} else {
				setText(r.restore, "☐")
			}
			if getText(r.value) != t.Value {
				setText(r.value, t.Value)
			}
			tip := label
			if r.isOCR {
				tip += " · " + a.uiText("tx.zoomHelp")
			} else if p.unique {
				tip += " · " + a.uiText("tx.nextTerm")
			}
			a.setTooltip(r.label, tip)
		}
		setText(r.label, label)
		invalidate(r.black)
		invalidate(r.replace)
	}
	p.enableApply(a)
	invalidate(p.all)
	invalidate(p.distinct)
}
func (a *app) textPanelCommand(id int) bool {
	p, v := &a.textTool.tools, a.view
	if id < txType || id > txBulk && (id < txRow || id >= txRow+5*len(p.rows)) || a.detailsTab() != idTextTab {
		return false
	}
	if a.busy || !v.ready() {
		return true
	}
	if p.mode == 2 && id >= txFind {
		a.syncTextPanel(idTextTab)
		if a.readOnly || !v.sourceUnchanged() {
			return true
		}
	}
	switch id {
	case txType, txFont, txWords:
		if p.mode == id-txType {
			return true
		}
		if a.saveInlineBefore(func() { a.textPanelCommand(id) }) {
			return true
		}
		p.ocr.stop()
		p.stop()
		p.clearOccurrence(v)
		p.clearCollision(a)
		p.marked, p.marks = "", nil
		v.invalidateCanvas()
		p.mode = id - txType
		p.path = ""
		a.panelScroll[idTextTab] = 0
		a.layout()
		return true
	case txSource, txScope:
		p.sourceKind = comboIndex(p.source)
		p.ocr.stop()
		p.resetSearch(a)
		v.invalidateCanvas()
	case txWhole:
	case txBulk:
		for _, e := range p.entries {
			if e.term.marked {
				e.term.Black = true
				e.term.replacing = false
			}
		}
	case txOCR, txOCRAll:
		if p.mode == 2 && !p.unique && !a.inlineDirty() {
			a.toggleOCRIndex(id == txOCRAll)
		}
		return true
	case txSelectedOnly:
		if p.mode != 2 || !p.unique || !p.termsReady || len(p.selectedIndices) == 0 {
			return true
		}
		p.toggleFilter()
	case txMissing:
		if p.mode == 2 && p.missingCount > 0 {
			p.focusReplacement(a, p.firstMissing)
		}
		return true
	case txCollision:
		a.jumpToTermCollision()
		return true
	case txFind:
		if p.ocr.done != nil {
			p.ocr.stop()
			p.clearOccurrence(v)
			p.render(a)
			a.layoutPanel()
			return true
		}
		p.started = p.queryText != ""
		p.showResults(a)
	case txAll, txUnique:
		unique := id == txUnique
		if unique == p.unique {
			return true
		}
		p.stop()
		p.clearOccurrence(v)
		p.unique = unique
		p.offset, p.otherOffset = p.otherOffset, p.offset
		if p.collision != nil {
			p.collision.shown = false
		}
		p.showResults(a)
		v.invalidateCanvas()
	case txApply:
		p.applyBatch(a)
		return true
	default:
		i, op := (id-txRow)/5, (id-txRow)%5
		j := i + p.offset
		if p.mode == 1 && p.fonts != nil && j < len(p.fonts.Sources) {
			source := p.fonts.Sources[j].Name
			if a.inlineDirty() {
				notice(a.window, a.uiText("win32.swap.dirty"), 0x30)
				return true
			}
			if op == 1 {
				same := p.marked == source || p.done != nil && p.request.FontMark == source
				p.stop()
				p.marks, p.marked = nil, ""
				v.invalidateCanvas()
				if !same {
					p.scan(a, request{Action: "text_terms", FontMark: source, TermOrder: slices.Clone(v.order)})
				}
				p.render(a)
				return true
			}
			if op == 3 {
				for _, f := range v.fontHistory {
					if f.current == source {
						req := v.request("font_restore")
						req.Restore = f.backup
						a.runDocumentDraft(req, a.uiText("tx.running"), a.textTool.report)
						break
					}
				}
			} else {
				p.scan(a, request{Action: "font_replacement_check", SwapSource: source, SwapPriority: "width", SwapOrder: slices.Clone(v.order)})
			}
			return true
		}
		if j >= len(p.entries) {
			return true
		}
		e := p.entries[j]
		t := e.term
		if op == 0 || op == 4 {
			p.openEntry(a, e, op == 4)
			return true
		}
		if op == 3 {
			t.marked = !t.marked
			p.render(a)
			return true
		}
		if p.collision != nil && t.Word == p.collision.Word {
			p.clearCollision(a)
		}
		if op == 1 {
			t.Black = !t.Black
			t.replacing = false
		} else {
			t.replacing = !t.replacing
			t.Black = false
		}
		if p.selectedOnly && !t.replacing && !t.Black && p.cursor.word == t.Word {
			p.stop()
			p.clearOccurrence(v)
		}
		p.render(a)
		a.layoutPanel()
		if t.replacing {
			setFocus.Call(p.rows[i].value)
		}
		return true
	}
	p.render(a)
	a.layoutPanel()
	return true
}
func (d *documentContent) recordTextChanges(req request, data *viewResponse) {
	for _, item := range req.OCRItems {
		d.redacted = d.redacted || item.Black
	}
	if len(req.TextSelection) > 0 && req.Action == "text_batch" {
		d.redacted = true
	}
	for _, term := range req.Terms {
		d.redacted = d.redacted || term.Black
	}
	if req.Restore != "" || data.Backup != "" {
		history := []fontChange{}
		change := fontChange{req.SwapSource, data.FaceName, data.Backup}
		for _, f := range d.fontHistory {
			if f.current == req.SwapSource && data.Backup != "" {
				change.original = f.original
				change.backup += "." + f.backup
			} else if f.backup != req.Restore {
				history = append(history, f)
			}
		}
		if data.Backup != "" {
			history = append(history, change)
		}
		d.fontHistory = history
	}
}

func (p *textToolsPanel) clearCollision(a *app) {
	if p.collision == nil {
		return
	}
	p.collision = nil
	a.view.invalidateCanvas()
}

func (p *textToolsPanel) collisionIndex(a *app, c *termCollision) int {
	v := a.view
	if c == nil || p.mode != 2 || !p.unique || a.detailsTab() != idTextTab || a.activeTab != p.tab ||
		v.generation != p.generation || c.Position < 1 || c.Position > len(v.order) ||
		v.order[c.Position-1] != c.Source || c.Source < 1 || c.Source > len(v.rotations) {
		return -1
	}
	for i, t := range p.terms {
		if t.Word == c.Word {
			j := p.entryPosition(i)
			if j < 0 || !p.entries[j].term.replacing || p.entries[j].term.Value != c.Value {
				continue
			}
			return i
		}
	}
	return -1
}

func (a *app) offerTermCollision(req request, result response) bool {
	p, c := &a.textTool.tools, result.Collision
	index := p.collisionIndex(a, c)
	if index < 0 || p.path != req.Input || !slices.Equal(req.TermOrder, a.view.order) || !a.view.sourceUnchanged() {
		return false
	}
	index = p.entryPosition(index)
	if index < 0 {
		return false
	}
	p.collision = c
	p.offset = index / len(p.rows) * len(p.rows)
	setText(p.jump, fmt.Sprintf(a.uiText("tx.collision"), c.Position, c.Word))
	a.setTooltip(p.jump, result.Message)
	p.render(a)
	a.panelScroll[idTextTab] = 0
	a.layoutPanel()
	setFocus.Call(p.jump)
	a.revealFocusedControl()
	return true
}

func (c *termCollision) display(v *documentView) (searchRect, bool) {
	box := c.Boxes[v.box()]
	rotation := c.Rotation
	if b, _, angle, ok := readerGeometryForPage(v.geometry, c.Source, v.box()); ok {
		box = searchRect(b.bounds)
		rotation = angle
	}
	return searchDisplayRect(c.Bounds, box, (rotation+v.rotations[c.Source-1]+360)%360)
}

func (a *app) jumpToTermCollision() {
	p, v := &a.textTool.tools, a.view
	c := p.collision
	i := p.collisionIndex(a, c)
	if i < 0 || a.busy || !v.sourceUnchanged() || a.inlineDirty() {
		return
	}
	p.stop()
	p.clearOccurrence(v)
	position := c.Position - 1
	c.shown = true
	if r, ok := c.display(v); ok {
		anchor := readingAnchor{position, (r[0] + r[2]) / 2, (r[1] + r[3]) / 2}
		v.gotoPageAt(position, false, &anchor)
	} else {
		v.gotoPage(position, false)
	}
	v.invalidateCanvas()
	p.focusReplacement(a, p.entryPosition(i))
}
func (p *textToolsPanel) entryPosition(i int) int {
	if i >= 0 && i < len(p.terms) {
		for j, e := range p.entries {
			if e.term == &p.terms[i] || e.nativeCount > 0 && e.term.Word == p.terms[i].Word {
				return j
			}
		}
	}
	return -1
}

func (p *textToolsPanel) focusReplacement(a *app, i int) {
	if i < 0 || i >= len(p.entries) || !p.entries[i].term.replacing {
		return
	}
	p.offset = i / len(p.rows) * len(p.rows)
	p.render(a)
	a.layoutPanel()
	field := p.rows[i-p.offset].value
	setFocus.Call(field)
	sendMessage.Call(field, 0xb1, 0, ^uintptr(0))
	a.revealFocusedControl()
}

func (p *textToolsPanel) clearOccurrence(v *documentView) {
	if p.cursor.word != "" {
		if (p.request.OCRVerify != nil || p.request.OCRCrop != nil) && p.done != nil {
			p.stop()
		}

		p.cursor = termCursor{}
		v.invalidateCanvas()
	}
}

func (p *textToolsPanel) nextOccurrence(a *app, word string) {
	v := a.view
	if !p.termsReady || p.mode != 2 || a.inlineDirty() {
		return
	}
	if p.collision != nil {
		p.collision.shown = false
	}
	if p.cursor.word == word {
		if len(p.cursor.rows) > 0 {
			p.cursor.at++
			p.showOccurrence(a)
			return
		}
		if p.done != nil {
			p.cursor.at++
			return
		}
	}
	p.clearOccurrence(v)
	p.cursor.word = word
	v.invalidateCanvas()
	p.scan(a, request{Action: "text_terms", TermWord: word, TermOrder: slices.Clone(v.order)})
	p.render(a)
}

func (p *textToolsPanel) occurrenceRects(v *documentView, number int) []searchRect {
	return p.occurrenceAreas(v, number, false)
}

func (p *textToolsPanel) ocrPathAreas(v *documentView, number int) ([]searchRect, bool) {
	if len(p.ocr.pages) == 0 || p.cursor.at >= len(p.cursor.rows) {
		return nil, false
	}
	row := p.cursor.rows[p.cursor.at]
	hit := row.page.Hits[row.index]
	if hit.VectorState != "likely" && hit.VectorState != "review" {
		return nil, false
	}
	return p.occurrenceAreas(v, number, true), hit.VectorState == "review"
}

func (p *textToolsPanel) occurrenceAreas(v *documentView, number int, paths bool) []searchRect {
	if p.mode != 2 || (!p.unique && len(p.ocr.pages) == 0) || p.tab != v.app.activeTab || p.generation != v.generation ||
		v.app.detailsTab() != idTextTab || p.cursor.at >= len(p.cursor.rows) || number < 1 || number > len(v.rotations) {
		return nil
	}
	row := p.cursor.rows[p.cursor.at]
	page := row.page
	if page.Number != number || page.Position < 1 || page.Position > len(v.order) || v.order[page.Position-1] != number {
		return nil
	}
	geometry := termCollision{Source: number, Rotation: page.Rotation, Boxes: page.Boxes}
	var rects []searchRect
	boxes := page.Hits[row.index].Rects
	if paths {
		boxes = page.Hits[row.index].VectorRects
		if len(p.cursor.chosen) == len(boxes) {
			var filtered []searchRect
			for i, on := range p.cursor.chosen {
				if on {
					filtered = append(filtered, boxes[i])
				}
			}
			boxes = filtered
		}
	}
	for _, r := range boxes {
		geometry.Bounds = r
		if area, ok := geometry.display(v); ok {
			rects = append(rects, area)
		}
	}
	return rects
}

func (p *textToolsPanel) showOccurrence(a *app) {
	v := a.view
	p.cursor.at %= len(p.cursor.rows)
	page := p.cursor.rows[p.cursor.at].page
	position := page.Position - 1
	if rects := p.occurrenceRects(v, page.Number); len(rects) > 0 {
		r := rects[0]
		anchor := readingAnchor{position, (r[0] + r[2]) / 2, (r[1] + r[3]) / 2}
		v.gotoPageAt(position, false, &anchor)
	} else {
		v.gotoPage(position, false)
	}
	v.invalidateCanvas()
	p.render(a)
	a.layoutPanel()
}

func (p *textToolsPanel) markRects(v *documentView, number int) []searchRect {
	if p.mode != 1 || p.marked == "" || p.tab != v.app.activeTab || p.generation != v.generation || v.app.detailsTab() != idTextTab || number < 1 || number > len(v.rotations) {
		return nil
	}
	page, ok := p.marks[number]
	if !ok {
		return nil
	}
	geometry := termCollision{Source: number, Rotation: page.Rotation, Boxes: page.Boxes}
	var rects []searchRect
	for _, hit := range page.Hits {
		for _, r := range hit.Rects {
			geometry.Bounds = r
			if area, ok := geometry.display(v); ok {
				rects = append(rects, area)
			}
		}
	}
	return rects
}

// Keep the source identity independent of the current page and zoom.
func (a *app) openFontComparison(req request, report *fontSwapReport) {
	tab := a.activeTab
	path, info := a.view.readSource()
	order := slices.Clone(a.view.order)
	if !a.chooseReplacement(req.SwapSource, report, func(t faceTarget, plan spacingPlan) bool {
		v := a.view
		if a.busy || a.readOnly || a.inlineDirty() {
			key := uiMessage("tx.compare.busy")
			if a.inlineDirty() {
				key = "win32.swap.dirty"
			}
			notice(comparing.hwnd, a.uiText(key), 0x30)
			return false
		}
		current, _ := v.readSource()
		if tab == nil || tab != a.activeTab || !v.ready() || current != path || req.Input != path ||
			!unchanged(path, info) || !slices.Equal(order, v.order) || !slices.Equal(order, req.SwapOrder) {
			notice(comparing.hwnd, a.uiText("win32.swap.invalid"), 0x30)
			return true
		}
		p := &a.textTool.tools
		if p.mode != 1 {
			notice(comparing.hwnd, a.uiText("tx.compare.return"), 0x30)
			return false
		}
		if a.detailsTab() != idTextTab {
			a.activateFrom(idTextTab, toolInternal)
		}
		if a.detailsTab() != idTextTab {
			return false
		}
		a.syncTextPanel(idTextTab)
		if p.tab != tab || p.path != path {
			return false
		}
		req.SwapTarget = t.Key
		req.SwapPriority = plan.priority
		req.Adjust = &plan
		p.scan(a, req)
		return true
	}) {
		a.reportStatus(a.uiText("win32.swap.invalid"))
	}
}

// Keep only word data in memory. Filter new pages incrementally as results arrive.
type panelOCRIndex struct {
	button, allButton, serial uintptr
	position                  int
	all                       bool
	language, query           string
	pages                     []*searchPage
	indexed                   int
	rows                      []searchRow
	done                      chan response
}

func (o *panelOCRIndex) filter(text string, started bool) {
	q := ""
	if started {
		q = strings.ToLower(text)
	}
	if q != o.query {
		o.query, o.indexed, o.rows = q, 0, nil
	}
	if q == "" {
		return
	}
	for _, page := range o.pages[o.indexed:] {
		for i, h := range page.Hits {
			if strings.Contains(strings.ToLower(h.Text), q) {
				o.rows = append(o.rows, searchRow{page, i})
			}
		}
	}
	o.indexed = len(o.pages)
}

func (o *panelOCRIndex) stop() {
	// Discard pending replies. Let the active page clean up its temporary files
	// and Ghostscript child normally. No next page is queued after cancellation.
	*o = panelOCRIndex{button: o.button, allButton: o.allButton, serial: o.serial + 1}
}

func (a *app) toggleOCRIndex(all bool) {
	p, v := &a.textTool.tools, a.view
	o := &p.ocr
	active := o.position != 0 && o.all == all
	o.stop()
	p.clearOccurrence(v)
	p.offset = 0
	if !active && v.page >= 0 && v.page < len(v.order) {
		o.all, o.position = all, v.page+1
		if all {
			o.position = 1
		}
		o.language = [...]string{"ces+eng", "ces", "eng"}[max(0, comboIndex(a.ocr.language))]
		a.scanOCRPage()
	}
	p.render(a)
	a.layoutPanel()
}

// Test hook for the Windows panel, captured before starting each worker.
var runOCRPage = runOperationContext

func (a *app) scanOCRPage() {
	p, v := &a.textTool.tools, a.view
	o := &p.ocr
	req := request{Action: "ocr_index", Input: p.path, PDFPassword: v.password, View: &viewRequest{Page: v.order[o.position-1]}, OCRLanguage: o.language}
	o.serial++
	o.done = make(chan response, 1)
	done, serial, hwnd, run := o.done, o.serial, a.window, runOCRPage
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		done <- run(ctx, req)
		postMessage.Call(hwnd, wmOCRIndex, serial, 0)
	}()
}

func (a *app) receiveOCRIndex(serial uintptr) {
	p, v := &a.textTool.tools, a.view
	o := &p.ocr
	if o.serial != serial || o.done == nil {
		return
	}
	res := <-o.done
	o.done = nil
	pos := o.position
	if v == nil || p.tab != a.activeTab || p.generation != v.generation || p.mode != 2 || pos < 1 || pos > len(v.order) || p.order != fmt.Sprint(v.order) {
		o.stop()
		return
	}
	path, _ := v.readSource()
	if path != p.path || !v.sourceUnchanged() {
		o.stop()
		p.clearOccurrence(v)
		p.render(a)
		a.layoutPanel()
		return
	}
	if res.Status == "ok" && res.View != nil && res.View.OCRPage != nil && res.View.OCRPage.Number == v.order[pos-1] {
		page := res.View.OCRPage
		page.Position = pos
		o.pages = append(o.pages, page)
		if o.all && pos < len(v.order) {
			o.position++
			a.scanOCRPage()
		}
	} else {
		o.stop()
		p.clearOccurrence(v)
		a.reportStatus(fmt.Sprintf("OCR · %d · %s", pos, res.Message))
	}
	p.render(a)
	a.layoutPanel()
}

type ocrVerifyRequest struct {
	Rect   searchRect   `json:"rect"`
	IDs    []string     `json:"ids"`
	Rects  []searchRect `json:"rects"`
	Text   string       `json:"text"`
	Manual bool         `json:"manual"`
}
type ocrCheckResult struct {
	OK      bool
	Message string
	Changes []searchRect
}

var runOCRVerification = runOperationContext

func (c *termCursor) count() int {
	n := 0
	for _, on := range c.chosen {
		if on {
			n++
		}
	}
	return n
}
func (p *textToolsPanel) matchesOCRSource(v *documentView) bool {
	if v == nil || p.mode != 2 || p.tab != v.app.activeTab || p.generation != v.generation || len(p.ocr.pages) == 0 || len(p.cursor.rows) != 1 || v.app.readOnly || v.app.busy || v.app.detailsTab() != idTextTab {
		return false
	}
	path, _ := v.readSource()
	return p.path == path && p.order == fmt.Sprint(v.order) && v.sourceUnchanged()
}
func (p *textToolsPanel) finishOCRCheck(a *app, r *ocrCheckResult) {
	p.cursor.check = r
	p.render(a)
	a.layoutPanel()
	a.reportStatus(r.Message)
	a.view.invalidateCanvas()
}
func (p *textToolsPanel) verifyOCR(a *app, manual bool) {
	p.stop()
	p.cursor.check = nil
	a.view.invalidateCanvas()
	if !p.matchesOCRSource(a.view) {
		return
	}
	row := p.cursor.rows[0]
	hit := row.page.Hits[row.index]
	if len(hit.Rects) == 0 || len(hit.VectorIDs) != len(p.cursor.chosen) {
		return
	}
	body := &ocrVerifyRequest{Rect: hit.Rects[0], Text: hit.Text, Manual: manual}
	for i, on := range p.cursor.chosen {
		if !on {
			continue
		}
		id := hit.VectorIDs[i]
		for j, other := range row.page.Hits {
			if j != row.index && slices.Contains(other.VectorIDs, id) {
				p.finishOCRCheck(a, &ocrCheckResult{Message: a.uiText("tx.ocrShared")})
				return
			}
		}
		body.IDs = append(body.IDs, id)
		body.Rects = append(body.Rects, hit.VectorRects[i])
	}
	if len(body.IDs) == 0 {
		p.finishOCRCheck(a, &ocrCheckResult{Message: a.uiText("tx.ocrNone")})
		return
	}
	p.scan(a, request{Action: "ocr_verify", View: &viewRequest{Page: row.page.Number}, OCRVerify: body})
	p.render(a)
	a.layoutPanel()
}
func chooseOCRPaths(chosen []bool, boxes []searchRect, pick textSelection) bool {
	if len(chosen) != len(boxes) {
		return false
	}
	pointIndex := -1
	if !pick.region() {
		pointIndex = textHit(boxes, pick.point, pick.tolerance)
		if pointIndex < 0 {
			return false
		}
	}
	any := false
	for i, b := range boxes {
		match := i == pointIndex
		if pick.region() && b[2] > b[0] && b[3] > b[1] {
			switch {
			case pick.mode == textCrossing:
				match = polylineTouchesRect(pick.polygon, b)
			case pick.crossing():
				match = polygonTouchesRect(pick.polygon, b)
			default:
				match = polygonContainsRect(pick.polygon, b)
			}
		}
		if match {
			any = true
		}
		switch pick.change {
		case toggleSelection:
			chosen[i] = chosen[i] != match
		case addSelection:
			chosen[i] = chosen[i] || match
		case subtractSelection:
			chosen[i] = chosen[i] && !match
		default:
			chosen[i] = match
		}
	}
	return any || pick.change == replaceSelection
}

type panelEntry struct {
	term        *textTerm
	label       string
	native      int
	nativeCount int
	ocr         []searchRow
}
type ocrApplyItem struct {
	ocrVerifyRequest
	Source int         `json:"source"`
	Draft  *searchRect `json:"draft,omitempty"`
	Black  bool        `json:"black"`
	Value  string      `json:"value,omitempty"`
}

func (p *textToolsPanel) searchOrder(v *documentView) []int {
	if p.pageOnly > 0 && p.pageOnly <= len(v.order) {
		return []int{v.order[p.pageOnly-1]}
	}
	return slices.Clone(v.order)
}
func (p *textToolsPanel) pendingTerm(key string, t textTerm) *textTerm {
	if p.drafts == nil {
		p.drafts = make(map[string]*textTerm)
	}
	if old := p.drafts[key]; old != nil {
		return old
	}
	p.drafts[key] = &t
	return &t
}
func (p *textToolsPanel) buildEntries(v *documentView) {
	p.entries = p.entries[:0]
	p.ocr.filter(p.queryText, p.started)
	groups := map[string]int{}
	if len(p.ocr.rows) > 0 {
		for _, row := range p.ocr.rows {
			if p.pageOnly > 0 && row.page.Position != p.pageOnly {
				continue
			}
			hit := row.page.Hits[row.index]
			key := fmt.Sprintf("ocr/%d/%d", row.page.Number, row.index)
			if p.unique {
				key = "ocr/unique/" + hit.Text
				if at, ok := groups[key]; ok {
					e := &p.entries[at]
					e.ocr = append(e.ocr, row)
					e.term.Count = len(e.ocr)
					e.label = fmt.Sprintf("OCR · %s (%d)", hit.Text, e.term.Count)
					continue
				}
				groups[key] = len(p.entries)
			}
			term := p.pendingTerm(key, textTerm{Word: hit.Text})
			term.Count = 1
			prefix := "OCR"
			if hit.VectorState == "review" {
				prefix += " · " + v.app.uiText("tx.ocrReview")
			}
			if hit.VectorState == "likely" {
				prefix += " · " + v.app.uiText("tx.ocrPaths")
			}
			label := fmt.Sprintf("%s · %d · %s", prefix, row.page.Position, hit.Text)
			if p.unique {
				label = fmt.Sprintf("%s · %s (1)", prefix, hit.Text)
			}
			p.entries = append(p.entries, panelEntry{term: term, ocr: []searchRow{row}, label: label})
		}
	}
	if p.sourceKind == 1 {
		return
	}
	if p.unique {
		count := len(p.terms)
		if p.selectedOnly {
			count = len(p.selectedIndices)
		}
		for i := 0; i < count; i++ {
			t := &p.terms[p.termIndex(i)]
			if at, ok := groups["ocr/unique/"+t.Word]; ok {
				e := &p.entries[at]
				if t.Black || t.replacing || t.marked {
					*e.term = *t
					t.Black, t.replacing, t.marked = false, false, false
				}
				e.nativeCount = t.Count
				e.term.Count = len(e.ocr) + t.Count
				e.label = fmt.Sprintf("%s · %s (%d)", v.app.uiText("tx.both"), t.Word, e.term.Count)
				continue
			}
			label := fmt.Sprintf("%s  (%d)", t.Word, t.Count)
			if p.cursor.word == t.Word && len(p.cursor.rows) > 0 {
				label = fmt.Sprintf("%s  (%d/%d)", t.Word, p.cursor.at+1, len(p.cursor.rows))
			}
			p.entries = append(p.entries, panelEntry{term: t, label: label, native: -1})
		}
	} else if p.matchesSearch(v) && v.searchIdentityCurrent() {
		for i, row := range v.search.rows {
			if p.pageOnly != 0 && row.page.Position != p.pageOnly {
				continue
			}
			h := row.page.Hits[row.index]
			key := fmt.Sprintf("text/%d/%d", row.page.Number, row.index)
			t := p.pendingTerm(key, textTerm{Word: p.queryText, Source: row.page.Number, Rects: h.Rects, Count: 1})
			p.entries = append(p.entries, panelEntry{term: t, label: fmt.Sprintf("%d · %s", row.page.Position, h.Text), native: i})
		}
	}
}
func (p *textToolsPanel) openEntry(a *app, e panelEntry, detail bool) {
	v := a.view
	if a.inlineDirty() {
		return
	}
	if len(e.ocr) == 0 {
		if p.unique {
			p.nextOccurrence(a, e.term.Word)
		} else {
			p.clearOccurrence(v)
			v.jumpToSearch(e.native)
		}
		return
	}
	if e.nativeCount > 0 && !detail {
		r := p.cursor.rows
		if len(r) == 1 && slices.Contains(e.ocr, r[0]) {
			if r[0] == e.ocr[len(e.ocr)-1] {
				p.clearOccurrence(v)
				p.nextOccurrence(a, e.term.Word)
				return
			}
		} else if p.cursor.word != e.term.Word || len(r) == 0 || p.cursor.at+1 < len(r) {
			p.nextOccurrence(a, e.term.Word)
			return
		}
	}
	at := 0
	if len(p.cursor.rows) == 1 {
		if i := slices.Index(e.ocr, p.cursor.rows[0]); i >= 0 {
			at = i
			if !detail {
				at = (i + 1) % len(e.ocr)
			}
		}
	}
	row := e.ocr[at]
	hit := &row.page.Hits[row.index]
	if len(hit.Rects) == 0 {
		return
	}
	p.clearOccurrence(v)
	p.cursor = termCursor{word: p.queryText, rows: []searchRow{row}, chosen: slices.Clone(hit.chosen)}
	p.showOccurrence(a)
	if detail {
		p.scan(a, request{Action: "ocr_crop", View: &viewRequest{Page: row.page.Number}, OCRCrop: &hit.Rects[0]})
		return
	}
	if hit.draft == nil && len(hit.VectorIDs) > 0 && len(hit.VectorIDs) == len(hit.VectorRects) {
		manual := p.cursor.chosen != nil
		if !manual {
			for range hit.VectorIDs {
				p.cursor.chosen = append(p.cursor.chosen, true)
			}
		}
		p.verifyOCR(a, manual)
	}
}

func (p *textToolsPanel) applyBatch(a *app) {
	v := a.view
	if p.mode != 2 || p.missingCount > 0 || p.ocr.done != nil {
		return
	}
	if a.inlineDirty() {
		notice(a.window, a.uiText("win32.swap.dirty"), 0x30)
		return
	}
	req := v.request("text_batch")
	req.TermOrder = p.searchOrder(v)
	whole := comboIndex(p.whole) == 1
	for _, e := range p.entries {
		t := *e.term
		if !t.Black && !t.replacing {
			continue
		}
		if len(e.ocr) == 0 || e.nativeCount > 0 {
			if e.nativeCount > 0 {
				t.Count = e.nativeCount
			}
			t.Whole = whole
			if t.Black && p.unique && !whole && !strings.EqualFold(t.Word, p.queryText) {
				t.Part = p.queryText
			}
			req.Terms = append(req.Terms, t)
		}
		for _, row := range e.ocr {
			hit := row.page.Hits[row.index]
			if len(hit.Rects) == 0 {
				return
			}
			item := ocrApplyItem{Source: row.page.Number, Draft: hit.draft, Black: t.Black, Value: t.Value}
			item.Text, item.Rect, item.Manual = hit.Text, hit.Rects[0], hit.chosen != nil
			if t.Black && !whole && !strings.EqualFold(hit.Text, p.queryText) && !item.Manual && item.Draft == nil {
				a.reportStatus(a.uiText("tx.partialOCR"))
				return
			}
			if item.Draft == nil {
				if len(hit.VectorIDs) == 0 {
					item.Draft = &item.Rect
				} else {
					for i, id := range hit.VectorIDs {
						if item.Manual && (i >= len(hit.chosen) || !hit.chosen[i]) {
							continue
						}
						for j, other := range row.page.Hits {
							if j != row.index && slices.Contains(other.VectorIDs, id) {
								a.reportStatus(a.uiText("tx.ocrShared"))
								return
							}
						}
						item.IDs = append(item.IDs, id)
						item.Rects = append(item.Rects, hit.VectorRects[i])
					}
				}
			}
			req.OCRItems = append(req.OCRItems, item)
		}
	}
	if len(req.Terms)+len(req.OCRItems) == 0 {
		return
	}
	p.stop()
	p.clearOccurrence(v)
	p.clearCollision(a)
	a.runDocumentDraft(req, a.uiText("tx.running"), a.textTool.report)
}
