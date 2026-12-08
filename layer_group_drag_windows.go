package main

import (
	"slices"
	"unsafe"
)

type layerGroupDrop struct {
	id   string
	edge int // Zero inserts into a group. A signed edge extracts to its parent.
}

type layerTreeDrag struct {
	key     layerPageKey
	source  layerTreeRow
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
	a.runObjectEdit(key.source, objectEditRequest{
		Operation: "insert_group_member", Token: source.paintToken(), TargetGroup: target.paintToken(),
		OrderGroup: source.rootObject, OrderGroupPath: parentLayerRowID(source.id),
	})
}

func (a *app) cancelLayerDrag() {
	p := &a.layers
	if p.drag.source.id == "" {
		return
	}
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
	if message == 0x0201 && wParam&(4|8) == 0 { // WM_LBUTTONDOWN without Shift or Ctrl.
		row, bounds, index := p.rowAt(location)
		member := row.orderMember()
		if index < 0 || row.item == nil || (len(row.item.InsertGroups) == 0 && (member == nil || !member.Extractable)) ||
			!a.canOrderLayerMember(row) {
			return false
		}
		if a.layerShowWorkControls(row, bounds) {
			eye, _ := a.layerControlBounds(bounds)
			if mouse.x >= eye.left {
				return false
			}
		}
		if row.branch && int(mouse.x-bounds.left) < a.layerIndent(row, int(bounds.right-bounds.left))+a.scale(17) {
			return false
		}
		setFocus.Call(p.list)
		p.drag = layerTreeDrag{key: p.key, source: row, start: mouse}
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
		drop, _ := a.layerDropAt(drag.source, location)
		if !drag.active || drop != drag.target {
			p.drag.active, p.drag.target = true, drop
			invalidate(p.list)
		}
		if drop.id == "" {
			a.scrollLayerDrag(mouse)
		}
		user32.NewProc("ClientToScreen").Call(p.list, uintptr(unsafe.Pointer(&mouse)))
		if !drag.active {
			a.showLayerDragPreview(drag.source, mouse)
		} else {
			p.drag.preview.move(mouse)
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
		drop, target := a.layerDropAt(drag.source, location)
		if drop.edge != 0 {
			for i, row := range p.rows {
				if row.id == drag.source.id {
					sendMessage.Call(p.list, 0x0186, uintptr(i), 0)
					a.editLayerMember(drag.source, idObjectExtractGroupMember)
					break
				}
			}
		} else if drop.id != "" {
			a.insertLayerMember(drag.source, target)
		}
		return true
	case 0x0215, 0x001f: // WM_CAPTURECHANGED, WM_CANCELMODE.
		a.cancelLayerDrag()
	}
	return false
}

func (a *app) layerDropAt(source layerTreeRow, location uintptr) (layerGroupDrop, layerTreeRow) {
	row, bounds, index := a.layers.rowAt(location)
	if index < 0 {
		return layerGroupDrop{}, layerTreeRow{}
	}
	y := int32(int16(location >> 16))
	band := (bounds.bottom - bounds.top) / 4
	edge := 0
	if y < bounds.top+band {
		edge = -1
	} else if y >= bounds.bottom-band {
		edge = 1
	}
	if edge != 0 && row.id == parentLayerRowID(source.id) && a.canOrderLayerMember(source) {
		if member := source.orderMember(); member != nil && member.Extractable {
			return layerGroupDrop{row.id, edge}, row
		}
	}
	if edge == 0 && a.canInsertLayerMember(source, row) {
		return layerGroupDrop{id: row.id}, row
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

func (a *app) showLayerDragPreview(row layerTreeRow, screen point) {
	d := a.scale
	width := min(d(280), max(d(110), a.captionWidth(row.label, a.normalFont)+d(39)))
	size := point{int32(width), int32(d(28))}
	a.layers.drag.preview.show(a.window, screen, size, int32(d(12)), int32(d(5)), func(dc uintptr) {
		fillColor(dc, rect{right: size.x, bottom: size.y}, panelColor)
		drawUIIcon(dc, layerTypeIcon(row.item.Kind), d(8), d(7), d(14), selectionColor, panelColor)
		drawText(dc, row.label, rect{int32(d(29)), 0, size.x - int32(d(6)), size.y}, a.normalFont, textColor, 0x8000)
	})
}
