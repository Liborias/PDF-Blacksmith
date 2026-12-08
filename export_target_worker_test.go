package main

import (
 "context"
 "encoding/json"
 "errors"
 "testing"
 "time"
)

func TestExportProbeWorker(t *testing.T) {
 key:=exportProbeKey{Generation:1, Document:"tab",Revision:2,Source:"src",Original:"original",Destination:"out"}
 entered,release:=make(chan struct{}),make(chan struct{})
 defer close(release)
 ctx,cancel:=context.WithCancel(context.Background())
 defer cancel()
 result:=startExportTargetProbe(ctx,key,func(ctx context.Context,k exportProbeKey)(json.RawMessage,error){
  close(entered)
  select {case <-release: case <-ctx.Done(): return nil,ctx.Err()}
  return nil,errors.New("unexpected release")
 })
 select {case <-entered:case <-time.After(time.Second):t.Fatal("worker not started")}
 select {case <-result:t.Fatal("worker finished before probe");default:}
 cancel()
 select {case r:=<-result:if !errors.Is(r.Err,context.Canceled){t.Fatal(r.Err)}
 case <-time.After(time.Second):t.Fatal("cancel not delivered")}
}

func TestExportProbeStale(t *testing.T) {
 key:=exportProbeKey{Generation:1,Document:"tab",Revision:2,Destination:"out"}
 raw:=json.RawMessage(`{"version":1,"path":"out","parent":["2","3"],"state":null,"sha256":null}`)
 r:=<-startExportTargetProbe(context.Background(),key,func(context.Context,exportProbeKey)(json.RawMessage,error){return raw,nil})
 if a,err:=r.approvalFor(key);err!=nil||a.Overwrite{t.Fatalf("invalid result %v",err)}
 variants:=[]exportProbeKey{key,key,key,key,key,key}
 variants[0].Generation++;variants[1].Document="other";variants[2].Revision++;variants[3].Destination="other";variants[4].Source="other";variants[5].Original="other"
 for _,v:=range variants {if _,err:=r.approvalFor(v);err==nil{t.Fatal("accepted stale result")}}
}

func TestExportContentSnapshot(t *testing.T) {
 a:=exportContentSnapshot[int, string]{order:[]int{1,2}}
 b:=exportContentSnapshot[int, string]{order:[]int{1,2}}
 if !a.equal(b){t.Fatal("same content rejected")}
 b.order[0]=2
 if a.equal(b){t.Fatal("changed page order accepted")}
}
