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
	wmOCRIndex  = 0x83a6
	txRow       = 19620
	wmTextPanel = 0x83a5
)

type textTerm struct {
	Word      string `json:"word"`
	Count     int    `json:"count"`
	Black     bool   `json:"black,omitempty"`
	Value     string `json:"value,omitempty"`
	replacing bool
}
type fontChange struct{ original, current, backup string }
type spacingPlan struct {
	SizeDelta   float64 `json:"sizeDelta,omitempty"`
	MatchHeight bool    `json:"matchHeight,omitempty"`
	priority    string
	recent      fontIdentity
	Auto        bool    `json:"auto"`
	Tracking    float64 `json:"tracking"`
	Fit         bool    `json:"fit"`
}
type textToolsRow struct {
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
    refining bool
    chosen []bool
    check *ocrCheckResult
	word string
	rows []searchRow
	at   int
}

type textToolsPanel struct {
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
	rows                                             [7]textToolsRow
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
	p.query = a.edit(16, 54, 298, false)
	a.bindUIHelp(p.query, "tx.hint")
	p.find = a.uiButton("tx.search", txFind, 16, 90, 298, 0)
	p.ocr.button = a.uiButton("tx.ocr", txOCR, 116, 90, 96, 0)
	p.ocr.allButton = a.uiButton("tx.ocrAll", txOCRAll, 218, 90, 96, 0)
	a.bindUIHelp(p.ocr.allButton, "tx.ocrAllHelp")
	a.bindUIHelp(p.ocr.button, "tx.ocrHelp")
	p.filter = a.uiButton("tx.selectedOnly", txSelectedOnly, 168, 90, 146, 0)
	p.all = a.uiButton("tx.all", txAll, 16, 128, 146, 0)
	p.distinct = a.uiButton("tx.unique", txUnique, 168, 128, 146, 0)
	p.status = a.label("", 16, 166, 298, false)
	p.jump = a.button("", txCollision, 16, 166, 298, 0)
	for i := range p.rows {
		r := &p.rows[i]
		y := 204 + 76*i
		id := txRow + i*4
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
	p.missing = a.button("", txMissing, 16, 856, 298, 0)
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
	p.apply = a.uiButton("tx.apply", txApply, 16, 818, 298, 0)
}
func (p *textToolsPanel) listControl(h uintptr) bool {
	for _, r := range p.rows {
		if h != 0 && (h == r.label || h == r.restore || h == r.value || h == r.black || h == r.replace) {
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
	case p.erase, p.query, p.find, p.all, p.distinct:
		return p.mode == 2
	case p.ocr.button, p.ocr.allButton:
		return p.mode == 2 && !p.unique
	case p.jump:
		return p.mode == 2 && p.unique && p.collision != nil
	case p.status:
		return p.mode != 0 && (!p.unique || p.collision == nil)
	case p.heading:
		return p.mode == 1
	case p.missing:
		return p.mode == 2 && p.unique && p.missingCount > 0
	case p.filter, p.apply:
		return p.mode == 2 && p.unique
	}
	if slices.Contains(p.summaryLabels[:], h) || slices.Contains(p.summaryCounts[:], h) {
		return p.mode == 2 && p.unique
	}
	for _, r := range p.rows {
		switch h {
		case r.label:
			return p.mode != 0 && r.state != 0
		case r.restore:
			return p.mode == 1 && r.state == 4
		case r.black:
			return (p.mode == 1 || p.mode == 2 && (p.unique || r.state==5)) && r.state != 0
		case r.replace:
			return p.mode == 2 && (p.unique || r.state==5 || r.state==6) && r.state != 0
		case r.value:
			return p.mode == 2 && p.unique && r.state == 3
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
	if p.tab == a.activeTab && p.generation == v.generation && path == p.path && order == p.order {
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
	run:=runOperationContext
 if req.OCRVerify!=nil {run=runOCRVerification}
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
	if req.OCRCrop!=nil {
 if !p.matchesOCRSource(a.view){return}
 p.render(a)
 if res.Status!="ok" || res.View==nil || res.View.OCRCrop==nil {a.reportStatus(res.Message);return}
 p.openOCRDetail(a,res.View.OCRCrop)
 return
 }
 if req.OCRVerify!=nil {
 if !p.matchesOCRSource(a.view) || p.cursor.at>=len(p.cursor.rows) || p.cursor.rows[p.cursor.at].page.Number!=req.View.Page{return}
 result:=&ocrCheckResult{Message:res.Message}
 if res.Status=="ok" && res.View!=nil && res.View.OCRCheck!=nil {result=res.View.OCRCheck}
 if result.Message=="" {result.Message=a.uiText("tx.ocrFailed")}
 p.finishOCRCheck(a,result)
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
			if page.Position < 1 || page.Position > len(a.view.order) || a.view.order[page.Position-1] != page.Number {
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
	return p.started && v.search.query == strings.Join(strings.Fields(p.queryText), " ")
}

// Changing the result view keeps the draft and the page in each list.
func (p *textToolsPanel) showResults(a *app) {
	if !p.started {
		if !p.unique && a.view.search.query != "" {
			a.view.queueSearch("")
		}
		return
	}
	if p.unique {
		if p.termsReady || p.done != nil {
			return
		}
		p.scan(a, request{Action: "text_terms", TermQuery: p.queryText, TermOrder: slices.Clone(a.view.order)})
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
		if p.unique && h == r.value && r.state == 3 {
			index := p.termIndex(p.offset + i)
			if index < 0 || index >= len(p.terms) {
				return true
			}
			if p.collision != nil && p.terms[index].Word == p.collision.Word {
				p.clearCollision(a)
				setText(a.textTool.report, "")
				a.layoutPanel()
			}
			p.terms[index].Value = getText(h)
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
	for i, t := range p.terms {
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
	setEnabled(p.apply, p.missingCount == 0 && replacements+redactions > 0)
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
	s := &a.view.search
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
	} else if p.matchesSearch(a.view) && a.view.searchIdentityCurrent() {
		count = len(s.rows)
	}
	if p.mode == 2 && !p.unique {
		o := &p.ocr
		o.filter(p.queryText, p.started)
		count += len(o.rows)
		single, all := a.uiText("tx.ocr"), a.uiText("tx.ocrAll")
		if o.done != nil {
			if o.all {
				all = a.uiText("tx.ocrStop")
			} else {
				single = a.uiText("tx.ocrStop")
			}
		} else if o.position > 0 && !o.all {
			single = fmt.Sprintf("OCR · %d", o.position)
		}
		setText(o.button, single)
		setText(o.allButton, all)
		invalidate(o.button)
		invalidate(o.allButton)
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
		if o := &p.ocr; p.mode == 2 && !p.unique && o.all {
			msg = fmt.Sprintf("OCR %d/%d · %s", len(o.pages), len(a.view.order), msg)
		}
		if !p.unique && p.mode==2 && p.cursor.check!=nil {
 msg=p.cursor.check.Message
 if p.cursor.refining {msg=fmt.Sprintf("%d/%d · %s",p.cursor.count(),len(p.cursor.chosen),msg)}
 }
 setText(p.status, msg)
 a.setTooltip(p.status,msg)
	}
	for i := range p.rows {
		r := &p.rows[i]
		r.state = 0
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
		} else if p.unique {
			setText(r.black, "█")
			a.setTooltip(r.black, a.uiText("tx.black"))
			t := p.terms[p.termIndex(j)]
			label = fmt.Sprintf("%s  (%d)", t.Word, t.Count)
			if p.cursor.word == t.Word && len(p.cursor.rows) > 0 {
				label = fmt.Sprintf("%s  (%d/%d)", t.Word, p.cursor.at+1, len(p.cursor.rows))
			}
			if t.Black {
				r.state = 2
			} else if t.replacing {
				r.state = 3
			}
			if getText(r.value) != t.Value {
				setText(r.value, t.Value)
			}
			a.setTooltip(r.label, label+" · "+a.uiText("tx.nextTerm"))
		} else if j < len(p.ocr.rows) {
			row := p.ocr.rows[j]
			hit := row.page.Hits[row.index]
			prefix, help := "OCR", a.uiText("tx.ocrWordHelp")
 r.state=6
 setText(r.replace,"⊕")
 a.setTooltip(r.replace,a.uiText("tx.ocrZoom"))
 if hit.draft!=nil {prefix="OCR ▣";help=a.uiText("tx.ocrDraft")}
 if len(hit.VectorIDs)>0 && len(hit.VectorIDs)==len(hit.VectorRects) {
 r.state=5
 icon:="✎"
 if p.cursor.refining && len(p.cursor.rows)>0 && p.cursor.rows[0]==row {icon="✓"}
 setText(r.black,icon)
 a.setTooltip(r.black,a.uiText("tx.ocrRefine"))
 }
			switch hit.VectorState {
			case "likely":
				prefix += " · " + a.uiText("tx.ocrPaths")
				help = a.uiText("tx.ocrPathsHelp")
			case "review":
				prefix += " · " + a.uiText("tx.ocrReview")
				help = a.uiText("tx.ocrReviewHelp")
			}
			label = fmt.Sprintf("%s · %d · %s", prefix, row.page.Position, hit.Text)
			a.setTooltip(r.label, label+" · "+help)
		} else {
			hit := s.rows[j-len(p.ocr.rows)]
			label = fmt.Sprintf("%d · %s", hit.page.Position, hit.page.Hits[hit.index].Text)
			a.setTooltip(r.label, label)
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
	if id < txType || id > txOCRAll && (id < txRow || id >= txRow+4*len(p.rows)) || a.detailsTab() != idTextTab {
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
		if p.mode == 2 && p.unique && p.termsReady && p.missingCount > 0 {
			p.focusReplacement(a, p.firstMissing)
		}
		return true
	case txCollision:
		a.jumpToTermCollision()
		return true
	case txFind:
		p.started = p.queryText != ""
		p.showResults(a)
	case txAll, txUnique:
		unique := id == txUnique
		if unique == p.unique {
			return true
		}
		p.stop()
		p.clearOccurrence(v)
		p.ocr.stop()
		p.unique = unique
		p.offset, p.otherOffset = p.otherOffset, p.offset
		if p.collision != nil {
			p.collision.shown = false
		}
		p.showResults(a)
		v.invalidateCanvas()
	case txApply:
		if p.mode != 2 || !p.unique || !p.termsReady || p.missingCount > 0 {
			return true
		}
		p.stop()
		p.clearOccurrence(v)
		p.clearCollision(a)
		p.render(a)
		a.layoutPanel()
		var items []textTerm
		for _, t := range p.terms {
			if t.Black || t.replacing {
				items = append(items, t)
			}
		}
		if a.inlineDirty() {
			notice(a.window, a.uiText("win32.swap.dirty"), 0x30)
			return true
		}
		if len(items) > 0 && p.unique {
			req := v.request("text_batch")
			req.Terms = items
			req.TermOrder = slices.Clone(v.order)
			a.runDocumentDraft(req, a.uiText("tx.running"), a.textTool.report)
		}
		return true
	default:
		i, op := (id-txRow)/4, (id-txRow)%4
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
		if !p.unique {
 if op==1 && p.cursor.refining && j>=0 && j<len(p.ocr.rows) && p.cursor.rows[0]==p.ocr.rows[j] {
 p.cursor.refining=false
 a.cancelCanvasSelections()
 p.render(a)
 v.invalidateCanvas()
 return true
 }
 if a.inlineDirty(){return true}
 if op==2 && j>=0 && j<len(p.ocr.rows) {
 row:=p.ocr.rows[j]
 if len(p.cursor.rows)!=1 || p.cursor.rows[0]!=row {
 p.clearOccurrence(v)
 p.cursor=termCursor{word:p.queryText,rows:[]searchRow{row}}
 }
 p.showOccurrence(a)
 hit:=row.page.Hits[row.index]
 if len(hit.Rects)>0 {p.scan(a,request{Action:"ocr_crop",View:&viewRequest{Page:row.page.Number},OCRCrop:&hit.Rects[0]})}
 return true
 }
 p.clearOccurrence(v)
 if j >= 0 && j < len(p.ocr.rows) {
				p.cursor = termCursor{word: p.queryText, rows: []searchRow{p.ocr.rows[j]}}
				p.showOccurrence(a)
 hit:=p.ocr.rows[j].page.Hits[p.ocr.rows[j].index]
 if len(hit.VectorIDs)>0 && len(hit.VectorIDs)==len(hit.VectorRects) {
 p.cursor.chosen=make([]bool,len(hit.VectorIDs))
 for i:=range p.cursor.chosen {p.cursor.chosen[i]=true}
 if op==1 {
 p.cursor.refining=true
 a.textCommand(idTextSelectRectangle,0)
 a.reportStatus(a.uiText("tx.ocrRefine"))
 }
 p.verifyOCR(a,false)
 }
 } else if p.matchesSearch(v) {
				v.jumpToSearch(j - len(p.ocr.rows))
			}
			return true
		}
		j = p.termIndex(j)
		if j < 0 || j >= len(p.terms) {
			return true
		}
		t := &p.terms[j]
		if op == 0 {
			p.nextOccurrence(a, t.Word)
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
		if t.Word == c.Word && t.replacing && t.Value == c.Value {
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
	index = p.termPosition(index)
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
	p.focusReplacement(a, i)
}

func (p *textToolsPanel) focusReplacement(a *app, i int) {
	if i < 0 || i >= len(p.terms) || !p.terms[i].replacing {
		return
	}
	i = p.termPosition(i)
	if i < 0 {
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
 if (p.request.OCRVerify!=nil||p.request.OCRCrop!=nil) && p.done!=nil {p.stop()}
 if p.cursor.refining {v.app.cancelCanvasSelections()}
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
	if p.unique || len(p.ocr.pages) == 0 || p.cursor.at >= len(p.cursor.rows) {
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
 if len(p.cursor.chosen)==len(boxes) {
 var filtered []searchRect
 for i,on:=range p.cursor.chosen {if on {filtered=append(filtered,boxes[i])}}
 boxes=filtered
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
	if v == nil || p.tab != a.activeTab || p.generation != v.generation || p.mode != 2 || p.unique || pos < 1 || pos > len(v.order) || p.order != fmt.Sprint(v.order) {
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
 Rect searchRect `json:"rect"`
 IDs []string `json:"ids"`
 Rects []searchRect `json:"rects"`
 Text string `json:"text"`
 Manual bool `json:"manual"`
}
type ocrCheckResult struct {
 OK bool
 Message string
 Changes []searchRect
}
var runOCRVerification=runOperationContext

func (c *termCursor) count() int {
 n:=0
 for _,on:=range c.chosen {if on {n++}}
 return n
}
func(p *textToolsPanel) matchesOCRSource(v *documentView)bool{
 if v==nil || p.mode!=2 || p.unique || p.tab!=v.app.activeTab || p.generation!=v.generation || len(p.ocr.pages)==0 || len(p.cursor.rows)!=1 || v.app.readOnly || v.app.busy || v.app.detailsTab()!=idTextTab{return false}
 path,_:=v.readSource()
 return p.path==path && p.order==fmt.Sprint(v.order) && v.sourceUnchanged()
}
func(p *textToolsPanel) finishOCRCheck(a *app,r *ocrCheckResult){
 p.cursor.check=r
 p.render(a)
 a.layoutPanel()
 a.reportStatus(r.Message)
 a.view.invalidateCanvas()
}
func(p *textToolsPanel) verifyOCR(a *app,manual bool){
 p.stop()
 p.cursor.check=nil
 a.view.invalidateCanvas()
 if !p.matchesOCRSource(a.view){return}
 row:=p.cursor.rows[0]
 hit:=row.page.Hits[row.index]
 if len(hit.Rects)==0 || len(hit.VectorIDs)!=len(p.cursor.chosen) {return}
 body:=&ocrVerifyRequest{Rect:hit.Rects[0],Text:hit.Text,Manual:manual}
 for i,on:=range p.cursor.chosen {
 if !on {continue}
 id:=hit.VectorIDs[i]
 for j,other:=range row.page.Hits {
 if j!=row.index && slices.Contains(other.VectorIDs,id){
 p.finishOCRCheck(a,&ocrCheckResult{Message:a.uiText("tx.ocrShared")})
 return
 }
 }
 body.IDs=append(body.IDs,id)
 body.Rects=append(body.Rects,hit.VectorRects[i])
 }
 if len(body.IDs)==0 {p.finishOCRCheck(a,&ocrCheckResult{Message:a.uiText("tx.ocrNone")});return}
 p.scan(a,request{Action:"ocr_verify",View:&viewRequest{Page:row.page.Number},OCRVerify:body})
 p.render(a)
 a.layoutPanel()
}
func(v *documentView) refiningOCR()bool{
 a:=v.app
 return !v.secondary && a.mode==idTextTab && !a.readOnly && a.textTool.tools.cursor.refining && (a.textTool.mode==textRectangle || polygonSelectionMode(a.textTool.mode))
}
func(v *documentView) refineOCR(pick textSelection){
 p:=&v.app.textTool.tools
 if !p.matchesOCRSource(v)||pick.generation!=v.generation{return}
 row:=p.cursor.rows[0]
 if pick.source!=row.page.Number || pick.source<1 || pick.source>len(v.rotations){return}
 geom:=termCollision{Source:pick.source,Boxes:row.page.Boxes,Rotation:row.page.Rotation}
 boxes:=make([]searchRect,len(p.cursor.chosen))
 for i,r:=range row.page.Hits[row.index].VectorRects{
 geom.Bounds=r
 boxes[i],_=geom.display(v)
 }
 if chooseOCRPaths(p.cursor.chosen,boxes,pick){p.verifyOCR(v.app,true)}
}
func chooseOCRPaths(chosen []bool,boxes []searchRect,pick textSelection)bool{
 if len(chosen)!=len(boxes){return false}
 pointIndex:=-1
 if !pick.region(){pointIndex=textHit(boxes,pick.point,pick.tolerance);if pointIndex<0{return false}}
 any:=false
 for i,b:=range boxes {
 match:=i==pointIndex
 if pick.region() && b[2]>b[0] && b[3]>b[1] {
 switch {
 case pick.mode==textCrossing: match=polylineTouchesRect(pick.polygon,b)
 case pick.crossing(): match=polygonTouchesRect(pick.polygon,b)
 default: match=polygonContainsRect(pick.polygon,b)
 }
 }
 if match {any=true}
 switch pick.change {
 case toggleSelection: chosen[i]=chosen[i]!=match
 case addSelection: chosen[i]=chosen[i]||match
 case subtractSelection: chosen[i]=chosen[i]&&!match
 default:chosen[i]=match
 }
 }
 return any||pick.change==replaceSelection
}
