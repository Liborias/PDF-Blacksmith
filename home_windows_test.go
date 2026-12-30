package main

import (
	"slices"
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
	"unsafe"
	"path/filepath"
	"testing"
)

func TestHomePages(t *testing.T) {
	for _, tc := range [][6]int{
		{0,6,0,0,0,0}, {12,6,2,1,6,12}, {13,6,2,2,12,13},
		{13,12,2,1,12,13}, {4,6,-1,0,0,4}, {31,1,30,30,30,31},
	} {
		p, start, end := homePageRange(tc[0],tc[1],tc[2])
		if p != tc[3] || start != tc[4] || end != tc[5] { t.Fatalf("%v: %d %d %d",tc,p,start,end) }
	}
}

func TestHomeMissingPreview(t *testing.T) {
	r := renderHomePreview(nil, 2, filepath.Join(t.TempDir(), "missing.pdf"))
	if !r.missing || r.index != 2 || r.image != nil { t.Fatal("missing PDF must keep its own slot") }
}

func TestHomeControls(t *testing.T) {
	n := len(headerButtons)
	if headerButtons[n-2].id != idHeaderSave || headerButtons[n-1].id != idHeaderHome || len(uiIcons.mask("i-home", 18)) != 324 {
		t.Fatal("expected Save followed by Home")
	}
	var a app
	a.home.visible = true
	a.home.serial = 9
	a.home.results = make(chan homePreview, 1)
	a.home.results <- homePreview{index: 0}
	a.receiveHomePreview(8)
	if a.home.answered[0] { t.Fatal("stale preview applied") }
	a.home.stop()
	if a.home.results != nil || len(a.home.paths) != 0 { t.Fatal("stale results retained") }
}

func TestWin32HomeScreen(t *testing.T) {
	script := os.Getenv("BLACKSMITH_TEST_C5")
	if script == "" { t.Skip("requires the integrated Windows PDF runtime") }
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dir := t.TempDir()
	t.Setenv("LOCALAPPDATA", dir)
	t.Setenv("APPDATA", dir)
	pdf := filepath.Join(dir, "Náhled.pdf")
	if out, err := exec.Command("python", "-c", "import pikepdf,sys; p=pikepdf.new(); p.add_blank_page(page_size=(360,180)); p.add_blank_page(page_size=(180,360)); p.pages[0].obj.Annots=pikepdf.Array([pikepdf.Dictionary(Subtype=pikepdf.Name.Text, Contents='note one'),pikepdf.Dictionary(Subtype=pikepdf.Name.Widget, Contents='form data')]); p.save(sys.argv[1])", pdf).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	cmd := exec.Command("python", "-B", "-X", "utf8", script, "--reader-stream")
	in, err := cmd.StdinPipe()
	if err != nil { t.Fatal(err) }
	out, err := cmd.StdoutPipe()
	if err != nil { t.Fatal(err) }
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil { t.Fatal(err) }
	engine := &readerEngine{background:true, process:&readerProcess{cmd,in,out,json.NewEncoder(in),bufio.NewReader(out)}}
	defer func() { if done := engine.close(); done != nil { <-done } }()
	preview := renderHomePreview(engine, 0, pdf)
	if preview.image == nil || preview.image.width <= preview.image.height {
		t.Fatal("expected the landscape first page")
	}
	for page, expected := range []string{"note one", ""} {
		result := engine.run(request{Action:"reader_notes", Input:pdf, View:&viewRequest{Page:page+1}})
		if result.Status != "ok" || result.Message != expected { t.Fatalf("notes on page %d: %+v",page+1,result) }
	}
	instance, _, _ := kernel32.NewProc("GetModuleHandleW").Call(0)
	old := window
	defer func(){window = old}()
	a := newWorkspaceApp(instance, 96, 96)
	window = a
	if !a.create() { t.Fatal("cannot create Win32 workspace") }
	defer destroyWindow.Call(a.window)
	if !a.home.visible || a.home.back == 0 { t.Fatal("missing startup surface") }
	bounds := func(id int) rect {
		var r rect
		h := a.headerControl(id)
		ok, _, _ := user32.NewProc("GetWindowRect").Call(h, uintptr(unsafe.Pointer(&r)))
		if ok == 0 { t.Fatalf("missing control %d", id) }
		return r
	}
	for _, width := range []int{900, 1480} {
		moveWindow.Call(a.window, 0, 0, uintptr(width), 680, 1)
		a.layout()
		for _,h:=range []uintptr{a.modeSwitch,a.editModeButton} {
			if style,_,_:=user32.NewProc("GetWindowLongW").Call(h,^uintptr(15)); style&wsVisible!=0 {t.Fatal("document mode visible on home")}
		}
		save, home := bounds(idHeaderSave), bounds(idHeaderHome)
		if home.bottom>save.top || save.right>bounds(idHeaderFile).left || home.left!=save.left {
			t.Fatalf("unexpected logo %v or save position %v",home,save)
		}
	}
	a.homeCommand(a.home.actions[1])
	if a.home.visible || a.mode != idFileDetails { t.Fatal("recent list did not open") }
	sendMessage.Call(a.window, wmCommand, idHeaderHome, a.headerControl(idHeaderHome))
	if !a.home.visible { t.Fatal("home button failed") }
	tab := &documentTab{}
	a.activeTab = tab
	a.tabs = []*documentTab{tab}
	a.view.path = pdf
	a.selectDocumentTab(tab)
	if a.home.visible || a.activeTab != tab || a.view.path != pdf { t.Fatal("active tab not restored") }
	if a.modeSwitch == 0 || a.readOnly { t.Fatal("expected full editing at startup") }
	a.view.zoom, a.view.scrollX, a.view.scrollY = 1.75, 12, 100
	a.view.draft = filepath.Join(dir, "unsaved.pdf")
	tab.gridVisible=true
	for _, reading := range []bool{true,false} {
		id,h:=idWorkspaceEdit,a.editModeButton
		if reading { id,h=idWorkspaceMode,a.modeSwitch }
		for range 2 { sendMessage.Call(a.window, wmCommand, uintptr(id), h) }
		if a.readOnly != reading || a.activeTab != tab || a.view.zoom != 1.75 || a.view.scrollX != 12 || a.view.scrollY != 100 || a.view.draft == "" {
			t.Fatalf("switch failed or changed current document: mode %v, zoom %v, scroll %v %v",a.readOnly,a.view.zoom,a.view.scrollX,a.view.scrollY)
		}
		if a.view.layoutGridVisible()==reading || !tab.gridVisible {t.Fatal("grid visibility or stored preference")}
		_, ids := a.toolNavigationLayout()
		if slices.Contains(ids,idMergeTab) == reading { t.Fatal("wrong tool visibility") }
	}
	a.view.draft = ""
	a.removeDocumentTab(tab)
	if !a.home.visible || len(a.tabs) != 0 { t.Fatal("closing last tab did not restore home") }
}
