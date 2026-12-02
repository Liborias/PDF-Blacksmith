package main

import (
 "encoding/json"
 "testing"
)

func TestReaderPageGeometryDecode(t *testing.T) {
 raw:=json.RawMessage(`[{"boxes":{"media":[-50,-20,550,780],"crop":[-30,45,500,700],"trim":[-60,45,500,700],"bleed":[0,0,1]},"user_unit":2,"rotation":90},null]`)
 sizes:=[]map[string][2]float64{{"media":{1600,1200},"crop":{1310,1060},"trim":{1310,1120},"bleed":{2,2}},{"media":{100,100}}}
 p:=decodeReaderGeometry(raw,sizes)
 b,u,r,ok:=readerGeometryForPage(p,1,"crop")
 if !ok||b.bounds!=([4]float64{-30,45,500,700})||u!=2||r!=90{t.Fatal(b,u,r,ok)}
 for _,name:=range []string{"trim","bleed","unknown"}{if _,_,_,ok:=readerGeometryForPage(p,1,name);ok{t.Fatal(name)}}
 for _,n:=range []int{0,2,3}{if _,_,_,ok:=readerGeometryForPage(p,n,"media");ok{t.Fatal(n)}}
 for _,data:=range []string{"", "null", "{}", "[null]", "[", "[{},{}]"} {
  out:=decodeReaderGeometry(json.RawMessage(data),sizes)
  if _,_,_,ok:=readerGeometryForPage(out,1,"media");ok{t.Fatal(data)}
 }
 for _,data:=range []string{
  `[{"boxes":{"media":[0,0,100,100]},"user_unit":1,"rotation":45}]`,
  `[{"boxes":{"media":[0,0,100,100]},"rotation":0}]`,
  `[{"boxes":{"media":[0,0,100,100]},"user_unit":0,"rotation":0}]`,
  `[{"boxes":{"media":[0,0,100,100]},"user_unit":1}]`,
  `[{"boxes":{"media":[0,0,101,100]},"user_unit":1,"rotation":0}]`,
  `[{"boxes":{"media":[0,0,100,100,0]},"user_unit":1,"rotation":0}]`,
 }{
  out:=decodeReaderGeometry(json.RawMessage(data),sizes[1:])
  if _,_,_,ok:=readerGeometryForPage(out,1,"media");ok{t.Fatal(data)}
 }
}

func TestReaderPageGeometryVersionSnapshots(t *testing.T){
 raw:=json.RawMessage(`[{"boxes":{"media":[0,0,100,100]},"user_unit":1,"rotation":0},{"boxes":{"media":[10,20,110,120]},"user_unit":1,"rotation":180}]`)
 sizes:=[]map[string][2]float64{{"media":{100,100}},{"media":{100,100}}}
 base:=decodeReaderGeometry(raw,sizes)
 next:=invalidateReaderGeometry(base,[]int{2})
 if _,_,_,ok:=readerGeometryForPage(next,2,"media");ok{t.Fatal("stale edited page")}
 if _,_,_,ok:=readerGeometryForPage(next,1,"media");!ok{t.Fatal("untouched page lost")}
 if b,_,r,ok:=readerGeometryForPage(base,2,"media");!ok||b.bounds[0]!=10||r!=180{t.Fatal("history mutated")}
 if invalidateReaderGeometry(base,[]int{3})!=nil{t.Fatal("invalid source")}
 // Display order [2,1] does not change source indexing; restored version
 // retains original coordinates and intrinsic rotation.
 for _,source:=range []int{2,1}{if _,_,_,ok:=readerGeometryForPage(base,source,"media");!ok{t.Fatal(source)}}
}
