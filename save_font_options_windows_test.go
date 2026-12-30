package main

import "testing"

func checkInlineOptions(t *testing.T,a *app) {
	t.Helper()
	p:=&a.saveAs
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
