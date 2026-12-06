package main

func (a *app) reorderSelectedObject(id int) {
	e, v := &a.objects, a.view
	if a.full || e.crop.active || e.page == nil || len(e.items) != 1 || e.hasWidgets() ||
		e.source < 1 || e.source > len(v.rotations) || e.pick.generation != v.generation || e.pick.box != v.box() {
		return
	}
	operation, neighbor := "raise_object", e.selected.FrontNeighbor
	if id == idObjectOrderBack {
		operation, neighbor = "lower_object", e.selected.BackNeighbor
	}
	if neighbor != 0 {
		a.runObjectEdit(e.source, objectEditRequest{
			Operation: operation, Token: e.selected.Token, OrderNeighbor: neighbor, RetainSelection: true,
		})
	}
}
