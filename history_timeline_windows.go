package main

// Only history and the page count are read. The panel must not hold draft
// files alive, modify selection, or store pointers to transient render state.
type documentHistoryCursor struct {
	edits []pageEdit
	pages int
}

func documentHistoryPrevious(cursor documentHistoryCursor) (historyStep,documentHistoryCursor,bool) {
	n:=len(cursor.edits)
	if n==0 { return historyStep{},documentHistoryCursor{},false }
	edit:=cursor.edits[n-1]
	step:=classifyHistoryEdit(edit.draftBase!=nil,edit.draftAction,edit.bookmarks!=nil,edit.order!=nil,len(edit.rotations),len(edit.order),cursor.pages)
	if base:=edit.draftBase;base!=nil {
		step.affectedPages=len(edit.changedPages)
		return step,documentHistoryCursor{edits:base.history,pages:len(base.order)},true
	}
	before:=cursor
	before.edits=cursor.edits[:n-1]
	if edit.order!=nil { before.pages=len(edit.order) }
	return step,before,true
}

// No document means no rows. The baseline is the oldest reachable state,
// not necessarily the file as first opened or the most recent saved state.
func (a *app) documentHistoryRows() []historyTimelineRow {
	tab:=a.activeTab
	if tab==nil || !a.view.ready() { return nil }
	v:=a.view
	redo:=make([]documentHistoryCursor,len(tab.redo))
	for i,version:=range tab.redo { redo[i]=documentHistoryCursor{edits:version.history,pages:len(version.order)} }
	return projectHistory(documentHistoryCursor{edits:v.history,pages:len(v.order)},redo,documentHistoryPrevious)
}
