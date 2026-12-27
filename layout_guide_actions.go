package main

import ("math";"slices")

// Selection is a transient view property. Gesture previews never mutate
// guides; a single validated commit creates or moves the line.
type layoutGuideSelection struct {
 source int
 ids []layoutGuideID
}
func (s *layoutGuideSelection) clear(){s.source=0;s.ids=nil}
func (s *layoutGuideSelection) click(state *layoutGuideState,source int,id layoutGuideID,ctrl bool) bool{
 i:=state.find(id)
 if i<0||state.guides[i].Source!=source||!state.visible(state.guides[i]){return false}
 if s.source!=source||!ctrl{s.source=source;s.ids=[]layoutGuideID{id};return true}
 for j,n:=range s.ids{if n==id{s.ids=append(s.ids[:j:j],s.ids[j+1:]...);if len(s.ids)==0{s.clear()};return true}}
 s.ids=append(slices.Clone(s.ids),id);return true
}
type layoutGuideDrag struct {
 source int
 axis layoutGuideAxis
 original layoutGuide
 start textPoint
 threshold float64
 duplicate,create bool
 grabOffset float64
 crossed bool
}
func beginLayoutGuideDrag(state *layoutGuideState,id layoutGuideID,source int,point textPoint,threshold float64,ctrl bool)(layoutGuideDrag,bool){
 i:=state.find(id)
 if i<0||source<1||!rulerFinite(point[0])||!rulerFinite(point[1])||!rulerFinite(threshold)||threshold<=0{return layoutGuideDrag{},false}
 g:=state.guides[i]
 if g.Source!=source||!state.visible(g)||!state.editable(g){return layoutGuideDrag{},false}
 return layoutGuideDrag{source:source,axis:g.Axis,original:g,start:point,threshold:threshold,duplicate:ctrl},true
}
func beginLayoutGuideCreation(state *layoutGuideState,source int,p layoutRulerPage,strip layoutRulerAxis,point textPoint,threshold float64)(layoutGuideDrag,bool){
 axis,ok:=guideAxisFromRuler(p,strip)
 if !ok||state.locked||state.hidden||source<1||!rulerRectValid(p.bounds)||!rulerRectValid(p.box)||!rulerFinite(point[0])||!rulerFinite(point[1])||!rulerFinite(threshold)||threshold<=0{return layoutGuideDrag{},false}
 return layoutGuideDrag{source:source,axis:axis,start:point,threshold:threshold,create:true},true
}
func (d layoutGuideDrag) preview(state *layoutGuideState,source int,p layoutRulerPage,point textPoint)(layoutGuide,bool){
 if source!=d.source||source<1||state.locked||state.hidden||d.threshold<=0||(!d.crossed&&math.Hypot(point[0]-d.start[0],point[1]-d.start[1])<d.threshold){return layoutGuide{},false}
 coordinate,ok:=guideCoordinateAt(p,d.axis,point)
 if !ok{return layoutGuide{},false}
 coordinate+=d.grabOffset
 low,high:=p.box[int(d.axis)],p.box[int(d.axis)+2]
 if !rulerFinite(coordinate)||coordinate<low||coordinate>high{return layoutGuide{},false}
 if d.create{
  color:=state.defaultColor
  if !state.initialized{color=layoutGuideColor{0,139,182}}
  return layoutGuide{Source:source,Axis:d.axis,Coordinate:coordinate,Color:color},true
 }
 i:=state.find(d.original.ID)
 if i<0||state.guides[i]!=d.original||!state.editable(d.original)||!state.visible(d.original){return layoutGuide{},false}
 g:=d.original
 g.Coordinate=coordinate
 if d.duplicate{g.ID=0;g.Group=0}
 return g,true
}
func (d layoutGuideDrag) commit(state *layoutGuideState,source int,p layoutRulerPage,point textPoint)(layoutGuideID,bool){
 g,ok:=d.preview(state,source,p,point)
 if !ok{return 0,false}
 return d.commitPreview(state,source,g)
}
func (d layoutGuideDrag) commitPreview(state *layoutGuideState,source int,g layoutGuide)(layoutGuideID,bool){
 if d.create||d.duplicate{
  id,ok:=state.add(source,g.Axis,g.Coordinate)
  if !ok{return 0,false}
  state.guides[len(state.guides)-1].Color=g.Color
  return id,true
 }
 i:=state.find(g.ID)
 if i<0||g.Coordinate==d.original.Coordinate{return 0,false}
 state.guides=slices.Clone(state.guides)
 state.guides[i]=g
 return g.ID,true
}
// A valid move with unchanged coordinate still selects the line (e.g.
// motion along it or return to the starting position). Do not alter state
// or create an undoable edit for a no-op; Ctrl-drag still duplicates.
func (d layoutGuideDrag) finishSelection(state *layoutGuideState,source int,p layoutRulerPage,point textPoint)(layoutGuideID,bool){
 if g,ok:=d.preview(state,source,p,point);ok&&!d.create&&!d.duplicate&&g.Coordinate==d.original.Coordinate{return g.ID,true}
 return d.commit(state,source,p,point)
}
func (s *layoutGuideState) remove(id layoutGuideID)bool{
 i:=s.find(id)
 if i<0||!s.editable(s.guides[i]){return false}
 source:=s.guides[i].Source
 s.guides=append(s.guides[:i:i],s.guides[i+1:]...)
 s.pruneEmptyGuideGroups(source)
 return true
}

// Capture the raw coordinate under the pointer, not a pixel offset.
// A threshold once crossed remains crossed even if the pointer returns.
func (d *layoutGuideDrag) setGrabOffset(p layoutRulerPage) bool {
 if d.create{return true}
 q,ok:=guideCoordinateAt(p,d.axis,d.start)
 if !ok{return false}
 d.grabOffset=d.original.Coordinate-q
 return rulerFinite(d.grabOffset)
}
func (d *layoutGuideDrag) updateThreshold(point textPoint) {
 if rulerFinite(point[0])&&rulerFinite(point[1])&&math.Hypot(point[0]-d.start[0],point[1]-d.start[1])>=d.threshold{d.crossed=true}
}

// A context target pins the visible guide and its effective lock. Modal
// menu/color dialogs cannot silently retarget to another guide or revision.
type layoutGuideContext struct{
 original layoutGuide
 locked bool
}
func beginLayoutGuideContext(state *layoutGuideState,source int,id layoutGuideID)(layoutGuideContext,bool){
 if state==nil||source<1{return layoutGuideContext{},false}
 i:=state.find(id)
 if i<0{return layoutGuideContext{},false}
 g:=state.guides[i]
 if g.Source!=source||!state.visible(g){return layoutGuideContext{},false}
 return layoutGuideContext{g,!state.editable(g)},true
}
func (c layoutGuideContext) valid(state *layoutGuideState,source int)bool{
 if state==nil||source<1||c.original.ID==0||c.original.Source!=source{return false}
 i:=state.find(c.original.ID)
 return i>=0&&state.guides[i]==c.original&&state.visible(c.original)&&c.locked==!state.editable(c.original)
}
type guideContextAction uint8
const (
 guideContextColor guideContextAction=iota
 guideContextLock
 guideContextDelete
)
func (c layoutGuideContext) enabled(state *layoutGuideState,source int,action guideContextAction)bool{
 if !c.valid(state,source){return false}
 switch action{
 case guideContextColor:return true
 case guideContextLock:return !state.locked&&(!c.locked||c.original.Locked)
 case guideContextDelete:return !c.locked
 }
 return false
}
func (c layoutGuideContext) apply(state *layoutGuideState,sel *layoutGuideSelection,source int,action guideContextAction,color layoutGuideColor,confirmed bool)bool{
 if !confirmed||!c.enabled(state,source,action){return false}
 id:=c.original.ID
 switch action{
 case guideContextColor:
  return state.applySelectedGuideColor(layoutGuideSelection{source:source,ids:[]layoutGuideID{id}},source,color,true)
 case guideContextLock:
  return state.setGuideLocked(source,id,!c.original.Locked)
 case guideContextDelete:
  if !state.remove(id){return false}
  if sel!=nil&&sel.source==source{sel.reconcile(state,source)}
  return true
 }
 return false
}

// Pure placement and staged color for the four-cell contextual strip.
// Coordinates are client device pixels, clamped to the owning reader.
type guideContextStripBounds struct{left,top,right,bottom int}
func planGuideContextStrip(work guideContextStripBounds,x,y,cell,pad,gap int)(guideContextStripBounds,bool){
 if cell<=0||pad<0||gap<0{return guideContextStripBounds{},false}
 w,h:=4*cell+2*pad,cell+2*pad
 if work.right-work.left<w||work.bottom-work.top<h{return guideContextStripBounds{},false}
 left,top:=x+gap,y+gap
 if top+h>work.bottom{top=y-gap-h}
 left=max(work.left,min(left,work.right-w))
 top=max(work.top,min(top,work.bottom-h))
 return guideContextStripBounds{left,top,left+w,top+h},true
}
type guideContextColorStage struct{original,pending layoutGuideColor}
func (s *guideContextColorStage) choose(color layoutGuideColor,confirmed bool){
 if confirmed{s.pending=color}
}
func (s guideContextColorStage) changed()bool{return s.pending!=s.original}

// The panel may inspect a visible page that is not the centered page.
// Keep its source pinned until the reader's centered page changes.
type guideInspectorScope struct{source,anchor,generation int}
func (s guideInspectorScope) valid(source,anchor,generation int,sel layoutGuideSelection)bool{
 return s.source>0&&source==s.source&&anchor==s.anchor&&generation==s.generation&&sel.source==s.source&&len(sel.ids)>0
}

// Dismissal is evaluated at release before dispatch, and committed only
// after dispatch if the inspector revision is still the same.
type guideInspectorDismiss uint8
const (
 guideInspectorKeep guideInspectorDismiss=iota
 guideInspectorClear
 guideInspectorClose
)
func guideInspectorOutside(temporary,selected,canvasLeft,excluded bool)guideInspectorDismiss{
 if excluded{return guideInspectorKeep}
 if temporary{return guideInspectorClose}
 if selected&&canvasLeft{return guideInspectorClear}
 return guideInspectorKeep
}

// A guide selection owns an unmodified Delete on its canvas even when
// deletion is blocked. Never fall through to destructive PDF editing.
func deleteCanvasGuideSelection(state *layoutGuideState,sel *layoutGuideSelection,source int)(owned,changed bool){
 if state==nil||sel==nil||source<1||sel.source!=source||len(sel.ids)==0{return false,false}
 sel.reconcile(state,source)
 if len(sel.ids)==0{return true,false}
 if !state.deleteGuideSelection(*sel,source){return true,false}
 sel.reconcile(state,source)
 return true,true
}
// Restore caret by stable identity after list rebuild. A missing row
// (e.g. collapsed member) falls back to the nearest remaining index.
func guidePanelCaret(rows []layoutGuidePanelRow,id layoutGuideID,group layoutGuideGroupID,previous int)int{
 if len(rows)==0{return -1}
 if id!=0||group!=0{
  for i,r:=range rows{if r.guide.ID==id&&r.group.ID==group{return i}}
 }
 return max(0,min(previous,len(rows)-1))
}

// Keyboard traversal within the contextual strip skips disabled actions.
// No focus transfer to a hidden/disabled native button.
func nextGuideStripFocus(enabled [4]bool,index,step int)int{
 if step!=1&&step!=-1{return -1}
 if index<0||index>=len(enabled){if step>0{index=3}else{index=0}}
 for n:=1;n<=4;n++{i:=(index+n*step+4)%4;if enabled[i]{return i}}
 return -1
}


// An explicit Layout Aids tool is persistent, but a collapsed properties
// slot still needs a reversible reveal. Preview is safe only in an
// already allocated slot of the same preferred width.
func guideInspectorNeedsTemporary(explicit,baseVisible bool)bool{
 return !explicit||!baseVisible
}
func guideInspectorCanPreview(primary,visible,sameWidth,temporary,full,busy bool)bool{
 return primary&&visible&&sameWidth&&!temporary&&!full&&!busy
}

// Role exchange resets reader-local selection. Revalidate the exact
// source and visible IDs against the activated document, never a row
// index or screen coordinate from its former reader.
func restoreGuideCanvasSelection(state *layoutGuideState,previous layoutGuideSelection)layoutGuideSelection{
 var result layoutGuideSelection
 if previous.source<1{return result}
 for _,id:=range previous.ids{
  i:=state.find(id)
  if i<0||state.guides[i].Source!=previous.source||!state.visible(state.guides[i])||slices.Contains(result.ids,id){continue}
  result.source=previous.source
  result.ids=append(result.ids,id)
 }
 return result
}
