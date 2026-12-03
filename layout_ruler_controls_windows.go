package main

import "unsafe"

const uiShowRulers uiMessage = "ui.zobrazit.pravitka.347191afbc"
const uiHideRulers uiMessage = "win32.LayoutHelp.HideRulers"

func rulerCaption(show bool) uiMessage {
 if show{return uiHideRulers}
 return uiShowRulers
}
func (v *documentView) rulersRequested() bool {
 tab:=v.rulerTab()
 return tab!=nil&&tab.rulerVisible
}
func (a *app) syncActiveRulers(){
 h:=a.layoutAids.rulers
 if h==0{return}
 show:=a.activeTab!=nil&&a.activeTab.rulerVisible
 a.setChecked(h,show)
 a.syncPropertyIconCaption(h,rulerCaption(show))
 a.bindUIHelp(h,uiMessage("win32.LayoutHelp.RulerDetail"))
 if a.view!=nil{setEnabled(h,a.view.ready()&&!a.busy)}
}
func (a *app) toggleReaderRulers(v *documentView){
 if v==nil||a.busy||!v.ready(){a.syncActiveRulers();return}
 v.setReaderRulers(!v.rulersRequested())
 a.syncActiveRulers()
}

func (a *app) rulerInput(msg *winMessage) bool {
 if msg.window!=a.window||msg.message!=0x0202||a.busy{return false}
 p:=point{int32(int16(msg.lParam)),int32(int16(msg.lParam>>16))}
 readers:=[]*documentView{a.view}
 if a.comparisonVisible(){readers=append(readers,a.comparison.view)}
 for _,v:=range readers{
  if v==nil||!v.rulerStrips.visible||!contains(nativeRulerRect(v.rulerStrips.corner),p.x,p.y){continue}
  tab:=v.rulerTab()
  if tab==nil||!v.ready(){return true}
  items:=make([]popupItem,0,5)
  for _,u:=range []layoutRulerUnit{rulerMillimetre,rulerCentimetre,rulerInch,rulerPoint}{
   items=append(items,popupItem{label:rulerUnitLabel(u),checked:tab.rulerUnit==u})
  }
  items=append(items,popupItem{label:a.uiText(uiHideRulers)})
  user32.NewProc("ClientToScreen").Call(a.window,uintptr(unsafe.Pointer(&p)))
  index:=a.trackPopupAt(p,140,items)
  if a.busy||v.rulerTab()!=tab||!v.ready(){return true}
  if index>=0&&index<4 {
   tab.rulerUnit=layoutRulerUnit(index)
   b:=v.readerArea
   v.invalidateOverlay(b)
  }else if index==4{v.setReaderRulers(false)}
  return true
 }
 return false
}
