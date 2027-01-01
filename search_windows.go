package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"syscall"
	"unsafe"
)

const (
	idSearchTab = 260 + iota
	idSearchRun
	idSearchClear
	idSearchPrevious
	idSearchNext
	idSearchList
	idToggleSearchResults
	idCloseSearchResults
)

const wmSearchUpdate = 0x8004

const (
	uiResults      uiMessage = "ui.vysledky.83e98906cc"
	uiSearchPrompt uiMessage = "ui.zadejte.hledany.vyraz.ac8cfc6638"
)

type searchRequest struct {
	Input    string `json:"input"`
	Password string `json:"pdf_password,omitempty"`
	Query    string `json:"query"`
	Order    []int  `json:"order"`
}

type searchHit struct {
    draft *searchRect
    VectorState string `json:"vector_state,omitempty"`
    VectorRects []searchRect `json:"vector_rects,omitempty"`
    VectorIDs []string `json:"vector_ids,omitempty"`
	Text  string       `json:"text"`
	Rects []searchRect `json:"rects"`
}

type searchPage struct {
	Number, Position, Rotation int
	Boxes                      map[string]searchRect
	Hits                       []searchHit
}

type searchUpdate struct {
	Status, Message string
	Scanned, Total  int
	Page            *searchPage
}

type searchRow struct {
	page  *searchPage
	index int
}

type searchTask struct {
	context.Context
	cancel context.CancelFunc
	done   chan struct{}
	identity *parkedSearch
}

// Completed search results belong to a document tab, not a native reader.
type parkedSearch struct {
	path, query string
	info os.FileInfo
	order []int
	rotations []int
	pages map[int]*searchPage
	rows []searchRow
	selected, total int
}

type searchPanel struct {
	input, start, clear, previous, next, status uintptr
	heading, close, term, resultStatus, list    uintptr
	resultPrevious, resultNext, resultHelp      uintptr
	events                                      chan searchUpdate
	task                                        *searchTask
	query, pending                              string
	widest                                      int
	completed *parkedSearch
	selectedRow int
	selectedValid bool
	total int
	pages                                       map[int]*searchPage
	rows                                        []searchRow
}

func (v *documentView) buildSearchPanel() {
	a, p := v.app, &v.search
	p.events = make(chan searchUpdate, 8)
	a.beginPropertySection(uiDocumentText, 15, uiDocumentTextHelp)
	p.input = a.edit(16, 41, 298, false)
	sendMessage.Call(p.input, 0x00c5, 256, 0) // EM_LIMITTEXT
	a.bindUICue(p.input, uiSearchPrompt)
	a.bindUIHelp(p.input, uiDocumentTextHelp)
	p.start = a.uiTextIconButton(uiSearch, idSearchRun, 16, 79, 34)
	a.primaryButtons[p.start] = true
	p.clear = a.uiTextIconButton(uiClear, idSearchClear, 56, 79, 34)
	p.previous = a.uiTextIconButton(uiPreviousMatch, idSearchPrevious, 104, 79, 34)
	p.next = a.uiTextIconButton(uiNextMatch, idSearchNext, 144, 79, 34)
	a.bindUILabel(p.clear, uiIconSearchClear)
	a.bindUIHelp(p.clear, uiIconSearchClear)
	a.addPropertyIconHelpRow(117, uiIconHelpSearchDefault, []propertyIconHelpItem{
		{p.start, "i-search", uiIconHelpSearchRun},
		{p.clear, "i-delete", uiIconHelpSearchClear},
		{p.previous, "i-page_previous", uiIconHelpSearchPrevious},
		{p.next, "i-page_next", uiIconHelpSearchNext},
	})
	p.status = a.readout(16, 171, 298, 52)
}

func (v *documentView) buildSearchResults() {
	a, p := v.app, &v.search
	p.heading = a.uiLabel(uiSearchResults, 0, 0, 1, true)
	a.panelLabels[p.heading] = true
	p.close = a.button("×", idCloseSearchResults, 0, 0, 1, 0)
	a.panelButtons[p.close] = true
	a.bindUIHelp(p.close, uiClose)
	// Reuse existing command IDs; both panels navigate the same results.
	p.resultPrevious=a.shellButton(uiPreviousMatch,idSearchPrevious,34,0)
	p.resultNext=a.shellButton(uiNextMatch,idSearchNext,34,0)
	p.resultHelp=a.addAuxiliaryIconHelpRow(uiIconHelpResultsDefault,[]propertyIconHelpItem{
		{p.resultPrevious,"i-page_previous",uiIconHelpSearchPrevious},
		{p.resultNext,"i-page_next",uiIconHelpSearchNext},
	})
	p.term = a.readout(0, 0, 1, 1)
	p.resultStatus = a.readout(0, 0, 1, 1)
	const listStyle = 0x0001 | 0x0010 | 0x0040 | 0x0100
	p.list = a.add("LISTBOX", "", idSearchList, 0, 0, 1, 1, wsTabstop|listStyle, 0, a.normalFont)
	a.bindUILabel(p.list, uiSearchResults)
	a.setTooltip(p.list,a.uiText(uiSearchResults))
	sendMessage.Call(p.list, 0x01a0, 0, uintptr(a.scale(26))) // LB_SETITEMHEIGHT
	a.addScrollPane(p.list, a.scale(26), true)
	a.setUIMessage(p.term, uiSearchPrompt)
}

func (v *documentView) preferredSearchWidth() int {
	return v.app.scale(rightAuxiliaryPanelWidth)
}

func (v *documentView) layoutSearchResults() {
	if v.secondary {return}
	a, p := v.app, &v.search
	area := a.rightAuxArea
	width, height := int(area.right-area.left), int(area.bottom-area.top)
	show := width > 0 && a.visibleRightAuxiliary() == auxiliaryResults
	term, status, list := a.scrollPanes[p.term], a.scrollPanes[p.resultStatus], a.scrollPanes[p.list]
	if !show {
		term.arrange(rect{}, false)
		status.arrange(rect{}, false)
		list.arrange(rect{}, false)
		showControl(a.searchSidebar, false)
		return
	}
	place(a.searchSidebar, int(area.left), int(area.top), width, height)
	d := a.scale
	margin := min(d(12), width/10)
	available := width - 2*margin
	heading:=uiSearchResults
	if a.captionWidth(a.uiText(heading),a.labelFont)>max(0,available-d(34)) { heading=uiResults }
	setText(p.heading,a.uiText(heading))
	a.setTooltip(p.heading,a.uiText(uiSearchResults))
	place(p.heading, margin, d(8), max(1,available-d(34)), d(22))
	place(p.close, width-margin-d(26), d(6), d(26), d(24))
	left, right := int32(margin), int32(width-margin)
	// Clip each readout to the available client area, without changing
	// the result list or its selection when the window is resized.
	bottom:=max(0,height-margin)
	band:=func(top,end int) rect {
		return rect{left,int32(min(top,bottom)),right,int32(min(end,bottom))}
	}
	term.arrange(band(d(37),d(82)),bottom>d(37))
	status.arrange(band(d(86),d(133)),p.query!="" && bottom>d(86))
	listTop:=d(137)
	// Keep the results themselves accessible in a short/narrow window.
	navigation:=len(p.rows)>0 && available>=d(74) && bottom>=d(251)
	for _,handle:=range []uintptr{p.resultPrevious,p.resultNext,p.resultHelp} { showControl(handle,navigation) }
	if navigation {
		place(p.resultPrevious,margin,d(137),d(34),d(32))
		place(p.resultNext,margin+d(40),d(137),d(34),d(32))
		place(p.resultHelp,margin,d(173),available,d(48))
		listTop=d(225)
	}
	list.arrange(band(listTop,bottom),len(p.rows)>0 && bottom>listTop)
	showControl(a.searchSidebar, true)
	a.refreshPropertyIconHelp()
	user32.NewProc("RedrawWindow").Call(a.searchSidebar, 0, 0, 0x0085) // RDW_INVALIDATE | RDW_ERASE | RDW_ALLCHILDREN
}

func (a *app) syncSearchAuxiliary() {
	// Dual local search inputs do not automatically replace an explicitly
	// selected shared panel. Single-view search snapshots remain separate.
	if a.comparison.tabs[0]!=nil {return}
	a.rightAux.syncSearch(a.mode == idSearchTab && a.view.ready(), &a.rightDock)
}

func (v *documentView) setSearchStatus(key uiMessage, args ...any) {
	for _, handle := range [...]uintptr{v.search.status, v.search.resultStatus} {
		if handle==0 {continue}
		if key == "" {
			setText(handle, "")
		} else {
			v.app.setUIMessage(handle, key, args...)
		}
		v.app.scrollPanes[handle].reflow()
	}
}

func (a *app) localizeHeaderSearch() {
	handle := a.commandBar.searchEdit
	if handle == 0 {
		return
	}
	cue := a.uiText(uiMessage("ui.najit.v.pdf.b75578bbb9"))
	sendMessage.Call(handle, 0x1501, 0, uintptr(unsafe.Pointer(wideString(cue)))) // EM_SETCUEBANNER
	a.setTooltip(handle, a.uiText(uiFind)+" (Ctrl+F)")
}

// The two fields represent one query. Guard synchronous EN_CHANGE notifications
// during programmatic changes, including tab restore and document reset.
func (v *documentView) setSearchInputs(query string) {
	a := v.app
	old := a.commandBar.searchSync
	a.commandBar.searchSync = true
	defer func() { a.commandBar.searchSync = old }()
	handles := []uintptr{v.search.input}
	if !v.secondary {
		handles = append(handles, a.commandBar.searchEdit)
	}
	// Only synchronize a live reader's own document. During reset the
	// outgoing tab has already been parked, so do not mutate its raw query here.
	for _, handle := range handles {
		if handle != 0 && getText(handle) != query {
			setText(handle, query)
		}
	}
}

func (a *app) searchInputChanged(handle uintptr) bool {
	if a.comparisonSearchChanged(handle) {return true}
	if a.view == nil || handle == 0 ||
		(handle != a.commandBar.searchEdit && handle != a.view.search.input) {
		return false
	}
	if a.commandBar.searchSync || !a.view.ready() || a.busy {
		return true
	}
	query := getText(handle)
	tab := a.activeTab
	run := func() {
		if a.activeTab != tab || !a.view.ready() || a.busy || getText(handle) != query {
			return
		}
		if a.mode != idSearchTab || a.docksTemporarilyCollapsed {
			a.activate(idSearchTab)
		}
		if a.mode != idSearchTab {
			return
		}
		tab.query=query
		for i,t:=range a.comparison.tabs {if t==tab {a.syncComparisonSearchInput(i,query)}}
		a.view.setSearchInputs(query)
		// Avoid relaunching the worker for whitespace-only formatting changes.
		if strings.Join(strings.Fields(query), " ") != a.view.search.query || (a.view.search.completed==nil && a.view.search.task==nil && a.view.search.pending=="") {
			a.view.queueSearch(query)
		}
	}
	if !a.saveInlineBefore(run) {
		run()
	}
	return true
}

func (a *app) showSearch() {
	a.showSearchFrom(toolInternal)
}

func (a *app) showSearchFrom(source toolActivationSource) {
	if a.saveInlineBeforeToolChange(func(){a.showSearchFrom(source)}) {
		return
	}
	if !a.view.ready() {
		return
	}
	if a.full {
		a.toggleFullscreen()
	}
 if a.comparisonVisible() && !a.busy {
  for i,t:=range a.comparison.tabs {if t==a.activeTab {h:=a.comparison.panes[i].searchInput;if visible,_,_:=user32.NewProc("IsWindowVisible").Call(h);visible!=0 {setFocus.Call(h);sendMessage.Call(h,0x00b1,0,^uintptr(0));return}}}
 }
	// A second Ctrl+F returns to the query without reopening a manually closed Results panel.
	if !a.comparisonVisible() && a.mode == idSearchTab && !a.rightDock.showsPrimary() {
		a.rightDock.revealPrimary()
	}
	a.activateFrom(idSearchTab,source)
	if a.comparisonVisible() && !a.effectiveRightDock().showsPrimary() {a.comparison.right.reveal(auxiliaryProperties);a.layout()}
	input := a.view.search.input
	if visible, _, _ := user32.NewProc("IsWindowVisible").Call(a.commandBar.searchEdit); visible != 0 && !a.busy {
		input = a.commandBar.searchEdit
	} else {
		a.revealPropertyControl(input)
	}
	setFocus.Call(input)
	sendMessage.Call(input, 0x00b1, 0, ^uintptr(0)) // EM_SETSEL
	if input == a.view.search.input {
		a.revealFocusedControl()
	}
}

func (v *documentView) updateSearchActions() {
	if v.secondary {return}
	p := &v.search
	setEnabled(p.start, v.ready() && !v.app.busy)
	setEnabled(p.input, v.ready() && !v.app.busy)
	if !v.secondary && v.app.commandBar.searchEdit != 0 {
		setEnabled(v.app.commandBar.searchEdit, v.ready() && !v.app.busy)
	}
	setEnabled(p.previous, len(p.rows) > 0)
	setEnabled(p.next, len(p.rows) > 0)
	if p.resultPrevious!=0 {
		setEnabled(p.resultPrevious,len(p.rows)>0)
		setEnabled(p.resultNext,len(p.rows)>0)
	}
}

func (v *documentView) clearSearchResults() {
	p := &v.search
	p.rows, p.pages = nil, nil
	p.completed = nil
	p.selectedValid=false
	p.total=0
	p.widest = 0
	if p.list!=0 {
		sendMessage.Call(p.list, 0x0184, 0, 0) // LB_RESETCONTENT
		v.app.scrollPanes[p.list].reflow()
		invalidate(p.list)
	}
	v.invalidateCanvas()
	v.updateSearchActions()
	v.app.updateComparisonNavigation()
}

func (v *documentView) cancelSearch() {
	p := &v.search
	p.pending = ""
	if p.task != nil {
		p.task.cancel()
		v.setSearchStatus(uiSearchStopped)
	}
}

func (v *documentView) resetSearch() {
	p := &v.search
	v.cancelSearch()
	p.query = ""
	v.setSearchInputs("")
	v.setSearchStatus("")
	if p.term!=0 {v.app.setUIMessage(p.term, uiSearchPrompt)}
	v.clearSearchResults()
	v.layoutSearchResults()
}

func (v *documentView) queueSearch(query string) {
	if !v.ready() || v.app.busy {
		return
	}
	tab:=v.app.activeTab
	if v.secondary {tab=v.app.comparison.tab}
	if tab!=nil {tab.query=query;for i,t:=range v.app.comparison.tabs {if t==tab {v.app.syncComparisonSearchInput(i,query)}}}
	v.setSearchInputs(query)
	query = strings.Join(strings.Fields(query), " ")
	if query == "" {
		v.resetSearch()
		return
	}
	p := &v.search
	v.cancelSearch()
	p.query, p.pending = query, query
	v.clearSearchResults()
	if p.term!=0 {setText(p.term, query);v.app.scrollPanes[p.term].reflow()}
	v.setSearchStatus(uiSearchingDocument)
	v.layoutSearchResults()
	v.launchSearch()
}

func (v *documentView) launchSearch() {
	p := &v.search
	if p.task != nil || p.pending == "" || !v.ready() || v.app.busy {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	path, original := v.readSource()
	task := &searchTask{Context:ctx, cancel:cancel, done:make(chan struct{}), identity:&parkedSearch{path:path,info:original,query:p.query,order:slices.Clone(v.order),rotations:slices.Clone(v.rotations)}}
	p.task, p.pending = task, ""
	req := searchRequest{path, v.password, p.query, slices.Clone(v.order)}
	owner, events := v.app.window, p.events
	var reader uintptr
	if v.secondary {reader=1}
	go func() {
		result := runPDFSearch(ctx, req, original, func(progress searchUpdate) {
			select {
			case events <- progress:
				postMessage.Call(owner, wmSearchUpdate, reader, 0)
			case <-ctx.Done():
			}
		})
		close(task.done)
		events <- result
		postMessage.Call(owner, wmSearchUpdate, reader, 0)
	}()
}

func runPDFSearch(ctx context.Context, req searchRequest, original os.FileInfo, report func(searchUpdate)) searchUpdate {
	failure := searchUpdate{Status: "error", Message: "Komunikace s vyhledáváním v PDF se nezdařila."}
	changed := searchUpdate{Status: "changed", Message: "Vstupní PDF se změnilo. Otevřete je znovu."}
	if !unchanged(req.Input, original) {
		return changed
	}
	cmd, err := newOperationCommand(ctx, "--search")
	if err != nil {
		failure.Message = err.Error()
		return failure
	}
	cmd.SysProcAttr.CreationFlags |= 0x00004000 // BELOW_NORMAL_PRIORITY_CLASS
	payload, err := json.Marshal(req)
	if err != nil {
		return failure
	}
	cmd.Stdin = bytes.NewReader(payload)
	stdout, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return failure
	}
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64<<10), 4<<20)
	result := failure
	for scanner.Scan() {
		var event searchUpdate
		if json.Unmarshal(scanner.Bytes(), &event) != nil {
			cmd.Process.Kill()
			break
		}
		if event.Status == "progress" {
			report(event)
		} else {
			result = event
		}
	}
	if scanner.Err() != nil {
		cmd.Process.Kill()
	}
	if cmd.Wait() != nil {
		return failure
	}
	if !unchanged(req.Input, original) {
		return changed
	}
	return result
}

func (v *documentView) receiveSearch(event searchUpdate) {
 if !v.secondary && v.app!=nil {defer func(){a:=v.app;p:=&a.textTool.tools;if a.detailsTab()==idTextTab && p.mode==2 && !p.unique {p.render(a);a.layoutPanel()}}()}
	p := &v.search
	if p.task==nil {return}
	if event.Status == "progress" {
		if p.task.Err() == nil && p.task.identity.query==p.query && v.validParkedSearch(p.task.identity) {
			if event.Page != nil {
				v.addSearchPage(event.Page)
			}
			p.total=event.Total
			v.setSearchStatus(uiSearchProgress, event.Scanned, len(v.order), event.Total)
			v.app.updateComparisonNavigation()
		}
		return
	}
	identity := p.task.identity
	cancelled := p.task.Err() != nil || identity.query!=p.query || !v.validParkedSearch(identity)
	p.task.cancel()
	p.task = nil
	if cancelled && p.pending=="" && p.query==identity.query && !v.validParkedSearch(identity) {v.clearSearchResults()}
	if !cancelled {
		switch event.Status {
		case "ok":
			p.total=event.Total
			identity.total=event.Total
			p.completed=identity
			switch {
			case event.Total == 0:
				v.setSearchStatus(uiNoSearchMatch)
			case event.Total > len(p.rows):
				v.setSearchStatus(uiSearchLimit, event.Total, len(p.rows))
			default:
				v.setSearchStatus(uiSearchCount, event.Total)
			}
		case "error", "changed":
			v.clearSearchResults()
			for _, handle := range [...]uintptr{p.status, p.resultStatus} {
				if handle==0 {continue}
				setText(handle, multiline(event.Message))
				v.app.scrollPanes[handle].reflow()
			}
		}
		if !v.secondary && p.widest == 0 && v.app.visibleRightAuxiliary() == auxiliaryResults {
			v.app.layout()
		}
	}
	v.launchSearch()
	v.app.updateComparisonNavigation()
	v.app.startOverwrite()
}

func (v *documentView) parkSearch(tab *documentTab) {
	p:=&v.search
	tab.parkedSearch=nil
	tab.restartSearch=p.query!="" && (p.pending!="" || p.task!=nil && p.task.Err()==nil)
	if p.completed==nil || p.task!=nil || p.pending!="" || !v.validParkedSearch(p.completed) {return}
	cache:=*p.completed
	cache.pages,cache.rows,cache.selected=p.pages,p.rows,p.selected()
	tab.parkedSearch=&cache
}

func (v *documentView) validParkedSearch(cache *parkedSearch) bool {
	if cache==nil || !v.ready() {return false}
	path,info:=v.readSource()
	return path==cache.path && info!=nil && cache.info!=nil && os.SameFile(info,cache.info) &&
		info.Size()==cache.info.Size() && info.ModTime().Equal(cache.info.ModTime()) &&
		v.sourceUnchanged() && slices.Equal(v.order,cache.order) && slices.Equal(v.rotations,cache.rotations)
}

func (v *documentView) restoreParkedSearch(tab *documentTab) {
	cache:=tab.parkedSearch
	tab.parkedSearch=nil
	restart:=tab.restartSearch
	tab.restartSearch=false
	if !v.validParkedSearch(cache) || strings.Join(strings.Fields(tab.query)," ")!=cache.query {
		if restart && v.ready() && strings.TrimSpace(tab.query)!="" {v.queueSearch(tab.query)}
		return
	}
	p:=&v.search
	p.query,p.pages,p.rows,p.completed=cache.query,cache.pages,cache.rows,cache
	p.total=cache.total
	p.selectedRow,p.selectedValid=cache.selected,cache.selected>=0 && cache.selected<len(p.rows)
	if v.secondary {return}
	setText(p.term,cache.query)
	v.app.scrollPanes[p.term].reflow()
	sendMessage.Call(p.list,0x000b,0,0)
	for _,row:=range p.rows {
		label:=fmt.Sprintf("%d · %s",row.page.Position,row.page.Hits[row.index].Text)
		sendMessage.Call(p.list,0x0180,0,uintptr(unsafe.Pointer(wideString(label))))
		p.widest=max(p.widest,min(v.app.scale(294),v.app.captionWidth(label,v.app.normalFont)))
	}
	if cache.selected>=0 && cache.selected<len(p.rows) {sendMessage.Call(p.list,0x0186,uintptr(cache.selected),0)}
	sendMessage.Call(p.list,0x000b,1,0)
	v.app.scrollPanes[p.list].reflow()
	invalidate(p.list)
	switch {
	case cache.total==0: v.setSearchStatus(uiNoSearchMatch)
	case cache.total>len(p.rows): v.setSearchStatus(uiSearchLimit,cache.total,len(p.rows))
	default: v.setSearchStatus(uiSearchCount,cache.total)
	}
	v.updateSearchActions()
}

func (v *documentView) addSearchPage(page *searchPage) {
	p := &v.search
	firstResult := len(p.rows) == 0
	if p.pages == nil {
		p.pages = make(map[int]*searchPage)
	}
	current := p.pages[page.Number]
	if current == nil {
		current = &searchPage{Number: page.Number, Position: page.Position, Rotation: page.Rotation, Boxes: page.Boxes}
		p.pages[page.Number] = current
	}
	first := len(current.Hits)
	current.Hits = append(current.Hits, page.Hits...)
	if v.secondary {
		for index:=range page.Hits {p.rows=append(p.rows,searchRow{current,first+index})}
		v.invalidateCanvas()
		return
	}
	sendMessage.Call(p.list, 0x000b, 0, 0) // WM_SETREDRAW
	for index, hit := range page.Hits {
		p.rows = append(p.rows, searchRow{current, first + index})
		label := fmt.Sprintf("%d · %s", page.Position, hit.Text)
		if p.widest < v.app.scale(294) {
			p.widest = max(p.widest, min(v.app.scale(294), v.app.captionWidth(label, v.app.normalFont)))
		}
		sendMessage.Call(p.list, 0x0180, 0, uintptr(unsafe.Pointer(wideString(label)))) // LB_ADDSTRING
	}
	sendMessage.Call(p.list, 0x000b, 1, 0)
	pane := v.app.scrollPanes[p.list]
	if !pane.shown {
		showControl(p.list, false)
	}
	pane.reflow()
	invalidate(p.list)
	v.updateSearchActions()
	if v.app.visibleRightAuxiliary() == auxiliaryResults && firstResult {
		v.app.layout()
	}
	if firstResult && v.app.mode == idSearchTab {
		v.jumpToSearch(0)
	} else {
		v.invalidateCanvas()
	}
}

func (p *searchPanel) selected() int {
	if p.list==0 {if p.selectedValid && p.selectedRow>=0 && p.selectedRow<len(p.rows) {return p.selectedRow};return -1}
	index, _, _ := sendMessage.Call(p.list, 0x0188, 0, 0) // LB_GETCURSEL
	if index >= uintptr(len(p.rows)) {
		return -1
	}
	return int(index)
}

func (v *documentView) jumpToSearch(row int) {
	p := &v.search
	if !v.ready() || !v.searchIdentityCurrent() || row < 0 || row >= len(p.rows) {
		return
	}
	item := p.rows[row]
	position := item.page.Position - 1
	if position < 0 || position >= len(v.order) || v.order[position] != item.page.Number {
		return
	}
	if v.app.busy {return}
	if !v.secondary {
		tab:=v.app.activeTab
		if v.app.saveInlineBefore(func(){
			if v.app.activeTab==tab && row<len(p.rows) && p.rows[row]==item {v.jumpToSearch(row)}
		}) {return}
	}
	p.selectedRow,p.selectedValid=row,true
	if p.list!=0 {sendMessage.Call(p.list, 0x0186, uintptr(row), 0)} // LB_SETCURSEL
	box := item.page.Boxes[v.box()]
	angle := item.page.Rotation + v.rotations[item.page.Number-1]
	for _, bounds := range item.page.Hits[item.index].Rects {
		if r, ok := searchDisplayRect(bounds, box, angle); ok {
			anchor := readingAnchor{position, (r[0] + r[2]) / 2, (r[1] + r[3]) / 2}
			v.gotoPageAt(position, false, &anchor)
			return
		}
	}
	v.gotoPage(position, false)
}

func (v *documentView) stepSearch(step int) {
	p := &v.search
	if len(p.rows) == 0 {
		return
	}
	current := p.selected()
	v.jumpToSearch(comparisonSearchStep(current,step,len(p.rows)))
}

func (v *documentView) searchCommand(id, notification int) bool {
	p := &v.search
	if id == idSearchList && notification == 1 { // LBN_SELCHANGE
		v.jumpToSearch(p.selected())
		return true
	}
	if notification != 0 {
		return false
	}
	switch id {
	case idSearchRun:
		v.queueSearch(getText(p.input))
	case idSearchClear:
		if tab:=v.app.activeTab;tab!=nil {tab.query="";for i,t:=range v.app.comparison.tabs {if t==tab {v.app.syncComparisonSearchInput(i,"")}}}
		v.resetSearch()
		v.app.layout()
		setFocus.Call(p.input)
	case idSearchPrevious:
		v.stepSearch(-1)
	case idSearchNext:
		v.stepSearch(1)
	default:
		return false
	}
	return true
}

func (v *documentView) drawSearchRow(item *buttonDraw) bool {
	p := &v.search
	if item.controlType != 2 || item.handle != p.list { return false }
	bounds := item.bounds
	fillColor(item.dc, bounds, panelColor)
	if item.itemID >= uint32(len(p.rows)) { return true }
	row := p.rows[item.itemID]
	if row.page==nil || row.index<0 || row.index>=len(row.page.Hits) { return true }
	a,d:=v.app,v.app.scale
	style:=a.auxiliaryRowStyle(item,item.state&4!=0,item.state&1!=0,false)
	fillColor(item.dc,bounds,style.fill)
	if style.accent && bounds.bottom-bounds.top>int32(d(4)) {
		fillColor(item.dc,rect{bounds.left,bounds.top+int32(d(2)),min(bounds.right,bounds.left+int32(max(1,d(2)))),bounds.bottom-int32(d(2))},selectionColor)
	}
	page:=fmt.Sprint(row.page.Position)
	width:=int(bounds.right-bounds.left)
	layout:=layoutSearchResult(width,d(7),d(8),d(14),d(5),d(24),a.captionWidth(page,a.normalFont))
	if layout.iconLeft>=0 && bounds.bottom-bounds.top>=int32(d(14)) {
		drawUIIcon(item.dc,"i-search",int(bounds.left)+layout.iconLeft,int(bounds.top+bounds.bottom)/2-d(14)/2,d(14),style.ink,style.fill)
	}
	if layout.pageLeft>=0 {
		drawText(item.dc,page,rect{bounds.left+int32(layout.pageLeft),bounds.top,bounds.left+int32(layout.pageRight),bounds.bottom},a.normalFont,mutedColor,2)
	}
	if layout.textRight>layout.textLeft {
		// Measure the actual paint DC rather than repeatedly acquiring
		// the main window DC. Include spaces between separately drawn runs.
		type measureKey struct { text string; match bool }
		widths:=make(map[measureKey]int)
		measure:=func(text string,match bool) int {
			key:=measureKey{text,match}
			if w,ok:=widths[key];ok { return w }
			font:=a.normalFont
			if match { font=a.labelFont }
			chars:=wideString(text)
			old,_,_:=gdiSelect.Call(item.dc,font)
			var extent point
			ok,_,_:=gdi32.NewProc("GetTextExtentPoint32W").Call(item.dc,uintptr(unsafe.Pointer(chars)),uintptr(len(syscall.StringToUTF16(text))-1),uintptr(unsafe.Pointer(&extent)))
			gdiSelect.Call(item.dc,old)
			w:=int(extent.x)
			if ok==0 { w=a.captionWidth(text,font) }
			widths[key]=w
			return w
		}
		runs:=fitSearchSnippet(row.page.Hits[row.index].Text,p.query,layout.textRight-layout.textLeft,measure)
		x:=layout.textLeft
		for _,run:=range runs {
			w:=measure(run.text,run.match)
			if w<=0 { continue }
			font:=a.normalFont
			if run.match { font=a.labelFont }
			right:=min(layout.textRight,x+w)
			if right<=x { break }
			drawText(item.dc,run.text,rect{bounds.left+int32(x),bounds.top,bounds.left+int32(right),bounds.bottom},font,style.ink,0)
			x=right
		}
	}
	if item.state&16 != 0 && item.state&4==0 { a.drawFocus(item.dc,item.bounds) }
	return true
}

var alphaBlend = syscall.NewLazyDLL("msimg32.dll").NewProc("AlphaBlend")

var ocrFrameRect = user32.NewProc("FrameRect")

// Frames are temporary view overlays. Keep the entire OCR word visible underneath.
func (v *documentView) paintOCRPaths(dc uintptr, number int, bounds rect) {
    p:=&v.app.textTool.tools
    if p.unique || len(p.cursor.rows)!=1 {return}
    row:=p.cursor.rows[0]
    hit:=row.page.Hits[row.index]
    geom:=termCollision{Source:number,Rotation:row.page.Rotation,Boxes:row.page.Boxes}
    if hit.draft!=nil {
        geom.Bounds=*hit.draft
        if box,ok:=geom.display(v);ok {
            fillColor(dc,ocrPixelRect(bounds,box),paletteColor{0,0,0})
        }
    }
    if result:=p.cursor.check;result!=nil && result.OK {
        var marks []searchRect
        for _,raw:=range result.Changes {
            geom.Bounds=raw
            if box,ok:=geom.display(v);ok {marks=append(marks,box)}
        }
        paintTextSelectionTint(dc,bounds,marks,[2]float64{1,1})
    }
    areas, review := p.ocrPathAreas(v, number)
    if p.cursor.check!=nil {review=!p.cursor.check.OK}
    if len(areas) == 0 { return }
    ink := paletteColor{0, 133, 103}
    if review { ink = paletteColor{222, 103, 12} }
    brush := makeBrush(ink)
    defer gdiDelete.Call(brush)
    w, h := float64(bounds.right-bounds.left), float64(bounds.bottom-bounds.top)
    for _, area := range areas {
        frame := rect{
            bounds.left + int32(math.Floor(w*area[0])),
            bounds.top + int32(math.Floor(h*area[1])),
            bounds.left + int32(math.Ceil(w*area[2])),
            bounds.top + int32(math.Ceil(h*area[3])),
        }
        ocrFrameRect.Call(dc, uintptr(unsafe.Pointer(&frame)), brush)
    }
}

func (v *documentView) paintSearchHighlights(dc uintptr, number int, bounds rect) {
 if !v.secondary {
    p:=&v.app.textTool.tools
    if rects := p.markRects(v, number); len(rects) > 0 {
        paintTextSelectionTint(dc, bounds, rects, [2]float64{1,1})
    }
    if rects := p.occurrenceRects(v, number); len(rects) > 0 {
        paintTextSelectionTint(dc, bounds, rects, [2]float64{1,1})
        v.paintOCRPaths(dc, number, bounds)
    }
    if c:=p.collision; c!=nil && c.shown && c.Source==number && p.collisionIndex(v.app,c)>=0 {
        if area,ok:=c.display(v);ok{
            paintTextSelectionTint(dc,bounds,[]searchRect{area},[2]float64{1,1})
        }
    }
 }
	p := &v.search
	page := p.pages[number]
	tools := &v.app.textTool.tools
	textHits := !v.secondary && v.app.detailsTab() == idTextTab && tools.mode == 2 && !tools.unique && tools.matchesSearch(v)
	if page == nil || number<1 || number>len(v.rotations) || !v.searchIdentityCurrent() || (!textHits && !v.app.comparisonVisible() && v.app.mode != idSearchTab && v.app.visibleRightAuxiliary() != auxiliaryResults) {
		return
	}
	mask, _, _ := createSurfaceDC.Call(dc)
	if mask == 0 {
		return
	}
	defer deleteSurfaceDC.Call(mask)
	bitmap, _, _ := createSurfaceBitmap.Call(dc, 1, 1)
	if bitmap == 0 {
		return
	}
	defer gdiDelete.Call(bitmap)
	old, _, _ := gdiSelect.Call(mask, bitmap)
	if old == 0 || old == ^uintptr(0) {
		return
	}
	defer gdiSelect.Call(mask, old)
	box, angle := page.Boxes[v.box()], page.Rotation+v.rotations[number-1]
	w, h := float64(bounds.right-bounds.left), float64(bounds.bottom-bounds.top)
	selected := -1
	if index := p.selected(); index >= 0 && p.rows[index].page == page {
		selected = p.rows[index].index
	}
	paint := func(hit searchHit, opacity uintptr) {
		for _, raw := range hit.Rects {
			if r, ok := searchDisplayRect(raw, box, angle); ok {
				x, y := bounds.left+int32(math.Floor(w*r[0])), bounds.top+int32(math.Floor(h*r[1]))
				right, bottom := bounds.left+int32(math.Ceil(w*r[2])), bounds.top+int32(math.Ceil(h*r[3]))
				alphaBlend.Call(dc, uintptr(x), uintptr(y), uintptr(right-x), uintptr(bottom-y), mask, 0, 0, 1, 1, opacity<<16)
			}
		}
	}
	fillColor(mask, rect{right: 1, bottom: 1}, paletteColor{255, 200, 78})
	for index, hit := range page.Hits {
		if index != selected {
			paint(hit, 103)
		}
	}
	if selected >= 0 {
		fillColor(mask, rect{right: 1, bottom: 1}, selectionColor)
		paint(page.Hits[selected], 133)
	}
}

func (v *documentView) searchIdentityCurrent() bool {
	p:=&v.search
	if p.completed!=nil {return p.completed.query==p.query && v.validParkedSearch(p.completed)}
	return p.task!=nil && p.task.Err()==nil && v.validParkedSearch(p.task.identity) && p.task.identity.query==p.query
}

 // Check once per viewport refresh, before displaying or navigating cached hits.
 // Do not restart automatically on every edit; the user can re-run the query.
func (v *documentView) invalidateStaleSearch() {
	p:=&v.search
	if p.completed!=nil && !v.validParkedSearch(p.completed) || p.task!=nil && p.task.Err()==nil && !v.validParkedSearch(p.task.identity) {
		v.cancelSearch()
		v.clearSearchResults()
		v.setSearchStatus(uiSearchStopped)
	}
}
func (v *documentView) restartSearchIfPending() {
	if v.ready() && !v.app.busy && v.search.pending!="" {v.launchSearch()}
}

// The dialog paints the clipped source raster directly. Coordinates are kept
// normalized until confirmation, so DPI and letterboxing do not move the mask.
type ocrDetailCrop struct {
 Width, Height, Rotation int
 Rect searchRect
 Pixels []byte
}
type ocrDetailDialog struct {
 crop *ocrDetailCrop
 area rect
 boxes []searchRect
 chosen []bool
 draft *searchRect
 dragging bool
 start,end textPoint
 change selectionChange
}
var activeOCRDetail *ocrDetailDialog
var ocrDetailProc=syscall.NewCallback(ocrDetailMessage)

func ocrPixelRect(area rect,b searchRect) rect {
 w,h:=float64(area.right-area.left),float64(area.bottom-area.top)
 return rect{area.left+int32(math.Floor(w*b[0])),area.top+int32(math.Floor(h*b[1])),area.left+int32(math.Ceil(w*b[2])),area.top+int32(math.Ceil(h*b[3]))}
}
func ocrDragBox(a,b textPoint)searchRect{
 return searchRect{min(a[0],b[0]),min(a[1],b[1]),max(a[0],b[0]),max(a[1],b[1])}
}
func(d *ocrDetailDialog) commitDrag(){
 b:=ocrDragBox(d.start,d.end)
 tiny:=(b[2]-b[0])*float64(d.area.right-d.area.left)<3 || (b[3]-b[1])*float64(d.area.bottom-d.area.top)<3
 if len(d.boxes)==0 {
 if !tiny { d.draft=&b }
 return
 }
 pick:=textSelection{mode:textRectangle,point:d.end,change:d.change}
 if !tiny {pick.polygon=[]textPoint{d.start,{d.end[0],d.start[1]},d.end,{d.start[0],d.end[1]}}}
 chooseOCRPaths(d.chosen,d.boxes,pick)
}
func(d *ocrDetailDialog) paint(hwnd,dc uintptr){
 area:=rect{10,34,410,222}
 user32.NewProc("MapDialogRect").Call(hwnd,uintptr(unsafe.Pointer(&area)))
 fillColor(dc,area,paletteColor{55,57,61})
 c:=d.crop
 scale:=min(float64(area.right-area.left)/float64(c.Width),float64(area.bottom-area.top)/float64(c.Height))
 w,h:=max(1,int32(float64(c.Width)*scale)),max(1,int32(float64(c.Height)*scale))
 x,y:=(area.left+area.right-w)/2,(area.top+area.bottom-h)/2
 d.area=rect{x,y,x+w,y+h}
 gdi32.NewProc("SetStretchBltMode").Call(dc,4)
 drawBitmap(dc,&printBitmap{width:c.Width,height:c.Height,pixels:c.Pixels},int(x),int(y),int(w),int(h))
 draw:=func(box searchRect,color paletteColor){
 r:=ocrPixelRect(d.area,box)
 brush:=makeBrush(color)
 ocrFrameRect.Call(dc,uintptr(unsafe.Pointer(&r)),brush)
 gdiDelete.Call(brush)
 }
 for i,box:=range d.boxes{
 if d.chosen[i] {paintTextSelectionTint(dc,d.area,[]searchRect{box},[2]float64{1,1});draw(box,paletteColor{0,135,105})}else{draw(box,paletteColor{222,103,12})}
 }
 if d.draft!=nil && !d.dragging {fillColor(dc,ocrPixelRect(d.area,*d.draft),paletteColor{0,0,0})}
 if d.dragging {
 b:=ocrDragBox(d.start,d.end)
 if len(d.boxes)==0 {fillColor(dc,ocrPixelRect(d.area,b),paletteColor{0,0,0})}
 draw(b,paletteColor{215,55,80})
 }
}
func ocrDetailMessage(hwnd,msg,wp,lp uintptr)uintptr{
 d:=activeOCRDetail
 if d==nil{return 0}
 switch msg{
 case wmPaint:
 var info paintInfo
 dc,_,_:=user32.NewProc("BeginPaint").Call(hwnd,uintptr(unsafe.Pointer(&info)))
 d.paint(hwnd,dc)
 user32.NewProc("EndPaint").Call(hwnd,uintptr(unsafe.Pointer(&info)))
 return 1
 case 0x201,0x200,0x202:
 x,y:=int32(int16(lp)),int32(int16(lp>>16))
 if msg==0x201 {
 if !contains(d.area,x,y){return 0}
 d.dragging=true
 d.change=canvasSelectionChange()
 d.start=normalizedTextPoint(d.area,x,y)
 user32.NewProc("SetCapture").Call(hwnd)
 }
 if !d.dragging{return 0}
 d.end=normalizedTextPoint(d.area,max(d.area.left,min(d.area.right,x)),max(d.area.top,min(d.area.bottom,y)))
 if msg==0x202 {d.dragging=false;user32.NewProc("ReleaseCapture").Call();d.commitDrag()}
 invalidate(hwnd)
 return 1
 case 0x215:
 if d.dragging {d.dragging=false;invalidate(hwnd)}
 case wmClose:
 user32.NewProc("EndDialog").Call(hwnd,2)
 return 1
 case wmCommand:
 switch wp&0xffff {
 case 3:
 for i:=range d.chosen{d.chosen[i]=true}
 d.draft=nil
 invalidate(hwnd)
 return 1
 case 1,2:
 user32.NewProc("EndDialog").Call(hwnd,wp&0xffff)
 return 1
 }
 }
 return 0
}

func(p *textToolsPanel) openOCRDetail(a *app,c *ocrDetailCrop){
 if activeOCRDetail!=nil || c.Width<1 || c.Height<1 || c.Width>1200 || c.Height>600 || len(c.Pixels)!=4*c.Width*c.Height {a.reportStatus(a.uiText("tx.ocrFailed"));return}
 row:=p.cursor.rows[0]
 hit:=&row.page.Hits[row.index]
 d:=&ocrDetailDialog{crop:c}
 hint:=a.uiText("tx.ocrDrag")
 if len(hit.VectorIDs)>0 && len(hit.VectorIDs)==len(hit.VectorRects){
 hint=a.uiText("tx.ocrChoose")
 for i,r:=range hit.VectorRects {
 box,_:=searchDisplayRect(r,c.Rect,c.Rotation)
 d.boxes=append(d.boxes,box)
 d.chosen=append(d.chosen,len(p.cursor.chosen)!=len(hit.VectorIDs)||p.cursor.chosen[i])
 }
 }else if hit.draft!=nil {
 if b,ok:=searchDisplayRect(*hit.draft,c.Rect,c.Rotation);ok{d.draft=&b}
 }
 var dialog toolsDialog
 dialog.init(a.uiText("tx.ocrZoom")+" · "+hit.Text,420,258)
 dialog.add(4,0x82,10,6,400,26,0,hint)
 dialog.add(3,0x80,10,230,92,20,0x10000,a.uiText("tx.ocrReset"))
 dialog.add(1,0x80,216,230,96,20,0x10001,a.uiText("tx.ocrUse"))
 dialog.add(2,0x80,318,230,92,20,0x10000,a.uiText("tx.ocrCancel"))
 activeOCRDetail=d
 answer:=dialog.show(a.window,ocrDetailProc)
 activeOCRDetail=nil
 if answer!=1 || !p.matchesOCRSource(a.view)||p.cursor.rows[0]!=row{return}
 if len(d.boxes)>0{
 p.cursor.chosen=d.chosen
 p.verifyOCR(a,true)
 return
 }
 hit.draft=nil
 if d.draft!=nil {
 b:=*d.draft
 r:=ocrDragBox(textPointToPDF(textPoint{b[0],b[1]},c.Rect,c.Rotation),textPointToPDF(textPoint{b[2],b[3]},c.Rect,c.Rotation))
 hit.draft=&r
 a.reportStatus(a.uiText("tx.ocrDraft"))
 }
 p.render(a)
 a.view.invalidateCanvas()
}
