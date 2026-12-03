package main

import "slices"

// Working guides are view metadata, not PDF annotations. Source page
// numbers are one-based within a document revision; never display indices.
// Raw PDF axes stay stable when the display rotates or changes page box.
type layoutGuideAxis uint8
const (
 guidePDFX layoutGuideAxis=iota
 guidePDFY
)
type layoutGuideID uint64
type layoutGuideGroupID uint64
type layoutGuideColor struct{ R,G,B uint8 }
type layoutGuide struct {
 ID layoutGuideID
 Source int
 Axis layoutGuideAxis
 Coordinate float64
 Color layoutGuideColor
 Locked,Hidden bool
 Group layoutGuideGroupID
}
type layoutGuideGroup struct {
 ID layoutGuideGroupID
 Source int
 Name string
 Locked,Hidden,Collapsed bool
}
type layoutGuideState struct {
 guides []layoutGuide
 groups []layoutGuideGroup
 nextID layoutGuideID
 nextGroup layoutGuideGroupID
 defaultColor layoutGuideColor
 initialized bool
 locked,hidden bool
}
func (s *layoutGuideState) init(){
 if s.initialized{return}
 s.initialized=true
 s.defaultColor=layoutGuideColor{0,139,182}
}
func (s *layoutGuideState) add(source int,axis layoutGuideAxis,coordinate float64)(layoutGuideID,bool){
 if source<1||axis>guidePDFY||!rulerFinite(coordinate)||s.locked||s.nextID==^layoutGuideID(0){return 0,false}
 s.init()
 s.nextID++
 g:=layoutGuide{ID:s.nextID,Source:source,Axis:axis,Coordinate:coordinate,Color:s.defaultColor}
 s.guides=append(slices.Clone(s.guides),g)
 return g.ID,true
}
func (s *layoutGuideState) find(id layoutGuideID) int{
 if id==0{return -1}
 for i,g:=range s.guides{if g.ID==id{return i}}
 return -1
}
func (s *layoutGuideState) group(id layoutGuideGroupID,source int)(layoutGuideGroup,bool){
 for _,g:=range s.groups{if id!=0&&g.ID==id&&g.Source==source{return g,true}}
 return layoutGuideGroup{},false
}
func (s *layoutGuideState) visible(g layoutGuide) bool{
 if s.hidden||g.Hidden{return false}
 group,ok:=s.group(g.Group,g.Source)
 return !ok||!group.Hidden
}
func (s *layoutGuideState) editable(g layoutGuide) bool{
 if s.locked||g.Locked{return false}
 group,ok:=s.group(g.Group,g.Source)
 return !ok||!group.Locked
}
func (s *layoutGuideState) page(source int) []layoutGuide{
 var out []layoutGuide
 for _,g:=range s.guides{if g.Source==source{out=append(out,g)}}
 return out
}

// Materialize the current displayed order into a new source revision.
// Insertion is zero-based before an existing display position; inserted
// pages have no target-document guide identities. Invalid mappings fail
// closed, retaining preferences/counters but never attaching stale lines.
func remapLayoutGuides(base layoutGuideState,oldCount int,order []int,before,inserted,newCount int) layoutGuideState {
 next:=base
 next.guides,next.groups=nil,nil
 if oldCount<1||inserted<0||before<0||before>len(order)||newCount!=len(order)+inserted{return next}
 mapping:=make(map[int]int,len(order))
 for i,source:=range order{
  if source<1||source>oldCount||mapping[source]!=0{return next}
  n:=i+1
  if i>=before{n+=inserted}
  mapping[source]=n
 }
 for _,g:=range base.groups{
  if n:=mapping[g.Source];n!=0{g.Source=n;next.groups=append(next.groups,g)}
 }
 for _,g:=range base.guides{
  if n:=mapping[g.Source];n!=0{
   g.Source=n
   if _,ok:=next.group(g.Group,n);g.Group!=0&&!ok{g.Group=0}
   next.guides=append(next.guides,g)
  }
 }
 return next
}
