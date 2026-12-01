package main

import (
 "encoding/binary"
 "encoding/xml"
 "strings"
 "testing"
 "unicode/utf16"
)

func ticketFixture(root,body string)string{
 return `<f:`+root+` xmlns:f="`+printSchemaFramework+`" xmlns:k="`+printSchemaKeywords+`" xmlns:v="urn:vendor">`+body+`</f:`+root+`>`
}
func TestPrintTicketInventory(t *testing.T){
 body:=`<f:Feature name="k:PageOutputQuality"><f:Option name="k:Draft"/><f:Option name="k:Normal" constrained="k:PrintTicketSettings"/><f:Option xmlns:k="urn:vendor" name="k:Draft"/><f:Feature name="v:Nested"><f:Option name="v:Ignored"/></f:Feature></f:Feature><f:Feature name="v:PageOutputQuality"><f:Option name="v:On"/></f:Feature>`
 data:=ticketFixture("PrintCapabilities",body)
 got,err:=parsePrintTicketXML([]byte(data),"PrintCapabilities")
 if err!=nil||len(got)!=2{t.Fatal(got,err)}
 q:=xml.Name{Space:printSchemaKeywords,Local:"PageOutputQuality"}
 opts:=got[q]
 if len(opts)!=3||opts[0].name!=(xml.Name{Space:printSchemaKeywords,Local:"Draft"})||opts[1].constrained!="k:PrintTicketSettings"||opts[2].name.Space!="urn:vendor"{t.Fatal(opts)}
 if _,ok:=got[xml.Name{Space:"urn:vendor",Local:"Nested"}];ok{t.Fatal("nested feature interpreted as direct")}
 for _,order:=range []binary.ByteOrder{binary.LittleEndian,binary.BigEndian}{
  raw:=[]byte{0xff,0xfe}
  if order==binary.BigEndian{raw=[]byte{0xfe,0xff}}
  for _,u:=range utf16.Encode([]rune(`<?xml version="1.0" encoding="UTF-16"?>`+data)){
   var b [2]byte;order.PutUint16(b[:],u);raw=append(raw,b[:]...)
  }
  if got,err:=parsePrintTicketXML(raw,"PrintCapabilities");err!=nil||len(got)!=2{t.Fatal("utf16",err)}
 }
}
func TestPrintTicketRejectInvalid(t *testing.T){
 valid:=ticketFixture("PrintTicket",`<f:Feature name="k:PageOutputQuality"><f:Option name="k:Draft"/></f:Feature>`)
 for _,raw:=range [][]byte{
  nil,[]byte(""),[]byte(valid+valid),[]byte(valid[:len(valid)-1]),[]byte("<!DOCTYPE a>"+valid),
  []byte(ticketFixture("PrintCapabilities","")),[]byte(strings.Repeat("x",maxPrintTicketBytes+1)),
  []byte(ticketFixture("PrintTicket",strings.Repeat("<a>",35)+strings.Repeat("</a>",35))),
  []byte(ticketFixture("PrintTicket",`<f:Feature name="k:PageOutputQuality"/><f:Feature name="k:PageOutputQuality"/>`)),
  []byte(ticketFixture("PrintTicket",`<f:Feature name="v:X"><f:Option name="v:On"/><f:Option name="v:On"/></f:Feature>`)),
  {0xff,0xfe,0x00,0xd8},
 }{
  if _,err:=parsePrintTicketXML(raw,"PrintTicket");err==nil{t.Fatal("accepted invalid ticket",len(raw))}
 }
}
