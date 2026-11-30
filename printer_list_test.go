package main

import (
	"encoding/binary"
	"errors"
	"testing"
	"unicode/utf16"
)

func printerListFixture(names []string,base uint64,pointerSize int) []byte {
	stride:=3*pointerSize
	buf:=make([]byte,len(names)*stride)
	for i,name:=range names {
		ptr:=base+uint64(len(buf))
		if pointerSize==8 {binary.LittleEndian.PutUint64(buf[i*stride:],ptr)} else {binary.LittleEndian.PutUint32(buf[i*stride:],uint32(ptr))}
		for _,u:=range append(utf16.Encode([]rune(name)),0) {buf=binary.LittleEndian.AppendUint16(buf,u)}
	}
	return buf
}

func TestDecodePrinterList4(t *testing.T) {
	names:=[]string{"Microsoft Print to PDF","Síťová tiskárna","Microsoft XPS Document Writer"}
	for _,ptrSize:=range []int{4,8} {
		const base=0x10000
		buf:=printerListFixture(names,base,ptrSize)
		got,err:=decodePrinterList4(buf,base,uint32(len(names)),ptrSize)
		if err!=nil || len(got)!=len(names) {t.Fatalf("got %v, %v",got,err)}
		for i,name:=range names {if got[i]!=name {t.Fatalf("got %q want %q",got[i],name)}}
		if _,err:=decodePrinterList4(buf[:len(buf)-2],base,uint32(len(names)),ptrSize);!errors.Is(err,errInvalidPrinterList) {t.Fatal("unterminated name accepted")}
		if _,err:=decodePrinterList4(buf,base,999,ptrSize);!errors.Is(err,errInvalidPrinterList) {t.Fatal("oversized count accepted")}
		buf[0]=1
		if _,err:=decodePrinterList4(buf,base,uint32(len(names)),ptrSize);!errors.Is(err,errInvalidPrinterList) {t.Fatal("unaligned pointer accepted")}
	}
}

func TestReadPrinterListGrowth(t *testing.T) {
	const base=0x10000
	data:=printerListFixture([]string{"PDF"},base,8)
	calls:=0
	got,err:=readPrinterList(func(buf []byte)(uint32,uint32,uint64,error){
		calls++
		if calls==1 {return 8,0,0,errPrinterListBuffer}
		if len(buf)<len(data) {return uint32(len(data)),0,0,errPrinterListBuffer}
		copy(buf,data)
		return uint32(len(data)),1,base,nil
	},8)
	if err!=nil || len(got)!=1 || got[0]!="PDF" || calls!=3 {t.Fatalf("got %v %v %d",got,err,calls)}
	empty,err:=readPrinterList(func([]byte)(uint32,uint32,uint64,error){return 0,0,0,nil},8)
	if err!=nil || len(empty)!=0 {t.Fatal("empty list failed")}
	_,err=readPrinterList(func([]byte)(uint32,uint32,uint64,error){return maxPrinterListBytes+1,0,0,errPrinterListBuffer},8)
	if !errors.Is(err,errInvalidPrinterList) {t.Fatal("oversized allocation accepted")}
}

func TestPrinterChoices(t *testing.T) {
	names:=[]string{"Microsoft Print to PDF","Laser","laser","Síťová","Microsoft XPS Document Writer"}
	choices:=printerChoices(names,"LASER")
	if len(choices)!=4 {t.Fatalf("lost printer or duplicate: %v",choices)}
	if i:=selectedPrinterIndex(choices,"");i<0 || choices[i].name!="Laser" || !choices[i].isDefault {t.Fatal("default not selected")}
	if i:=selectedPrinterIndex(choices,"microsoft print to pdf");i<0 || choices[i].name!="Microsoft Print to PDF" {t.Fatal("manual virtual printer selection lost")}
	for _,defaultName:=range []string{"","removed printer"} {
		c:=printerChoices(names,defaultName)
		if len(c)!=4 || selectedPrinterIndex(c,"")!=-1 {t.Fatal("invented default")}
	}
	if selectedPrinterIndex(nil,"Laser")!=-1 {t.Fatal("invented printer")}
}
