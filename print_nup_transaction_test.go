package main

import (
 "bytes"
 "encoding/binary"
 "errors"
 "testing"
)

func TestPrintNUpDriverTransaction(t *testing.T){
 mode:=make([]byte,240)
 binary.LittleEndian.PutUint16(mode[68:],220)
 binary.LittleEndian.PutUint16(mode[70:],20)
 binary.LittleEndian.PutUint32(mode[72:],printerFieldColor|printerFieldCopies)
 binary.LittleEndian.PutUint16(mode[92:],2)
 binary.LittleEndian.PutUint16(mode[86:],3)
 mode[239]=42
 original:=append([]byte(nil),mode...)
 req:=printNUpDriverRequest{7,"Printer",mode}
 for _,kind:=range []string{"ok","unsupported","cap error","normalize error","color","copies","private","extra field","wrong nup","ticket error","ticket four","wrong printer","stale ticket"}{
  t.Run(kind,func(t *testing.T){
   calls:=0
   r:=preparePrintNUpDriver(req,func(name string,m []byte)(bool,error){
    calls++
    m[239]=0 // provider cannot mutate caller's snapshot
    if kind=="cap error"{return false,errors.New("cap")}
    return kind!="unsupported",nil
   },func(name string,m []byte)([]byte,error){
    calls++
    switch kind{
    case "normalize error":return nil,errors.New("normalize")
    case "color":m[92]=1
    case "copies":m[86]=1
    case "private":m[239]=0
    case "extra field":m[73]|=0x10
    case "wrong nup":m[180]=1
    }
    return m,nil
   },func(name string,m []byte)(printNUpEvidence,error){
    calls++
    if kind=="ticket error"{return printNUpEvidence{},errors.New("ticket")}
    value:="1"
    if kind=="ticket four"{value="4"}
    if kind=="wrong printer"{name="Other"}
    if kind=="stale ticket"{m[239]=0}
    return newPrintNUpEvidence(name,m,[]byte(ticketFixture("PrintTicket",nupTicketFeature("DocumentNUp",nupTicketOption(value))))),nil
   })
   if !bytes.Equal(mode,original){t.Fatal("original mutated")}
   if kind=="ok"{
    if calls!=3||!r.matches(7,"Printer",mode)||r.matches(8,"Printer",mode)||r.matches(7,"Other",mode){t.Fatal("transaction or stale guard",r.err)}
    changed:=append([]byte(nil),mode...);changed[239]=0
    if r.matches(7,"Printer",changed){t.Fatal("stale original")}
    r.mode[239]=0
    if r.matches(7,"Printer",mode){t.Fatal("modified result")}
   }else if r.err==nil||r.mode!=nil||r.matches(7,"Printer",mode){t.Fatal("unsafe publication",kind)}
   if (kind=="unsupported"||kind=="cap error")&&calls!=1{t.Fatal("called later provider")}
  })
 }
 if !exactPrintNUpMode(mode)||exactPrintNUpMode(append(mode,0)){t.Fatal("mode length")}
}
