//go:build windows && amd64

package main

// Only on the spool worker. Share bounded process-wide provider permits.
// A busy or rejected provider fails closed without opening a print job.
func recheckWindowsPrintNUp(name string,mode []byte,proof printNUpSessionProof)bool{
 if !proof.matchesDevice(name,mode)||!printCapabilityWorkerSlots.tryAcquire(name){return false}
 defer printCapabilityWorkerSlots.release(name)
 return recheckPrintNUp(name,mode,proof,normalizePrinterMode,func(name string,mode []byte)(printNUpEvidence,error){
  s,err:=windowsPrintTicketSnapshot(name,mode)
  return s.nup,err
 })
}
