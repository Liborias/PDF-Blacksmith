package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

// Level 4 is the fast local spooler snapshot of installed local printers
// and the current user's connected remote printers (including virtual
// queues). It is not a network-wide discovery or a reachability check.
func windowsPrinterNames() ([]string,error) {
	proc:=winspool.NewProc("EnumPrintersW")
	const flags=0x2|0x4 // PRINTER_ENUM_LOCAL | PRINTER_ENUM_CONNECTIONS
	return readPrinterList(func(buf []byte)(uint32,uint32,uint64,error) {
		var needed,returned uint32
		var ptr uintptr
		var ok uintptr
		var err error
		if len(buf)==0 {
			ok,_,err=proc.Call(flags,0,4,0,0,uintptr(unsafe.Pointer(&needed)),uintptr(unsafe.Pointer(&returned)))
		} else {
			ptr=uintptr(unsafe.Pointer(&buf[0]))
			ok,_,err=proc.Call(flags,0,4,uintptr(unsafe.Pointer(&buf[0])),uintptr(len(buf)),uintptr(unsafe.Pointer(&needed)),uintptr(unsafe.Pointer(&returned)))
		}
		if ok!=0 {return needed,returned,uint64(ptr),nil}
		if err==syscall.Errno(122) {return needed,returned,0,errPrinterListBuffer}
		return needed,returned,0,fmt.Errorf("EnumPrintersW: %v",err)
	},int(unsafe.Sizeof(uintptr(0))))
}

// Default lookup failure must never hide an otherwise usable printer list.
// Return it separately so the UI can report it and allow manual selection.
func windowsPrinterChoices() (choices []printerChoice, defaultErr, listErr error) {
	names,err:=windowsPrinterNames()
	if err!=nil {return nil,nil,err}
	defaultName,defaultErr:=windowsDefaultPrinterName()
	return printerChoices(names,defaultName),defaultErr,nil
}
