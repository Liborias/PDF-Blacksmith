package main

import "bytes"

func (p printNUpSessionProof) matchesDevice(name string,mode []byte)bool{
 return p.safe()&&name==p.name&&bytes.Equal(mode,p.mode)
}

// Shared guard at modal confirmation and before StartDoc.
// A one-up session never requires PrintTicket evidence.
func validPrintSubmissionPlan(m printPaperMetrics,plan printNUpPlan,placements []printPlacement,pageCount int,name string,mode []byte,proof printNUpSessionProof)bool{
 if !validPrintSpoolPlan(m,plan,placements,pageCount){return false}
 return plan.columns==1&&plan.rows==1||proof.matchesDevice(name,mode)
}

// A fresh roundtrip must preserve the exact mode used for the DC.
func recheckPrintNUp(name string,mode []byte,proof printNUpSessionProof,normalize func(string,[]byte)([]byte,error),snapshot func(string,[]byte)(printNUpEvidence,error))bool{
 if !proof.matchesDevice(name,mode){return false}
 accepted,err:=normalize(name,append([]byte(nil),mode...))
 if err!=nil||!bytes.Equal(accepted,mode){return false}
 evidence,err:=snapshot(name,append([]byte(nil),mode...))
 return err==nil&&printNUpDriverSafe(name,mode,evidence)
}
