package main

import (
	"runtime"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

// A modal decision belongs to this invocation only. The future writer must
// recheck the document, target, settings and sources before consuming it.
type fontDecision uint8
const (
	fontCancel fontDecision = iota
	fontEdit
	fontProceed
)

const (
	fontEditID = 101
	fontAckID = 102
	fontProceedID = 103
	fontListID = 104
)

var fontDialogProc = syscall.NewCallback(fontDialogMessage)

func fontDialogMessage(hwnd, msg, wp, lp uintptr) uintptr {
	switch msg {
	case 0x0110: // WM_INITDIALOG
		user32.NewProc("SetDlgItemTextW").Call(hwnd, fontListID, lp)
		edit, _, _ := user32.NewProc("GetDlgItem").Call(hwnd, fontEditID)
		setFocus.Call(edit)
		return 0
	case wmClose:
		user32.NewProc("EndDialog").Call(hwnd, 2)
		return 1
	case wmCommand:
		id := wp & 0xffff
		if wp>>16 != 0 { return 0 }
		checked, _, _ := user32.NewProc("IsDlgButtonChecked").Call(hwnd, fontAckID)
		switch id {
		case fontAckID:
			button, _, _ := user32.NewProc("GetDlgItem").Call(hwnd, fontProceedID)
			setEnabled(button, checked == 1)
		case fontProceedID:
			if checked == 1 { user32.NewProc("EndDialog").Call(hwnd, id) }
		case 2, fontEditID:
			user32.NewProc("EndDialog").Call(hwnd, id)
		default:
			return 0
		}
		return 1
	}
	return 0
}

// Standard Win32 DLGTEMPLATE in dialog units. Keep the report scrollable
// and separate from the fixed warning and acknowledgement.
func (row saveFontRow) modeTitle(l uiLocale) string {
	for i,s:=range faceScopes {
		if row.Mode==s {return row.title()+" · "+l.text(faceLabels[i])}
	}
	return row.title()
}

func familyReport(l uiLocale, rows []saveFontRow) string {
	var lines []string
	for _,row:=range rows {
		usage:=l.text("win32.Family.Unused")
		if row.Used { usage=l.text("win32.FontCheck.Used") }
		name:=row.modeTitle(l)
		if row.Family!="" { name=fontLabel(row.Family)+" · "+name }
		status:=row.Full.label(l)
		if row.Full.Status=="skipped" && len(row.Full.Reasons)>0 {
			status+=" – "+(saveFontStatus{Status:"blocked",Reasons:row.Full.Reasons}).label(l)
		}
		lines=append(lines,name+" – "+usage+" – "+status)
	}
	return strings.Join(lines,"\r\n")
}

func fontDialogTemplate(l uiLocale) []uint16 { return fontDialogTemplateFor(l,false) }

func fontDialogTemplateFor(l uiLocale,overview bool) []uint16 {
	prefix:="win32.FontCheck."
	if overview { prefix="win32.Family." }
	data := []uint16{0x08c0,0x80c8,0,0,6,0,0,310,222,0,0}
	str := func(s string) { data = append(append(data, utf16.Encode([]rune(s))...),0) }
	str(l.text(uiMessage(prefix+"Title")))
	data = append(data, 9)
	str("Segoe UI")
	add := func(style uint32, x,y,w,h,id,class uint16, label string) {
		if len(data)%2 != 0 { data = append(data,0) }
		style |= 0x50000000
		data = append(data,uint16(style),uint16(style>>16),0,0,x,y,w,h,id,0xffff,class)
		str(label)
		data = append(data,0)
	}
	add(0x80,10,9,290,38,0xffff,0x82,l.text(uiMessage(prefix+"Notice")))
	add(0x00a10844,10,49,290,99,fontListID,0x81,"")
	add(0x12003,10,154,290,29,fontAckID,0x80,l.text(uiMessage(prefix+"Consent")))
	add(0x10001,10,192,93,21,fontEditID,0x80,l.text("win32.FontCheck.Edit"))
	add(0x10000,110,192,83,21,2,0x80,l.text("win32.FontCheck.Cancel"))
	add(0x08010000,200,192,100,21,fontProceedID,0x80,l.text(uiMessage(prefix+"Proceed")))
	return data
}

func showFontDialog(owner uintptr, l uiLocale, report string, proc uintptr) fontDecision {
	return showFontDialogFor(owner,l,report,proc,false)
}

func showFontDialogFor(owner uintptr, l uiLocale, report string, proc uintptr,overview bool) fontDecision {
	template := fontDialogTemplateFor(l,overview)
	value := wideString(report)
	result, _, _ := user32.NewProc("DialogBoxIndirectParamW").Call(0,
		uintptr(unsafe.Pointer(&template[0])), owner, proc, uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(template)
	runtime.KeepAlive(value)
	switch result {
	case fontEditID: return fontEdit
	case fontProceedID: return fontProceed
	}
	return fontCancel
}

// Pass only the faces actually requested for new embedding. Preservation
// does not need consent. Missing data can never be fixed with the checkbox.
func decideFontEmbedding(l uiLocale, selected []saveFontRow, full bool, ask func(string) fontDecision) fontDecision {
	var lines []string
	for _, row := range selected {
		status := row.Subset
		if full { status = row.Full }
		switch status.Status {
		case "candidate", "unchanged":
		case "confirm":
			lines = append(lines, row.modeTitle(l)+" – "+status.label(l))
		default: return fontEdit
		}
	}
	if len(lines) == 0 { return fontProceed }
	return ask(strings.Join(lines, "\r\n"))
}

func (a *app) confirmSaveFonts(selected []saveFontRow, full bool) fontDecision {
	key := a.currentFontKey()
	p := &a.saveAs.fonts
	if key.tab == nil || key != p.key || p.done != nil || !unchanged(key.path, p.source) { return fontCancel }
	serial := p.serial
	decision := decideFontEmbedding(key.locale, selected, full, func(report string) fontDecision {
		return showFontDialog(a.window, key.locale, report, fontDialogProc)
	})
	if serial != p.serial || key != a.currentFontKey() || !unchanged(key.path, p.source) { return fontCancel }
	return decision
}
