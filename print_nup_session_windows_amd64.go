//go:build windows && amd64

package main

import "bytes"

// Explicit N-up selection, with proof attached to the replacement DC.
func (a *app) beginPrintNUpSession(d *printPreviewDialog,perSide int)bool{
 if !d.setup||d.opening||d.nupPending.results!=nil||!d.rangeReady||d.rangeError!=nil||d.session==nil||printCopiesPending(d)||d.nupControls.gapInvalid||d.printerIndex<0||d.printerIndex>=len(d.printers){return false}
 if perSide==1{return false}
 if _,_,ok:=printNUpGrid(d.session.metrics,perSide);!ok{return false}
 if !unchanged(d.session.req.Input,d.session.original){return false}
 name:=d.printers[d.printerIndex].name
 out,ok:=beginWindowsPrintNUpDriver(printNUpDriverRequest{d.generation,name,d.printerMode})
 if !ok{return false}
 d.nupErr=nil
 d.nupPending=printNUpPending{results:out,generation:d.generation,perSide:perSide}
 return true
}

func (d *printPreviewDialog) nupModeChangeAvailable()bool{
 return d.nupModeChangeBaseAvailable()&&!printCopiesPending(d)&&!d.nupControls.gapInvalid
}
// Copy draft controls remain usable while dirty; other mode changes do not.
func (d *printPreviewDialog) nupModeChangeBaseAvailable()bool{
 if d.opening||d.nupPending.results!=nil||d.nupOriginalMode==nil||d.session==nil||!d.rangeReady||d.rangeError!=nil||d.nupControls.gapInvalid||!d.capabilityQueue.ready||d.printerIndex<0||d.printerIndex>=len(d.printers){return false}
 name:=d.printers[d.printerIndex].name
 return d.nupCount()>1&&d.session.nupProof.matchesDevice(name,d.printerMode)&&printNUpPreservesMode(d.nupOriginalMode,d.printerMode)
}
func (a *app) beginPrintNUpModeChange(d *printPreviewDialog,change printNUpModeChange)bool{
 if !d.nupModeChangeAvailable()||!unchanged(d.session.req.Input,d.session.original){return false}
 candidate,err:=change.candidate(d.nupOriginalMode,d.capabilityQueue.capabilities)
 if err!=nil{return false}
 name:=d.printers[d.printerIndex].name
 out,ok:=beginWindowsPrintNUpModeChange(printNUpDriverRequest{d.generation,name,d.nupOriginalMode},change)
 if !ok{return false}
 d.nupErr=nil
 d.nupPending=printNUpPending{results:out,generation:d.generation,perSide:d.nupCount(),change:change,baseline:candidate}
 return true
}

// Keep combo labels at their last confirmed selection until a fresh
// transaction succeeds. Rebuild only after an explicit user gesture.
func (a *app) requestPrintNUpModeChange(d *printPreviewDialog,change printNUpModeChange){
 if change.field==printerFieldPaper||change.field==printerFieldSource{d.paperControls.populated=false}
 if change.field==printerResolutionFields{d.colorControls.populated=false}
 if !a.beginPrintNUpModeChange(d,change){d.nupErr=errPrinterCapability}
 a.refreshPrintPreview(d)
}

func (a *app) pollPrintNUpSession(d *printPreviewDialog){
 pending:=d.nupPending
 if pending.results==nil||d.opening{return}
 select{
 case result,ok:=<-pending.results:
  d.nupPending=printNUpPending{}
  defer a.refreshPrintPreview(d)
  if !ok||pending.generation!=d.generation||d.session==nil||d.rangeError!=nil||printCopiesPending(d)||d.nupControls.gapInvalid||d.printerIndex<0||d.printerIndex>=len(d.printers){return}
  name:=d.printers[d.printerIndex].name
  if result.generation!=pending.generation||result.name!=name{return}
  if result.err!=nil{d.nupErr=result.err;return}
  baseline:=d.printerMode
  if pending.properties{
   if !d.nupScaleChangeAvailable()||d.nupCount()!=pending.perSide||!bytes.Equal(d.printerMode,pending.previousMode)||!printerNUpConfirmed(pending.baseline){d.nupErr=errPrinterCapability;return}
   baseline=pending.baseline
  }else if pending.change.field!=0{
   if !d.nupModeChangeAvailable()||d.nupCount()!=pending.perSide{d.nupErr=errPrinterCapability;return}
   expected,err:=pending.change.candidate(d.nupOriginalMode,d.capabilityQueue.capabilities)
   if err!=nil||!bytes.Equal(expected,pending.baseline){d.nupErr=errPrinterCapability;return}
   baseline=pending.baseline
  }
  proof,ok:=verifiedPrintNUpProof(result,d.generation,name,baseline)
  if !ok{d.nupErr=errPrinterCapability;return}
  d.opening=true
  d.nupErr=a.replacePrintNUpSession(d,pending,proof)
  d.opening=false
 default:
 }
}

func (a *app) replacePrintNUpSession(d *printPreviewDialog,pending printNUpPending,proof printNUpSessionProof)error{
 old:=d.session
 // Native DC ownership stays on the UI thread, as with the existing
 // single-page setup. A remote CreateDCW may still block here.
 device,err:=openConfiguredPrintDevice(proof.name,append([]byte(nil),proof.mode...))
 if err!=nil{return err}
 replacement,err:=preparePrintSessionScaledWithGaps(device.takeDC(),old.req,old.pages,old.original,printScaleSettings{mode:printScaleFit},pending.perSide,proof,d.nupControls.gaps)
 device.close()
 if err!=nil{return err}
 // Do not publish a stale replacement after a native call.
 if d.session!=old||d.generation!=pending.generation||d.rangeError!=nil||printCopiesPending(d)||d.nupControls.gapInvalid||!unchanged(old.req.Input,old.original){
  replacement.close()
  return errPrinterCapability
 }
 if d.nupOriginalMode==nil{
  d.nupOriginalMode=append([]byte(nil),d.printerMode...)
  d.nupOriginalScale=d.scaleSettings
 }else if pending.change.field!=0||pending.properties{
  d.nupOriginalMode=append([]byte(nil),pending.baseline...)
 }
 replacement.nupDeviceName=proof.name
 replacement.nupDeviceMode=append([]byte(nil),proof.mode...)
 d.scaleSettings=printScaleSettings{mode:printScaleFit}
 d.session=replacement
 d.printerMode=append([]byte(nil),proof.mode...)
 old.close()
 d.index=0
 d.clippedPages=printClippedPageCount(replacement.metrics,replacement.placements)
 a.requestPrintCapabilities(d)
 a.updatePrintPreview(d)
 return nil
}

// Explicit scale selection does not need a new driver capability query:
// it retains the exact already verified DMNUP_ONEUP mode. Do not restore
// the pre-N-up baseline here, which could contain driver-side N-up.
func (d *printPreviewDialog) nupScaleChangeAvailable()bool{
 if d.opening||d.nupPending.results!=nil||d.nupOriginalMode==nil||d.session==nil||!d.rangeReady||d.rangeError!=nil||printCopiesPending(d)||d.nupControls.gapInvalid||d.printerIndex<0||d.printerIndex>=len(d.printers){return false}
 name:=d.printers[d.printerIndex].name
 return d.nupCount()>1&&d.session.nupProof.matchesDevice(name,d.printerMode)&&d.session.nupProof.matchesDevice(d.session.nupDeviceName,d.session.nupDeviceMode)&&printNUpPreservesMode(d.nupOriginalMode,d.printerMode)
}

func (a *app) exitPrintNUpForScale(d *printPreviewDialog,next printScaleSettings)error{
 if next.mode!=printScaleActual&&next.mode!=printScaleCustom{return errPrintScaleValue}
 return a.exitPrintNUp(d,next,false)
}

// Manual 1 and explicit scale selection share the same verified mode.
// Manual 1 is also an escape from invalid range/gap drafts. It keeps
// the range error until revalidated, and discards only the gap draft.
func (a *app) exitPrintNUp(d *printPreviewDialog,next printScaleSettings,manual bool)error{
 old:=d.session
 if old==nil||d.nupOriginalMode==nil||d.nupPending.results!=nil||printCopiesPending(d)||!unchanged(old.req.Input,old.original)||d.printerIndex<0||d.printerIndex>=len(d.printers){return errPrinterCapability}
 if !manual&&(d.rangeError!=nil||d.nupControls.gapInvalid){return errPrinterCapability}
 name:=d.printers[d.printerIndex].name
 proof:=old.nupProof
 mode,ok:=printNUpExitMode(d.nupOriginalMode,d.printerMode,name,old.nupDeviceName,old.nupDeviceMode,proof)
 if !ok{return errPrinterCapability}
 generation:=d.generation
 device,err:=openConfiguredPrintDevice(name,append([]byte(nil),mode...))
 if err!=nil{return err}
 replacement,err:=preparePrintSessionScaled(device.takeDC(),old.req,old.pages,old.original,next,1,proof)
 device.close()
 if err!=nil{return err}
 if d.session!=old||d.generation!=generation||printCopiesPending(d)||!bytes.Equal(mode,d.printerMode)||!unchanged(old.req.Input,old.original)||!validPrintSpoolPlan(replacement.metrics,replacement.sidePlan,replacement.placements,len(replacement.pages))||!manual&&(d.rangeError!=nil||d.nupControls.gapInvalid){
  replacement.close()
  return errPrinterCapability
 }
 replacement.nupDeviceName=name
 replacement.nupDeviceMode=append([]byte(nil),mode...)
 d.session=replacement
 d.printerMode=mode
 d.scaleSettings=next
 d.nupOriginalMode=nil
 d.nupOriginalScale=printScaleSettings{}
 old.close()
 d.index=0
 d.clippedPages=printClippedPageCount(replacement.metrics,replacement.placements)
 a.requestPrintCapabilities(d)
 if manual{
  a.restoreConfirmedPrintGapText(d)
  a.applyPrintRange(d)
 }else{a.updatePrintPreview(d)}
 return nil
}

// Keep the old session and its preview intact while the driver modal is
// open and while its returned mode is checked by the bounded worker.
func (a *app) editPrintNUpPrinterProperties(d *printPreviewDialog){
 if !d.nupScaleChangeAvailable()||d.listLoading||!unchanged(d.session.req.Input,d.session.original){return}
 name:=d.printers[d.printerIndex].name
 if !printCapabilityWorkerSlots.tryAcquire(name){
  d.nupErr=errPrinterCapability
  a.refreshPrintPreview(d)
  return
 }
 transferred:=false
 defer func(){if !transferred{printCapabilityWorkerSlots.release(name)}}()
 old,generation:=d.session,d.generation
 previous:=append([]byte(nil),d.printerMode...)
 d.opening=true
 a.refreshPrintPreview(d)
 defer func(){d.opening=false;a.refreshPrintPreview(d)}()
 mode,accepted,err:=printerDocumentMode(d.hwnd,name,previous,true)
 if err==nil&&!accepted{return} // Cancel does not change settings or status.
 if err!=nil{
  d.nupErr=err
  notice(d.hwnd,a.uiText(uiMessage("win32.PrintDialog.CannotApplyPrinterSettingsPreviousStateWasKept")),0x30)
  return
 }
 if d.session!=old||d.generation!=generation||!bytes.Equal(previous,d.printerMode)||!unchanged(old.req.Input,old.original)||d.printerIndex<0||d.printerIndex>=len(d.printers)||d.printers[d.printerIndex].name!=name{
  d.nupErr=errPrinterCapability
  return
 }
 if !exactPrintNUpMode(mode)||!printerNUpConfirmed(mode){
  d.nupErr=errPrinterCapability
  notice(d.hwnd,a.uiText(uiMessage("win32.PrintDialog.NUpPropertiesConflict")),0x30)
  return
 }
 // Even an unchanged modal result is verified again: the driver may
 // have changed its capabilities or ticket interpretation.
 out,ok:=beginWindowsPrintNUpPropertiesWithPermit(printNUpDriverRequest{generation,name,mode})
 if !ok{d.nupErr=errPrinterCapability;return}
 transferred=true
 d.nupErr=nil
 d.nupPending=printNUpPending{results:out,generation:generation,perSide:d.nupCount(),properties:true,baseline:append([]byte(nil),mode...),previousMode:previous}
}
