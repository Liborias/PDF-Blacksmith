package main

import ("path/filepath";"strconv";"strings")

type footerInfoControls struct {
	mode, dirty, tool, name uintptr
	unsaved bool
}

func (a *app) buildFooterInfo() {
	for _, handle := range []*uintptr{&a.footerInfo.mode, &a.footerInfo.dirty, &a.footerInfo.tool} {
		*handle = a.add("STATIC", "", 0, 0, 0, 1, 22, 0x4000, 0, a.normalFont)
	}
	a.footerInfo.name = a.add("STATIC", "", 0, 0, 0, 1, 22, 0x4000|0x100|0x80, 0, a.normalFont) // ellipsis, notify, literal ampersands
}

func (a *app) footerToolCaption() string {
	if a.layoutAids.temporary || a.mode == idLayoutAids {
		return a.uiText(uiLayoutAids)
	}
	for _, tab := range workspaceTabs {
		if tab.id == a.tool {
			name := a.uiText(tab.name)
			switch {
			case a.tool == idFileTab && a.mode == idExportTab:
				return name + " → " + a.uiText(uiExport)
			case a.tool == idFileTab && a.mode == idSignTab:
				return name + " → " + a.uiText(uiSignature)
			case a.tool == idBrowseTab && a.mode == idPagesTab:
				return name + " → " + a.uiText(uiPages)
			}
			if a.effectiveLeftDock().showsPrimary() && a.toolsWidth>0 {
				plan,ids:=a.toolNavigationLayout()
				for i,id:=range ids {
					if id==a.tool && plan.rows[i].height>=a.scale(18) {
						return "" // The selected tool is visible in the panel.
					}
				}
			}
			return name
		}
	}
	return ""
}

func (a *app) refreshFooterInfo() {
	p := &a.footerInfo
	if p.mode == 0 || a.view == nil {
		return
	}
	v := a.view
	mode, dirty, name, path := "", "", "", ""
	p.unsaved = v.ready() && (v.changed() || a.inlineDirty())
	if v.ready() {
		if v.path != "" { path = v.path; name = filepath.Base(path) }
		key := uiPageByPage
		if v.overview {
			key = uiPageOverview
		} else if v.continuous {
			key = uiContinuous
		}
		mode = a.uiText(key)
		key = uiFooterNoChanges
		if p.unsaved {
			key = uiFooterUnsaved
		}
		dirty = a.uiText(key)
	}
	for _, entry := range []struct{ handle uintptr; label string }{
		{p.mode, mode}, {p.dirty, dirty}, {p.tool, a.footerToolCaption()}, {p.name, name},
	} {
		if getText(entry.handle) != entry.label {
			setText(entry.handle, entry.label)
			invalidate(entry.handle)
		}
	}
	if a.tooltipCaptions[p.name].label != path { a.setTooltip(p.name, path) }
}

func (a *app) layoutFooterInfo() {
	p := &a.footerInfo
	d := a.scale
	x, y := d(12), a.height-d(33)
	available := max(0, a.width-x-d(13))
	idle := []uintptr{p.mode, p.dirty, p.tool, p.name, a.focusHelp, a.status}
	if a.full {
		a.layoutExportProgress(x, y, available)
		for _, handle := range idle {
			showControl(handle,false)
		}
		return
	}
	a.refreshFooterInfo()
	if !a.comparisonVisible() && a.view.ready() && available>=d(415) {
		v:=a.view
		start:=a.width-d(13)-d(287)
		for _,entry:=range []struct{h uintptr; width int}{{v.previous,d(28)},{v.pageInput,d(51)},{v.location,d(62)},{v.next,d(28)},{v.footerSelection,d(102)}} {
			place(entry.h,start,y,entry.width,d(25));showControl(entry.h,true);start+=entry.width+d(3)
		}
		available=max(0,available-d(295))
		a.setComparisonLabel(v.footerSelection,a.pageSelectionCaption(v))
	}
	if a.layoutExportProgress(x, y, available) {
		for _, handle := range idle {
			showControl(handle, false)
		}
		return
	}
	measure := func(keys ...uiMessage) int {
		width := 0
		for _, key := range keys {
			width = max(width,a.captionWidth(a.uiText(key),a.normalFont))
		}
		return width+d(10)
	}
	mode := 0 // The view mode is already indicated in the header.
	dirty := measure(uiFooterNoChanges,uiFooterUnsaved)
	// The active tool can change without a resize; give it a stable slot.
	tool := 0
	if a.footerToolCaption() != "" { tool=d(172) }
	nameWidth := 0
	if name := getText(p.name); name != "" { nameWidth = a.captionWidth(name,a.normalFont)+d(10) }
	widths := fitFooterSlotsWithName(available,d(8),mode,dirty,tool,d(70),d(140),d(400),nameWidth,d(80))
	for _, entry := range []struct{ handle uintptr; width int }{
		{p.name,widths.name},{a.status,widths.status},{a.focusHelp,widths.help},{p.mode,widths.mode},
		{p.dirty,widths.dirty},{p.tool,widths.tool},
	} {
		show := entry.width > 0
		if show {
			place(entry.handle,x,y,entry.width,d(22))
			x += entry.width+d(8)
		}
		showControl(entry.handle,show)
	}
}

func pageNumberText(v *documentView) string {
 if v==nil || !v.ready() {return ""};return strconv.Itoa(v.page+1)
}
func (a *app) pageSelectionCaption(v *documentView) string {
 if v==nil || !v.ready() {return ""}
 return a.uiLocale.formatMessage(localizedMessage{uiThumbnailSelection,[]any{len(v.selectedPagePositions()),len(v.order)}})
}
func (a *app) footerPageInput(msg *winMessage) bool {
 if msg.message!=0x0100 || (msg.wParam!=0x0d && msg.wParam!=0x1b) {return false}
 v:=a.view
 tab:=a.activeTab
 if a.comparisonVisible() {
  found:=false
  for i,p:=range a.comparison.panes {if msg.window==p.pageInput {found=true;tab=a.comparison.tabs[i];if tab!=a.activeTab {v=a.comparison.view};break}}
  if !found {return false}
 } else if msg.window!=v.pageInput {return false}
 if v==nil || !v.ready() {return true}
 handle:=msg.window
 if msg.wParam==0x1b {setText(handle,pageNumberText(v));sendMessage.Call(handle,0x00b1,0,^uintptr(0));return true}
 index,err:=strconv.Atoi(strings.TrimSpace(getText(handle)))
 if err!=nil || index<1 || index>len(v.order) || a.busy {user32.NewProc("MessageBeep").Call(0);sendMessage.Call(handle,0x00b1,0,^uintptr(0));return true}
 navigate:=func(){
  target:=a.view
  if tab!=a.activeTab {if !a.comparisonVisible() || a.comparison.tab!=tab {return};target=a.comparison.view}
  if target==nil || !target.ready() || a.busy || index>len(target.order) {return}
  target.gotoPage(index-1,false)
  setText(handle,pageNumberText(target));sendMessage.Call(handle,0x00b1,0,^uintptr(0))
 }
 if v==a.view && a.saveInlineBefore(navigate) {return true};navigate();return true
}
