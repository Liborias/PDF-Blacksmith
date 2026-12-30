package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	idSaveOptions = 19421
	wmSubsetQuestion = 0x8355
)

type subsetQuestion struct {
	rows []saveFontRow
	overview bool
	answer chan fontDecision
}

type subsetJob struct {
	key saveFontKey
	extended bool
	scope saveEmbedding
	selection pendingExportProbe
	original, target, dir string
	parent os.FileInfo
	serial uintptr
	ctx context.Context
	cancel context.CancelFunc
	questions chan subsetQuestion
}

func (a *app) subsetCurrent(job *subsetJob) bool {
	if job.extended!=a.saveAs.extended(a) || job.key!=a.currentFontKey() || job.key.mode!="" || job.scope!=a.saveAs.scope || !job.scope.writesCopy() ||
		job.serial!=a.saveAs.fonts.serial || !job.selection.matchesSaveAs(a,job.original,job.key.path) {
		return false
	}
	_, err := os.Lstat(job.target)
	parent, parentErr := os.Stat(filepath.Dir(job.target))
	return os.IsNotExist(err) && parentErr==nil && os.SameFile(parent,job.parent) && a.safeSaveAsTarget(job.target)
}

func (a *app) chooseSubsetCopy() {
	base := a.view.path
	suffix := "-subset.pdf"
	if a.saveAs.scope==usedFamilies { suffix="-family.pdf" }
	if a.saveAs.scope==usedFaces { suffix="-full.pdf" }
	a.startSubsetCopy(func() string {
		return a.fileDialog(pdfFilter, strings.TrimSuffix(base,filepath.Ext(base))+suffix,"pdf",true)
	},engineCommandContext)
}

func (a *app) startSubsetCopy(pick func() string, command subsetCommand) {
	key := a.currentFontKey()
	if a.busy || key.tab==nil || key.mode!="" || !a.saveAs.scope.writesCopy() || a.view.password!="" { return }
	p := &a.saveAs
	selection,ok:=p.selection(a)
	if !ok { a.report(a.uiText("win32.Font.Choose")); a.layoutPanel(); return }
	p.fonts.clear()
	setText(p.report,"")
	job := &subsetJob{extended:p.extended(a),key:key, scope:p.scope, original:a.view.path, serial:p.fonts.serial,
		selection:pendingExportProbe{tab:a.activeTab,view:a.view,content:a.view.exportContentSnapshot()},
		questions:make(chan subsetQuestion,1)}
	job.target = pick()
	if job.target=="" { a.layoutPanel(); return }
	job.parent,_ = os.Stat(filepath.Dir(job.target))
	if job.parent==nil || !a.subsetCurrent(job) {
		a.report(a.uiText("win32.Subset.Target"))
		a.layoutPanel()
		return
	}
	dir, err := os.MkdirTemp(filepath.Dir(job.target),".blacksmith-")
	if err!=nil { a.report(a.uiText("win32.Subset.Error")); a.layoutPanel(); return }
	job.dir = dir
	req := request{Action:"save_document",Input:key.path,FontSelection:selection,FontModes:p.faces.snapshot(),FontPicks:p.faces.picks()}
	if job.extended { req.GuideData=a.view.guideSnapshot() }
	if a.view.hasPageEdits() {
		req.View = &viewRequest{}
		a.view.includeEdits(&req)
	}
	job.ctx,job.cancel = context.WithTimeout(context.Background(),5*time.Minute)
	p.job = job
	p.fonts.key = key
	_,p.fonts.source = a.view.readSource()
	if !a.beginJob(request{Action:"save_font_"+string(job.scope),Input:key.path,Output:job.target},a.uiText("win32.Subset.Running")) {
		p.job=nil
		job.cancel()
		os.RemoveAll(dir)
		return
	}
	hwnd := a.window
	a.launchJob(func() response {
		return prepareSubset(job.ctx,command,req,dir,key.locale,job.scope,func(rows []saveFontRow,overview bool) fontDecision {
			q := subsetQuestion{rows,overview,make(chan fontDecision,1)}
			job.questions <- q
			if ok,_,_ := postMessage.Call(hwnd,wmSubsetQuestion,job.serial,0); ok==0 { return fontCancel }
			select {
			case answer := <-q.answer: return answer
			case <-job.ctx.Done(): return fontCancel
			}
		})
	})
}

func (a *app) subsetQuestion(serial uintptr) {
	job := a.saveAs.job
	if job==nil || job.serial!=serial { return }
	select {
	case q:= <-job.questions:
		decision := fontCancel
		if job.ctx.Err()==nil && a.subsetCurrent(job) {
			if q.overview {
				decision = showFontDialogFor(a.window,job.key.locale,familyReport(job.key.locale,q.rows),fontDialogProc,true)
			} else {
				decision = a.confirmSaveFonts(q.rows,job.scope!=usedCharacters)
			}
			if job.ctx.Err()!=nil || !a.subsetCurrent(job) { decision=fontCancel }
		}
		q.answer <- decision
	default:
	}
}

func (a *app) finishSubsetCopy(result response) {
	p := &a.saveAs
	job := p.job
	p.job = nil
	if job==nil { a.updateActions(); return }
	defer job.cancel()
	defer os.RemoveAll(job.dir)
	message := a.uiText("win32.Subset.Error")
	switch {
	case job.ctx.Err()==context.Canceled || result.Status=="cancel" || result.Status=="edit":
		message = a.uiText("win32.Subset.Cancelled")
	case job.ctx.Err()!=nil:
	case result.Status=="ok":
		// MoveFileW never replaces a file created after the picker closed.
		if a.subsetCurrent(job) && syscall.MoveFile(wideString(filepath.Join(job.dir,"verified.pdf")),wideString(job.target))==nil {
			message = a.uiText("win32.Subset.Done")+"\n"+job.target
		}
	case result.Status=="signed_pdf":
		message = a.uiText("win32.SaveAs.Protected")
	case result.Status=="error" && result.Message!="":
		message = result.Message
	}
	p.fonts.clear()
	a.updateActions()
	a.report(message)
	a.layoutPanel()
	if a.detailsTab()==idSaveDocumentAs {
		if result.Status=="edit" {
			anchor:=p.options
			if len(p.faces.names)>0 {anchor=p.faces.list}
			setFocus.Call(anchor)
			a.revealPropertyControl(anchor)
		} else {
			a.revealPropertyControl(p.report)
		}
	}
}
