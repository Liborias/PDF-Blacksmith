package main

import (
 "errors"
 "os"
 "path/filepath"
 "testing"
)
func TestPrintOutputProtection(t *testing.T) {
 dir:=t.TempDir()
 input:=filepath.Join(dir,"input.pdf")
 if err:=os.WriteFile(input,[]byte("original"),0600);err!=nil {t.Fatal(err)}
 info,err:=os.Stat(input);if err!=nil{t.Fatal(err)}
 protected:=[]printProtectedFile{{input,info}}
 if _,err:=inspectPrintOutput(input,protected);!errors.Is(err,errPrintOutputConflict){t.Fatal("source accepted",err)}
 alias:=filepath.Join(dir,"alias.pdf")
 if os.Link(input,alias)==nil {
  if _,err:=inspectPrintOutput(alias,protected);!errors.Is(err,errPrintOutputConflict){t.Fatal("hardlink accepted",err)}
 }
 output:=filepath.Join(dir,"output.pdf")
 target,err:=inspectPrintOutput(output,protected)
 if err!=nil||target.existing!=nil||target.recheck()!=nil{t.Fatal("new target",err)}
 if err:=os.WriteFile(output,[]byte("new"),0600);err!=nil{t.Fatal(err)}
 if !errors.Is(target.recheck(),errPrintOutputChanged){t.Fatal("unapproved overwrite")}
 target,err=inspectPrintOutput(output,protected)
 if err!=nil||target.existing==nil||target.recheck()!=nil{t.Fatal("existing target",err)}
 if err:=os.WriteFile(output,[]byte("changed length"),0600);err!=nil{t.Fatal(err)}
 if !errors.Is(target.recheck(),errPrintOutputChanged){t.Fatal("changed file accepted")}
 for _,name:=range []string{"no.txt","NUL.pdf","file:stream.pdf"} {
  if _,err:=inspectPrintOutput(filepath.Join(dir,name),protected);!errors.Is(err,errPrintOutputInvalid){t.Fatal("invalid target",name,err)}
 }
}
func TestMicrosoftPDFPrinterName(t *testing.T) {
 if !isMicrosoftPDFPrinter("microsoft print to pdf") || isMicrosoftPDFPrinter("HP PDF Laser") {t.Fatal("printer name matching")}
}
