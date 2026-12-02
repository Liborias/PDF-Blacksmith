//go:build windows && amd64

package main

// Reuse the process-wide capability permits, including closed dialogs.
// A caller owns the generation and retries a busy permit on its UI timer.
// The one-result buffered channel cannot strand a worker when UI closes.
// No HWND/DC/session is captured, and no global printer settings are written.
func beginWindowsPrintNUpDriver(req printNUpDriverRequest)(<-chan printNUpDriverResult,bool){
 if req.name==""||!exactPrintNUpMode(req.mode)||!printerNUpSlot(req.mode){return nil,false}
 if !printCapabilityWorkerSlots.tryAcquire(req.name){return nil,false}
 req.mode=append([]byte(nil),req.mode...)
 out:=make(chan printNUpDriverResult,1)
 go func(){
  defer close(out)
  defer printCapabilityWorkerSlots.release(req.name)
  out<-preparePrintNUpDriver(req,
   func(name string,mode []byte)(bool,error){
    c,err:=windowsPrinterCapabilities(name,mode)
    return c.nupModeSupported,err
   },
   normalizePrinterMode,
   func(name string,mode []byte)(printNUpEvidence,error){
    s,err:=windowsPrintTicketSnapshot(name,mode)
    return s.nup,err
   })
 }()
 return out,true
}

// Same permit pool and immutable request contract as initial N-up.
func beginWindowsPrintNUpModeChange(req printNUpDriverRequest,change printNUpModeChange)(<-chan printNUpDriverResult,bool){
 if req.name==""||!exactPrintNUpMode(req.mode)||!printerNUpSlot(req.mode)||!change.valid(){return nil,false}
 if !printCapabilityWorkerSlots.tryAcquire(req.name){return nil,false}
 req.mode=append([]byte(nil),req.mode...)
 out:=make(chan printNUpDriverResult,1)
 go func(){
  defer close(out)
  defer printCapabilityWorkerSlots.release(req.name)
  out<-preparePrintNUpModeChange(req,change,windowsPrinterCapabilities,normalizePrinterMode,
   func(name string,mode []byte)(printNUpEvidence,error){
    s,err:=windowsPrintTicketSnapshot(name,mode)
    return s.nup,err
   })
 }()
 return out,true
}

// Caller already owns the same-queue permit acquired before showing the
// native property sheet. Ownership transfers to this worker on success.
func beginWindowsPrintNUpPropertiesWithPermit(req printNUpDriverRequest)(<-chan printNUpDriverResult,bool){
 if req.name==""||!exactPrintNUpMode(req.mode)||!printerNUpConfirmed(req.mode){return nil,false}
 req.mode=append([]byte(nil),req.mode...)
 out:=make(chan printNUpDriverResult,1)
 go func(){
  defer close(out)
  defer printCapabilityWorkerSlots.release(req.name)
  out<-preparePrintNUpProperties(req,
   func(name string,mode []byte)(bool,error){
    c,err:=windowsPrinterCapabilities(name,mode)
    return c.nupModeSupported,err
   },normalizePrinterMode,
   func(name string,mode []byte)(printNUpEvidence,error){
    s,err:=windowsPrintTicketSnapshot(name,mode)
    return s.nup,err
   })
 }()
 return out,true
}
