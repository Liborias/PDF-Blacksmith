package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
)

// Conservative: accept only the N-up bit and DWORD changing. Even opaque
// private bytes must remain identical until a driver-specific equivalence
// check is available. Reject rather than silently reset other settings.
func printNUpPreservesMode(before,after []byte) bool {
 if !printerNUpSlot(before)||!printerNUpConfirmed(after)||len(before)!=len(after){return false}
 expected,err:=candidatePrinterOneUp(before,true)
 return err==nil&&bytes.Equal(expected,after)
}

type printNUpDriverRequest struct {
 generation uint64
 name string
 mode []byte
}
type printNUpDriverResult struct {
 generation uint64
 name string
 original [32]byte
 mode []byte
 evidence printNUpEvidence
 err error
}

func preparePrintNUpDriver(req printNUpDriverRequest, supports func(string,[]byte)(bool,error), normalize func(string,[]byte)([]byte,error), snapshot func(string,[]byte)(printNUpEvidence,error)) printNUpDriverResult {
 result:=printNUpDriverResult{generation:req.generation,name:req.name,original:sha256.Sum256(req.mode),err:errPrinterCapability}
 if req.name==""||!printerNUpSlot(req.mode){return result}
 // Each provider receives an independent copy. Never publish partial state.
 supported,err:=supports(req.name,append([]byte(nil),req.mode...))
 if err!=nil{result.err=err;return result}
 candidate,err:=candidatePrinterOneUp(req.mode,supported)
 if err!=nil{return result}
 accepted,err:=normalize(req.name,candidate)
 if err!=nil{result.err=err;return result}
 if !printNUpPreservesMode(req.mode,accepted){return result}
 mode:=append([]byte(nil),accepted...)
 evidence,err:=snapshot(req.name,append([]byte(nil),mode...))
 if err!=nil{result.err=err;return result}
 if !printNUpDriverSafe(req.name,mode,evidence){return result}
 result.mode,result.evidence,result.err=mode,evidence,nil
 return result
}

func (r printNUpDriverResult) matches(generation uint64,name string,mode []byte) bool {
 return r.err==nil&&r.generation==generation&&r.name==name&&r.original==sha256.Sum256(mode)&&printNUpPreservesMode(mode,r.mode)&&printNUpDriverSafe(name,r.mode,r.evidence)
}

// Check the declared mode length before handing bytes to a native provider.
func exactPrintNUpMode(mode []byte) bool {
 return validPrinterMode(mode)&&int(binary.LittleEndian.Uint16(mode[68:70]))+int(binary.LittleEndian.Uint16(mode[70:72]))==len(mode)
}

// First verify the changed ordinary-print baseline, then separately
// verify the one-up driver mode that will back the app-managed grid.
// Strict byte equality protects unrelated public and private settings.
// A driver that changes private bytes even for orientation is rejected;
// there is no portable way to distinguish those changes from resets.
func preparePrintNUpOrientation(req printNUpDriverRequest,value int,capabilities func(string,[]byte)(printerCapabilities,error),normalize func(string,[]byte)([]byte,error),snapshot func(string,[]byte)(printNUpEvidence,error))printNUpDriverResult{
 fail:=printNUpDriverResult{generation:req.generation,name:req.name,err:errPrinterCapability}
 if req.name==""||!exactPrintNUpMode(req.mode)||!printerNUpSlot(req.mode)||value!=1&&value!=2{return fail}
 c,err:=capabilities(req.name,append([]byte(nil),req.mode...))
 if err!=nil{fail.err=err;return fail}
 expected,err:=candidatePrinterMode(req.mode,c,printerFieldOrientation,value)
 if err!=nil{return fail}
 baseline,err:=normalize(req.name,append([]byte(nil),expected...))
 if err!=nil{fail.err=err;return fail}
 if !bytes.Equal(baseline,expected){return fail}
 return preparePrintNUpDriver(printNUpDriverRequest{req.generation,req.name,expected},
  func(name string,mode []byte)(bool,error){c,err:=capabilities(name,mode);return c.nupModeSupported,err},
  normalize,snapshot)
}
