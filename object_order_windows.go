package main

func (a *app) reorderSelectedObject(id int) {
	e, v := &a.objects, a.view
	if a.full || e.crop.active || e.page == nil || len(e.items) != 1 || e.hasWidgets() ||
		e.source < 1 || e.source > len(v.rotations) || e.pick.generation != v.generation || e.pick.box != v.box() {
		return
	}
	operation, neighbor := objectOrderRequest(id, e.selected.FrontNeighbor, e.selected.BackNeighbor)
	if neighbor == 0 {
		a.reportUI(uiObjectOrderBoundary)
		return
	}
	a.runObjectEdit(e.source, objectEditRequest{
		Operation: operation, Token: e.selected.Token, OrderNeighbor: neighbor, RetainSelection: true,
	})
}

func objectOrderRequest(id, front, back int) (string, int) {
	switch id {
	case idObjectOrderFront:
		return "raise_object", front
	case idObjectOrderBack:
		return "lower_object", back
	case idObjectToFront:
		return "raise_to_front", front
	case idObjectToBack:
		return "lower_to_back", back
	default:
		return "", 0
	}
}
