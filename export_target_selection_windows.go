package main

import (
 "context"
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "strings"
)

type pendingExportProbe struct {
 request request
 key exportProbeKey
 tab *documentTab
 view *documentView
 cancel context.CancelFunc
 ctx context.Context
}

func (a *app) startExportSelection(req request,suffix string) {
 if a.busy || a.activeTab==nil || !a.view.ready(){return}
 base:=a.view.path
 req.Output=a.fileDialog(pdfFilter,strings.TrimSuffix(base,filepath.Ext(base))+suffix+".pdf","pdf",true)
 if req.Output=="" {return}
 info,_:=os.Stat(req.Output)
 if a.openedFile(req.Output,info)!=nil {
  notice(a.window,"Cílové PDF je otevřené. Vyberte jiné umístění.",0x30)
  return
 }
 if req.IncludeNotes!=nil&&!exportNotesAvailable(req.Preset,a.view.changed(),a.view.draft!=""){
  a.reportUI(uiMessage("win32.ExportUI.NoteCopyUnavailable"));return
 }
 if a.view.changed(){a.view.includeEdits(&req)}
 a.exportProbeSerial++
 key:=exportProbeKey{Generation:a.exportProbeSerial,Document:base,Revision:uint64(a.view.generation),Source:req.Input,Original:base,Destination:req.Output}
 ctx,cancel:=context.WithCancel(context.Background())
 probe:=request{Action:"export_target_probe",Input:key.Source,Output:key.Destination,ReplaceDocument:key.Original}
 if !a.beginJob(probe,"Ověřuji cílový soubor… (Esc: zrušit)"){cancel();return}
 a.exportProbe=&pendingExportProbe{request:req,key:key,tab:a.activeTab,view:a.view,cancel:cancel,ctx:ctx}
 a.launchJob(func()response{
  var sources json.RawMessage
  result:=<-startExportTargetProbe(ctx,key,func(ctx context.Context,k exportProbeKey)(json.RawMessage,error){
   reply:=runOperationContext(ctx,probe)
   if reply.Status!="ok"||reply.View==nil{return nil,errors.New("Cílový soubor nelze bezpečně ověřit.")}
   if len(reply.View.ExportSources)==0{return nil,errors.New("Chybí identita zdrojového PDF.")}
   sources=append(json.RawMessage(nil),reply.View.ExportSources...)
   return reply.View.ExportTarget,nil
  })
  approval,err:=result.approvalFor(key)
  if err!=nil{return operationError(err.Error())}
  return response{Status:"ok",View:&viewResponse{ExportTarget:approval.Snapshot,ExportSources:sources}}
 })
}

func (a *app) finishExportSelection(reply response) {
 p:=a.exportProbe
 a.exportProbe=nil
 defer p.cancel()
 defer func(){a.updateActions();a.view.schedule()}()
 a.busy=false
 a.pending=request{}
 valid:=func()bool{
  if p.ctx.Err()!=nil||a.activeTab!=p.tab||a.view!=p.view||a.exportProbeSerial!=p.key.Generation||
   uint64(a.view.generation)!=p.key.Revision||a.view.path!=p.key.Original||!a.view.sourceUnchanged(){return false}
  if p.request.IncludeNotes!=nil&&!exportNotesAvailable(p.request.Preset,a.view.changed(),a.view.draft!=""){return false}
  source,_:=a.view.readSource()
  info,_:=os.Stat(p.key.Destination)
  return source==p.key.Source&&a.openedFile(p.key.Destination,info)==nil
 }
 if !valid(){a.reportStatus("Kontrola cílového souboru zrušena nebo se dokument změnil.");return}
 if reply.Status!="ok"||reply.View==nil{a.reportStatus(reply.Message);return}
 approval,err:=newExportTargetApproval(reply.View.ExportTarget)
 if err!=nil{a.reportStatus("Cílový soubor nelze bezpečně ověřit.");return}
 if approval.Overwrite&&notice(a.window,"Chcete přepsat tento výstupní soubor?\n\n"+p.request.Output,0x134)!=6{
  a.reportStatus("Export zrušen.");return
 }
 if !valid(){a.reportStatus("Dokument nebo cíl se změnil. Zvolte export znovu.");return}
 // Preserve the approved public target and original document across retries.
 p.request.ReplaceDocument=p.key.Original
 p.request.ExportTarget=approval.Snapshot
 p.request.ExportSources=reply.View.ExportSources
 p.request.Overwrite=approval.Overwrite
 a.run(p.request)
}
