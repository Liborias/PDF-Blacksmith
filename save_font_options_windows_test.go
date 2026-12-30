package main

import "testing"

func checkInlineOptions(t *testing.T,a *app) {
	t.Helper()
	p:=&a.saveAs
	p.fonts.key=a.currentFontKey()
	p.populateFaces(a,&saveFontReport{Checks:[]faceCheck{{Name:"Twin",Status:"blocked",Reasons:[]string{"ambiguous_face"}}},
		Candidates:map[string][]systemFaceFile{"Twin":{{"one","a.ttf"},{"two","b.ttf"}}}})
	a.command(idFaceScope+1,0)
	if p.scope!=usedCharacters {t.Fatal("ambiguous face selected automatically")}
	a.choices[p.faces.pickFile].selectIndex(2)
	a.command(idPickFile,1)
	a.command(idFaceScope+1,0)
	if p.faces.picks()["Twin"]!="two" || p.scope!=usedFaces {t.Fatal("wrong physical file")}
	a.choices[p.faces.pickFile].selectIndex(0)
	a.command(idPickFile,1)
	if p.scope!=usedCharacters || len(p.faces.picks())!=0 {t.Fatal("choice not cleared")}
	p.populateFaces(a,&saveFontReport{Checks:[]faceCheck{
		{Name:"Demo",Status:"ready"},{Name:"Missing",Status:"blocked",Reasons:[]string{"missing_face"}},
	}})
	p.refresh(a)
	if p.scope!=usedCharacters || !a.checked(p.faces.radios[0]) {t.Fatal("default per-face mode")}
	a.command(idFaceScope+1,0)
	snap:=p.faces.snapshot()
	if decideFontEmbedding(a.uiLocale,[]saveFontRow{
		{Name:"Demo",Mode:usedFaces,Full:saveFontStatus{Status:"confirm",Reasons:[]string{"restricted"}}},
		{Name:"Other",Mode:usedCharacters,Full:saveFontStatus{Status:"confirm",Reasons:[]string{"unknown"}}},
	},true,func(report string)fontDecision{return fontProceed})!=fontProceed {t.Fatal("mixed confirmation")}
	if p.scope!=usedFaces || snap["Demo"]!=usedFaces || snap["Missing"]!=usedCharacters { t.Fatal("mixed scope",snap) }
	a.command(idFaceScope+2,0)
	if p.scope!=usedFamilies || snap["Demo"]!=usedFaces {t.Fatal("frozen per-face selection")}
	sendMessage.Call(p.faces.list,0x186,1,0)
	a.command(idFaceList,1)
	a.command(idFaceScope+1,0)
	if !a.checked(p.faces.radios[0]) || p.faces.modes["Missing"]!=usedCharacters {t.Fatal("missing font")}
	a.command(idFaceReset,0)
	if p.scope!=keepEmbedding || len(p.faces.names)!=0 {t.Fatal("reset")}
	p.fonts.clear()
	a.revealPropertyControl(p.variant)
	if p.extended(a) || getText(p.variantHint)!=a.uiText("win32.Variant.StandardHelp") { t.Fatal("standard default") }
	a.choices[p.variant].selectIndex(1)
	a.command(idSaveVariant,1)
	if !p.extended(a) || getText(p.variantHint)!=a.uiText("win32.Variant.ExtendedHelp") { t.Fatal("extended help") }
	p.refreshVariant(a,true)
	if p.extended(a) || getText(p.variantHint)!=a.uiText("win32.Variant.Conversion") { t.Fatal("conversion") }
	p.refresh(a)
	a.revealPropertyControl(p.summary)
	for i,choice:=range embeddingChoices {
		a.choices[p.summary].selectIndex(i)
		a.command(idSaveOptions,1)
		if p.scope!=choice.scope { t.Fatal("wrong inline scope",i,a.choices[p.summary].index,p.scope) }
	}
	p.setFamilyList(&saveFontReport{Checks:[]faceCheck{{Family:"Demo",Status:"ready"},{Family:"Second",Status:"confirm"}}})
	a.choices[p.policy].selectIndex(2)
	if _,ok:=p.selection(a);ok { t.Fatal("empty selection") }
	sendMessage.Call(p.families,0x185,1,1)
	names,ok:=p.selection(a)
	if !ok || names==nil || len(*names)!=1 || (*names)[0]!="Second" { t.Fatal("family selection") }
	a.choices[p.policy].selectIndex(1)
	names,ok=p.selection(a)
	if !ok || names==nil || len(*names)!=0 { t.Fatal("available selection") }
	a.choices[p.policy].selectIndex(0)
	p.scope=usedCharacters
	a.layoutPanel()
}
