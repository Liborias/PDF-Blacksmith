package main

import (
	"fmt"
	"slices"
	"unsafe"
)

// Page editing context is deliberately limited to the primary thumbnail list
// in the page tool. Comparison and text editing keep their own input paths.
func (a *app) thumbnailContextReady(v *documentView) bool {
	return !a.readOnly && v != nil && v == a.view && !v.secondary && a.activeTab != nil &&
		!a.full && !a.busy && !a.comparisonVisible() && a.mode == idPagesTab &&
		v.ready() && !v.pageDrag.pressed && a.inlineCurrent() == nil
}

func (a *app) thumbnailContextInput(msg *winMessage) bool {
	v:=a.view
	if v==nil || msg.window!=v.pageList || a.mode!=idPagesTab || a.comparisonVisible() {
		return false
	}
	mouse:=msg.message==0x0204 || msg.message==0x0205
	contextKey:=msg.message==0x0100 && !keyDown(0x12) &&
		(msg.wParam==0x5d || msg.wParam==0x79 && keyDown(0x10))
	selectAll:=msg.message==0x0100 && msg.wParam=='A' && keyDown(0x11) && !keyDown(0x12) && !keyDown(0x10)
	if !mouse && !contextKey && !selectAll { return false }
	// Suppress the native right button down: it must not collapse a
	// multi-selection before the context menu has resolved the clicked row.
	if !a.thumbnailContextReady(v) || msg.message==0x0204 { return true }
	if visible,_,_:=user32.NewProc("IsWindowVisible").Call(v.pageList); visible==0 { return true }
	if capture,_,_:=user32.NewProc("GetCapture").Call(); capture!=0 { return true }
	if selectAll {
		v.selectAllOverviewPages() // shared selection, list sync and scope
		return true
	}

	var pos point
	row:=-1
	if mouse {
		if msg.wParam&3!=0 { return true }
		pos=point{int32(int16(msg.lParam)),int32(int16(msg.lParam>>16))}
		if !contains(v.pageListBounds(),pos.x,pos.y) { return true }
		pane:=a.scrollPanes[v.pageList]
		if pane==nil || pane.lineHeight<=0 { return true }
		row=v.pageAt(pos.y)
	} else {
		// Keyboard context is anchored to a selected page, not an
		// unrelated caret that would discard the current selection.
		selected:=v.selectedPagePositions()
		if len(selected)==0 { return true }
		row=v.page
		if !v.inPageSelection(row) { row=selected[0] }
	}
	if row<0 || row>=len(v.order) { return true }
	var bounds rect
	if result,_,_:=sendMessage.Call(v.pageList,0x0198,uintptr(row),uintptr(unsafe.Pointer(&bounds))); int32(result)<0 { return true }
	if mouse {
		if !contains(bounds,pos.x,pos.y) { return true }
	} else {
		visible:=v.pageListBounds()
		pos=point{max(bounds.left,visible.left)+int32(a.scale(10)),min(bounds.bottom,visible.bottom)}
		if pos.y<=visible.top { pos.y=visible.top }
	}
	if ok,_,_:=user32.NewProc("ClientToScreen").Call(v.pageList,uintptr(unsafe.Pointer(&pos))); ok==0 { return true }
	setFocus.Call(v.pageList)
	if !a.thumbnailContextReady(v) { return true }
	if !v.inPageSelection(row) {
		v.selectOnlyPage(row)
	}
	a.trackThumbnailContext(v,pos)
	return true
}

type thumbnailAction struct {
	id int
	label uiMessage
	shortcut string
	handle uintptr
}

func (v *documentView) canThumbnailAction(id int) bool {
	if !v.app.thumbnailContextReady(v) { return false }
	selected:=v.selectedPagePositions()
	switch id {
	case 0: // Select all
		return len(selected)<len(v.order)
	case idReaderMoveBack:
		return v.canStepSelectedPages(-1)
	case idReaderMoveAhead:
		return v.canStepSelectedPages(1)
	case idReaderRotateLeft,idReaderRotateRight:
		return len(selected)>0
	case idReaderDeletePages:
		return len(selected)>0 && len(selected)<len(v.order) && validPagePositions(len(v.order),selected)
	case idReaderUndo:
		return len(v.history)>0
	case idReaderSave:
		return v.changed()
	}
	return false
}

func (a *app) trackThumbnailContext(v *documentView,pos point) {
	if !a.thumbnailContextReady(v) || a.popup!=nil { return }
	groups:=[][]thumbnailAction{
		{{0,uiSelectAll,"Ctrl+A",0}},
		{{idReaderMoveBack,uiMoveBefore,"",v.back},{idReaderMoveAhead,uiMoveAfter,"",v.ahead}},
		{{idReaderRotateLeft,uiRotateLeft,"",v.left},{idReaderRotateRight,uiRotateRight,"",v.right}},
		{{idReaderDeletePages,uiDeleteSelection,"",v.deleteButton},{idReaderUndo,uiUndoChange,"",v.undoButton}},
		{{idReaderSave,uiSaveEditedCopy,"",v.save}},
	}
	var commands []int
	var items []popupItem
	var icons []string
	width:=286
	for i,group:=range groups {
		if i>0 {
			commands=append(commands,-1)
			items=append(items,popupItem{separator:true})
			icons=append(icons,"")
		}
		for _,action:=range group {
			label:=a.uiText(action.label)
			symbol:=v.pageActionIcon(action.id,action.handle)
			if action.id==0 { symbol="i-select_all" }
			commands=append(commands,action.id)
			items=append(items,popupItem{label:label,shortcut:action.shortcut,disabled:!v.canThumbnailAction(action.id)})
			icons=append(icons,symbol)
			reserve:=64
			if action.shortcut!="" { reserve+=112 }
			width=max(width,(a.captionWidth(label,a.normalFont)*96+a.dpi-1)/a.dpi+reserve)
		}
	}
	tab,generation:=a.activeTab,v.generation
	order,selection:=slices.Clone(v.order),slices.Clone(v.selectedPagePositions())
	valid:=func(id int) bool {
		return a.thumbnailContextReady(v) && a.activeTab==tab && v.generation==generation &&
			slices.Equal(v.order,order) && slices.Equal(v.selectedPagePositions(),selection) && v.canThumbnailAction(id)
	}
	index:=a.trackPopupAt(pos,width,items,icons...)
	if index<0 || index>=len(commands) || !valid(commands[index]) { return }
	id:=commands[index]
	if id==0 {
		v.selectAllOverviewPages()
		return
	}
	if id==idReaderDeletePages {
		// Localized existing action label plus number of pages, with No as
		// the default. Recheck the target after the modal confirmation.
		if notice(a.window,fmt.Sprintf("%s (%d)?",a.uiText(uiDeleteSelection),len(selection)),0x134)!=6 || !valid(id) { return }
	}
	// The same handler used by the existing page-panel buttons.
	v.command(id,0)
}
