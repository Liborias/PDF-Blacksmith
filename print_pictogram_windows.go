package main

import "image/color"

type printPictogramKey struct {
 symbol string
 width,height int
 ink,accent,background paletteColor
 disabled bool
}
var printPictogramCache=map[printPictogramKey]*printBitmap{}

// Separate from drawUIIcon: retain rectangular layout and fixed CMY.
func drawPrintPictogram(dc uintptr,symbol string,x,y,width,height int,ink,accent,background paletteColor) {
 drawPrintPictogramState(dc,symbol,x,y,width,height,ink,accent,background,false)
}
func drawPrintPictogramState(dc uintptr,symbol string,x,y,width,height int,ink,accent,background paletteColor,disabled bool) {
 key:=printPictogramKey{symbol,width,height,ink,accent,background,disabled}
 bitmap:=printPictogramCache[key]
 if bitmap==nil {
  rgba:=func(c paletteColor)color.RGBA{return color.RGBA{c.red,c.green,c.blue,255}}
  pixels:=rasterPrintPictogram(symbol,width,height,rgba(ink),rgba(accent),rgba(background))
  if pixels==nil{return}
  if disabled{mutePrintPictogram(pixels,rgba(background))}
  bitmap=&printBitmap{width:width,height:height,pixels:pixels}
  if len(printPictogramCache)>=96 {clear(printPictogramCache)}
  printPictogramCache[key]=bitmap
 }
 drawBitmap(dc,bitmap,x,y,width,height)
}
