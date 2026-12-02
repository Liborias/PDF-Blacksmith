//go:build windows && amd64

package main

import (
 "encoding/binary"
 "runtime"
 "syscall"
 "unsafe"
)

// Win64 IStream vtable slots: IUnknown 0..2, Read 3, Write 4, Seek 5.
// This isolated diagnostic adapter is intentionally not called by the
// existing printer capability queue until its separate scheduling is approved.
type ticketStream struct{ table *[14]uintptr }

func (s *ticketStream) release(){syscall.SyscallN(s.table[2],uintptr(unsafe.Pointer(s)))}
func (s *ticketStream) seek(origin uintptr)(uint64,error){
 var pos uint64
 hr,_,_:=syscall.SyscallN(s.table[5],uintptr(unsafe.Pointer(s)),0,origin,uintptr(unsafe.Pointer(&pos)))
 if int32(hr)<0{return 0,errPrintTicket}
 return pos,nil
}
func (s *ticketStream) boundedBytes()([]byte,error){
 n,err:=s.seek(2)
 if err!=nil||n==0||n>maxPrintTicketBytes{return nil,errPrintTicket}
 if pos,err:=s.seek(0);err!=nil||pos!=0{return nil,errPrintTicket}
 data:=make([]byte,int(n))
 var read uint32
 hr,_,_:=syscall.SyscallN(s.table[3],uintptr(unsafe.Pointer(s)),uintptr(unsafe.Pointer(&data[0])),uintptr(len(data)),uintptr(unsafe.Pointer(&read)))
 runtime.KeepAlive(data)
 if int32(hr)<0||int(read)!=len(data){return nil,errPrintTicket}
 return data,nil
}
func newTicketStream(create *syscall.LazyProc)(*ticketStream,error){
 var stream *ticketStream
 hr,_,_:=create.Call(0,1,uintptr(unsafe.Pointer(&stream))) // free HGLOBAL on final Release
 if int32(hr)<0||stream==nil{return nil,errPrintTicket}
 return stream,nil
}

// Must be called off the UI thread, with a copied, accepted DEVMODE.
// All provider calls and COM cleanup stay on one OS thread. This is a
// blocking driver API; the size cap applies to reading/parsing, not to
// allocations inside the native provider or its memory stream.
func windowsPrintTicketSnapshot(name string,mode []byte)(printTicketSnapshot,error){
 var empty printTicketSnapshot
 if name==""||!validPrinterMode(mode){return empty,errPrintTicket}
 device,err:=syscall.UTF16PtrFromString(name);if err!=nil{return empty,errPrintTicket}
 n:=int(binary.LittleEndian.Uint16(mode[68:70]))+int(binary.LittleEndian.Uint16(mode[70:72]))
 input:=append([]byte(nil),mode[:n]...)
 pt:=syscall.NewLazyDLL("prntvpt.dll")
 ole:=syscall.NewLazyDLL("ole32.dll")
 auto:=syscall.NewLazyDLL("oleaut32.dll")
 open,closeProvider:=pt.NewProc("PTOpenProvider"),pt.NewProc("PTCloseProvider")
 convert,capabilities:=pt.NewProc("PTConvertDevModeToPrintTicket"),pt.NewProc("PTGetPrintCapabilities")
 initCOM,uninitCOM,create:=ole.NewProc("CoInitializeEx"),ole.NewProc("CoUninitialize"),ole.NewProc("CreateStreamOnHGlobal")
 freeBSTR:=auto.NewProc("SysFreeString")
 for _,p:=range []*syscall.LazyProc{open,closeProvider,convert,capabilities,initCOM,uninitCOM,create,freeBSTR}{
  if p.Find()!=nil{return empty,errPrintTicket}
 }
 runtime.LockOSThread()
 defer runtime.UnlockOSThread()
 hr,_,_:=initCOM.Call(0,0) // COINIT_MULTITHREADED
 if int32(hr)<0{return empty,errPrintTicket}
 defer uninitCOM.Call()
 var provider uintptr
 hr,_,_=open.Call(uintptr(unsafe.Pointer(device)),1,uintptr(unsafe.Pointer(&provider)))
 if int32(hr)!=0||provider==0{return empty,errPrintTicket}
 defer closeProvider.Call(provider)
 ticket,err:=newTicketStream(create);if err!=nil{return empty,err}
 defer ticket.release()
 caps,err:=newTicketStream(create);if err!=nil{return empty,err}
 defer caps.release()
 hr,_,_=convert.Call(provider,uintptr(len(input)),uintptr(unsafe.Pointer(&input[0])),2,uintptr(unsafe.Pointer(ticket))) // kPTJobScope
 runtime.KeepAlive(input)
 runtime.KeepAlive(device)
 if int32(hr)!=0{return empty,errPrintTicket}
 raw,err:=ticket.boundedBytes();if err!=nil{return empty,err}
 current,err:=parsePrintTicketXML(raw,"PrintTicket");if err!=nil{return empty,err}
 nup:=newPrintNUpEvidence(name,mode,raw)
 if pos,err:=ticket.seek(0);err!=nil||pos!=0{return empty,errPrintTicket}
 var message uintptr
 hr,_,_=capabilities.Call(provider,uintptr(unsafe.Pointer(ticket)),uintptr(unsafe.Pointer(caps)),uintptr(unsafe.Pointer(&message)))
 if message!=0{freeBSTR.Call(message)}
 if int32(hr)!=0{return empty,errPrintTicket}
 raw,err=caps.boundedBytes();if err!=nil{return empty,err}
 inventory,err:=parsePrintTicketXML(raw,"PrintCapabilities");if err!=nil{return empty,err}
 return printTicketSnapshot{current:current,capabilities:inventory,nup:nup},nil
}
