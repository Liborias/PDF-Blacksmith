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
 if i<0||s.hidden||s.guides[i].Source!=source||s.guides[i].Hidden==hidden{return false}
 s.guides=slices.Clone(s.guides)
 s.guides[i].Hidden=hidden
 return true
}
func (s *layoutGuideState) setGuideLocked(source int,id layoutGuideID,locked bool) bool{
 i:=s.find(id)
 if i<0||s.locked||s.guides[i].Source!=source||s.guides[i].Locked==locked{return false}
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
 globalHidden,globalLocked bool
 group layoutGuideGroup // nonzero ID only for a group header
 member,mixedSelection,mixedColor,canRemove bool
 color layoutGuideColor
}
func planLayoutGuidePanel(state *layoutGuideState,sel layoutGuideSelection,source int)[]layoutGuidePanelRow{
 if state==nil||source<1{return nil}
 var rows []layoutGuidePanelRow
 for _,g:=range state.guides{
  if g.Source!=source{continue}
  rows=append(rows,layoutGuidePanelRow{guide:g,selected:sel.source==source&&slices.Contains(sel.ids,g.ID),effectiveHidden:!state.visible(g),effectiveLocked:!state.editable(g),globalHidden:state.hidden,globalLocked:state.locked,color:g.Color})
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
 guideRowExpand
 guideRowColor
 guideRowPosition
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
 case guideRowEye:return !row.globalHidden&&(!row.effectiveHidden||row.guide.Hidden)
 case guideRowLock:return !row.globalLocked&&(!row.effectiveLocked||row.guide.Locked)
 case guideRowTrash:return !row.effectiveLocked
 case guideRowSelect,guideRowCheck:return true
 }
 return false
}
func applyGuideRowAction(state *layoutGuideState,sel *layoutGuideSelection,source int,id layoutGuideID,action guideRowAction,ctrl bool)bool{
 i:=state.find(id)
 if i<0||source<1||state.guides[i].Source!=source{return false}
 g:=state.guides[i]
 row:=layoutGuidePanelRow{guide:g,effectiveHidden:!state.visible(g),effectiveLocked:!state.editable(g),globalHidden:state.hidden,globalLocked:state.locked}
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

// Group headers and members have disjoint stable identities. Collapse
// affects this list only, not the guide selection or overlay.
func planLayoutGuideTree(state *layoutGuideState,sel layoutGuideSelection,source int)[]layoutGuidePanelRow{
 flat:=planLayoutGuidePanel(state,sel,source)
 if len(flat)==0{return nil}
 var result []layoutGuidePanelRow
 for _,g:=range state.groups{
  if g.Source!=source||g.ID==0{continue}
  header:=layoutGuidePanelRow{group:g,effectiveHidden:state.hidden||g.Hidden,effectiveLocked:state.locked||g.Locked,canRemove:state.guideGroupCanRemove(source,g.ID)}
  var members []layoutGuidePanelRow
  count:=0
  for _,row:=range flat{
   if row.guide.Group!=g.ID{continue}
   row.member=true
   if len(members)==0{header.color=row.guide.Color}else if header.color!=row.guide.Color{header.mixedColor=true}
   if row.selected{count++}
   members=append(members,row)
  }
  if len(members)==0{continue}
  header.selected=count==len(members)
  header.mixedSelection=count>0&&!header.selected
  result=append(result,header)
  if !g.Collapsed{result=append(result,members...)}
 }
 for _,row:=range flat{
  if _,ok:=state.group(row.guide.Group,source);!ok{result=append(result,row)}
 }
 return result
}
func guideTreeRowLayout(width,cell int,row layoutGuidePanelRow)(guideRowLayout,int){
 inset:=0
 if row.group.ID!=0||row.member{inset=cell}
 l:=planGuideRow(width-inset,cell)
 if !l.actions{return guideRowLayout{cell:cell,width:width},0}
 return l,inset
}
func guideTreeRowHit(width,cell,x int,row layoutGuidePanelRow)guideRowAction{
 if x<0||x>=width{return guideRowNone}
 l,inset:=guideTreeRowLayout(width,cell,row)
 if inset>0&&x<inset{
  if row.group.ID!=0{return guideRowExpand}
  return guideRowSelect
 }
 if l.actions&&x-inset>=l.cell&&x-inset<2*l.cell{return guideRowColor}
 if row.group.ID==0&&l.actions&&x-inset>=2*l.cell&&x-inset<l.width-3*l.cell{return guideRowPosition}
 return l.hit(x-inset)
}
func applyGuideGroupRowAction(state *layoutGuideState,sel *layoutGuideSelection,source int,id layoutGuideGroupID,action guideRowAction,ctrl bool)bool{
 g,ok:=state.group(id,source)
 if !ok{return false}
 switch action{
 case guideRowExpand:return state.setGuideGroupCollapsed(source,id,!g.Collapsed)
 case guideRowCheck,guideRowSelect:
  members:=state.groupMembers(source,id)
  if len(members)==0{return false}
  if action==guideRowSelect&&!ctrl{
   if sel.source==source&&slices.Equal(sel.ids,members){return false}
   sel.source,sel.ids=source,members
   return true
  }
  all:=sel.source==source
  for _,n:=range members{all=all&&slices.Contains(sel.ids,n)}
  return sel.selectGuideGroup(state,source,id,!all)
 case guideRowEye:
  if state.hidden{return false}
  return state.setGuideGroupHidden(source,id,!g.Hidden)
 case guideRowLock:return state.setGuideGroupLocked(source,id,!g.Locked)
 case guideRowTrash:
  if !state.deleteGuideGroup(source,id){return false}
  sel.reconcile(state,source)
  return true
 }
 return false
}

// Group toolbar actions are derived from the exact selected IDs, not
// a transient row index or a partially visible collapsed group.
type guideGroupToolbar struct{
 target layoutGuideGroupID
 create,rename,add,ungroup bool
}
func planGuideGroupToolbar(state *layoutGuideState,sel layoutGuideSelection,source int)guideGroupToolbar{
 var plan guideGroupToolbar
 if state==nil||source<1||sel.source!=source||len(sel.ids)==0{return plan}
 free,grouped:=0,0
 editable:=!state.locked
 seen:=map[layoutGuideID]bool{}
 for _,id:=range sel.ids{
  if seen[id]{continue}
  seen[id]=true
  i:=state.find(id)
  if i<0||state.guides[i].Source!=source{return guideGroupToolbar{}}
  g:=state.guides[i]
  editable=editable&&state.editable(g)
  if g.Group==0{free++;continue}
  if _,ok:=state.group(g.Group,source);!ok{return guideGroupToolbar{}}
  grouped++
  if plan.target!=0&&plan.target!=g.Group{return guideGroupToolbar{}}
  plan.target=g.Group
 }
 plan.create=editable&&grouped==0&&free>=2
 plan.rename=grouped>0&&free==0
 plan.add=editable&&grouped>0&&free>0
 plan.ungroup=editable&&grouped>0&&free==0
 return plan
}
// Detach only selected group members. Keep unselected members and their
// group state; prune the group only after its last member is removed.
func (s *layoutGuideState) detachSelectedGuides(source int,sel layoutGuideSelection)bool{
 plan:=planGuideGroupToolbar(s,sel,source)
 if !plan.ungroup{return false}
 guides:=slices.Clone(s.guides)
 for i,g:=range guides{
  if g.Source==source&&g.Group==plan.target&&slices.Contains(sel.ids,g.ID){guides[i].Group=0}
 }
 s.guides=guides
 s.pruneEmptyGuideGroups(source)
 return true
}
