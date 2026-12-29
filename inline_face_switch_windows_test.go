package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"unsafe"
)

func TestWin32InlineFaceSwitch(t *testing.T) {
	if os.Getenv("BLACKSMITH_FONT_SWITCH") == "" {
		t.Skip("requires Python with fontTools and Windows Arial")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)
	t.Setenv("APPDATA", dir)
	const key = "PB0011223344556677"
	file := filepath.Join(dir, "page.ttf")
	// Generate the page-private subset locally. Never ship a Windows font.
	const subset = `import os,sys
from fontTools import subset
from fontTools.ttLib import TTFont
from fontTools.fontBuilder import FontBuilder
f=TTFont(os.path.join(os.environ['WINDIR'],'Fonts','arial.ttf'))
s=subset.Subsetter()
s.populate(text='SCHELL ')
s.subset(f)
k=sys.argv[2]
FontBuilder(font=f).setupNameTable(dict(familyName=k,styleName='Regular',uniqueFontIdentifier=k,fullName=k,psName=k))
f.save(sys.argv[1])`
	if out, err := exec.Command("python", "-c", subset, file, key).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	data, err := os.ReadFile(file)
	if err != nil { t.Fatal(err) }
	instance, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	old := window
	defer func() { window = old }()
	a := newWorkspaceApp(instance, 96, 96)
	window = a
	if !a.create() { t.Fatal("workspace") }
	defer destroyWindow.Call(a.window)
	a.leaveHome()
	a.activeTab = &documentTab{}
	a.tabs = []*documentTab{a.activeTab}
	v, p := a.view, &a.textTool
	v.order, v.rotations = []int{1}, []int{0}
	v.sizes = []map[string][2]float64{{"media": {612,792}, "crop": {612,792}}}
	v.geometry = decodeReaderGeometry(nil, v.sizes)
	v.running = true // Deliberately stall the preview worker.
	a.documentTools = true
	a.mode, a.tool = idTextTab, idTextTab
	place(a.window, 0, 0, 1200, 820)
	a.layout()
	v.viewport = rect{0,0,800,600}
	v.spread = layoutPage(pageSize{612,792}, 0, 1, 0)
	p.model = &textPage{Boxes: map[string]searchRect{"crop": {0,0,612,792}}}
	p.dim = textPoint{612,792}
	p.pick.source, p.pick.generation, p.pick.box = 1, v.generation, "crop"
	e := &p.inline
	if e.handle == 0 { t.Fatal("RichEdit") }
	var n uint32
	h, _, _ := gdi32.NewProc("AddFontMemResourceEx").Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 0, uintptr(unsafe.Pointer(&n)))
	if h == 0 { t.Fatal("private subset") }
	e.fontHandles = map[string]uintptr{key:h}
	defer a.clearInlineFonts()
	p.fontNames = map[string]string{key:"Arial"}
	a.updateInlineFontChoices()
	e.frames, e.active = []inlineTextFrame{{editable:true}}, 0
	e.sourceBounds = searchRect{40,80,164,108}
	e.bounds, e.firstBaseline, e.rightLimit = e.sourceBounds, 94, 580
	e.original = "SCHELL"
	e.sourceRuns = []inlineTextRun{{Start:0, End:6, Font:key, Size:14}}
	e.initialStyle = inlineTextStyle{font:key, size:14, leading:1.2}
	e.loading = true
	setText(p.size, "14")
	setText(p.leading, "1.2")
	setText(p.width, "124")
	a.loadInlineFrameText(e.original, e.sourceRuns)
	a.setInlineCharacters(0, 6, e.sourceRuns[0], inlineBaseMask|inlineExtraMask, true)
	sendMessage.Call(e.handle, 0x00cd, 0, 0) // EM_EMPTYUNDOBUFFER
	sendMessage.Call(e.handle, 0x00b9, 0, 0) // EM_SETMODIFY
	selectInline(e.handle, 0, 6)
	e.loading, e.pristine = false, true
	a.layoutInlineEditor()
	if !e.visible || !e.pristine { t.Fatal("source", e.visible, e.pristine, a.inlineStyle(), e.value(), e.fixedWidth, e.layoutPosted) }
	if r := a.nativeInlineRuns(e.original); len(r) != 1 || r[0].Font != key { t.Fatal("initial face", r) }
	for _, face := range []string{"Arial", key, "Arial"} {
		t.Log("switch to", face)
		if !a.showFontPicker(a.choices[p.font]) { t.Fatal("picker") }
		q := a.fontPicker
		setText(q.edit, "Arial")
		row := slices.Index(q.matches, slices.Index(p.fontKeys, face)) - q.bar.position
		if row < 0 || row >= q.visible { t.Fatal("missing face", face, q.matches) }
		t.Log("before", q.choice.index, q.choice.placeholder, e.visible, e.pristine, e.loading, a.busy, a.inlineStyle(), e.metric.runs)
		sendMessage.Call(q.hwnd, 0x201, 0, uintptr(q.top+row*q.row+2)<<16)
		t.Log("after", q.choice.index, q.choice.placeholder, e.visible, e.pristine, e.loading, a.busy, a.inlineStyle(), e.metric.runs, a.nativeInlineRuns(e.value()))
		runs := a.inlineRuns(e.value())
		if a.fontPicker != nil || len(runs) != 1 || runs[0].Font != face || e.value() != e.original {
			t.Fatal("replacement", runs, a.inlineStyle())
		}
		if l, r := inlineSelection(e.handle); l != 0 || r != 6 { t.Fatal("selection", l, r) }
		if e.holdingMetric() { t.Fatal("editor stuck on old page until preview finishes") }
		if native := a.nativeInlineRuns(e.original); len(native) != 1 || native[0].Font != face {
			t.Fatal("native face", native)
		}
	}
	selectInline(e.handle, 6, 6)
	sendMessage.Call(e.handle, 0x0102, '?', 1)
	if e.value() != "SCHELL?" { t.Fatal("typing after switch", e.value()) }
}
