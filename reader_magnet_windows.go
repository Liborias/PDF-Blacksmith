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

// Keep the heading at the clicked View row. Win32 adjusts for screen edges.
// Reopen in place after each choice so several targets can be changed together.
func (a *app) showMagnetMenu() {
	tab, v := a.activeTab, a.view
	if tab == nil || v == nil || a.busy || !v.ready() {
		return
	}
	row := a.commandBar.magnetRow
	anchor := a.headerControl(idHeaderView)
	a.commandBar.openMenu = idHeaderView
	invalidate(anchor)
	defer func() { a.commandBar.openMenu = 0; invalidate(anchor) }()
	width := 286
	for _, item := range a.magnetMenuItems(tab.snap) {
		width = max(width, (a.captionWidth(item.label, a.normalFont)*96+a.dpi-1)/a.dpi+56)
	}
	for a.activeTab == tab && v == a.view && !a.busy && v.ready() && v.contentMove.pick.source == 0 {
		items := a.magnetMenuItems(tab.snap)
		choice := -1
		if row == (rect{}) {
			choice = a.trackPopup(anchor, width, items)
		} else {
			choice = a.trackPopupAt(point{row.left, row.top}, width, items)
		}
		if choice <= 0 || choice >= len(items) || a.activeTab != tab || a.view != v {
			return
		}
		a.magnetCommand(idMagnet + choice)
	}
}
