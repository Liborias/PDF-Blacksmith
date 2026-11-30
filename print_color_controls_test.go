package main
import("encoding/binary";"testing")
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
