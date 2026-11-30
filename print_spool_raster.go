package main

import (
 "bytes"
 "image/png"
)

// Spool may request a 4096 px long edge, unlike the preview's smaller
// pixel budget. Bound both axes and the total decoded BGRA allocation.
const maxPrintSpoolDimension=4096
const maxPrintSpoolPixels=maxPrintSpoolDimension*maxPrintSpoolDimension
func validPrintSpoolBitmap(width,height int)bool{
 return width>0&&height>0&&width<=maxPrintSpoolDimension&&height<=maxPrintSpoolDimension&&width<=maxPrintSpoolPixels/height
}
func validPrintSpoolPNG(data []byte)bool{
 cfg,err:=png.DecodeConfig(bytes.NewReader(data))
 return err==nil&&validPrintSpoolBitmap(cfg.Width,cfg.Height)
}
