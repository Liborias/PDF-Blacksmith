package main

const (
	idMagnet = 19401 + iota
	idMagnetGrid
	idMagnetGuides
)
const (
	uiMagnetTitle  uiMessage = "ui.prichytavani.magnet.76a89238ea"
	uiMagnetToggle uiMessage = "ui.zapnout.nebo.vypnout.prichytavan.8919341313"
)

// Zero value keeps free dragging until explicitly enabled. Both targets
// are available by default, independent of the visibility of the grid.
type snapOptions struct{ enabled, omitGrid, omitGuides bool }

func (a *app) buildMagnetPanel() {
	a.beginPropertySection(uiMagnetTitle, 267, "win32.snap.help")
	for i, key := range []uiMessage{"ui.zapnout.prichytavani.fe110549c2", "win32.snap.grid", "win32.snap.guides"} {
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
	for i, value := range []bool{opts.enabled, !opts.omitGrid, !opts.omitGuides} {
		if h := a.layoutAids.magnet[i]; h != 0 {
			a.setChecked(h, value)
		}
	}
	if h := a.headerControl(idMagnet); h != 0 {
		invalidate(h)
	}
}

func (a *app) magnetCommand(id int) bool {
	if id < idMagnet || id > idMagnetGuides {
		return false
	}
	if a.activeTab == nil || a.busy || a.view == nil || !a.view.ready() || a.view.contentMove.pick.source != 0 {
		return true
	}
	o := &a.activeTab.snap
	switch id {
	case idMagnet:
		o.enabled = !o.enabled
	case idMagnetGrid:
		o.omitGrid = !o.omitGrid
	case idMagnetGuides:
		o.omitGuides = !o.omitGuides
	}
	a.syncMagnet()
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
