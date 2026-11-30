package main

// The dock can be hidden without changing either panel's own visibility.
type dockVisibility struct {
	collapsed, primaryCollapsed, auxiliaryCollapsed bool
}

func (dock dockVisibility) showsPrimary() bool {
	return !dock.collapsed && !dock.primaryCollapsed
}

func (dock dockVisibility) showsAuxiliary(available bool) bool {
	return !dock.collapsed && !dock.auxiliaryCollapsed && available
}

func (dock *dockVisibility) revealPrimary() {
	dock.collapsed, dock.primaryCollapsed = false, false
}

type auxiliaryPanel uint8

const (
	auxiliaryNone auxiliaryPanel = iota
	auxiliaryBookmarks
	auxiliaryResults
	auxiliaryLayers
	auxiliaryHistory
	auxiliaryProperties // dual-only slot; never stored in the single-view auxiliary model
)

type rightAuxiliary struct {
	panel        auxiliaryPanel
	lastPanel    auxiliaryPanel
	beforeSearch *rightDockSnapshot
}

type rightDockSnapshot struct {
	panel auxiliaryPanel
	dock  dockVisibility
}

func (aux *rightAuxiliary) syncSearch(active bool, dock *dockVisibility) {
	if active && aux.beforeSearch == nil {
		aux.beforeSearch = &rightDockSnapshot{aux.panel, *dock}
		aux.panel = auxiliaryResults
		dock.revealPrimary()
	}
	if !active && aux.beforeSearch != nil {
		aux.panel, *dock = aux.beforeSearch.panel, aux.beforeSearch.dock
		aux.beforeSearch = nil
	}
}

func (aux *rightAuxiliary) togglePanel(panel auxiliaryPanel) {
	if panel != auxiliaryNone { aux.lastPanel = panel }
	if aux.panel == panel {
		aux.panel = auxiliaryNone
	} else {
		aux.panel = panel
	}
	if aux.beforeSearch != nil {
		aux.beforeSearch.panel = aux.panel
	}
}

// Remember only explicit auxiliary choices, not automatic search previews.
func (aux *rightAuxiliary) revealPanel(search bool) {
	if aux.panel == auxiliaryNone {
		aux.panel = aux.lastPanel
		if aux.panel == auxiliaryNone {
			aux.panel = auxiliaryBookmarks
			if search { aux.panel = auxiliaryResults }
		}
	}
	// The global open action is a manual choice. Do not lose it when
	// search restores its previous dock. Automatic Results remain temporary.
	if aux.beforeSearch != nil && aux.beforeSearch.panel == auxiliaryNone {
		panel := aux.lastPanel
		if panel == auxiliaryNone { panel = auxiliaryBookmarks }
		aux.beforeSearch.panel = panel
	}
}

func (aux *rightAuxiliary) revealPrimary(dock *dockVisibility) {
	aux.setGroupCollapsed(dock,false)
	aux.setPropertiesCollapsed(dock,false)
}

// Logical availability, not actual allocated pixel width, determines the
// next action. A narrow window must not get stuck trying to expand.
func docksNeedExpansion(left,right dockVisibility, panel auxiliaryPanel, thumbsAvailable,rightAvailable,temporary bool) bool {
	return temporary || !left.showsPrimary() || !right.showsPrimary() ||
		(thumbsAvailable && !left.showsAuxiliary(true)) ||
		(rightAvailable && panel == auxiliaryNone)
}

func expandAvailableDocks(left,right *dockVisibility,aux *rightAuxiliary,thumbsAvailable,rightAvailable,search bool) {
	left.revealPrimary()
	aux.revealPrimary(right)
	if thumbsAvailable { left.auxiliaryCollapsed = false }
	if rightAvailable { aux.revealPanel(search) }
}

func (aux *rightAuxiliary) setGroupCollapsed(dock *dockVisibility, collapsed bool) {
	dock.collapsed = collapsed
	if aux.beforeSearch != nil {
		aux.beforeSearch.dock.collapsed = collapsed
	}
}

func (aux *rightAuxiliary) setPropertiesCollapsed(dock *dockVisibility, collapsed bool) {
	dock.primaryCollapsed = collapsed
	if aux.beforeSearch != nil {
		aux.beforeSearch.dock.primaryCollapsed = collapsed
	}
}

const (
	dockTools = iota
	dockProperties
	dockThumbnails
	dockRightAuxiliary
	dockPanelCount
)

type dockWidths [dockPanelCount]int

func fitDockWidths(space, minimumDocument, preferredDocument int, minimum, preferred dockWidths) dockWidths {
	budget := max(0, space-minimumDocument)
	var widths dockWidths
	// Keep the main tools usable, then reserve the auxiliary panels' compact sizes.
	budget -= widths.grow(dockWidths{dockTools: minimum[dockTools], dockProperties: minimum[dockProperties]}, budget)
	budget -= widths.grow(minimum, budget)
	// Extra width can follow the content only after the document has enough room.
	gutter := max(0, preferredDocument-minimumDocument)
	widths.grow(preferred, max(0, budget-gutter))
	return widths
}

func (widths *dockWidths) grow(targets dockWidths, budget int) int {
	var missing dockWidths
	remaining := 0
	for panel, target := range targets {
		missing[panel] = max(0, target-widths[panel])
		remaining += missing[panel]
	}
	used := min(budget, remaining)
	budget = used
	for panel, need := range missing {
		if need == 0 {
			continue
		}
		added := budget * need / remaining
		widths[panel] += added
		budget -= added
		remaining -= need
	}
	return used
}

// The temporary wide-document view is an overlay, not a change to the user's
// saved group, primary or auxiliary visibility. Search snapshots remain intact.
func temporaryDockVisibility(dock dockVisibility, collapsed bool) dockVisibility {
	if collapsed {
		dock.collapsed = true
	}
	return dock
}


// The main-panel ears are removed. A single shared rail remains on each side.
const rightAuxiliaryPanelWidth = 248

func dockRailCount(_ dockWidths) int { return 2 }

// Main and auxiliary panels directly adjoin each other; only the outer rails
// reserve space next to the document.
type dockEdges struct {
	leftAuxStart, leftAuxEnd int
	documentStart, documentEnd int
	rightAuxStart, rightAuxEnd int
}

func dockDocumentEdges(width, gutter int, sizes dockWidths) dockEdges {
	left := sizes[dockTools]
	leftEnd := left + sizes[dockThumbnails]
	right := width - sizes[dockProperties]
	rightStart := right - sizes[dockRightAuxiliary]
	return dockEdges{left, leftEnd, leftEnd + gutter, rightStart - gutter, rightStart, right}
}


// Aim for six percent of the client width, with a readable preferred floor.
// fitDockWidths can still reduce this to the existing compact minimum.
func preferredThumbnailDockWidth(clientWidth, readableMinimum int) int {
	return max(readableMinimum, (clientWidth*6+50)/100)
}

// A narrow single-document panel uses its available content width, not the
// old wide panel's percentage. Preserve the existing 10–60 zoom scale and
// reserve the scrollbar even when it is hidden to avoid size oscillation.
func compactThumbnailImageWidth(panel, margin, scrollbar, scale int) int {
	usable := max(1, panel-2*margin-scrollbar)
	return max(1, usable*(min(60,max(10,scale))+20)/80)
}

// Layout Aids is a transient right-only override. Never mutate the saved
// dock or the global temporary-collapse flag to show it.
func layoutAidsDockVisibility(dock dockVisibility, bothCollapsed, aidsTemporary bool) dockVisibility {
	dock=temporaryDockVisibility(dock,bothCollapsed)
	if aidsTemporary { dock.revealPrimary() }
	return dock
}


// Comparison owns a separate right slot: no single-view snapshots are mutated
// by toggling its ears, and no two right panels can be selected together.
type comparisonRightDock struct {
 panel,last auxiliaryPanel
 collapsed bool
}

func newComparisonRightDock(dock dockVisibility,aux auxiliaryPanel) comparisonRightDock {
 p:=auxiliaryProperties
 if !dock.showsPrimary() && aux!=auxiliaryNone {p=aux}
 if dock.primaryCollapsed && aux==auxiliaryNone {p=auxiliaryNone}
 last:=p
 if last==auxiliaryNone {last=auxiliaryProperties}
 return comparisonRightDock{panel:p,last:last,collapsed:dock.collapsed}
}
func (d *comparisonRightDock) reveal(panel auxiliaryPanel) {
 if panel==auxiliaryNone {panel=d.last}
 if panel==auxiliaryNone {panel=auxiliaryProperties}
 d.panel,d.last,d.collapsed=panel,panel,false
}
func (d *comparisonRightDock) toggle(panel auxiliaryPanel,wasHidden bool) {
 if !wasHidden && !d.collapsed && d.panel==panel {d.last,d.panel=panel,auxiliaryNone;return}
 d.reveal(panel)
}
func (d comparisonRightDock) visible(temporary,aids bool) auxiliaryPanel {
 if aids {return auxiliaryProperties}
 if temporary || d.collapsed {return auxiliaryNone}
 return d.panel
}
func (d comparisonRightDock) visibility(temporary,aids bool) dockVisibility {
 return dockVisibility{collapsed:!aids && (temporary||d.collapsed),primaryCollapsed:d.visible(temporary,aids)!=auxiliaryProperties}
}
func (d comparisonRightDock) needsExpansion() bool {return d.collapsed||d.panel==auxiliaryNone}

// Use the same allocation priority and width for every right slot.
// Transfer the allocated width only after fitting the outer dock.
func comparisonRightWidths(widths dockWidths,panel auxiliaryPanel) dockWidths {
 if panel!=auxiliaryNone && panel!=auxiliaryProperties {widths[dockRightAuxiliary]=widths[dockProperties];widths[dockProperties]=0}
 return widths
}
