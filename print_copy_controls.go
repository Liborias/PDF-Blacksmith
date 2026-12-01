package main

import (
 "strconv"
 "strings"
)

// Only driver-managed copies. Never multiply the logical page sequence.
func printCopyLimit(mode []byte,c printerCapabilities) int {
 if _,ok:=printerModeValue(mode,printerFieldCopies);!ok||c.fields&printerFieldCopies==0{return 0}
 return max(0,min(c.maxCopies,32767))
}
func parsePrintCopies(raw string,limit int)(int,bool){
 s:=strings.TrimSpace(raw)
 if len(s)==0||len(s)>5{return 0,false}
 for _,r:=range s{if r<'0'||r>'9'{return 0,false}}
 v,err:=strconv.Atoi(s)
 return v,err==nil&&v>=1&&v<=limit&&v<=32767
}
func printCollateAvailable(mode []byte,c printerCapabilities)bool{
 copies,ok:=printerModeValue(mode,printerFieldCopies)
 _,known:=printerModeValue(mode,printerFieldCollate)
 return ok&&copies>1&&known&&c.collate&&c.fields&printerFieldCollate!=0
}

// Equality with the last confirmed DEVMODE value does not depend on a
// successful capability query. Unknown/invalid drafts stay pending.
func printCopyDraftPending(raw string,actual int,known bool)bool {
 value,valid:=parsePrintCopies(raw,32767)
 return !known||!valid||value!=actual
}


func stepPrintCopies(raw string,confirmed,limit,step int)(int,bool){
 limit=min(32767,limit)
 if limit<1{return 0,false}
 value,ok:=parsePrintCopies(raw,limit)
 if !ok{value=max(1,min(limit,confirmed))}
 return max(1,min(limit,value+step)),true
}
