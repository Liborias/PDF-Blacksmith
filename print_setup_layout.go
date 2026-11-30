package main

// Coordinates in logical pixels; only the setup panel scrolls. A small
// work area uses stacked regions rather than an oversized dialog.
type printLayoutRect struct{x,y,w,h int}
type printSetupLayout struct {
 settings,preview,details,previous,next,count,retry,print,cancel,zoomOut,zoomIn,zoomLabel,zoomFit printLayoutRect
 stacked bool
}
func planPrintSetupLayout(w,h int)(printSetupLayout,bool) {
 var l printSetupLayout
 if w<260||h<260{return l,false}
 const margin=12
 const minPreviewHeight=48 // two 12 px margins plus at least 24 px for paper
 bottom:=h-48
 previewX,previewY,previewW:=margin,margin,w-2*margin
 if w>=600 {
  left:=min(330,w/2-12)
  l.settings=printLayoutRect{margin,margin,left,bottom-margin-8}
  previewX=margin+left+12
  previewW=w-previewX-margin
 } else {
  l.stacked=true
  settingsHeight:=min(310,max(60,(bottom-margin-12)*42/100))
  settingsHeight=min(settingsHeight,max(60,bottom-34-32-margin-12-46-minPreviewHeight))
  l.settings=printLayoutRect{margin,margin,w-2*margin,settingsHeight}
  previewY=margin+settingsHeight+12
 }
 navY:=bottom-34
 // At narrow widths use a compact two-line status, then a canvas.
 l.details=printLayoutRect{previewX,previewY,previewW,40}
 zoomY:=navY-32
 l.preview=printLayoutRect{previewX,previewY+42,previewW,zoomY-previewY-46}
 l.zoomOut=printLayoutRect{previewX,zoomY,32,28}
 l.zoomIn=printLayoutRect{previewX+36,zoomY,32,28}
 l.zoomFit=printLayoutRect{previewX+previewW-88,zoomY,88,28}
 l.zoomLabel=printLayoutRect{previewX+74,zoomY+3,previewW-168,24}
 if l.preview.h<minPreviewHeight {return printSetupLayout{},false}
 l.previous=printLayoutRect{previewX,navY,32,28}
 l.next=printLayoutRect{previewX+36,navY,32,28}
 retryWidth:=min(92,max(58,previewW/4))
 l.retry=printLayoutRect{previewX+previewW-retryWidth,navY,retryWidth,28}
 l.count=printLayoutRect{previewX+74,navY+3,max(1,previewW-80-retryWidth),24}
 buttonW:=min(128,(w-3*margin)/2)
 l.print=printLayoutRect{w-margin-buttonW,h-38,buttonW,30}
 l.cancel=printLayoutRect{l.print.x-margin-buttonW,h-38,buttonW,30}
 return l,true
}
func clampPrintSettingsScroll(total,visible,position int)int {
 return max(0,min(position,max(0,total-visible)))
}
func revealPrintSettingsControl(total,visible,position,top,bottom int)int {
 if top<position {position=top} else if bottom>position+visible {position=bottom-visible}
 return clampPrintSettingsScroll(total,visible,position)
}

func (r printLayoutRect) contains(x,y int)bool {
 return r.w>0&&r.h>0&&x>=r.x&&x-r.x<r.w&&y>=r.y&&y-r.y<r.h
}
type printWheelRegion int
const (
 printWheelOutside printWheelRegion=iota
 printWheelSettings
 printWheelPreview
 printWheelNative
)
func printWheelTarget(settings,preview printLayoutRect,x,y int,comboDropped bool)printWheelRegion {
 if comboDropped{return printWheelNative}
 if preview.contains(x,y){return printWheelPreview}
 if settings.contains(x,y){return printWheelSettings}
 return printWheelOutside
}
