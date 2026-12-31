package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Run in its own test process because the Win32 workspace registers window classes.
func TestWin32SubsetCopy(t *testing.T) {
	engine := os.Getenv("BLACKSMITH_TEST_C5")
	if engine=="" { t.Skip("requires the integrated Windows PDF runtime") }
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA",dir)
	t.Setenv("APPDATA",dir)
	instance,_,_ := kernel32.NewProc("GetModuleHandleW").Call(0)
	old := window
	defer func(){ window=old }()
	a:=newWorkspaceApp(instance,96,96)
	window=a
	if !a.create() { t.Fatal("workspace") }
	defer destroyWindow.Call(a.window)
	a.leaveHome()
	a.activeTab=&documentTab{}
	tab:=a.activeTab
	a.tabs=[]*documentTab{tab}
	v:=a.view
	v.path=filepath.Join(dir,"Originál.pdf")
	v.draft=filepath.Join(dir,"Draft.pdf")
	target:=filepath.Join(dir,"Kopie.pdf")
	makePDF := "import sys; sys.path.insert(0,'tests'); from check_save_font_plan import SaveFontPlan; from pathlib import Path; s=SaveFontPlan(); s.path=Path(sys.argv[1]); s.fixture(); s.path=Path(sys.argv[2]); s.fixture(flags=2); import os; f=Path(os.environ['LOCALAPPDATA'])/'Microsoft'/'Windows'/'Fonts'; f.mkdir(parents=True,exist_ok=True); from check_save_font_plan import program; (f/'Demo-Bold.ttf').write_bytes(program(flags=2)); import io; from fontTools.ttLib import TTFont; italic=TTFont(io.BytesIO(program(style='Italic'))); [table.cmap.update({32:'B'}) for table in italic['cmap'].tables if table.isUnicode()]; os2=italic['OS/2']; os2.usWinAscent=os2.sTypoAscender=800; os2.usWinDescent=200; os2.sTypoDescender=-200; os2.ulCodePageRange1=1; os2.fsSelection=64; italic.save(f/'Demo-Italic.ttf')"
	if out,err:=exec.Command("python","-c",makePDF,v.path,v.draft).CombinedOutput();err!=nil { t.Fatal(err,string(out)) }
	v.original,_=os.Stat(v.path)
	v.draftInfo,_=os.Stat(v.draft)
	v.order,v.rotations=[]int{1},[]int{90}
	v.sizes=[]map[string][2]float64{{"media":{612,792},"crop":{612,792}}}
	v.geometry=decodeReaderGeometry(nil,v.sizes)
	v.running=true // The test drives the save worker, not the independent screen reader.
	a.documentTools=true
	v.savedOrder,v.savedRotations=[]int{1},[]int{0}
	a.mode,a.tool=idSaveDocumentAs,idFileTab
	a.saveAs.reset(a)
	a.saveAs.refresh(a)
	if a.saveAs.scope!=keepEmbedding { t.Fatal("subset by default") }
	checkInlineOptions(t,a)
	if _,err:=os.Stat(target); !os.IsNotExist(err) { t.Fatal("Apply wrote a file") }
	command:=func(ctx context.Context,args ...string)(*exec.Cmd,error){
		return exec.CommandContext(ctx,"python",append([]string{engine},args...)...),nil
	}
	a.startSubsetCopy(func()string{return ""},command)
	if a.busy || a.saveAs.job!=nil { t.Fatal("picker cancellation") }
	for test,scope:=range []saveEmbedding{usedCharacters,usedFaces,usedFamilies,usedFamilies} {
	if test==1 {
		a.saveAs.fonts.key=a.currentFontKey()
		a.saveAs.populateFaces(a,&saveFontReport{Checks:[]faceCheck{{Name:"Demo-Bold",Status:"confirm"}}})
		a.command(idFaceScope+1,0)
		if a.saveAs.scope!=usedFaces {t.Fatal("face selection")}
	}
	if test==2 {a.command(idFaceReset,0)}
	if test==3 {
		a.choices[a.saveAs.policy].selectIndex(1)
		a.choices[a.saveAs.variant].selectIndex(1)
		a.command(idSaveVariant,1)
		v.guides.init()
		v.guides.groups=[]layoutGuideGroup{{ID:7,Source:1,Name:"Sloupec č. 1",Collapsed:true}}
		v.guides.guides=[]layoutGuide{{ID:9,Source:1,Coordinate:123.75,Axis:guidePDFY,Group:7,Color:layoutGuideColor{1,2,3},Locked:true}}
	}
	a.saveAs.scope=scope
	a.saveAs.refresh(a)
	if getText(a.saveAs.summary)!=a.uiText(embeddingChoices[scope.index()].label) { t.Fatal("wrong summary") }
	for _,decision:=range []fontDecision{fontCancel,fontProceed} {
		a.startSubsetCopy(func()string{return target},command)
		j:=a.saveAs.job
		if !a.busy || j==nil { t.Fatal("job not started",getText(a.saveAs.report)) }
		if scope==usedFamilies {
			select {
			case q:= <-j.questions:
				if !q.overview || len(q.rows)!=2 || !q.rows[0].Used || q.rows[1].Used ||
					q.rows[0].Full.Status!="confirm" || !strings.Contains(familyReport(a.uiLocale,q.rows),"Demo-Italic") { t.Fatal(q.rows) }
				q.answer<-decision
			case result:= <-a.results: t.Fatal("no overview",result)
			case <-time.After(35*time.Second): t.Fatal("overview timeout")
			}
		}
		if scope!=usedFamilies || decision==fontProceed {
		select {
		case q:= <-j.questions:
			if q.overview || len(q.rows)!=1 || q.rows[0].Name!="Demo-Bold" || !a.subsetCurrent(j) { t.Fatal("wrong confirmation",q.rows) }
			if scope!=usedCharacters && q.rows[0].Full.Status!="confirm" || scope==usedCharacters && q.rows[0].Subset.Status!="confirm" { t.Fatal(q.rows) }
			q.answer<-decision
		case result:= <-a.results: t.Fatal("no prompt",result)
		case <-time.After(35*time.Second): t.Fatal("prompt timeout")
		}
		}
		select {
		case result:= <-a.results:
			a.finish(result)
			if a.busy || a.activeTab!=tab || a.view!=v || !v.changed() || !v.sourceUnchanged() || v.rotations[0]!=90 {
				t.Fatal("document changed",result)
			}
			if decision==fontCancel {
				if _,err:=os.Stat(target);!os.IsNotExist(err) || result.Status!="cancel" { t.Fatal(result,err) }
			} else if result.Status!="ok" || !strings.Contains(getText(a.saveAs.report),target) { t.Fatal(result,getText(a.saveAs.report)) }
		case <-time.After(35*time.Second): t.Fatal("writer timeout")
		}
	}
	verify := "import pikepdf as p,sys,io; from fontTools.ttLib import TTFont; d=p.open(sys.argv[1]); x=d.pages[0]; assert x.obj.Rotate==90; f=TTFont(io.BytesIO(x.Resources.Font.F.FontDescriptor.FontFile2.read_bytes())); assert f['maxp'].numGlyphs==int(sys.argv[2]) and f['OS/2'].fsType==2"
	if scope==usedFamilies { verify+="; assert len(d.Root.PBFontFamilies.Faces)==2" }
	count:="2"
	if scope!=usedCharacters { count="3" }
	if out,err:=exec.Command("python","-c",verify,target,count).CombinedOutput();err!=nil { t.Fatal(err,string(out)) }
	if test==3 {
		ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second)
		defer cancel()
		r:=executeEngineOperation(ctx,exec.CommandContext(ctx,"python",engine),request{Action:"describe",Input:target},nil)
		if r.Status!="ok" || r.View==nil || r.View.GuideData==nil { t.Fatal("guides missing",r) }
		state:=restoredGuideData(*r.View.GuideData,len(r.View.Sizes))
		if len(state.guides)!=1 || len(state.groups)!=1 || state.groups[0].Name!="Sloupec č. 1" ||
			state.guides[0].Group!=state.groups[0].ID || !state.guides[0].Locked || state.guides[0].Coordinate!=123.75 ||
			state.guides[0].Axis!=guidePDFY || state.guides[0].Color!=(layoutGuideColor{1,2,3}) { t.Fatal("guide state",state) }
		if id,ok:=state.add(1,guidePDFX,10); !ok || id==state.guides[0].ID { t.Fatal("edit after open") }
		// Exercise the shared backing array used by the initial font combo.
		p:=&a.textTool
		names:=make([]string,len(p.fonts),len(p.fonts)+8)
		copy(names,p.fonts)
		p.fonts,p.fontKeys,a.choices[p.font].names=names,names,names
		checkSwapPicker(t,a,target,engine)
		checkDocumentPicker(t,a,target,engine,dir)
	}
	if err:=os.Remove(target);err!=nil { t.Fatal(err) }
	}
	a.saveAs.reset(a)
	if a.saveAs.scope!=keepEmbedding || a.saveAs.extended(a) { t.Fatal("options persisted") }
 checkTextPanelWorkflow(t,a,dir,command)
}

func TestSaveFontTargetIdentity(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir,"verified.pdf")
	if !sameSubsetOutput(path,path) || sameSubsetOutput(path,filepath.Join(dir,"other.pdf")) ||
		sameSubsetOutput(path,filepath.Join(t.TempDir(),"verified.pdf")) { t.Fatal("wrong output identity") }
}

// Feed real engine responses through the native picker without accepting a change.
func checkSwapPicker(t *testing.T, a *app, path, engine string) {
	t.Helper()
	ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
	defer cancel()
	req:=request{Action:"font_replacement_check",Input:path,SwapOrder:[]int{1}}
	run:=func() response {
		r:=executeEngineOperation(ctx,exec.CommandContext(ctx,"python",engine),req,nil)
		if r.Status!="ok" || r.View==nil || r.View.Swap==nil { t.Fatal("check",r) }
		return r
	}
	r:=run()
	if len(r.View.Swap.Sources)!=1 || r.View.Swap.Sources[0].Name!="Demo-Bold" { t.Fatal(r.View.Swap.Sources) }
	place(a.window,0,0,1200,820)
	choice:=a.choices[a.textTool.font]
	before:=choice.index
	oldMode,oldTool:=a.mode,a.tool
	a.mode,a.tool=idTextTab,idTextTab
	a.updateTextActions()
	a.command(idPanelReplaceFace,0)
	if a.fontPicker==nil || a.fontPicker.swap==nil { t.Fatal("panel replacement without inline selection") }
	if a.fontPicker.swap.priority!="width" {t.Fatal("missing width preference")}
	a.fontPicker.swap.stop()
	a.mode,a.tool=oldMode,oldTool
	defer a.closeFontPicker(-1)
	p:=a.fontPicker
	src,file:=a.view.readSource()
	s:=&faceCheckSession{tab:a.activeTab,path:src,file:file,generation:a.view.generation,
		order:a.view.order,serial:789,done:make(chan response,1)}
	p.swap=s
	if p.footer==0 || !s.current(a) { t.Fatal("picker context") }
	s.done<-r
	a.receiveFaceCheck(s.serial)
	setText(p.edit,"Demo-Bold")
	if len(p.matches)!=1 { t.Fatal(p.matches) }
	sendMessage.Call(p.hwnd,0x201,0,uintptr(p.top+2)<<16)
	if s.source!="Demo-Bold" { t.Fatal("selection",s.source) }
	req.SwapSource,req.SwapPriority=s.source,"height"
	s.priority="height"
	s.done=make(chan response,1)
	s.done<-run()
	a.receiveFaceCheck(s.serial)
	setText(p.edit,"Demo-Italic")
	if len(p.matches)!=1 { t.Fatal("replacement",p.matches) }
	req.SwapSource,req.SwapTarget=s.source,p.faces[p.matches[0]].key
	req.SwapPreview=1
	report:=run().View.Swap
	if !report.Preview.valid() { t.Fatal("missing line comparison") }
	req.SwapPreview=0
	if !report.Ready || report.Required!=1 || report.Selected.Count!=1 { t.Fatalf("%+v",report) }
	sendMessage.Call(p.hwnd,0x201,0,uintptr(p.height-5)<<16)
	if s.source!="" || choice.index!=before { t.Fatal("changed inline face") }
	a.closeFontPicker(-1)
	v:=a.view
	req.Input=v.draft
	report=run().View.Swap
	if !report.Ready || report.PlanID=="" { t.Fatal("missing confirmation plan") }
	req.SwapPlanID,req.Action,req.PageLocal=report.PlanID,"text_edit",true
	req.Output=filepath.Join(t.TempDir(),"swap.pdf")
	res:=executeEngineOperation(ctx,exec.CommandContext(ctx,"python",engine),req,nil)
	old:=v.draft
	if res.Status!="ok" || !a.applyDocumentDraft(req,res) { t.Fatal("apply replacement",res) }
	if v.draft!=req.Output || len(v.history)!=1 || v.rotations[0]!=90 { t.Fatal("draft history") }
	v.undo()
	if v.draft!=old || v.rotations[0]!=90 || len(a.activeTab.redo)!=1 { t.Fatal("undo replacement") }
	a.redoDocument()
	if v.draft!=req.Output { t.Fatal("redo replacement") }
	v.undo()
}
