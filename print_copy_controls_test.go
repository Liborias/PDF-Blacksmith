package main
import("encoding/binary";"testing")
func TestPrintCopyLimitAndInput(t *testing.T){
 mode:=make([]byte,240)
 binary.LittleEndian.PutUint16(mode[68:],220)
 binary.LittleEndian.PutUint16(mode[70:],20)
 binary.LittleEndian.PutUint32(mode[72:],printerFieldCopies|printerFieldCollate|printerFieldDuplex)
 binary.LittleEndian.PutUint16(mode[86:],2)
 c:=printerCapabilities{fields:printerFieldCopies|printerFieldCollate|printerFieldDuplex,maxCopies:12,collate:true,duplex:true}
 if printCopyLimit(mode,c)!=12||!printCollateAvailable(mode,c){t.Fatal("supported copies")}
 for _,s:=range []string{"0","13","-2","1.5","2e1","","1 2","999999"}{if _,ok:=parsePrintCopies(s,12);ok{t.Fatal(s)}}
 if v,ok:=parsePrintCopies(" 12 ",12);!ok||v!=12{t.Fatal(v,ok)}
 binary.LittleEndian.PutUint16(mode[86:],1)
 if printCollateAvailable(mode,c){t.Fatal("collate single copy")}
 if _,err:=candidatePrinterMode(mode,c,printerFieldCopies,13);err==nil{t.Fatal("unsupported copies")}
 if p,err:=candidatePrinterMode(mode,c,printerFieldDuplex,3);err!=nil||!printerModeMatches(p,printerFieldDuplex,3){t.Fatal("duplex",err)}
 c.fields=0
 if printCopyLimit(mode,c)!=0{t.Fatal("unsupported limit")}
}

func TestPrintCopyDraftAgainstConfirmedMode(t *testing.T){
 for _,c:=range []struct{raw string;actual int;known,want bool}{
  {"2",2,true,false},{" 02 ",2,true,false},{"3",2,true,true},
  {"",2,true,true},{"2",2,false,true},{"32768",2,true,true},
 }{if got:=printCopyDraftPending(c.raw,c.actual,c.known);got!=c.want{t.Fatal(c,got)}}
}


func TestPrintCopyStep(t *testing.T){
 for _,c:=range []struct{raw string;confirmed,limit,step,want int;ok bool}{
  {"2",1,12,1,3,true},{"1",1,12,-1,1,true},{"12",1,12,1,12,true},{"",4,12,1,5,true},{"",0,0,1,0,false},
 }{if got,ok:=stepPrintCopies(c.raw,c.confirmed,c.limit,c.step);got!=c.want||ok!=c.ok{t.Fatal(c,got,ok)}}
}
