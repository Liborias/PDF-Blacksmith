package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"unsafe"
)

// PRINTDLGW on Windows x64.
type printerDialog struct {
	size                                             uint32
	owner, devMode, devNames, dc                     uintptr
	flags                                            uint32
	from, to, minimum, maximum, copies               uint16
	instance, data, printHook, setupHook             uintptr
	printTemplate, setupTemplate, printMem, setupMem uintptr
}

type printDocInfo struct {
	size                   int32
	name, output, dataType *uint16
	flags                  uint32
}

type printPage struct {
	number, rotation int
	size             pageSize
}

// A prepared print session owns the selected printer DC until cancelled
// or explicitly handed to the spool worker. The request, page sequence
// and placements are snapshots, independent of subsequent UI selection.
type printSession struct {
 dc uintptr
 req request
 original os.FileInfo
 metrics printPaperMetrics
 pages []printPage
 placements []printPlacement
 output *printOutputTarget
}

func (s *printSession) close() {
 if s.dc!=0 {gdi32.NewProc("DeleteDC").Call(s.dc);s.dc=0}
}

func (s *printSession) pageRequest(index int) request {
 req:=s.req
 view:=*s.req.View
 page:=s.pages[index]
 view.Page,view.Rotation,view.Pixels=page.number,page.rotation,s.placements[index].rasterPixels
 req.View=&view
 return req
}

func (a *app) printDocument() {
	if a.saveInlineBefore(a.printDocument) {return}
	v:=a.view
	if a.busy || !v.ready() || activePrintPreview!=nil {return}
	// Snapshot logical order and crop geometry before the modal opens.
	pages:=make([]printPage,0,len(v.order))
	for _,number:=range v.order {
		if number<1 || number>len(v.rotations) {notice(a.window,a.previewCaption("Neplatné pořadí stránek.","Invalid page order."),0x30);return}
		pages=append(pages,printPage{number,v.rotations[number-1],v.pageDimensions(number,"crop")})
	}
	req:=v.request("print_page")
	_,original:=v.readSource()
	if req.View==nil || original==nil || len(pages)==0 {return}
	view:=*req.View
	view.Box="crop"
	req.View=&view
	req.Export=nil
	session,legacy:=a.showPrintSetup(req,pages,original,v.page,append([]int(nil),v.pageSelection...))
	if legacy {a.printDocumentLegacy();return}
	if session!=nil {a.submitPrintSession(session)}
}

// Temporary explicit fallback for range and driver options until the new
// dialog offers their full replacement. It retains its own confirmation.
func (a *app) printDocumentLegacy() {
	if a.saveInlineBefore(a.printDocumentLegacy) {
		return
	}
	v := a.view
	if a.busy || !v.ready() {
		return
	}
	const (
		pdSelection       = 0x00000001
		pdPageNums        = 0x00000002
		pdNoSelection     = 0x00000004
		pdReturnDC        = 0x00000100
		pdDriverCopies    = 0x00040000
		pdHidePrintToFile = 0x00100000
	)
	maximum := uint16(min(len(v.order), 65535))
	dialog := printerDialog{
		owner: a.window, flags: pdReturnDC | pdDriverCopies | pdHidePrintToFile,
		minimum: 1, maximum: maximum, from: 1, to: maximum, copies: 1,
	}
	selection := pageNumbers(v.pageSelection)
	switch {
	case len(selection) == 0:
		dialog.flags |= pdNoSelection
	case contiguousPages(selection) && selection[len(selection)-1] <= int(maximum):
		dialog.flags |= pdPageNums
		dialog.from, dialog.to = uint16(selection[0]), uint16(selection[len(selection)-1])
	default:
		dialog.flags |= pdSelection
	}
	dialog.size = uint32(unsafe.Sizeof(dialog))
	ok, _, _ := comdlg32.NewProc("PrintDlgW").Call(uintptr(unsafe.Pointer(&dialog)))
	if dialog.devMode != 0 {
		kernel32.NewProc("GlobalFree").Call(dialog.devMode)
	}
	legacyName:=legacyPrintDeviceName(dialog.devNames)
	if dialog.devNames != 0 {
		kernel32.NewProc("GlobalFree").Call(dialog.devNames)
	}
	if ok == 0 {
		if dialog.dc!=0 {gdi32.NewProc("DeleteDC").Call(dialog.dc)}
		if code, _, _ := dialogError.Call(); code != 0 {
			message := fmt.Sprintf("Tiskový dialog se nepodařilo otevřít (%#x).", code)
			if code == 0x1007 || code == 0x1008 {
				message = "Windows nemá k dispozici tiskárnu. Přidejte ji v nastavení tiskáren systému."
			}
			notice(a.window, message, 0x30)
		}
		return
	}
	if dialog.dc == 0 {
		notice(a.window, "Vybranou tiskárnu se nepodařilo otevřít.", 0x10)
		return
	}
	first, last := 1, len(v.order)
	if dialog.flags&pdPageNums != 0 {
		first, last = int(dialog.from), int(dialog.to)
	}
	if first < 1 || last < first || last > len(v.order) {
		gdi32.NewProc("DeleteDC").Call(dialog.dc)
		notice(a.window, "Rozsah stran k tisku je neplatný.", 0x30)
		return
	}
	numbers := v.order[first-1 : last]
	if dialog.flags&pdSelection != 0 && len(v.pageSelection) > 0 {
		numbers = v.selectedSourcePages()
	}
	pages := make([]printPage, 0, len(numbers))
	for _, number := range numbers {
		pages = append(pages, printPage{number, v.rotations[number-1], v.pageDimensions(number, "crop")})
	}
	req := v.request("print_page")
	req.View.Box = "crop"
	_, original := v.readSource()
	session,err:=preparePrintSession(dialog.dc,req,pages,original)
 if err!=nil {notice(a.window,err.Error(),0x30);return}
 if a.showPrintPreview(session) {
  if isMicrosoftPDFPrinter(legacyName) && !a.confirmPrintPDFOutput(a.window,session) {session.close();return}
  a.submitPrintSession(session)
 } else {session.close()}
}

// Consumes ownership of the session, even when submission is rejected.
func (a *app) submitPrintSession(s *printSession) {
 if s==nil {return}
 path,info:=a.view.readSource()
 if s.dc==0 || a.busy || !a.view.ready() || path!=s.req.Input || info==nil || !os.SameFile(info,s.original) || !unchanged(s.req.Input,s.original) {
  s.close()
  notice(a.window,"Vstupní PDF se před tiskem změnilo. Otevřete je znovu.",0x30)
  return
 }
 if a.beginJob(s.req,"Připravuji tisk…") {
  a.launchJob(func() response {return spoolPDF(s)})
 } else {s.close()}
}

// Read the actual selected driver's paper and printable-area metrics.
func printerPaperMetrics(dc uintptr) printPaperMetrics {
 getCap:=gdi32.NewProc("GetDeviceCaps")
 capability:=func(index uintptr) int {n,_,_:=getCap.Call(dc,index);return int(int32(n))}
 return printPaperMetrics{paperW:capability(110),paperH:capability(111),offsetX:capability(112),offsetY:capability(113),areaW:capability(8),areaH:capability(10),dpiX:capability(88),dpiY:capability(90)}
}

// Takes ownership of dc on entry, including every failure path.
func preparePrintSession(dc uintptr, req request, pages []printPage, original os.FileInfo) (*printSession,error) {
 s:=&printSession{dc:dc,original:original}
 if dc==0 || req.View==nil || original==nil {s.close();return nil,fmt.Errorf("Tisková relace není platná.")}
 s.metrics=printerPaperMetrics(dc)
 s.pages=append([]printPage(nil),pages...)
 dimensions:=make([][2]float64,len(s.pages))
 for i,page:=range s.pages {dimensions[i]=[2]float64{page.size.width,page.size.height}}
 placements,ok:=planPrintPages(s.metrics,dimensions)
 if !ok {s.close();return nil,fmt.Errorf("Tiskárna nebo dokument nevrátily platné rozměry pro tisk.")}
 if !unchanged(req.Input,original) {s.close();return nil,fmt.Errorf("Vstupní PDF se před tiskem změnilo. Otevřete je znovu.")}
 // Copy the mutable view fields; the print request does not need export
 // settings, which otherwise point into the live app's controls.
 view:=*req.View
 req.View=&view
 req.Export=nil
 s.req=req
 s.placements=placements
 return s,nil
}

func spoolPDF(s *printSession) response {
 runtime.LockOSThread()
 defer runtime.UnlockOSThread()
 defer s.close()
 dc,req,pages,original:=s.dc,s.req,s.pages,s.original
 if dc==0 || len(pages)==0 || len(s.placements)!=len(pages) {return operationError("Tisková relace není platná.")}
 if !unchanged(req.Input,original) {return operationError("Vstupní PDF se před tiskem změnilo. Otevřete je znovu.")}
 // Do not silently diverge from the geometry accepted by the user.
 if printerPaperMetrics(dc)!=s.metrics {return operationError("Parametry tiskárny se změnily. Připravte tisk znovu.")}
 for _,placement:=range s.placements {if _,ok:=printVisibleBounds(s.metrics,placement);!ok{return operationError("Neplatná tisknutelná oblast.")}}
	info := printDocInfo{name: wideString(filepath.Base(req.Input))}
 if s.output!=nil {
  if s.output.recheck()!=nil {return operationError("Cílový PDF soubor se změnil nebo koliduje se vstupem. Připravte tisk znovu.")}
  info.output=wideString(s.output.path)
 }
	info.size = int32(unsafe.Sizeof(info))
	if ok, _, _ := gdi32.NewProc("StartDocW").Call(dc, uintptr(unsafe.Pointer(&info))); int32(ok) <= 0 {
		return operationError("Tiskovou úlohu se nepodařilo zahájit.")
	}
	complete := false
	defer func() {
		if !complete {
			gdi32.NewProc("AbortDoc").Call(dc)
		}
	}()
	startPage, endPage := gdi32.NewProc("StartPage"), gdi32.NewProc("EndPage")
	engine := &readerEngine{}
	defer engine.close()
	for i := range pages {
		if !unchanged(req.Input, original) {
			return operationError("Vstupní PDF se při tisku změnilo. Otevřete je znovu.")
		}
		placement:=s.placements[i]
		result := engine.run(s.pageRequest(i))
		if result.Status != "ok" {
			return result
		}
		if result.View == nil {
			return operationError("Tiskový obraz stránky chybí.")
		}
		bitmap, err := decodePrintBitmap(result.View.Image)
		if err != nil {
			return operationError("Tiskový obraz stránky se nepodařilo načíst.")
		}
		if ok, _, _ := startPage.Call(dc); int32(ok) <= 0 {
			return operationError("Tiskárna nepřijala další stránku.")
		}
  visible,ok:=printVisibleBounds(s.metrics,placement)
  if !ok{return operationError("Neplatná tisknutelná oblast.")}
  saved,ok:=beginPrintClip(dc,visible.left,visible.top,visible.right,visible.bottom)
  if !ok{return operationError("Tisknutelnou oblast nelze nastavit.")}
		gdi32.NewProc("SetStretchBltMode").Call(dc, 4) // HALFTONE
		gdi32.NewProc("SetBrushOrgEx").Call(dc, 0, 0, 0)
  drawn:=drawBitmap(dc,bitmap,placement.x,placement.y,placement.width,placement.height)
  endPrintClip(dc,saved)
		if drawn <= 0 {
			return operationError("Stránku se nepodařilo vykreslit na tiskárnu.")
		}
		if ok, _, _ := endPage.Call(dc); int32(ok) <= 0 {
			return operationError("Tiskárna nedokončila aktuální stránku.")
		}
	}
	if ok, _, _ := gdi32.NewProc("EndDoc").Call(dc); int32(ok) <= 0 {
		return operationError("Tiskovou úlohu se nepodařilo dokončit.")
	}
	complete = true
	return response{Status: "ok", Message: fmt.Sprintf("Odesláno do tiskové fronty. Počet stran %d.", len(pages))}
}
