package main

func (a *app) flipObjectSelection(id int) {
	e, v := &a.objects, a.view
	if a.full || e.crop.active || e.page == nil || e.selected.Token == 0 || e.hasWidgets() ||
		e.pick.generation != v.generation || e.pick.box != v.box() || v.mixed.pick.source != 0 {
		return
	}
	if e.source < 1 || e.source > len(v.rotations) {
		return
	}
	var art searchRect
	tokens := make([]int, 0, len(e.items))
	for _, item := range e.items {
		art = unionPageRects(art, item.Bounds)
		tokens = append(tokens, item.Token)
	}
	pivot := selectionCenter(art)
	reflectX := id == idObjectFlipHorizontal
	// A quarter turn swaps the PDF axes relative to the displayed page.
	if e.rotation(v)%180 != 0 {
		reflectX = !reflectX
	}
	axis := "x"
	if !reflectX {
		axis = "y"
	}
	a.runObjectEdit(e.source, objectEditRequest{
		Operation: "flip_selection", Tokens: tokens, SelectionAxis: axis, Anchor: &pivot, RetainSelection: true,
	})
}
