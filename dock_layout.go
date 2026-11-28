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
)

type rightAuxiliary struct {
	panel        auxiliaryPanel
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
	if aux.panel == panel {
		aux.panel = auxiliaryNone
	} else {
		aux.panel = panel
	}
	if aux.beforeSearch != nil {
		aux.beforeSearch.panel = aux.panel
	}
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


// Reserve the main-panel ears separately when an auxiliary panel is requested.
// The document-facing ears remain outside the page area.
func dockRailCount(minimum dockWidths) int {
	count := 2
	if minimum[dockThumbnails] > 0 {
		count++
	}
	if minimum[dockRightAuxiliary] > 0 {
		count++
	}
	return count
}

// Main ears sit directly on the primary panel's edge. If there is no
// auxiliary panel on that side, both kinds of ears share the same gutter.
type dockEdges struct {
	leftAuxStart, leftAuxEnd int
	documentStart, documentEnd int
	rightAuxStart, rightAuxEnd int
}

func dockDocumentEdges(width, gutter int, sizes dockWidths) dockEdges {
	left := sizes[dockTools]
	if sizes[dockThumbnails] > 0 {
		left += gutter
	}
	leftEnd := left + sizes[dockThumbnails]
	right := width - sizes[dockProperties]
	if sizes[dockRightAuxiliary] > 0 {
		right -= gutter
	}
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
