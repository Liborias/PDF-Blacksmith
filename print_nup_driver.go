package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/xml"
 "io"
 "strconv"
 "strings"
)

const printerFieldNUp uint32=0x40
const printerNUpOffset=180 // DEVMODEW DWORD dmNup, not dmDuplex
const printerNUpOneUp uint32=2

func printerNUpSlot(mode []byte)bool{
 return validPrinterMode(mode)&&int(binary.LittleEndian.Uint16(mode[68:70]))>=printerNUpOffset+4
}
func printerNUpConfirmed(mode []byte)bool{
 return printerNUpSlot(mode)&&binary.LittleEndian.Uint32(mode[72:76])&printerFieldNUp!=0&&binary.LittleEndian.Uint32(mode[printerNUpOffset:])==printerNUpOneUp
}

// Candidate only. Normalize through DocumentPropertiesW and read back
// before using. Never equate DC_NUP supported counts with current N-up.
func candidatePrinterOneUp(mode []byte,supported bool)([]byte,error){
 if !supported||!printerNUpSlot(mode){return nil,errPrinterCapability}
 result:=append([]byte(nil),mode...)
 binary.LittleEndian.PutUint32(result[72:76],binary.LittleEndian.Uint32(result[72:76])|printerFieldNUp)
 binary.LittleEndian.PutUint32(result[printerNUpOffset:],printerNUpOneUp)
 return result,nil
}
func decodePrinterNUpCounts(raw []byte)[]uint32{
 if len(raw)%4!=0{return nil}
 var counts []uint32
 seen:=map[uint32]bool{}
 for i:=0;i<len(raw);i+=4{
  n:=binary.LittleEndian.Uint32(raw[i:])
  if n==0||seen[n]{continue}
  seen[n]=true;counts=append(counts,n)
 }
 return counts
}

func nupKeyword(q xml.Name)bool{
 return q.Space==printSchemaKeywords&&(q.Local=="JobNUpAllDocumentsContiguously"||q.Local=="DocumentNUp")
}

// Extract the actual direct ScoredProperty PagesPerSheet of the selected
// Option. Option names may be absent or vendor-specific. Unknown,
// contradictory, parameterized or malformed values are not proof.
func printTicketNUpPages(raw []byte)(int,bool){
 if _,err:=parsePrintTicketXML(raw,"PrintTicket");err!=nil{return 0,false}
 data,wide,err:=decodePrintTicketXML(raw);if err!=nil{return 0,false}
 d:=xml.NewDecoder(bytes.NewReader(data))
 d.CharsetReader=func(label string,r io.Reader)(io.Reader,error){
  if wide&&(strings.EqualFold(label,"utf-16")||strings.EqualFold(label,"utf-16le")||strings.EqualFold(label,"utf-16be")){return r,nil}
  return nil,errPrintTicket
 }
 var scopes []map[string]string
 features,options,properties,values:=0,0,0,0
 active,inOption,inProperty,inValue:=false,false,false,false
 var value strings.Builder
 for {
  tok,e:=d.Token();if e==io.EOF{break};if e!=nil{return 0,false}
  switch v:=tok.(type){
  case xml.StartElement:
   if inValue{return 0,false}
   ns:=map[string]string{}
   if len(scopes)>0{for k,val:=range scopes[len(scopes)-1]{ns[k]=val}}
   var name string
   for _,a:=range v.Attr{
    if a.Name.Space=="xmlns"{ns[a.Name.Local]=a.Value}
    if a.Name.Space==""&&a.Name.Local=="name"{name=a.Value}
   }
   scopes=append(scopes,ns);depth:=len(scopes)
   q,_:=ticketQName(name,ns)
   if v.Name==(xml.Name{Space:printSchemaFramework,Local:"Feature"})&&nupKeyword(q){
    if depth!=2||features!=0{return 0,false}
    features++;active=true
   }else if active&&depth==3&&v.Name==(xml.Name{Space:printSchemaFramework,Local:"Option"}){
    options++;if options!=1{return 0,false};inOption=true
   }else if inOption&&depth==4&&v.Name==(xml.Name{Space:printSchemaFramework,Local:"ScoredProperty"})&&q==(xml.Name{Space:printSchemaKeywords,Local:"PagesPerSheet"}){
    properties++;if properties!=1{return 0,false};inProperty=true
   }else if inProperty{
    if depth!=5||v.Name!=(xml.Name{Space:printSchemaFramework,Local:"Value"})||values!=0{return 0,false}
    for _,a:=range v.Attr{
     if a.Name==(xml.Name{Space:"http://www.w3.org/2001/XMLSchema-instance",Local:"type"}){
      typ,ok:=ticketQName(a.Value,ns)
      if !ok||typ!=(xml.Name{Space:"http://www.w3.org/2001/XMLSchema",Local:"integer"}){return 0,false}
     }
    }
    values++;inValue=true
   }
  case xml.CharData:
   if inValue{if value.Len()+len(v)>32{return 0,false};value.Write(v)}
  case xml.EndElement:
   switch len(scopes){
   case 5:inValue=false
   case 4:inProperty=false
   case 3:inOption=false
   case 2:active=false
   }
   scopes=scopes[:len(scopes)-1]
  }
 }
 if features!=1||options!=1||properties!=1||values!=1{return 0,false}
 rawNumber:=strings.TrimSpace(value.String())
 for _,c:=range rawNumber{if c<'0'||c>'9'{return 0,false}}
 n,err:=strconv.Atoi(rawNumber)
 return n,err==nil&&n>0
}

// Evidence must belong to this exact accepted mode and printer. The
// native snapshot is read-only and not yet scheduled in the UI.
type printNUpEvidence struct{
 printer string
 modeDigest [32]byte
 pages int
 known bool
}
func newPrintNUpEvidence(name string,mode,raw []byte)printNUpEvidence{
 n,ok:=printTicketNUpPages(raw)
 return printNUpEvidence{name,sha256.Sum256(mode),n,ok}
}
func printNUpDriverSafe(name string,mode []byte,e printNUpEvidence)bool{
 return name!=""&&name==e.printer&&sha256.Sum256(mode)==e.modeDigest&&printerNUpConfirmed(mode)&&e.known&&e.pages==1
}
