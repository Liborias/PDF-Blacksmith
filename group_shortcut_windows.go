package main

// Stable command keys registered by the object panel. Resolve the actual
// control ID at dispatch time so builds without grouping keep their old keys.
const (
	groupButtonKey   uiMessage = "win32.properties.GroupObjects"
	ungroupButtonKey uiMessage = "win32.properties.UngroupObjects"
)

func (a *app) groupKey(msg *winMessage) bool {
	if (msg.wParam != 'G' && msg.wParam != 'U') || !keyDown(0x11) || keyDown(0x10) || keyDown(0x12) {
		return false
	}
	layer := msg.window == a.layers.list
	if msg.window != 0 && msg.lParam&(1<<30) == 0 && (layer || msg.window == a.window || msg.window == a.objects.group || msg.window == a.objects.ungroup || msg.window == a.textTool.inline.handle && msg.wParam == 'G') {
		if plan := a.textGroupAction(layer); plan != nil && (msg.wParam == 'G') == (plan.edit.Operation == "group_objects") {
			a.runTextGroup(plan)
			return true
		}
	}
	if layer && msg.window != 0 && a.layers.selected().orderMember() != nil {
		return true
	}
	id := a.groupShortcutID(msg)
	return id != 0 && a.objectCommand(id, 0)
}

func (a *app) groupShortcutID(msg *winMessage) int {
	v, e := a.view, &a.objects
	layer := msg.window != 0 && msg.window == a.layers.list
	if msg.window == 0 || (!layer && msg.window != a.window) || msg.lParam&(1<<30) != 0 ||
		a.mode != idObjectsTab || a.busy || a.full || a.textTool.inline.visible || e.crop.active ||
		v == nil || !v.ready() || v.overview || a.focusedDocumentView() != v ||
		v.selection.active() || v.contentMove.pick.source != 0 || v.mixed.pick.source != 0 ||
		v.regionText != nil || v.objectProbe.next.source != 0 || v.objectProbe.flight.source != 0 ||
		v.nativeText.next.source != 0 || v.nativeText.flight.source != 0 ||
		e.page == nil || e.pick.generation != v.generation || e.source < 1 || e.source > len(v.rotations) ||
		e.pick.box != v.box() || e.hasWidgets() {
		return 0
	}
	var key uiMessage
	switch {
	case msg.wParam == 'G' && len(e.items) >= 2:
		key = groupButtonKey
	case msg.wParam == 'U' && len(e.items) == 1 && e.selected.Token == e.items[0].Token:
		key = ungroupButtonKey
	default:
		return 0
	}
	var rowToken int
	if layer {
		if a.layers.key != (layerPageKey{a.activeTab, e.source, v.generation}) || v.page < 0 ||
			v.page >= len(v.order) || v.order[v.page] != e.source {
			return 0
		}
		row := a.layers.selected()
		if row.item == nil || row.item.Object == 0 || row.item.Text != 0 || a.workingRowState(row) != 0 {
			return 0
		}
		rowToken = row.item.Object
	}
	for _, item := range e.items {
		if item.Token <= 0 || v.workingPages[e.source][inventoryTarget{object: item.Token}] != 0 {
			return 0
		}
		if item.Token == rowToken {
			rowToken = 0
		}
	}
	if rowToken != 0 {
		return 0
	}
	for _, button := range a.panelItems[idObjectsTab] {
		if button.handle == 0 || a.uiLabels[button.handle] != key {
			continue
		}
		if enabled, _, _ := user32.NewProc("IsWindowEnabled").Call(button.handle); enabled == 0 {
			return 0
		}
		id, _, _ := user32.NewProc("GetDlgCtrlID").Call(button.handle)
		if int32(id) > 0 {
			return int(id)
		}
	}
	return 0
}
