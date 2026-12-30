package main

import (
	"slices"
	"unsafe"
)

type saveEmbedding string

const (
	keepEmbedding saveEmbedding = ""
	usedCharacters saveEmbedding = "subset"
	usedFamilies saveEmbedding = "family"
	usedFaces saveEmbedding = "full"
	idFontPolicy = 19426
	idFontFamilies = 19427
)

var embeddingChoices = [...]struct{
	scope saveEmbedding
	label, detail uiMessage
}{
	{keepEmbedding,"win32.Options.Keep","win32.Options.KeepHelp"},
	{usedCharacters,"win32.FontCheck.Subset","win32.Options.SubsetHelp"},
	{usedFaces,"win32.Options.Full","win32.Options.FullHelp"},
	{usedFamilies,"win32.Options.Family","win32.Options.FamilyHelp"},
}

func (scope saveEmbedding) index() int {
	for i, choice := range embeddingChoices {
		if choice.scope==scope { return i }
	}
	return 0
}

func (scope saveEmbedding) writesCopy() bool { return scope==usedCharacters || scope==usedFaces || scope==usedFamilies }

func (a *app) changeFontOptions() {
	p:=&a.saveAs
	index:=a.choices[p.summary].index
	if index<0 || index>=len(embeddingChoices) {return}
	p.scope=embeddingChoices[index].scope
	setText(p.report,"")
	if (p.scope==usedFamilies || p.scope==usedFaces) && a.choices[p.policy].index==2 {
		a.revealPropertyControl(p.fonts.report)
		if p.fonts.done==nil { a.checkSaveFonts(); p.fonts.globalScan=true }
	}
	a.layoutPanel()
}

func (p *saveAsPanel) setFamilyList(report *saveFontReport) {
	var names []string
	if report!=nil {
		for _,entry:=range report.Checks {
			if !entry.Unused && entry.Family!="" && entry.Status!="blocked" && !slices.Contains(names,entry.Family) {
				names=append(names,entry.Family)
			}
		}
	}
	slices.Sort(names)
	if slices.Equal(names,p.familyNames) {return}
	p.familyNames=names
	sendMessage.Call(p.families,0x184,0,0)
	for _,name:=range names {
		sendMessage.Call(p.families,0x180,0,uintptr(unsafe.Pointer(wideString(fontLabel(name)))))
	}
}

// nil is strict, a non-nil empty list requests all available faces.
func (p *saveAsPanel) selection(a *app) (*[]string,bool) {
	if len(p.faces.names)>0 || p.scope!=usedFamilies && p.scope!=usedFaces {return nil,true}
	names:=[]string{}
	switch a.choices[p.policy].index {
	case 1: return &names,true
	case 2:
		if p.fonts.done!=nil {return nil,false}
		for i,name:=range p.familyNames {
			if sel,_,_:=sendMessage.Call(p.families,0x187,uintptr(i),0);sel==1 {names=append(names,name)}
		}
		return &names,len(names)>0
	}
	return nil,true
}
