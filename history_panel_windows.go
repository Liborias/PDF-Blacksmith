package main

import (
	"slices"
	"unsafe"
)

const (
	idToggleHistoryPanel = 1800+iota
	idHistoryPanelList
	idHistoryPanelUndo
	idHistoryPanelRedo
)

type documentHistoryPanel struct {
	sidebar,toggle,heading,list,undo,redo,help,blocked uintptr
	owner *documentTab
	locale uiLocale
	rows []historyTimelineRow
}

func (a *app) buildHistoryPanel() {
	p:=&a.historyPanel
	a.controlParent=0
	p.toggle=a.shellButton(uiHistoryPanelEar,idToggleHistoryPanel,sidebarRailWidth,0x04000000)
	a.controlParent=p.sidebar
	p.heading=a.uiLabel(uiHistoryPanelTitle,0,0,1,true)
	p.undo=a.shellButton(uiHistoryPanelUndo,idHistoryPanelUndo,40,0)
	p.redo=a.shellButton(uiHistoryPanelRedo,idHistoryPanelRedo,40,0)
	p.help=a.addAuxiliaryIconHelpRow(uiHistoryPanelHelp,[]propertyIconHelpItem{
		{p.undo,"i-undo",uiHistoryPanelUndoHelp},
		{p.redo,"i-redo",uiHistoryPanelRedoHelp},
	})
	p.blocked=a.add("STATIC","",0,0,0,1,1,0,0,a.normalFont)
	for _,handle:=range []uintptr{p.heading,p.help,p.blocked} { a.panelLabels[handle]=true }
	a.panelButtons[p.undo],a.panelButtons[p.redo]=true,true
	const style=0x0001|0x0010|0x0040|0x0100
	p.list=a.add("LISTBOX","",idHistoryPanelList,0,0,1,1,wsTabstop|style,0,a.normalFont)
	a.bindUILabel(p.list,uiHistoryPanelTitle)
	a.bindUIHelp(p.list,uiHistoryPanelHelp)
	sendMessage.Call(p.list,0x01a0,0,uintptr(a.scale(42)))
	a.addScrollPane(p.list,a.scale(42),true)
	a.controlParent=0
}

func historyPanelKind(kind historyKind) (uiMessage,string) {
	switch kind {
	case historyBaseline: return uiHistoryPanelBaseline,"i-nav_file"
	case historyRotate: return uiHistoryPanelRotate,"i-rotate_right"
	case historyReorder: return uiHistoryPanelReorder,"i-nav_page_order"
	case historyDeletePages: return uiHistoryPanelDelete,"i-delete"
	case historyBookmarks: return uiHistoryPanelBookmarks,"i-nav_bookmarks"
	case historyOCR: return uiHistoryPanelOCR,"i-nav_ocr"
	case historyInsertPages: return uiHistoryPanelInsert,"i-nav_page_order"
	case historyObjectEdit: return uiHistoryPanelObject,"i-nav_objects"
	case historyTextEdit: return uiHistoryPanelText,"i-nav_text"
	case historyOtherDraft: return uiHistoryPanelDraft,"i-nav_file"
	default: return uiHistoryPanelUnknown,"i-history"
	}
}

func (a *app) historyPanelRowText(row historyTimelineRow) (title,detail string) {
	key,_:=historyPanelKind(row.step.kind)
	title=a.uiText(key)
	switch row.state {
	case historyCurrent: detail=a.uiText(uiHistoryPanelCurrent)
	case historyRedoable: detail=a.uiText(uiHistoryPanelFuture)
	}
	if row.step.affectedPages>0 {
		if detail!="" { detail+=" · " }
		detail+=a.uiLocale.formatMessage(localizedMessage{uiHistoryPanelPageCount,[]any{row.step.affectedPages}})
	}
	return title,detail
}

// Do not change the priority of the existing document command dispatcher.
// If it would undo an inline edit or selection instead, disable this step.
func (a *app) historyPanelStepAllowed(command documentCommand) bool {
	v:=a.view
	if v==nil || a.activeTab==nil || !v.ready() || a.busy || a.inlineDirty() ||
		a.canInlineHistory(command) || v.canCanvasHistory(command) { return false }
	if command==docUndo && len(v.history)==0 || command==docRedo && len(a.activeTab.redo)==0 { return false }
	return a.canDocumentCommand(v,command,false)
}

func (a *app) historyPanelSourceValid(command documentCommand) bool {
	v:=a.view
	if !v.sourceUnchanged() { return false }
	var target *documentContent
	if command==docUndo {
		if n:=len(v.history);n>0 { target=v.history[n-1].draftBase }
	} else if n:=len(a.activeTab.redo);n>0 {
		target=&a.activeTab.redo[n-1]
	}
	if target==nil { return true }
	if target.draft!="" { return unchanged(target.draft,target.draftInfo) }
	return unchanged(target.path,target.original)
}

func (a *app) historyPanelCommand(id,notification int) bool {
	switch id {
	case idToggleHistoryPanel:
		if notification==0 && !a.busy && a.view.ready() { a.toggleRightAuxiliary(auxiliaryHistory) }
		return true
	case idHistoryPanelList:
		// A selected or double-clicked row is inspection only.
		return true
	case idHistoryPanelUndo,idHistoryPanelRedo:
		if notification!=0 || a.visibleRightAuxiliary()!=auxiliaryHistory { return true }
		command:=docUndo
		if id==idHistoryPanelRedo { command=docRedo }
		if !a.historyPanelStepAllowed(command) { return true }
		if !a.historyPanelSourceValid(command) { a.reportUI(uiHistoryPanelSourceChanged); return true }
		a.doDocumentCommand(a.view,command,false)
		a.refreshHistoryPanel()
		return true
	}
	return false
}

// Refresh only on actual version changes or locale/owner changes. A
// plain selection and viewport scrolling must not rebuild the timeline.
func (a *app) refreshHistoryPanel() {
	p:=&a.historyPanel
	if p.list==0 || a.view==nil || a.visibleRightAuxiliary()!=auxiliaryHistory { return }
	undo,redo:=a.historyPanelStepAllowed(docUndo),a.historyPanelStepAllowed(docRedo)
	setEnabled(p.undo,undo)
	setEnabled(p.redo,redo)
	blocked:=a.inlineDirty() || a.canInlineHistory(docUndo) || a.canInlineHistory(docRedo) ||
		a.view.canCanvasHistory(docUndo) || a.view.canCanvasHistory(docRedo)
	if blocked { a.setUIMessage(p.blocked,uiHistoryPanelBlocked) } else { setText(p.blocked,"") }
	rows:=a.documentHistoryRows()
	if p.owner==a.activeTab && p.locale==a.uiLocale && slices.Equal(rows,p.rows) { invalidate(p.list);return }
	p.owner,p.locale=a.activeTab,a.uiLocale
	p.rows=nil
	style,_,_:=user32.NewProc("GetWindowLongW").Call(p.list,^uintptr(15))
	redraw:=style&wsVisible!=0
	if redraw { sendMessage.Call(p.list,0x000b,0,0) }
	sendMessage.Call(p.list,0x0184,0,0)
	current:=-1
	for _,row:=range rows {
		title,detail:=a.historyPanelRowText(row)
		if detail!="" { title+=" · "+detail }
		result,_,_:=sendMessage.Call(p.list,0x0180,0,uintptr(unsafe.Pointer(wideString(title))))
		if int32(result)<0 { break }
		if row.state==historyCurrent { current=len(p.rows) }
		p.rows=append(p.rows,row)
	}
	if current>=0 { sendMessage.Call(p.list,0x0186,uintptr(current),0) }
	if redraw { sendMessage.Call(p.list,0x000b,1,0) }
	if pane:=a.scrollPanes[p.list];pane!=nil && pane.shown { pane.reflow() }
	invalidate(p.list)
}

func (a *app) layoutHistoryPanel() {
	p,area:=&a.historyPanel,a.rightAuxArea
	pane:=a.scrollPanes[p.list]
	if pane==nil { return }
	width,height:=int(area.right-area.left),int(area.bottom-area.top)
	if width<=0 || height<=0 || a.visibleRightAuxiliary()!=auxiliaryHistory {
		pane.arrange(rect{},false)
		showControl(p.sidebar,false)
		return
	}
	place(p.sidebar,int(area.left),int(area.top),width,height)
	a.refreshHistoryPanel()
	d:=a.scale
	margin:=min(d(12),width/10)
	content:=max(1,width-2*margin)
	place(p.heading,margin,d(8),content,d(22))
	buttons:=content>=d(78) && height>=d(90)
	if buttons {
		place(p.undo,margin,d(36),d(34),d(30))
		place(p.redo,margin+d(42),d(36),d(34),d(30))
	}
	showControl(p.undo,buttons);showControl(p.redo,buttons)
	top:=d(34)
	if buttons { top=d(72) }
	help:=buttons && height>=d(245)
	if help { place(p.help,margin,top,content,d(57));top+=d(59) }
	showControl(p.help,help)
	// Reserve the protection notice's space regardless of its text.
	showBlocked:=buttons && height>=d(300)
	if showBlocked { place(p.blocked,margin,top,content,d(64));top+=d(66) }
	showControl(p.blocked,showBlocked)
	bottom:=max(top,height-margin)
	pane.arrange(rect{int32(margin),int32(top),int32(width-margin),int32(bottom)},bottom>top && len(p.rows)>0)
	showControl(p.sidebar,true)
}

func (a *app) drawHistoryRow(item *buttonDraw) bool {
	p:=&a.historyPanel
	if item.controlType!=2 || item.handle!=p.list { return false }
	b:=item.bounds
	fillColor(item.dc,b,panelColor)
	if int(item.itemID)>=len(p.rows) { return true }
	row:=p.rows[item.itemID]
	current:=row.state==historyCurrent
	selected:=item.state&1!=0
	d:=a.scale
	fill,ink:=panelColor,textColor
	if row.state==historyRedoable { ink=mutedColor }
	if selected || current { fill=uiColors["selected"];fillColor(item.dc,b,fill) }
	if current && b.right-b.left>int32(d(4)) {
		fillColor(item.dc,rect{b.left,b.top+int32(d(2)),b.left+int32(d(2)),b.bottom-int32(d(2))},selectionColor)
	}
	_,symbol:=historyPanelKind(row.step.kind)
	x:=b.left+int32(d(8))
	if b.right-x>=int32(d(36)) {
		drawUIIcon(item.dc,symbol,int(x),int(b.top)+d(7),d(15),ink,fill)
		x+=int32(d(21))
	}
	title,detail:=a.historyPanelRowText(row)
	right:=max(x,b.right-int32(d(5)))
	drawText(item.dc,title,rect{x,b.top+int32(d(2)),right,b.top+int32(d(23))},a.normalFont,ink,0x8024)
	if detail!="" { drawText(item.dc,detail,rect{x,b.top+int32(d(22)),right,b.bottom},a.normalFont,mutedColor,0x8024) }
	if item.state&16!=0 { a.drawFocus(item.dc,b) }
	return true
}
