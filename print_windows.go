package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"unsafe"
)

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
 sidePlan printNUpPlan
 nupProof printNUpSessionProof
 nupDeviceName string
 nupDeviceMode []byte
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

// Preview work receives only copied requests, never the session or DC.
func (s *printSession) previewSideRequests(index int)([]printPreviewCellRequest,[]request,bool){
 cells,ok:=planPrintPreviewSide(s.sidePlan,index,len(s.pages))
 if !ok{return nil,nil,false}
 reqs:=make([]request,len(cells))
 for i,cell:=range cells{
  reqs[i]=s.pageRequest(cell.index)
  reqs[i].View.Pixels=cell.pixels
 }
 return cells,reqs,true
}

func (a *app) printDocument() {
	if a.saveInlineBefore(a.printDocument) {return}
	v:=a.view
	if a.busy || !v.ready() || activePrintPreview!=nil {return}
	// Snapshot logical order and crop geometry before the modal opens.
	pages:=make([]printPage,0,len(v.order))
	for _,number:=range v.order {
		if number<1 || number>len(v.rotations) {notice(a.window,a.uiText(uiMessage("win32.PrintDialog.InvalidPageOrder")),0x30);return}
		pages=append(pages,printPage{number,v.rotations[number-1],v.pageDimensions(number,"crop")})
	}
	req:=v.request("print_page")
	_,original:=v.readSource()
	if req.View==nil || original==nil || len(pages)==0 {return}
	view:=*req.View
	view.Box="crop"
	req.View=&view
	req.Export=nil
	session:=a.showPrintSetup(req,pages,original,v.page,append([]int(nil),v.pageSelection...))
	if session!=nil {a.submitPrintSession(session)}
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
 return preparePrintSessionScaled(dc,req,pages,original,printScaleSettings{},1,printNUpSessionProof{})
}

// Owns DC even if driver evidence or geometry is rejected.
func preparePrintSessionScaled(dc uintptr, req request, pages []printPage, original os.FileInfo,settings printScaleSettings,perSide int,proof printNUpSessionProof) (*printSession,error) {
 return preparePrintSessionScaledWithGaps(dc,req,pages,original,settings,perSide,proof,printNUpGaps{})
}
func preparePrintSessionScaledWithGaps(dc uintptr, req request, pages []printPage, original os.FileInfo,settings printScaleSettings,perSide int,proof printNUpSessionProof,gaps printNUpGaps) (*printSession,error) {
 s:=&printSession{dc:dc,original:original,nupProof:proof}
 if dc==0 || req.View==nil || original==nil {s.close();return nil,fmt.Errorf("Tisková relace není platná.")}
 s.metrics=printerPaperMetrics(dc)
 s.pages=append([]printPage(nil),pages...)
 dimensions:=make([][2]float64,len(s.pages))
 for i,page:=range s.pages {dimensions[i]=[2]float64{page.size.width,page.size.height}}
 plan,placements,ok:=planVerifiedPrintNUpWithGaps(s.metrics,dimensions,settings,perSide,proof,gaps)
 if !ok {s.close();return nil,fmt.Errorf("Tiskárna nebo dokument nevrátily platné rozměry pro tisk.")}
 if !unchanged(req.Input,original) {s.close();return nil,fmt.Errorf("Vstupní PDF se před tiskem změnilo. Otevřete je znovu.")}
 // Copy the mutable view fields; the print request does not need export
 // settings, which otherwise point into the live app's controls.
 view:=*req.View
 req.View=&view
 req.Export=nil
 s.req=req
 s.placements,s.sidePlan=placements,plan
 return s,nil
}

func spoolPDF(s *printSession) response {
 runtime.LockOSThread()
 defer runtime.UnlockOSThread()
 defer s.close()
 dc,req,pages,original:=s.dc,s.req,s.pages,s.original
 if dc==0 || !validPrintSubmissionPlan(s.metrics,s.sidePlan,s.placements,len(pages),s.nupDeviceName,s.nupDeviceMode,s.nupProof) {return operationError("Tisková relace není platná.")}
 // Recheck the accepted mode and ticket on the spool worker.
 // Never silently rebuild a different DC or plan after confirmation.
 if requiresPrintNUpProof(s.sidePlan,s.nupDeviceName,s.nupDeviceMode,s.nupProof)&&!recheckWindowsPrintNUp(s.nupDeviceName,s.nupDeviceMode,s.nupProof){return operationError("Ovladač již nepotvrdil bezpečné rozložení tisku. Připravte tisk znovu.")}
 if !unchanged(req.Input,original) {return operationError("Vstupní PDF se před tiskem změnilo. Otevřete je znovu.")}
 // Do not silently diverge from the geometry accepted by the user.
 if printerPaperMetrics(dc)!=s.metrics {return operationError("Parametry tiskárny se změnily. Připravte tisk znovu.")}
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
 var renderFailure *response
 err:=runPrintSpoolSides(s.sidePlan,func()bool{return unchanged(req.Input,original)},
  func(cell printNUpCell)(*printBitmap,error){
   result:=engine.run(s.pageRequest(cell.index))
   if result.Status!="ok"{renderFailure=&result;return nil,fmt.Errorf("Tiskový obraz stránky se nepodařilo vykreslit.")}
   if result.View==nil{return nil,fmt.Errorf("Tiskový obraz stránky chybí.")}
   if !unchanged(req.Input,original){return nil,fmt.Errorf("Vstupní PDF se při vykreslování změnilo. Otevřete je znovu.")}
   if !validPrintSpoolPNG(result.View.Image){return nil,fmt.Errorf("Tiskový obraz stránky má neplatné nebo příliš velké rozměry.")}
   bitmap,err:=decodePrintBitmap(result.View.Image)
   if err!=nil||bitmap==nil||!validPrintSpoolBitmap(bitmap.width,bitmap.height)||len(bitmap.pixels)!=bitmap.width*bitmap.height*4{return nil,fmt.Errorf("Tiskový obraz stránky se nepodařilo načíst.")}
   return bitmap,nil
  },
  func()error{
   if ok,_,_:=startPage.Call(dc);int32(ok)<=0{return fmt.Errorf("Tiskárna nepřijala další stránku.")}
   return nil
  },
  func(cell printNUpCell,bitmap *printBitmap)error{
   p:=cell.placement
   visible,ok:=printNUpVisibleBounds(s.metrics,cell)
   if !ok{return fmt.Errorf("Neplatná tisknutelná oblast.")}
   saved,ok:=beginPrintClip(dc,visible.left,visible.top,visible.right,visible.bottom)
   if !ok{return fmt.Errorf("Tisknutelnou oblast nelze nastavit.")}
   gdi32.NewProc("SetStretchBltMode").Call(dc,4)
   gdi32.NewProc("SetBrushOrgEx").Call(dc,0,0,0)
   drawn:=drawBitmap(dc,bitmap,p.x,p.y,p.width,p.height)
   restored:=endPrintClip(dc,saved)
   if !restored{return fmt.Errorf("Nastavení tisknutelné oblasti nelze obnovit.")}
   if drawn<=0{return fmt.Errorf("Stránku se nepodařilo vykreslit na tiskárnu.")}
   return nil
  },
  func()error{
   if ok,_,_:=endPage.Call(dc);int32(ok)<=0{return fmt.Errorf("Tiskárna nedokončila aktuální stránku.")}
   return nil
  })
 if err!=nil{
  if renderFailure!=nil{return *renderFailure}
  return operationError(err.Error())
 }
	if ok, _, _ := gdi32.NewProc("EndDoc").Call(dc); int32(ok) <= 0 {
		return operationError("Tiskovou úlohu se nepodařilo dokončit.")
	}
	complete = true
	return response{Status: "ok", Message: fmt.Sprintf("Odesláno do tiskové fronty. PDF stránek: %d; tiskových stran před kopiemi: %d.", len(pages),len(s.sidePlan.sides))}
}
