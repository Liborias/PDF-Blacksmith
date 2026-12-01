package main

import (
 "os"
 "path/filepath"
 "strings"
 "slices"
)

func (a *app) currentExportContext()exportUIContext{
 return exportContext(a.selectedExportPreset().Key,a.profileKey(),a.checked(a.outline),a.checked(a.decrypt),a.checked(a.raster))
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
 return exportNotesAvailable(preset,a.view.changed(),a.view.draft!="",a.view.exportRotationOnly(),allPages)
}
func (a *app) exportPrintNoteOptionAvailable(preset string,allPages bool)bool {
 return exportPrintNotesAvailable(preset,a.view.changed(),a.view.draft!="",allPages)
}
func (a *app) refreshExportContext(){
 c:=a.currentExportContext()
 setEnabled(a.outline,c.valid&&c.outlineAllowed)
 setEnabled(a.decrypt,c.valid&&c.manual)
 setEnabled(a.raster,c.valid&&c.rasterAllowed)
 for i,h:=range a.exportOptionControls{setEnabled(h,c.valid&&c.parameters[i])}
 notesAvailable:=a.exportNoteOptionAvailable(a.selectedExportPreset().Key,comboIndex(a.exportScope)==exportAllPages)
 setEnabled(a.exportIncludeNotes,notesAvailable&&!a.busy)
 printAvailable:=a.exportPrintNoteOptionAvailable(a.selectedExportPreset().Key,comboIndex(a.exportScope)==exportAllPages)
 // Keep the checkbox operable to clear a previously chosen option after edits.
 setEnabled(a.exportRemovePrintNotes,!a.busy&&(printAvailable||a.checked(a.exportRemovePrintNotes)))
 warning:=uiMessage("win32.ExportUI.NotesNotFiltered")
 switch{
 case a.selectedExportPreset().Key=="export":warning=uiMessage(exportNoteWarning(notesAvailable,comboIndex(a.exportScope)==exportAllPages))
 case a.selectedExportPreset().Key=="print":
  if !printAvailable {warning=uiMessage("win32.ExportUI.PrintNotesUnavailable")}else if a.checked(a.exportRemovePrintNotes){warning=uiMessage("win32.ExportUI.PrintNotesHelp")}else{warning=uiMessage("win32.ExportUI.PrintNotesLegacy")}
 case c.flatten:warning=uiMessage("win32.ExportUI.FlattenWarning")
 case c.rich:warning=uiMessage("win32.ExportUI.RichWarning")
 case a.selectedExportPreset().Key=="pdfx-1a"||a.selectedExportPreset().Key=="pdfx-3":warning=uiMessage("win32.ExportUI.PDFXTransparency")
 case c.pdfwrite:warning=uiMessage("win32.ExportUI.RewriteWarning")
 }
 if getText(a.exportWarning)!=a.uiText(warning){a.setUIMessage(a.exportWarning,warning)}
}
