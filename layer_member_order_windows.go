package main

import "strings"

type layerMemberOrder struct {
	Token         int
	FrontNeighbor int `json:"front_neighbor"`
	BackNeighbor  int `json:"back_neighbor"`
}

type layerMemberEdit struct {
	page, before, after int
	group               string
}

type layerMemberLocation struct {
	group string
	token int
}

func parentLayerRowID(id string) string {
	if end := strings.LastIndexByte(id, '/'); end >= 0 {
		return id[:end]
	}
	return ""
}

func (row layerTreeRow) orderMember() *layerMemberOrder {
	if row.item == nil || row.rootObject == 0 {
		return nil
	}
	return row.item.MemberOrder
}

func (a *app) canOrderLayerMember(row layerTreeRow) bool {
	v, key := a.view, a.layers.key
	return !a.busy && !a.full && !a.objects.crop.active && v.ready() && !v.overview &&
		key.tab == a.activeTab && key.generation == v.generation && key.source == v.order[v.page] &&
		v.workingPages[key.source][inventoryTarget{object: row.rootObject}] == 0
}

func (a *app) reorderLayerMember(row layerTreeRow, id int) {
	member := row.orderMember()
	key, selected := a.layers.key, a.layers.selected()
	if member == nil || selected.id != row.id || !a.canOrderLayerMember(row) {
		return
	}
	if a.saveInlineBefore(func() {
		if a.layers.key == key {
			a.reorderLayerMember(row, id)
		}
	}) {
		return
	}
	operation, neighbor := objectOrderRequest(id, member.FrontNeighbor, member.BackNeighbor)
	if neighbor == 0 {
		return
	}
	setFocus.Call(a.window)
	a.runObjectEdit(key.source, objectEditRequest{
		Operation: operation, Token: member.Token, OrderNeighbor: neighbor,
		OrderGroup: row.rootObject, OrderGroupPath: parentLayerRowID(row.id),
	})
}

func (a *app) restoreOrderedLayerMember(edit *layerMemberEdit, forward bool) {
	p, v := &a.layers, a.view
	if edit == nil || v.page != edit.page || a.visibleRightAuxiliary() != auxiliaryLayers ||
		p.key.tab != a.activeTab || p.key.generation != v.generation {
		return
	}
	token := edit.before
	if forward {
		token = edit.after
	}
	if p.folded == nil {
		p.folded = make(map[string]bool)
	}
	for id := edit.group; id != ""; id = parentLayerRowID(id) {
		p.folded[id] = false
	}
	p.orderFocus = layerMemberLocation{edit.group, token}
	if p.model != nil {
		a.rebuildLayerRows(false)
		a.focusOrderedLayerMember()
	}
}

func (a *app) focusOrderedLayerMember() {
	p := &a.layers
	location := p.orderFocus
	p.orderFocus = layerMemberLocation{}
	if location.token == 0 {
		return
	}
	for i, row := range p.rows {
		if member := row.orderMember(); parentLayerRowID(row.id) == location.group &&
			member != nil && member.Token == location.token {
			sendMessage.Call(p.list, 0x0186, uintptr(i), 0) // LB_SETCURSEL
			a.scrollPanes[p.list].reflow()
			return
		}
	}
}
