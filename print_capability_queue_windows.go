package main

var printCapabilityWorkerSlots printCapabilitySlots

func (a *app) resetPrintCapabilities(d *printPreviewDialog) {
 d.capabilityQueue.replace("",nil)
}
func (a *app) requestPrintCapabilities(d *printPreviewDialog) {
 if !d.setup||d.session==nil||d.printerIndex<0||d.printerIndex>=len(d.printers){a.resetPrintCapabilities(d);return}
 d.capabilityQueue.replace(d.printers[d.printerIndex].name,d.printerMode)
 a.schedulePrintCapabilities(d)
}
func (a *app) schedulePrintCapabilities(d *printPreviewDialog) {
 if !d.setup||d.capabilityResults==nil{return}
 q:=&d.capabilityQueue
 if !q.canBegin()||!printCapabilityWorkerSlots.tryAcquire(q.desired.name){return}
 req,ok:=q.begin()
 if !ok{printCapabilityWorkerSlots.release(q.desired.name);return}
 out:=d.capabilityResults
 go func(){
  defer printCapabilityWorkerSlots.release(req.name)
  capabilities,err:=windowsPrinterCapabilities(req.name,req.mode)
  // At most two in-flight requests per modal, and enough buffer for
  // both even after it closes. No driver thread accesses the dialog.
  out<-printCapabilityResult{req.generation,capabilities,err}
 }()
}
func (a *app) pollPrintCapabilities(d *printPreviewDialog) {
 if !d.setup||d.capabilityResults==nil{return}
 q:=&d.capabilityQueue
 changed:=false
 select {
 case result:=<-d.capabilityResults:
  q.complete(result)
  changed=true
 default:
 }
 pending:=q.pending
 // A slot may be returned by a worker from a different, closed dialog.
 // The existing timer retries pending requests without a busy loop.
 a.schedulePrintCapabilities(d)
 if changed||pending!=q.pending{a.refreshPrintPreview(d)}
}
func (a *app) refreshPrintCapabilities(d *printPreviewDialog) {
 if !d.setup||d.capabilityStatus==0{return}
 q:=&d.capabilityQueue
 status:=""
 switch {
 case q.pending:status=a.previewCaption("Čekám na dokončení dotazu ovladače…","Waiting for a printer driver query…")
 case q.loading():status=a.previewCaption("Načítám možnosti tiskárny…","Loading printer capabilities…")
 case q.ready:status=a.previewCaption("Možnosti tiskárny načteny.","Printer capabilities loaded.")
 case q.err!=nil:status=a.previewCaption("Možnosti nelze načíst. Použijte vlastnosti tiskárny.","Cannot read capabilities. Use printer properties.")
 }
 if getText(d.capabilityStatus)!=status{setText(d.capabilityStatus,status)}
 a.refreshPrintPaperControls(d)
 a.refreshPrintCopyControls(d)
 a.refreshPrintColorControls(d)
}
