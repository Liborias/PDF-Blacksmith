package main

// Separate native children from the header popup; both dispatch the same
// approved file commands. Opening the subtree never commits an inline edit.
const idInlineFileFirst = 1840

func (a *app) buildInlineFileMenu() {
 for i,opt:=range fileOptions {
  h:=a.shellButton(opt.label,idInlineFileFirst+i,1,0x04000000)
  a.inlineFileButtons=append(a.inlineFileButtons,h)
  a.panelButtons[h]=true
  watchNavigationHover(h)
  showControl(h,false)
 }
}
func (a *app) toggleInlineFileMenu() {
 if a.busy || a.full || a.fileDialogActive {return}
 a.hideFileMenu(false)
 a.hideViewHover()
 a.inlineFileOpen=!a.inlineFileOpen
 if a.inlineFileOpen {a.inlineViewOpen=false}
 a.layout()
}
func (a *app) inlineFileCommand(id,notification int) bool {
 i:=id-idInlineFileFirst
 if i<0 || i>=len(a.inlineFileButtons) {return false}
 if notification==0 && a.inlineFileOpen && !a.full && a.toolsWidth>0 && a.fileOptionEnabled(fileOptions[i].id) {
  a.chooseFileMenuOptionFrom(fileOptions[i].id,toolExplicit)
 }
 return true
}
func (a *app) layoutInlineFileMenu(plan toolNavigationPlan,ids []int,visible bool) {
 d:=a.scale
 for i,h:=range a.inlineFileButtons {
  show:=false
  if visible && a.inlineFileOpen {
   for n,id:=range ids {
    if id==idInlineFileFirst+i && plan.rows[n].height>0 {
     row:=plan.rows[n]
     inset:=min(d(24),max(0,(a.toolsWidth-1)/2))
     place(h,inset,int(a.viewport.top)+row.top,max(1,a.toolsWidth-inset-d(10)),row.height)
     show=true
     break
    }
   }
  }
  setEnabled(h,a.view!=nil && a.fileOptionEnabled(fileOptions[i].id))
  showControl(h,show)
  invalidate(h)
 }
}
func (a *app) drawInlineFileButton(item *buttonDraw) bool {
 i:=int(item.controlID)-idInlineFileFirst
 if item.controlType!=4 || i<0 || i>=len(a.inlineFileButtons) || a.inlineFileButtons[i]!=item.handle {return false}
 opt:=fileOptions[i]
 selected:=a.tool==idFileTab && (opt.id==a.activeFileOption() || opt.id==idRecentFiles && a.mode==idFileDetails)
 style:=a.paintNavigation(item.dc,item.bounds,panelColor,item.state&4!=0,selected,a.navigationHot(item))
 d:=a.scale
 b:=item.bounds
 g:=toolLabelGeometry(int(b.right-b.left),int(b.bottom-b.top),d(14),d(5),d(6),d(4),d(12),d(1),false)
 if g.iconSize>0 {drawUIIcon(item.dc,opt.symbol,int(b.left)+g.iconX,int(b.top)+g.iconY,g.iconSize,style.ink,style.fill)}
 if g.textRight>g.textLeft {b.left+=int32(g.textLeft);b.right=item.bounds.left+int32(g.textRight);drawText(item.dc,a.uiText(opt.label),b,a.normalFont,style.ink,0x8000)}
 if item.state&16!=0 && item.state&4==0 {a.drawFocus(item.dc,item.bounds)}
 return true
}
