package main

import (
	"context"
    "encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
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
 checkItalicInsertion(t,a,dir)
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

// Use the existing isolated Win32 workspace and the same C5 process as Save As.
// Only the file picker destination and the engine launcher are substituted.
func checkTextPanelWorkflow(t *testing.T, a *app, dir string, command func(context.Context, ...string) (*exec.Cmd, error)) {
	t.Helper()
	v, p := a.view, &a.textTool.tools
	oldCommand, oldPicker, oldSave := newOperationCommand, chooseDocumentCopy, saveToolsProc
	defer func() {
		p.stop()
		newOperationCommand, chooseDocumentCopy, saveToolsProc = oldCommand, oldPicker, oldSave
	}()
	newOperationCommand = func(ctx context.Context, args ...string) (*exec.Cmd, error) {
		cmd, err := command(ctx, args...)
		if err == nil && cmd.SysProcAttr == nil {
			cmd.SysProcAttr = &syscall.SysProcAttr{}
		}
		return cmd, err
	}
	a.workDir = filepath.Join(dir, "edits")
	if err := os.MkdirAll(a.workDir, 0700); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dir, "Text.pdf")
	copyPath := filepath.Join(dir, "Text-copy.pdf")
	create := "import pikepdf as p,sys; d=p.open(sys.argv[1]); d.pages[0].Contents=d.make_stream(b'BT /F 12 Tf 72 720 Td (AAA) Tj 37 0 Td (AA) Tj 0 -36 Td (AA) Tj ET'); d.add_blank_page(page_size=(612,792)); d.save(sys.argv[2])"
	if out, err := exec.Command("python", "-c", create, v.path, source).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	original, _ := os.ReadFile(source)
	v.path, v.draft, v.draftInfo = source, "", nil
	v.original, _ = os.Stat(source)
	v.order, v.savedOrder = []int{1,2}, []int{1,2}
	v.rotations, v.savedRotations = []int{0,0}, []int{0,0}
	v.sizes = append(v.sizes[:1], v.sizes[0])
	v.geometry = decodeReaderGeometry(nil,v.sizes)
	v.page = 0
	v.history = nil
	v.guides = layoutGuideState{}
	tab := a.activeTab
	tab.button = a.button("Text", idSelectDocumentTab, 0, 0, 1, 0)
	tab.close = a.button("×", idClosePDF, 0, 0, 1, 0)
	other := &documentTab{content: v.documentContent, tool: idBrowseTab, mode: idBrowseTab, selection: -1}
	other.content.path = filepath.Join(dir, "Other.pdf")
	if err := os.WriteFile(other.content.path, original, 0600); err != nil {
		t.Fatal(err)
	}
	other.content.original, _ = os.Stat(other.content.path)
	other.button = a.button("Other", idSelectDocumentTab, 0, 0, 1, 0)
	other.close = a.button("×", idClosePDF, 0, 0, 1, 0)
	a.tabs = append(a.tabs, other)
	moveWindow.Call(a.window, 0, 0, 1380, 960, 1)
	user32.NewProc("ShowWindow").Call(a.window, 5)
	a.activateFrom(idTextTab, toolExplicit)
	click := func(h uintptr) {
		t.Helper()
		if enabled, _, _ := user32.NewProc("IsWindowEnabled").Call(h); h == 0 || enabled == 0 {
			t.Fatal("disabled", getText(h), getText(p.status))
		}
		sendMessage.Call(h, 0xf5, 0, 0) // BM_CLICK
	}
	focus := func(h uintptr) {
		t.Helper()
		if actual, _, _ := user32.NewProc("GetFocus").Call(); actual != h {
			t.Fatal("focus moved", getText(h), getText(actual))
		}
	}
	waitPanel := func(want string) {
		t.Helper()
		if p.done == nil {
			t.Fatal("no scan", p.mode, p.unique, getText(p.query))
		}
		deadline := time.Now().Add(12 * time.Second)
		for len(p.done) == 0 && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		if len(p.done) == 0 {
			t.Fatal("timeout", want)
		}
		a.receiveTextPanel(p.serial)
	}
	waitTerms := func(want string) {
		t.Helper()
		waitPanel(want)
		if len(p.terms) == 0 || p.terms[0].Word != want {
			t.Fatal("terms", want, p.terms, getText(p.status))
		}
	}
	// Earlier subset tests consumed their results directly. Remove their
	// notifications before entering a native dialog with its own message loop.
	var msg winMessage
	takeCompletion := func() bool {
		ok, _, _ := user32.NewProc("PeekMessageW").Call(uintptr(unsafe.Pointer(&msg)), a.window, wmJobFinished, wmJobFinished, 1)
		return ok != 0
	}
	for takeCompletion() {
	}
	finish := func(expectCollision ...bool) {
		t.Helper()
		if !a.busy {
			t.Fatal("job not started", getText(a.textTool.report))
		}
		select {
		case result := <-a.results:
			deadline := time.Now().Add(2 * time.Second)
			for !takeCompletion() {
				if time.Now().After(deadline) {
					t.Fatal("missing WM_JOB_FINISHED")
				}
				time.Sleep(time.Millisecond)
			}
			if len(expectCollision)>0 {
                if result.Status!="error" || result.Collision==nil || p.collisionIndex(a,result.Collision)<0 {
                    t.Fatal("missing collision",result)
                }
            } else if result.Status!="ok" {t.Fatal(a.pending.Action,result.Message)}
			a.finish(result)
		case <-time.After(14 * time.Second):
			t.Fatal("job timed out", a.pending.Action)
		}
	}
	inspectHits := func() {
		t.Helper()
		click(p.all)
		deadline := time.Now().Add(12 * time.Second)
		for v.search.task != nil && time.Now().Before(deadline) {
			ok, _, _ := user32.NewProc("PeekMessageW").Call(uintptr(unsafe.Pointer(&msg)), a.window, wmSearchUpdate, wmSearchUpdate, 1)
			if ok != 0 {
				v.receiveSearch(<-v.search.events)
			} else {
				time.Sleep(10 * time.Millisecond)
			}
		}
		if p.unique || v.search.completed == nil || len(v.search.rows) == 0 || p.rows[0].state != 1 {
			t.Fatal("missing full text results", p.queryText, getText(p.status), v.search.query)
		}
		click(p.rows[0].label)
		if !v.search.selectedValid || v.search.selectedRow != 0 {
			t.Fatal("occurrence navigation")
        }
        click(p.rows[0].restore)
        click(p.bulk)
        if !p.entries[0].term.Black || !p.entries[0].term.marked {t.Fatal("missing selected occurrence")}
        click(p.rows[0].black)
        click(p.rows[0].restore)
        click(p.rows[0].replace)
        if !p.entries[0].term.replacing {t.Fatal("missing occurrence replacement")}
        click(p.rows[0].replace)
		                oldVerify:=runOCRVerification
        defer func(){runOCRVerification=oldVerify}()
        runOCRVerification=func(ctx context.Context,req request)response{
            return response{Status:"ok",View:&viewResponse{OCRCheck:&ocrCheckResult{OK:true,Message:"Checked",Changes:req.OCRVerify.Rects}}}
        }
        checkResult:=func(){
            t.Helper()
            until:=time.Now().Add(3*time.Second)
            for len(p.done)==0 {
                if time.Now().After(until){t.Fatal("OCR verification timeout")}
                time.Sleep(time.Millisecond)
            }
            a.receiveTextPanel(p.serial)
            if p.cursor.check==nil || !p.cursor.check.OK {t.Fatal("OCR verification missing")}
        }
oldRun:=runOCRPage
        defer func(){runOCRPage=oldRun}()
        query:=p.queryText
        runOCRPage=func(ctx context.Context,req request)response{
            number:=req.View.Page
            page:=&searchPage{Number:number, Boxes:map[string]searchRect{"crop":{0,0,612,792}},Hits:[]searchHit{{Text:query+"X",Rects:[]searchRect{{20,30,40,44}}}}}
            hit := &page.Hits[0]
            hit.VectorState = "likely"
            if number == 2 { hit.VectorState = "review" }
            hit.VectorRects = []searchRect{{20,30,29,44},{31,30,40,44}}
            hit.VectorIDs = []string{"1","2"}
            return response{Status:"ok",View:&viewResponse{OCRPage:page}}
        }
        receive:=func(){
            t.Helper()
            until:=time.Now().Add(3*time.Second)
            for len(p.ocr.done)==0 {
                if time.Now().After(until){t.Fatal("OCR timeout")}
                time.Sleep(time.Millisecond)
            }
            a.receiveOCRIndex(p.ocr.serial)
        }
        a.toggleOCRIndex(false)
        receive()
        if p.total!=len(v.search.rows)+1 || len(p.ocr.rows)!=1 {t.Fatal("mixed OCR results",p.total,p.ocr.position,p.queryText)}
        click(p.rows[0].label)
        if len(p.occurrenceRects(v,v.order[v.page]))!=1 {t.Fatal("OCR highlight")}
        a.toggleOCRIndex(false)
        if len(p.ocr.pages)!=0 || p.total!=len(v.search.rows) || len(p.occurrenceRects(v,v.order[v.page]))!=0 {t.Fatal("disable OCR")}
        a.toggleOCRIndex(true)
        receive()
        if len(p.ocr.rows)!=1 || !strings.Contains(getText(p.status),"1/2"){t.Fatal("OCR progress",getText(p.status))}
        stale:=p.ocr.serial
        a.toggleOCRIndex(true)
        a.toggleOCRIndex(true)
        a.receiveOCRIndex(stale)
        if len(p.ocr.pages)!=0 || p.ocr.done==nil {t.Fatal("stale OCR response")}
        receive()
        receive()
        if p.ocr.done!=nil || len(p.ocr.rows)!=2 || p.total!=len(v.search.rows)+2 {t.Fatal("OCR all pages")}
        click(p.rows[1].label)
        if v.page!=1 || len(p.occurrenceRects(v,2))!=1 {t.Fatal("OCR second page")}
        if boxes, review := p.ocrPathAreas(v,2); !review || len(boxes)!=2 || !strings.Contains(getText(p.rows[1].label),a.uiText("tx.ocrReview")) {t.Fatal("uncertain paths")}
        if boxes,_:=p.ocrPathAreas(v,1); len(boxes)!=0 {t.Fatal("OCR paths on unrelated page")}
        click(p.rows[0].label)
        if boxes, review := p.ocrPathAreas(v,1); review || len(boxes)!=2 || boxes[0][2]>=boxes[1][0] {t.Fatal("separate OCR paths")}
        checkResult()
        p.cursor.chosen=[]bool{false,true}
        p.verifyOCR(a,true)
        checkResult()
        if p.cursor.count()!=1 || !p.request.OCRVerify.Manual {t.Fatal("OCR manual verification")}
                detail:=ocrDetailDialog{area:rect{0,0,500,200},start:textPoint{.7,.8},end:textPoint{.2,.3}}
        detail.commitDrag()
        if detail.draft==nil || *detail.draft!=(searchRect{.2,.3,.7,.8}) {t.Fatal("rectangle draft")}
        detail.boxes=[]searchRect{{.1,.1,.3,.8},{.6,.1,.8,.8}}
        detail.chosen=[]bool{true,true}
        detail.start,detail.end=textPoint{.05,.05},textPoint{.4,.9}
        detail.commitDrag()
        if !detail.chosen[0] || detail.chosen[1] {t.Fatal("crop selection")}
        oldProc:=ocrDetailProc
        opened:=false
        ocrDetailProc=syscall.NewCallback(func(h,m,w,l uintptr)uintptr{
            if m==0x110 {
                opened=true
                postMessage.Call(h,wmCommand,2,0)
                return 1
            }
            return ocrDetailMessage(h,m,w,l)
        })
        p.openOCRDetail(a,&ocrDetailCrop{Width:100,Height:50,Rect:searchRect{10,20,50,50},Pixels:make([]byte,20000)})
        ocrDetailProc=oldProc
        if !opened || p.cursor.count()!=1 {t.Fatal("cancel crop")}
        a.toggleOCRIndex(true)
        if boxes,_:=p.ocrPathAreas(v,1); len(boxes)!=0 {t.Fatal("stale OCR paths")}
        click(p.distinct)
		if !p.unique || p.done != nil || !p.termsReady {
			t.Fatal("unnecessary rescan")
		}
	}
	click(a.detailButtons[txFont])
	waitPanel("embedded fonts")
	if p.fonts==nil || len(p.fonts.Sources)!=1 {t.Fatal("font inventory")}
	click(p.rows[0].black)
	waitPanel("highlight")
	if len(p.markRects(v,1))==0 || !p.selected(p.rows[0].black) {t.Fatal("font highlight",p.marked,getText(p.status))}
	click(p.rows[0].black)
	if len(p.markRects(v,1))!=0 || p.done!=nil {t.Fatal("font highlight still active")}
	click(p.rows[0].label)
	waitPanel("modeless comparison")
	if comparing == nil { t.Fatal("missing comparison") }
	h := comparing.hwnd
	setText(dlgControl(h,24),"Kontrola při listování")
	setText(dlgControl(h,32),"0,3")
	v.setZoomPercent(150)
	v.gotoPage(1,false)
	if v.page!=1 || comparing==nil || comparing.hwnd!=h || comparing.plan.SizeDelta!=0.3 || getText(dlgControl(h,24))!="Kontrola při listování" {
		t.Fatal("lost the comparison while navigating")
	}
	v.gotoPage(0,false)
	sendMessage.Call(h,wmClose,0,0)
	if comparing!=nil || v.draft!="" || a.busy {t.Fatal("cancel must not change the document")}
	click(a.detailButtons[txWords])
	click(p.distinct)
 chooseCombo(p.whole,1)
 setFocus.Call(p.query)
	for i := 1; i <= 3; i++ {
		sendMessage.Call(p.query, 0x102, 'A', 0)
		focus(p.query)
		enabled, _, _ := user32.NewProc("IsWindowEnabled").Call(p.find)
		if (enabled != 0) != (i < 3) || (p.done != nil) != (i >= 3) {
			t.Fatal("threshold", i, getText(p.query), p.mode, p.unique)
		}
	}
	waitTerms("AAA")
    for source:=0;source<3;source++ {
        for _,pageOnly:=range []int{0,1} {
            panel:=textToolsPanel{mode:2,unique:true,started:true,queryText:"AAA",pageOnly:pageOnly,sourceKind:source}
            if source!=1 {panel.terms=[]textTerm{{Word:"AAA", Count:1}}}
            if source!=0 {
                for pos:=1;pos<=2;pos++ {
                    panel.ocr.pages=append(panel.ocr.pages,&searchPage{Number:pos,Position:pos,Hits:[]searchHit{{Text:"AAA"}}})
                }
            }
            panel.buildEntries(v)
            want:=[]int{1,2-pageOnly,3-pageOnly}[source]
            if len(panel.entries)!=1 || panel.entries[0].term.Count!=want {t.Fatal("scope",source,pageOnly,panel.entries)}
        }
    }
	focus(p.query)
	checkSummary := func(want [4]string, canApply bool) {
		t.Helper()
		for i, h := range p.summaryCounts {
			if h == 0 || getText(h) != want[i] {
				t.Fatalf("batch cell %d: got %q, want %q", i, getText(h), want[i])
			}
		}
		enabled, _, _ := user32.NewProc("IsWindowEnabled").Call(p.apply)
		if (enabled != 0) != canApply {
			t.Fatal("unexpected apply state", canApply)
		}
	}
	// Exercise both pages of the native list without adding fake terms to the PDF.
	if len(p.rows)<=7 {t.Fatal("results should expand on tall panels",len(p.rows))}
    // Simulate a smaller viewport for the fixed 7-row pagination fixture.
    p.rows=p.pool[:7:7]
    actual := p.terms
	p.terms = make([]textTerm, 2*len(p.rows))
	for i := range p.terms {
		p.terms[i] = textTerm{Word: string(rune('A'+i)), Count: i+1}
	}
	p.render(a)
	a.layoutPanel()
	click(p.rows[0].black)
	p.bar.setPosition(len(p.rows))
	click(p.rows[0].replace)
	checkSummary([4]string{"1", "8", "1", "1"}, false)
	checkMissing := func(n int, suffix string) {
		t.Helper()
		shown := false
		for _, item := range a.visiblePropertyItems(idTextTab) {
			if item.handle == p.missing {
				shown = true
			}
		}
		if shown != (n > 0) || p.missingCount != n || !strings.HasSuffix(getText(p.missing), suffix) {
			t.Fatal("missing replacement indicator", n, shown, getText(p.missing))
		}
	}
	setText(p.rows[0].value, "   ")
	checkMissing(1, "(1)")
	p.bar.setPosition(0)
	click(p.rows[2].replace)
	p.bar.setPosition(len(p.rows))
	checkMissing(2, "(2)")
	click(p.missing)
	focus(p.rows[2].value)
	if p.offset != 0 || !p.terms[0].Black {
		t.Fatal("expected first blank in document list order")
	}
	setText(p.rows[2].value, "KEEP")
	checkMissing(1, "(1)")
	click(p.missing)
	focus(p.rows[0].value)
	if p.offset != len(p.rows) || p.terms[2].Value != "KEEP" || !p.terms[0].Black {
		t.Fatal("missing replacement navigation lost other choices")
	}
	for _, c := range "NEW" {
		sendMessage.Call(p.rows[0].value, 0x102, uintptr(c), 0)
	}
	focus(p.rows[0].value)
	if getText(p.rows[0].value) != "NEW" {
		t.Fatal("whitespace not selected")
	}
	checkMissing(0, "")
	p.bar.setPosition(0)
	click(p.rows[2].replace)
	p.bar.setPosition(len(p.rows))
	click(p.rows[1].black)
	checkSummary([4]string{"1", "8", "2", "10"}, true)
	a.textPanelCommand(txSelectedOnly)
	if !p.selected(p.filter) || p.offset != 0 || p.rows[3].state != 0 || getText(p.rows[1].value) != "NEW" {
		t.Fatal("expected selected terms from both pages")
	}
	setText(p.rows[1].value, "")
	click(p.missing)
	focus(p.rows[1].value)
	setText(p.rows[1].value, "EDIT")
	click(p.rows[2].replace)
	setText(p.rows[2].value, "DRAFT")
	click(p.rows[2].black)
	checkSummary([4]string{"1", "8", "2", "10"}, true)
	a.textPanelCommand(txSelectedOnly)
	if p.selectedOnly || p.offset != len(p.rows) || getText(p.rows[0].value) != "EDIT" ||
		p.terms[2].Value != "KEEP" || p.terms[8].Value != "DRAFT" || !p.terms[8].Black {
		t.Fatal("filtered edits or original page lost", p.terms)
	}
	p.bar.setPosition(0)
	click(p.rows[0].black)
	checkSummary([4]string{"1", "8", "1", "9"}, true)
	a.textPanelCommand(txSelectedOnly)
	click(p.rows[0].replace)
	if !p.selectedOnly || p.rows[0].state != 2 || p.termIndex(0) != 8 {
		t.Fatal("filtered list did not compact")
	}
	click(p.rows[0].black)
	if p.selectedOnly || p.rows[0].state != 1 || p.terms[7].Value != "EDIT" {
		t.Fatal("expected unfiltered list after clearing last choice")
	}
	for i := 1; i <= 8; i++ {
		p.terms[i].Black = true
	}
	p.render(a)
	a.layoutPanel()
	a.textPanelCommand(txSelectedOnly)
	p.bar.setPosition(len(p.rows))
	if p.termIndex(p.offset+6) != 8 || p.offset != 1 {
		t.Fatal("second filtered page")
	}
	click(p.rows[6].black)
	if p.offset != 0 || !p.selectedOnly || p.terms[8].Black || !p.terms[7].Black {
		t.Fatal("removing final page should reveal preceding page")
	}
	a.textPanelCommand(txSelectedOnly)
	p.rows=p.pool[:7]
 p.terms = actual
	p.render(a)
	a.layoutPanel()
	checkSummary([4]string{"0", "0", "0", "0"}, false)
	for _, value := range []string{"AAAA", "AAAAA"} {
		row := p.rows[0]
		click(row.replace)
		focus(row.value)
		for _, c := range value {
			sendMessage.Call(row.value, 0x102, uintptr(c), 0)
		}
		focus(row.value)
		inspectHits()
		checkSummary([4]string{"1", "1", "0", "0"}, true)
		if !p.terms[0].replacing || getText(row.value) != value || p.terms[0].Value != value {
			t.Fatal("replacement lost", p.terms)
		}
		click(p.apply)
		finish()
		waitTerms(value)
		if p.terms[0].replacing || p.terms[0].Value != "" {
			t.Fatal("stale replacement after edit")
		}
	}
	click(a.historyButtons[0])
	waitTerms("AAAA")
	click(a.historyButtons[1])
	waitTerms("AAAAA")
	click(p.rows[0].black)
	setText(p.query, "AA")
	click(p.all)
	click(p.distinct)
	if p.started || p.done != nil || len(p.terms) != 0 || v.search.query != "" {
		t.Fatal("short query must wait for manual submission")
	}
	click(p.find)
	waitTerms("AA")
	click(p.rows[0].black)
    click(p.rows[1].replace)
    setText(p.rows[1].value,"AAAAAAAA")
	a.textPanelCommand(txSelectedOnly)
	click(p.rows[0].label)
	waitTerms("AA")
	first := p.occurrenceRects(v, 1)
	if len(first) == 0 || p.cursor.at != 0 || len(p.cursor.rows) != 2 {
		t.Fatal("expected only standalone AA hits", p.cursor, getText(p.status))
	}
	click(p.rows[0].label)
	second := p.occurrenceRects(v, 1)
	if p.cursor.at != 1 || len(second) == 0 || first[0] == second[0] || p.done != nil {
		t.Fatal("expected next distinct highlight without a new scan")
	}
	click(p.rows[0].label)
	if p.cursor.at != 0 || !p.selectedOnly || !p.terms[0].Black || p.terms[1].Value != "AAAAAAAA" {
		t.Fatal("wrap or batch preservation failed")
	}
	click(p.rows[1].label)
	waitTerms("AA")
	if p.cursor.word != "AAAAA" || len(p.cursor.rows) != 1 || !p.terms[1].replacing || !p.terms[0].Black {
		t.Fatal("changing term modified batch")
	}
    draft,depth:=v.draft,len(v.history)
    click(p.apply)
    finish(true)
    if p.collision==nil || v.draft!=draft || len(v.history)!=depth || v.redacted || !p.terms[0].Black {
        t.Fatal("a blocked batch must stay editable and atomic")
    }
	collision := p.collision
	inspectHits()
	checkSummary([4]string{"1", "1", "1", "2"}, true)
	click(p.find)
	if !p.selectedOnly || p.collision != collision || !p.terms[0].Black || !p.terms[1].replacing || getText(p.rows[1].value) != "AAAAAAAA" {
		t.Fatal("lost mixed batch", p.terms)
	}
    click(p.jump)
    focus(p.rows[1].value)
    if !p.collision.shown || p.collision.Word!="AAAAA" {t.Fatal("wrong term")}
    if _,ok:=p.collision.display(v);!ok{t.Fatal("no visible highlight")}
    for _,c:=range "AAAA" {sendMessage.Call(p.rows[1].value,0x102,uintptr(c),0)}
    if p.collision!=nil || p.terms[1].Value!="AAAA" || !p.terms[0].Black {t.Fatal("lost batch after correction",p.terms)}
    click(p.apply)
    finish()
	checkSummary([4]string{"0", "0", "0", "0"}, false)
	if p.selectedOnly || p.started || p.termsReady || len(p.terms) != 0 || p.collision != nil {
		t.Fatal("stale short query after edit")
	}
	if !v.redacted {
		t.Fatal("redaction flag missing")
	}
	click(a.historyButtons[0])
	if v.redacted {
		t.Fatal("warning after undo")
	}
	click(a.historyButtons[1])
	if !v.redacted {
		t.Fatal("missing warning after redo")
	}
	click(other.button)
	if a.activeTab != other || v.redacted || getText(p.query) != "" {
		t.Fatal("tab isolation")
	}
	click(tab.button)
	if a.activeTab != tab || !v.redacted || v.path != source {
		t.Fatal("return to edited document")
	}
	chooseDocumentCopy = func(_ *app, req *request, _ string, _ ...string) bool { req.Output = copyPath; return true }
	saveToolsProc = syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
		if m == 0x110 {
			postMessage.Call(h, wmCommand, 12, 0)
			postMessage.Call(h, wmClose, 0, 0)
		}
		return saveToolsMessage(h, m, w, l)
	})
	a.saveDocument(false)
	if a.pending.Output != copyPath || a.pending.ReplaceSource {
		t.Fatal("copy requested overwrite")
	}
	finish()
	after, _ := os.ReadFile(source)
	if string(original) != string(after) {
		t.Fatal("changed original")
	}
	out, err := exec.Command("python", "-c", "import pypdfium2 as p,sys; doc=p.PdfDocument(sys.argv[1]); page=doc[0]; print(page.get_textpage().get_text_bounded())", copyPath).CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "AAAA" {
		t.Fatal("copy", err, string(out))
	}
	t.Log("Text panel: keyboard focus, 1/2/3 characters, two replacements, undo/redo, collision jump and retry, redaction, tab isolation, copy verified")
}

// Exercise the native caret using glyphs read from both versions of a two-page swap.
func checkItalicInsertion(t *testing.T, a *app, dir string) {
	t.Helper()
	fontDir := filepath.Join(os.Getenv("WINDIR"), "Fonts")
	src, dst := filepath.Join(fontDir, "ariali.ttf"), filepath.Join(fontDir, "calibrii.ttf")
	t.Log("Italic probe", src, dst)
	script := "import sys,json; sys.path.insert(0,'tests'); from check_save_font_plan import italic_swap_probe; print(json.dumps(italic_swap_probe(*sys.argv[1:])))"
	cmd := exec.Command("python", "-c", script, dir, src, dst)
	raw, err := cmd.Output()
	if err != nil {
		if failure, ok := err.(*exec.ExitError); ok {
			t.Fatal(err, string(failure.Stderr))
		}
		t.Fatal(err)
	}
	var models []textPage
	if err := json.Unmarshal(raw, &models); err != nil || len(models) != 4 {
		t.Fatal(err, len(models))
	}
	v := a.view
	a.textTool.tools.stop()
	a.textTool.tools.mode = 0
	a.mode, a.tool, a.canvasTextCursor = idTextTab, idTextTab, true
	a.textTool.mode = textObject
	v.page = 0
	v.rotations = []int{0, 0}
	v.order = []int{1, 2}
	v.viewport = rect{0, 0, 800, 600}
	for _, index := range []int{0, 1, 2, 2, 3, 4} {
		i := index % 2
		name := []string{"italic-draft.pdf", "italic-copy.pdf"}[i]
		v.page = min(1, index/2)
		if index == 4 {
			name = "typed.pdf"
		}
		source := v.page + 1
		v.spread = layoutPage(pageSize{612, 792}, v.page, 1, 0)
		v.scrollX, v.scrollY = 0, 0
		glyph, expected := 2, "Test Arial Italic"
		if source == 2 {
			glyph, expected = 80, "Sample test"
		}
		if v.path == filepath.Join(dir, name) {
			// Retain the selected line as when the native editor closes.
			a.clearInlineFrames()
		} else {
			a.clearTextSelection()
			v.generation++
		}
		v.path, v.draft, v.draftInfo = filepath.Join(dir, name), "", nil
		v.original, _ = os.Stat(v.path)
		a.textTool.tools.mode = 1 - i // Swap panel on draft, typography after reopening.
		model := &models[index]
		if index != 4 && (len(model.Objects) != 2-v.page || !model.Objects[0].Italic || !strings.Contains(model.Objects[0].Font, "Calibri")) {
			t.Fatal(name, "missing italic runs")
		}
		pick := textSelection{source: source, generation: v.generation, box: "crop", tool: idTextTab, mode: textObject, change: replaceSelection}
		glyphs, dim, _ := v.nativeTextGeometry(model, pick)
		if index == 4 {
			expected = "ž?"
			glyph = len(glyphs)
			for j, g := range glyphs {
				if g.text == "?" {
					glyph = j
					break
				}
			}
		}
		if len(glyphs) <= glyph {
			t.Fatal(name, "missing glyphs")
		}
		box := glyphs[glyph].bounds
		pick.point = textPoint{(box[0] + box[2]) / (2 * dim[0]), (box[1] + box[3]) / (2 * dim[1])}
		area, n := v.textSheetAt(0, 0, source)
		if n != source {
			t.Fatal(name, "page outside viewport")
		}
		pt := screenTextPoint(area, pick.point)
		v.nativeText.model, v.nativeText.source, v.nativeText.generation = model, source, v.generation
		if !v.canvasPointer(0x201, pt.x, pt.y) {
			t.Fatal(name, "mouse press", area, pt)
		}
		v.canvasPointer(0x202, pt.x, pt.y)
		e := &a.textTool.inline
		start, end := inlineSelection(e.handle)
		before := a.inlineValue()
		if !e.visible || start != end || start <= 0 || start >= len(before) || !strings.Contains(before, expected) {
			t.Fatal(name, "caret", e.visible, start, end, before, model.Objects[0].Editable, model.Objects[0].WholeRunOnly)
		}
		added := "X"
		if index == 3 {
			added = "ž?"
		}
		if index == 4 {
			start = len([]rune(strings.Split(before, "ž")[0])) + 1
			selectInline(e.handle, start, start)
			added = "ř"
		}
		for _, ch := range added {
			sendMessage.Call(e.handle, 0x102, uintptr(ch), 0)
		}
		r := []rune(before)
		if got := a.inlineValue(); got != string(r[:start])+added+string(r[start:]) {
			t.Fatal(name, "typed", got)
		}
		if index == 3 {
			models = append(models, commitItalicCell(t, a, v.path, filepath.Join(dir, "typed.pdf")))
		} else if index == 4 {
			path := filepath.Join(dir, "typed-again.pdf")
			last := commitItalicCell(t, a, v.path, path)
			checkItalicRedaction(t, a, path, last)
		}
		t.Log(name, source, "caret insertion verified", start)
	}
	a.clearInlineFrames()
}

// Send the editor's real PDF payload through the save and search implementations.
func commitItalicCell(t *testing.T, a *app, path, output string) textPage {
	t.Helper()
	a.layoutInlineEditor()
	edit := a.inlineBlockRequest(a.inlineCurrent(), a.inlineStyle())
	payload, err := json.Marshal(edit)
	if err != nil {
		t.Fatal(err)
	}
	script := "import sys,json; sys.path.insert(0,'tests'); from check_save_font_plan import verify_italic_commit; print(json.dumps(verify_italic_commit(sys.argv[1],sys.argv[2],json.load(sys.stdin.buffer))))"
	cmd := exec.Command("python", "-c", script, path, output)
	cmd.Stdin = strings.NewReader(string(payload))
	data, err := cmd.Output()
	if err != nil {
		if failure, ok := err.(*exec.ExitError); ok {
			t.Fatal(err, string(failure.Stderr), string(payload))
		}
		t.Fatal(err)
	}
	var page textPage
	if err = json.Unmarshal(data, &page); err != nil {
		t.Fatal(err)
	}
	t.Log("verified italic text, search and neighboring columns", edit.Block.Text)
	return page
}

// Run the actual draft transition and inspect the active PDF after each history operation.
func checkItalicRedaction(t *testing.T, a *app, path string, model textPage) {
	t.Helper()
	v := a.view
	a.clearTextSelection()
	a.textTool.tools.mode = 0
	v.path, v.draft, v.draftInfo = path, "", nil
	v.original, _ = os.Stat(path)
	v.generation++
	v.redacted = false
	v.history = nil
	var selected []glyphSelection
	for _, run := range model.Objects {
		item := glyphSelection{Token: run.BlockToken}
		for i, g := range run.Glyphs {
			if strings.Contains("žř?", g.Text) {
				item.Glyphs = append(item.Glyphs, i)
			}
		}
		if len(item.Glyphs) > 0 {
			selected = append(selected, item)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	// The preceding save can replace the active tab. Load the geometry of
	// this fixture before validating the page-local revision against it.
	engine := os.Getenv("BLACKSMITH_TEST_C5")
	info := executeEngineOperation(ctx, exec.CommandContext(ctx, "python", engine), request{Action: "describe", Input: path}, nil)
	if info.Status != "ok" || info.View == nil || len(info.View.Sizes) != 2 {
		t.Fatal("italic document geometry", info)
	}
	v.sizes = info.View.Sizes
	v.geometry = decodeReaderGeometry(info.View.PageGeometry, v.sizes)
	req := request{Action: "text_batch", Input: path, Output: filepath.Join(t.TempDir(), "redacted.pdf"), PageLocal: true, View: &viewRequest{Page: 2}, TextSelection: selected}
	res := executeEngineOperation(ctx, exec.CommandContext(ctx, "python", os.Getenv("BLACKSMITH_TEST_C5")), req, nil)
	if res.Status != "ok" || !a.applyDocumentDraft(req, res) {
		t.Fatal("italic redaction", res.Status, res.Message, res.View, len(v.sizes))
	}
	check := func(want bool, again string) {
		t.Helper()
		active, _ := v.readSource()
		if v.redacted != want || (active == path) == want {
			t.Fatal("unexpected active version", active, v.redacted)
		}
		script := "import sys; sys.path.insert(0,'tests'); from check_save_font_plan import verify_italic_history; verify_italic_history(sys.argv[1],sys.argv[2],sys.argv[3]=='true',sys.argv[4])"
		flag := "false"
		if want {
			flag = "true"
		}
		if data, err := exec.CommandContext(ctx, "python", "-c", script, path, active, flag, again).CombinedOutput(); err != nil {
			t.Fatal(err, string(data))
		}
	}
	check(true, "")
	v.undo()
	check(false, "")
	a.redoDocument()
	check(true, filepath.Join(t.TempDir(), "survivors.pdf"))
	t.Log("verified selective italic redaction, undo, redo, search and survivor edit")
	checkRedactedSaves(t, a, req)
}

// Exercise the final save dialog and the real file writer using only test PDFs.
func checkRedactedSaves(t *testing.T, a *app, redact request) {
	t.Helper()
	v := a.view
	root := t.TempDir()
	original := redact.Input
	backup := filepath.Join(root, "before.pdf")
	copyPath := filepath.Join(root, "copy.pdf")
	before, err := os.ReadFile(original)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(backup, before, 0600); err != nil {
		t.Fatal(err)
	}
	oldCommand, oldPicker, oldDialog := newOperationCommand, chooseDocumentCopy, saveToolsProc
	defer func() { newOperationCommand, chooseDocumentCopy, saveToolsProc = oldCommand, oldPicker, oldDialog }()
	newOperationCommand = func(ctx context.Context, args ...string) (*exec.Cmd, error) {
		cmd := exec.CommandContext(ctx, "python", append([]string{os.Getenv("BLACKSMITH_TEST_C5")}, args...)...)
		cmd.SysProcAttr = &syscall.SysProcAttr{}
		return cmd, nil
	}
	// Keep an existing destination readable but deny replacement by the writer process.
	locked := filepath.Join(root, "locked.pdf")
	if err = os.WriteFile(locked, before, 0600); err != nil {
		t.Fatal(err)
	}
	name, err := syscall.UTF16PtrFromString(locked)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.CloseHandle(handle)
	oldError := operationErrorNotice
	defer func() { operationErrorNotice = oldError }()
	errorsShown := 0
	operationErrorNotice = func(owner uintptr, message string, flags uintptr) uintptr {
		if owner != a.window || flags != 0x10 || !strings.Contains(message, "zavřete soubor v jiné aplikaci") {
			t.Fatal("unexpected save error", message)
		}
		errorsShown++
		return 1
	}
	choice, dialogs, picks := uintptr(2), 0, 0
	valid := true
	chooseDocumentCopy = func(_ *app, req *request, _ string, _ ...string) bool {
		picks++
		if picks == 1 {
			req.Output, req.Overwrite = locked, true
		} else {
			req.Output = copyPath
		}
		return true
	}
	saveToolsProc = syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
		if m == 0x110 {
			dialogs++
			valid = valid && getText(dlgControl(h, 65535)) == a.uiText("tx.warn") && getText(dlgControl(h, 11)) == a.uiText("tx.save") && getText(dlgControl(h, 12)) == a.uiText("tx.copy")
			postMessage.Call(h, wmCommand, choice, 0)
			return 1
		}
		return saveToolsMessage(h, m, w, l)
	})
	// The workspace fixture stalls rendering. Supply the real reader description
	// synchronously, leaving the renderer out of the save/history test.
	describe := func(path string) {
		t.Helper()
		if v.path != path {
			t.Fatal("wrong reopened path", v.path, path)
		}
		r := runOperation(request{Action: "describe", Input: path})
		if r.Status != "ok" || r.View == nil || len(r.View.Sizes) != 2 {
			t.Fatal("describe saved file", r)
		}
		v.describing = false
		v.applyDescription(r.View)
	}
	clean := func(path string) {
		t.Helper()
		if a.activeTab == nil || v.path != path || v.redacted || v.changed() || len(v.history) != 0 || len(a.activeTab.redo) != 0 {
			t.Fatal("saved revision retained history", v.path, len(v.history))
		}
		v.undo()
		a.redoDocument()
		if active, _ := v.readSource(); active != path || v.changed() {
			t.Fatal("recovered a retired revision", active)
		}
	}
	reopen := func(path string) {
		t.Helper()
		if v.changed() || a.inlineDirty() {
			t.Fatal("unexpected dirty tab")
		}
		tab := a.activeTab
		a.closeDocument()
		if a.activeTab == tab {
			t.Fatal("tab still active")
		}
		a.openDocument(path, "")
		if a.activeTab == nil || a.activeTab == tab {
			t.Fatal("no fresh tab")
		}
		describe(path)
		clean(path)
	}
	a.saveDocument(false)
	if a.busy || dialogs != 1 || !valid || picks != 0 || !v.redacted || !v.changed() {
		t.Fatal("redaction cancel", dialogs, valid, picks)
	}
	// A separate writer replaces the open PDF while its redacted draft is active.
	external, err := os.ReadFile(filepath.Join(filepath.Dir(original), "italic-copy.pdf"))
	if err != nil || len(external) == len(before) {
		t.Fatal("external fixture", err)
	}
	draft, err := os.ReadFile(redact.Output)
	if err != nil {
		t.Fatal(err)
	}
	depth := len(v.history)
	if err = os.WriteFile(original, external, 0600); err != nil {
		t.Fatal(err)
	}
	oldConflict := notifyOriginalConflict
	defer func() { notifyOriginalConflict = oldConflict }()
	warnings := 0
	notifyOriginalConflict = func(*app) { warnings++ }
	choice = 11
	a.saveDocument(false)
	active, _ := v.readSource()
	after, err := os.ReadFile(active)
	if err != nil || active != redact.Output || string(after) != string(draft) || depth == 0 || len(v.history) != depth || !v.changed() || !v.redacted || a.busy || dialogs != 2 || warnings != 1 || picks != 0 {
		t.Fatal("conflict lost draft or started overwrite", err, active, depth, len(v.history), dialogs, warnings, picks)
	}
	checkExternal := func() {
		t.Helper()
		current, err := os.ReadFile(original)
		if err != nil || string(current) != string(external) {
			t.Fatal("external revision overwritten", err)
		}
	}
	checkExternal()
	// Exercise normal overwrite independently on a pristine second document.
	second := filepath.Join(root, "second.pdf")
	if err = os.WriteFile(second, before, 0600); err != nil {
		t.Fatal(err)
	}
	for n, path := range []string{locked, copyPath, second} {
		overwrite := path == second
		blocked := path == locked
		if overwrite {
			reopen(second)
			redact.Input = second
			v.page = 1
			redact.Output = filepath.Join(t.TempDir(), "second-draft.pdf")
			r := runOperation(redact)
			if r.Status != "ok" || !a.applyDocumentDraft(redact, r) {
				t.Fatal("second draft", r.Message)
			}
			v.undo()
			a.redoDocument()
			choice = 11
		} else {
			choice = 12
		}
		if !v.redacted || !v.changed() {
			t.Fatal("missing redaction state")
		}
		a.saveDocument(false)
		if !valid || warnings != 1 || dialogs != 3+n || picks != min(n+1, 2) || a.pending.Overwrite != (blocked || overwrite) || !a.busy || a.pending.Output != path || a.pending.ReplaceSource != overwrite || a.pending.Input != redact.Output {
			t.Fatal("save routing", dialogs, valid, picks, a.pending)
		}
		if a.waitingOverwrite {
			v.running = false
			a.startOverwrite()
			v.running = true
		}
		select {
		case r := <-a.results:
			if (blocked && r.Status != "error") || (!blocked && r.Status != "ok") {
				t.Fatal("save", r.Status, r.Message)
			}
			// Drain the paired notification before the next modal message loop.
			var msg winMessage
			deadline := time.Now().Add(2 * time.Second)
			for {
				got, _, _ := user32.NewProc("PeekMessageW").Call(uintptr(unsafe.Pointer(&msg)), a.window, wmJobFinished, wmJobFinished, 1)
				if got != 0 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("missing save notification")
				}
				time.Sleep(time.Millisecond)
			}
			a.finish(r)
		case <-time.After(12 * time.Second):
			t.Fatal("save timeout")
		}
		currentLocked, err := os.ReadFile(locked)
		if err != nil || string(currentLocked) != string(before) || errorsShown != 1 {
			t.Fatal("locked file or error notice", err, errorsShown)
		}
		if blocked {
			checkExternal()
			source, _ := v.readSource()
			retained, err := os.ReadFile(source)
			if err != nil || source != redact.Output || string(retained) != string(draft) || v.path != original || !v.redacted || !v.changed() || len(v.history) != depth || a.busy || a.pending.Action != "" {
				t.Fatal("failed save lost draft or history", err, source, len(v.history))
			}
			t.Log("verified locked target, error notice and retained draft before retry")
			continue
		}
		describe(path)
		clean(path)
		reopen(path)
		script := "import sys; sys.path.insert(0,'tests'); from check_save_font_plan import verify_italic_history; verify_italic_history(sys.argv[1],sys.argv[2],True)"
		if data, err := exec.Command("python", "-c", script, backup, path).CombinedOutput(); err != nil {
			t.Fatal(err, string(data))
		}
		checkExternal()
		current, err := os.ReadFile(second)
		if err != nil || (string(current) == string(before)) == overwrite {
			t.Fatal("incorrect original file", err)
		}
		t.Log("verified warning, save, closed and reopened without history", filepath.Base(path))
	}
}
