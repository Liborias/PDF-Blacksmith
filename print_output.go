package main

import (
 "errors"
 "os"
 "path/filepath"
 "strings"
)

var errPrintOutputConflict=errors.New("output conflicts with an open document")
var errPrintOutputChanged=errors.New("output changed after confirmation")
var errPrintOutputInvalid=errors.New("invalid PDF output")

type printProtectedFile struct {
 path string
 info os.FileInfo
}
type printOutputTarget struct {
 path string
 existing os.FileInfo
 protected []printProtectedFile
}

func isMicrosoftPDFPrinter(name string) bool {
 return strings.EqualFold(name,"Microsoft Print to PDF")
}

// Canonicalize the parent, but refuse symlink/reparse-like targets rather
// than silently writing through an alias. Existing hardlinks are checked
// by identity, not only by spelling.
func inspectPrintOutput(path string,protected []printProtectedFile) (printOutputTarget,error) {
 var result printOutputTarget
 if path=="" || !strings.EqualFold(filepath.Ext(path),".pdf") {return result,errPrintOutputInvalid}
 absolute,err:=filepath.Abs(path)
 if err!=nil {return result,err}
 name:=filepath.Base(absolute)
 if strings.ContainsAny(name,":\x00") || strings.HasSuffix(name,".") || strings.HasSuffix(name," ") {return result,errPrintOutputInvalid}
 stem:=strings.ToUpper(strings.SplitN(name,".",2)[0])
 switch stem {
 case "CON","PRN","AUX","NUL","COM1","COM2","COM3","COM4","COM5","COM6","COM7","COM8","COM9","LPT1","LPT2","LPT3","LPT4","LPT5","LPT6","LPT7","LPT8","LPT9":
  return result,errPrintOutputInvalid
 }
 parent,err:=filepath.EvalSymlinks(filepath.Dir(absolute))
 if err!=nil {return result,err}
 pi,err:=os.Stat(parent)
 if err!=nil || !pi.IsDir() {return result,errPrintOutputInvalid}
 path=filepath.Join(parent,name)
 existing,err:=os.Lstat(path)
 if err!=nil && !os.IsNotExist(err) {return result,err}
 if err==nil && !existing.Mode().IsRegular() {return result,errPrintOutputInvalid}
 for _,p:=range protected {
  if p.path=="" {continue}
  abs,e:=filepath.Abs(p.path)
  if e==nil && strings.EqualFold(abs,path) {return result,errPrintOutputConflict}
  canonical,e:=filepath.EvalSymlinks(p.path)
  if e==nil && strings.EqualFold(canonical,path) {return result,errPrintOutputConflict}
  if existing!=nil {
   if p.info!=nil && os.SameFile(existing,p.info) {return result,errPrintOutputConflict}
   if live,e:=os.Stat(p.path);e==nil && os.SameFile(existing,live) {return result,errPrintOutputConflict}
  }
 }
 return printOutputTarget{path:path,existing:existing,protected:append([]printProtectedFile(nil),protected...)},nil
}

// Recheck the approved target immediately before StartDoc. No new file
// or changed/replaced existing file may be silently overwritten.
func (t printOutputTarget) recheck() error {
 live,err:=inspectPrintOutput(t.path,t.protected)
 if err!=nil {return err}
 if !strings.EqualFold(live.path,t.path) || (live.existing==nil)!=(t.existing==nil) {return errPrintOutputChanged}
 if live.existing!=nil && (!os.SameFile(live.existing,t.existing) || live.existing.Size()!=t.existing.Size() || !live.existing.ModTime().Equal(t.existing.ModTime())) {return errPrintOutputChanged}
 return nil
}
