package main

import (
 "encoding/binary"
 "errors"
 "testing"
)

func testPrintCapabilityMode()[]byte {
 b:=make([]byte,240)
 binary.LittleEndian.PutUint16(b[68:],220)
 binary.LittleEndian.PutUint16(b[70:],20)
 return b
}
func TestPrintCapabilityQueueLatestOnly(t *testing.T) {
 var q printCapabilityQueue
 mode:=testPrintCapabilityMode()
 mode[239]=42
 q.replace("A",mode)
 mode[239]=99
 a,ok:=q.begin()
 if !ok||a.name!="A"||a.mode[239]!=42||!q.loading(){t.Fatal("snapshot",a.name,ok)}
 a.mode[239]=7
 if q.desired.mode[239]!=42{t.Fatal("shared mode")}
 q.replace("B",mode)
 q.replace("C",mode)
 if _,ok:=q.begin();ok{t.Fatal("concurrent query")}
 if q.complete(printCapabilityResult{a.generation,printerCapabilities{color:true},nil})||q.ready{t.Fatal("stale capability accepted")}
 next,ok:=q.begin()
 if !ok||next.name!="C"{t.Fatal("did not coalesce")}
 if !q.complete(printCapabilityResult{next.generation,printerCapabilities{duplex:true},nil})||!q.ready||!q.capabilities.duplex||q.capabilities.color||q.loading(){t.Fatal("latest capability missing")}
 q.replace("C",mode)
 if q.ready||q.capabilities.duplex{t.Fatal("old data survived replacement")}
 pending,ok:=q.begin();if !ok{t.Fatal("missing replacement")}
 q.replace("",nil)
 if q.complete(printCapabilityResult{pending.generation,printerCapabilities{color:true},nil})||q.ready||q.loading(){t.Fatal("cleared request accepted")}
}
func TestPrintCapabilityQueueFailure(t *testing.T) {
 var q printCapabilityQueue
 q.replace("A",testPrintCapabilityMode())
 r,ok:=q.begin();if !ok{t.Fatal("missing query")}
 failure:=errors.New("driver unavailable")
 if !q.complete(printCapabilityResult{r.generation,printerCapabilities{color:true},failure})||q.ready||q.capabilities.color||!errors.Is(q.err,failure){t.Fatal("failed result exposed")}
 q.replace("A",nil)
 if q.loading()||q.err!=nil{t.Fatal("invalid mode queued")}
}
