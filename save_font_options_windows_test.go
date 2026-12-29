package main

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

// Exercise the dialog manager's keyboard handling and real DLU layout at
// three font scales, independent of the hosted runner's physical monitor.
func checkSaveOptionLayouts(t *testing.T, a *app) {
	t.Helper()
	old:=a.uiTheme
	defer a.setUITheme(old)
	for _,theme:=range []uiTheme{{"wine","light"},{"wine","dark"},{"gray","light"},{"gray","dark"}} {
		a.setUITheme(theme)
		var prevHeight int32
		for _,points:=range []uint16{9,14,18} {
			var folded,restored,keys,details bool
			var height int32
			proc:=syscall.NewCallback(func(h,m,w,l uintptr) uintptr {
				if m==0x8358 {
					showWindow.Call(h,5)
					var client,footer,detail rect
					getClientRect.Call(h,uintptr(unsafe.Pointer(&client)))
					height=client.bottom
					get:=func(id uintptr,r *rect) {
						user32.NewProc("GetWindowRect").Call(optionControl(h,id),uintptr(unsafe.Pointer(r)))
						user32.NewProc("MapWindowPoints").Call(0,h,uintptr(unsafe.Pointer(r)),2)
					}
					get(1,&footer)
					get(optDetail,&detail)
					details=detail.bottom<=footer.top && footer.bottom<=height && detail.right<=client.right
					sendMessage.Call(h,wmCommand,optHeader,0)
					getClientRect.Call(h,uintptr(unsafe.Pointer(&client)))
					get(1,&footer)
					folded=client.bottom<height && footer.bottom<=client.bottom
					sendMessage.Call(h,wmCommand,optHeader,0)
					getClientRect.Call(h,uintptr(unsafe.Pointer(&client)))
					restored=client.bottom==height
					first:=optionControl(h,optKeep)
					setFocus.Call(first)
					postMessage.Call(first,0x100,0x28,1) // Down
					postMessage.Call(h,0x8359,0,0)
					return 1
				}
				if m==0x8359 {
					keys=selectedEmbedding(h)==optSubset && getText(optionControl(h,optDetail))==a.uiText("win32.Options.SubsetHelp")
					postMessage.Call(optionControl(h,optSubset),0x100,0x1b,1) // Esc
					postMessage.Call(h,wmCommand,1,0) // fallback if Esc did not close the dialog
					return 1
				}
				result:=saveOptionsMessage(h,m,w,l)
				if m==0x110 { postMessage.Call(h,0x8358,0,0) }
				return result
			})
			template:=saveOptionsTemplate(a.uiLocale,points)
			res,_,_:=user32.NewProc("DialogBoxIndirectParamW").Call(a.instance,uintptr(unsafe.Pointer(&template[0])),a.window,proc,optKeep)
			runtime.KeepAlive(template)
			if res!=2 || !keys || !details || !folded || !restored || height<=prevHeight {
				t.Fatal(theme,points,res,keys,details,folded,restored,height,prevHeight)
			}
			prevHeight=height
		}
	}
}
