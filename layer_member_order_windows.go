package main

import (
	"slices"
	"strings"
)

type layerMemberOrder struct {
	Token         int
	Extractable   bool `json:"extractable"`
	FrontNeighbor int  `json:"front_neighbor"`
	BackNeighbor  int  `json:"back_neighbor"`
}

type layerMemberEdit struct {
	page          int
	before, after layerMemberLocation
}

type layerMemberLocation struct {
	group  string
	token  int
	tokens []int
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
		a.workingRowState(row) == 0 && v.workingPages[key.source][inventoryTarget{object: row.rootObject}] == 0
}

func (a *app) selectLayerMember(row layerTreeRow) {
	if !a.canOrderLayerMember(row) {
		return
	}
	p := &a.layers
	change := canvasSelectionChange()
	path := parentLayerRowID(row.id)
	for id := range p.memberSelection {
		if parentLayerRowID(id) != path {
			change = replaceSelection
			break
		}
	}
	if change == replaceSelection || p.memberSelection == nil {
		p.memberSelection = make(map[string]bool)
	}
	if change == subtractSelection || change == toggleSelection && p.memberSelection[row.id] {
		delete(p.memberSelection, row.id)
	} else {
		p.memberSelection[row.id] = true
	}
	invalidate(p.list)
}

func (a *app) editLayerMember(row layerTreeRow, id int) {
	member := row.orderMember()
	key, selected := a.layers.key, a.layers.selected()
	if member == nil || selected.id != row.id || !a.canOrderLayerMember(row) {
		return
	}
	if a.saveInlineBefore(func() {
		if a.layers.key == key {
			a.editLayerMember(row, id)
		}
	}) {
		return
	}
	path := parentLayerRowID(row.id)
	operation, neighbor := objectOrderRequest(id, member.FrontNeighbor, member.BackNeighbor)
	extract := id == idObjectExtractGroupMember && member.Extractable
	if id == idObjectUngroup && row.item.Kind == "object_group" {
		operation, neighbor = "ungroup_objects", 0
	} else if extract {
		operation = "extract_group_member"
	} else if neighbor == 0 {
		return
	}
	setFocus.Call(a.window)
	a.runObjectEdit(key.source, objectEditRequest{
		Operation: operation, Token: member.Token, OrderNeighbor: neighbor,
		OrderGroup: row.rootObject, OrderGroupPath: path, RetainSelection: extract && parentLayerRowID(path) == "",
	})
}

func (a *app) restoreOrderedLayerMember(edit *layerMemberEdit, forward bool) {
	p, v := &a.layers, a.view
	if edit == nil || v.page != edit.page || a.visibleRightAuxiliary() != auxiliaryLayers ||
		p.key.tab != a.activeTab || p.key.generation != v.generation {
		return
	}
	location := edit.before
	if forward {
		location = edit.after
	}
	if p.folded == nil {
		p.folded = make(map[string]bool)
	}
	for id := location.group; id != ""; id = parentLayerRowID(id) {
		p.folded[id] = false
	}
	p.orderFocus = location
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
	p.memberSelection = make(map[string]bool)
	for i, row := range p.rows {
		if row.item == nil || parentLayerRowID(row.id) != location.group {
			continue
		}
		token := row.paintToken()
		if token == location.token {
			sendMessage.Call(p.list, 0x0186, uintptr(i), 0) // LB_SETCURSEL
			a.scrollPanes[p.list].reflow()
		}
		if token == location.token || slices.Contains(location.tokens, token) {
			p.memberSelection[row.id] = true
		}
	}
	invalidate(p.list)
}
