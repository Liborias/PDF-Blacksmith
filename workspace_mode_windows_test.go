package main

import (
	"slices"
	"testing"
)

func TestWorkspaceModeCommands(t *testing.T) {
	a := &app{readOnly: true, mode: idBrowseTab, tool: idBrowseTab}
	v := &documentView{app:a}
	a.view = v
	a.activeTab = &documentTab{}
	v.order, v.rotations = []int{2,1}, []int{0,0}
	for _, id := range []int{idObjectsTab,idTextTab,idOCRTab,idMergeTab,idSplitTab,idPagesTab,idExportTab,idSignTab,idProofTab} {
		a.activate(id)
		if a.mode != idBrowseTab { t.Fatalf("activated %d",id) }
	}
	for _, id := range []int{idReaderDeletePages,idReaderRotateLeft,idReaderMoveBack,idHeaderUndo,idHeaderRedo,idBookmarkApply,idToggleLayers,idHeaderGroup,idOCRUndo,idOCRRun,idObjectGroup,idObjectUngroup} {
		a.command(id,0)
	}
	if !slices.Equal(v.order,[]int{2,1}) || v.rotations[0]!=0 || v.rotations[1]!=0 || v.canReorderThumbnails() || a.thumbnailContextReady(v) {
		t.Fatal("page edits enabled while reading")
	}
	for _, cmd := range []documentCommand{docCut,docDelete,docPaste,docBold,docApplyText,docDuplicate,docUndo,docRedo} {
		for _, reader := range []*documentView{v, {app:a,secondary:true}} {
			if a.canDocumentCommand(reader,cmd,false) { t.Fatalf("editing command %d",cmd) }
			a.doDocumentCommand(reader,cmd,false)
		}
	}
	for _, cmd := range []documentCommand{docCopy,docSelectAll,docPrint,docFind,docNext,docFitPage,docZoomIn} {
		if !readerAllowsDocument(cmd) { t.Fatalf("missing reader command %d",cmd) }
	}
	if a.beginJob(request{Action:"object_edit"}, "") || a.beginJob(request{Action:"text_edit"}, "") { t.Fatal("editor job started") }
}

func TestWorkspaceModeSelection(t *testing.T) {
	a := &app{readOnly:true}
	old := window
	window = a
	defer func(){window = old}()
	v := &documentView{app:a}
	a.view = v
	v.order = []int{1,2}
	v.readingSelection = readingSelection{pick:textSelection{source:1,generation:v.generation,box:v.box()},value:"test"}
	if !a.canDocumentCommand(v,docCopy,false) { t.Fatal("cannot copy reader selection") }
	v.generation++
	if a.canDocumentCommand(v,docCopy,false) { t.Fatal("stale text after document switch") }
}
