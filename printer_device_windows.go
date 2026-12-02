package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var winspool = syscall.NewLazyDLL("winspool.drv")

// GetDefaultPrinterW may perform synchronous spooler/network work. The
// future dialog must account for that; this helper does not show any UI.
func windowsDefaultPrinterName() (string, error) {
	proc := winspool.NewProc("GetDefaultPrinterW")
	return readDefaultPrinterName(func(buffer []uint16) (uint32, error) {
		size := uint32(len(buffer))
		var ok uintptr
		var err error
		if len(buffer) == 0 {
			ok, _, err = proc.Call(0, uintptr(unsafe.Pointer(&size)))
		} else {
			ok, _, err = proc.Call(uintptr(unsafe.Pointer(&buffer[0])), uintptr(unsafe.Pointer(&size)))
		}
		if ok != 0 { return size, nil }
		switch err {
		case syscall.Errno(2): // ERROR_FILE_NOT_FOUND: no default printer
			return size, errNoDefaultPrinter
		case syscall.Errno(122): // ERROR_INSUFFICIENT_BUFFER
			return size, errPrinterNameBuffer
		default:
			return size, fmt.Errorf("GetDefaultPrinterW: %v", err)
		}
	})
}

// Owns a printer DC until closed or transferred to preparePrintSession.
// A DC alone neither submits a job nor opens a print dialog.
type printerDevice struct {
	name string
	dc uintptr
}

func (p *printerDevice) takeDC() uintptr {
	dc := p.dc
	p.dc = 0
	return dc
}

func (p *printerDevice) close() {
	if p.dc != 0 {
		gdi32.NewProc("DeleteDC").Call(p.takeDC())
	}
}

// A nil mode uses the driver's defaults. A non-nil mode is the complete
// driver-supplied DEVMODE snapshot, never a hand-built structure.
func openNamedPrintDevice(name string) (*printerDevice, error) {
 return openConfiguredPrintDevice(name,nil)
}

func openConfiguredPrintDevice(name string,mode []byte) (*printerDevice,error) {
	if name == "" { return nil, errInvalidPrinterName }
	device, err := syscall.UTF16PtrFromString(name)
	if err != nil { return nil, errInvalidPrinterName }
	driver := syscall.StringToUTF16Ptr("WINSPOOL")
 var dc uintptr
 if len(mode)>0 {
  if !validPrinterMode(mode) {return nil,fmt.Errorf("invalid printer mode")}
  dc,_,_=gdi32.NewProc("CreateDCW").Call(uintptr(unsafe.Pointer(driver)),uintptr(unsafe.Pointer(device)),0,uintptr(unsafe.Pointer(&mode[0])))
 } else {
  dc,_,_=gdi32.NewProc("CreateDCW").Call(uintptr(unsafe.Pointer(driver)),uintptr(unsafe.Pointer(device)),0,0)
 }
	if dc == 0 { return nil, fmt.Errorf("CreateDCW: cannot open printer %q", name) }
	return &printerDevice{name: name, dc: dc}, nil
}

func openDefaultPrintDevice() (*printerDevice, error) {
	name, err := windowsDefaultPrinterName()
	if err != nil { return nil, err }
	return openNamedPrintDevice(name)
}
