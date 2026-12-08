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
// Read the tab preference, never the HWND check state. The header, panel
// and reader-local controls must agree even when a control is hidden.
func (a *app) activeRulersRequested() bool {
 return a.activeTab!=nil&&a.activeTab.rulerVisible
}

func (a *app) syncActiveRulers(){
 show:=a.activeRulersRequested()
 key:=rulerCaption(show)
 ready:=a.view!=nil&&a.view.ready()&&!a.busy
 if h:=a.layoutAids.rulers;h!=0{
  a.setChecked(h,show)
  a.syncPropertyIconCaption(h,key)
  a.bindUIHelp(h,uiMessage("win32.LayoutHelp.RulerDetail"))
  setEnabled(h,ready)
 }
 if h:=a.headerControl(idToggleLayoutRulers);h!=0{
  label:=a.uiText(key)
  if getText(h)!=label{
   setText(h,label)
   invalidate(h)
  }
  a.setTooltip(h,label)
  setEnabled(h,ready)
 }
}
func (a *app) toggleReaderRulers(v *documentView){
 if v==nil||a.busy||!v.ready(){a.syncActiveRulers();return}
 v.setReaderRulers(!v.rulersRequested())
 a.syncActiveRulers()
}

// Like the HTML aid button and native grid command, the single-reader
// command opens temporary layout aids without replacing the active tool.
// Do not overwrite an already active guide inspector or change dual roles.
func (a *app) toggleLayoutRulers(){
 if a.view==nil||a.busy||!a.view.ready()||a.activeTab==nil{a.syncActiveRulers();return}
 a.toggleReaderRulers(a.view)
 if a.comparisonVisible(){return}
 // Keep the temporary panel open when the same header button is clicked
 // again; the outside-click dispatcher compares this revision on release.
 if a.layoutAids.temporary{a.layoutAids.revision++;return}
 if a.detailsTab()!=idLayoutAids{
  a.layoutAids.temporary=true
  a.layoutAids.guideTemporary=false
  a.layoutAids.revision++
  a.layout()
 }
}

// Both reader roles and all tabs consume one application preference.
func (v *documentView) rulerMeasurementUnit()layoutRulerUnit{
 return v.app.measurementUnit.normalized()
}

// Changing units never resizes a reader or invalidates its cached PDF
// raster. Repaint the ruler surfaces and synchronize the guide list,
// even if neither reader currently shows its rulers.
func (a *app) setMeasurementUnit(unit measurementUnit){
 if unit.symbol()==""||a.measurementUnit==unit{return}
 a.measurementUnit=unit
 for _,v:=range []*documentView{a.view,a.comparison.view}{
  if v==nil{continue}
  if v.ready()&&v.layoutGridVisible(){v.invalidateCanvas()}
  if !v.rulerStrips.visible{continue}
  for _,b:=range []searchRect{v.rulerStrips.horizontal,v.rulerStrips.vertical,v.rulerStrips.corner}{
   v.invalidateOverlay(nativeRulerRect(b))
  }
 }
 a.syncGuidePanel()
 a.refreshLayoutGridMeasurementHelp()
}

// A ruler-menu choice commits the same preference file as Settings.
// Persist before publishing; a failed save leaves the UI unchanged.
func (a *app) commitMeasurementUnit(unit measurementUnit)bool{
 if unit.symbol()==""{return false}
 if unit==a.measurementUnit{return true}
 current:=interfacePreferences{Locale:a.uiLocale,Theme:a.uiTheme,MeasurementUnit:a.measurementUnit}
 next,err:=persistMeasurementPreference(current,unit,saveInterfacePreferences)
 if err!=nil{
  notice(a.window,a.uiText(uiLanguageSaveFailed)+"\n\n"+err.Error(),0x10)
  return false
 }
 a.setMeasurementUnit(next.MeasurementUnit)
 return true
}

func (a *app) rulerInput(msg *winMessage) bool {
 if msg.window!=a.window||(msg.message!=0x0202&&msg.message!=0x0205)||a.busy{return false}
 p:=point{int32(int16(msg.lParam)),int32(int16(msg.lParam>>16))}
 readers:=[]*documentView{a.view}
 if a.comparisonVisible(){readers=append(readers,a.comparison.view)}
 for _,v:=range readers{
  if v==nil||!v.rulerStrips.visible||!contains(nativeRulerRect(v.rulerStrips.corner),p.x,p.y){continue}
  tab:=v.rulerTab()
  if tab==nil||!v.ready(){return true}
  choices:=measurementUnitChoices()
  items:=make([]popupItem,0,len(choices)+1)
  for _,u:=range choices{
   items=append(items,popupItem{label:a.uiText(measurementUnitCaptionKey(u)),checked:a.measurementUnit.normalized()==u})
  }
  items=append(items,popupItem{label:a.uiText(uiHideRulers)})
  user32.NewProc("ClientToScreen").Call(a.window,uintptr(unsafe.Pointer(&p)))
  index:=a.trackPopupAt(p,235,items)
  if a.busy||v.rulerTab()!=tab||!v.ready(){return true}
  if u,ok:=measurementUnitAt(index);ok {
   a.commitMeasurementUnit(u)
  }else if index==len(choices){v.setReaderRulers(false)}
  return true
 }
 return false
}
