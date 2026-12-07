package main

func (e *objectEditor) canGroup() bool {
	if len(e.items) < 2 || e.hasWidgets() {
		return false
	}
	selected := make(map[int]bool, len(e.items))
	for _, item := range e.items {
		selected[item.Token] = true
	}
	links := 0
	for _, item := range e.items {
		if selected[item.GroupNeighbor] {
			links++
		}
	}
	return links == len(e.items)-1
}

func (e *objectEditor) canUngroup() bool {
	return len(e.items) == 1 && e.selected.ObjectGroup
}

func (a *app) editObjectGroup(id int) {
	e, v := &a.objects, a.view
	if a.full || e.crop.active || e.page == nil ||
		e.source < 1 || e.source > len(v.rotations) || e.pick.generation != v.generation || e.pick.box != v.box() {
		return
	}
	if id == idObjectUngroup && e.canUngroup() {
		a.runObjectEdit(e.source, objectEditRequest{
			Operation: "ungroup_objects", Token: e.selected.Token, RetainSelection: true,
		})
	} else if id == idObjectGroup && e.canGroup() {
		a.runObjectEdit(e.source, objectEditRequest{
			Operation: "group_objects", Tokens: e.tokens(), RetainSelection: true,
		})
	}
}
