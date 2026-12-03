package main

import "slices"

// Panel actions use stable IDs scoped to the current source page.
// Hidden guides remain selectable in the panel, unlike canvas hits.
func (s *layoutGuideSelection) panelClick(state *layoutGuideState,source int,id layoutGuideID,ctrl bool) bool {
 i:=state.find(id)
 if i<0||source<1||state.guides[i].Source!=source{return false}
 if s.source!=source||!ctrl{s.source=source;s.ids=[]layoutGuideID{id};return true}
 for j,n:=range s.ids{if n==id{s.ids=append(slices.Clone(s.ids[:j]),s.ids[j+1:]...);return true}}
 s.ids=append(slices.Clone(s.ids),id)
 return true
}
func (s *layoutGuideSelection) reconcile(state *layoutGuideState,source int){
 if s.source!=source||source<1{s.clear();return}
 var ids []layoutGuideID
 for _,id:=range s.ids{if i:=state.find(id);i>=0&&state.guides[i].Source==source&&!slices.Contains(ids,id){ids=append(ids,id)}}
 s.ids=ids
 if len(ids)==0{s.clear()}
}
func (s *layoutGuideState) setGuideHidden(source int,id layoutGuideID,hidden bool) bool{
 i:=s.find(id)
 if i<0||s.guides[i].Source!=source||s.guides[i].Hidden==hidden{return false}
 s.guides=slices.Clone(s.guides)
 s.guides[i].Hidden=hidden
 return true
}
func (s *layoutGuideState) setGuideLocked(source int,id layoutGuideID,locked bool) bool{
 i:=s.find(id)
 if i<0||s.guides[i].Source!=source||s.guides[i].Locked==locked{return false}
 s.guides=slices.Clone(s.guides)
 s.guides[i].Locked=locked
 return true
}
func (s *layoutGuideState) deleteGuideSelection(sel layoutGuideSelection,source int) bool{
 if sel.source!=source||source<1||len(sel.ids)==0{return false}
 for _,id:=range sel.ids{
  i:=s.find(id)
  if i<0||s.guides[i].Source!=source||!s.editable(s.guides[i]){return false}
 }
 next:=slices.Clone(s.guides)
 s.guides=slices.DeleteFunc(next,func(g layoutGuide)bool{return g.Source==source&&slices.Contains(sel.ids,g.ID)})
 return true
}

// Color choices are staged by the picker; Apply calls one of these
// methods. A rejected or cancelled picker never changes state.
func (s *layoutGuideState) applyNewGuideColor(color layoutGuideColor,confirmed bool) bool{
 if !confirmed{return false}
 s.init()
 if s.defaultColor==color{return false}
 s.defaultColor=color
 return true
}
func (s *layoutGuideState) applySelectedGuideColor(sel layoutGuideSelection,source int,color layoutGuideColor,confirmed bool)bool{
 if !confirmed||sel.source!=source||source<1||len(sel.ids)==0{return false}
 changed:=false
 for _,id:=range sel.ids{
  i:=s.find(id)
  if i<0||s.guides[i].Source!=source{return false}
  changed=changed||s.guides[i].Color!=color
 }
 if !changed{return false}
 s.guides=slices.Clone(s.guides)
 for i,g:=range s.guides{if g.Source==source&&slices.Contains(sel.ids,g.ID){s.guides[i].Color=color}}
 return true
}
type layoutGuidePanelRow struct{
 guide layoutGuide
 selected,effectiveHidden,effectiveLocked bool
}
func planLayoutGuidePanel(state *layoutGuideState,sel layoutGuideSelection,source int)[]layoutGuidePanelRow{
 if state==nil||source<1{return nil}
 var rows []layoutGuidePanelRow
 for _,g:=range state.guides{
  if g.Source!=source{continue}
  rows=append(rows,layoutGuidePanelRow{g,sel.source==source&&slices.Contains(sel.ids,g.ID),!state.visible(g),!state.editable(g)})
 }
 return rows
}
