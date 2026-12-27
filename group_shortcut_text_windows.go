package main

import (
	"reflect"
	"slices"
	"unicode/utf16"
)

type textGroupPlan struct {
	key       layerPageKey
	edit      objectEditRequest
	selection []glyphSelection
}

func completeGroupText(model *textPage, glyphs []layoutGlyph) []glyphSelection {
	if model == nil || len(glyphs) == 0 {
		return nil
	}
	seen := map[[2]int]bool{}
	counts := map[int]int{}
	blocks := map[int]bool{}
	for _, g := range glyphs {
		if g.run < 0 || g.run >= len(model.Objects) {
			return nil
		}
		r := model.Objects[g.run]
		k := [2]int{g.run, g.index}
		if !r.Editable || r.BlockToken <= 0 || g.index < 0 || g.index >= len(r.Glyphs) || seen[k] {
			return nil
		}
		seen[k] = true
		counts[g.run]++
		if r.Block != nil {
			blocks[r.Block.ID] = true
		}
	}
	for i, r := range model.Objects {
		if (counts[i] > 0 || r.Block != nil && blocks[r.Block.ID]) && counts[i] != len(r.Glyphs) {
			return nil
		}
	}
	return glyphSelectionFor(model, glyphs)
}

func (a *app) textGroupAction(layer bool) *textGroupPlan {
	v, e := a.view, &a.textTool.inline
	if v == nil || v.app != a || !v.ready() || a.busy || a.full || v.overview || a.focusedDocumentView() != v || a.objects.crop.active ||
		v.selection.active() || v.contentMove.pick.source != 0 || v.regionText != nil || v.objectProbe.next.source != 0 || v.objectProbe.flight.source != 0 || v.nativeText.next.source != 0 || v.nativeText.flight.source != 0 ||
		e.loading || e.layoutPosted || e.mouseSelecting || a.inlineDirty() {
		return nil
	}
	if e.visible {
		if !e.pristine {
			return nil
		}
		start, end := inlineSelection(e.handle)
		if start != 0 || end != len(utf16.Encode([]rune(e.original))) {
			return nil
		}
	}
	var row *inventoryItem
	if layer {
		row = a.layers.selected().item
		if row == nil || v.page < 0 || v.page >= len(v.order) || a.layers.key != (layerPageKey{a.activeTab, v.order[v.page], v.generation}) || v.workingPages[a.layers.key.source][row.workingTarget()] != 0 {
			return nil
		}
		current := a.layers.selected()
		if current.orderMember() != nil {
			return a.layerSubgroupPlan(current)
		}
		if row.TextGroup && row.Object > 0 && row.Text == 0 && a.layers.key.source > 0 && a.layers.key.source <= len(v.rotations) {
			return &textGroupPlan{key: a.layers.key, edit: objectEditRequest{Operation: "ungroup_objects", Token: row.Object}}
		}
	}
	s := v.captureCanvasSelection()
	if len(s.objects) != 0 && s.page == nil && s.mixed.pick.source == 0 {
		// An incomplete object selection can still carry the previous text flow.
		return nil
	}
	source := s.pick.source
	if source < 1 || source > len(v.rotations) || s.pick.box != v.box() || layer && source != a.layers.key.source {
		return nil
	}
	plan := &textGroupPlan{key: layerPageKey{a.activeTab, source, v.generation}}
	model, glyphs, items := s.text, s.flow.glyphs(), s.objects
	if s.mixed.pick.source != 0 {
		model, glyphs, items = s.mixed.text, s.mixed.glyphs, s.mixed.items
	}
	states := v.workingPages[source]
	matched := !layer
	for _, item := range items {
		if item.Token <= 0 || item.Kind == "widget" || states[inventoryTarget{object: item.Token}] != 0 {
			return nil
		}
		matched = matched || row.Object == item.Token
		plan.edit.Tokens = append(plan.edit.Tokens, item.Token)
	}
	if !layer && len(items) == 1 && items[0].TextGroup && len(glyphs) == 0 {
		plan.edit = objectEditRequest{Operation: "ungroup_objects", Token: items[0].Token}
		return plan
	}
	if parts, ok := captionMembers(model, glyphs, items); ok {
		for _, part := range parts {
			if states[inventoryTarget{object: part.Token}] != 0 {
				return nil
			}
			matched = matched || row.Object == part.Token
			if !slices.Contains(plan.edit.Tokens, part.Token) {
				plan.edit.Tokens = append(plan.edit.Tokens, part.Token)
			}
		}
		if !matched || len(plan.edit.Tokens) < 2 {
			return nil
		}
		plan.selection = parts
		plan.edit.Operation, plan.edit.Grouping = "group_objects", "caption"
		return plan
	}
	plan.selection = completeGroupText(model, glyphs)
	if len(plan.selection) == 0 || len(plan.selection)+len(items) < 2 {
		return nil
	}
	for _, part := range plan.selection {
		if states[inventoryTarget{text: part.Token}] != 0 {
			return nil
		}
		matched = matched || row.Text == part.Token
	}
	if !matched {
		return nil
	}
	plan.edit.Operation = "group_objects"
	return plan
}

func (p *textGroupPlan) command() (uiMessage, string) {
	if p.edit.Operation == "ungroup_objects" {
		return uiSplitSelection, "Ctrl+U"
	}
	return uiGroupSelection, "Ctrl+G"
}

func (a *app) runTextGroup(p *textGroupPlan) {
	v := a.view
	req := v.request("object_edit")
	source := p.key.source
	req.View.Page, req.View.Rotation = source, v.rotations[source-1]
	req.ObjectEdit, req.TextSelection = &p.edit, p.selection
	for target, state := range v.workingPages[source] {
		if state == 0 {
			continue
		}
		if target.object != 0 {
			req.View.BlockedObjects = append(req.View.BlockedObjects, target.object)
		}
		if target.text != 0 {
			req.View.BlockedText = append(req.View.BlockedText, target.text)
		}
	}
	label, _ := p.command()
	a.runDocumentDraft(req, a.uiText(label), 0)
}

// A native popup pumps messages. Recheck the page revision and membership on return.
func (a *app) groupPopup(v *documentView, layer bool, at point, width int, items []popupItem, icons ...string) int {
	if v != a.view {
		return a.trackPopupAt(at, width, items, icons...)
	}
	plan := a.textGroupAction(layer)
	if plan == nil {
		return a.trackPopupAt(at, width, items, icons...)
	}
	label, shortcut := plan.command()
	if len(icons) > 0 {
		icons = append(icons, "")
	}
	index := a.trackPopupAt(at, max(width, 280), append(items, popupItem{label: a.uiText(label), shortcut: shortcut}), icons...)
	if index != len(items) {
		return index
	}
	if reflect.DeepEqual(plan, a.textGroupAction(layer)) {
		a.runTextGroup(plan)
	}
	return -1
}

func (p *textGroupPlan) matchesGroupCommand(id int) bool {
	return p != nil && (id == idObjectGroup && p.edit.Operation == "group_objects" || id == idObjectUngroup && p.edit.Operation == "ungroup_objects")
}

// A caption may be selected as text, as its Form in Layers, or both.
// Its token always refers to the page paint, never to an editable text run.
func captionMembers(model *textPage, glyphs []layoutGlyph, items []pdfObject) ([]glyphSelection, bool) {
	var parts []glyphSelection
	byToken := map[int]int{}
	// Glyph indices restart at zero for every show in a transparency Form.
	// Use a single index space per occurrence, in probe order.
	offsets, sizes := map[int]int{}, map[int]int{}
	if model != nil && len(glyphs) != 0 {
		for i, r := range model.Objects {
			if r.GroupOwner > 0 {
				offsets[i] = sizes[r.GroupOwner]
				sizes[r.GroupOwner] += len(r.Glyphs)
			}
		}
	}
	for _, g := range glyphs {
		if model == nil || g.run < 0 || g.run >= len(model.Objects) {
			return nil, false
		}
		r := model.Objects[g.run]
		if r.GroupOwner <= 0 || g.index < 0 || g.index >= len(r.Glyphs) {
			return nil, false
		}
		n, found := byToken[r.GroupOwner]
		if !found {
			n = len(parts)
			byToken[r.GroupOwner] = n
			parts = append(parts, glyphSelection{Token: r.GroupOwner})
		}
		parts[n].Glyphs = append(parts[n].Glyphs, offsets[g.run]+g.index)
	}
	for _, item := range items {
		if !item.Caption {
			continue
		}
		if n, ok := byToken[item.Token]; ok {
			// A selected parent already includes all children, even if a
			// selection rectangle also hit only part of its glyphs.
			parts[n].Glyphs = nil
		} else {
			byToken[item.Token] = len(parts)
			parts = append(parts, glyphSelection{Token: item.Token})
		}
	}
	return parts, len(parts) > 0
}
