package main

import (
 "strings"
 "sync"
)

// UI-thread-owned queue. Only a copied request goes to a worker; no
// HWND, DC, dialog pointer or mutable DEVMODE is shared with the worker.
const maxPrintCapabilityWorkers=2
type printCapabilityRequest struct {
 generation uint64
 name string
 mode []byte
}
type printCapabilityResult struct {
 generation uint64
 capabilities printerCapabilities
 err error
}
type printCapabilityQueue struct {
 desired printCapabilityRequest
 active map[uint64]string
 pending,ready bool
 capabilities printerCapabilities
 err error
}

// Replace invalidates even a completed snapshot. Clearing the desired
// printer also invalidates requests still running.
func (q *printCapabilityQueue) replace(name string,mode []byte) {
 q.desired=printCapabilityRequest{q.desired.generation+1,name,append([]byte(nil),mode...)}
 q.pending=name!="" && validPrinterMode(mode)
 q.ready=false
 q.capabilities=printerCapabilities{}
 q.err=nil
}
func (q *printCapabilityQueue) canBegin()bool{
 if !q.pending||len(q.active)>=maxPrintCapabilityWorkers{return false}
 for _,name:=range q.active{if strings.EqualFold(name,q.desired.name){return false}}
 return true
}
func (q *printCapabilityQueue) begin()(printCapabilityRequest,bool) {
 if !q.canBegin(){return printCapabilityRequest{},false}
 if q.active==nil{q.active=make(map[uint64]string)}
 q.pending=false
 q.active[q.desired.generation]=q.desired.name
 req:=q.desired
 req.mode=append([]byte(nil),req.mode...)
 return req,true
}
func (q *printCapabilityQueue) complete(r printCapabilityResult)bool {
 if _,ok:=q.active[r.generation];!ok{return false}
 delete(q.active,r.generation)
 if r.generation!=q.desired.generation{return false}
 q.err=r.err
 q.ready=r.err==nil
 if q.ready {q.capabilities=r.capabilities}
 return true
}
func (q *printCapabilityQueue) loading()bool {
 _,current:=q.active[q.desired.generation]
 return q.pending||current
}

// Process-wide permit pool, including workers left behind by a closed
// dialog. Never run two capability calls for the same queue name. A
// blocked driver call cannot be canceled safely by a Go goroutine.
type printCapabilitySlots struct{
 mu sync.Mutex
 names []string
}
func (s *printCapabilitySlots) tryAcquire(name string)bool{
 s.mu.Lock();defer s.mu.Unlock()
 if name==""||len(s.names)>=maxPrintCapabilityWorkers{return false}
 for _,active:=range s.names{if strings.EqualFold(name,active){return false}}
 s.names=append(s.names,name)
 return true
}
func (s *printCapabilitySlots) release(name string){
 s.mu.Lock();defer s.mu.Unlock()
 for i,active:=range s.names{if strings.EqualFold(name,active){s.names=append(s.names[:i],s.names[i+1:]...);return}}
}
