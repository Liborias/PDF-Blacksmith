package main

import (
	"maps"
	"slices"
	"strconv"
	"unsafe"
)

const (
	idToggleLayers = 238
	idLayerTree    = 239
)

type pageInventory struct {
	Items   []inventoryItem
	Layers  []inventoryLayer
	Limited bool
}

func (node *inventoryItem) selectionObject() int {
	if node.SelectionGroup > 0 { return node.SelectionGroup }
	return node.Object
}

type inventoryItem struct {
	MemberText int `json:"member_text"`
	SelectionGroup int `json:"selection_group"`
	TextGroup bool `json:"text_group,omitempty"`
	ID, Kind, Name string
	GroupNumber uint64 `json:"group_number"`
	MemberOrder *layerMemberOrder `json:"member_order"`
	InsertGroups []int `json:"insert_groups"`
	PaintPosition int `json:"paint_position"`
	GroupNext int `json:"group_next"`
	Object, Text   int // Existing object and text probe tokens in this page revision.
	Layers         []string
	Children       []inventoryItem
}

type inventoryLayer struct {
	ID, Name, State string
	Locked          bool
}

type inventoryTarget struct{ object, text int }

type layerTreeRow struct {
	id, label string
	depth     int
	rootObject int
	branch    bool
	item      *inventoryItem
	shortLabel, state string // PDF layer state; presentation only.
	locked bool
}

type layerPageKey struct {
	tab                *documentTab
	source, generation int
}

type layersPanel struct {
	horizontal *panelScrollbar
	extent int
	pressedBranch, foldedFocus string
	sidebar, toggle, heading, status, list uintptr
	help uintptr
	key                                    layerPageKey
	model                                  *pageInventory
	requested, failed                      bool
	rows                                   []layerTreeRow
	hoverLabel                             string
	orderFocus                            layerMemberLocation
	memberSelection                       map[string]bool
	drag                                  layerTreeDrag
	folded                                 map[string]bool
	objects, text                          map[int]bool
}

func (a *app) buildLayersPanel() {
	p := &a.layers
	a.controlParent = 0
	p.toggle = a.shellButton(uiLayers, idToggleLayers, sidebarRailWidth, 0x04000000)
	a.controlParent = p.sidebar
	p.heading = a.uiLabel(uiLayersAndObjects, 0, 0, 1, true)
	a.panelLabels[p.heading] = true
	p.status = a.label("", 0, 0, 1, false)
	a.panelLabels[p.status] = true
	// A fixed explanation band follows the same presentation policy as
	// the other auxiliary panels, without adding fake command buttons.
	p.help=a.add("STATIC","",0,0,0,1,1,0,0,a.normalFont)
	a.panelLabels[p.help]=true
	a.setLayerHelp(layerHelpDefault)
	const style = 0x0001 | 0x0010 | 0x0040 | 0x0100 // Notify, owner draw, strings, partial rows.
	p.list = a.add("LISTBOX", "", idLayerTree, 0, 0, 1, 1, wsTabstop|style, 0, a.normalFont)
	a.bindUILabel(p.list, uiLayersAndObjects)
	a.bindUIHelp(p.list, uiLayerTreeHelp)
	sendMessage.Call(p.list, 0x01a0, 0, uintptr(a.scale(24))) // LB_SETITEMHEIGHT
	a.addScrollPane(p.list, a.scale(24), true)
	p.horizontal = a.addPanelScrollbar(p.sidebar, func(x int) {
		bar := p.horizontal
		bar.position = x
		a.clearLayerRowTooltip()
		invalidate(bar.handle)
		invalidate(p.list)
	})
	p.horizontal.horizontal = true
	a.controlParent = 0
}

func (a *app) layoutLayers() {
	p, area := &a.layers, a.rightAuxArea
	pane := a.scrollPanes[p.list]
	if pane == nil {
		return
	}
	width, height := int(area.right-area.left), int(area.bottom-area.top)
	wasShown := pane.shown
	show := width > 0 && a.visibleRightAuxiliary() == auxiliaryLayers
	if !show {
		a.cancelLayerDrag()
		a.clearLayerRowTooltip()
		showControl(p.horizontal.handle, false)
		pane.arrange(rect{}, false)
		showControl(p.sidebar, false)
		return
	}
	place(p.sidebar, int(area.left), int(area.top), width, height)
	d := a.scale
	margin := min(d(12), width/10)
	heading:=uiLayersAndObjects
	if a.captionWidth(a.uiText(heading),a.labelFont)>width-2*margin { heading=uiLayers }
	setText(p.heading,a.uiText(heading))
	a.setTooltip(p.heading,a.uiText(uiLayersAndObjects))
	place(p.heading, margin, d(8), width-2*margin, d(22))
	place(p.status, margin, d(34), width-2*margin, d(22))
	listTop,helpVisible:=layerHelpLayout(width-2*margin,height-margin,d(62),d(60),d(24),d(120))
	if helpVisible { place(p.help,margin,d(59),width-2*margin,d(56)) }
	showControl(p.help,helpVisible)
	bottom:=max(listTop,height-margin)
	if height-margin<=listTop || len(p.rows)==0 { a.clearLayerRowTooltip() }
	shown := len(p.rows) > 0 && bottom > listTop
	w, h := layerViewport(width-2*margin, bottom-listTop, p.extent, len(p.rows), pane.lineHeight, d(14), d(16))
	bar := p.horizontal
	if h < bottom-listTop && shown {
		place(bar.handle, margin, listTop+h, w, d(14))
	}
	old := bar.position
	bar.update(p.extent, w, old, shown && h < bottom-listTop)
	pane.arrange(rect{int32(margin), int32(listTop), int32(width-margin), int32(listTop+h)}, shown)
	if old != bar.position {
		a.clearLayerRowTooltip()
		invalidate(p.list)
	}
	showControl(p.sidebar, true)
	if !wasShown && shown && len(p.memberSelection) == 0 {
		a.revealCanvasLayer(nil, nil)
	}
}

func (a *app) syncLayersPage() {
	p, v := &a.layers, a.view
	var next layerPageKey
	if v.ready() {
		next = layerPageKey{a.activeTab, v.order[v.page], v.generation}
	}
	if p.key == next {
		return
	}
	a.cancelLayerDrag()
	a.clearLayerRowTooltip()
	visible := a.visibleRightAuxiliary() == auxiliaryLayers
	needsReset := visible || p.requested || len(p.rows) > 0
	p.key, p.model = next, nil
	p.orderFocus = layerMemberLocation{}
	p.memberSelection = nil
	p.requested, p.failed, p.folded = false, false, nil
	p.objects, p.text = nil, nil
	if needsReset {
		a.rebuildLayerRows(false)
	}
}

func (v *documentView) scheduleLayers() bool {
	a := v.app
	p := &a.layers
	if v.secondary || a.visibleRightAuxiliary() != auxiliaryLayers || p.requested || p.key.source == 0 {
		return false
	}
	p.requested = true
	a.setUIMessage(p.status, uiLayerReading)
	req := v.request("page_inventory")
	req.View.Page = p.key.source
	v.launch(req, p.key.source, 0, true, nil)
	return true
}

func (a *app) finishLayers(job readerJob) {
	p := &a.layers
	if p.key != (layerPageKey{a.activeTab, job.page, job.generation}) {
		return
	}
	p.failed = job.result.Status != "ok" || job.result.View == nil || job.result.View.Inventory == nil
	if !p.failed {
		p.model = job.result.View.Inventory
	}
	a.rebuildLayerRows(false)
	a.syncLayerSelection()
	a.focusOrderedLayerMember()
}

func (a *app) rebuildLayerRows(keepPosition bool) {
	p := &a.layers
	if p.list == 0 {
		return
	}
	a.clearLayerRowTooltip()
	selected := p.selected()
	if !keepPosition {
		p.foldedFocus = ""
	} else if selected.id != "" {
		p.foldedFocus = selected.id
	}
	_, _, top := a.scrollPanes[p.list].lines()
	p.rows = nil
	switch {
	case p.failed:
		a.setUIMessage(p.status, uiLayerReadError)
	case p.model == nil:
		a.setUIMessage(p.status, uiLayerReading)
	default:
		title := uiLayerPage
		if p.model.Limited {
			title = uiLayerPageLimited
		}
		a.setUIMessage(p.status, title, a.view.page+1)
		a.appendLayerRows()
	}
	sendMessage.Call(p.list, 0x000b, 0, 0)                                          // WM_SETREDRAW
	sendMessage.Call(p.list, 0x0184, 0, 0)                                          // LB_RESETCONTENT
	sendMessage.Call(p.list, 0x01a8, uintptr(len(p.rows)), uintptr(96*len(p.rows))) // LB_INITSTORAGE
	p.extent = 0
	if !keepPosition {
		p.horizontal.position = 0
	}
	chosen := -1
	for index, row := range p.rows {
		sendMessage.Call(p.list, 0x0180, 0, uintptr(unsafe.Pointer(wideString(row.label)))) // LB_ADDSTRING
		p.extent = max(p.extent, a.layerRowExtent(row))
		if keepPosition && row.id == p.foldedFocus {
			chosen = index
		}
	}
	if chosen >= 0 {
		p.foldedFocus = ""
		sendMessage.Call(p.list, 0x0186, uintptr(chosen), 0) // LB_SETCURSEL
	}
	if keepPosition {
		sendMessage.Call(p.list, 0x0197, uintptr(max(0, min(top, len(p.rows)-1))), 0) // LB_SETTOPINDEX
	}
	sendMessage.Call(p.list, 0x000b, 1, 0)
	a.layoutLayers()
	a.scrollPanes[p.list].reflow()
	invalidate(p.list)
}

func (a *app) appendLayerRows() {
	p, model := &a.layers, a.layers.model
	names := make(map[string]string, len(model.Layers))
	if len(model.Layers) > 0 {
		p.rows = append(p.rows, layerTreeRow{id: "layers", label: a.uiText(uiPDFLayers), branch: true})
	}
	for number, layer := range model.Layers {
		name := layer.Name
		if name == "" {
			name = a.uiText(uiLayers) + " " + strconv.Itoa(number+1)
		}
		names[layer.ID] = name
		if p.folded["layers"] {
			continue
		}
		state := uiLayerStateUnknown
		switch layer.State {
		case "on":
			state = uiLayerStateOn
		case "off":
			state = uiLayerStateOff
		}
		caption := name + " · " + a.uiText(state)
		if layer.Locked {
			caption += " · " + a.uiText(uiLayerLocked)
		}
		shortLabel:=name
		if layer.State!="on" && layer.State!="off" { shortLabel+=" · "+a.uiText(state) }
		p.rows = append(p.rows, layerTreeRow{id: "ocg/" + layer.ID, label: caption, depth: 1, shortLabel:shortLabel,state:layer.State,locked:layer.Locked})
	}
	p.rows = append(p.rows, layerTreeRow{id: "art", label: a.uiText(uiLayerContents), branch: len(model.Items) > 0})
	if p.folded["art"] {
		return
	}
	if len(model.Items) == 0 {
		p.rows = append(p.rows, layerTreeRow{id: "empty", label: a.uiText(uiLayerEmpty), depth: 1})
		return
	}
	counts := make(map[string]int)
	var appendItems func([]inventoryItem, int, int, bool)
	appendItems = func(items []inventoryItem, depth, rootObject int, visible bool) {
		for index := len(items)-1; index >= 0; index-- {
			item := &items[index]
			counts[item.Kind]++
			row := layerTreeRow{id: item.ID, depth: depth, rootObject: rootObject, branch: len(item.Children) > 0, item: item}
			if visible {
				kindLabel:=layerItemNames[item.Kind]
				if kindLabel=="" { kindLabel=uiObjects }
				number := uint64(counts[item.Kind])
				if item.GroupNumber != 0 {
					number = item.GroupNumber
				}
				row.label = a.uiText(kindLabel) + " " + strconv.FormatUint(number, 10)
				if item.Kind == "object_group" && item.Name != "" {
					row.label = item.Name
				} else if item.Name != "" {
					row.label += " · " + item.Name
				}
				for _, id := range item.Layers {
					if name := names[id]; name != "" {
						row.label += " · " + name
					}
				}
				state := a.workingRowState(row)
                if state&workHidden != 0 {
                    row.label += " · " + a.uiText(uiWorkingHidden)
                }
                if state&workLocked != 0 {
                    row.label += " · " + a.uiText(uiWorkingLocked)
                }
				// Full text remains in the native list for accessibility.
				if row.orderMember() == nil && layerItemUnavailable(row.branch,item.selectionObject(),item.Text) {
					row.label += " · " + a.uiText(uiLayerItemUnavailable)
				}
				p.rows = append(p.rows, row)
			}
			childRoot := rootObject
			if depth == 1 {
				childRoot = item.Object
			}
			appendItems(item.Children, depth+1, childRoot, visible && !p.isFolded(row))
		}
	}
	appendItems(model.Items, 1, 0, true)
}

var layerItemNames = map[string]uiMessage{
	"path": uiVectorShape, "image": uiLayerImage, "form": uiPDFGroup, "group": uiLayerTransparencyGroup, "object_group": uiLayerObjectGroup,
	"text": uiText, "hidden_text": uiLayerHiddenText, "widget": uiLayerWidget, "shading": uiLayerShading,
}

func (p *layersPanel) selected() layerTreeRow {
	index, _, _ := sendMessage.Call(p.list, 0x0188, 0, 0) // LB_GETCURSEL
	if index >= uintptr(len(p.rows)) {
		return layerTreeRow{}
	}
	return p.rows[index]
}

func (a *app) layerOffset() int {
	if h := a.layers.horizontal; h != nil {
		return h.position
	}
	return 0
}

func (a *app) layerRowExtent(row layerTreeRow) int {
	d := a.scale
	font, label := a.normalFont, row.label
	if row.depth == 0 {
		font = a.labelFont
	}
	width := d(layerInset(row.depth)) + d(17) + d(4)
	if row.id == "layers" || row.id == "art" || row.item != nil {
		width += d(14) + d(5)
	}
	if row.item.workingActions() != 0 {
		width += d(2) + 2*d(23)
	}
	states := len(layerStateIcons(row.state, row.locked))
	if row.item != nil && row.item.Kind == "hidden_text" {
		states = 1
	}
	if states > 0 {
		width += states * (d(14) + d(5))
		if row.shortLabel != "" {
			label = row.shortLabel
		}
	}
	return width + max(d(24), a.captionWidth(label, font))
}

func (a *app) layerBranchHit(row layerTreeRow, bounds rect, x int32) bool {
	if !row.branch {
		return false
	}
	if a.layerShowWorkControls(row, bounds) {
		eye, _ := a.layerControlBounds(bounds)
		bounds.right = eye.left
	}
	if x < bounds.left || x >= bounds.right {
		return false
	}
	d, offset := a.scale, a.layerOffset()
	layout := layerBranchLayout(int(bounds.right-bounds.left), offset, d(layerInset(row.depth)), d(17), d(5), d(4), d(24))
	return layerChevronHit(layout, int(x-bounds.left)+offset, d(12))
}

func (a *app) drawLayerRow(item *buttonDraw) bool {
	p:=&a.layers
	if p.list==0 || item.handle!=p.list || item.controlType!=2 { return false }
	bounds:=item.bounds
	fillColor(item.dc,bounds,panelColor)
	if item.itemID>=uint32(len(p.rows)) { return true }
	row:=p.rows[item.itemID]
	selected:=p.memberSelection[row.id] || row.item!=nil && row.rootObject==0 && len(p.memberSelection)==0 && layerCanvasSelected(row.item.selectionObject(),row.item.Text,p.objects,p.text)
	unavailable:=row.item!=nil && row.orderMember()==nil && layerItemUnavailable(row.branch,row.item.selectionObject(),row.item.Text)
	// Native list focus is not equivalent to actual canvas selection.
	dragSource := p.drag.active && slices.ContainsFunc(p.drag.rows, func(source layerTreeRow) bool { return source.id == row.id })
	style:=a.auxiliaryRowStyle(item,unavailable || a.workingRowState(row)&workHidden!=0 || item.state&4!=0,selected || dragSource,false)
	fillColor(item.dc,bounds,style.fill)
	d:=a.scale
	if drop := p.drag.target; p.drag.active && drop.id == row.id {
		if drop.edge == 0 {
			rounded(item.dc, bounds, d(4), style.fill, selectionColor)
		} else {
			y := bounds.top
			if drop.edge > 0 {
				y = bounds.bottom-int32(max(1,d(2)))
			}
			fillColor(item.dc, rect{bounds.left, y, bounds.right, y+int32(max(1,d(2)))}, selectionColor)
		}
	}
	if style.accent && bounds.bottom-bounds.top>int32(d(4)) {
		fillColor(item.dc,rect{bounds.left,bounds.top+int32(d(2)),min(bounds.right,bounds.left+int32(max(1,d(2)))),bounds.bottom-int32(d(2))},selectionColor)
	}
	symbol:=""
	switch {
	case row.id=="layers" || row.id=="art": symbol="i-nav_objects"
	case row.item!=nil:
		symbol=layerTypeIcon(row.item.Kind)
	}
	states:=layerStateIcons(row.state,row.locked)
	if row.item!=nil && row.item.Kind=="hidden_text" {
		states=[]string{"i-guide_eye_off"}
	}
	stateWidth:=0
	if len(states)>0 { stateWidth=len(states)*d(14)+(len(states)-1)*d(5) }
	iconWidth:=0
	if symbol!="" { iconWidth=d(14) }
	width:=int(bounds.right-bounds.left)
    if a.layerShowWorkControls(row,bounds) {
		eye, lock := a.layerControlBounds(bounds)
		state := a.workingRowState(row)
		for _, control := range []struct {
			bounds  rect
			action  workingItemState
			off, on string
		}{
			{eye, workHidden, "i-guide_eye", "i-guide_eye_off"},
			{lock, workLocked, "i-guide_unlock", "i-guide_lock"},
		} {
			if row.item.workingActions()&control.action != 0 {
				symbol, foreground := control.off, style.ink
				if state&control.action != 0 {
					symbol, foreground = control.on, selectionColor
				}
				if control.action == workHidden && a.view.proofMode() {
					foreground = mutedColor
				}
				size := d(16)
				drawUIIcon(item.dc, symbol, (int(control.bounds.left+control.bounds.right)-size)/2,
					(int(bounds.top+bounds.bottom)-size)/2, size, foreground, style.fill)
			}
		}
        width = int(eye.left-bounds.left)
    }
	// Keep the background, focus, visibility and lock controls stationary.
	offset := a.layerOffset()
	bounds.left -= int32(offset)
	layout:=layoutBookmarkRow(width+offset,d(layerInset(row.depth)),d(17),iconWidth,d(5),d(4),d(24),stateWidth)
	if row.branch && layerChevronVisible(layout,d(12)) {
		drawTreeChevron(item.dc,bounds.left+int32(layout.branchLeft+d(6)),(bounds.top+bounds.bottom)/2,d(4),d(2),style.ink,p.isFolded(row))
	}
	y:=int(bounds.top+bounds.bottom)/2-d(14)/2
	tall:=bounds.bottom-bounds.top>=int32(d(14))
	if layout.iconLeft>=0 && tall {
		drawUIIcon(item.dc,symbol,int(bounds.left)+layout.iconLeft,y,d(14),style.ink,style.fill)
	}
	label:=row.label
	if layout.pageLeft>=0 && tall && len(states)>0 {
		if row.shortLabel!="" { label=row.shortLabel }
		for i,icon:=range states {
			drawUIIcon(item.dc,icon,int(bounds.left)+layout.pageLeft+i*(d(14)+d(5)),y,d(14),mutedColor,style.fill)
		}
	}
	font:=a.normalFont
	if row.depth==0 { font=a.labelFont }
	if layout.titleRight>layout.titleLeft {
		drawText(item.dc,label,rect{bounds.left+int32(layout.titleLeft),bounds.top,bounds.left+int32(layout.titleRight),bounds.bottom},font,style.ink,0x8000)
	}
	if item.state&16!=0 && item.state&4==0 { a.drawFocus(item.dc,item.bounds) }
	return true
}

func (p *layersPanel) isFolded(row layerTreeRow) bool {
	if folded, changed := p.folded[row.id]; changed {
		return folded
	}
	return row.item != nil
}

func (a *app) foldLayerRow(row layerTreeRow, folded bool) {
	p := &a.layers
	if !row.branch || p.isFolded(row) == folded {
		return
	}
	if p.folded == nil {
		p.folded = make(map[string]bool)
	}
	p.folded[row.id] = folded
	a.rebuildLayerRows(true)
}

func (a *app) layerShowWorkControls(row layerTreeRow, bounds rect) bool {
	return row.item.workingActions() != 0 && int(bounds.right-bounds.left) >= a.scale(112) && int(bounds.bottom-bounds.top) >= a.scale(16)
}

func (a *app) layerControlBounds(bounds rect) (rect, rect) {
	right := bounds.right - int32(a.scale(2))
	width := int32(a.scale(23))
	return rect{right - 2*width, bounds.top, right - width, bounds.bottom},
		rect{right - width, bounds.top, right, bounds.bottom}
}

func (p *layersPanel) rowAt(location uintptr) (layerTreeRow, rect, int) {
	index, _, _ := sendMessage.Call(p.list, 0x01a9, 0, location) // LB_ITEMFROMPOINT
	if index>>16 != 0 || index >= uintptr(len(p.rows)) {
		return layerTreeRow{}, rect{}, -1
	}
	var bounds, client rect
	getClientRect.Call(p.list, uintptr(unsafe.Pointer(&client)))
	if result, _, _ := sendMessage.Call(p.list, 0x0198, index, uintptr(unsafe.Pointer(&bounds))); int32(result) < 0 {
		return layerTreeRow{}, rect{}, -1
	}
	x, y := int32(int16(location)), int32(int16(location>>16))
	if !contains(bounds, x, y) || !contains(client, x, y) {
		return layerTreeRow{}, rect{}, -1
	}
	return p.rows[index], bounds, int(index)
}

func (a *app) layerMouseAction(location uintptr, menu bool) {
	p := &a.layers
	row, bounds, index := p.rowAt(location)
	if index < 0 {
		return
	}
	x, y := int32(int16(location)), int32(int16(location>>16))
	if menu {
		sendMessage.Call(p.list, 0x0186, uintptr(index), 0)
		if row.orderMember() != nil && !p.memberSelection[row.id] {
			a.selectLayerMember(row)
		}
		a.layerWorkMenu(row, point{x, y})
		return
	}
	if a.layerShowWorkControls(row,bounds) {
	eye, lock := a.layerControlBounds(bounds)
	switch {
	case row.item.workingActions()&workHidden != 0 && contains(eye, x, y):
		a.toggleWorkingLayer(row, workHidden)
		return
	case row.item.workingActions()&workLocked != 0 && contains(lock, x, y):
		a.toggleWorkingLayer(row, workLocked)
		return
	}
	}
	if row.branch && (row.item == nil || row.item.Object == 0 && row.orderMember() == nil || a.layerBranchHit(row, bounds, x)) {
		a.foldLayerRow(row, !p.isFolded(row))
	} else {
		a.selectLayerItem(row)
	}
}

func (a *app) layerKey(msg *winMessage) bool {
	if msg.window != a.layers.list || keyDown(0x12) {
		return false
	}
	if msg.wParam == 0x1b && (a.layers.drag.source.id != "" || a.layers.pressedBranch != "") {
		a.cancelLayerDrag()
		return true
	}
	if keyDown(0x11) {
		command, ok := viewShortcuts[documentShortcut{msg.wParam, keyDown(0x10)}]
		if ok && (command == docUndo || command == docRedo) {
			a.doDocumentCommand(a.view, command, false)
			return true
		}
	}
	row := a.layers.selected()
	if msg.wParam == 0x5d || msg.wParam == 0x79 && keyDown(0x10) { // Menu or Shift+F10.
		index, _, _ := sendMessage.Call(a.layers.list, 0x0188, 0, 0)
		var bounds rect
		sendMessage.Call(a.layers.list, 0x0198, index, uintptr(unsafe.Pointer(&bounds)))
		a.layerWorkMenu(row, point{bounds.left, bounds.bottom})
		return true
	}
	switch msg.wParam {
	case 0x0d, 0x20: // Enter or Space.
		if row.branch && (row.item == nil || row.item.Object == 0 && row.orderMember() == nil) {
			a.foldLayerRow(row, !a.layers.isFolded(row))
		} else {
			a.selectLayerItem(row)
		}
	case 0x25, 0x27: // Left or Right.
		a.foldLayerRow(row, msg.wParam == 0x25)
	default:
		return false
	}
	return true
}

func (a *app) selectLayerItem(row layerTreeRow) {
	node, v := row.item, a.view
	if row.orderMember() != nil {
		a.selectLayerMember(row)
		return
	}
	if node == nil || a.busy || v.overview || !v.ready() || (node.workingActions() == 0 && node.SelectionGroup == 0) || a.workingRowState(row) != 0 || (node.SelectionGroup > 0 && v.workingPages[a.layers.key.source][inventoryTarget{object:node.SelectionGroup}] != 0) {
		return
	}
	a.layers.memberSelection = nil
	invalidate(a.layers.list)
	pick := v.canvasPick()
	pick.source, pick.mode, pick.inventory = a.layers.key.source, textObject, inventoryTarget{node.selectionObject(), node.Text}
	pick.automatic = true
	pick.combined = pick.change != replaceSelection && v.hasCanvasSelection(pick)
	v.dispatchCanvasSelection(pick)
}

func (a *app) syncLayerSelection() {
	p, v := &a.layers, a.view
	if p.model == nil || p.key.tab != a.activeTab || p.key.generation != v.generation || a.visibleRightAuxiliary() != auxiliaryLayers {
		return
	}
	state := v.captureCanvasSelection()
	objects, texts := make(map[int]bool), make(map[int]bool)
	if state.pick.source == p.key.source {
		items, glyphs, page := state.objects, state.flow.glyphs(), state.text
		if state.mixed.pick.source != 0 {
			items, glyphs, page = state.mixed.items, state.mixed.glyphs, state.mixed.text
		}
		for _, item := range items {
			objects[item.Token] = true
		}
		for _, glyph := range glyphs {
			if owner := page.Objects[glyph.run].SelectionGroup; owner > 0 {
				objects[owner] = true
				continue
			}
			if owner := page.Objects[glyph.run].GroupOwner; owner > 0 {
				objects[owner] = true
			}
			if token := page.Objects[glyph.run].BlockToken; token != 0 {
				texts[token] = true
			}
		}
	}
	if !maps.Equal(p.objects, objects) || !maps.Equal(p.text, texts) {
		previousObjects, previousText := p.objects, p.text
		p.objects, p.text = objects, texts
		p.memberSelection = nil
		a.revealCanvasLayer(previousObjects, previousText)
		invalidate(p.list)
	}
}

// Reveal the newly added row of a multi-selection. Do not select or focus
// the LISTBOX: the document keeps its active tool and keyboard focus.
func (a *app) revealCanvasLayer(oldObjects, oldText map[int]bool) {
	p := &a.layers
	pane := a.scrollPanes[p.list]
	if pane == nil || !pane.shown || pane.lineHeight <= 0 || p.drag.active || len(p.objects)+len(p.text) == 0 {
		return
	}
	if p.folded["art"] {
		p.folded["art"] = false
		a.rebuildLayerRows(true)
	}
	index := -1
	for i, row := range p.rows {
		if row.rootObject != 0 || row.item == nil {
			continue
		}
		o, t := row.item.selectionObject(), row.item.Text
		if !layerCanvasSelected(o, t, p.objects, p.text) {
			continue
		}
		if index < 0 {
			index = i
		}
		if !layerCanvasSelected(o, t, oldObjects, oldText) {
			index = i
			break
		}
	}
	if index < 0 {
		return
	}
	total, visible, top := pane.lines()
	if index >= total {
		return
	}
	if index < top || index >= top+visible {
		pane.scrollTo(max(0, min(index-visible/2, total-visible)))
		pane.syncScrollbar()
		a.clearLayerRowTooltip()
	}
	if bar := p.horizontal; bar != nil && bar.position > a.scale(layerInset(p.rows[index].depth)) {
		bar.setPosition(0)
	}
}
