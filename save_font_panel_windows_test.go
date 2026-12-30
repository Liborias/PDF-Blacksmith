package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestSaveFontDecisions(t *testing.T) {
	row := saveFontRow{Name:"Demo\nBold", Used:true, Subset:saveFontStatus{"confirm", []string{"restricted","no_subsetting"}}, Full:saveFontStatus{Status:"unavailable"}}
	r := saveFontReport{Fonts:[]saveFontRow{row}}
	for _, l := range []uiLocale{uiCzech,uiEnglish} {
		text := r.summary(l)
		if !strings.Contains(text,"Demo Bold") || !strings.Contains(text,l.text("win32.FontCheck.Missing")) || strings.Contains(text,"Demo\n") { t.Fatal(text) }
		calls := 0
		ask := func(s string) fontDecision {
			calls++
			if !strings.Contains(s,l.text("win32.FontCheck.restricted")) { t.Fatal(s) }
			if calls == 1 { return fontProceed }
			return fontCancel
		}
		if decideFontEmbedding(l,r.Fonts,true,ask)!=fontEdit || calls!=0 ||
			decideFontEmbedding(l,r.Fonts,false,ask)!=fontProceed ||
			decideFontEmbedding(l,r.Fonts,false,ask)!=fontCancel || calls!=2 { t.Fatal(calls) }
	}
}

func TestSaveFontDialog(t *testing.T) {
	owner := newTestRichEdit(t)
	for _, want := range []fontDecision{fontProceed,fontEdit,fontCancel} {
		var initial, enabled, reset, content bool
		proc := syscall.NewCallback(func(h,m,w,p uintptr) uintptr {
			result := fontDialogMessage(h,m,w,p)
			if m == 0x0110 {
				item := func(id uintptr) uintptr {
					handle,_,_ := user32.NewProc("GetDlgItem").Call(h,id)
					return handle
				}
				active := func() bool {
					v,_,_ := user32.NewProc("IsWindowEnabled").Call(item(fontProceedID))
					return v != 0
				}
				initial = !active()
				content = getText(item(fontListID))=="Demo"
				click := func() { sendMessage.Call(item(fontAckID),0x00f5,0,0) }
				click()
				enabled = active()
				click()
				reset = !active()
				click()
				id := uintptr(2)
				if want == fontProceed { id = fontProceedID }
				if want == fontEdit { id = fontEditID }
				postMessage.Call(h,wmCommand,id,0)
				postMessage.Call(h,wmClose,0,0)
			}
			return result
		})
		got := showFontDialog(owner,uiCzech,"Demo",proc)
		if !initial || !enabled || !reset || !content || got != want { t.Fatal(initial, enabled, reset, content, got, want) }
	}
}

func TestSaveFontStale(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	p := saveFontPanel{cancel:cancel, serial:4, done:make(chan response,1)}
	old := p.done
	p.clear()
	old <- response{Status:"ok"}
	if ctx.Err()==nil || p.done!=nil || p.serial==4 { t.Fatal("stale scan") }
	a := &app{}
	a.saveAs.fonts = p
	a.receiveSaveFonts(4)
	if a.confirmSaveFonts(nil,false)!=fontCancel { t.Fatal("no current document") }
}

func TestWin32SaveFontEngine(t *testing.T) {
	path := filepath.Join(t.TempDir(),"fonts.pdf")
	ctx, cancel := context.WithTimeout(context.Background(),60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx,"python","-c","import pikepdf as p,sys; d=p.Pdf.new(); x=d.add_blank_page(); x.Resources=p.Dictionary(Font=p.Dictionary(F=p.Dictionary(Type=p.Name.Font,Subtype=p.Name.Type1,BaseFont=p.Name.Helvetica))); x.Contents=d.make_stream(b'BT /F 12 Tf (Hello) Tj ET'); d.save(sys.argv[1])",path)
	if output, err := cmd.CombinedOutput(); err!=nil { t.Fatal(err,string(output)) }
	cmd = exec.CommandContext(ctx,"python",os.Getenv("BLACKSMITH_TEST_C5"))
	res := executeEngineOperation(ctx,cmd,request{Action:"save_font_inventory",Input:path},nil)
	if res.Status!="ok" || res.View==nil || res.View.FontInventory==nil { t.Fatal(res) }
	report := res.View.FontInventory
	if len(report.Fonts)!=1 || !report.Fonts[0].Used || !strings.Contains(report.summary(uiCzech),"Helvetica") { t.Fatal(report) }
}

func TestSaveFontPreviewDialog(t *testing.T) {
 owner:=newTestRichEdit(t)
 pixels:=make([]byte,1200*148*4)
 sample:=swapSample{Width:1200,Height:148,Before:pixels,After:pixels,Marks:[]int{22},Overlaps:1}
 for _,answer:=range []uintptr{2,swapApply}{
  d:=swapPreviewDialog{locale:uiCzech,summary:"Demo",preview:&swapPreview{Page:3,Overlaps:2,Samples:[]swapSample{sample,sample}}}
  var advanced,painted bool
  callback:=syscall.NewCallback(func(h,m,w,p uintptr)uintptr{
   result:=swapPreviewMessage(h,m,w,p)
   if m==0x2b && w==swapResult {painted=result==1}
   if m==0x110{
    sendMessage.Call(h,wmCommand,swapNext,0)
    advanced=d.index==1
    sendMessage.Call(h,wmCommand,swapPrev,0)
    user32.NewProc("ShowWindow").Call(h,5)
    user32.NewProc("RedrawWindow").Call(h,0,0,0x181)
    postMessage.Call(h,wmCommand,answer,0)
    postMessage.Call(h,wmClose,0,0)
   }
   return result
  })
  if d.show(owner,callback)!=(answer==swapApply)||!advanced||d.index!=0||!painted {t.Fatal("preview",answer,advanced,d.index,painted)}
 }
 sample.Before=nil
 if (&swapPreview{Page:1,Samples:[]swapSample{sample}}).valid(){t.Fatal("accepted truncated image")}
}

func TestSaveFontRedactionDialog(t *testing.T) {
 owner:=newTestRichEdit(t)
 s:=&redactionReport{Width:400,Height:100,Image:make([]byte,400*100*4),Count:9,Bands:2,Verified:true,Extra:true}
 painted:=false
 callback:=syscall.NewCallback(func(h,m,w,p uintptr)uintptr{
  result:=redactionMessage(h,m,w,p)
  if m==0x2b && w==redactionImage {painted=result==1}
  if m==0x110{
   user32.NewProc("ShowWindow").Call(h,5)
   user32.NewProc("RedrawWindow").Call(h,0,0,0x181)
   postMessage.Call(h,wmClose,0,0)
  }
  return result
 })
 if !s.show(owner,uiCzech,callback)||!painted||activeRedaction!=nil {t.Fatal("redaction preview")}
 s.Plan=string(make([]byte,64))
 apply:=syscall.NewCallback(func(h,m,w,p uintptr)uintptr{
  if m==0x110{
   postMessage.Call(h,wmCommand,redactionSave,0)
   postMessage.Call(h,wmClose,0,0)
  }
  return redactionMessage(h,m,w,p)
 })
 if !s.show(owner,uiCzech,apply)||!s.save{t.Fatal("save request")}
 s.Protected=true
 if !s.show(owner,uiCzech,apply)||s.save{t.Fatal("protected copy")}
 s.Image=nil
 if s.show(owner,uiCzech,callback){t.Fatal("accepted truncated image")}
}
