package main

import (
 "os"
 "path/filepath"
 "strings"
 "slices"
)

func (a *app) currentExportContext() exportUIContext {
	return a.exportColors.state(a).context
}

func (a *app) refreshPDFPanel(tab int) {
	switch tab {
	case idExportTab:
		a.refreshExportContext()
	case idProofTab:
		a.proofColors.refresh(a, a.proofColors.state(a))
	case idSaveDocumentAs:
		a.saveAs.refresh(a)
	}
}

func validExportICCFile(path string)bool{
 ext:=strings.ToLower(filepath.Ext(path))
 if ext!=".icc"&&ext!=".icm"{return false}
 info,err:=os.Stat(path)
 return err==nil&&info.Mode().IsRegular()
}
func (v *documentView) exportRotationOnly()bool {
 return exportRotationOnly(v.order,v.savedOrder,v.rotations,v.savedRotations,slices.Equal(v.bookmarks,v.savedBookmarks),v.draft!="")
}
func (a *app) exportNoteOptionAvailable(preset string,allPages bool)bool {
 return a.view.ready()&&exportNotesAvailable(preset,a.view.changed(),a.view.draft!="",a.view.exportRotationOnly(),allPages)
}
func (a *app) exportPrintNoteOptionAvailable(preset string,allPages bool)bool {
 return a.view.ready()&&exportPrintNotesAvailable(preset,a.view.changed(),a.view.draft!="",allPages)
}
func (a *app) refreshExportContext(){
 state:=a.exportColors.state(a)
 a.exportColors.refresh(a,state)
 c:=state.context
 setEnabled(a.outline,c.valid&&c.outlineAllowed)
 setEnabled(a.decrypt,c.valid&&c.manual)
 for i,h:=range a.exportOptionControls{setEnabled(h,c.valid&&c.parameters[i])}
 notesAvailable:=a.exportNoteOptionAvailable(a.selectedExportPreset().Key,comboIndex(a.exportScope)==exportAllPages)
 setEnabled(a.exportIncludeNotes,notesAvailable&&!a.busy)
 printAvailable:=a.exportPrintNoteOptionAvailable(a.selectedExportPreset().Key,comboIndex(a.exportScope)==exportAllPages)
 // Keep the checkbox operable to clear a previously chosen option after edits.
 printEnabled,printWarning:=exportPrintNotesUI(exportRewriteNotesPreset(a.selectedExportPreset().Key),a.view.ready(),a.busy,printAvailable,a.checked(a.exportRemovePrintNotes))
 setEnabled(a.exportRemovePrintNotes,printEnabled)
 warning:=uiMessage("win32.ExportUI.NotesNotFiltered")
 switch{
 case a.selectedExportPreset().Key=="export":warning=uiMessage(exportNoteWarning(notesAvailable,comboIndex(a.exportScope)==exportAllPages))
 case exportRewriteNotesPreset(a.selectedExportPreset().Key):
  warning=uiMessage(printWarning)
 case c.flatten:warning=uiMessage("win32.ExportUI.FlattenWarning")
 case c.rich:warning=uiMessage("win32.ExportUI.RichWarning")
 case a.selectedExportPreset().Key=="pdfx-1a"||a.selectedExportPreset().Key=="pdfx-3":warning=uiMessage("win32.ExportUI.PDFXTransparency")
 case c.pdfwrite:warning=uiMessage("win32.ExportUI.RewriteWarning")
 }
 if getText(a.exportWarning)!=a.uiText(warning){a.setUIMessage(a.exportWarning,warning)}
}
