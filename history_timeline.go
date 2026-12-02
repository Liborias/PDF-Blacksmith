package main

import "slices"

// A timeline is a read-only projection of reachable document versions.
// It deliberately excludes transient selection and inline editor history.
type historyKind uint8

const (
	historyBaseline historyKind = iota
	historyUnknown
	historyRotate
	historyReorder
	historyDeletePages
	historyBookmarks
	historyOCR
	historyInsertPages
	historyObjectEdit
	historyTextEdit
	historyOtherDraft
)

type historyStep struct {
	kind historyKind
	affectedPages int // zero means not recorded; never invent a count
}

type historyRowState uint8

const (
	historyApplied historyRowState = iota
	historyCurrent
	historyRedoable
)

type historyTimelineRow struct {
	step historyStep
	state historyRowState
}

func classifyHistoryEdit(draft bool, action string, bookmarks, order bool, rotations, beforePages, afterPages int) historyStep {
	if draft {
		kind := historyOtherDraft
		switch action {
		case "ocr": kind = historyOCR
		case "insert_pages": kind = historyInsertPages
		case "object_edit": kind = historyObjectEdit
		case "text_edit": kind = historyTextEdit
		}
		return historyStep{kind:kind}
	}
	if bookmarks { return historyStep{kind:historyBookmarks} }
	if order {
		if beforePages>afterPages { return historyStep{kind:historyDeletePages,affectedPages:beforePages-afterPages} }
		return historyStep{kind:historyReorder}
	}
	if rotations>0 { return historyStep{kind:historyRotate,affectedPages:rotations} }
	return historyStep{kind:historyUnknown}
}

// previous mirrors one document Undo operation without executing it.
// The callback can follow a draft base instead of the current slice.
func projectHistory[S any](current S, redo []S, previous func(S)(historyStep,S,bool)) []historyTimelineRow {
	applied:=[]historyStep{}
	for {
		step,before,ok:=previous(current)
		if !ok { break }
		applied=append(applied,step)
		current=before
	}
	slices.Reverse(applied)
	rows:=make([]historyTimelineRow,0,1+len(applied)+len(redo))
	rows=append(rows,historyTimelineRow{step:historyStep{kind:historyBaseline}})
	for _,step:=range applied { rows=append(rows,historyTimelineRow{step:step}) }
	rows[len(rows)-1].state=historyCurrent
	// Redo stores the next reachable state at the end of the stack.
	// Each stored version contributes just one operation, never its full history.
	for i:=len(redo)-1;i>=0;i-- {
		step,_,ok:=previous(redo[i])
		if !ok { step=historyStep{kind:historyUnknown} }
		rows=append(rows,historyTimelineRow{step:step,state:historyRedoable})
	}
	return rows
}
