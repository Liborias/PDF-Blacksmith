package main

// Stable subset of the existing View commands. The header retains its
// context-dependent navigation and zoom fallback entries.
const idInlineViewFirst = 1860
type inlineViewOption struct {label uiMessage; symbol string}
var inlineViewOptions=[]inlineViewOption{
 {uiPreview,"i-nav_view"},
 {uiPageByPage,"i-fit_page"},
 {uiContinuous,"i-nav_view"},
 {uiPageOverview,"i-nav_thumbnails"},
 {uiFitPage,"i-fit_page"},
 {uiFitWidth,"i-fit_width"},
 {uiActualSize,"i-zoom_1_1"},
 {uiCustomZoom,"i-zoom_in"},
 {uiLayoutAids,"i-toggle_guides"},
}
func (a *app) buildInlineViewMenu() {
 for i,opt:=range inlineViewOptions {
  h:=a.shellButton(opt.label,idInlineViewFirst+i,1,0x04000000)
  a.inlineViewButtons=append(a.inlineViewButtons,h)
  a.panelButtons[h]=true
  watchNavigationHover(h)
  showControl(h,false)
 }
}
func (a *app) toggleInlineViewMenu() {
 if a.busy || a.full || a.fileDialogActive {return}
 a.hideFileMenu(false)
 a.hideViewHover()
 a.inlineViewOpen=!a.inlineViewOpen
 if a.inlineViewOpen {a.inlineFileOpen=false}
 a.layout()
}
func (a *app) inlineViewCommand(id,notification int) bool {
 i:=id-idInlineViewFirst
 if i<0 || i>=len(a.inlineViewButtons) {return false}
 if notification!=0 || !a.inlineViewOpen || a.full || a.toolsWidth<=0 || a.busy || a.view==nil || i>0 && !a.view.ready() {return true}
 if a.saveInlineBeforeToolChange(func(){a.inlineViewCommand(id,notification)}) {return true}
 v:=a.view
 switch i {
 case 0: a.selectTool(idBrowseTab,toolExplicit)
 case 1: a.setHeaderFlow(false)
 case 2: a.setHeaderFlow(true)
 case 3: a.togglePageOverview()
 case 4: v.setZoomMode(readingZoomFitPage)
 case 5: v.setZoomMode(readingZoomFitWidth)
 case 6: v.setZoomMode(readingZoomActual)
 case 7: v.setZoomMode(readingZoomManual)
 case 8: a.selectTool(idLayoutAids,toolExplicit)
 }
 a.layout()
 return true
}
func (a *app) layoutInlineViewMenu(plan toolNavigationPlan,ids []int,visible bool) {
 d:=a.scale
 for i,h:=range a.inlineViewButtons {
  show:=false
  if visible && a.inlineViewOpen {
   for n,id:=range ids {
    if id==idInlineViewFirst+i && plan.rows[n].height>0 {
     row:=plan.rows[n]
     inset:=min(d(24),max(0,(a.toolsWidth-1)/2))
     place(h,inset,int(a.viewport.top)+row.top,max(1,a.toolsWidth-inset-d(10)),row.height)
     show=true
     break
    }
   }
  }
  setEnabled(h,!a.busy && a.view!=nil && (i==0 || a.view.ready()))
  showControl(h,show)
  invalidate(h)
 }
}
func (a *app) drawInlineViewButton(item *buttonDraw) bool {
 i:=int(item.controlID)-idInlineViewFirst
 if item.controlType!=4 || i<0 || i>=len(a.inlineViewButtons) || a.inlineViewButtons[i]!=item.handle {return false}
 opt:=inlineViewOptions[i]
 v:=a.view
 selected:=false
 if v!=nil && v.ready() {
  switch i {
  case 0:selected=a.tool==idBrowseTab && a.mode==idBrowseTab
  case 1:selected=!v.overview && !v.continuous
  case 2:selected=!v.overview && v.continuous
  case 3:selected=v.overview
  case 4:selected=!v.overview && v.fitMode==readingZoomFitPage
  case 5:selected=!v.overview && v.fitMode==readingZoomFitWidth
  case 6:selected=!v.overview && v.fitMode==readingZoomActual
  case 7:selected=!v.overview && v.fitMode==readingZoomManual
  case 8:selected=a.tool==idBrowseTab && a.mode==idLayoutAids
  }
 }
 style:=a.paintNavigation(item.dc,item.bounds,panelColor,item.state&4!=0,selected,a.navigationHot(item))
 d:=a.scale
 b:=item.bounds
 g:=toolLabelGeometry(int(b.right-b.left),int(b.bottom-b.top),d(14),d(5),d(6),d(4),d(12),d(1),false)
 if g.iconSize>0 {drawUIIcon(item.dc,opt.symbol,int(b.left)+g.iconX,int(b.top)+g.iconY,g.iconSize,style.ink,style.fill)}
 if g.textRight>g.textLeft {b.left+=int32(g.textLeft);b.right=item.bounds.left+int32(g.textRight);drawText(item.dc,a.uiText(opt.label),b,a.normalFont,style.ink,0x8000)}
 if item.state&16!=0 && item.state&4==0 {a.drawFocus(item.dc,item.bounds)}
 return true
}
