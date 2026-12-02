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

func TestPrintNUpOrientationTransaction(t *testing.T){
 base:=make([]byte,240)
 binary.LittleEndian.PutUint16(base[68:],220)
 binary.LittleEndian.PutUint16(base[70:],20)
 binary.LittleEndian.PutUint32(base[72:],printerFieldOrientation|printerFieldColor|printerFieldCopies)
 binary.LittleEndian.PutUint16(base[76:],1)
 binary.LittleEndian.PutUint16(base[92:],2)
 binary.LittleEndian.PutUint16(base[86:],3)
 base[239]=42
 c:=printerCapabilities{fields:printerFieldOrientation|printerFieldColor|printerFieldCopies,landscape:true,nupModeSupported:true}
 for _,value:=range []int{2,1}{
  before:=append([]byte(nil),base...)
  expected,err:=candidatePrinterMode(base,c,printerFieldOrientation,value)
  if err!=nil{t.Fatal(err)}
  for _,kind:=range []string{"ok","unsupported","cap error","orientation reset","color reset","private changed","oneup reset","ticket changed","ticket error"}{
   t.Run(kind,func(t *testing.T){
    rounds:=0
    result:=preparePrintNUpOrientation(printNUpDriverRequest{12,"Printer",base},value,
     func(name string,mode []byte)(printerCapabilities,error){
      mode[239]=0 // copied input
      v:=c
      if kind=="cap error"{return v,errPrinterCapability}
      if kind=="unsupported"{v.fields=0;v.nupModeSupported=false}
      return v,nil
     },
     func(name string,mode []byte)([]byte,error){
      rounds++
      if rounds==1{
       switch kind{case "orientation reset":binary.LittleEndian.PutUint16(mode[76:],uint16(3-value));case "color reset":mode[92]=1;case "private changed":mode[239]=0}
      }else if kind=="oneup reset"{mode[180]=1}
      return mode,nil
     },
     func(name string,mode []byte)(printNUpEvidence,error){
      if kind=="ticket error"{return printNUpEvidence{},errPrinterCapability}
      pages:="1";if kind=="ticket changed"{pages="2"}
      return newPrintNUpEvidence(name,mode,[]byte(ticketFixture("PrintTicket",nupTicketFeature("DocumentNUp",nupTicketOption(pages))))),nil
     })
    if !bytes.Equal(base,before){t.Fatal("baseline mutated")}
    proof,ok:=verifiedPrintNUpProof(result,12,"Printer",expected)
    if kind!="ok"{if ok||result.err==nil||result.mode!=nil{t.Fatal("unsafe publication")};return}
    if !ok||rounds!=2||!printerModeMatches(proof.mode,printerFieldOrientation,value)||!printNUpPreservesMode(expected,proof.mode){t.Fatal("orientation not confirmed",result.err)}
    if _,ok:=verifiedPrintNUpProof(result,13,"Printer",expected);ok{t.Fatal("stale")}
    if _,ok:=verifiedPrintNUpProof(result,12,"Other",expected);ok{t.Fatal("wrong printer")}
    changed:=append([]byte(nil),expected...);changed[239]=0
    if _,ok:=verifiedPrintNUpProof(result,12,"Printer",changed);ok{t.Fatal("wrong baseline")}
    m:=printPaperMetrics{2481,3509,40,60,2401,3389,300,300}
    if value==2{m.paperW,m.paperH=m.paperH,m.paperW;m.areaW,m.areaH=m.areaH,m.areaW;m.offsetX,m.offsetY=m.offsetY,m.offsetX}
    for _,n:=range []int{2,4,6,9,16}{
     dims:=[][2]float64{{595,842},{842,595},{300,500},{595,842},{595,842},{595,842},{595,842}}
     plan,placements,ok:=planVerifiedPrintNUp(m,dims,printScaleSettings{mode:printScaleFit},n,proof)
     cols,rows,_:=printNUpIconGrid(n,value==2)
     if !ok||plan.columns!=cols||plan.rows!=rows||!validPrintSubmissionPlan(m,plan,placements,len(dims),"Printer",proof.mode,proof){t.Fatal(n,value)}
    }
   })
  }
  base=expected
 }
}

func TestPrintNUpCompatibleModeChanges(t *testing.T){
 base:=make([]byte,240)
 binary.LittleEndian.PutUint16(base[68:],220)
 binary.LittleEndian.PutUint16(base[70:],20)
 fields:=printerFieldOrientation|printerFieldPaper|printerFieldSource|printerFieldColor|printerFieldDuplex|printerResolutionFields
 binary.LittleEndian.PutUint32(base[72:],fields)
 for _,f:=range []uint32{printerFieldOrientation,printerFieldPaper,printerFieldSource,printerFieldColor,printerFieldDuplex}{binary.LittleEndian.PutUint16(base[printerModeFieldOffset(f):],1)}
 binary.LittleEndian.PutUint16(base[90:],600)
 binary.LittleEndian.PutUint16(base[96:],600)
 base[239]=42
 caps:=printerCapabilities{fields:fields,landscape:true,color:true,duplex:true,nupModeSupported:true,papers:[]printerMediaOption{{id:9}},bins:[]printerMediaOption{{id:7}},resolutions:[]printerResolution{{300,600},{600,600}},diagnostics:printerCapabilityDiagnostics{captured:true,color:1,duplex:1,resolutionCount:2}}
 for _,change:=range []printNUpModeChange{
  {field:printerFieldOrientation,value:2},{field:printerFieldPaper,value:9},{field:printerFieldSource,value:7},{field:printerFieldColor,value:2},{field:printerFieldDuplex,value:2},{field:printerFieldDuplex,value:3},{field:printerResolutionFields,resolution:printerResolution{300,600}},
 }{
  before:=append([]byte(nil),base...)
  want,err:=change.candidate(base,caps);if err!=nil{t.Fatal(change,err)}
  for _,kind:=range []string{"ok","unsupported","reset","private","ticket"}{
   result:=preparePrintNUpModeChange(printNUpDriverRequest{3,"Printer",base},change,
    func(name string,m []byte)(printerCapabilities,error){c:=caps;if kind=="unsupported"{c.fields=0};return c,nil},
    func(name string,m []byte)([]byte,error){if kind=="reset"{m[86]^=1};if kind=="private"{m[239]=0};return m,nil},
    func(name string,m []byte)(printNUpEvidence,error){v:="1";if kind=="ticket"{v="2"};return newPrintNUpEvidence(name,m,[]byte(ticketFixture("PrintTicket",nupTicketFeature("DocumentNUp",nupTicketOption(v))))),nil})
   proof,ok:=verifiedPrintNUpProof(result,3,"Printer",want)
   if ok!=(kind=="ok")||!bytes.Equal(base,before){t.Fatal(change,kind,ok)}
   if !ok{if result.err==nil||result.mode!=nil{t.Fatal("partial result")};continue}
   if !printNUpPreservesMode(want,proof.mode){t.Fatal("other settings changed")}
   m:=printPaperMetrics{2481,3509,40,60,2401,3389,300,300}
   dims:=[][2]float64{{595,842},{842,595},{300,500}}
   for _,n:=range []int{2,4,6,9,16}{
    p,placements,ok:=planVerifiedPrintNUp(m,dims,printScaleSettings{mode:printScaleFit},n,proof)
    if !ok||p.columns*p.rows!=n||!validPrintSubmissionPlan(m,p,placements,len(dims),"Printer",proof.mode,proof){t.Fatal(change,n)}
   }
  }
  base=want // sequential edits must preserve earlier accepted choices
 }
 for _,bad:=range []printNUpModeChange{{field:printerFieldCopies,value:0},{field:printerFieldDuplex,value:4},{field:printerFieldPaper,value:99},{field:printerResolutionFields,resolution:printerResolution{1200,1200}},{field:printerFieldColor,value:2,resolution:printerResolution{300,300}}}{
  if _,err:=bad.candidate(base,caps);err==nil{t.Fatal("unsupported change",bad)}
 }
 caps.diagnostics.color=-1
 if _,err:=(printNUpModeChange{field:printerFieldColor,value:1}).candidate(base,caps);err==nil{t.Fatal("unknown driver")}
}

func TestPrintNUpCopiesAndCollation(t *testing.T){
 base:=make([]byte,240)
 binary.LittleEndian.PutUint16(base[68:],220)
 binary.LittleEndian.PutUint16(base[70:],20)
 fields:=printerFieldCopies|printerFieldCollate|printerFieldOrientation|printerFieldDuplex
 binary.LittleEndian.PutUint32(base[72:],fields)
 binary.LittleEndian.PutUint16(base[86:],1)
 binary.LittleEndian.PutUint16(base[76:],2)
 binary.LittleEndian.PutUint16(base[94:],3)
 base[239]=42
 caps:=printerCapabilities{fields:fields,maxCopies:12,collate:true,nupModeSupported:true}
 if _,err:=(printNUpModeChange{field:printerFieldCollate,value:1}).candidate(base,caps);err==nil{t.Fatal("collation with one copy")}
 for _,change:=range []printNUpModeChange{{field:printerFieldCopies,value:3},{field:printerFieldCollate,value:1},{field:printerFieldCopies,value:12},{field:printerFieldCollate,value:0},{field:printerFieldCopies,value:1}}{
  before:=append([]byte(nil),base...)
  expected,err:=change.candidate(base,caps)
  if err!=nil{t.Fatal(change,err)}
  for _,kind:=range []string{"ok","reject","reset","private","ticket"}{
   result:=preparePrintNUpModeChange(printNUpDriverRequest{7,"Printer",base},change,
    func(name string,mode []byte)(printerCapabilities,error){return caps,nil},
    func(name string,mode []byte)([]byte,error){switch kind{case "reject":return nil,errPrinterCapability;case "reset":mode[94]=1;case "private":mode[239]=0};return mode,nil},
    func(name string,mode []byte)(printNUpEvidence,error){v:="1";if kind=="ticket"{v="2"};return newPrintNUpEvidence(name,mode,[]byte(ticketFixture("PrintTicket",nupTicketFeature("DocumentNUp",nupTicketOption(v))))),nil})
   proof,ok:=verifiedPrintNUpProof(result,7,"Printer",expected)
   if ok!=(kind=="ok")||!bytes.Equal(base,before){t.Fatal(change,kind,ok)}
   if !ok{if result.err==nil||result.mode!=nil{t.Fatal("partial result")};continue}
   if !printerModeMatches(proof.mode,change.field,change.value)||!printerModeMatches(proof.mode,printerFieldOrientation,2)||!printerModeMatches(proof.mode,printerFieldDuplex,3){t.Fatal("lost settings")}
   m:=printPaperMetrics{3509,2481,60,40,3389,2401,300,300}
   dims:=[][2]float64{{595,842},{595,842},{842,595},{300,500},{595,842}}
   for _,n:=range []int{2,4,6,9,16}{
    p,placements,ok:=planVerifiedPrintNUp(m,dims,printScaleSettings{mode:printScaleFit},n,proof)
    if !ok||len(placements)!=len(dims)||len(p.sides)!=(len(dims)+n-1)/n||!validPrintSubmissionPlan(m,p,placements,len(dims),"Printer",proof.mode,proof){t.Fatal("copies multiplied logical sequence",n)}
   }
  }
  base=expected
 }
 for _,bad:=range []int{0,13,32768}{if _,err:=(printNUpModeChange{field:printerFieldCopies,value:bad}).candidate(base,caps);err==nil{t.Fatal("invalid copy count",bad)}}
 caps.maxCopies=1
 if _,err:=(printNUpModeChange{field:printerFieldCopies,value:2}).candidate(base,caps);err==nil{t.Fatal("driver limit")}
}

func TestPrintNUpModalProperties(t *testing.T){
 old:=make([]byte,240)
 binary.LittleEndian.PutUint16(old[68:],220)
 binary.LittleEndian.PutUint16(old[70:],20)
 binary.LittleEndian.PutUint32(old[72:],printerFieldColor|printerFieldCopies)
 binary.LittleEndian.PutUint16(old[92:],2)
 binary.LittleEndian.PutUint16(old[86:],1)
 old[239]=42
 accepted,err:=candidatePrinterOneUp(old,true)
 if err!=nil{t.Fatal(err)}
 // User explicitly confirmed both public and vendor-private changes.
 accepted[92]=1;accepted[86]=3;accepted[239]=71
 original:=append([]byte(nil),accepted...)
 for _,kind:=range []string{"ok","no bit","driver nup","trailing","unsupported","cap error","normalize error","normalized private","normalized color","ticket four","ticket error","wrong printer","stale ticket"}{
  t.Run(kind,func(t *testing.T){
   mode:=append([]byte(nil),original...)
   switch kind{case "no bit":mode[72]&^=byte(printerFieldNUp);case "driver nup":mode[180]=1;case "trailing":mode=append(mode,0)}
   before:=append([]byte(nil),mode...)
   calls:=0
   result:=preparePrintNUpProperties(printNUpDriverRequest{19,"Printer",mode},
    func(name string,m []byte)(bool,error){calls++;m[239]=0;if kind=="cap error"{return false,errPrinterCapability};return kind!="unsupported",nil},
    func(name string,m []byte)([]byte,error){calls++;switch kind{case "normalize error":return nil,errPrinterCapability;case "normalized private":m[239]=0;case "normalized color":m[92]=2};return m,nil},
    func(name string,m []byte)(printNUpEvidence,error){calls++;if kind=="ticket error"{return printNUpEvidence{},errPrinterCapability};v:="1";if kind=="ticket four"{v="4"};if kind=="wrong printer"{name="Other"};if kind=="stale ticket"{m[239]=0};return newPrintNUpEvidence(name,m,[]byte(ticketFixture("PrintTicket",nupTicketFeature("DocumentNUp",nupTicketOption(v))))),nil})
   if !bytes.Equal(mode,before)||old[239]!=42{t.Fatal("input modified")}
   proof,ok:=verifiedPrintNUpProof(result,19,"Printer",mode)
   if ok!=(kind=="ok"){t.Fatal(kind,result.err)}
   if kind=="no bit"||kind=="driver nup"||kind=="trailing"{if calls!=0{t.Fatal("conflict reached provider")}}
   if !ok{if result.err==nil||result.mode!=nil{t.Fatal("partial publication")};return}
   if calls!=3||!bytes.Equal(proof.mode,original)||!printerModeMatches(proof.mode,printerFieldCopies,3)||!printerModeMatches(proof.mode,printerFieldColor,1){t.Fatal("modal settings lost")}
   if _,ok:=verifiedPrintNUpProof(result,20,"Printer",mode);ok{t.Fatal("stale")}
   if _,ok:=verifiedPrintNUpProof(result,19,"Other",mode);ok{t.Fatal("wrong printer")}
   m:=printPaperMetrics{2481,3509,40,60,2401,3389,300,300}
   dims:=[][2]float64{{595,842},{842,595},{300,500}}
   for _,n:=range []int{2,4,6,9,16}{
    plan,placements,ok:=planVerifiedPrintNUp(m,dims,printScaleSettings{mode:printScaleFit},n,proof)
    if !ok||plan.columns*plan.rows!=n||!validPrintSubmissionPlan(m,plan,placements,len(dims),"Printer",proof.mode,proof){t.Fatal(n)}
   }
  })
 }
}
