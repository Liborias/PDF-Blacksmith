package main

import (
 "fmt"
 "runtime"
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
 idGuidePanelCreateGroup
 idGuidePanelRenameGroup
 idGuidePanelAddGroup
 idGuidePanelUngroup
 idGuidePanelGlobalVisible
 idGuidePanelGlobalLock
)
type nativeGuidePanel struct {
 position guidePositionEdit
 editHandle uintptr
 list,visible,lock,remove,defaultColor,selectedColor uintptr
 globalVisible,globalLock uintptr
 groupName,createGroup,renameGroup,addGroup,ungroup uintptr
 nameTarget layoutGuideGroupID
 nameSelection []layoutGuideID
 tab *documentTab
 source,generation int
 rows []layoutGuidePanelRow
 labels []string
 hoverLabel string
 pressedID layoutGuideID
 pressedGroup layoutGuideGroupID
 pressedAction guideRowAction
 pressedCtrl bool
}
func (a *app) buildGuidePanel(){
 if !nativeGuideOverlayReady||!nativeGuideInputReady{return}
 p:=&a.layoutAids.guides
 a.beginPropertySection(uiMessage("ui.pevna.voditka.a09360c8a6"),783,uiMessage("ui.barva.novych.voditek.neni.barvou.2ff60bf6c0"))
 p.globalVisible=a.uiButton(uiMessage("ui.zobrazit.pevna.voditka.75b7ca3b9e"),idGuidePanelGlobalVisible,16,813,282,0)
 p.globalLock=a.uiButton(uiMessage("ui.uzamknout.voditka.a493524767"),idGuidePanelGlobalLock,16,850,282,0)
 a.setTooltip(p.globalVisible,a.uiText(uiMessage("win32.GuideGlobal.VisibilityHelp")))
 a.setTooltip(p.globalLock,a.uiText(uiMessage("win32.GuideGlobal.LockHelp")))
 p.list=a.add("LISTBOX","",idGuidePanelList,16,887,282,150,wsTabstop|0x0001|0x0010|0x0040|0x0800|0x00200000,0,a.normalFont)
 p.visible=a.uiButton(uiMessage("ui.zobrazit.voditko.2355cd5b52"),idGuidePanelVisible,16,1043,136,0)
 p.lock=a.uiButton(uiMessage("ui.zamknout.voditko.15d1866047"),idGuidePanelLock,158,1043,140,0)
 p.remove=a.uiButton(uiMessage("ui.smazat.voditko.9af96e1638"),idGuidePanelDelete,16,1080,282,0)
 sendMessage.Call(p.list,0x01a0,0,uintptr(a.scale(26))) // LB_SETITEMHEIGHT
 p.defaultColor=a.uiButton(uiMessage("ui.barva.novych.voditek.2ab7a7e883"),idGuidePanelDefaultColor,16,1117,282,0)
 p.selectedColor=a.uiButton(uiMessage("ui.barva.oznacenych.4fbc00935b"),idGuidePanelSelectedColor,16,1154,282,0)
 a.label(a.uiText(uiMessage("win32.GuideGroup.Name")),16,1194,282,true)
 p.groupName=a.edit(16,1219,282,false)
 sendMessage.Call(p.groupName,0x00c5,120,0) // EM_SETLIMITTEXT
 p.createGroup=a.uiButton(uiMessage("ui.seskupit.oznacena.fe068747ed"),idGuidePanelCreateGroup,16,1254,282,0)
 p.renameGroup=a.uiButton(uiMessage("win32.GuideGroup.Rename"),idGuidePanelRenameGroup,16,1291,282,0)
 p.addGroup=a.uiButton(uiMessage("win32.GuideGroup.AddSelected"),idGuidePanelAddGroup,16,1328,282,0)
 p.ungroup=a.uiButton(uiMessage("ui.oddelit.ze.skupiny.4ec538e9e9"),idGuidePanelUngroup,16,1365,282,0)
 a.setTooltip(p.groupName,a.uiText(uiMessage("win32.GuideGroup.NameHelp")))
 a.setTooltip(p.addGroup,a.uiText(uiMessage("win32.GuideGroup.AddHelp")))
 a.setTooltip(p.list,a.uiText(uiMessage("ui.kliknuti.na.radek.vybira.jedno.v.b7d819557d")))
 a.syncGuidePanel()
}
func (a *app) guidePanelSource()int{
 v:=a.view
 if v==nil||!v.ready()||v.page<0||v.page>=len(v.order){return 0}
 if a.guideInspectorValid(){return a.layoutAids.guideScope.source}
 return v.order[v.page]
}
func (a *app) syncGuidePanel(){
 p:=&a.layoutAids.guides
 if p.list==0||a.view==nil{return}
 v:=a.view
 source:=a.guidePanelSource()
 v.guideSelection.reconcile(&v.guides,source)
 rows:=planLayoutGuideTree(&v.guides,v.guideSelection,source)
 labels:=make([]string,len(rows))
 var page layoutRulerPage
 var geometryOK bool
 if source>0&&source<=len(v.sizes){
  index:=slices.Index(v.order,source)
  if index>=0{page,geometryOK=readerLayoutRulerPage(v.geometry,v.order,v.rotations,index,v.box(),searchRect{0,0,1,1},v.pageDimensions(source,v.box()))}
 }
 for i,row:=range rows{
  labels[i]=guidePanelRowLabel(row,page,geometryOK,a.measurementUnit,a.uiLocale==uiCzech)
 }
 if p.tab!=a.activeTab||p.source!=source||p.generation!=v.generation||!slices.Equal(p.rows,rows)||!slices.Equal(p.labels,labels){
  if p.tab!=a.activeTab||p.source!=source||p.generation!=v.generation{p.pressedID=0;p.pressedGroup=0;p.nameSelection=nil;p.nameTarget=0;setText(p.groupName,"")}
  a.closeGuidePosition(false,false)
  a.clearGuideRowTooltip()
  sameContext:=p.tab==a.activeTab&&p.source==source&&p.generation==v.generation
  caret,_,_:=sendMessage.Call(p.list,0x019f,0,0)
  previous:=0
  var caretID layoutGuideID;var caretGroup layoutGuideGroupID
  if sameContext&&caret<uintptr(len(p.rows)){previous=int(caret);caretID=p.rows[caret].guide.ID;caretGroup=p.rows[caret].group.ID}
  p.tab,p.source,p.generation,p.rows,p.labels=a.activeTab,source,v.generation,rows,labels
  sendMessage.Call(p.list,0x000b,0,0)
  top,_,_:=sendMessage.Call(p.list,0x018e,0,0)
  sendMessage.Call(p.list,0x0184,0,0)
  for i,row:=range rows{
   label:=labels[i]
   if row.group.ID==0{label=fmt.Sprintf("%s  #%02X%02X%02X",label,row.guide.Color.R,row.guide.Color.G,row.guide.Color.B)}
   sendMessage.Call(p.list,0x0180,0,uintptr(unsafe.Pointer(wideString(label))))
   if row.selected{sendMessage.Call(p.list,0x0185,1,uintptr(i))}
  }
  if !sameContext{top=0}
  if index:=guidePanelCaret(rows,caretID,caretGroup,previous);index>=0{sendMessage.Call(p.list,0x019e,uintptr(index),0)}
  if top<uintptr(len(rows)){sendMessage.Call(p.list,0x0197,top,0)}
  sendMessage.Call(p.list,0x000b,1,0)
  invalidate(p.list)
 }
 ready:=source>0&&!a.busy&&a.activeTab!=nil
 setEnabled(p.list,ready)
 setEnabled(p.globalVisible,ready);setEnabled(p.globalLock,ready)
 invalidate(p.globalVisible);invalidate(p.globalLock)
 count:=len(v.guideSelection.ids)
 deletable:=count>0
 for _,id:=range v.guideSelection.ids{if i:=v.guides.find(id);i<0||!v.guides.editable(v.guides.guides[i]){deletable=false}}
 setEnabled(p.visible,false)
 setEnabled(p.lock,false)
 setEnabled(p.remove,ready&&deletable)
 setEnabled(p.defaultColor,ready)
 setEnabled(p.selectedColor,ready&&count>0)
 a.syncGuideGroupToolbar(ready)
 invalidate(p.defaultColor)
 invalidate(p.selectedColor)
 if count==1{
  if i:=v.guides.find(v.guideSelection.ids[0]);i>=0{
   g:=v.guides.guides[i]
   row:=layoutGuidePanelRow{guide:g,effectiveHidden:!v.guides.visible(g),effectiveLocked:!v.guides.editable(g),globalHidden:v.guides.hidden,globalLocked:v.guides.locked}
   setEnabled(p.visible,ready&&guideRowActionEnabled(row,guideRowEye));setEnabled(p.lock,ready&&guideRowActionEnabled(row,guideRowLock))
   vis:=uiMessage("ui.skryt.voditko.711cb45148");if g.Hidden{vis="ui.zobrazit.voditko.2355cd5b52"}
   lock:=uiMessage("ui.zamknout.voditko.15d1866047");if g.Locked{lock="ui.odemknout.voditko.4ef4cd09a1"}
   setText(p.visible,a.uiText(vis));setText(p.lock,a.uiText(lock))
  }
 }
}
func (a *app) guidePanelCommand(id,notification int)bool{
 if id<idGuidePanelList||id>idGuidePanelGlobalLock{return false}
 p:=&a.layoutAids.guides
 if p.list==0||a.busy||a.view==nil{return true}
 v:=a.view
 source:=a.guidePanelSource()
 if source<1||p.tab!=a.activeTab||p.source!=source||p.generation!=v.generation{a.syncGuidePanel();return true}
 if id==idGuidePanelGlobalVisible||id==idGuidePanelGlobalLock{
  if notification!=0{return true}
  if id==idGuidePanelGlobalVisible{a.toggleReaderGuides(v);return true}
  a.cancelNativeGuide()
  a.hideGuideContextStrip(false)
  v.guides.setAllGuidesLocked(!v.guides.locked)
  v.invalidateOverlay(v.viewport)
  a.syncGuidePanel()
  return true
 }
 if id==idGuidePanelList&&notification==1{
  // A collapsed group may contain selected invisible rows. Use the
  // caret's stable identity, not a reconstruction from visible rows.
  index,_,_:=sendMessage.Call(p.list,0x019f,0,0)
  if index<uintptr(len(p.rows)){
   row:=p.rows[index]
   ctrl:=keyDown(0x11)
   if row.group.ID!=0{applyGuideGroupRowAction(&v.guides,&v.guideSelection,source,row.group.ID,guideRowSelect,ctrl)
   }else{applyGuideRowAction(&v.guides,&v.guideSelection,source,row.guide.ID,guideRowSelect,ctrl)}
  }
  p.labels=nil
 }else if notification==0{
  sel:=v.guideSelection
  switch id{
  case idGuidePanelCreateGroup,idGuidePanelRenameGroup,idGuidePanelAddGroup,idGuidePanelUngroup:
   a.applyGuideGroupToolbar(id)
  case idGuidePanelDefaultColor,idGuidePanelSelectedColor:
   tab,generation:=a.activeTab,v.generation
   a.chooseGuidePanelColor(id==idGuidePanelSelectedColor)
   // The modal dialog may have changed the active view. Never use stale v below.
   a.syncGuidePanel()
   if a.view==v&&a.activeTab==tab&&v.generation==generation&&a.guidePanelSource()==source{v.invalidateOverlay(v.viewport)}
   return true
  case idGuidePanelDelete:
   v.guides.deleteGuideSelection(sel,source)
  case idGuidePanelVisible,idGuidePanelLock:
   if len(sel.ids)==1&&sel.source==source{
    if i:=v.guides.find(sel.ids[0]);i>=0{
     g:=v.guides.guides[i]
     action:=guideRowLock;if id==idGuidePanelVisible{action=guideRowEye}
     applyGuideRowAction(&v.guides,&v.guideSelection,source,g.ID,action,false)
    }
   }
  }
 }
 v.guideSelection.reconcile(&v.guides,source)
 a.guideSelectionChanged(v)
 return true
}

// Modal color selection stages RGB until OK; cancel and errors do not mutate.
type guideChooseColor struct {
 size uint32
 owner,instance uintptr
 rgb uint32
 custom *[16]uint32
 flags uint32
 data,hook,template uintptr
}
func guideColorDialog(owner uintptr, initial layoutGuideColor)(layoutGuideColor,bool){
 var custom [16]uint32
 for i:=range custom{custom[i]=0x00ffffff}
 d:=guideChooseColor{owner:owner,rgb:uint32(initial.R)|uint32(initial.G)<<8|uint32(initial.B)<<16,custom:&custom,flags:3}
 d.size=uint32(unsafe.Sizeof(d))
 result,_,_:=comdlg32.NewProc("ChooseColorW").Call(uintptr(unsafe.Pointer(&d)))
 runtime.KeepAlive(&custom)
 runtime.KeepAlive(&d)
 if result==0{return initial,false}
 return layoutGuideColor{uint8(d.rgb),uint8(d.rgb>>8),uint8(d.rgb>>16)},true
}
func guidePanelColor(state layoutGuideState,sel layoutGuideSelection,source int,selected bool)(layoutGuideColor,bool){
 state.init() // copy, no document mutation
 if !selected{return state.defaultColor,true}
 if source<1||sel.source!=source||len(sel.ids)==0{return state.defaultColor,false}
 var color layoutGuideColor
 for n,id:=range sel.ids{
  i:=state.find(id)
  if i<0||state.guides[i].Source!=source{return state.defaultColor,false}
  if n==0{color=state.guides[i].Color}else if color!=state.guides[i].Color{return state.defaultColor,false}
 }
 return color,true
}
func (a *app) chooseGuidePanelColor(selected bool){
 v,tab,source:=a.view,a.activeTab,a.guidePanelSource()
 if v==nil||tab==nil||source<1||a.busy{return}
 generation:=v.generation
 sel:=v.guideSelection
 sel.ids=slices.Clone(sel.ids)
 if selected&&(sel.source!=source||len(sel.ids)==0){return}
 initial,_:=guidePanelColor(v.guides,sel,source,selected)
 color,ok:=guideColorDialog(a.window,initial)
 if !ok||a.busy||a.view!=v||a.activeTab!=tab||v.generation!=generation||a.guidePanelSource()!=source{return}
 if selected{
  if v.guideSelection.source!=sel.source||!slices.Equal(v.guideSelection.ids,sel.ids){return}
  v.guides.applySelectedGuideColor(sel,source,color,true)
 }else{v.guides.applyNewGuideColor(color,true)}
}
func (a *app) drawGuidePanel(item *buttonDraw)bool{
 p:=&a.layoutAids.guides
 if item.handle==0{return false}
 if item.controlType==4&&(item.handle==p.globalVisible||item.handle==p.globalLock){return a.drawGuideGlobalOption(item)}
 list:=item.controlType==2&&item.handle==p.list
 button:=item.controlType==4&&(item.handle==p.defaultColor||item.handle==p.selectedColor)
 if !list&&!button{return false}
 b:=item.bounds
 disabled:=item.state&4!=0
 style:=uiColors.navigation(panelColor,disabled,list&&item.state&1!=0,button&&!disabled&&a.navigationHot(item))
 fillColor(item.dc,b,style.fill)
 label:=""
 var color layoutGuideColor
 valid:=false
 if list{
  i:=int(item.itemID)
  if i>=0&&i<len(p.rows)&&i<len(p.labels){
   color,valid=p.rows[i].color,!p.rows[i].mixedColor
   label=p.labels[i]
   if a.paintGuideRowActions(item,p.rows[i],style.fill,style.ink){return true}
  }
 }else{
  label=getText(item.handle)
  if a.view!=nil{color,valid=guidePanelColor(a.view.guides,a.view.guideSelection,a.guidePanelSource(),item.handle==p.selectedColor)}
 }
 edge:=int32(a.scale(16))
 swatch:=rect{b.left+int32(a.scale(6)),b.top+(b.bottom-b.top-edge)/2,b.left+int32(a.scale(6))+edge,b.top+(b.bottom-b.top-edge)/2+edge}
 if swatch.right<=b.right&&swatch.bottom<=b.bottom&&swatch.top>=b.top{
  fillColor(item.dc,swatch,divider)
  inset:=rect{swatch.left+1,swatch.top+1,swatch.right-1,swatch.bottom-1}
  if valid{fillColor(item.dc,inset,paletteColor{color.R,color.G,color.B})}else{fillColor(item.dc,inset,inputColor);drawText(item.dc,"–",inset,a.normalFont,mutedColor,1)}
 }
 labelBounds:=rect{b.left+int32(a.scale(28)),b.top,b.right-int32(a.scale(4)),b.bottom}
 if labelBounds.right>labelBounds.left{drawText(item.dc,label,labelBounds,a.normalFont,style.ink,0x8000)}
 if item.state&16!=0{a.drawFocus(item.dc,b)}
 return true
}

func (a *app) paintGuideRowActions(item *buttonDraw,row layoutGuidePanelRow,background,ink paletteColor)bool{
 b:=item.bounds
 l,inset:=guideTreeRowLayout(int(b.right-b.left),a.scale(24),row)
 size:=a.scale(16)
 if !l.actions||size<=0||int(b.bottom-b.top)<size{return false}
 y:=int(b.top+b.bottom)/2-size/2
 x:=int(b.left)+inset
 if row.group.ID!=0&&inset>0{drawTreeChevron(item.dc,b.left+int32(inset/2),(b.top+b.bottom)/2,a.scale(4),a.scale(2),ink,row.group.Collapsed)}
 check:=rect{int32(x+(l.cell-size)/2),int32(y),int32(x+(l.cell+size)/2),int32(y+size)}
 rounded(item.dc,check,a.scale(3),inputColor,divider)
 if row.selected{drawCheck(item.dc,check,selectionColor)}else if row.mixedSelection{mid:=(check.top+check.bottom)/2;fillColor(item.dc,rect{check.left+3,mid,check.right-3,mid+int32(max(1,a.scale(2)))},selectionColor)}
 swatch:=rect{int32(x+l.cell+(l.cell-size)/2),int32(y),int32(x+l.cell+(l.cell+size)/2),int32(y+size)}
 fillColor(item.dc,swatch,divider)
 interior:=rect{swatch.left+1,swatch.top+1,swatch.right-1,swatch.bottom-1}
 if row.mixedColor{fillColor(item.dc,interior,inputColor);drawText(item.dc,"–",interior,a.normalFont,mutedColor,1)}else{fillColor(item.dc,interior,paletteColor{row.color.R,row.color.G,row.color.B})}
 eye,lock:="i-guide_eye","i-guide_unlock"
 if row.effectiveHidden{eye="i-guide_eye_off"}
 if row.effectiveLocked{lock="i-guide_lock"}
 for _,entry:=range []struct{action guideRowAction;symbol string}{{guideRowEye,eye},{guideRowLock,lock},{guideRowTrash,"i-guide_trash"}}{
  color:=ink
  enabled:=guideRowActionEnabled(row,entry.action)
  if row.group.ID!=0{enabled=entry.action!=guideRowTrash||row.canRemove;if a.view!=nil{if entry.action==guideRowEye&&a.view.guides.hidden||entry.action==guideRowLock&&a.view.guides.locked{enabled=false}}}
  if !enabled||item.state&4!=0{color=disabledColor}
  drawUIIcon(item.dc,entry.symbol,x+l.left(entry.action)+(l.cell-size)/2,y,size,color,background)
 }
 label:=a.layoutAids.guides.labels[int(item.itemID)]
 textBounds:=rect{int32(x+2*l.cell),b.top,b.right-int32(3*l.cell),b.bottom}
 font:=a.normalFont;if row.group.ID!=0{font=a.labelFont}
 if textBounds.right>textBounds.left{drawText(item.dc,label,textBounds,font,ink,0x8000)}
 if item.state&16!=0{a.drawFocus(item.dc,b)}
 return true
}
func (a *app) clearGuideRowTooltip(){
 p:=&a.layoutAids.guides
 if p.list==0||p.hoverLabel==""{return}
 p.hoverLabel=""
 if a.tooltip!=0{sendMessage.Call(a.tooltip,0x0400+28,0,0)}
 a.setTooltip(p.list,a.uiText(uiMessage("ui.kliknuti.na.radek.vybira.jedno.v.b7d819557d")))
}
func (a *app) guidePanelRowAt(location uintptr)(layoutGuidePanelRow,guideRowAction,bool){
 p:=&a.layoutAids.guides
 if p.list==0||a.view==nil||a.busy||a.full||a.fileDialogActive||p.tab!=a.activeTab||p.source<1||p.source!=a.guidePanelSource()||p.generation!=a.view.generation{return layoutGuidePanelRow{},guideRowNone,false}
 visible,_,_:=user32.NewProc("IsWindowVisible").Call(p.list)
 if visible==0{return layoutGuidePanelRow{},guideRowNone,false}
 pos:=point{int32(int16(location)),int32(int16(location>>16))}
 var client,bounds rect
 ok,_,_:=getClientRect.Call(p.list,uintptr(unsafe.Pointer(&client)))
 if ok==0||!contains(client,pos.x,pos.y){return layoutGuidePanelRow{},guideRowNone,false}
 index,_,_:=sendMessage.Call(p.list,0x01a9,0,location)
 if index>>16!=0||index>=uintptr(len(p.rows)){return layoutGuidePanelRow{},guideRowNone,false}
 result,_,_:=sendMessage.Call(p.list,0x0198,index,uintptr(unsafe.Pointer(&bounds)))
 if int32(result)<0||!contains(bounds,pos.x,pos.y){return layoutGuidePanelRow{},guideRowNone,false}
 row:=p.rows[index]
 action:=guideTreeRowHit(int(bounds.right-bounds.left),a.scale(24),int(pos.x-bounds.left),row)
 if int(bounds.bottom-bounds.top)<a.scale(16){action=guideRowSelect}
 return p.rows[index],action,action!=guideRowNone
}
func (a *app) guidePanelInput(msg *winMessage)bool{
 p:=&a.layoutAids.guides
 if p.list==0{return false}
 if msg.window==p.groupName&&msg.message==0x0100&&msg.wParam==0x0d{
  if a.view!=nil{plan:=planGuideGroupToolbar(&a.view.guides,a.view.guideSelection,a.guidePanelSource());if plan.create{a.guidePanelCommand(idGuidePanelCreateGroup,0)}else if plan.rename{a.guidePanelCommand(idGuidePanelRenameGroup,0)}}
  return true
 }
 if msg.window!=p.list{
  a.clearGuideRowTooltip()
  if msg.message==0x0200||msg.message==0x0201||msg.message==0x0202||msg.message==0x0100||msg.message==0x001f||msg.message==0x0215{p.pressedID=0;p.pressedGroup=0}
  return false
 }
 switch msg.message{
 case 0x0200:
  row,action,ok:=a.guidePanelRowAt(msg.lParam)
  if !ok||msg.wParam&0x13!=0||!trackMouseLeave(p.list){a.clearGuideRowTooltip();return false}
  key:=uiMessage("ui.kliknuti.na.radek.vybira.jedno.v.b7d819557d")
  switch action{
  case guideRowColor:key="win32.guide.color"
  case guideRowPosition:key="win32.guide.position"
  case guideRowCheck:key="ui.oznacit.voditko.d5c383d16b"
  case guideRowEye:
   key="ui.skryt.voditko.711cb45148";if row.effectiveHidden{key="ui.zobrazit.voditko.2355cd5b52"}
  case guideRowLock:
   key="ui.zamknout.voditko.15d1866047";if row.effectiveLocked{key="ui.odemknout.voditko.4ef4cd09a1"}
  case guideRowTrash:key="ui.smazat.voditko.9af96e1638"
  }
  if row.group.ID!=0{switch action{
  case guideRowExpand:key="ui.sbalit.skupinu.a1944766d4";if row.group.Collapsed{key="ui.rozbalit.skupinu.d0903673cc"}
  case guideRowCheck,guideRowSelect:key="ui.oznacit.celou.skupinu.b79dd6f2fb"
  case guideRowColor:key="ui.barva.cele.skupiny.d765406f0b"
  case guideRowEye:key="ui.skryt.skupinu.e15c0509f8";if row.group.Hidden{key="ui.zobrazit.skupinu.40f3a076d8"}
  case guideRowLock:key="ui.zamknout.skupinu.c42710cc80";if row.group.Locked{key="ui.odemknout.skupinu.45a46cdb95"}
  case guideRowTrash:key="ui.smazat.skupinu.a.jeji.voditka.9f9c27668e"
  }}
  label:=a.uiText(key)
  if label!=p.hoverLabel{
   if a.tooltip!=0{sendMessage.Call(a.tooltip,0x0400+28,0,0)}
   a.setTooltip(p.list,label);p.hoverLabel=label
  }
 case 0x0201:
  a.clearGuideRowTooltip()
  p.pressedID=0;p.pressedGroup=0
  row,action,ok:=a.guidePanelRowAt(msg.lParam)
  if ok{
   setFocus.Call(p.list)
   p.pressedID,p.pressedGroup,p.pressedAction,p.pressedCtrl=row.guide.ID,row.group.ID,action,msg.wParam&8!=0
  }
  return true
 case 0x0202:
  id,group,action,ctrl:=p.pressedID,p.pressedGroup,p.pressedAction,p.pressedCtrl
  p.pressedID=0;p.pressedGroup=0
  row,hit,ok:=a.guidePanelRowAt(msg.lParam)
  if ok&&(id!=0||group!=0)&&row.guide.ID==id&&row.group.ID==group&&hit==action{
   v:=a.view
   changed:=false
   if group!=0{
    if action==guideRowColor{a.chooseGuideGroupColor(group,row.color);return true}
    changed=applyGuideGroupRowAction(&v.guides,&v.guideSelection,p.source,group,action,ctrl)
   }else{
    if action==guideRowColor{a.chooseOneGuideColor(row.guide);return true}
    if action==guideRowPosition{
     if !ctrl&&!row.effectiveLocked{a.openGuidePosition(row);return true}
     action=guideRowSelect
    }
    changed=applyGuideRowAction(&v.guides,&v.guideSelection,p.source,id,action,ctrl)
   }
   if changed{a.guideSelectionChanged(v)}
   for i,r:=range p.rows{if r.guide.ID==id&&r.group.ID==group{sendMessage.Call(p.list,0x019e,uintptr(i),0);break}}
  }
  return true
 case 0x0203:
  p.pressedID=0;p.pressedGroup=0
  return true
 case 0x0100:
  p.pressedID=0;p.pressedGroup=0;a.clearGuideRowTooltip()
  if msg.wParam==0x2e{a.guidePanelCommand(idGuidePanelDelete,0);return true}
  if msg.wParam==0x71&&a.view!=nil{plan:=planGuideGroupToolbar(&a.view.guides,a.view.guideSelection,a.guidePanelSource());if plan.rename{setFocus.Call(p.groupName);sendMessage.Call(p.groupName,0x00b1,0,^uintptr(0));return true}}
  if msg.wParam==0x20||msg.wParam==0x25||msg.wParam==0x27{
   index,_,_:=sendMessage.Call(p.list,0x019f,0,0)
   if index<uintptr(len(p.rows))&&a.view!=nil&&!a.busy&&p.tab==a.activeTab&&p.source==a.guidePanelSource()&&p.generation==a.view.generation{
    row:=p.rows[index];v:=a.view;changed:=false
    if row.group.ID!=0{
     if msg.wParam==0x20{changed=applyGuideGroupRowAction(&v.guides,&v.guideSelection,p.source,row.group.ID,guideRowCheck,false)}else{changed=v.guides.setGuideGroupCollapsed(p.source,row.group.ID,msg.wParam==0x25)}
    }else if msg.wParam==0x20{changed=applyGuideRowAction(&v.guides,&v.guideSelection,p.source,row.guide.ID,guideRowCheck,false)}
    if changed{a.guideSelectionChanged(v);for i,r:=range p.rows{if r.guide.ID==row.guide.ID&&r.group.ID==row.group.ID{sendMessage.Call(p.list,0x019e,uintptr(i),0);break}}}
   }
   return true
  }
 case 0x02a3,0x020a,0x020e,0x0115,0x0204,0x0205,0x001f,0x0215,0x0008:
  p.pressedID=0;p.pressedGroup=0;a.clearGuideRowTooltip()
 }
 return false
}

func (a *app) chooseGuideGroupColor(id layoutGuideGroupID,initial layoutGuideColor){
 v,tab,source:=a.view,a.activeTab,a.guidePanelSource()
 if v==nil||tab==nil||source<1||a.busy{return}
 generation:=v.generation
 members:=v.guides.groupMembers(source,id)
 if len(members)==0{return}
 color,ok:=guideColorDialog(a.window,initial)
 if !ok||a.busy||a.view!=v||a.activeTab!=tab||v.generation!=generation||a.guidePanelSource()!=source||!slices.Equal(members,v.guides.groupMembers(source,id)){return}
 if v.guides.applyGuideGroupColor(source,id,color,true){v.invalidateOverlay(v.viewport);a.syncGuidePanel()}
}

func (a *app) syncGuideGroupToolbar(ready bool){
 p:=&a.layoutAids.guides
 if p.groupName==0||a.view==nil{return}
 v:=a.view
 source:=a.guidePanelSource()
 plan:=planGuideGroupToolbar(&v.guides,v.guideSelection,source)
 if p.nameTarget!=plan.target||!slices.Equal(p.nameSelection,v.guideSelection.ids){
  p.nameTarget=plan.target
  p.nameSelection=slices.Clone(v.guideSelection.ids)
  name:=""
  if g,ok:=v.guides.group(plan.target,source);ok{name=g.Name}
  if plan.create{name=fmt.Sprintf("%s %d",a.uiText(uiMessage("ui.skupina.31c9d0ef47")),v.guides.nextGroup+1)}
  setText(p.groupName,name)
 }
 setEnabled(p.groupName,ready&&(plan.create||plan.rename))
 setEnabled(p.createGroup,ready&&plan.create)
 setEnabled(p.renameGroup,ready&&plan.rename)
 setEnabled(p.addGroup,ready&&plan.add)
 setEnabled(p.ungroup,ready&&plan.ungroup)
}
func (a *app) applyGuideGroupToolbar(id int){
 p:=&a.layoutAids.guides
 v:=a.view
 source:=a.guidePanelSource()
 if v==nil||a.busy||source<1||p.tab!=a.activeTab||p.source!=source||p.generation!=v.generation{return}
 sel:=v.guideSelection
 plan:=planGuideGroupToolbar(&v.guides,sel,source)
 if p.nameTarget!=plan.target||!slices.Equal(p.nameSelection,sel.ids){a.syncGuideGroupToolbar(true);return}
 changed:=false
 switch id{
 case idGuidePanelCreateGroup:
  if plan.create{_,changed=v.guides.createGuideGroup(source,sel,getText(p.groupName))}
 case idGuidePanelRenameGroup:
  if plan.rename{changed=v.guides.renameGuideGroup(source,plan.target,getText(p.groupName))}
 case idGuidePanelAddGroup:
  if plan.add{changed=v.guides.addToGuideGroup(source,plan.target,sel)}
 case idGuidePanelUngroup:
  if plan.ungroup{changed=v.guides.detachSelectedGuides(source,sel)}
 }
 if changed{p.nameSelection=nil}
}

func (a *app) drawGuideGlobalOption(item *buttonDraw)bool{
 p:=&a.layoutAids.guides
 checked:=false
 symbol:="i-guide_eye_off"
 if item.handle==p.globalLock{symbol="i-guide_unlock"}
 if v:=a.view;v!=nil{
  if item.handle==p.globalVisible{checked=!v.guides.hidden;if checked{symbol="i-guide_eye"}}else{checked=v.guides.locked;if checked{symbol="i-guide_lock"}}
 }
 b,d:=item.bounds,a.scale
 disabled:=item.state&4!=0
 style:=uiColors.navigation(panelColor,disabled,checked,!disabled&&a.navigationHot(item))
 fillColor(item.dc,b,style.fill)
 size:=d(16)
 x,y:=int(b.left)+d(6),int(b.top+b.bottom)/2-size/2
 if x+size<=int(b.right)&&y>=int(b.top)&&y+size<=int(b.bottom){
  check:=rect{int32(x),int32(y),int32(x+size),int32(y+size)}
  edge,ink:=divider,style.ink
  if checked&&!disabled{edge,ink=selectionColor,selectionColor}
  rounded(item.dc,check,d(3),inputColor,edge)
  if checked{drawCheck(item.dc,check,ink)}
  ix:=x+size+d(8)
  if ix+size<=int(b.right){drawUIIcon(item.dc,symbol,ix,y,size,style.ink,style.fill)}
  textBounds:=rect{int32(ix+size+d(8)),b.top,b.right-int32(d(4)),b.bottom}
  if textBounds.right>textBounds.left{drawText(item.dc,getText(item.handle),textBounds,a.normalFont,style.ink,0x8000)}
 }
 if item.state&16!=0&&!disabled{a.drawFocus(item.dc,b)}
 return true
}
