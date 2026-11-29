package main

import (
	"slices"
	"testing"
)

type sampleHistoryVersion struct {
	steps []sampleHistoryEdit
}
type sampleHistoryEdit struct {
	step historyStep
	base *sampleHistoryVersion
}
func sampleHistoryPrevious(v sampleHistoryVersion)(historyStep,sampleHistoryVersion,bool) {
	if len(v.steps)==0 { return historyStep{},sampleHistoryVersion{},false }
	i:=len(v.steps)-1
	edit:=v.steps[i]
	if edit.base!=nil { return edit.step,*edit.base,true }
	return edit.step,sampleHistoryVersion{steps:v.steps[:i]},true
}

func TestProjectHistoryDraftAndRedo(t *testing.T) {
	rotate:=historyStep{kind:historyRotate,affectedPages:2}
	ocr:=historyStep{kind:historyOCR,affectedPages:1}
	deletePage:=historyStep{kind:historyDeletePages,affectedPages:1}
	bookmark:=historyStep{kind:historyBookmarks}
	first:=sampleHistoryVersion{steps:[]sampleHistoryEdit{{step:rotate}}}
	draft:=sampleHistoryVersion{steps:[]sampleHistoryEdit{{step:ocr,base:&first}}}
	deleted:=sampleHistoryVersion{steps:[]sampleHistoryEdit{{step:ocr,base:&first},{step:deletePage}}}
	edited:=sampleHistoryVersion{steps:[]sampleHistoryEdit{{step:ocr,base:&first},{step:deletePage},{step:bookmark}}}
	tests:=[]struct{
		current sampleHistoryVersion
		redo []sampleHistoryVersion
		currentIndex int
		want []historyKind
	}{
		{edited,nil,4,[]historyKind{historyBaseline,historyRotate,historyOCR,historyDeletePages,historyBookmarks}},
		{draft,[]sampleHistoryVersion{edited,deleted},2,[]historyKind{historyBaseline,historyRotate,historyOCR,historyDeletePages,historyBookmarks}},
		{first,[]sampleHistoryVersion{edited,deleted,draft},1,[]historyKind{historyBaseline,historyRotate,historyOCR,historyDeletePages,historyBookmarks}},
		{sampleHistoryVersion{},nil,0,[]historyKind{historyBaseline}},
		{first,nil,1,[]historyKind{historyBaseline,historyRotate}},
	}
	for i,tt:=range tests {
		rows:=projectHistory(tt.current,tt.redo,sampleHistoryPrevious)
		var kinds []historyKind
		for j,row:=range rows {
			kinds=append(kinds,row.step.kind)
			want:=historyApplied
			if j==tt.currentIndex { want=historyCurrent } else if j>tt.currentIndex { want=historyRedoable }
			if row.state!=want { t.Fatalf("case %d row %d: wrong state %v",i,j,row.state) }
		}
		if !slices.Equal(kinds,tt.want) { t.Fatalf("case %d: %v != %v",i,kinds,tt.want) }
	}
	if len(edited.steps)!=3 || len(first.steps)!=1 || len(draft.steps)!=1 { t.Fatal("projection mutated source") }
}

func TestHistoryClassification(t *testing.T) {
	for _,tt:=range []struct{
		draft bool; action string; bookmarks,order bool; rotations,before,after int; want historyStep
	}{
		{true,"ocr",false,false,0,0,0,historyStep{kind:historyOCR}},
		{true,"insert_pages",false,false,0,0,0,historyStep{kind:historyInsertPages}},
		{true,"object_edit",false,false,0,0,0,historyStep{kind:historyObjectEdit}},
		{true,"text_edit",false,false,0,0,0,historyStep{kind:historyTextEdit}},
		{true,"future_action",false,false,0,0,0,historyStep{kind:historyOtherDraft}},
		{false,"",true,false,0,0,0,historyStep{kind:historyBookmarks}},
		{false,"",false,true,0,6,6,historyStep{kind:historyReorder}},
		{false,"",false,true,0,6,4,historyStep{kind:historyDeletePages,affectedPages:2}},
		{false,"",false,false,3,0,0,historyStep{kind:historyRotate,affectedPages:3}},
		{false,"",false,false,0,0,0,historyStep{kind:historyUnknown}},
	} {
		got:=classifyHistoryEdit(tt.draft,tt.action,tt.bookmarks,tt.order,tt.rotations,tt.before,tt.after)
		if got!=tt.want { t.Fatalf("%+v: %v",tt,got) }
	}
}

func TestProjectHistoryUnknownRedo(t *testing.T) {
	// Keep the redo position visible rather than inventing an edit label.
	rows:=projectHistory(sampleHistoryVersion{},[]sampleHistoryVersion{{}},sampleHistoryPrevious)
	if len(rows)!=2 || rows[0].state!=historyCurrent || rows[1]!=(historyTimelineRow{step:historyStep{kind:historyUnknown},state:historyRedoable}) { t.Fatalf("%+v",rows) }
}
