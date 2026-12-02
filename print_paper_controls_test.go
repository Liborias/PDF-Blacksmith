package main

import ("encoding/binary";"testing")

func TestPrintMediaChoicesConfirmedIDs(t *testing.T) {
 mode:=make([]byte,240)
 binary.LittleEndian.PutUint16(mode[68:],220)
 binary.LittleEndian.PutUint16(mode[70:],20)
 binary.LittleEndian.PutUint32(mode[72:],printerFieldPaper|printerFieldSource|printerFieldOrientation)
 binary.LittleEndian.PutUint16(mode[78:],9)
 binary.LittleEndian.PutUint16(mode[88:],7)
 binary.LittleEndian.PutUint16(mode[76:],1)
 c:=printerCapabilities{fields:printerFieldPaper|printerFieldSource|printerFieldOrientation,papers:[]printerMediaOption{{id:1,name:"Letter"},{id:9,name:"A4"}},bins:[]printerMediaOption{{id:7,name:"Auto"},{id:1,name:"Upper"}}}
 p,i:=printMediaChoices(mode,c,printerFieldPaper)
 if len(p)!=2||i!=1||p[i].id!=9{t.Fatal(p,i)}
 b,i:=printMediaChoices(mode,c,printerFieldSource)
 if len(b)!=2||i!=0||b[i].id!=7{t.Fatal(b,i)}
 binary.LittleEndian.PutUint16(mode[78:],256)
 p,i=printMediaChoices(mode,c,printerFieldPaper)
 if len(p)!=2||i!=-1{t.Fatal("invented active option",p,i)}
 if !printerModeMatches(mode,printerFieldOrientation,1)||printerModeMatches(mode,printerFieldOrientation,2){t.Fatal("confirmed orientation")}
 c.fields=0
 if p,i=printMediaChoices(mode,c,printerFieldPaper);len(p)!=0||i!=-1{t.Fatal("unsupported field")}
}
