package main

// Only confirmed, visible source pages are eligible for the overlay.
// Keep the same projected line for painting and future pointer hit tests.
type layoutGuideVisiblePage struct {
 source int
 page layoutRulerPage
}
type layoutGuideOverlayLine struct {
 line layoutGuideLine
 color layoutGuideColor
 selected,locked bool
}
func planLayoutGuideOverlay(state *layoutGuideState,selection layoutGuideSelection,pages []layoutGuideVisiblePage,canvas searchRect) []layoutGuideOverlayLine {
 if state==nil||state.hidden||!rulerRectValid(canvas){return nil}
 var result []layoutGuideOverlayLine
 for _,p:=range pages{
  if p.source<1{continue}
  for _,g:=range state.guides{
   if g.Source!=p.source||!state.visible(g){continue}
   line,ok:=projectLayoutGuide(g,p.page,canvas)
   if !ok{continue}
   selected:=false
   if selection.source==g.Source{
    for _,id:=range selection.ids{if id==g.ID{selected=true;break}}
   }
   result=append(result,layoutGuideOverlayLine{line,g.Color,selected,!state.editable(g)})
  }
 }
 return result
}
