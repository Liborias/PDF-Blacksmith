package main

import (
 "encoding/binary"
 "syscall"
 "unsafe"
)

func printerCapabilityPort(name *uint16)(string,error) {
 var handle uintptr
 ok,_,_:=winspool.NewProc("OpenPrinterW").Call(uintptr(unsafe.Pointer(name)),uintptr(unsafe.Pointer(&handle)),0)
 if ok==0 || handle==0 {return "",errPrinterCapability}
 defer winspool.NewProc("ClosePrinter").Call(handle)
 proc:=winspool.NewProc("GetPrinterW")
 var needed uint32
 proc.Call(handle,5,0,0,uintptr(unsafe.Pointer(&needed)))
 ptrSize:=int(unsafe.Sizeof(uintptr(0)))
 for attempt:=0;attempt<3;attempt++ {
  if needed<uint32(2*ptrSize+12) || needed>1024*1024 {return "",errPrinterCapability}
  buf:=make([]byte,int(needed))
  ok,_,err:=proc.Call(handle,5,uintptr(unsafe.Pointer(&buf[0])),uintptr(len(buf)),uintptr(unsafe.Pointer(&needed)))
  if ok==0 {
   if err==syscall.Errno(122) && needed>uint32(len(buf)) {continue}
   return "",errPrinterCapability
  }
  if needed>uint32(len(buf)) || needed<uint32(2*ptrSize+12) {return "",errPrinterCapability}
  base:=uint64(uintptr(unsafe.Pointer(&buf[0])))
  var port uint64
  if ptrSize==8 {port=binary.LittleEndian.Uint64(buf[ptrSize:])} else {port=uint64(binary.LittleEndian.Uint32(buf[ptrSize:]))}
  if port<base {return "",errPrinterCapability}
  offset:=port-base
  if offset<uint64(2*ptrSize+12) || offset>=uint64(needed) || offset%2!=0 {return "",errPrinterCapability}
  for i:=int(offset);i+1<int(needed);i+=2 {
   if binary.LittleEndian.Uint16(buf[i:])==0 {
    if i==int(offset) {return "",errPrinterCapability}
    return printerCapabilityName(buf[int(offset):i]),nil
   }
  }
  return "",errPrinterCapability
 }
 return "",errPrinterCapability
}

// Query only; schedule off the UI thread when wired up.
func windowsPrinterCapabilities(name string,mode []byte)(printerCapabilities,error) {
 var c printerCapabilities
 if !validPrinterMode(mode) || name=="" {return c,errPrinterCapability}
 device,err:=syscall.UTF16PtrFromString(name)
 if err!=nil {return c,err}
 portName,err:=printerCapabilityPort(device)
 if err!=nil {return c,err}
 port,err:=syscall.UTF16PtrFromString(portName)
 if err!=nil {return c,err}
 proc:=winspool.NewProc("DeviceCapabilitiesW")
 query:=func(cap uintptr,output []byte)int32 {
  var r uintptr
  if len(output)==0 {
   r,_,_=proc.Call(uintptr(unsafe.Pointer(device)),uintptr(unsafe.Pointer(port)),cap,0,uintptr(unsafe.Pointer(&mode[0])))
  } else {
   r,_,_=proc.Call(uintptr(unsafe.Pointer(device)),uintptr(unsafe.Pointer(port)),cap,uintptr(unsafe.Pointer(&output[0])),uintptr(unsafe.Pointer(&mode[0])))
  }
  return int32(r)
 }
 fields:=query(1,nil)
 if fields==-1 {return c,errPrinterCapability}
 c.fields=printerCapabilityFields(mode,uint32(fields))
 c.nupModeSupported=uint32(fields)&printerFieldNUp!=0&&printerNUpSlot(mode)
 angle:=query(17,nil)
 colorResult,duplexResult:=query(32,nil),query(7,nil)
 c.diagnostics=printerCapabilityDiagnostics{captured:true,fields:uint32(fields),color:colorResult,duplex:duplexResult,orientation:angle,resolutionCount:-1}
 c.landscape=angle==90 || angle==270
 c.color=colorResult==1
 c.duplex=duplexResult==1
 c.collate=query(22,nil)==1
 copies:=query(18,nil)
 if copies>0 {c.maxCopies=min(int(copies),32767)}
 // API has no output byte-length argument. Reserve bounded headroom
 // for count changes; reject inconsistent results. Trust driver contract.
 const maxEntries=65536
 array:=func(cap uintptr,stride int)[]byte {
  count:=query(cap,nil)
  if cap==13{c.diagnostics.resolutionCount=count}
  if count<=0 || count>maxEntries {return nil}
  buf:=make([]byte,maxEntries*stride)
  n:=query(cap,buf)
  if n!=count || n<=0 || n>maxEntries {if cap==13{c.diagnostics.resolutionCount=-1};return nil}
  return buf[:int(n)*stride]
 }
 c.nupCounts=decodePrinterNUpCounts(array(33,4)) // DC_NUP: supported counts only
 if c.fields&printerFieldPaper!=0 {
  ids,names,sizes:=array(2,2),array(16,128),array(3,8)
  if ids!=nil && names!=nil && sizes!=nil {c.papers=decodePrinterMedia(ids,names,sizes,64)}
 }
 if c.fields&printerFieldSource!=0 {
  ids,names:=array(6,2),array(12,48)
  if ids!=nil && names!=nil {c.bins=decodePrinterMedia(ids,names,nil,24)}
 }
 if c.fields&(printerFieldQuality|printerFieldYResolution)==(printerFieldQuality|printerFieldYResolution) {
  c.resolutions=decodePrinterResolutions(array(13,8))
 }
 return c,nil
}
func normalizePrinterMode(name string,candidate []byte)([]byte,error) {
 if !validPrinterMode(candidate) {return nil,errPrinterCapability}
 mode,accepted,err:=printerDocumentMode(0,name,candidate,false)
 if err!=nil {return nil,err}
 if !accepted {return nil,errPrinterCapability}
 return mode,nil
}
