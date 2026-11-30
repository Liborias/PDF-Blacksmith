package main

// UI-thread-owned queue. Only a copied request goes to a worker; no
// HWND, DC, dialog pointer or mutable DEVMODE is shared with the worker.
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
 active uint64
 running,pending,ready bool
 capabilities printerCapabilities
 err error
}

// Replace invalidates even a completed snapshot. Clearing the desired
// printer also invalidates a request still running.
func (q *printCapabilityQueue) replace(name string,mode []byte) {
 q.desired=printCapabilityRequest{q.desired.generation+1,name,append([]byte(nil),mode...)}
 q.pending=name!="" && validPrinterMode(mode)
 q.ready=false
 q.capabilities=printerCapabilities{}
 q.err=nil
}
func (q *printCapabilityQueue) begin()(printCapabilityRequest,bool) {
 if q.running||!q.pending{return printCapabilityRequest{},false}
 q.running=true
 q.pending=false
 q.active=q.desired.generation
 req:=q.desired
 req.mode=append([]byte(nil),req.mode...)
 return req,true
}
func (q *printCapabilityQueue) complete(r printCapabilityResult)bool {
 if !q.running||r.generation!=q.active{return false}
 q.running=false
 if r.generation!=q.desired.generation{return false}
 q.err=r.err
 q.ready=r.err==nil
 if q.ready {q.capabilities=r.capabilities}
 return true
}
func (q *printCapabilityQueue) loading()bool {
 return q.pending || q.running && q.active==q.desired.generation
}
