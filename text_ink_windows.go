package main

import "unsafe"

type textChooseColor struct {
 size uint32
 owner, instance uintptr
 result uint32
 custom uintptr
 flags uint32
 data, hook, template uintptr
}

func (a *app) chooseTextInk() {
 e:=&a.textTool.inline
 frame:=a.inlineCurrent()
 if frame==nil || !frame.editable || a.busy || e.handle==0 {return}
 left,right:=inlineSelection(e.handle)
 format:=readInlineFormat(e.handle)
 var custom [16]uint32
 for i:=range custom {custom[i]=0xffffff}
 request:=textChooseColor{owner:a.window,result:format.color&0xffffff,custom:uintptr(unsafe.Pointer(&custom[0])),flags:3}
 request.size=uint32(unsafe.Sizeof(request))
 ok,_,_:=comdlg32.NewProc("ChooseColorW").Call(uintptr(unsafe.Pointer(&request)))
 if ok==0 || a.inlineCurrent()!=frame || a.busy {return}
 selectInline(e.handle,left,right)
 a.changeInlineInk(request.result&0xffffff)
 a.layoutInlineEditor()
 a.view.invalidateCanvas()
 a.focusInlineEditor()
}
