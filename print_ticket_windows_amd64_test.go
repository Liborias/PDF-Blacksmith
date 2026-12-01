//go:build windows && amd64

package main

import (
 "bytes"
 "syscall"
 "testing"
 "unsafe"
)

// Test actual native stream ABI on Windows without requiring a printer.
func TestPrintTicketNativeStream(t *testing.T){
 create:=syscall.NewLazyDLL("ole32.dll").NewProc("CreateStreamOnHGlobal")
 if err:=create.Find();err!=nil{t.Fatal(err)}
 s,err:=newTicketStream(create);if err!=nil{t.Fatal(err)}
 defer s.release()
 if _,err:=s.boundedBytes();err==nil{t.Fatal("empty stream accepted")}
 data:=[]byte("print-ticket-stream")
 var written uint32
 hr,_,_:=syscall.SyscallN(s.table[4],uintptr(unsafe.Pointer(s)),uintptr(unsafe.Pointer(&data[0])),uintptr(len(data)),uintptr(unsafe.Pointer(&written)))
 if int32(hr)<0||written!=uint32(len(data)){t.Fatal("write",hr,written)}
 got,err:=s.boundedBytes();if err!=nil||!bytes.Equal(got,data){t.Fatal(got,err)}
 if _,err:=s.seek(0);err!=nil{t.Fatal(err)}
}
