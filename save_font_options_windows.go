package main

import (
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

type saveEmbedding string

const (
	keepEmbedding saveEmbedding = ""
	usedCharacters saveEmbedding = "subset"
	usedFamilies saveEmbedding = "family"
	usedFaces saveEmbedding = "full"
	optHeader = 401
	optKeep = 402
	optSubset = 403
	optFull = 404
	optFamily = 405
	optDetail = 406
	optSummary = 407
)

var embeddingChoices = [...]struct{
	scope saveEmbedding
	label, detail uiMessage
}{
	{keepEmbedding,"win32.Options.Keep","win32.Options.KeepHelp"},
	{usedCharacters,"win32.FontCheck.Subset","win32.Options.SubsetHelp"},
	{usedFaces,"win32.Options.Full","win32.Options.FullHelp"},
	{usedFamilies,"win32.Options.Family","win32.Options.FamilyHelp"},
}

func (scope saveEmbedding) index() int {
	for i, choice := range embeddingChoices {
		if choice.scope==scope { return i }
	}
	return 0
}

func (scope saveEmbedding) writesCopy() bool { return scope==usedCharacters || scope==usedFaces || scope==usedFamilies }

// The panel stores only the committed choice. All edits live in the modal
// dialog's native radio group until Apply returns a valid control ID.
func (a *app) editSaveOptions(proc uintptr) {
	key := a.currentFontKey()
	if a.busy || key.tab==nil { return }
	p := &a.saveAs
	template := saveOptionsTemplate(key.locale,9)
	result,_,_ := user32.NewProc("DialogBoxIndirectParamW").Call(a.instance,
		uintptr(unsafe.Pointer(&template[0])),a.window,proc,uintptr(optKeep+p.scope.index()))
	runtime.KeepAlive(template)
	if result<optKeep || result>optFamily || key!=a.currentFontKey() || a.busy { return }
	scope := embeddingChoices[result-optKeep].scope
	if scope.writesCopy() && (key.mode!="" || a.view.password!="") { return }
	p.scope=scope
	p.refresh(a)
	setText(p.report,"")
	a.layoutPanel()
}

// DLGTEMPLATE coordinates use the current dialog font and Windows DPI.
// The detail field scrolls independently of the action buttons.
func saveOptionsTemplate(l uiLocale, points uint16) []uint16 {
	data := []uint16{0x08c0,0x80c8,0,0,9,0,0,292,225,0,0}
	str := func(s string) { data=append(append(data,utf16.Encode([]rune(s))...),0) }
	str(l.text("win32.Options.Title"))
	data=append(data,points)
	str("Segoe UI")
	add := func(style uint32,x,y,w,h,id,class uint16,label string) {
		if len(data)%2!=0 { data=append(data,0) }
		style |= 0x50000000
		data=append(data,uint16(style),uint16(style>>16),0,0,x,y,w,h,id,0xffff,class)
		str(label)
		data=append(data,0)
	}
	add(0x3000b,12,10,268,22,optHeader,0x80,"")
	for i, choice := range embeddingChoices {
		style:=uint32(9) // BS_AUTORADIOBUTTON
		if i==0 { style|=0x30000 } // WS_GROUP | WS_TABSTOP
		add(style,20,uint16(39+i*21),252,18,uint16(optKeep+i),0x80,l.text(choice.label))
	}
	add(0x00230844,20,127,252,52,optDetail,0x81,"")
	add(0x20080,16,39,260,18,optSummary,0x82,"")
	add(0x3000b,110,192,82,22,1,0x80,l.text(uiApply))
	add(0x1000b,198,192,82,22,2,0x80,l.text(uiCancel))
	return data
}

func optionControl(h,id uintptr) uintptr {
	control,_,_:=user32.NewProc("GetDlgItem").Call(h,id)
	return control
}

func selectedEmbedding(h uintptr) uintptr {
	for id:=uintptr(optKeep);id<=optFamily;id++ {
		checked,_,_:=user32.NewProc("IsDlgButtonChecked").Call(h,id)
		if checked==1 { return id }
	}
	return optKeep
}

func (a *app) updateEmbedding(h,id uintptr) {
	user32.NewProc("CheckRadioButton").Call(h,optKeep,optFamily,id)
	choice:=embeddingChoices[id-optKeep]
	help:=choice.detail
	if a.saveAs.colors.mode.key()!="" { help="win32.Options.Conversion" } else if a.view.password!="" { help="win32.Options.Encrypted" }
	setText(optionControl(h,optDetail),a.uiText(help))
	setText(optionControl(h,optSummary),a.uiText(choice.label))
}

func (a *app) expandSaveFonts(h uintptr, expanded bool) {
	arrow:="▸  "
	y,height:=uint32(65),uint32(98)
	if expanded { arrow="▾  "; y,height=192,225 }
	setText(optionControl(h,optHeader),arrow+a.uiText("win32.Options.Fonts"))
	for id:=uintptr(optKeep);id<=optDetail;id++ { showControl(optionControl(h,id),expanded) }
	showControl(optionControl(h,optSummary),!expanded)
	var outer,client rect
	user32.NewProc("GetWindowRect").Call(h,uintptr(unsafe.Pointer(&outer)))
	getClientRect.Call(h,uintptr(unsafe.Pointer(&client)))
	bounds:=rect{top:int32(y),bottom:int32(height)}
	user32.NewProc("MapDialogRect").Call(h,uintptr(unsafe.Pointer(&bounds)))
	user32.NewProc("SetWindowPos").Call(h,0,0,0,uintptr(outer.right-outer.left),
		uintptr(bounds.bottom+outer.bottom-outer.top-client.bottom),0x16)
	for _,id:=range []uintptr{1,2} {
		button:=optionControl(h,id)
		var r rect
		user32.NewProc("GetWindowRect").Call(button,uintptr(unsafe.Pointer(&r)))
		user32.NewProc("MapWindowPoints").Call(0,h,uintptr(unsafe.Pointer(&r)),2)
		user32.NewProc("SetWindowPos").Call(button,0,uintptr(r.left),uintptr(bounds.top),0,0,0x15)
	}
	invalidate(h)
}

var saveOptionsProc=syscall.NewCallback(saveOptionsMessage)

func saveOptionsMessage(h,msg,wp,lp uintptr) uintptr {
	a:=window
	switch msg {
	case 0x0110: // WM_INITDIALOG
		a.applyWindowTheme(h)
		locked:=a.saveAs.colors.mode.key()!="" || a.view.password!=""
		if locked || lp<optKeep || lp>optFamily { lp=optKeep }
		empty:=wideString("")
		theme:=syscall.NewLazyDLL("uxtheme.dll").NewProc("SetWindowTheme")
		for id:=uintptr(optKeep);id<=optFamily;id++ {
			button:=optionControl(h,id)
			theme.Call(button,uintptr(unsafe.Pointer(empty)),uintptr(unsafe.Pointer(empty)))
			setEnabled(button,!locked || id==optKeep)
		}
		a.updateEmbedding(h,lp)
		a.expandSaveFonts(h,true)
		setFocus.Call(optionControl(h,lp))
		return 0
	case 0x0136,wmCtlColorButton,wmCtlColorText,wmCtlColorEdit:
		color,brush:=panelColor,a.panelBrush
		if lp!=0 && lp==optionControl(h,optDetail) { color,brush=inputColor,a.inputBrush }
		gdiTextColor.Call(wp,textColor.win())
		gdiBkColor.Call(wp,color.win())
		return brush
	case wmDrawItem:
		var item buttonDraw
		copyDrawItem.Call(uintptr(unsafe.Pointer(&item)),lp,unsafe.Sizeof(item))
		fillColor(item.dc,item.bounds,panelColor)
		body,edge,ink:=uiColors["control"],divider,textColor
		if item.controlID==1 { body,edge,ink=uiColors["selected"],selectionColor,selectionColor }
		if item.state&1!=0 { body=uiColors["hover"] }
		if item.state&16!=0 { edge=uiColors["focus"] }
		rounded(item.dc,item.bounds,a.scale(5),body,edge)
		font,_,_:=sendMessage.Call(item.handle,0x0031,0,0)
		align:=uintptr(1)
		if item.controlID==optHeader { align=0; item.bounds.left+=int32(a.scale(10)) }
		drawText(item.dc,getText(item.handle),item.bounds,font,ink,align)
		return 1
	case wmClose:
		user32.NewProc("EndDialog").Call(h,2)
		return 1
	case wmCommand:
		if wp>>16!=0 { return 0 }
		switch wp {
		case optHeader:
			// IsWindowVisible also considers the parent during modal startup.
			style,_,_:=user32.NewProc("GetWindowLongW").Call(optionControl(h,optDetail),^uintptr(15))
			a.expandSaveFonts(h,style&0x10000000==0)
		case optKeep,optSubset,optFull,optFamily:
			a.updateEmbedding(h,wp)
		case 1:
			user32.NewProc("EndDialog").Call(h,selectedEmbedding(h))
		case 2:
			user32.NewProc("EndDialog").Call(h,2)
		default: return 0
		}
		return 1
	}
	return 0
}
