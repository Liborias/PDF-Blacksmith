package main

func (a *app) exportPanelItemLayout(index int,item panelItem)(panelItem,bool){
 key:=a.profileKey()
 v:=exportPanelVisible(a.currentExportContext(),key,a.export.GrayProfile)
 for i,h:=range a.exportOptionControls{
  if item.handle==h||item.handle==a.exportOptionLabels[i]{return item,v.parameters[i]}
 }
 switch item.handle{
 case a.runButton:item.height=42;return item,true
 case a.exportScope:return item,true
 case a.exportRange:return item,comboIndex(a.exportScope)==exportPageRanges
 case a.exportIncludeNotes:return item,a.selectedExportPreset().Key=="export"
 case a.exportRemovePrintNotes:return item,exportRewriteNotesPreset(a.selectedExportPreset().Key)
 case a.exportColorLabel,a.exportColorHelp:return item,v.color
 case a.profiles:return item,v.manual
 case a.pressProfiles:return item,v.press
 case a.customICC,a.customBrowse,a.propertyIconHelpLabel(a.customBrowse):return item,v.custom
 case a.grayProfileLabel,a.grayProfileCombo:return item,v.gray
 case a.grayCustomICC,a.grayBrowse,a.propertyIconHelpLabel(a.grayBrowse):return item,v.grayCustom
 case a.kOutputLabel,a.kOutputProfile:return item,v.explicitK
 case a.outline:return item,v.outline
 case a.raster:return item,v.raster
 case a.exportReport:return item,true
 }
 return item,v.manual||index<a.exportManualStart
}
