package main

// Proof is an immutable copy of the exact accepted mode. The driver
// must explicitly report one page per side before app N-up is allowed.
type printNUpSessionProof struct {
 name string
 mode []byte
 evidence printNUpEvidence
}

func (p printNUpSessionProof) safe() bool {
 return exactPrintNUpMode(p.mode)&&printNUpDriverSafe(p.name,p.mode,p.evidence)
}

func verifiedPrintNUpProof(r printNUpDriverResult,generation uint64,name string,mode []byte)(printNUpSessionProof,bool){
 if !r.matches(generation,name,mode)||!exactPrintNUpMode(r.mode){return printNUpSessionProof{},false}
 return printNUpSessionProof{r.name,append([]byte(nil),r.mode...),r.evidence},true
}

// Neither missing evidence nor a non-fit scale can silently enable N-up.
// For one-up use the original planner without any driver requirements.
func planVerifiedPrintNUp(m printPaperMetrics,dimensions [][2]float64,settings printScaleSettings,perSide int,proof printNUpSessionProof)(printNUpPlan,[]printPlacement,bool){
 return planVerifiedPrintNUpWithGaps(m,dimensions,settings,perSide,proof,printNUpGaps{})
}

func planVerifiedPrintNUpWithGaps(m printPaperMetrics,dimensions [][2]float64,settings printScaleSettings,perSide int,proof printNUpSessionProof,gaps printNUpGaps)(printNUpPlan,[]printPlacement,bool){
 if perSide!=1&&!proof.safe(){return printNUpPlan{},nil,false}
 plan,ok:=planPrintNUpWithGaps(m,dimensions,settings,perSide,gaps)
 if !ok{return printNUpPlan{},nil,false}
 placements,ok:=printPlanPlacements(plan,len(dimensions))
 if !ok||perSide!=1&&!validPrintSpoolPlan(m,plan,placements,len(dimensions)){return printNUpPlan{},nil,false}
 return plan,placements,true
}

type printNUpPending struct {
 results <-chan printNUpDriverResult
 generation uint64
 perSide int
 change printNUpModeChange // zero field for the initial N-up transition
 baseline []byte // exact expected ordinary-print mode after the requested change
 properties bool // explicit native modal acceptance, not a single-field edit
 previousMode []byte // immutable active mode at modal entry
}
