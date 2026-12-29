package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func checkDocumentPicker(t *testing.T,a *app,path,engine,dir string) {
	t.Helper()
	for _,file:=range []string{"Demo-Bold.ttf","Demo-Italic.ttf"} {
		if err:=os.Remove(filepath.Join(dir,"Microsoft","Windows","Fonts",file));err!=nil {t.Fatal(err)}
	}
	v,p:=a.view,&a.textTool
	v.draft=path
	v.draftInfo,_=os.Stat(path)
	p.model=&textPage{Boxes:map[string]searchRect{"crop":{0,0,612,792}}}
	p.dim=textPoint{612,792}
	p.pick.box="crop"
	ctx,cancel:=context.WithTimeout(context.Background(),25*time.Second)
	defer cancel()
	run:=func(req request) response {
		cmd:=exec.CommandContext(ctx,"python",engine)
		return executeEngineOperation(ctx,cmd,req,nil)
	}
	r:=run(request{Action:"document_font_faces",Input:path,FontPreviews:true})
	if r.Status!="ok" || r.View==nil || len(r.View.DocumentFonts)!=2 {t.Fatal("catalog",r)}
	c:=&p.catalog
	c.tab,c.model,c.path,c.source,c.generation=a.activeTab,p.model,path,v.draftInfo,v.generation
	c.done=make(chan response,1)
	c.done<-r
	a.receiveInlineCatalog(c.serial)
	if len(c.faces)!=2 { t.Fatal("missing document choices",len(c.faces)) }
	var key string
	for k,face:=range c.faces {
		if face.Name=="Demo-Bold" && (len(face.Preview)>0 || a.activateCatalogFace(k)) { t.Fatal("restricted face loaded") }
		if face.Name=="Demo-Italic" { key=k }
	}
	if key=="" || !a.activateCatalogFace(key) {t.Fatal("private font not loaded",key,len(c.faces[key].Preview),c.faces[key].Reasons,getText(a.status))}
	choice:=a.choices[p.font]
	_,matches:=fontMatches(a.pickerFaces(choice),nil,"Demo Italic")
	if len(matches)!=1 || p.fontKeys[matches[0]]!=key || !strings.Contains(choice.names[matches[0]],"PDF") {t.Fatal("filter",matches,key,p.fontKeys[len(p.fontKeys)-2:],choice.names[len(choice.names)-2:])}
	h:=newTestRichEdit(t)
	prev:=p.inline.handle
	p.inline.handle=h
	defer func(){p.inline.handle=prev}()
	p.inline.bounds=searchRect{40,80,160,140}
	style:=inlineTextStyle{font:key,size:14,leading:1.2}
	p.inline.initialStyle=style
	a.loadInlineFrameText("",nil)
	a.formatEmptyTextFrame(inlineTextRun{Font:key,Size:14},inlineBaseMask|inlineExtraMask)
	sendMessage.Call(h,0x102,'A',1)
	frame:=inlineTextFrame{newBounds:&p.inline.bounds,editable:true}
	req:=a.inlineBlockRequest(&frame,style)
	f:=c.faces[key]
	if req.Font!=f.Alias || len(req.Block.Runs)!=1 || req.Block.Runs[0].Font!=f.Alias {t.Fatalf("alias: %+v",req)}
	out:=filepath.Join(dir,"offline.pdf")
	result:=run(request{Action:"text_edit",Input:path,Output:out,TextEdit:req,PageLocal:true,View:&viewRequest{Page:1}})
	if result.Status!="ok" {t.Fatal("offline edit",result)}
	verify:="import pikepdf as p,sys,hashlib; d=p.open(sys.argv[1]); fonts=[f for _,f in d.pages[0].Resources.Font.items() if str(f.BaseFont)=='/Demo-Italic']; assert len(fonts)==1; assert 'PBFace-'+hashlib.sha256(fonts[0].DescendantFonts[0].FontDescriptor.FontFile2.read_bytes()).hexdigest()[:40]==sys.argv[2]"
	if output,err:=exec.CommandContext(ctx,"python","-c",verify,out,f.Alias).CombinedOutput();err!=nil {t.Fatal(err,string(output))}
	v.generation++
	if a.activateCatalogFace(key) {t.Fatal("stale registration")}
	a.clearInlineFonts()
	if len(c.faces)!=0 || len(p.inline.fontHandles)!=0 || len(p.fontKeys)!=len(p.fonts) { t.Fatal("catalog survived clear") }
}

func TestInlineIndependentToolbarIDs(t *testing.T) {
	seen:=map[int]bool{}
	for _,id:=range []int{idWorkspaceMode,idPageNotes,idWorkspaceEdit} {
		if seen[id] || id>=idMagnet && id<=idDividerSnap {t.Fatal("command collision",id)}
		seen[id]=true
	}
}
