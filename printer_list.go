package main

import (
	"encoding/binary"
	"errors"
	"sort"
	"strings"
	"unicode/utf16"
)

var (
	errPrinterListBuffer = errors.New("printer list buffer too small")
	errInvalidPrinterList = errors.New("invalid printer list returned by spooler")
)

const maxPrinterListBytes = 32 * 1024 * 1024

// PRINTER_INFO_4 contains two native pointers and a DWORD. The returned
// pointers refer to the same caller-owned buffer. Decode offsets, never
// dereference an unchecked pointer from the driver.
func decodePrinterList4(buffer []byte, base uint64, count uint32, pointerSize int) ([]string, error) {
	if pointerSize != 4 && pointerSize != 8 { return nil, errInvalidPrinterList }
	stride := 3 * pointerSize
	if uint64(count) > uint64(len(buffer)/stride) { return nil, errInvalidPrinterList }
	tableEnd := int(count)*stride
	names := make([]string, 0, count)
	for i:=0; i<int(count); i++ {
		record:=buffer[i*stride:]
		var ptr uint64
		if pointerSize==8 {ptr=binary.LittleEndian.Uint64(record)} else {ptr=uint64(binary.LittleEndian.Uint32(record))}
		if ptr<base {return nil,errInvalidPrinterList}
		offset:=ptr-base
		if offset<uint64(tableEnd) || offset>=uint64(len(buffer)) || offset%2!=0 {return nil,errInvalidPrinterList}
		units:=make([]uint16,0,64)
		terminated:=false
		for p:=int(offset); p+1<len(buffer) && len(units)<maxPrinterNameUnits; p+=2 {
			u:=binary.LittleEndian.Uint16(buffer[p:p+2])
			if u==0 {terminated=true;break}
			units=append(units,u)
		}
		if !terminated || len(units)==0 {return nil,errInvalidPrinterList}
		names=append(names,string(utf16.Decode(units)))
	}
	return names,nil
}

// The query returns bytes used/required, record count and buffer base.
// The two-call spooler snapshot can grow; bound allocation and retries.
func readPrinterList(query func([]byte)(uint32,uint32,uint64,error),pointerSize int) ([]string,error) {
	size,count,_,err:=query(nil)
	if err==nil {
		if size==0 && count==0 {return nil,nil}
		return nil,errInvalidPrinterList
	}
	if !errors.Is(err,errPrinterListBuffer) {return nil,err}
	for attempt:=0;attempt<4;attempt++ {
		if size==0 || size>maxPrinterListBytes {return nil,errInvalidPrinterList}
		buf:=make([]byte,int(size))
		used,n,base,err:=query(buf)
		if errors.Is(err,errPrinterListBuffer) {
			if used<=size {return nil,errInvalidPrinterList}
			size=used
			continue
		}
		if err!=nil {return nil,err}
		if used>uint32(len(buf)) {return nil,errInvalidPrinterList}
		return decodePrinterList4(buf[:used],base,n,pointerSize)
	}
	return nil,errPrinterListBuffer
}

type printerChoice struct {
	name string
	isDefault bool
}

// Do not filter by driver type, port, or name: virtual printers belong
// in the same list. Keep the actual spooler name for opening the device.
func printerChoices(names []string, defaultName string) []printerChoice {
	choices:=make([]printerChoice,0,len(names))
	for _,name:=range names {
		if name=="" || strings.ContainsRune(name,0) {continue}
		duplicate:=false
		for _,c:=range choices {if strings.EqualFold(c.name,name) {duplicate=true;break}}
		if !duplicate {choices=append(choices,printerChoice{name,defaultName!="" && strings.EqualFold(name,defaultName)})}
	}
	sort.SliceStable(choices,func(i,j int)bool{return strings.ToLower(choices[i].name)<strings.ToLower(choices[j].name)})
	return choices
}

// Preserve a still-present manual choice; otherwise select the actual
// default only. Without a default, the user must explicitly choose.
func selectedPrinterIndex(choices []printerChoice,previous string) int {
	for i,c:=range choices {if previous!="" && strings.EqualFold(c.name,previous) {return i}}
	for i,c:=range choices {if c.isDefault {return i}}
	return -1
}
