package main

import "encoding/binary"

// DEVMODEW begins with 32 UTF-16 characters and four WORDs. dmSize
// covers the public portion; dmDriverExtra is opaque driver-owned data.
const minPrinterModeBytes=76
const maxPrinterModeBytes=1024*1024

func validPrinterModeSize(n int) bool {
 return n>=minPrinterModeBytes && n<=maxPrinterModeBytes
}

func validPrinterMode(mode []byte) bool {
 if !validPrinterModeSize(len(mode)) {return false}
 public:=int(binary.LittleEndian.Uint16(mode[68:70]))
 extra:=int(binary.LittleEndian.Uint16(mode[70:72]))
 return public>=minPrinterModeBytes && public+extra<=len(mode)
}
