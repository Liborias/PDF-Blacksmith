package main

import (
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var pageJumpCallback uintptr

func init() { pageJumpCallback = syscall.NewCallback(pageJumpProc) }

func (a *app) showPageJumpDialog() {
	v := a.view
	if a.busy || !v.ready() || a.saveInlineBefore(a.showPageJumpDialog) { return }
	tab := a.activeTab
	template := struct {
		style, exStyle uint32
		count uint16
		x,y,cx,cy int16
		menu,class,title uint16
	}{style:interfaceDialogStyle,cx:200,cy:90}
	result,_,_ := user32.NewProc("DialogBoxIndirectParamW").Call(a.instance,uintptr(unsafe.Pointer(&template)),a.window,pageJumpCallback,0)
	if result>0 && result<=uintptr(len(v.order)) && a.activeTab==tab && v.ready() && !a.busy {
		v.gotoPage(int(result)-1,false)
	}
}

func pageJumpProc(hwnd uintptr, message uint32,wParam,lParam uintptr) uintptr {
	a:=window
	switch message {
	case 0x0110: // WM_INITDIALOG
		setText(hwnd,a.uiText(uiGoToPage))
		// Match the existing settings dialog's DPI-scaled client sizing.
		var owner rect
		user32.NewProc("GetWindowRect").Call(a.window,uintptr(unsafe.Pointer(&owner)))
		frame:=rect{right:int32(a.scale(260)),bottom:int32(a.scale(122))}
		user32.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&frame)),interfaceDialogStyle,0,0)
		w,h:=int(frame.right-frame.left),int(frame.bottom-frame.top)
		place(hwnd,(int(owner.left+owner.right)-w)/2,(int(owner.top+owner.bottom)-h)/2,w,h)
		a.applyWindowTheme(hwnd)
		var b rect
		getClientRect.Call(hwnd,uintptr(unsafe.Pointer(&b)))
		d:=a.scale
		width,height:=int(b.right),int(b.bottom)
		// Native edit and buttons preserve standard Tab/Enter/Escape behavior.
		makeChild:=func(kind,label string,id,x,y,w,h int,style uintptr) uintptr {
			handle,_,_:=createWindow.Call(0,uintptr(unsafe.Pointer(wideString(kind))),uintptr(unsafe.Pointer(wideString(label))),style|wsChild|wsVisible,uintptr(x),uintptr(y),uintptr(max(1,w)),uintptr(max(1,h)),hwnd,uintptr(id),a.instance,0)
			sendMessage.Call(handle,wmSetFont,a.normalFont,1)
			return handle
		}
		makeChild("STATIC",strconv.Itoa(a.view.page+1)+" / "+strconv.Itoa(len(a.view.order)),0,d(12),d(8),width-d(24),d(22),0)
		edit:=makeChild("EDIT",strconv.Itoa(a.view.page+1),100,d(12),d(32),width-d(24),d(28),wsTabstop|esAutoHscroll|0x2000)
		makeChild("BUTTON",a.uiText(uiGoToPage),1,d(12),height-d(38),(width-d(32))/2,d(28),wsTabstop|1)
		makeChild("BUTTON",a.uiText(uiCancel),2,width/2+d(4),height-d(38),(width-d(32))/2,d(28),wsTabstop)
		sendMessage.Call(hwnd,0x0401,1,0) // DM_SETDEFID: Enter confirms the page.
		sendMessage.Call(edit,0x00b1,0,^uintptr(0))
		setFocus.Call(edit)
		return 0
	case wmCtlColorEdit:
		gdiTextColor.Call(wParam,textColor.win())
		gdiBkColor.Call(wParam,inputColor.win())
		return a.inputBrush
	case wmCtlColorText:
		gdiTextColor.Call(wParam,textColor.win())
		gdiBkColor.Call(wParam,panelColor.win())
		return a.panelBrush
	case 0x0136: return a.panelBrush
	case wmCommand:
		switch wParam&0xffff {
		case 1:
			edit,_,_:=user32.NewProc("GetDlgItem").Call(hwnd,100)
			page,err:=strconv.Atoi(strings.TrimSpace(getText(edit)))
			if err!=nil || page<1 || page>len(a.view.order) {
				user32.NewProc("MessageBeep").Call(0)
				setFocus.Call(edit)
				sendMessage.Call(edit,0x00b1,0,^uintptr(0))
				return 1
			}
			user32.NewProc("EndDialog").Call(hwnd,uintptr(page))
			return 1
		case 2:
			user32.NewProc("EndDialog").Call(hwnd,0)
			return 1
		}
	case wmClose:
		user32.NewProc("EndDialog").Call(hwnd,0)
		return 1
	}
	return 0
}
