package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	idOCRTab = 270 + iota
	idOCRScope
	idOCRLanguage
	idOCRRun
	idOCRUndo
)

type ocrPanel struct {
	undoVisible bool
	scope, pageRange, language, start, undo, report uintptr
	areaMode                                        int
}

func (a *app) buildOCRPanel() {
	p := &a.ocr
	a.beginPropertySection(uiOCRPages, 16, uiOCRPagesHelp)
	p.scope = a.uiCombo(idOCRScope, 16, 42, 145, pageScopeNames)
	a.bindUIHelp(p.scope, uiOCRPagesHelp)
	p.pageRange = a.edit(169, 42, 145, false)
	a.bindUICue(p.pageRange, uiRangeExample)
	a.bindUIHelp(p.pageRange, uiRangeExample)
	a.beginPropertySection(uiRecognitionLanguage, 86, uiRecognitionLanguageHelp)
	p.language = a.uiCombo(idOCRLanguage, 16, 112, 298, []uiMessage{uiCzechEnglish, uiCzechLanguage, uiEnglishLanguage})
	a.bindUIHelp(p.language, uiRecognitionLanguageHelp)
	a.addingSection = 0
	p.start = a.uiTextIconButton(uiRecognizeText, idOCRRun, 16, 154, 34)
	p.undo = a.uiTextIconButton(uiUndoOCR, idOCRUndo, 56, 154, 34)
	a.addPropertyIconHelpRow(192, uiIconHelpOCRDefault, []propertyIconHelpItem{
		{p.start, "i-nav_ocr", uiIconHelpOCRRun},
		{p.undo, "i-undo", uiIconHelpOCRUndo},
	})
	watchNavigationHover(p.start)
	watchNavigationHover(p.undo)
	p.report = a.readout(16, 244, 298, 144)
}

func (a *app) startOCR() {
	if a.busy || !a.view.ready() {
		return
	}
	req := a.view.request("ocr")
	if !a.selectPages(&req, a.ocr.scope, a.ocr.pageRange) {
		return
	}
	languages := [...]string{"ces+eng", "ces", "eng"}
	req.OCRLanguage = languages[max(0, comboIndex(a.ocr.language))]
	a.runDocumentDraft(req, "Rozpoznávám text na vybraných stranách…", a.ocr.report)
}

func (a *app) runDocumentDraft(req request, status string, report uintptr) {
	a.runDamagedDraft(req, status, report, nil)
}

func (a *app) runDamagedDraft(req request, status string, report uintptr, damage *pageDamage) {
	var err error
	req.Output, err = a.documentDraftPath()
	if err != nil {
		a.report("Pracovní PDF se nepodařilo vytvořit.\n" + err.Error())
		return
	}
	if req.SwapPlanID != "" || req.Action=="text_batch" || req.Action=="font_restore" {
		req.PageLocal = true
	} else if a.view.hasPageEdits() {
		a.view.includeEdits(&req)
	} else {
		req.PageLocal = req.Action == "text_edit" || req.Action == "object_edit" || req.Action == "ocr"
	}
	if report != 0 {
		setText(report, status)
	}
	if a.run(req) {
		a.draftDamage = damage
		a.reportStatus(status)
	} else {
		a.retiredDrafts = append(a.retiredDrafts, req.Output)
		a.pruneDrafts()
	}
}

func (a *app) documentDraftPath() (string, error) {
	if a.workDir == "" {
		root, err := os.MkdirTemp("", "pdf-blacksmith-")
		if err != nil {
			return "", err
		}
		a.workDir = root
	}
	folder, err := os.MkdirTemp(a.workDir, "edit-")
	if err != nil {
		return "", err
	}
	name := filepath.Base(a.view.path)
	if !strings.EqualFold(filepath.Ext(name), ".pdf") {
		name += ".pdf"
	}
	return filepath.Join(folder, name), nil
}

func (a *app) applyDocumentDraft(req request, result response) bool {
	info, err := os.Stat(req.Output)
	count := len(a.view.order)
	if req.InsertPages != nil {
		count += len(req.InsertPages.Source.View.Pages)
	}
	if err != nil || result.View == nil {
		return false
	}
	v := a.view
	base := v.documentContent
	data := result.View
	edit := pageEdit{draftBase: &base, draftAction: req.Action}
	if req.ObjectEdit != nil && data.OrderMemberToken != 0 {
		path := req.ObjectEdit.OrderGroupPath
		destination := path
		switch req.ObjectEdit.Operation {
		case "extract_group_member":
			destination = parentLayerRowID(path)
		case "insert_group_member", "move_layers":
			destination = data.MemberGroupPath
		}
		edit.memberOrder = &layerMemberEdit{
			page: v.page,
			before: layerMemberLocation{group: path, token: req.ObjectEdit.Token, tokens: req.ObjectEdit.Tokens},
			after: layerMemberLocation{group: destination, token: data.OrderMemberToken, tokens: data.OrderMemberTokens},
		}
	}
	if req.SwapPlanID != "" || req.Action=="text_batch" || req.Action=="font_restore" {
		count = len(v.sizes)
		if !req.PageLocal || data.Pages != count || len(data.ChangedPages)==0 { return false }
	}
	if req.PageLocal && data.Pages == count && len(data.ChangedPages) != 0 {
		for _, page := range data.ChangedPages {
			if page < 1 || page > len(v.sizes) {
				return false
			}
		}
		a.dropRedo(a.activeTab)
		next := base
        next.recordTextChanges(req,data)
        if req.SwapPlanID!="" && req.Adjust!=nil && req.Adjust.recent.label!="" {
            a.recentFonts=rememberFont(a.recentFonts,req.Adjust.recent)
        }
		// Optional partial geometry is checked against the unchanged reader dimensions.
		next.geometry = refreshReaderGeometry(base.geometry, base.sizes, data.ChangedPages, data.ChangedPageGeometry)
		next.draft, next.draftInfo = req.Output, info
		if req.SwapPlanID == "" {
			next.workingPages = v.remapWorkingPages(data.ChangedPages, data.WorkingRemap)
		}
		visuallyUnchanged := req.Action == "ocr" || (req.ObjectEdit != nil &&
			(req.ObjectEdit.Operation == "rename_object_group" || req.ObjectEdit.Operation == "extract_group_member" ||
			req.ObjectEdit.Operation == "insert_group_member"))
		edit.changedPages, edit.damage, edit.visuallyUnchanged = data.ChangedPages, a.draftDamage, visuallyUnchanged
		next.history = []pageEdit{edit}
		a.swapLocalVersion(next, data.ChangedPages, a.draftDamage, visuallyUnchanged)
		a.restoreOrderedLayerMember(edit.memberOrder, true)
		return true
	}
	if len(data.Sizes) != count {
		return false
	}
	a.dropRedo(a.activeTab)
	scope, _ := a.scopeControls()
	automaticScope := a.thumbnailScopes[scope]
	w, h := v.viewportSize()
	anchor, found := v.spread.anchor(v.scrollX+w/2, v.scrollY+h/2)
	query := getText(v.search.input)
	v.resetDocument()
	v.redacted,v.fontHistory=base.redacted,base.fontHistory
 v.path, v.password, v.original = base.path, base.password, base.original
	v.draft, v.draftInfo = req.Output, info
	v.page, v.zoom, v.continuous, v.fitMode = base.page, base.zoom, base.continuous, base.fitMode
	v.thumbnailScale, v.pageSelection = base.thumbnailScale, slices.Clone(base.pageSelection)
	if insert := req.InsertPages; insert != nil {
		v.page = insert.Before
		v.pageSelection = make([]int, len(insert.Source.View.Pages))
		for i := range v.pageSelection {
			v.pageSelection[i] = insert.Before + i
		}
		found = false
	}
	v.history = []pageEdit{edit}
	v.resumeReader()
	v.syncReadingControls()
	v.applyDescription(result.View)
 // The backend writes draft order and inserts new pages at a zero-based position.
 // PDF rotation changes /Rotate, not raw coordinate axes.
 before,inserted:=len(base.order),0
 if insert:=req.InsertPages;insert!=nil{before,inserted=insert.Before,len(insert.Source.View.Pages)}
 v.guides=remapLayoutGuides(base.guides,len(base.sizes),base.order,before,inserted,len(v.sizes))
	if automaticScope {
		a.applyThumbnailScope()
	}
	if found {
		v.restore(anchor, w/2, h/2)
	}
	v.setSearchInputs(query)
	v.updateDocumentInfo()
	v.changedViewport()
	a.restoreOrderedLayerMember(edit.memberOrder, true)
	return true
}

func (a *app) undoDocumentDraft(edit pageEdit) {
	action := edit.draftAction
	if len(edit.changedPages) > 0 {
		a.swapLocalVersion(*edit.draftBase, edit.changedPages, edit.damage, edit.visuallyUnchanged)
	} else {
		a.restoreDocumentVersion(*edit.draftBase)
	}
	a.restoreOrderedLayerMember(edit.memberOrder, false)
	messages := map[string]string{"ocr": "Poslední rozpoznávání OCR bylo vráceno.",
		"insert_pages": "Vložení stránek bylo vráceno.", "object_edit": "Úprava objektu byla vrácena.",
		"text_edit": "Poslední úprava textu byla vrácena."}
	a.report(messages[action])
}

func (a *app) restoreDocumentVersion(base documentContent) {
	v := a.view
	scope, _ := a.scopeControls()
	automaticScope := a.thumbnailScopes[scope]
	v.resetDocument()
	v.documentContent = base
	v.resumeReader()
	v.syncReadingControls()
	v.refreshBookmarks(-1)
	v.updatePageList()
	v.rebuild(false)
	v.updateDocumentInfo()
	v.changedViewport()
	a.updateActions()
	if automaticScope {
		a.applyThumbnailScope()
	}
}

func (a *app) retireDocumentDrafts(content documentContent) {
	if content.draft != "" {
		a.retiredDrafts = append(a.retiredDrafts, content.draft)
	}
	for _, edit := range content.history {
		if edit.draftBase != nil {
			a.retireDocumentDrafts(*edit.draftBase)
		}
	}
}

func (a *app) pruneDrafts() {
	if a.busy || a.view.hasRenderJobs() || a.comparison.view.hasRenderJobs() || a.view.search.task != nil {
		return
	}
	a.retiredDrafts = slices.DeleteFunc(a.retiredDrafts, func(path string) bool {
		if path == "" {
			return true
		}
		if slices.ContainsFunc(a.merge.entries, func(entry mergeEntry) bool { return entry.input.Path == path }) {
			return false
		}
		return os.RemoveAll(filepath.Dir(path)) == nil
	})
}

func (a *app) cleanupDrafts() {
	if a.workDir == "" {
		return
	}
	for range 10 {
		if os.RemoveAll(a.workDir) == nil {
			return
		}
		time.Sleep(80 * time.Millisecond)
	}
}
