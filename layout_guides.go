package main

import (
 "slices"
 "strings"
)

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

// Groups are flat, named, page-local working metadata. Membership edits
// are atomic and copy-on-write; neither the PDF nor history snapshots change.
func (s *layoutGuideState) groupIndex(source int,id layoutGuideGroupID)int{
 if source<1||id==0{return -1}
 for i,g:=range s.groups{if g.ID==id&&g.Source==source{return i}}
 return -1
}
func (s *layoutGuideState) groupMembers(source int,id layoutGuideGroupID)[]layoutGuideID{
 if s.groupIndex(source,id)<0{return nil}
 var ids []layoutGuideID
 for _,g:=range s.guides{if g.Source==source&&g.Group==id{ids=append(ids,g.ID)}}
 return ids
}
func (s *layoutGuideState) validateGroupMembers(source int,sel layoutGuideSelection,target layoutGuideGroupID)bool{
 if source<1||sel.source!=source||len(sel.ids)==0||s.locked{return false}
 for _,id:=range sel.ids{
  i:=s.find(id)
  if i<0{return false}
  g:=s.guides[i]
  if g.Source!=source||!s.editable(g)||(g.Group!=0&&g.Group!=target){return false}
 }
 return true
}
func (s *layoutGuideState) createGuideGroup(source int,sel layoutGuideSelection,name string)(layoutGuideGroupID,bool){
 name=strings.TrimSpace(name)
 if name==""||!s.validateGroupMembers(source,sel,0){return 0,false}
 // Two distinct lines are required to create a group; an existing group
 // may retain one line after individual deletion.
 unique:=map[layoutGuideID]bool{}
 for _,id:=range sel.ids{unique[id]=true}
 if len(unique)<2{return 0,false}
 next:=s.nextGroup
 for _,g:=range s.groups{next=max(next,g.ID)}
 if next==^layoutGuideGroupID(0){return 0,false}
 next++
 groups:=append(slices.Clone(s.groups),layoutGuideGroup{ID:next,Source:source,Name:name})
 guides:=slices.Clone(s.guides)
 for i,g:=range guides{if g.Source==source&&unique[g.ID]{guides[i].Group=next}}
 s.groups,s.guides,s.nextGroup=groups,guides,next
 return next,true
}
func (s *layoutGuideState) addToGuideGroup(source int,id layoutGuideGroupID,sel layoutGuideSelection)bool{
 i:=s.groupIndex(source,id)
 if i<0||s.groups[i].Locked||!s.validateGroupMembers(source,sel,id){return false}
 changed:=false
 for _,n:=range sel.ids{if s.guides[s.find(n)].Group!=id{changed=true}}
 if !changed{return false}
 guides:=slices.Clone(s.guides)
 for _,n:=range sel.ids{guides[s.find(n)].Group=id}
 s.guides=guides
 return true
}
func (s *layoutGuideState) renameGuideGroup(source int,id layoutGuideGroupID,name string)bool{
 i:=s.groupIndex(source,id)
 name=strings.TrimSpace(name)
 if i<0||name==""||s.groups[i].Name==name{return false}
 s.groups=slices.Clone(s.groups)
 s.groups[i].Name=name
 return true
}
func (s *layoutGuideState) setGuideGroupHidden(source int,id layoutGuideGroupID,hidden bool)bool{
 i:=s.groupIndex(source,id)
 if i<0||s.hidden||s.groups[i].Hidden==hidden{return false}
 s.groups=slices.Clone(s.groups)
 s.groups[i].Hidden=hidden
 return true
}
func (s *layoutGuideState) setGuideGroupLocked(source int,id layoutGuideGroupID,locked bool)bool{
 i:=s.groupIndex(source,id)
 if i<0||s.locked||s.groups[i].Locked==locked{return false}
 s.groups=slices.Clone(s.groups)
 s.groups[i].Locked=locked
 return true
}
func (s *layoutGuideState) setGuideGroupCollapsed(source int,id layoutGuideGroupID,collapsed bool)bool{
 i:=s.groupIndex(source,id)
 if i<0||s.groups[i].Collapsed==collapsed{return false}
 s.groups=slices.Clone(s.groups)
 s.groups[i].Collapsed=collapsed
 return true
}
func (s *layoutGuideState) applyGuideGroupColor(source int,id layoutGuideGroupID,color layoutGuideColor,confirmed bool)bool{
 ids:=s.groupMembers(source,id)
 return s.applySelectedGuideColor(layoutGuideSelection{source:source,ids:ids},source,color,confirmed)
}
func (s *layoutGuideState) guideGroupCanRemove(source int,id layoutGuideGroupID)bool{
 i:=s.groupIndex(source,id)
 if i<0||s.locked||s.groups[i].Locked{return false}
 for _,g:=range s.guides{if g.Source==source&&g.Group==id&&!s.editable(g){return false}}
 return true
}
func (s *layoutGuideState) ungroupGuides(source int,id layoutGuideGroupID)bool{
 if !s.guideGroupCanRemove(source,id){return false}
 guides:=slices.Clone(s.guides)
 for i,g:=range guides{if g.Source==source&&g.Group==id{guides[i].Group=0}}
 groups:=slices.DeleteFunc(slices.Clone(s.groups),func(g layoutGuideGroup)bool{return g.Source==source&&g.ID==id})
 s.guides,s.groups=guides,groups
 return true
}
func (s *layoutGuideState) deleteGuideGroup(source int,id layoutGuideGroupID)bool{
 if !s.guideGroupCanRemove(source,id){return false}
 guides:=slices.DeleteFunc(slices.Clone(s.guides),func(g layoutGuide)bool{return g.Source==source&&g.Group==id})
 groups:=slices.DeleteFunc(slices.Clone(s.groups),func(g layoutGuideGroup)bool{return g.Source==source&&g.ID==id})
 s.guides,s.groups=guides,groups
 return true
}
func (s *layoutGuideState) pruneEmptyGuideGroups(source int){
 if source<1{return}
 used:=map[layoutGuideGroupID]bool{}
 for _,g:=range s.guides{if g.Source==source&&g.Group!=0{used[g.Group]=true}}
 for _,g:=range s.groups{
  if g.Source==source&&!used[g.ID]{
   s.groups=slices.DeleteFunc(slices.Clone(s.groups),func(g layoutGuideGroup)bool{return g.Source==source&&!used[g.ID]})
   return
  }
 }
}

// Document-wide masks never rewrite individual guide or group flags.
func (s *layoutGuideState) setAllGuidesHidden(hidden bool)bool{
 if s.hidden==hidden{return false}
 s.hidden=hidden
 return true
}
func (s *layoutGuideState) setAllGuidesLocked(locked bool)bool{
 if s.locked==locked{return false}
 s.locked=locked
 return true
}
