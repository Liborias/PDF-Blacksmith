package main

func (a *app) exportPanelItemLayout(index int, item panelItem) (panelItem, bool) {
	state := a.exportColors.state(a)
	v := state.visible
	for i, h := range a.exportOptionControls {
		if item.handle == h || item.handle == a.exportOptionLabels[i] {
			return item, v.parameters[i]
		}
	}
	switch item.handle {
	case a.exportScope, a.exportReport:
		return item, true
	case a.exportRange:
		return item, comboIndex(a.exportScope) == exportPageRanges
	case a.exportIncludeNotes:
		return item, state.preset == "export"
	case a.exportRemovePrintNotes:
		return item, exportRewriteNotesPreset(state.preset)
	case a.outline:
		return item, v.outline
	}
	if index < a.exportManualStart {
		return item, a.exportColors.visible(item.handle, v)
	}
	return item, v.manual
}
