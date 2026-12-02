package main

import (
 "fmt"
 "syscall"
 "unsafe"
)

// Fetch the driver's complete DEVMODEW including private data. For an
// interactive request, pass a copy of the previously accepted settings;
// a canceled or failed property sheet cannot mutate that snapshot.
func printerDocumentMode(owner uintptr,name string,previous []byte,prompt bool) ([]byte,bool,error) {
 device,err:=syscall.UTF16PtrFromString(name)
 if err!=nil || name=="" {return nil,false,errInvalidPrinterName}
 var handle uintptr
 ok,_,_:=winspool.NewProc("OpenPrinterW").Call(uintptr(unsafe.Pointer(device)),uintptr(unsafe.Pointer(&handle)),0)
 if ok==0 || handle==0 {return nil,false,fmt.Errorf("OpenPrinterW: %q",name)}
 defer winspool.NewProc("ClosePrinter").Call(handle)
 proc:=winspool.NewProc("DocumentPropertiesW")
 size,_,_:=proc.Call(owner,handle,uintptr(unsafe.Pointer(device)),0,0,0)
 n:=int(int32(size))
 if !validPrinterModeSize(n) {return nil,false,fmt.Errorf("DocumentPropertiesW: invalid mode size")}
 output:=make([]byte,n)
 const dmOutBuffer=2
 const dmInPrompt=4
 const dmInBuffer=8
 flags:=uintptr(dmOutBuffer)
 var input []byte
 if prompt {flags|=dmInPrompt}
 if len(previous)>0 {
  if !validPrinterMode(previous) {return nil,false,fmt.Errorf("invalid previous printer mode")}
  input=append([]byte(nil),previous...)
  flags|=dmInBuffer
 }
 var result uintptr
 if len(input)>0 {
  result,_,_=proc.Call(owner,handle,uintptr(unsafe.Pointer(device)),uintptr(unsafe.Pointer(&output[0])),uintptr(unsafe.Pointer(&input[0])),flags)
 } else {
  result,_,_=proc.Call(owner,handle,uintptr(unsafe.Pointer(device)),uintptr(unsafe.Pointer(&output[0])),0,flags)
 }
 if prompt && int32(result)==2 {return nil,false,nil} // IDCANCEL
 if int32(result)!=1 || !validPrinterMode(output) {return nil,false,fmt.Errorf("DocumentPropertiesW: invalid or rejected mode")}
 return output,true,nil
}
