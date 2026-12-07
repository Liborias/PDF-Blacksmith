package main

func (a *app) reorderSelectedObject(id int) {
	e, v := &a.objects, a.view
	if a.full || e.crop.active || e.page == nil || len(e.items) != 1 || e.hasWidgets() ||
		e.source < 1 || e.source > len(v.rotations) || e.pick.generation != v.generation || e.pick.box != v.box() {
		return
	}
	operation, neighbor := "raise_object", e.selected.FrontNeighbor
	switch id {
	case idObjectOrderBack:
		operation, neighbor = "lower_object", e.selected.BackNeighbor
	case idObjectToFront:
		operation = "raise_to_front"
	case idObjectToBack:
		operation, neighbor = "lower_to_back", e.selected.BackNeighbor
	}
	if neighbor == 0 {
		a.reportUI(uiObjectOrderBoundary)
		return
	}
	a.runObjectEdit(e.source, objectEditRequest{
		Operation: operation, Token: e.selected.Token, OrderNeighbor: neighbor, RetainSelection: true,
	})
}
