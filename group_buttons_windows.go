package main

// These adjacent optional commands are one visual unit. If the toolbar
// planner removed just one, release the other slot before placing controls.
func (p *headerToolbarPlan) keepGroupPairTogether() {
	if p.hidden[idHeaderGroup] != p.hidden[idHeaderUngroup] {
		p.hidden[idHeaderGroup], p.hidden[idHeaderUngroup] = true, true
		p.used -= p.iconWidth + p.gap
	}
}

// Resolve again on click so a stale enabled button cannot act on a new page.
func (a *app) availableGroupCommand() (int, *textGroupPlan) {
	v, e := a.view, &a.objects
	if v == nil || v.app != a || !v.ready() || a.busy || a.full || v.overview ||
		a.focusedDocumentView() != v || e.crop.active || v.selection.active() ||
		v.contentMove.pick.source != 0 || v.regionText != nil ||
		v.objectProbe.next.source != 0 || v.objectProbe.flight.source != 0 ||
		v.nativeText.next.source != 0 || v.nativeText.flight.source != 0 ||
		(a.mode != idObjectsTab && a.mode != idTextTab) {
		return 0, nil
	}
	if plan := a.textGroupAction(false); plan != nil {
		if plan.matchesGroupCommand(idObjectGroup) {
			return idObjectGroup, plan
		}
		if plan.matchesGroupCommand(idObjectUngroup) {
			return idObjectUngroup, plan
		}
	}
	if a.mode != idObjectsTab || a.textTool.inline.visible || a.textTool.inline.loading ||
		v.mixed.pick.source != 0 || e.page == nil || e.source < 1 || e.source > len(v.rotations) ||
		e.pick.source != e.source || e.pick.generation != v.generation || e.pick.box != v.box() ||
		e.selected.Token <= 0 || e.hasWidgets() {
		return 0, nil
	}
	for _, item := range e.items {
		if item.Token <= 0 || v.workingPages[e.source][inventoryTarget{object: item.Token}] != 0 {
			return 0, nil
		}
	}
	if e.canGroup() {
		return idObjectGroup, nil
	}
	if e.canUngroup() && e.items[0].Token == e.selected.Token {
		return idObjectUngroup, nil
	}
	return 0, nil
}

func (a *app) syncGroupButtons() {
	command, _ := a.availableGroupCommand()
	for _, pair := range []struct {
		panel      uintptr
		header, id int
	}{
		{a.objects.group, idHeaderGroup, idObjectGroup},
		{a.objects.ungroup, idHeaderUngroup, idObjectUngroup},
	} {
		for _, h := range []uintptr{pair.panel, a.headerControl(pair.header)} {
			if h != 0 {
				setEnabled(h, command == pair.id)
			}
		}
	}
}
