package main

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

const wmFaceCheck = 0x835c

// Assigned on the UI thread, including across popup destruction and reuse.
var nextFaceCheck uintptr

type faceUsage struct {
	Name string
	Count int
	Pages []int
}

type faceTarget struct {
	Key, Name, File, Family, Style string
	Score, HeightScore, HeightRatio, WidthDiff, HeightDiff float64
	Exact bool
	Category int
}

type fontSwapReport struct {
 Original *catalogFace
	Preview *swapPreview
	Measured bool
	HeightMismatch bool `json:"height_mismatch"`
	PlanID string `json:"plan_id"`
	Sources []faceUsage
	Targets []faceTarget
	Selected faceUsage
	Required int
	Reasons, Missing []string
	Unknown, Incomplete, Partial, Ready bool
}

type faceCheckSession struct {
	tab *documentTab
	path string
	file os.FileInfo
	generation int
	order []int
	list *fontSwapReport
	alphabetical []faceTarget
	source, target, priority string
	cancel context.CancelFunc
	done chan response
	serial uintptr
}

func (s *faceCheckSession) stop() {
	if s.cancel != nil { s.cancel() }
	s.done, s.cancel = nil, nil
}

func (s *faceCheckSession) current(a *app) bool {
	if a.busy || a.activeTab != s.tab || a.view == nil || a.view.generation != s.generation ||
		!slices.Equal(s.order,a.view.order) || a.inlineDirty() { return false }
	path,_ := a.view.readSource()
	return path == s.path && unchanged(path,s.file)
}

func (s *faceCheckSession) title(a *app) string {
	if s.done != nil { return a.uiText("win32.swap.wait") }
	if s.source != "" { return fmt.Sprintf(a.uiText("win32.swap.target"),s.source) }
	return a.uiText("win32.swap.source")
}

func (p *fontPicker) resetCheckRows(a *app) {
	p.faces = nil
	if s := p.swap; s == nil {
		p.faces = a.pickerFaces(p.choice)
	} else if s.list != nil {
		if s.source == "" {
			for _, row := range s.list.Sources {
				p.faces = append(p.faces,fontIdentity{row.Name,row.Name+" · "+row.summary(a.uiLocale)})
			}
		} else {
			counts := map[string]int{}
			for _, row := range s.list.Targets { counts[row.Name]++ }
			for _, row := range s.list.Targets {
				name := row.Name
				if counts[name] > 1 { name = row.File+" · "+name }
				p.faces = append(p.faces,fontIdentity{row.Key,name})
			}
		}
	}
	setText(p.edit,"")
	p.filter(a,"")
	setFocus.Call(p.edit)
}

func (a *app) toggleFaceCheck() {
	p := a.fontPicker
	if p == nil || p.footer == 0 { return }
	if s := p.swap; s != nil {
		s.stop()
		if s.source != "" {
			s.source,s.target = "",""
		} else {
			p.swap = nil
		}
		p.resetCheckRows(a)
		return
	}
	if a.inlineDirty() { notice(a.window,a.uiText("win32.swap.dirty"),0x30); return }
	if a.view == nil || a.activeTab == nil || a.busy { return }
	path,file := a.view.readSource()
	if path == "" || file == nil || len(a.view.order)==0 {
		notice(a.window,a.uiText("win32.swap.invalid"),0x30)
		return
	}
	p.swap = &faceCheckSession{tab:a.activeTab,path:path,file:file,generation:a.view.generation,
		order:slices.Clone(a.view.order)}
	if c:=a.choices[a.textTool.swapPriority]; c!=nil && c.index>=0 && c.index<4 {p.swap.priority=[]string{"width","height","exact",""}[c.index]}
	p.swap.start(a)
	p.resetCheckRows(a)
}

func (s *faceCheckSession) start(a *app) {
	nextFaceCheck++
	s.serial = nextFaceCheck
	ctx,cancel := context.WithTimeout(context.Background(),90*time.Second)
	s.cancel,s.done = cancel,make(chan response,1)
	done,serial,hwnd := s.done,s.serial,a.window
	req := request{Action:"font_replacement_check",Input:s.path,PDFPassword:a.view.password,
		SwapPriority:s.priority,SwapSource:s.source,SwapTarget:s.target,SwapOrder:s.order}
	if s.target!="" && len(s.order)>0 {
		page:=max(0,min(a.view.page,len(s.order)-1))
		pick:=a.textTool.pick
		if pick.generation==s.generation && pick.source>0 && pick.tolerance[0]>0 {
			if i:=slices.Index(s.order,pick.source); i>=0 {page=i;req.SwapAnchor=&pick.point}
		}
		req.SwapPreview=page+1
		if n:=s.order[page];n>0 && n<=len(a.view.rotations){req.SwapRotation=(a.view.rotations[n-1]%360+360)%360}
	}
	go func(){
		defer cancel()
		done <- runOperationContext(ctx,req)
		postMessage.Call(hwnd,wmFaceCheck,serial,0)
	}()
}

func (a *app) selectFaceCheck(index int) {
	p := a.fontPicker
	s := p.swap
	if s.done!=nil || s.list==nil || index<0 || index>=len(p.faces) { return }
	if !s.current(a) {
		a.closeFontPicker(-1)
		notice(a.window,a.uiText("win32.swap.invalid"),0x30)
		return
	}
	if s.source=="" {
		s.source = p.faces[index].key
		if s.priority!="" {
			s.start(a)
			p.faces=nil
			setText(p.edit,"")
			p.filter(a,"")
			return
		}
		p.resetCheckRows(a)
	} else {
		s.target = p.faces[index].key
		s.start(a)
		invalidate(p.hwnd)
	}
}

func (a *app) receiveFaceCheck(serial uintptr) {
	p := a.fontPicker
	if p==nil || p.swap==nil || p.swap.serial!=serial || p.swap.done==nil { return }
	s := p.swap
	var result response
	select {
	case result = <-s.done:
	default: return
	}
	s.stop()
	if !s.current(a) || result.Status!="ok" || result.View==nil || result.View.Swap==nil {
		a.closeFontPicker(-1)
		notice(a.window,a.uiText("win32.swap.invalid"),0x30)
		return
	}
	r := result.View.Swap
	if s.list!=nil && s.source!="" && s.target=="" {
		if r.Measured {s.list.Targets=r.Targets} else {s.list.Targets=s.alphabetical; a.reportStatus(a.uiText("win32.swap.unmeasured"))}
		p.resetCheckRows(a)
		return
	}
	if s.list == nil {
		s.list = r
		s.alphabetical=r.Targets
		p.resetCheckRows(a)
		var warnings []string
		if r.Incomplete { warnings=append(warnings,a.uiText("win32.swap.incomplete")) }
		if r.Partial { warnings=append(warnings,a.uiText("win32.swap.partial")) }
		if len(warnings)>0 { a.reportStatus(strings.Join(warnings," ")) }
		return
	}
	invalidate(p.hwnd)
	for _, f := range p.faces {
		if f.key==s.target && r.Selected.Name==s.source {
			summary := r.report(a.uiLocale,f.label)
			if !r.Ready || a.readOnly || r.PlanID=="" {
				notice(a.window,summary,0x30)
				return
			}
			if !a.confirmSwapPreview(r,summary) { return }
			if a.fontPicker!=p || p.swap!=s || !s.current(a) || a.readOnly {
				notice(a.window,a.uiText("win32.swap.invalid"),0x30)
				return
			}
			req := a.view.request("text_edit")
			req.SwapPriority=s.priority
			req.SwapSource,req.SwapTarget,req.SwapOrder,req.SwapPlanID = s.source,s.target,s.order,r.PlanID
			req.View.Page = s.order[0]
			a.closeFontPicker(-1)
			a.runDocumentDraft(req,a.uiText("win32.swap.running"),a.textTool.report)
			return
		}
	}
	notice(a.window,a.uiText("win32.swap.invalid"),0x30)
}

func (u faceUsage) summary(l uiLocale) string {
	var spans []string
	for i:=0; i<len(u.Pages); {
		first := u.Pages[i]
		i++
		for i<len(u.Pages) && u.Pages[i]==u.Pages[i-1]+1 { i++ }
		part := strconv.Itoa(first)
		if last:=u.Pages[i-1]; last!=first { part+="–"+strconv.Itoa(last) }
		spans=append(spans,part)
	}
	return fmt.Sprintf(l.text("win32.swap.count"),u.Count,strings.Join(spans,", "))
}

func (r *fontSwapReport) report(l uiLocale, target string) string {
	lines:=[]string{r.Selected.Name+" → "+target,r.Selected.summary(l),
		fmt.Sprintf(l.text("win32.swap.required"),r.Required),""}
	if len(r.Missing)>0 {
		var glyphs []string
		for _,v:=range r.Missing[:min(32,len(r.Missing))] { glyphs=append(glyphs,strconv.QuoteToGraphic(v)) }
		if len(r.Missing)>32 { glyphs=append(glyphs,"…") }
		lines=append(lines,fmt.Sprintf("%s (%d)  %s",l.text("win32.swap.missing"),len(r.Missing),strings.Join(glyphs," ")))
	}
	if r.HeightMismatch { lines=append(lines,l.text("win32.swap.heightMismatch")) }
	if r.Unknown { lines=append(lines,l.text("win32.swap.unknown")) }
	if r.Incomplete { lines=append(lines,l.text("win32.swap.incomplete")) }
	if len(r.Reasons)>0 { lines=append(lines,(saveFontStatus{Status:"blocked",Reasons:r.Reasons}).label(l)) }
	if r.Ready { lines=append(lines,l.text("win32.swap.ready")) } else { lines=append(lines,l.text("win32.swap.failed")) }
	return strings.Join(append(lines,"",l.text("win32.swap.note")),"\r\n")
}
