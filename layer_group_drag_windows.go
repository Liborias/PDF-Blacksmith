package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unsafe"
)

type layerGroupDrop struct {
	id   string
	edge int // Zero inserts into a group. Negative is above the row, positive below.
}

type layerTreeDrag struct {
	key     layerPageKey
	source  layerTreeRow
	rows    []layerTreeRow
	start   point
	active  bool
	target  layerGroupDrop
	preview dragPreview
}

func (row layerTreeRow) paintToken() int {
	if row.item == nil {
		return 0
	}
	if member := row.orderMember(); member != nil {
		return member.Token
	}
	return row.item.Object
}

func (a *app) layerInsertionTargets(source layerTreeRow) []layerTreeRow {
	if source.item == nil || len(source.item.InsertGroups) == 0 {
		return nil
	}
	var targets []layerTreeRow
	path := parentLayerRowID(source.id)
	for _, row := range a.layers.rows {
		if row.item != nil && row.item.Kind == "object_group" && parentLayerRowID(row.id) == path &&
			slices.Contains(source.item.InsertGroups, row.paintToken()) {
			targets = append(targets, row)
		}
	}
	return targets
}

func (a *app) canInsertLayerMember(source, target layerTreeRow) bool {
	return source.item != nil && target.item != nil && target.item.Kind == "object_group" &&
		parentLayerRowID(source.id) == parentLayerRowID(target.id) &&
		slices.Contains(source.item.InsertGroups, target.paintToken()) &&
		a.canOrderLayerMember(source) && a.canOrderLayerMember(target)
}

func (a *app) insertLayerMember(source, target layerTreeRow) {
	if !a.canInsertLayerMember(source, target) {
		return
	}
	key := a.layers.key
	if a.saveInlineBefore(func() {
		if a.layers.key == key {
			a.insertLayerMember(source, target)
		}
	}) {
		return
	}
	setFocus.Call(a.window)
	a.runObjectEdit(key.source, objectEditRequest{Operation: "insert_group_member", Token: source.paintToken(),
		OrderGroup: source.rootObject, OrderGroupPath: parentLayerRowID(source.id), TargetGroup: target.paintToken()})
}

func (row layerTreeRow) dragToken() int {
	if row.item == nil || row.item.Kind == "widget" {
		return 0
	}
	if row.item.Kind == "text" {
		if row.rootObject != 0 {
			return row.item.MemberText
		}
		return row.item.Text
	}
	return row.paintToken()
}

func (a *app) layerDragRows(source layerTreeRow) ([]layerTreeRow, bool) {
	p := &a.layers
	if source.dragToken() <= 0 || !a.canOrderLayerMember(source) {
		return nil, false
	}
	chosen := func(row layerTreeRow) bool { return p.memberSelection[row.id] }
	count := len(p.memberSelection)
	if count == 0 && source.rootObject == 0 {
		chosen = func(row layerTreeRow) bool {
			return row.item != nil && row.rootObject == 0 &&
				(row.item.Object > 0 && p.objects[row.item.Object] || row.item.Text > 0 && p.text[row.item.Text])
		}
		count = len(p.objects) + len(p.text)
	}
	if count < 2 || !chosen(source) {
		return []layerTreeRow{source}, true
	}
	rows := make([]layerTreeRow, 0, count)
	for _, row := range p.rows {
		if chosen(row) {
			if row.dragToken() <= 0 || parentLayerRowID(row.id) != parentLayerRowID(source.id) || !a.canOrderLayerMember(row) {
				return nil, true
			}
			rows = append(rows, row)
		}
	}
	if len(rows) != count {
		return nil, true
	}
	slices.SortFunc(rows, func(a, b layerTreeRow) int { return cmp.Compare(a.dragToken(), b.dragToken()) })
	return rows, true
}

func (a *app) validLayerDrop(rows []layerTreeRow, target layerTreeRow, edge int) bool {
	if len(rows) == 0 || target.dragToken() <= 0 || !a.canOrderLayerMember(target) ||
		edge == 0 && target.item.Kind != "object_group" {
		return false
	}
	// The panel is front-to-back, the PDF content stream is back-to-front.
	root := func(r layerTreeRow) int {
		if r.rootObject > 0 {
			return r.rootObject
		}
		return r.dragToken()
	}
	lo, hi := root(target), root(target)
	for _, row := range rows {
		lo, hi = min(lo, root(row)), max(hi, root(row))
		if row.dragToken() <= 0 || !a.canOrderLayerMember(row) || target.id == row.id ||
			strings.HasPrefix(target.id, row.id+"/") || edge == 0 && parentLayerRowID(row.id) == target.id {
			return false
		}
	}
	for key, state := range a.view.workingPages[a.layers.key.source] {
		if token := max(key.object, key.text); state != 0 && token >= lo && token <= hi {
			return false
		}
	}
	return true
}

func (a *app) dropLayerRows(source layerTreeRow, rows []layerTreeRow, target layerTreeRow, edge int) {
	if !a.validLayerDrop(rows, target, edge) {
		return
	}
	key := a.layers.key
	if a.saveInlineBefore(func() {
		if a.layers.key == key {
			a.dropLayerRows(source, rows, target, edge)
		}
	}) {
		return
	}
	edit := objectEditRequest{Operation: "move_layers", Token: source.dragToken(), OrderGroup: source.rootObject,
		OrderGroupPath: parentLayerRowID(source.id), OrderNeighbor: target.dragToken(),
		DropParent: parentLayerRowID(target.id), DropEdge: edge, RetainSelection: edge != 0 && target.rootObject == 0}
	for _, row := range rows {
		edit.Tokens = append(edit.Tokens, row.dragToken())
	}
	setFocus.Call(a.window)
	a.runObjectEdit(key.source, edit)
}

func (a *app) cancelLayerDrag() {
	p := &a.layers
	if p.drag.source.id == "" && p.pressedBranch == "" {
		return
	}
	p.pressedBranch = ""
	p.drag.preview.close()
	p.drag = layerTreeDrag{}
	capture, _, _ := user32.NewProc("GetCapture").Call()
	if capture == p.list {
		user32.NewProc("ReleaseCapture").Call()
	}
	invalidate(p.list)
}

func (a *app) layerDragMouse(message uint32, wParam, location uintptr) bool {
	p := &a.layers
	mouse := point{int32(int16(location)), int32(int16(location >> 16))}
	// A disclosure click must not overwrite the native list selection.
	if message == 0x0201 {
		row, bounds, index := p.rowAt(location)
		if index >= 0 && a.layerBranchHit(row, bounds, mouse.x) {
			p.pressedBranch = row.id
			user32.NewProc("SetCapture").Call(p.list)
			return true
		}
	}
	if p.pressedBranch != "" {
		switch message {
		case 0x0215: // WM_CAPTURECHANGED
			p.pressedBranch = ""
		case 0x001f: // WM_CANCELMODE
			a.cancelLayerDrag()
		case 0x0202:
			id := p.pressedBranch
			p.pressedBranch = ""
			user32.NewProc("ReleaseCapture").Call()
			row, bounds, index := p.rowAt(location)
			if index >= 0 && row.id == id && a.layerBranchHit(row, bounds, mouse.x) {
				a.foldLayerRow(row, !p.isFolded(row))
			}
			return true
		case 0x0200:
			return true
		}
	}
	if message == 0x0201 && wParam&(4|8) == 0 { // WM_LBUTTONDOWN without Shift or Ctrl.
		row, bounds, index := p.rowAt(location)
		if index < 0 || row.item == nil {
			return false
		}
		if a.layerShowWorkControls(row, bounds) {
			eye, _ := a.layerControlBounds(bounds)
			if mouse.x >= eye.left {
				return false
			}
		}
		if row.branch && int(mouse.x-bounds.left) < a.scale(layerInset(row.depth))+a.scale(17)-a.layerOffset() {
			return false
		}
		rows, available := a.layerDragRows(row)
		if !available {
			return false
		}
		setFocus.Call(p.list)
		p.drag = layerTreeDrag{key: p.key, source: row, rows: rows, start: mouse}
		user32.NewProc("SetCapture").Call(p.list)
		return true
	}

	drag := p.drag
	if drag.source.id == "" {
		return false
	}
	switch message {
	case 0x0200: // WM_MOUSEMOVE
		if drag.key != p.key || wParam&1 == 0 {
			a.cancelLayerDrag()
			return true
		}
		lim := int32(a.scale(5))
		dx, dy := mouse.x-drag.start.x, mouse.y-drag.start.y
		if !drag.active && dx > -lim && dx < lim && dy > -lim && dy < lim {
			return true
		}
		a.clearLayerRowTooltip()
		drop, _ := a.layerDropAt(drag.rows, location)
		if !drag.active || drop != drag.target {
			p.drag.active, p.drag.target = true, drop
			invalidate(p.list)
		}
		a.scrollLayerDrag(mouse)
		user32.NewProc("ClientToScreen").Call(p.list, uintptr(unsafe.Pointer(&mouse)))
		if len(drag.rows) != 0 {
			if !drag.active {
				a.showLayerDragPreview(drag.source, len(drag.rows), mouse)
			} else {
				p.drag.preview.move(mouse)
			}
		}
		return true
	case 0x0202: // WM_LBUTTONUP
		a.cancelLayerDrag()
		if drag.key != p.key {
			return true
		}
		if !drag.active {
			row, _, index := p.rowAt(location)
			if index >= 0 && row.id == drag.source.id {
				sendMessage.Call(p.list, 0x0186, uintptr(index), 0) // LB_SETCURSEL
				a.layerMouseAction(location, false)
			}
			return true
		}
		drop, target := a.layerDropAt(drag.rows, location)
		if drop.id != "" {
			a.dropLayerRows(drag.source, drag.rows, target, drop.edge)
		}
		return true
	case 0x0215, 0x001f: // WM_CAPTURECHANGED, WM_CANCELMODE.
		a.cancelLayerDrag()
	}
	return false
}

func (a *app) layerDropAt(rows []layerTreeRow, location uintptr) (layerGroupDrop, layerTreeRow) {
	row, bounds, index := a.layers.rowAt(location)
	if index < 0 {
		return layerGroupDrop{}, layerTreeRow{}
	}
	y := int32(int16(location >> 16))
	band := (bounds.bottom - bounds.top) / 4
	// Both sides of the divider above the first content row mean "in front".
	if row.id == "art" && y >= bounds.bottom-band && index+1 < len(a.layers.rows) {
		next := a.layers.rows[index+1]
		if next.depth == 1 && a.validLayerDrop(rows, next, -1) {
			return layerGroupDrop{next.id, -1}, next
		}
		return layerGroupDrop{}, layerTreeRow{}
	}
	edge := 0
	if row.item != nil && row.item.Kind != "object_group" {
		edge = 1
		if y < (bounds.top+bounds.bottom)/2 {
			edge = -1
		}
	} else if y < bounds.top+band {
		edge = -1
	} else if y >= bounds.bottom-band {
		edge = 1
	}
	if a.validLayerDrop(rows, row, edge) {
		return layerGroupDrop{row.id, edge}, row
	}
	return layerGroupDrop{}, layerTreeRow{}
}

func (a *app) scrollLayerDrag(mouse point) {
	pane := a.scrollPanes[a.layers.list]
	var client rect
	getClientRect.Call(a.layers.list, uintptr(unsafe.Pointer(&client)))
	if mouse.x < 0 || mouse.x >= client.right {
		return
	}
	total, visible, top := pane.lines()
	edge := int32(a.scale(10))
	if mouse.y >= -edge && mouse.y < edge && top > 0 {
		pane.scrollTo(top - 1)
	} else if mouse.y >= client.bottom-edge && mouse.y < client.bottom+edge && top+visible < total {
		pane.scrollTo(top + 1)
	}
}

func (a *app) showLayerDragPreview(row layerTreeRow, count int, screen point) {
	d := a.scale
	label := row.label
	if count > 1 {
		label = fmt.Sprintf("%s (+%d)", label, count-1)
	}
	width := min(d(280), max(d(110), a.captionWidth(label, a.normalFont)+d(39)))
	size := point{int32(width), int32(d(28))}
	a.layers.drag.preview.show(a.window, screen, size, int32(d(12)), int32(d(5)), func(dc uintptr) {
		fillColor(dc, rect{right: size.x, bottom: size.y}, panelColor)
		drawUIIcon(dc, layerTypeIcon(row.item.Kind), d(8), d(7), d(14), selectionColor, panelColor)
		drawText(dc, label, rect{int32(d(29)), 0, size.x - int32(d(6)), size.y}, a.normalFont, textColor, 0x8000)
	})
}
