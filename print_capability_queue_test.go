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
 q.replace("a",mode)
 if _,ok:=q.begin();ok{t.Fatal("same printer query overlapped")}
 q.replace("B",mode)
 b,ok:=q.begin()
 if !ok||b.name!="B"{t.Fatal("blocked A prevented different printer")}
 q.replace("C",mode)
 q.replace("D",mode)
 if _,ok:=q.begin();ok{t.Fatal("worker limit exceeded")}
 if q.complete(printCapabilityResult{b.generation,printerCapabilities{color:true},nil})||q.ready{t.Fatal("stale capability accepted")}
 next,ok:=q.begin()
 if !ok||next.name!="D"{t.Fatal("did not coalesce")}
 if !q.complete(printCapabilityResult{next.generation,printerCapabilities{duplex:true},nil})||!q.ready||!q.capabilities.duplex||q.capabilities.color||q.loading(){t.Fatal("latest capability missing")}
 if q.complete(printCapabilityResult{a.generation,printerCapabilities{color:true},nil})||!q.ready||q.capabilities.color||!q.capabilities.duplex{t.Fatal("old result replaced latest")}
 q.replace("D",mode)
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
func TestPrintCapabilityGlobalSlots(t *testing.T){
 var s printCapabilitySlots
 if !s.tryAcquire("A")||s.tryAcquire("a")||!s.tryAcquire("B")||s.tryAcquire("C"){t.Fatal("global limit or duplicate")}
 s.release("unknown")
 if s.tryAcquire("C"){t.Fatal("unknown release freed slot")}
 s.release("a")
 if !s.tryAcquire("C")||s.tryAcquire("A"){t.Fatal("reuse or limit")}
 s.release("B");s.release("C")
 if !s.tryAcquire("A"){t.Fatal("slots not freed")}
}
