package main

import (
 "fmt"
 "path/filepath"
 "runtime"
 "strings"
 "syscall"
 "unicode/utf16"
 "unsafe"
)

// Dedicated modal save picker owned by the print dialog, not the disabled
// main window. Overwrite confirmation follows identity checks below.
func choosePrintPDFPath(owner uintptr,suggestion string) (string,error) {
 buffer:=make([]uint16,32768)
 copy(buffer,utf16.Encode([]rune(suggestion)))
 filter:=utf16.Encode([]rune("PDF (*.pdf)\x00*.pdf\x00\x00"))
 ext:=syscall.StringToUTF16Ptr("pdf")
 dialog:=openFileName{owner:owner,filter:uintptr(unsafe.Pointer(&filter[0])),filterIndex:1,
 file:uintptr(unsafe.Pointer(&buffer[0])),maxFile:uint32(len(buffer)),
 defExt:uintptr(unsafe.Pointer(ext)),flags:0x80000|0x800|0x8|0x4}
 dialog.size=uint32(unsafe.Sizeof(dialog))
 ok,_,_:=chooseSave.Call(uintptr(unsafe.Pointer(&dialog)))
 runtime.KeepAlive(buffer);runtime.KeepAlive(filter);runtime.KeepAlive(ext)
 if ok==0 {
  if code,_,_:=dialogError.Call();code!=0{return "",fmt.Errorf("GetSaveFileNameW: %d",code)}
  return "",nil
 }
 return syscall.UTF16ToString(buffer),nil
}

func (a *app) confirmPrintPDFOutput(owner uintptr,s *printSession) bool {
 protected:=[]printProtectedFile{{s.req.Input,s.original},{a.view.path,a.view.original},{a.view.draft,a.view.draftInfo}}
 for _,tab:=range a.tabs {
  c:=a.contentOf(tab)
  protected=append(protected,printProtectedFile{c.path,c.original},printProtectedFile{c.draft,c.draftInfo})
 }
 base:=a.view.path
 if base=="" {base=s.req.Input}
 suggestion:=strings.TrimSuffix(base,filepath.Ext(base))+"-print.pdf"
 path,err:=choosePrintPDFPath(owner,suggestion)
 if err!=nil {
  notice(owner,a.uiText(uiMessage("win32.PrintDialog.CannotSelectOutputPDF")),0x30);return false
 }
 if path=="" {return false}
 target,err:=inspectPrintOutput(path,protected)
 if err!=nil {
  notice(owner,a.uiText(uiMessage("win32.PrintDialog.ChooseAnotherOutputPDFInputOrOpenDocumentsCannotBe")),0x30);return false
 }
 if target.existing!=nil && notice(owner,a.uiText(uiMessage("win32.PrintDialog.OverwriteThisOutputFile"))+"\n\n"+target.path,0x134)!=6 {return false}
 if target.recheck()!=nil {
  notice(owner,a.uiText(uiMessage("win32.PrintDialog.OutputChangedSelectItAgain")),0x30);return false
 }
 s.output=&target
 return true
}
