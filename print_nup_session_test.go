package main

import (
 "crypto/sha256"
 "encoding/binary"
 "testing"
)

func TestPrintNUpSessionProofAndPlan(t *testing.T){
 m:=printPaperMetrics{2481,3509,40,60,2401,3389,300,300}
 dims:=[][2]float64{{595,842},{842,595},{300,500}}
 mode:=make([]byte,240)
 binary.LittleEndian.PutUint16(mode[68:],220)
 binary.LittleEndian.PutUint16(mode[70:],20)
 mode[239]=42
 accepted,err:=candidatePrinterOneUp(mode,true)
 if err!=nil{t.Fatal(err)}
 evidence:=newPrintNUpEvidence("Printer",accepted,[]byte(ticketFixture("PrintTicket",nupTicketFeature("DocumentNUp",nupTicketOption("1")))))
 result:=printNUpDriverResult{generation:3,name:"Printer",original:sha256.Sum256(mode),mode:accepted,evidence:evidence}
 proof,ok:=verifiedPrintNUpProof(result,3,"Printer",mode)
 if !ok||!proof.safe(){t.Fatal("valid proof")}
 if _,ok:=verifiedPrintNUpProof(result,4,"Printer",mode);ok{t.Fatal("stale generation")}
 accepted[239]=0
 if !proof.safe(){t.Fatal("proof aliases provider buffer")}
 if _,ok:=verifiedPrintNUpProof(result,3,"Printer",mode);ok{t.Fatal("modified result")}
 for _,n:=range []int{1,2,4,6,9,16}{
  p,placements,ok:=planVerifiedPrintNUp(m,dims,printScaleSettings{},n,proof)
  if !ok||p.columns*p.rows!=n||!validPrintSpoolPlan(m,p,placements,len(dims)){t.Fatal(n)}
 }
 for _,n:=range []int{2,4,6,9,16}{
  if p,placements,ok:=planVerifiedPrintNUp(m,dims,printScaleSettings{},n,printNUpSessionProof{});ok||len(p.sides)!=0||placements!=nil{t.Fatal("unverified plan")}
  if _,_,ok:=planVerifiedPrintNUp(m,dims,printScaleSettings{mode:printScaleCustom,percent:125},n,proof);ok{t.Fatal("scale conflict")}
 }
 for _,settings:=range []printScaleSettings{{mode:printScaleFit},{mode:printScaleActual},{mode:printScaleCustom,percent:125}}{
  p,placements,ok:=planVerifiedPrintNUp(m,dims,settings,1,printNUpSessionProof{})
  old,expected:=planPrintPagesScaled(m,dims,settings)
  if !ok||!expected||len(p.sides)!=len(old){t.Fatal("single compatibility")}
  for i,v:=range old{if placements[i]!=v{t.Fatal("single changed")}}
 }
 proof.mode[239]=0
 if _,_,ok:=planVerifiedPrintNUp(m,dims,printScaleSettings{},4,proof);ok{t.Fatal("corrupt proof")}
}

func TestPrintNUpExplicitScalePlan(t *testing.T){
 m:=printPaperMetrics{2481,3509,40,60,2401,3389,300,300}
 dims:=[][2]float64{{595,842},{842,595},{300,500},{595,842},{595,842}}
 mode:=make([]byte,240)
 binary.LittleEndian.PutUint16(mode[68:],220)
 binary.LittleEndian.PutUint16(mode[70:],20)
 binary.LittleEndian.PutUint32(mode[72:],printerFieldColor|printerFieldCopies)
 binary.LittleEndian.PutUint16(mode[92:],2)
 binary.LittleEndian.PutUint16(mode[86:],3)
 accepted,err:=candidatePrinterOneUp(mode,true)
 if err!=nil{t.Fatal(err)}
 evidence:=newPrintNUpEvidence("Printer",accepted,[]byte(ticketFixture("PrintTicket",nupTicketFeature("DocumentNUp",nupTicketOption("1")))))
 proof:=printNUpSessionProof{"Printer",accepted,evidence}
 for _,n:=range []int{2,4,6,9,16}{
  old,_,ok:=planVerifiedPrintNUp(m,dims,printScaleSettings{mode:printScaleFit},n,proof)
  if !ok{t.Fatal(n)}
  for _,choice:=range []printScaleMode{printScaleActual,printScaleCustom}{
   next,count,ok:=printNUpScaleSelection(n,choice,"125",100)
   if !ok{t.Fatal(choice)}
   p,placements,ok:=planVerifiedPrintNUp(m,dims,next,count,proof)
   if !ok||p.columns!=1||p.rows!=1||len(p.sides)!=len(dims)||!validPrintSpoolPlan(m,p,placements,len(dims)){t.Fatal(n,choice)}
   want:=1.;if choice==printScaleCustom{want=1.25}
   for _,v:=range placements{if v.scale!=want{t.Fatal("silent fit",v.scale,want)}}
   if old.columns*old.rows!=n||!proof.matchesDevice("Printer",accepted)||!printerModeMatches(accepted,printerFieldCopies,3)||!printerModeMatches(accepted,printerFieldColor,2){t.Fatal("old state mutated")}
  }
 }
}

func TestPrintNUpVerifiedGapsPlan(t *testing.T){
 m:=printPaperMetrics{2481,3509,40,60,2401,3389,300,300}
 dims:=[][2]float64{{595,842},{842,595},{300,500},{595,842},{595,842}}
 mode:=make([]byte,240)
 binary.LittleEndian.PutUint16(mode[68:],220)
 binary.LittleEndian.PutUint16(mode[70:],20)
 accepted,err:=candidatePrinterOneUp(mode,true)
 if err!=nil{t.Fatal(err)}
 evidence:=newPrintNUpEvidence("Printer",accepted,[]byte(ticketFixture("PrintTicket",nupTicketFeature("DocumentNUp",nupTicketOption("1")))))
 proof:=printNUpSessionProof{"Printer",accepted,evidence}
 for _,n:=range []int{2,4,6,9,16}{
  plan,p,ok:=planVerifiedPrintNUpWithGaps(m,dims,printScaleSettings{},n,proof,printNUpGaps{4,6})
  if !ok||!validPrintSubmissionPlan(m,plan,p,len(dims),"Printer",accepted,proof){t.Fatal(n)}
  plan.gaps.yMM=10000
  if validPrintSubmissionPlan(m,plan,p,len(dims),"Printer",accepted,proof){t.Fatal("mutated gap",n)}
 }
}
