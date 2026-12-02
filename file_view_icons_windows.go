package main

// These controls dispatch the original File and header commands. No second
// save, view, comparison or zoom implementation is introduced.
func (a *app) buildFilePropertyIcons() {
	a.filePropertyIcons = make(map[int]uintptr)
	items := []struct {
		id int
		label, detail uiMessage
		symbol string
	}{
		{idOpen, uiIconFileOpenKey, uiIconHelpFileOpen, "i-open_document"},
		{idSaveDocument, uiIconFileSaveKey, uiIconHelpFileSave, "i-save"},
		{idSaveDocumentAs, uiIconFileSaveAsKey, uiIconHelpFileSaveAs, "i-save_copy"},
		{idExportTab, uiExport, uiIconHelpFileExport, "i-export"},
		{idPrintDocument, uiIconFilePrintKey, uiIconHelpFilePrint, "i-print"},
	}
	var row []propertyIconHelpItem
	for i, item := range items {
		h := a.uiTextIconButton(item.label,item.id,fileIconInset+i*fileIconPitch,16,fileIconWidth)
		a.filePropertyIcons[item.id] = h
		row = append(row,propertyIconHelpItem{h,item.symbol,item.detail})
	}
	a.addPropertyIconHelpRow(54,uiIconHelpFileDefault,row)
}

func (a *app) syncFilePropertyIcons() {
	for id,h := range a.filePropertyIcons {
		setEnabled(h,a.fileOptionEnabled(id))
	}
}

func (a *app) buildViewPropertyIcons() {
	a.viewPropertyIcons = make(map[int]uintptr)
	add := func(id int, label, detail uiMessage, symbol string, x,y int) propertyIconHelpItem {
		h := a.uiTextIconButton(label,id,x,y,34)
		a.viewPropertyIcons[id] = h
		return propertyIconHelpItem{h,symbol,detail}
	}
	a.addPropertyIconHelpRow(54,uiIconHelpViewDefault,[]propertyIconHelpItem{
		add(idFullscreen,uiViewFullscreen,uiIconHelpViewFullscreen,"i-fullscreen",16,16),
		add(idCompareOpen,uiStartSideBySide,uiIconHelpViewCompare,"i-side_by_side",56,16),
	})
	a.comparison.button = a.viewPropertyIcons[idCompareOpen]
	a.beginPropertySection(uiViewMode,106,uiViewModeHelp)
	a.view.flow = a.uiCombo(idReaderFlow,16,128,298,[]uiMessage{uiFlowContinuous,uiPageByPage})
	chooseCombo(a.view.flow,1)
	a.addPropertyIconHelpRow(166,uiViewModeHelp,[]propertyIconHelpItem{
		add(idHeaderFlow,uiSwitchToContinuous,uiIconHelpViewPages,"i-view_pages",16,128),
		add(idHeaderOverview,uiPageOverview,uiIconHelpViewOverview,"i-nav_thumbnails",56,128),
	})
	a.addPropertyIconHelpRow(252,uiViewModeHelp,[]propertyIconHelpItem{
		add(idHeaderFitPage,uiFitPage,uiIconHelpViewFitPage,"i-fit_page",16,214),
		add(idHeaderFitWidth,uiFitWidth,uiIconHelpViewFitWidth,"i-fit_width",56,214),
		add(idHeaderActualSize,uiActualSize,uiIconHelpViewActual,"i-zoom_1_1",96,214),
	})
}

func (a *app) syncViewPropertyIcons() {
	if len(a.viewPropertyIcons)==0 { return }
	v:=a.view
	ready:=v.ready() && !a.busy
	for id,h:=range a.viewPropertyIcons {
		enabled,active:=ready,false
		switch id {
		case idFullscreen:
			enabled=!a.busy
		case idCompareOpen:
			enabled=!a.busy && (a.comparisonVisible() || ready && len(a.tabs)>1)
			active=a.comparisonVisible()
			label,detail:=uiStartSideBySide,uiIconHelpViewCompare
			if active { label,detail=uiStopSideBySide,uiIconHelpViewCompareClose }
			a.syncPropertyIconCaption(h,label)
			a.updatePropertyIconHelpItem(h,"i-side_by_side",detail)
		case idHeaderFlow:
			active=ready && !v.overview
			label,symbol,detail:=uiSwitchToContinuous,"i-view_pages",uiIconHelpViewPages
			if v.continuous { label,symbol,detail=uiSwitchToPages,"i-view_continuous",uiIconHelpViewContinuous }
			a.syncPropertyIconCaption(h,label)
			a.updatePropertyIconHelpItem(h,symbol,detail)
		case idHeaderOverview:
			active=ready && v.overview
		case idHeaderFitPage:
			enabled=ready && (!v.overview || len(v.pageSelection)>0)
			active=ready && !v.overview && v.fitMode==readingZoomFitPage
			label,detail:=uiFitPage,uiIconHelpViewFitPage
			if v.overview { label,detail=uiOverviewFit,uiIconHelpViewOverviewFit }
			a.syncPropertyIconCaption(h,label)
			a.updatePropertyIconHelpItem(h,"i-fit_page",detail)
		case idHeaderFitWidth:
			active=ready && !v.overview && v.fitMode==readingZoomFitWidth
		case idHeaderActualSize:
			active=ready && !v.overview && v.fitMode==readingZoomActual
		}
		setEnabled(h,enabled)
		// Do not invalidate an unchanged checked state on every raster update.
		if a.checked(h)!=active { a.setChecked(h,active) }
	}
	a.refreshPropertyIconHelp()
}
