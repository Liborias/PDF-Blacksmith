//go:build windows && amd64

package main

// UI-thread entry point for a future explicit N-up selection. This step
// has no command binding; N>1 submission remains blocked in both paths.
func (a *app) beginPrintNUpSession(d *printPreviewDialog,perSide int)bool{
 if !d.setup||d.opening||d.nupPending.results!=nil||!d.rangeReady||d.rangeError!=nil||d.session==nil||d.scaleSettings.mode!=printScaleFit||printCopiesPending(d)||d.printerIndex<0||d.printerIndex>=len(d.printers){return false}
 if perSide==1{return false}
 if _,_,ok:=printNUpGrid(d.session.metrics,perSide);!ok{return false}
 if !unchanged(d.session.req.Input,d.session.original){return false}
 name:=d.printers[d.printerIndex].name
 out,ok:=beginWindowsPrintNUpDriver(printNUpDriverRequest{d.generation,name,d.printerMode})
 if !ok{return false}
 d.nupErr=nil
 d.nupPending=printNUpPending{out,d.generation,perSide}
 return true
}

func (a *app) pollPrintNUpSession(d *printPreviewDialog){
 pending:=d.nupPending
 if pending.results==nil||d.opening{return}
 select{
 case result,ok:=<-pending.results:
  d.nupPending=printNUpPending{}
  if !ok||pending.generation!=d.generation||d.session==nil||d.rangeError!=nil||d.scaleSettings.mode!=printScaleFit||printCopiesPending(d)||d.printerIndex<0||d.printerIndex>=len(d.printers){return}
  name:=d.printers[d.printerIndex].name
  if result.generation!=pending.generation||result.name!=name{return}
  if result.err!=nil{d.nupErr=result.err;return}
  proof,ok:=verifiedPrintNUpProof(result,d.generation,name,d.printerMode)
  if !ok{return}
  d.nupErr=a.replacePrintNUpSession(d,pending,proof)
 default:
 }
}

func (a *app) replacePrintNUpSession(d *printPreviewDialog,pending printNUpPending,proof printNUpSessionProof)error{
 old:=d.session
 // Native DC ownership stays on the UI thread, as with the existing
 // single-page setup. A remote CreateDCW may still block here.
 device,err:=openConfiguredPrintDevice(proof.name,append([]byte(nil),proof.mode...))
 if err!=nil{return err}
 replacement,err:=preparePrintSessionScaled(device.takeDC(),old.req,old.pages,old.original,d.scaleSettings,pending.perSide,proof)
 device.close()
 if err!=nil{return err}
 // Do not publish a stale replacement after a native call.
 if d.session!=old||d.generation!=pending.generation||d.rangeError!=nil||printCopiesPending(d)||!unchanged(old.req.Input,old.original){
  replacement.close()
  return errPrinterCapability
 }
 d.session=replacement
 d.printerMode=append([]byte(nil),proof.mode...)
 old.close()
 d.index=0
 d.clippedPages=printClippedPageCount(replacement.metrics,replacement.placements)
 a.requestPrintCapabilities(d)
 a.updatePrintPreview(d)
 return nil
}
