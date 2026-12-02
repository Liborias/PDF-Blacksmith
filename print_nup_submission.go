package main

import "bytes"

func (p printNUpSessionProof) matchesDevice(name string,mode []byte)bool{
 return p.safe()&&name==p.name&&bytes.Equal(mode,p.mode)
}

// Ordinary one-up keeps its legacy driver behavior. Once a session
// explicitly selected app N-up (including a return to one page), do
// not discard a bound proof just because the grid now has one cell.
func requiresPrintNUpProof(plan printNUpPlan,name string,mode []byte,proof printNUpSessionProof)bool{
 return plan.columns*plan.rows>1||name!=""||len(mode)!=0||proof.name!=""||len(proof.mode)!=0||proof.evidence!=(printNUpEvidence{})
}

// The return to one page must retain the exact confirmed one-up mode,
// not the older ordinary-print baseline which can contain driver N-up.
func printNUpExitMode(baseline,active []byte,name,boundName string,boundMode []byte,proof printNUpSessionProof)([]byte,bool){
 if !proof.matchesDevice(name,active)||!proof.matchesDevice(boundName,boundMode)||!printNUpPreservesMode(baseline,active){return nil,false}
 return append([]byte(nil),active...),true
}

// Shared guard at modal confirmation and before StartDoc.
func validPrintSubmissionPlan(m printPaperMetrics,plan printNUpPlan,placements []printPlacement,pageCount int,name string,mode []byte,proof printNUpSessionProof)bool{
 if !validPrintSpoolPlan(m,plan,placements,pageCount){return false}
 return !requiresPrintNUpProof(plan,name,mode,proof)||proof.matchesDevice(name,mode)
}

// A fresh roundtrip must preserve the exact mode used for the DC.
func recheckPrintNUp(name string,mode []byte,proof printNUpSessionProof,normalize func(string,[]byte)([]byte,error),snapshot func(string,[]byte)(printNUpEvidence,error))bool{
 if !proof.matchesDevice(name,mode){return false}
 accepted,err:=normalize(name,append([]byte(nil),mode...))
 if err!=nil||!bytes.Equal(accepted,mode){return false}
 evidence,err:=snapshot(name,append([]byte(nil),mode...))
 return err==nil&&printNUpDriverSafe(name,mode,evidence)
}
