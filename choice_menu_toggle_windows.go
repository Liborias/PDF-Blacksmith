package main

import (
 "syscall"
 "unsafe"
)

// Only the shared custom choice controls opt into this behavior. The
// native print ComboBoxes, context and header menus use their old path.
// The main UI is locked to one OS thread.
type choiceMenuSession struct{
 anchor uintptr
 bounds rect
 cancelled bool
}
type choicePopupParams struct{
 size uint32
 exclude rect
}
var activeChoiceMenu *choiceMenuSession
var choiceMenuFilterCallback=syscall.NewCallback(choiceMenuFilter)

func choiceMenuFilter(code int32,wParam,lParam uintptr)uintptr{
 session:=activeChoiceMenu
 if code==2&&session!=nil&&lParam!=0{ // MSGF_MENU
  msg:=(*winMessage)(unsafe.Pointer(lParam))
  if msg.message==0x0201||msg.message==0x0203{
   // Use real screen hit testing to avoid treating an overlapping
   // menu item or another control as the anchor.
   hit,_,_:=user32.NewProc("WindowFromPoint").Call(uintptr(choiceMenuPointWord(msg.x,msg.y)))
   b:=session.bounds
   if choiceMenuDismissClick(msg.message,session.anchor,hit,msg.x,msg.y,b.left,b.top,b.right,b.bottom){
    if ok,_,_:=user32.NewProc("EndMenu").Call();ok!=0{
     session.cancelled=true
     return 1 // consume the down, so the button cannot reopen on up
    }
   }
  }
 }
 r,_,_:=user32.NewProc("CallNextHookEx").Call(0,uintptr(code),wParam,lParam)
 return r
}

func (a *app) trackChoicePopup(anchor uintptr,width int,items []popupItem,icons ...string)int{
 if activeChoiceMenu!=nil||anchor==0{return -1}
 var b rect
 if ok,_,_:=user32.NewProc("GetWindowRect").Call(anchor,uintptr(unsafe.Pointer(&b)));ok==0{return -1}
 if b.right<=b.left||b.bottom<=b.top{return -1}
 return a.trackPopupAtForChoice(point{b.left,b.bottom+2},width,items,&choiceMenuSession{anchor:anchor,bounds:b},icons...)
}

func (a *app) runPopupMenu(menu uintptr,pos point,choice *choiceMenuSession)uintptr{
 track:=user32.NewProc("TrackPopupMenuEx")
 if choice==nil{
  selected,_,_:=track.Call(menu,0x182,uintptr(pos.x),uintptr(pos.y),a.window,0)
  return selected
 }
 if activeChoiceMenu!=nil{return 0}
 // Exclude the anchor from the menu's screen placement, even near
 // the bottom of the work area (TPMPARAMS).
 params:=choicePopupParams{size:uint32(unsafe.Sizeof(choicePopupParams{})),exclude:choice.bounds}
 tid,_,_:=kernel32.NewProc("GetCurrentThreadId").Call()
 // WH_MSGFILTER is local to this UI thread and only installed during
 // TrackPopupMenuEx. No global or low-level input hook.
 hook,_,_:=user32.NewProc("SetWindowsHookExW").Call(^uintptr(0),choiceMenuFilterCallback,0,tid)
 if hook!=0{
  activeChoiceMenu=choice
  defer func(){activeChoiceMenu=nil;user32.NewProc("UnhookWindowsHookEx").Call(hook)}()
 }
 // On hook failure preserve native selection rather than disabling menus.
 selected,_,_:=track.Call(menu,0x182,uintptr(pos.x),uintptr(pos.y),a.window,uintptr(unsafe.Pointer(&params)))
 if choice.cancelled{return 0}
 return selected
}
