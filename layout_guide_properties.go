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
 s.pruneEmptyGuideGroups(source)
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

// Shared device-pixel layout for painting and hit-testing.
type guideRowAction uint8
const (
 guideRowNone guideRowAction=iota
 guideRowSelect
 guideRowCheck
 guideRowEye
 guideRowLock
 guideRowTrash
)
type guideRowLayout struct{cell,width int;actions bool}
func planGuideRow(width,cell int)guideRowLayout{
 return guideRowLayout{cell,width,cell>0&&width>=7*cell}
}
func (l guideRowLayout) hit(x int)guideRowAction{
 if x<0||x>=l.width||l.cell<=0{return guideRowNone}
 if !l.actions{return guideRowSelect}
 if x<l.cell{return guideRowCheck}
 if x>=l.width-l.cell{return guideRowTrash}
 if x>=l.width-2*l.cell{return guideRowLock}
 if x>=l.width-3*l.cell{return guideRowEye}
 return guideRowSelect
}
func (l guideRowLayout) left(action guideRowAction)int{
 switch action{
 case guideRowCheck:return 0
 case guideRowEye:return l.width-3*l.cell
 case guideRowLock:return l.width-2*l.cell
 case guideRowTrash:return l.width-l.cell
 }
 return -1
}
func guideRowActionEnabled(row layoutGuidePanelRow,action guideRowAction)bool{
 switch action{
 case guideRowEye:return !row.effectiveHidden||row.guide.Hidden
 case guideRowLock:return !row.effectiveLocked||row.guide.Locked
 case guideRowTrash:return !row.effectiveLocked
 case guideRowSelect,guideRowCheck:return true
 }
 return false
}
func applyGuideRowAction(state *layoutGuideState,sel *layoutGuideSelection,source int,id layoutGuideID,action guideRowAction,ctrl bool)bool{
 i:=state.find(id)
 if i<0||source<1||state.guides[i].Source!=source{return false}
 g:=state.guides[i]
 row:=layoutGuidePanelRow{guide:g,effectiveHidden:!state.visible(g),effectiveLocked:!state.editable(g)}
 if !guideRowActionEnabled(row,action){return false}
 switch action{
 case guideRowSelect,guideRowCheck:return sel.panelClick(state,source,id,ctrl||action==guideRowCheck)
 case guideRowEye:return state.setGuideHidden(source,id,!g.Hidden)
 case guideRowLock:return state.setGuideLocked(source,id,!g.Locked)
 case guideRowTrash:
  target:=layoutGuideSelection{source:source,ids:[]layoutGuideID{id}}
  if !state.deleteGuideSelection(target,source){return false}
  sel.reconcile(state,source)
  return true
 }
 return false
}

// Group checkbox preserves unrelated selection, including hidden lines.
// Collapsing the row list has no effect on selected members or overlay.
func (s *layoutGuideSelection) selectGuideGroup(state *layoutGuideState,source int,id layoutGuideGroupID,selected bool)bool{
 members:=state.groupMembers(source,id)
 if len(members)==0{return false}
 if s.source!=source{
  if !selected{return false}
  s.source,s.ids=source,nil
 }
 s.reconcile(state,source)
 if selected&&s.source!=source{s.source=source}
 next:=slices.Clone(s.ids)
 if selected{
  for _,n:=range members{if !slices.Contains(next,n){next=append(next,n)}}
 }else{next=slices.DeleteFunc(next,func(n layoutGuideID)bool{return slices.Contains(members,n)})}
 if slices.Equal(next,s.ids){return false}
 s.ids=next
 if len(next)==0{s.clear()}
 return true
}
