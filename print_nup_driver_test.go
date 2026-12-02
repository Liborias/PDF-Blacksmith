package main

import (
 "bytes"
 "encoding/binary"
 "testing"
)

func TestPrintNUpDriverMode(t *testing.T){
 mode:=make([]byte,240)
 binary.LittleEndian.PutUint16(mode[68:],220)
 binary.LittleEndian.PutUint16(mode[70:],20)
 binary.LittleEndian.PutUint32(mode[72:],printerFieldColor)
 binary.LittleEndian.PutUint16(mode[94:],3)
 mode[239]=42
 before:=append([]byte(nil),mode...)
 if printerNUpConfirmed(mode){t.Fatal("missing field")}
 candidate,err:=candidatePrinterOneUp(mode,true)
 if err!=nil||!printerNUpConfirmed(candidate)||!bytes.Equal(before,mode)||!bytes.Equal(candidate[220:],before[220:])||binary.LittleEndian.Uint16(candidate[94:])!=3{t.Fatal("bad candidate",err)}
 if binary.LittleEndian.Uint32(candidate[72:])!=printerFieldColor|printerFieldNUp{t.Fatal("unrelated field")}
 if _,err:=candidatePrinterOneUp(mode,false);err==nil{t.Fatal("unsupported")}
 short:=append([]byte(nil),candidate...)
 binary.LittleEndian.PutUint16(short[68:],183)
 if printerNUpConfirmed(short){t.Fatal("truncated public DWORD")}
 if _,err:=candidatePrinterOneUp(short,true);err==nil{t.Fatal("short header")}
 binary.LittleEndian.PutUint32(candidate[180:],1)
 if printerNUpConfirmed(candidate){t.Fatal("system N-up")}
 counts:=decodePrinterNUpCounts([]byte{1,0,0,0,4,0,0,0,4,0,0,0,0,0,0,0})
 if len(counts)!=2||counts[0]!=1||counts[1]!=4||decodePrinterNUpCounts([]byte{1})!=nil{t.Fatal(counts)}
}
func nupTicketFeature(feature,option string)string{
 return `<f:Feature name="k:`+feature+`">`+option+`</f:Feature>`
}
func nupTicketOption(value string)string{
 return `<f:Option><f:ScoredProperty name="k:PagesPerSheet"><f:Value>`+value+`</f:Value></f:ScoredProperty></f:Option>`
}
func TestPrintNUpTicketEvidence(t *testing.T){
 feature:="JobNUpAllDocumentsContiguously"
 mode:=make([]byte,220)
 binary.LittleEndian.PutUint16(mode[68:],220)
 mode,err:=candidatePrinterOneUp(mode,true)
 if err!=nil{t.Fatal(err)}
 for _,f:=range []string{feature,"DocumentNUp"}{
  for _,v:=range []string{"1","4","16"}{
   raw:=[]byte(ticketFixture("PrintTicket",nupTicketFeature(f,nupTicketOption(v))))
   e:=newPrintNUpEvidence("Printer",mode,raw)
   if !e.known||printNUpDriverSafe("Printer",mode,e)!=(v=="1"){t.Fatal(f,v,e)}
   if printNUpDriverSafe("Other",mode,e){t.Fatal("wrong printer")}
   changed:=append([]byte(nil),mode...);changed[94]=1
   if printNUpDriverSafe("Printer",changed,e){t.Fatal("stale mode")}
  }
 }
 for _,body:=range []string{
  "",nupTicketFeature(feature,""),nupTicketFeature(feature,nupTicketOption("1")+nupTicketOption("1")),
  nupTicketFeature(feature,nupTicketOption("1"))+nupTicketFeature("DocumentNUp",nupTicketOption("1")),
  nupTicketFeature(feature,nupTicketOption("0")),nupTicketFeature(feature,nupTicketOption("1.0")),
  nupTicketFeature(feature,`<f:Option name="k:One"/>`),
  nupTicketFeature(feature,`<f:Option><f:ScoredProperty name="v:PagesPerSheet"><f:Value>1</f:Value></f:ScoredProperty></f:Option>`),
  nupTicketFeature(feature,`<f:Option><f:ScoredProperty name="k:PagesPerSheet"><f:ParameterRef name="v:X"/></f:ScoredProperty></f:Option>`),
 }{
  raw:=[]byte(ticketFixture("PrintTicket",body))
  if _,ok:=printTicketNUpPages(raw);ok{t.Fatal("ambiguous ticket",body)}
 }
}
