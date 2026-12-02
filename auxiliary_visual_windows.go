package main

import (
	"fmt"
	"strings"
	"unsafe"
)

// Pointer feedback never changes a native selection, canvas selection,
// hierarchy or search result. All three auxiliary lists share the same style.
func (a *app) auxiliaryRowStyle(item *buttonDraw, disabled, selected, nativeSelected bool) navigationStyle {
	hovered:=false
	if pane:=a.scrollPanes[item.handle];pane!=nil {
		hovered=pane.auxHoverRow==int(item.itemID)+1
	}
	style:=uiColors.navigation(panelColor,disabled,selected,false)
	if !selected && (nativeSelected || hovered && !disabled) {
		style.fill=uiColors["hover"]
	}
	return style
}

func (a *app) isAuxiliaryScrollbar(bar *panelScrollbar) bool {
	if a.view==nil { return false }
	for _,handle:=range []uintptr{a.view.bookmarkPanel.list,a.view.search.list,a.layers.list} {
		if pane:=a.scrollPanes[handle];pane!=nil && pane.bar==bar { return true }
	}
	return false
}

// Use native list hit testing, including scroll position and partial rows.
// Existing layer tooltips keep their specialized status and object metadata.
func (a *app) auxiliaryRowHover(hwnd uintptr,message uint32,wParam,lParam uintptr) {
	v:=a.view
	if v==nil || hwnd==0 { return }
	pane:=a.scrollPanes[hwnd]
	if pane==nil { return }
	var count int
	var base uiMessage
	var panel auxiliaryPanel
	switch hwnd {
	case v.bookmarkPanel.list:
		count,base,panel=len(v.bookmarkPanel.rows),uiBookmarkTree,auxiliaryBookmarks
	case v.search.list:
		count,base,panel=len(v.search.rows),uiSearchResults,auxiliaryResults
	case a.layers.list:
		count,panel=len(a.layers.rows),auxiliaryLayers
	default:
		return
	}
	row:=0
	label:=""
	switch message {
	case 0x0200: // WM_MOUSEMOVE
		if !a.busy && !a.full && !a.fileDialogActive && v.ready() && a.visibleRightAuxiliary()==panel && wParam&0x73==0 {
			xy:=point{int32(int16(lParam)),int32(int16(lParam>>16))}
			var client,bounds rect
			if ok,_,_:=getClientRect.Call(hwnd,uintptr(unsafe.Pointer(&client)));ok!=0 && contains(client,xy.x,xy.y) {
				index,_,_:=sendMessage.Call(hwnd,0x01a9,0,lParam) // LB_ITEMFROMPOINT
				if index>>16==0 && index<uintptr(count) {
					result,_,_:=sendMessage.Call(hwnd,0x0198,index,uintptr(unsafe.Pointer(&bounds))) // LB_GETITEMRECT
					if int32(result)>=0 && contains(bounds,xy.x,xy.y) && trackMouseLeave(hwnd) {
						row=int(index)+1
						switch hwnd {
						case v.bookmarkPanel.list:
							i:=v.bookmarkPanel.rows[index]
							if i>=0 && i<len(v.bookmarks) {
								label=bookmarkDisplayTitle(a.uiLocale,v.bookmarks[i].Title)
							}
						case v.search.list:
							r:=v.search.rows[index]
							if r.page!=nil && r.index>=0 && r.index<len(r.page.Hits) {
								label=fmt.Sprintf("%d · %s",r.page.Position,r.page.Hits[r.index].Text)
							}
						}
					}
				}
			}
		}
	case 0x0018,0x000a: // visibility/enable
		if wParam!=0 { return }
	case 0x0082: // destruction
		pane.auxHoverRow=0
		return
	case 0x02a3,0x0201,0x0202,0x0203,0x0204,0x0205,0x0207,0x0208,
		0x020a,0x020e,0x0115,0x0100,0x0104,0x0184,0x0197,0x0047,0x0008,0x0215:
	default:
		return
	}
	if pane.auxHoverRow!=row {
		pane.auxHoverRow=row
		invalidate(hwnd)
	}
	if base=="" { return }
	label=strings.TrimSpace(label)
	if label=="" { label=a.uiText(base) }
	if a.tooltipCaptions[hwnd].label!=label {
		if a.tooltip!=0 { sendMessage.Call(a.tooltip,0x0400+28,0,0) }
		a.setTooltip(hwnd,label)
	}
}
