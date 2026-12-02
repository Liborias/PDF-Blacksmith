package main

import (
 "encoding/binary"
 "errors"
 "testing"
)

func TestPrintNUpSubmissionGuard(t *testing.T){
 m:=printPaperMetrics{2481,3509,40,60,2401,3389,300,300}
 dims:=[][2]float64{{595,842},{842,595},{300,500}}
 mode:=make([]byte,240)
 binary.LittleEndian.PutUint16(mode[68:],220)
 binary.LittleEndian.PutUint16(mode[70:],20)
 mode,err:=candidatePrinterOneUp(mode,true)
 if err!=nil{t.Fatal(err)}
 evidence:=newPrintNUpEvidence("Printer",mode,[]byte(ticketFixture("PrintTicket",nupTicketFeature("DocumentNUp",nupTicketOption("1")))))
 proof:=printNUpSessionProof{"Printer",append([]byte(nil),mode...),evidence}
 for _,n:=range printNUpChoices{
  plan,placements,ok:=planVerifiedPrintNUp(m,dims,printScaleSettings{},n,proof)
  if !ok||!validPrintSubmissionPlan(m,plan,placements,len(dims),"Printer",mode,proof){t.Fatal(n)}
  if validPrintSubmissionPlan(m,plan,placements,len(dims),"Other",mode,proof)!=(n==1){t.Fatal("wrong device",n)}
  changed:=append([]byte(nil),mode...);changed[239]=42
  if validPrintSubmissionPlan(m,plan,placements,len(dims),"Printer",changed,proof)!=(n==1){t.Fatal("wrong mode",n)}
  if validPrintSubmissionPlan(m,plan,placements,len(dims),"",nil,printNUpSessionProof{})!=(n==1){t.Fatal("missing proof",n)}
  if validPrintSubmissionPlan(m,plan,placements,len(dims)+1,"Printer",mode,proof){t.Fatal("wrong count",n)}
  plan.sides[0].cells[0].index=99
  if validPrintSubmissionPlan(m,plan,placements,len(dims),"Printer",mode,proof){t.Fatal("invalid plan",n)}
 }
 for _,kind:=range []string{"ok","normalize error","mode changed","ticket error","ticket changed","ticket stale"}{
  calls:=0
  ok:=recheckPrintNUp("Printer",mode,proof,func(name string,input []byte)([]byte,error){
   calls++
   if kind=="normalize error"{return nil,errors.New("driver")}
   if kind=="mode changed"{input[239]=1}
   return input,nil
  },func(name string,input []byte)(printNUpEvidence,error){
   calls++
   if kind=="ticket error"{return printNUpEvidence{},errors.New("ticket")}
   if kind=="ticket stale"{input[239]=1}
   v:="1";if kind=="ticket changed"{v="4"}
   return newPrintNUpEvidence(name,input,[]byte(ticketFixture("PrintTicket",nupTicketFeature("DocumentNUp",nupTicketOption(v))))),nil
  })
  if ok!=(kind=="ok")||mode[239]!=0{t.Fatal(kind,ok)}
  if (kind=="normalize error"||kind=="mode changed")&&calls!=1{t.Fatal("unexpected ticket call",kind)}
 }
}
