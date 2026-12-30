package main

// Native painter and user controls are now connected.
const nativeRulerPaintReady = true

func (v *documentView) rulerTab() *documentTab {
 if v.secondary {return v.app.comparison.tab}
 return v.app.activeTab
}

func (v *documentView) plannedRulerReservation() rulerStripLayout {
 a:=v.readerArea
 tab:=v.rulerTab()
 enabled:=!v.app.readOnly&&nativeRulerPaintReady&&tab!=nil&&tab.rulerVisible&&v.ready()
 return planRulerStrips(searchRect{float64(a.left),float64(a.top),float64(a.right),float64(a.bottom)},enabled,v.overview,float64(v.app.scale(rulerStripWidthDIP)),float64(v.app.scale(rulerStripHeightDIP)),float64(v.app.scale(64)))
}

func nativeRulerRect(b searchRect) rect {
 return rect{int32(b[0]),int32(b[1]),int32(b[2]),int32(b[3])}
}

func (v *documentView) rulerReservationChanged() bool {
 p:=v.plannedRulerReservation()
 return v.viewport!=nativeRulerRect(p.canvas)||v.rulerStrips!=p
}

func (v *documentView) applyRulerReservation() {
 p:=v.plannedRulerReservation()
 if p==v.rulerStrips&&v.viewport==nativeRulerRect(p.canvas){return}
 previous:=v.rulerStrips
 v.rulerStrips=p
 v.viewport=nativeRulerRect(p.canvas)
 // Invalidate the old strips as well as the new reader area when their
 // reservation changes. The existing canvas cache is resized normally.
 if previous.visible||p.visible {
  invalidate(v.app.window)
 }
}

// Internal toggle only; the user-facing action is added with the paint
// path. Preference follows the tab when the two reader roles swap.
func (v *documentView) setReaderRulers(show bool) {
 tab:=v.rulerTab()
 if tab==nil||!v.ready()||v.app.busy||tab.rulerVisible==show{return}
 tab.rulerVisible=show
 v.resize(v.readerArea)
 v.app.syncActiveRulers()
 v.app.updateComparisonNavigation()
}
