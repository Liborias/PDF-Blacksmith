package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestInlineTextToolsComparison(t *testing.T) {
	owner := newTestRichEdit(t)
	previous, proc, save := window, compareProc, saveToolsProc
	defer func() { window, compareProc, saveToolsProc = previous, proc, save }()
	a := &app{dpi: 96, window: owner, uiLocale: uiCzech}
	window = a
	var painted [2]bool
	var sample, manual, filtered bool
	compareProc = syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
		result := compareMessage(h, m, w, l)
		if m == 0x2b && (w == 25 || w == 26) {
			painted[w-25] = result == 1
		}
		if m == 0x110 {
			sample = getText(dlgControl(h, 24)) == "Příliš žluťoučký kůň úpěl ďábelské ódy."
			manual = !comparing.plan.Auto
			setText(dlgControl(h, 20), "arial")
			setText(dlgControl(h, 24), "Test 123")
			setText(dlgControl(h, 28), "15")
			filtered = len(comparing.visible) == 1
			user32.NewProc("ShowWindow").Call(h, 5)
			user32.NewProc("RedrawWindow").Call(h, 0, 0, 0x181)
			postMessage.Call(h, wmCommand, 1, 0)
			postMessage.Call(h, wmClose, 0, 0)
		}
		return result
	})
	target, plan, ok := a.chooseReplacement("Segoe UI", &fontSwapReport{Targets: []faceTarget{
		{Key: "one", Name: "Verdana", Family: "Verdana", Category: 2, Score: 95},
		{Key: "two", Name: "Arial", Family: "Arial", Category: 2, Score: 90},
	}})
	if !ok || !manual || !sample || !filtered || target.Key != "two" || plan.Tracking != 15 || !painted[0] || !painted[1] {
		t.Fatalf("ok %v, manual %v sample %v filter %v target %v spacing %v painted %v", ok, manual, sample, filtered, target.Key, plan, painted)
	}
	for _, choice := range []uintptr{11, 12, 2} {
		saveToolsProc = syscall.NewCallback(func(h, m, w, l uintptr) uintptr {
			if m == 0x110 {
				postMessage.Call(h, wmCommand, choice, 0)
				postMessage.Call(h, wmClose, 0, 0)
			}
			return saveToolsMessage(h, m, w, l)
		})
		if got := a.confirmRedactedSave(); got != choice {
			t.Fatalf("save choice %d, got %d", choice, got)
		}
	}
}

func TestInlineTextToolsHistory(t *testing.T) {
	base := documentContent{fontHistory: []fontChange{{"A", "B", "first"}, {"C", "D", "other"}}}
	next := base
	next.recordTextChanges(request{SwapSource: "B"}, &viewResponse{Backup: "second", FaceName: "E"})
	next.recordTextChanges(request{Terms: []textTerm{{Black: true}}}, &viewResponse{})
	if !next.redacted || base.redacted || base.fontHistory[0].current != "B" || next.fontHistory[1] != (fontChange{"A", "E", "second.first"}) {
		t.Fatal("history is not independent")
	}
	next.recordTextChanges(request{Restore: "second.first"}, &viewResponse{})
	if len(next.fontHistory) != 1 || next.fontHistory[0].current != "D" || !next.redacted {
		t.Fatal("selective font restore")
	}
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
	newOperationCommand = command
	a.workDir = filepath.Join(dir, "edits")
	if err := os.MkdirAll(a.workDir, 0700); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dir, "Text.pdf")
	copyPath := filepath.Join(dir, "Text-copy.pdf")
	create := "import pikepdf as p,sys; d=p.open(sys.argv[1]); d.pages[0].Contents=d.make_stream(b'BT /F 12 Tf 72 720 Td (AAA) Tj 0 -36 Td (AA) Tj ET'); d.save(sys.argv[2])"
	if out, err := exec.Command("python", "-c", create, v.path, source).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	original, _ := os.ReadFile(source)
	v.path, v.draft, v.draftInfo = source, "", nil
	v.original, _ = os.Stat(source)
	v.rotations = []int{0}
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
	waitTerms := func(want string) {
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
	finish := func() {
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
			if result.Status != "ok" {
				t.Fatal(a.pending.Action, result.Message)
			}
			a.finish(result)
		case <-time.After(14 * time.Second):
			t.Fatal("job timed out", a.pending.Action)
		}
	}
	click(a.detailButtons[txWords])
	click(p.distinct)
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
	focus(p.query)
	for _, value := range []string{"AAAA", "AAAAA"} {
		row := p.rows[0]
		click(row.replace)
		focus(row.value)
		for _, c := range value {
			sendMessage.Call(row.value, 0x102, uintptr(c), 0)
		}
		focus(row.value)
		click(p.apply)
		finish()
		waitTerms(value)
	}
	click(a.historyButtons[0])
	waitTerms("AAAA")
	click(a.historyButtons[1])
	waitTerms("AAAAA")
	setText(p.query, "AA")
	click(p.find)
	waitTerms("AA")
	click(p.rows[0].black)
	click(p.apply)
	finish()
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
	if err != nil || strings.TrimSpace(string(out)) != "AAAAA" {
		t.Fatal("copy", err, string(out))
	}
	t.Log("Text panel: keyboard focus, 1/2/3 characters, two replacements, undo/redo, redaction, tab isolation, copy verified")
}
