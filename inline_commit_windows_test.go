package main

import (
	"encoding/json"
	"testing"
	"unsafe"
)

// Exercise the actual property controls and RichEdit instead of supplying
// a style record directly. A newly inserted line has no source runs.
func TestInlineExitNewText(t *testing.T) {
	h := newTestRichEdit(t)
	a := &app{dpi: 96, mode: idTextTab, window: h, checkedOptions: map[uintptr]bool{}, choices: map[uintptr]*choiceControl{}}
	old := window
	window = a
	defer func() { window = old }()
	v := &documentView{app: a}
	a.view = v
	p := &a.textTool
	p.fonts = bundledTextFonts
	p.dim = textPoint{400, 400}
	p.model = &textPage{Boxes: map[string]searchRect{"crop": {0, 0, 400, 400}}}
	p.pick = textSelection{source: 1, insertPoint: true, box: "crop"}
	for _, ptr := range []*uintptr{&p.font, &p.width, &p.size, &p.leading, &p.tracking, &p.charScale, &p.wordSpace, &p.baselineShift, &p.original} {
		ctl, _, _ := createWindow.Call(0, uintptr(unsafe.Pointer(wideString("EDIT"))), 0, wsChild, 0, 0, 48, 20, h, 0, 0, 0)
		if ctl == 0 {
			t.Fatal("edit control")
		}
		*ptr = ctl
	}
	a.choices[p.font] = &choiceControl{handle: p.font}
	e := &p.inline
	e.handle = h
	bounds := searchRect{40, 80, 40, 80}
	e.frames = []inlineTextFrame{{newBounds: &bounds, editable: true}}
	e.active = 0
	e.loading = true
	a.configureNewTextFrame(&e.frames[0])
	e.initialStyle = a.inlineStyle()
	a.loadInlineFrameText("", nil)
	a.formatInlineParagraph(e.initialStyle)
	a.loadParagraphSpacing("", nil)
	a.formatEmptyTextFrame(inlineTextRun{Font: e.initialStyle.font, Size: e.initialStyle.size}, inlineBaseMask|inlineExtraMask)
	e.loading = false
	e.visible = true
	e.bounds = searchRect{40, 80, 78, 100}
	a.syncInlineControls(0)
	for _, ch := range "Čaj" {
		sendMessage.Call(h, 0x0102, uintptr(ch), 1)
		a.syncInlineControls(0)
	}
	if !a.inlineDirty() {
		t.Fatal("missed typed text")
	}
	style := a.inlineStyle()
	req := a.inlineBlockRequest(&e.frames[0], style)
	raw, _ := json.Marshal(req)
	t.Logf("commit %s metrics %q %q %q", raw, getText(p.baselineShift), getText(p.charScale), getText(p.tracking))
	if !req.Insert || req.Block.Text != "Čaj" || style.size != 12 || style.leading != 1.2 || len(req.Block.Runs) == 0 {
		t.Fatal("invalid insertion")
	}
}
