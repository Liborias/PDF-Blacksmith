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

// Only explicitly routed, compatible fields are accepted here. Native
// modal properties still require their own transaction policy.
type printNUpModeChange struct{
 field uint32
 value int
 resolution printerResolution
}
func (c printNUpModeChange) valid()bool{
 if c.field==printerResolutionFields{return c.value==0&&c.resolution.x>0&&c.resolution.y>0&&c.resolution.x<=32767&&c.resolution.y<=32767}
 if c.resolution!=(printerResolution{}){return false}
 switch c.field{
 case printerFieldOrientation,printerFieldColor:return c.value==1||c.value==2
 case printerFieldDuplex:return c.value>=1&&c.value<=3
 case printerFieldCopies:return c.value>=1&&c.value<=32767
 case printerFieldCollate:return c.value==0||c.value==1
 case printerFieldPaper,printerFieldSource:return c.value>0&&c.value<=65535
 }
 return false
}
func (c printNUpModeChange) candidate(mode []byte,caps printerCapabilities)([]byte,error){
 if !c.valid(){return nil,errPrinterCapability}
 switch c.field{
 case printerResolutionFields:
  if printResolutionChoiceState(mode,caps,caps.resolutions)!=printDriverAvailable{return nil,errPrinterCapability}
  return candidatePrinterResolution(mode,caps,c.resolution)
 case printerFieldColor,printerFieldDuplex:
  if !printDriverFeatureWritable(mode,caps,c.field,c.value){return nil,errPrinterCapability}
 case printerFieldCopies:
  if c.value>printCopyLimit(mode,caps){return nil,errPrinterCapability}
 case printerFieldCollate:
  if !printCollateAvailable(mode,caps){return nil,errPrinterCapability}
 }
 return candidatePrinterMode(mode,caps,c.field,c.value)
}

// First verify the changed ordinary-print baseline, then separately
// verify the one-up driver mode that will back the app-managed grid.
// Strict byte equality protects unrelated public and private settings.
// A driver that changes private bytes even for orientation is rejected;
// there is no portable way to distinguish those changes from resets.
func preparePrintNUpOrientation(req printNUpDriverRequest,value int,capabilities func(string,[]byte)(printerCapabilities,error),normalize func(string,[]byte)([]byte,error),snapshot func(string,[]byte)(printNUpEvidence,error))printNUpDriverResult{
 return preparePrintNUpModeChange(req,printNUpModeChange{field:printerFieldOrientation,value:value},capabilities,normalize,snapshot)
}
func preparePrintNUpModeChange(req printNUpDriverRequest,change printNUpModeChange,capabilities func(string,[]byte)(printerCapabilities,error),normalize func(string,[]byte)([]byte,error),snapshot func(string,[]byte)(printNUpEvidence,error))printNUpDriverResult{
 fail:=printNUpDriverResult{generation:req.generation,name:req.name,err:errPrinterCapability}
 if req.name==""||!exactPrintNUpMode(req.mode)||!printerNUpSlot(req.mode)||!change.valid(){return fail}
 c,err:=capabilities(req.name,append([]byte(nil),req.mode...))
 if err!=nil{fail.err=err;return fail}
 expected,err:=change.candidate(req.mode,c)
 if err!=nil{return fail}
 baseline,err:=normalize(req.name,append([]byte(nil),expected...))
 if err!=nil{fail.err=err;return fail}
 if !bytes.Equal(baseline,expected){return fail}
 return preparePrintNUpDriver(printNUpDriverRequest{req.generation,req.name,expected},
  func(name string,mode []byte)(bool,error){c,err:=capabilities(name,mode);return c.nupModeSupported,err},
  normalize,snapshot)
}

// A modal property sheet explicitly authorizes changes to multiple fields
// including vendor-private bytes. Verify the exact returned mode, rather
// than treating changes against the old mode as unauthorized. Never
// silently overwrite a driver-side N-up choice made in that dialog.
func preparePrintNUpProperties(req printNUpDriverRequest,supports func(string,[]byte)(bool,error),normalize func(string,[]byte)([]byte,error),snapshot func(string,[]byte)(printNUpEvidence,error))printNUpDriverResult{
 fail:=printNUpDriverResult{generation:req.generation,name:req.name,original:sha256.Sum256(req.mode),err:errPrinterCapability}
 if req.name==""||!exactPrintNUpMode(req.mode)||!printerNUpConfirmed(req.mode){return fail}
 return preparePrintNUpDriver(req,supports,normalize,snapshot)
}
