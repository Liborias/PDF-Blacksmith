package main

import (
 "fmt"
 "slices"
 "unsafe"
)

// This panel is created only when the complete guide feature is enabled.
// Reserve a separate command range, outside the existing native IDs.
const (
 idGuidePanelList = 19301 + iota
 idGuidePanelVisible
 idGuidePanelLock
 idGuidePanelDelete
 idGuidePanelDefaultColor
 idGuidePanelSelectedColor
)
type nativeGuidePanel struct {
 list,visible,lock,remove,defaultColor,selectedColor uintptr
 tab *documentTab
 source,generation int
 rows []layoutGuidePanelRow
}
func (a *app) buildGuidePanel(){
 if !nativeGuideOverlayReady||!nativeGuideInputReady{return}
 p:=&a.layoutAids.guides
 a.beginPropertySection(uiMessage("ui.pevna.voditka.a09360c8a6"),267,uiMessage("ui.barva.novych.voditek.neni.barvou.2ff60bf6c0"))
 p.list=a.add("LISTBOX","",idGuidePanelList,16,297,282,150,wsTabstop|0x0001|0x0800|0x00200000,0,a.normalFont)
 p.visible=a.uiButton(uiMessage("ui.zobrazit.voditko.2355cd5b52"),idGuidePanelVisible,16,453,136,0)
 p.lock=a.uiButton(uiMessage("ui.zamknout.voditko.15d1866047"),idGuidePanelLock,158,453,140,0)
 p.remove=a.uiButton(uiMessage("ui.smazat.voditko.9af96e1638"),idGuidePanelDelete,16,490,282,0)
 a.syncGuidePanel()
}
func (a *app) guidePanelSource()int{
 v:=a.view
 if v==nil||!v.ready()||v.page<0||v.page>=len(v.order){return 0}
 return v.order[v.page]
}
func (a *app) syncGuidePanel(){
 p:=&a.layoutAids.guides
 if p.list==0||a.view==nil{return}
 v:=a.view
 source:=a.guidePanelSource()
 v.guideSelection.reconcile(&v.guides,source)
 rows:=planLayoutGuidePanel(&v.guides,v.guideSelection,source)
 if p.tab!=a.activeTab||p.source!=source||p.generation!=v.generation||!slices.Equal(p.rows,rows){
  p.tab,p.source,p.generation,p.rows=a.activeTab,source,v.generation,rows
  sendMessage.Call(p.list,0x000b,0,0)
  top,_,_:=sendMessage.Call(p.list,0x018e,0,0)
  sendMessage.Call(p.list,0x0184,0,0)
  for i,row:=range rows{
   axis:="X";if row.guide.Axis==guidePDFY{axis="Y"}
   // Raw coordinates deliberately marked pt until the physical ruler
   // label adapter is connected; never present raw units as millimetres.
   label:=fmt.Sprintf("%s  %.3f  #%02X%02X%02X",axis,row.guide.Coordinate,row.guide.Color.R,row.guide.Color.G,row.guide.Color.B)
   sendMessage.Call(p.list,0x0180,0,uintptr(unsafe.Pointer(wideString(label))))
   if row.selected{sendMessage.Call(p.list,0x0185,1,uintptr(i))}
  }
  if top<uintptr(len(rows)){sendMessage.Call(p.list,0x0197,top,0)}
  sendMessage.Call(p.list,0x000b,1,0)
  invalidate(p.list)
 }
 ready:=source>0&&!a.busy&&a.activeTab!=nil
 setEnabled(p.list,ready)
 count:=len(v.guideSelection.ids)
 deletable:=count>0
 for _,id:=range v.guideSelection.ids{if i:=v.guides.find(id);i<0||!v.guides.editable(v.guides.guides[i]){deletable=false}}
 setEnabled(p.visible,ready&&count==1)
 setEnabled(p.lock,ready&&count==1)
 setEnabled(p.remove,ready&&deletable)
 if count==1{
  if i:=v.guides.find(v.guideSelection.ids[0]);i>=0{
   g:=v.guides.guides[i]
   vis:=uiMessage("ui.skryt.voditko.711cb45148");if g.Hidden{vis="ui.zobrazit.voditko.2355cd5b52"}
   lock:=uiMessage("ui.zamknout.voditko.15d1866047");if g.Locked{lock="ui.odemknout.voditko.4ef4cd09a1"}
   setText(p.visible,a.uiText(vis));setText(p.lock,a.uiText(lock))
  }
 }
}
func (a *app) guidePanelCommand(id,notification int)bool{
 if id<idGuidePanelList||id>idGuidePanelSelectedColor{return false}
 p:=&a.layoutAids.guides
 if p.list==0||a.busy||a.view==nil{return true}
 v:=a.view
 source:=a.guidePanelSource()
 if source<1||p.tab!=a.activeTab||p.source!=source||p.generation!=v.generation{a.syncGuidePanel();return true}
 if id==idGuidePanelList&&notification==1{
  var sel layoutGuideSelection
  for i,row:=range p.rows{
   checked,_,_:=sendMessage.Call(p.list,0x0187,uintptr(i),0)
   if checked==1{sel.panelClick(&v.guides,source,row.guide.ID,true)}
  }
  v.guideSelection=sel
 }else if notification==0{
  sel:=v.guideSelection
  switch id{
  case idGuidePanelDelete:
   v.guides.deleteGuideSelection(sel,source)
  case idGuidePanelVisible,idGuidePanelLock:
   if len(sel.ids)==1&&sel.source==source{
    if i:=v.guides.find(sel.ids[0]);i>=0{
     g:=v.guides.guides[i]
     if id==idGuidePanelVisible{v.guides.setGuideHidden(source,g.ID,!g.Hidden)}else{v.guides.setGuideLocked(source,g.ID,!g.Locked)}
    }
   }
  }
 }
 v.guideSelection.reconcile(&v.guides,source)
 v.invalidateOverlay(v.viewport)
 a.syncGuidePanel()
 return true
}
