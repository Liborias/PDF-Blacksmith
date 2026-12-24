package main

import (
	"strings"
	"unsafe"
)

// Restore the ordinary list help rather than deleting its keyboard help tool.
// The hovered row is display-only, never an input or a selection target.
func (a *app) setLayerHelp(kind layerHelpKind) {
	key:=uiIconHelpLayerDefault
	switch kind {
	case layerHelpBranch: key=uiIconHelpLayerBranch
	case layerHelpSelectableBranch: key=uiIconHelpLayerSelectableBranch
	case layerHelpObject: key=uiIconHelpLayerObject
	case layerHelpUnavailable: key=uiIconHelpLayerUnavailable
	case layerHelpOCG: key=uiIconHelpLayerOCG
	case layerHelpHiddenText: key=uiIconHelpLayerHiddenText
	case layerHelpHiddenTextUnavailable: key=uiIconHelpLayerHiddenTextUnavailable
	}
	if h:=a.layers.help;h!=0 {
		caption:=a.uiText(key)
		if getText(h)!=caption { setText(h,caption) }
	}
}

func (a *app) clearLayerRowTooltip() {
	p:=&a.layers
	a.setLayerHelp(layerHelpDefault)
	if p.hoverLabel=="" { return }
	p.hoverLabel=""
	if a.tooltip!=0 { sendMessage.Call(a.tooltip,0x0400+28,0,0) } // TTM_POP
	a.setTooltip(p.list,a.uiText(uiLayerTreeHelp))
}

func (a *app) layerRowHover(message uint32,wParam,lParam uintptr) {
	p,v:=&a.layers,a.view
	switch message {
	case 0x0200: // WM_MOUSEMOVE
		if a.busy || a.full || a.fileDialogActive || v==nil || !v.ready() || v.page<0 || v.page>=len(v.order) || a.visibleRightAuxiliary()!=auxiliaryLayers ||
			p.model==nil || p.failed || p.key!=(layerPageKey{a.activeTab,v.order[v.page],v.generation}) || wParam&0x73!=0 {
			a.clearLayerRowTooltip()
			return
		}
		if visible,_,_:=user32.NewProc("IsWindowVisible").Call(p.list);visible==0 {
			a.clearLayerRowTooltip()
			return
		}
		pos:=point{int32(int16(lParam)),int32(int16(lParam>>16))}
		var client,bounds rect
		ok,_,_:=getClientRect.Call(p.list,uintptr(unsafe.Pointer(&client)))
		if ok==0 || !contains(client,pos.x,pos.y) {
			a.clearLayerRowTooltip()
			return
		}
		index,_,_:=sendMessage.Call(p.list,0x01a9,0,lParam) // LB_ITEMFROMPOINT
		if index>>16!=0 || index>=uintptr(len(p.rows)) {
			a.clearLayerRowTooltip()
			return
		}
		result,_,_:=sendMessage.Call(p.list,0x0198,index,uintptr(unsafe.Pointer(&bounds))) // LB_GETITEMRECT
		if int32(result)<0 || !contains(bounds,pos.x,pos.y) || !trackMouseLeave(p.list) {
			a.clearLayerRowTooltip()
			return
		}
		row:=p.rows[index]
		label:=layerRowTooltipText(row.label,a.uiText(uiPDFLayers),strings.HasPrefix(row.id,"ocg/"))
		if label=="" { a.clearLayerRowTooltip(); return }
		object,text:=0,0
		hidden:=false
		if row.item!=nil {
			object,text=row.item.selectionObject(),row.item.Text
			hidden=row.item.Kind=="hidden_text"
		}
		if state := a.workingRowState(row); state != 0 {
			heading := uiWorkingLocked
			if state&workHidden != 0 {
				heading = uiWorkingHidden
			}
			setText(p.help, a.uiText(heading))
		} else {
		a.setLayerHelp(layerHelpForRow(strings.HasPrefix(row.id,"ocg/"),row.branch,hidden,row.item!=nil,object,text))
		}
		if p.hoverLabel!=label || a.tooltipCaptions[p.list].label!=label {
			if a.tooltip!=0 { sendMessage.Call(a.tooltip,0x0400+28,0,0) }
			a.setTooltip(p.list,label)
			if a.tooltipCaptions[p.list].label==label { p.hoverLabel=label }
		}
	case 0x0018,0x000a: // hidden or disabled
		if wParam==0 { a.clearLayerRowTooltip() }
	case 0x0082: // NCDESTROY: do not update a tool being destroyed
		p.hoverLabel=""
	case 0x02a3,0x0201,0x0202,0x0203,0x0204,0x0205,0x0207,0x0208,
		0x020a,0x020e,0x0115,0x0100,0x0104,0x0184,0x0197,0x0047,0x0008,0x0215:
		a.clearLayerRowTooltip()
	}
}
