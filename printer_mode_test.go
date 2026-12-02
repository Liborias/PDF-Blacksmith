package main

import (
 "encoding/binary"
 "testing"
)
func TestPrinterModeBounds(t *testing.T) {
 b:=make([]byte,240)
 binary.LittleEndian.PutUint16(b[68:],220)
 binary.LittleEndian.PutUint16(b[70:],20)
 if !validPrinterMode(b) {t.Fatal("valid mode rejected")}
 if validPrinterMode(b[:239]) {t.Fatal("truncated private data accepted")}
 binary.LittleEndian.PutUint16(b[68:],75)
 if validPrinterMode(b) {t.Fatal("invalid header size accepted")}
 if validPrinterMode(nil) || validPrinterModeSize(maxPrinterModeBytes+1) || validPrinterModeSize(-1) {t.Fatal("invalid allocation accepted")}
}
