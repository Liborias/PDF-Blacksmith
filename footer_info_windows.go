package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

type footerInfoControls struct {
	name, mode, dirty, tool uintptr
	unsaved bool
}

func (a *app) buildFooterInfo() {
	a.footerInfo.name=a.add("STATIC","",0,0,0,1,22,0x4000|0x100,0,a.normalFont)
	for _, handle := range []*uintptr{&a.footerInfo.mode, &a.footerInfo.dirty, &a.footerInfo.tool} {
		*handle = a.add("STATIC", "", 0, 0, 0, 1, 22, 0x4000, 0, a.normalFont)
	}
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
	name, mode, dirty := "", "", ""
	if tab:=a.activeTab; tab!=nil && !a.comparisonVisible() {
		path:=a.contentOf(tab).path
		if path!="" {
			name=filepath.Base(path)
			for _,other:=range a.tabs {
				if other!=tab && strings.EqualFold(name,filepath.Base(a.contentOf(other).path)) {
					name+=" · "+filepath.Dir(path)
					break
				}
			}
			if a.documentTabDirty(tab) { name+=" *" }
			a.setTooltip(p.name,path)
		}
	}
	p.unsaved = v.ready() && (v.changed() || a.inlineDirty())
	if v.ready() {
		key := uiPageByPage
		if v.overview {
			key = uiPageOverview
		} else if v.continuous {
			key = uiContinuous
		}
		if !a.comparisonVisible() {
			mode=fmt.Sprintf("%s · %d / %d · %.0f %%",a.uiText(key),v.page+1,len(v.order),v.zoomPercent())
		}
		key = uiFooterNoChanges
		if p.unsaved {
			key = uiFooterUnsaved
		}
		dirty = a.uiText(key)
	}
	for _, entry := range []struct{ handle uintptr; label string }{
		{p.name,name}, {p.mode, mode}, {p.dirty, dirty}, {p.tool, a.footerToolCaption()},
	} {
		if getText(entry.handle) != entry.label {
			setText(entry.handle, entry.label)
			invalidate(entry.handle)
		}
	}
}

func (a *app) layoutFooterInfo() {
	p := &a.footerInfo
	if a.full {
		for _, handle := range []uintptr{p.name,p.mode,p.dirty,p.tool,a.focusHelp,a.status,a.tabList} {
			showControl(handle,false)
		}
		for _,tab:=range a.tabs { showControl(tab.close,false) }
		return
	}
	a.refreshFooterInfo()
	d := a.scale
	x, y := d(12), a.height-d(33)
	available := max(0,a.width-x-d(13))
	measure := func(keys ...uiMessage) int {
		width := 0
		for _, key := range keys {
			width = max(width,a.captionWidth(a.uiText(key),a.normalFont))
		}
		return width+d(10)
	}
	hasDocument:=a.activeTab!=nil
	comparison:=a.comparisonVisible()
	gap:=d(8)
	locationPreferred:=0
	if hasDocument && !comparison && a.view.ready() {
		// Stable width based on the longest localized view name and
		// total-page digits, not the current page or changing zoom.
		total:=len(a.view.order)
		count:=fmt.Sprintf("%d / %d · 9999 %%",total,total)
		locationPreferred=measure(uiPageByPage,uiPageOverview,uiContinuous)+a.captionWidth(" · "+count,a.normalFont)
	}
	strip:=fitFooterDocumentStrip(available,gap,d(28),d(250),d(84),locationPreferred,d(140),d(70),hasDocument,len(a.tabs)>1,comparison)
	var closeHandle uintptr
	if hasDocument {
		closeHandle=a.activeTab.close
		a.setTooltip(closeHandle,a.uiText(uiClose)+" · "+filepath.Base(a.contentOf(a.activeTab).path))
	}
	a.setTooltip(a.tabList,a.uiText(uiDocumentList))
	for _,entry:=range []struct{handle uintptr;width int}{
		{p.name,strip.name},{closeHandle,strip.close},{a.tabList,strip.list},{p.mode,strip.location},
	} {
		if entry.handle==0 { continue }
		show:=entry.width>0
		if show {
			place(entry.handle,x,y,entry.width,d(22))
			x+=entry.width+gap
		}
		showControl(entry.handle,show)
	}
	available=max(0,available-strip.used)
	dirty := measure(uiFooterNoChanges,uiFooterUnsaved)
	// The active tool can change without a resize; give it a stable slot.
	tool := 0
	if a.footerToolCaption() != "" { tool=d(172) }
	widths := fitFooterSlots(available,gap,0,dirty,tool,d(70),d(140),d(400))
	for _, entry := range []struct{ handle uintptr; width int }{
		{a.status,widths.status},{a.focusHelp,widths.help},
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
