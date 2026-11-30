package main

import (
 "encoding/binary"
 "errors"
 "unicode/utf16"
)

const (
 printerFieldOrientation uint32=1
 printerFieldPaper uint32=2
 printerFieldCopies uint32=0x100
 printerFieldSource uint32=0x200
 printerFieldQuality uint32=0x400
 printerFieldColor uint32=0x800
 printerFieldDuplex uint32=0x1000
 printerFieldYResolution uint32=0x2000
 printerFieldCollate uint32=0x8000
)
var errPrinterCapability=errors.New("printer capability unavailable or invalid")
type printerMediaOption struct {id uint16; name string; width10mm,height10mm int}
type printerResolution struct {x,y int}
type printerCapabilities struct {
 fields uint32
 landscape,color,duplex,collate bool
 maxCopies int
 papers,bins []printerMediaOption
 resolutions []printerResolution
}

func printerModeFieldOffset(field uint32) int {
 switch field {
 case printerFieldOrientation:return 76
 case printerFieldPaper:return 78
 case printerFieldCopies:return 86
 case printerFieldSource:return 88
 case printerFieldQuality:return 90
 case printerFieldColor:return 92
 case printerFieldDuplex:return 94
 case printerFieldYResolution:return 96
 case printerFieldCollate:return 100
 }
 return -1
}
func printerModeValue(mode []byte,field uint32)(int,bool) {
 if !validPrinterMode(mode) {return 0,false}
 offset:=printerModeFieldOffset(field)
 if offset<0 || offset+2>int(binary.LittleEndian.Uint16(mode[68:70])) || binary.LittleEndian.Uint32(mode[72:76])&field==0 {return 0,false}
 raw:=binary.LittleEndian.Uint16(mode[offset:])
 if field==printerFieldPaper || field==printerFieldSource {return int(raw),true}
 return int(int16(raw)),true
}
func (c printerCapabilities) accepts(field uint32,value int)bool {
 if c.fields&field==0 {return false}
 switch field {
 case printerFieldOrientation:return value==1 || value==2 && c.landscape
 case printerFieldPaper,printerFieldSource:
  options:=c.papers
  if field==printerFieldSource {options=c.bins}
  for _,o:=range options {if int(o.id)==value {return true}}
 case printerFieldCopies:return value>=1 && value<=c.maxCopies && value<=32767
 case printerFieldColor:return value==1 || value==2 && c.color
 case printerFieldDuplex:return value==1 || (value==2 || value==3) && c.duplex
 case printerFieldCollate:return value==0 || value==1 && c.collate
 }
 return false
}
// Candidate only: normalize through DocumentPropertiesW before use.
func candidatePrinterMode(mode []byte,c printerCapabilities,field uint32,value int)([]byte,error) {
 if _,ok:=printerModeValue(mode,field);!ok || !c.accepts(field,value) {return nil,errPrinterCapability}
 result:=append([]byte(nil),mode...)
 binary.LittleEndian.PutUint16(result[printerModeFieldOffset(field):],uint16(value))
 if field==printerFieldPaper {
  fields:=binary.LittleEndian.Uint32(result[72:76])
  fields &^= 0x4|0x8|0x10000
  binary.LittleEndian.PutUint32(result[72:76],fields)
 }
 return result,nil
}
func candidatePrinterResolution(mode []byte,c printerCapabilities,res printerResolution)([]byte,error) {
 if c.fields&(printerFieldQuality|printerFieldYResolution)!=(printerFieldQuality|printerFieldYResolution) {return nil,errPrinterCapability}
 if _,ok:=printerModeValue(mode,printerFieldQuality);!ok {return nil,errPrinterCapability}
 if _,ok:=printerModeValue(mode,printerFieldYResolution);!ok {return nil,errPrinterCapability}
 supported:=false
 for _,r:=range c.resolutions {if r==res {supported=true;break}}
 if !supported || res.x<=0 || res.y<=0 || res.x>32767 || res.y>32767 {return nil,errPrinterCapability}
 result:=append([]byte(nil),mode...)
 binary.LittleEndian.PutUint16(result[90:],uint16(res.x))
 binary.LittleEndian.PutUint16(result[96:],uint16(res.y))
 return result,nil
}
func printerCapabilityName(raw []byte) string {
 units:=make([]uint16,0,len(raw)/2)
 for i:=0;i+1<len(raw);i+=2 {
  u:=binary.LittleEndian.Uint16(raw[i:])
  if u==0 {break}
  units=append(units,u)
 }
 return string(utf16.Decode(units))
}
func decodePrinterMedia(ids,names,dimensions []byte,nameUnits int) []printerMediaOption {
 if nameUnits!=24 && nameUnits!=64 {return nil}
 count:=len(ids)/2
 if len(ids)%2!=0 || len(names)!=count*nameUnits*2 || (dimensions!=nil && len(dimensions)!=count*8) {return nil}
 var result []printerMediaOption
 seen:=map[uint16]bool{}
 for i:=0;i<count;i++ {
  id:=binary.LittleEndian.Uint16(ids[i*2:])
  name:=printerCapabilityName(names[i*nameUnits*2:(i+1)*nameUnits*2])
  if id==0 || name=="" || seen[id] {continue}
  option:=printerMediaOption{id:id,name:name}
  if dimensions!=nil {
   option.width10mm=int(int32(binary.LittleEndian.Uint32(dimensions[i*8:])))
   option.height10mm=int(int32(binary.LittleEndian.Uint32(dimensions[i*8+4:])))
   if option.width10mm<=0 || option.height10mm<=0 {continue}
  }
  seen[id]=true;result=append(result,option)
 }
 return result
}
func decodePrinterResolutions(raw []byte) []printerResolution {
 if len(raw)%8!=0 {return nil}
 var result []printerResolution
 seen:=map[printerResolution]bool{}
 for i:=0;i<len(raw);i+=8 {
  r:=printerResolution{int(int32(binary.LittleEndian.Uint32(raw[i:]))),int(int32(binary.LittleEndian.Uint32(raw[i+4:])))}
  if r.x<=0 || r.y<=0 || r.x>32767 || r.y>32767 || seen[r] {continue}
  seen[r]=true;result=append(result,r)
 }
 return result
}
