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
