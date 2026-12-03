package main

import (
 "encoding/json"
 "math"
 "slices"
)

// Fixed arrays keep metadata immutable by value. Raw PDF coordinates
// are NOT physical points when UserUnit differs from one.
type readerGeometryBox struct {
 bounds [4]float64
 valid bool
}
type readerPageGeometry struct {
 boxes [4]readerGeometryBox
 userUnit float64
 rotation int
}
var readerGeometryNames = [...]string{"media", "crop", "trim", "bleed"}

func readerGeometryFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func decodeReaderGeometry(raw json.RawMessage, sizes []map[string][2]float64) []readerPageGeometry {
 var pages []json.RawMessage
 if len(raw)==0 || json.Unmarshal(raw,&pages)!=nil || len(pages)!=len(sizes) { return nil }
 result:=make([]readerPageGeometry,len(pages))
 for i, data:=range pages {
  var wire struct {
   Boxes map[string][]float64 `json:"boxes"`
   UserUnit *float64 `json:"user_unit"`
   Rotation *int `json:"rotation"`
  }
  if json.Unmarshal(data,&wire)!=nil || wire.UserUnit==nil || wire.Rotation==nil {continue}
  unit,angle:=*wire.UserUnit,*wire.Rotation
  if !readerGeometryFinite(unit)||unit<=0||angle<0||angle>=360||angle%90!=0 {continue}
  g:=readerPageGeometry{userUnit:unit,rotation:angle}
  for j,name:=range readerGeometryNames {
   b:=wire.Boxes[name]
   if len(b)!=4 {continue}
   valid:=true
   for _,x:=range b {if !readerGeometryFinite(x){valid=false}}
   if !valid {continue}
   w,h:=(b[2]-b[0])*unit,(b[3]-b[1])*unit
   if !readerGeometryFinite(w)||!readerGeometryFinite(h)||w<1||h<1 {continue}
   if angle%180!=0 {w,h=h,w}
   expected,ok:=sizes[i][name]
   if !ok||expected!=([2]float64{w,h}) {continue}
   if j>0 {
    media:=g.boxes[0]
    if !media.valid||b[0]<media.bounds[0]||b[1]<media.bounds[1]||b[2]>media.bounds[2]||b[3]>media.bounds[3] {continue}
   }
   g.boxes[j]=readerGeometryBox{bounds:[4]float64{b[0],b[1],b[2],b[3]},valid:true}
  }
  if g.boxes[0].valid {result[i]=g}
 }
 return result
}

// Partial edits lack a fresh geometry description. Preserve untouched
// source pages; never silently carry forward a changed page's proof.
// Clone before invalidation so history and other views retain snapshots.
func invalidateReaderGeometry(base []readerPageGeometry, changed []int) []readerPageGeometry {
 if len(base)==0 {return nil}
 next:=slices.Clone(base)
 for _,n:=range changed {
  if n<1||n>len(next) {return nil}
  next[n-1]=readerPageGeometry{}
 }
 return next
}

func readerGeometryForPage(pages []readerPageGeometry, source int, box string) (readerGeometryBox,float64,int,bool) {
 if source<1||source>len(pages){return readerGeometryBox{},0,0,false}
 g:=pages[source-1]
 for i,name:=range readerGeometryNames {
  if name==box && g.boxes[i].valid {return g.boxes[i],g.userUnit,g.rotation,true}
 }
 return readerGeometryBox{},0,0,false
}

// Changed geometry is positional to changed_pages, not display order.
// Validate against unchanged legacy size records. Missing/mismatching
// metadata invalidates only affected sources; no history is mutated.
func refreshReaderGeometry(base []readerPageGeometry, sizes []map[string][2]float64, changed []int, raw json.RawMessage) []readerPageGeometry {
 if len(sizes)==0{return nil}
 if len(base)!=len(sizes){base=make([]readerPageGeometry,len(sizes))}
 next:=invalidateReaderGeometry(base,changed)
 if next==nil{return nil}
 selected:=make([]map[string][2]float64,len(changed))
 for i,n:=range changed{selected[i]=sizes[n-1]}
 fresh:=decodeReaderGeometry(raw,selected)
 if len(fresh)!=len(changed){return next}
 for i,n:=range changed{next[n-1]=fresh[i]}
 return next
}
