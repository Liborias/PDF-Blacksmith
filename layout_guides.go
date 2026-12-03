package main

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
 s.guides=append(s.guides,g)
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
