package main

import (
	"strings"
	"unicode/utf8"
)

func (e *objectEditor) canGroup() bool {
	if len(e.items) < 2 || e.hasWidgets() {
		return false
	}
	selected := make(map[int]bool, len(e.items))
	for _, item := range e.items {
		selected[item.Token] = true
	}
	links := 0
	for _, item := range e.items {
		if selected[item.GroupNeighbor] {
			links++
		}
	}
	return links == len(e.items)-1
}

func (e *objectEditor) canUngroup() bool {
	return len(e.items) == 1 && e.selected.ObjectGroup
}

func (a *app) editObjectGroup(id int) {
	e, v := &a.objects, a.view
	if a.busy || a.full || !v.ready() || e.crop.active || e.page == nil ||
		e.source < 1 || e.source > len(v.rotations) || e.pick.generation != v.generation || e.pick.box != v.box() {
		return
	}
	if id == idObjectDeleteGroup && e.canUngroup() {
		setFocus.Call(a.window)
		a.runObjectEdit(e.source, objectEditRequest{Operation: "delete", Token: e.selected.Token})
	} else if id == idObjectRenameGroup && e.canUngroup() {
		a.renameSelectedGroup()
	} else if id == idObjectUngroup && e.canUngroup() {
		a.runObjectEdit(e.source, objectEditRequest{
			Operation: "ungroup_objects", Token: e.selected.Token, RetainSelection: true,
		})
	} else if id == idObjectGroup && e.canGroup() {
		a.runObjectEdit(e.source, objectEditRequest{
			Operation: "group_objects", Tokens: e.tokens(), RetainSelection: true,
		})
	}
}

func (a *app) renameSelectedGroup() {
	v, e := a.view, &a.objects
	tab, generation, source, token := a.activeTab, v.generation, e.source, e.selected.Token
	current, name := e.selected.GroupName, e.selected.GroupName
	const nameLimit = 160
	a.showTextEntryDialog(&textEntryDialog{
		title: a.uiText(uiRenameObjectGroup),
		label: a.uiText(uiRenameObjectGroupHint),
		value: current,
		apply: a.uiText(uiApply),
		width: 370,
		limit: 2 * nameLimit,
		accept: func(value string) bool {
			value = strings.Join(strings.Fields(value), " ")
			if utf8.RuneCountInString(value) > nameLimit {
				return false
			}
			name = value
			return true
		},
	})
	if name == current || a.busy || a.activeTab != tab || v.generation != generation || !v.ready() {
		return
	}
	a.runObjectEdit(source, objectEditRequest{
		Operation: "rename_object_group", Token: token, GroupName: &name, RetainSelection: true,
	})
}
