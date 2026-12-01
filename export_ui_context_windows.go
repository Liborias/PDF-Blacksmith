package main

import (
 "os"
 "path/filepath"
 "strings"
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
func (a *app) refreshExportContext(){
 c:=a.currentExportContext()
 setEnabled(a.outline,c.valid&&c.outlineAllowed)
 setEnabled(a.decrypt,c.valid&&c.manual)
 setEnabled(a.raster,c.valid&&c.rasterAllowed)
 for i,h:=range a.exportOptionControls{setEnabled(h,c.valid&&c.parameters[i])}
 notesAvailable:=exportNotesAvailable(a.selectedExportPreset().Key,comboIndex(a.exportScope)==exportAllPages,a.view.changed(),a.view.draft!="")
 setEnabled(a.exportIncludeNotes,notesAvailable&&!a.busy)
 warning:=uiMessage("win32.ExportUI.NotesNotFiltered")
 switch{
 case notesAvailable:warning=uiMessage("win32.ExportUI.NoteCopyHelp")
 case a.selectedExportPreset().Key=="export":warning=uiMessage("win32.ExportUI.NoteCopyUnavailable")
 case c.flatten:warning=uiMessage("win32.ExportUI.FlattenWarning")
 case c.rich:warning=uiMessage("win32.ExportUI.RichWarning")
 case a.selectedExportPreset().Key=="pdfx-1a"||a.selectedExportPreset().Key=="pdfx-3":warning=uiMessage("win32.ExportUI.PDFXTransparency")
 case c.pdfwrite:warning=uiMessage("win32.ExportUI.RewriteWarning")
 }
 if getText(a.exportWarning)!=a.uiText(warning){a.setUIMessage(a.exportWarning,warning)}
}
