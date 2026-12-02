package main
import ("bytes";"encoding/binary";"testing")
func TestPrinterCapabilityModePatch(t *testing.T) {
 mode:=make([]byte,240)
 binary.LittleEndian.PutUint16(mode[68:],220)
 binary.LittleEndian.PutUint16(mode[70:],20)
 fields:=printerFieldOrientation|printerFieldPaper|0x4|0x10000|printerFieldColor|printerFieldQuality|printerFieldYResolution
 binary.LittleEndian.PutUint32(mode[72:],fields)
 mode[239]=42
 c:=printerCapabilities{fields:fields,landscape:true,papers:[]printerMediaOption{{id:9}},resolutions:[]printerResolution{{300,600}}}
 original:=append([]byte(nil),mode...)
 candidate,err:=candidatePrinterMode(mode,c,printerFieldOrientation,2)
 if err!=nil {t.Fatal(err)}
 if got,ok:=printerModeValue(candidate,printerFieldOrientation);!ok||got!=2 {t.Fatal(got,ok)}
 if !bytes.Equal(mode,original)||!bytes.Equal(candidate[220:],mode[220:]) {t.Fatal("changed original or private data")}
 if _,err:=candidatePrinterMode(mode,c,printerFieldColor,2);err==nil {t.Fatal("unsupported color")}
 paper,err:=candidatePrinterMode(mode,c,printerFieldPaper,9)
 if err!=nil || binary.LittleEndian.Uint32(paper[72:])&(0x4|0x10000)!=0 {t.Fatal("stale form",err)}
 resolution,err:=candidatePrinterResolution(mode,c,printerResolution{300,600})
 if err!=nil {t.Fatal(err)}
 if got,ok:=printerModeValue(resolution,printerFieldYResolution);!ok||got!=600 {t.Fatal(got,ok)}
 if _,err:=candidatePrinterResolution(mode,c,printerResolution{1200,1200});err==nil {t.Fatal("invented resolution")}
 binary.LittleEndian.PutUint16(mode[68:],76)
 if _,ok:=printerModeValue(mode,printerFieldOrientation);ok {t.Fatal("read outside public header")}
}
func TestDecodePrinterCapabilityLists(t *testing.T) {
 ids:=[]byte{9,0,9,0}
 names:=make([]byte,256)
 names[0]='A';names[2]='4';names[128]='X'
 sizes:=make([]byte,16)
 binary.LittleEndian.PutUint32(sizes,2100)
 binary.LittleEndian.PutUint32(sizes[4:],2970)
 binary.LittleEndian.PutUint32(sizes[8:],2100)
 binary.LittleEndian.PutUint32(sizes[12:],2970)
 got:=decodePrinterMedia(ids,names,sizes,64)
 if len(got)!=1||got[0].name!="A4"||got[0].height10mm!=2970 {t.Fatal(got)}
 if decodePrinterMedia(ids,names[:128],sizes,64)!=nil {t.Fatal("mismatched count")}
 raw:=make([]byte,16)
 binary.LittleEndian.PutUint32(raw,300)
 binary.LittleEndian.PutUint32(raw[4:],600)
 r:=decodePrinterResolutions(raw)
 if len(r)!=1||r[0]!=(printerResolution{300,600}) {t.Fatal(r)}
}


func TestPrinterColorDuplexInactiveFields(t *testing.T){
 for _,active:=range []uint32{0,printerFieldColor,printerFieldDuplex,printerFieldColor|printerFieldDuplex}{
  mode:=make([]byte,240)
  binary.LittleEndian.PutUint16(mode[68:],220)
  binary.LittleEndian.PutUint16(mode[70:],20)
  binary.LittleEndian.PutUint32(mode[72:],active|printerFieldOrientation)
  mode[239]=42
  before:=append([]byte(nil),mode...)
  fields:=printerCapabilityFields(mode,printerFieldColor|printerFieldDuplex|printerFieldOrientation|printerFieldCopies)
  if fields!=printerFieldColor|printerFieldDuplex|printerFieldOrientation{t.Fatal(fields)}
  cap:=printerCapabilities{fields:fields,color:true,duplex:true}
  for _,v:=range []struct{field uint32;value int}{{printerFieldColor,1},{printerFieldColor,2},{printerFieldDuplex,1},{printerFieldDuplex,2},{printerFieldDuplex,3}}{
   candidate,err:=candidatePrinterMode(mode,cap,v.field,v.value)
   if err!=nil{t.Fatal(v,err)}
   actual,ok:=printerModeValue(candidate,v.field)
   if !ok||actual!=v.value||!bytes.Equal(mode,before)||!bytes.Equal(candidate[220:],before[220:]){t.Fatal(v,actual,ok)}
   if binary.LittleEndian.Uint32(candidate[72:])!=active|printerFieldOrientation|v.field{t.Fatal("unrelated field changed")}
  }
  cap.color,cap.duplex=false,false
  for _,v:=range []struct{field uint32;value int}{{printerFieldColor,2},{printerFieldDuplex,2},{printerFieldDuplex,3}}{if _,err:=candidatePrinterMode(mode,cap,v.field,v.value);err==nil{t.Fatal("unsupported",v)}}
  binary.LittleEndian.PutUint16(mode[68:],92)
  cap.fields=printerCapabilityFields(mode,printerFieldColor|printerFieldDuplex)
  if cap.fields!=0{t.Fatal("short header",cap.fields)}
  if _,err:=candidatePrinterMode(mode,cap,printerFieldColor,1);err==nil{t.Fatal("short write")}
 }
}

func TestPrinterFeatureDiagnosticStates(t *testing.T){
 mode:=make([]byte,240)
 binary.LittleEndian.PutUint16(mode[68:],220)
 binary.LittleEndian.PutUint16(mode[70:],20)
 for _,field:=range []uint32{printerFieldColor,printerFieldDuplex}{
  binary.LittleEndian.PutUint32(mode[72:],field)
  binary.LittleEndian.PutUint16(mode[printerModeFieldOffset(field):],1)
  for _,raw:=range []int32{-1,0,1,2}{
   c:=printerCapabilities{fields:field,color:raw==1,duplex:raw==1,diagnostics:printerCapabilityDiagnostics{captured:true,fields:field,color:raw,duplex:raw}}
   expected:=printDriverUnknown
   basic:=printDriverUnknown
   if raw==0{expected,basic=printDriverUnsupported,printDriverFixed}
   if raw==1{expected,basic=printDriverAvailable,printDriverAvailable}
   if got:=printerFeatureChoice(mode,c,field,2);got!=expected{t.Fatal(field,raw,got,expected)}
   if got:=printerFeatureChoice(mode,c,field,1);got!=basic{t.Fatal(field,raw,got,basic)}
   c.fields=0
   if raw==1&&printerFeatureChoice(mode,c,field,2)!=printDriverNoField{t.Fatal("missing field")}
   c.diagnostics.captured=false
   if printerFeatureChoice(mode,c,field,2)!=printDriverUnknown{t.Fatal("absent diagnostics")}
  }
 }
}
func TestPrinterResolutionDiagnosticStates(t *testing.T){
 mode:=make([]byte,240)
 binary.LittleEndian.PutUint16(mode[68:],220)
 binary.LittleEndian.PutUint16(mode[70:],20)
 binary.LittleEndian.PutUint32(mode[72:],printerResolutionFields)
 binary.LittleEndian.PutUint16(mode[90:],600)
 binary.LittleEndian.PutUint16(mode[96:],600)
 c:=printerCapabilities{fields:printerResolutionFields,diagnostics:printerCapabilityDiagnostics{captured:true,resolutionCount:1}}
 one:=[]printerResolution{{600,600}}
 if printResolutionChoiceState(mode,c,one)!=printDriverFixed{t.Fatal("fixed")}
 if printResolutionChoiceState(mode,c,[]printerResolution{{300,300}})!=printDriverAvailable{t.Fatal("alternative")}
 if printResolutionChoiceState(mode,c,[]printerResolution{{600,600},{300,300}})!=printDriverAvailable{t.Fatal("alternatives")}
 if printResolutionChoiceState(mode,c,nil)!=printDriverUnknown{t.Fatal("missing list")}
 c.diagnostics.resolutionCount=-1
 if printResolutionChoiceState(mode,c,one)!=printDriverUnknown{t.Fatal("query failure")}
}
