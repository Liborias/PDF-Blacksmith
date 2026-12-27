package main

const (
	idMagnet = 19401 + iota
	idMagnetGrid
	idMagnetGuides
	idPageEdgesSnap
	idPageCentreSnap
	idObjectEdgesSnap
	idSideCentresSnap
	idObjectCentresSnap
	idBaselineSnap
	idNodeSnap
	idGapSnap
	idFrameSnap
	idWidgetSnap
	idDividerSnap
)
const (
	uiMagnetTitle  uiMessage = "ui.prichytavani.magnet.76a89238ea"
	uiMagnetToggle uiMessage = "ui.zapnout.nebo.vypnout.prichytavan.8919341313"
)

// Zero value keeps free dragging until explicitly enabled. Both targets
// are available by default, independent of the visibility of the grid.
type snapOptions struct {
	// Pausing exactly grid + guides would otherwise equal a fresh tab.
	paused                                                         bool
	frames, widgets, dividers                                      bool
	baselines, nodes, gaps                                         bool
	enabled, omitGrid, omitGuides                                  bool
	pageEdges, pageCentre, objectEdges, sideCentres, objectCentres bool
}

const uiMagnetMenu uiMessage = "win32.snap.menu"

var magnetKeys = [idDividerSnap - idMagnet + 1]uiMessage{"ui.zapnout.prichytavani.fe110549c2", "win32.snap.grid", "win32.snap.guides", "win32.snap.pageEdges", "win32.snap.pageCentre", "win32.snap.objectEdges", "win32.snap.sideCentres", "win32.snap.objectCentres", "win32.snap.baselines", "win32.snap.nodes", "win32.snap.gaps", "win32.snap.frames", "win32.snap.widgets", "win32.snap.dividers"}

func (opts snapOptions) checks() [len(magnetKeys)]bool {
	if !opts.enabled {
		return [len(magnetKeys)]bool{}
	}
	return [len(magnetKeys)]bool{opts.enabled, !opts.omitGrid, !opts.omitGuides, opts.pageEdges, opts.pageCentre, opts.objectEdges, opts.sideCentres, opts.objectCentres, opts.baselines, opts.nodes, opts.gaps, opts.frames, opts.widgets, opts.dividers}
}
func (o snapOptions) hasTargets() bool {
	return !o.omitGrid || !o.omitGuides || o.pageEdges || o.pageCentre || o.objects()
}

func (a *app) buildMagnetPanel() {
	a.beginPropertySection(uiMagnetTitle, 267, "win32.snap.help")
	for i, key := range magnetKeys {
		h := a.uiButton(key, idMagnet+i, 16, 297+i*34, 282, bsAutoCheck)
		a.layoutAids.magnet[i] = h
		a.bindUIHelp(h, "win32.snap.help")
	}
	a.syncMagnet()
}

func (a *app) syncMagnet() {
	var opts snapOptions
	if a.activeTab != nil {
		opts = a.activeTab.snap
	}
	for i, value := range opts.checks() {
		if h := a.layoutAids.magnet[i]; h != 0 {
			a.setChecked(h, value)
		}
	}
	if h := a.headerControl(idMagnet); h != 0 {
		invalidate(h)
	}
}

func (a *app) magnetCommand(id int) bool {
	if id < idMagnet || id > idDividerSnap {
		return false
	}
	if a.activeTab == nil || a.busy || a.view == nil || !a.view.ready() || a.view.contentMove.pick.source != 0 {
		return true
	}
	o := &a.activeTab.snap
	// While paused the saved set is only restored by the master button.
	if id != idMagnet && !o.enabled {
		*o = snapOptions{omitGrid: true, omitGuides: true}
	}
	switch id {
	case idMagnet:
		if !o.hasTargets() {
			o.omitGrid, o.omitGuides = false, false
		}
		o.enabled = !o.enabled
		o.paused = !o.enabled
	case idMagnetGrid:
		o.omitGrid = !o.omitGrid
	case idMagnetGuides:
		o.omitGuides = !o.omitGuides
	case idPageEdgesSnap:
		o.pageEdges = !o.pageEdges
	case idPageCentreSnap:
		o.pageCentre = !o.pageCentre
	case idObjectEdgesSnap:
		o.objectEdges = !o.objectEdges
	case idSideCentresSnap:
		o.sideCentres = !o.sideCentres
	case idBaselineSnap:
		o.baselines = !o.baselines
	case idNodeSnap:
		o.nodes = !o.nodes
	case idFrameSnap:
		o.frames = !o.frames
	case idWidgetSnap:
		o.widgets = !o.widgets
	case idDividerSnap:
		o.dividers = !o.dividers
	case idGapSnap:
		o.gaps = !o.gaps
	case idObjectCentresSnap:
		o.objectCentres = !o.objectCentres
	}
	if id != idMagnet {
		o.enabled = o.hasTargets()
	}
	a.syncMagnet()
	if o.enabled && o.objects() && a.view.path != "" {
		a.view.schedule()
	}
	return true
}

func (a *app) magnetShortcut(msg *winMessage) bool {
	if msg.window != a.window || msg.wParam != 0x78 || !keyDown(0x10) || keyDown(0x11) || keyDown(0x12) || a.full {
		return false
	}
	if msg.lParam&(1<<30) == 0 {
		a.magnetCommand(idMagnetGrid)
	}
	return true
}

func (a *app) magnetMenuItems(o snapOptions) []popupItem {
	items := []popupItem{{label: a.uiText(uiMagnetMenu), disabled: true}}
	checks := o.checks()
	for i, key := range magnetKeys[1:] {
		items = append(items, popupItem{label: a.uiText(key), checkbox: true, checked: checks[i+1]})
	}
	return items
}

// The View menu owns the list. Rebuild the same native menu after a toggle
// so Windows can scroll all entries together, even on a short display.
func (a *app) viewMagnetRows(entries []headerMenuItem, icons []string, expanded bool) ([]headerMenuItem, []string, int, int) {
	for i, e := range entries {
		if !e.magnetMenu || e.disabled || a.activeTab == nil {
			continue
		}
		entries[i].expanded = expanded
		if !expanded {
			return entries, icons, i, i + 1
		}
		list := a.magnetMenuItems(a.activeTab.snap)[1:]
		rows := append([]headerMenuItem(nil), entries[:i+1]...)
		symbols := append([]string(nil), icons[:i+1]...)
		for j, item := range list {
			id := idMagnetGrid + j
			rows = append(rows, headerMenuItem{item, func() { a.magnetCommand(id) }})
			symbols = append(symbols, "")
		}
		return append(rows, entries[i+1:]...), append(symbols, icons[i+1:]...), i, i + 1 + len(list)
	}
	return entries, icons, -1, -1
}

func (a *app) trackHeaderMenu(id int, expanded bool) {
	tab, v := a.activeTab, a.view
	anchor := a.headerControl(id)
	for a.activeTab == tab && a.view == v {
		entries, icons := a.headerMenuEntries(id)
		row, end := -1, -1
		if id == idHeaderView {
			entries, icons, row, end = a.viewMagnetRows(entries, icons, expanded)
		}
		items := make([]popupItem, len(entries))
		for i, e := range entries {
			items[i] = e.popupItem
		}
		a.commandBar.openMenu = id
		invalidate(anchor)
		choice := a.trackPopup(anchor, a.headerMenuWidth(id, entries), items, icons...)
		a.commandBar.openMenu = 0
		invalidate(anchor)
		if choice < 0 || choice >= len(entries) || a.activeTab != tab || a.view != v {
			return
		}
		if choice == row {
			expanded = !expanded
			continue
		}
		if entries[choice].run != nil {
			entries[choice].run()
		}
		if choice >= end {
			return
		}
	}
}

// Only the toolbar icon opens a standalone list. The implicit grid/guide
// defaults of the master switch are not a saved user selection.
func (o snapOptions) pickerState() snapOptions {
	if o == (snapOptions{}) {
		return snapOptions{omitGrid: true, omitGuides: true}
	}
	o.enabled = o.hasTargets()
	o.paused = false
	return o
}

// Return true only when the caller should open the target picker.
func (a *app) clickMagnetIcon() bool {
	if a.activeTab == nil || a.view == nil || !a.view.ready() || a.busy || a.view.contentMove.pick.source != 0 {
		return false
	}
	o := &a.activeTab.snap
	if o.enabled {
		a.magnetCommand(idMagnet)
		return false
	}
	*o = o.pickerState()
	a.syncMagnet()
	if o.enabled && o.objects() && a.view.path != "" {
		a.view.schedule()
	}
	return true
}

func (a *app) showMagnetMenu() {
	tab, v := a.activeTab, a.view
	anchor := a.headerControl(idMagnet)
	if anchor == 0 || !a.clickMagnetIcon() {
		return
	}
	a.commandBar.openMenu = idMagnet
	a.syncMagnet()
	defer func() { a.commandBar.openMenu = 0; a.syncMagnet() }()
	width := 286
	for _, item := range a.magnetMenuItems(tab.snap) {
		width = max(width, (a.captionWidth(item.label, a.normalFont)*96+a.dpi-1)/a.dpi+56)
	}
	for a.activeTab == tab && v == a.view && !a.busy && v.ready() && v.contentMove.pick.source == 0 {
		items := a.magnetMenuItems(tab.snap)
		choice := a.trackPopup(anchor, width, items)
		if choice <= 0 || choice >= len(items) || a.activeTab != tab || a.view != v {
			return
		}
		a.magnetCommand(idMagnet + choice)
	}
}
