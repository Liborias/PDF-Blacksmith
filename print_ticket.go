package main

import (
 "bytes"
 "encoding/binary"
 "encoding/xml"
 "errors"
 "io"
 "strings"
 "unicode/utf16"
 "unicode/utf8"
)

const maxPrintTicketBytes=4*1024*1024
const printSchemaFramework="http://schemas.microsoft.com/windows/2003/08/printing/printschemaframework"
const printSchemaKeywords="http://schemas.microsoft.com/windows/2003/08/printing/printschemakeywords"
var errPrintTicket=errors.New("print ticket unavailable or invalid")

// Read-only inventory, not a Print Schema validator. Never infer toner
// savings from names or from a standard PageOutputQuality option.
type printTicketOption struct {
 name xml.Name
 constrained string
}
type printTicketInventory map[xml.Name][]printTicketOption
type printTicketSnapshot struct {
 current,capabilities printTicketInventory
 nup printNUpEvidence
}

func decodePrintTicketXML(raw []byte)([]byte,bool,error){
 if len(raw)==0||len(raw)>maxPrintTicketBytes{return nil,false,errPrintTicket}
 if len(raw)>=2&&(bytes.Equal(raw[:2],[]byte{0xff,0xfe})||bytes.Equal(raw[:2],[]byte{0xfe,0xff})){
  var order binary.ByteOrder=binary.LittleEndian
  if raw[0]==0xfe{order=binary.BigEndian}
  raw=raw[2:]
  if len(raw)%2!=0{return nil,false,errPrintTicket}
  units:=make([]uint16,len(raw)/2)
  for i:=range units{units[i]=order.Uint16(raw[i*2:])}
  for i:=0;i<len(units);i++{
   if units[i]>=0xd800&&units[i]<=0xdbff{
    if i+1==len(units)||units[i+1]<0xdc00||units[i+1]>0xdfff{return nil,false,errPrintTicket}
    i++
   }else if units[i]>=0xdc00&&units[i]<=0xdfff{return nil,false,errPrintTicket}
  }
  decoded:=[]byte(string(utf16.Decode(units)))
  if len(decoded)>maxPrintTicketBytes{return nil,false,errPrintTicket}
  return decoded,true,nil
 }
 raw=bytes.TrimPrefix(raw,[]byte{0xef,0xbb,0xbf})
 if !utf8.Valid(raw){return nil,false,errPrintTicket}
 return raw,false,nil
}

func ticketQName(s string,ns map[string]string)(xml.Name,bool){
 if strings.TrimSpace(s)!=s||s==""{return xml.Name{},false}
 parts:=strings.Split(s,":")
 if len(parts)!=2||parts[0]==""||parts[1]==""||strings.ContainsAny(s," \t\r\n"){return xml.Name{},false}
 uri:=ns[parts[0]]
 return xml.Name{Space:uri,Local:parts[1]},uri!=""
}

// Only direct framework Feature and Option elements are inventoried.
// QName values resolve against their own lexical namespace scope. Nested
// features and unnamed options are deliberately not actionable.
func parsePrintTicketXML(raw []byte,root string)(printTicketInventory,error){
 if root!="PrintTicket"&&root!="PrintCapabilities"{return nil,errPrintTicket}
 data,wide,err:=decodePrintTicketXML(raw);if err!=nil{return nil,err}
 d:=xml.NewDecoder(bytes.NewReader(data))
 d.CharsetReader=func(label string,r io.Reader)(io.Reader,error){
  if wide&&(strings.EqualFold(label,"utf-16")||strings.EqualFold(label,"utf-16le")||strings.EqualFold(label,"utf-16be")){return r,nil}
  return nil,errPrintTicket
 }
 result:=make(printTicketInventory)
 scopes:=[]map[string]string{}
 var feature xml.Name
 found,closed:=false,false
 for count:=0;;count++{
  if count>=100000{return nil,errPrintTicket}
  token,e:=d.Token()
  if e==io.EOF{break}
  if e!=nil{return nil,errPrintTicket}
  switch v:=token.(type){
  case xml.Directive:return nil,errPrintTicket // No DTD or entities.
  case xml.ProcInst:
   if v.Target!="xml"||found{return nil,errPrintTicket}
  case xml.StartElement:
   if closed||len(scopes)>=32||len(v.Attr)>128{return nil,errPrintTicket}
   ns:=make(map[string]string)
   if len(scopes)>0{for k,val:=range scopes[len(scopes)-1]{ns[k]=val}}
   seen:=make(map[xml.Name]bool)
   name,constraint:="",""
   for _,a:=range v.Attr{
    if seen[a.Name]{return nil,errPrintTicket};seen[a.Name]=true
    if a.Name.Space=="xmlns"{ns[a.Name.Local]=a.Value}
    if a.Name.Space==""&&a.Name.Local=="name"{name=a.Value}
    if a.Name.Space==""&&a.Name.Local=="constrained"{constraint=a.Value}
   }
   scopes=append(scopes,ns)
   depth:=len(scopes)
   if depth==1{
    if found||v.Name!=(xml.Name{Space:printSchemaFramework,Local:root}){return nil,errPrintTicket}
    found=true
   }else if depth==2{
    feature=xml.Name{}
    if v.Name==(xml.Name{Space:printSchemaFramework,Local:"Feature"}){
     if q,ok:=ticketQName(name,ns);ok{
      if _,exists:=result[q];exists||len(result)>=4096{return nil,errPrintTicket}
      feature=q;result[q]=nil
     }
    }
   }else if depth==3&&feature.Local!=""&&v.Name==(xml.Name{Space:printSchemaFramework,Local:"Option"}){
    if q,ok:=ticketQName(name,ns);ok{
     opts:=result[feature]
     if len(opts)>=1024{return nil,errPrintTicket}
     for _,o:=range opts{if o.name==q{return nil,errPrintTicket}}
     result[feature]=append(opts,printTicketOption{q,constraint})
    }
   }
  case xml.EndElement:
   if len(scopes)==0{return nil,errPrintTicket}
   if len(scopes)==2{feature=xml.Name{}}
   scopes=scopes[:len(scopes)-1]
   if len(scopes)==0{closed=true}
  case xml.CharData:
   if len(scopes)==0&&strings.TrimSpace(string(v))!=""{return nil,errPrintTicket}
  }
 }
 if !found||!closed||len(scopes)!=0{return nil,errPrintTicket}
 return result,nil
}
