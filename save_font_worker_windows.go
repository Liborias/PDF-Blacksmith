package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type faceCheck struct { Name, Status, Family string; Unused bool; Reasons []string }

type subsetPlan struct {
	Picks map[string]string `json:"font_picks,omitempty"`
	Modes map[string]saveEmbedding `json:"font_modes,omitempty"`
	Selection *[]string `json:"font_selection,omitempty"`
	Skipped []faceCheck
	Scope saveEmbedding
	ID string `json:"plan_id"`
	Status string
	AvailableFaces []string `json:"available_faces"`
	Entries []faceCheck
	Warnings []string
}

type subsetReply struct {
	Status, Message, Ticket, Output string
	PlanID string `json:"plan_id"`
	Issues []struct { Name string; Reasons []string; Unused bool }
}

type subsetCommand func(context.Context, ...string) (*exec.Cmd, error)

func subsetHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil { return "", err }
	defer f.Close()
	h := sha256.New()
	_, err = io.Copy(h, f)
	return string(h.Sum(nil)), err
}

// Python resolves the directory to its long path. The Windows picker and
// temporary directory may use an 8.3 alias of the same directory.
func sameSubsetOutput(expected, actual string) bool {
	if !filepath.IsAbs(actual) || filepath.Base(expected)!=filepath.Base(actual) { return false }
	left, err := os.Stat(filepath.Dir(expected))
	if err!=nil { return false }
	right, err := os.Stat(filepath.Dir(actual))
	return err==nil && os.SameFile(left,right)
}

// Each process handles one attempt. A negative answer is sent before waiting
// for the final reply so the writer can clean up its private snapshot.
func runSubsetWriter(cmd *exec.Cmd, input, output string, plan *subsetPlan, ask func([]saveFontRow) fontDecision) response {
	failed := response{Status:"error"}
	in, err := cmd.StdinPipe()
	if err != nil { return failed }
	defer in.Close()
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil { return failed }
	defer func() {
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()
	send, read := json.NewEncoder(in), json.NewDecoder(out)
	payload := map[string]any{"action":"save_font_"+string(plan.Scope), "input":input, "output":output, "font_plan_id":plan.ID}
	if plan.Picks!=nil { payload["font_picks"]=plan.Picks }
	if plan.Modes!=nil { payload["font_modes"]=plan.Modes }
	if plan.Selection!=nil { payload["font_selection"]=*plan.Selection }
	if plan.Scope==usedFamilies { payload["family_faces"]=plan.AvailableFaces }
	if send.Encode(payload) != nil { return failed }
	var reply subsetReply
	if read.Decode(&reply) != nil { return failed }
	decision := fontProceed
	validChallenge := true
	if reply.Status == "font_confirmation" {
		decision = fontCancel
		validChallenge = false
		if plan.Status=="confirm" && reply.Ticket!="" && reply.PlanID==plan.ID && sameSubsetOutput(output,reply.Output) && len(reply.Issues)>0 {
			validChallenge = true
			var rows []saveFontRow
			for _, item := range reply.Issues {
				row := saveFontRow{Name:item.Name,Mode:plan.Modes[item.Name]}
				if item.Unused {row.Mode=usedFamilies}
				status := saveFontStatus{Status:"confirm", Reasons:item.Reasons}
				if plan.Scope!=usedCharacters { row.Full=status } else { row.Subset=status }
				rows = append(rows,row)
			}
			decision = ask(rows)
		}
		if send.Encode(map[string]any{"ticket":reply.Ticket,"plan_id":plan.ID,"confirm":decision==fontProceed}) != nil { return failed }
		reply = subsetReply{}
		if read.Decode(&reply) != nil { return failed }
	} else if plan.Status=="confirm" && reply.Status=="ok" { return failed }
	in.Close()
	if cmd.Wait()!=nil || !validChallenge { return failed }
	if decision==fontEdit { return response{Status:"edit"} }
	if decision!=fontProceed { return response{Status:"cancel"} }
	return response{Status:reply.Status,Message:reply.Message}
}

func (p *subsetPlan) blocked(l uiLocale) string {
	lines := []string{l.text("win32.Subset.Blocked")}
	if p == nil { return lines[0] }
	for _, item := range append(p.Entries[:len(p.Entries):len(p.Entries)],p.Skipped...) {
		if item.Status!="blocked" { continue }
		reason := (saveFontStatus{Status:"blocked",Reasons:item.Reasons}).label(l)
		lines = append(lines,fontLabel(item.Name)+" – "+reason)
	}
	if len(p.Warnings)>0 { lines = append(lines,l.text("win32.FontCheck.Partial")) }
	if p.Scope==usedFamilies || p.Scope==usedFaces {lines=append(lines,l.text("win32.Font.Advice"))}
	return strings.Join(lines,"\n")
}

func prepareSubset(ctx context.Context, command subsetCommand, req request, dir string, l uiLocale, scope saveEmbedding, ask func([]saveFontRow,bool) fontDecision) response {
	run := func(job request) response {
		cmd, err := command(ctx)
		if err != nil { return operationError(err.Error()) }
		return executeEngineOperation(ctx, cmd, job, nil)
	}
	failed := operationError(l.text("win32.Subset.Error"))
	before, err := subsetHash(req.Input)
	if err != nil { return failed }
	picks:=req.FontPicks
	req.FontPicks=nil
	modes:=req.FontModes
	req.FontModes=nil
	selection:=req.FontSelection
	req.FontSelection=nil
	source := req.Input
	if req.View != nil || req.GuideData != nil {
		req.Output = filepath.Join(dir,"working.pdf")
		if result := run(req); result.Status!="ok" { return result }
		source = req.Output
	}
	result := run(request{Action:"save_font_plan",Input:source,FontPicks:picks,FontModes:modes,FontSelection:selection,FontScope:string(scope)})
	if result.Status!="ok" { return result }
	if result.View==nil { return failed }
	plan := result.View.FontPlan
	if scope==usedFamilies && plan!=nil && len(plan.AvailableFaces)>0 {
		// Discovery alone never authorizes writing. Bind the exact list to a new plan.
		result=run(request{Action:"save_font_plan",Input:source,FontPicks:picks,FontModes:modes,FontSelection:selection,FontScope:string(scope),FamilyFaces:plan.AvailableFaces})
		if result.Status!="ok" { return result }
		if result.View==nil { return failed }
		plan=result.View.FontPlan
	}
	if plan==nil || !scope.writesCopy() || plan.Scope!=scope || plan.ID=="" || len(plan.Entries)==0 || (plan.Status!="ready" && plan.Status!="confirm") {
		return operationError(plan.blocked(l))
	}
	if scope==usedFamilies || selection!=nil {
		if scope==usedFamilies && len(plan.AvailableFaces)==0 { return failed }
		var rows []saveFontRow
		for _,entry:=range plan.Entries {
			status:=entry.Status
			if status=="ready" { status="verified" }
			mode:=plan.Modes[entry.Name]
			if entry.Unused {mode=usedFamilies}
			rows=append(rows,saveFontRow{Name:entry.Name,Family:entry.Family,Used:!entry.Unused,Mode:mode,
				Full:saveFontStatus{Status:status,Reasons:entry.Reasons}})
		}
		for _,entry:=range plan.Skipped {
			rows=append(rows,saveFontRow{Name:entry.Name,Used:!entry.Unused,Full:saveFontStatus{Status:"skipped",Reasons:entry.Reasons}})
		}
		switch ask(rows,true) {
		case fontProceed:
		case fontEdit: return response{Status:"edit"}
		default: return response{Status:"cancel"}
		}
	}
	cmd, err := command(ctx,"--font-"+string(scope))
	if err!=nil { return failed }
	pending := filepath.Join(dir,"verified.pdf")
	result = runSubsetWriter(cmd,source,pending,plan,func(rows []saveFontRow) fontDecision { return ask(rows,false) })
	if result.Status!="ok" { return result }
	after, err := subsetHash(req.Input)
	if err!=nil || before!=after { return failed }
	info, err := os.Lstat(pending)
	if err!=nil || !info.Mode().IsRegular() || info.Size()==0 { return failed }
	return result
}
