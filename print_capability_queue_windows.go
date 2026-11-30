package main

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
 req,ok:=d.capabilityQueue.begin()
 if !ok{return}
 out:=d.capabilityResults
 go func(){
  capabilities,err:=windowsPrinterCapabilities(req.name,req.mode)
  // At most one result per worker, buffered even after modal close.
  out<-printCapabilityResult{req.generation,capabilities,err}
 }()
}
func (a *app) pollPrintCapabilities(d *printPreviewDialog) {
 if !d.setup||!d.capabilityQueue.running{return}
 select {
 case result:=<-d.capabilityResults:
  d.capabilityQueue.complete(result)
  a.schedulePrintCapabilities(d)
  a.refreshPrintPreview(d)
 default:
 }
}
func (a *app) refreshPrintCapabilities(d *printPreviewDialog) {
 if !d.setup||d.capabilityStatus==0{return}
 q:=&d.capabilityQueue
 status:=""
 switch {
 case q.loading():status=a.previewCaption("Načítám možnosti tiskárny…","Loading printer capabilities…")
 case q.ready:status=a.previewCaption("Možnosti tiskárny načteny.","Printer capabilities loaded.")
 case q.err!=nil:status=a.previewCaption("Možnosti nelze načíst. Použijte vlastnosti tiskárny.","Cannot read capabilities. Use printer properties.")
 }
 setText(d.capabilityStatus,status)
 a.refreshPrintPaperControls(d)
 a.refreshPrintCopyControls(d)
 a.refreshPrintColorControls(d)
}
