package main
import("bytes";"encoding/binary";"testing")
func TestPrintResolutionChoices(t *testing.T){
 mode:=make([]byte,240)
 binary.LittleEndian.PutUint16(mode[68:],220)
 binary.LittleEndian.PutUint16(mode[70:],20)
 binary.LittleEndian.PutUint32(mode[72:],printerFieldQuality|printerFieldYResolution)
 binary.LittleEndian.PutUint16(mode[90:],600)
 binary.LittleEndian.PutUint16(mode[96:],300)
 c:=printerCapabilities{fields:printerFieldQuality|printerFieldYResolution,resolutions:[]printerResolution{{300,300},{600,300},{600,600}}}
 options,index:=printResolutionChoices(mode,c)
 if len(options)!=3||index!=1{t.Fatal(options,index)}
 candidate,err:=candidatePrinterResolution(mode,c,printerResolution{600,600})
 if err!=nil{t.Fatal(err)}
 if got,ok:=confirmedPrintResolution(candidate);!ok||got!=(printerResolution{600,600}){t.Fatal(got,ok)}
 binary.LittleEndian.PutUint16(mode[90:],65532)
 if _,ok:=confirmedPrintResolution(mode);ok{t.Fatal("negative quality is not DPI")}
 if _,i:=printResolutionChoices(mode,c);i!=-1{t.Fatal("invented active DPI")}
 c.fields=0
 if opts,i:=printResolutionChoices(mode,c);len(opts)!=0||i!=-1{t.Fatal("unsupported")}
}
func TestPrintMonochromeSimulation(t *testing.T){
 p:=[]byte{0,0,255,255,0,255,0,128,255,0,0,255,90,90,90,255,255,255,255,255}
 simulatePrintMonochrome(p)
 for i,want:=range []byte{76,150,29,90,255}{
  j:=i*4
  if p[j]!=want||p[j+1]!=want||p[j+2]!=want{t.Fatal(p)}
 }
 if p[7]!=128{t.Fatal("alpha changed")}
}


func TestPrintResolutionInactiveModeFields(t *testing.T){
 for _,active:=range []uint32{0,printerFieldQuality,printerFieldYResolution,printerResolutionFields}{
  mode:=make([]byte,240)
  binary.LittleEndian.PutUint16(mode[68:],220)
  binary.LittleEndian.PutUint16(mode[70:],20)
  binary.LittleEndian.PutUint32(mode[72:],active|printerFieldColor)
  mode[239]=42
  before:=append([]byte(nil),mode...)
  fields:=printerCapabilityFields(mode,printerResolutionFields|printerFieldColor|printerFieldDuplex)
  if fields!=printerResolutionFields|printerFieldColor{t.Fatal(active,fields)}
  c:=printerCapabilities{fields:fields,resolutions:[]printerResolution{{300,300},{600,600},{1200,600}}}
  if opts,index:=printResolutionChoices(mode,c);len(opts)!=3||index!=-1{t.Fatal(active,opts,index)}
  candidate,err:=candidatePrinterResolution(mode,c,printerResolution{1200,600})
  if err!=nil{t.Fatal(err)}
  if got,ok:=confirmedPrintResolution(candidate);!ok||got!=(printerResolution{1200,600}){t.Fatal(got,ok)}
  if !bytes.Equal(mode,before)||!bytes.Equal(candidate[220:],before[220:]){t.Fatal("mutated source/private bytes")}
  if binary.LittleEndian.Uint32(candidate[72:])!=printerResolutionFields|printerFieldColor{t.Fatal("incorrect fields")}
  if _,err:=candidatePrinterResolution(mode,c,printerResolution{150,150});err==nil{t.Fatal("invented DPI")}
  c.fields=printerCapabilityFields(mode,printerFieldQuality)
  if opts,_:=printResolutionChoices(mode,c);len(opts)!=0{t.Fatal("driver lacks Y support")}
  binary.LittleEndian.PutUint16(mode[68:],96)
  c.fields=printerCapabilityFields(mode,printerResolutionFields)
  if opts,_:=printResolutionChoices(mode,c);len(opts)!=0{t.Fatal("short public header")}
  if _,err:=candidatePrinterResolution(mode,c,printerResolution{300,300});err==nil{t.Fatal("short public header write")}
 }
}
