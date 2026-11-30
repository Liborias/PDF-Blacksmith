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
  notice(owner,a.previewCaption("Výběr cílového PDF se nezdařil.","Cannot select output PDF."),0x30);return false
 }
 if path=="" {return false}
 target,err:=inspectPrintOutput(path,protected)
 if err!=nil {
  notice(owner,a.previewCaption("Vyberte jiné cílové PDF. Vstupní ani otevřený dokument nelze přepsat.","Choose another output PDF. Input or open documents cannot be overwritten."),0x30);return false
 }
 if target.existing!=nil && notice(owner,a.previewCaption("Přepsat tento výstupní soubor?","Overwrite this output file?")+"\n\n"+target.path,0x134)!=6 {return false}
 if target.recheck()!=nil {
  notice(owner,a.previewCaption("Cílový soubor se změnil. Vyberte jej znovu.","Output changed. Select it again."),0x30);return false
 }
 s.output=&target
 return true
}

// DEVNAMES offsets are UTF-16 units from the beginning of the locked block.
func legacyPrintDeviceName(handle uintptr) string {
 if handle==0 {return ""}
 size,_,_:=kernel32.NewProc("GlobalSize").Call(handle)
 if size<8 || size>1024*1024 {return ""}
 ptr,_,_:=kernel32.NewProc("GlobalLock").Call(handle)
 if ptr==0 {return ""}
 defer kernel32.NewProc("GlobalUnlock").Call(handle)
 units:=unsafe.Slice((*uint16)(unsafe.Pointer(ptr)),int(size/2))
 offset:=int(units[1])
 if offset<4 || offset>=len(units) {return ""}
 for i:=offset;i<len(units);i++ {
  if units[i]==0 {return syscall.UTF16ToString(units[offset:i])}
 }
 return ""
}
