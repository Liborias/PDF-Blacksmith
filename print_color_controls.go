package main

// Negative dmPrintQuality values represent driver-defined quality modes;
// never display one as an invented numeric DPI pair.
func confirmedPrintResolution(mode []byte)(printerResolution,bool){
 x,xok:=printerModeValue(mode,printerFieldQuality)
 y,yok:=printerModeValue(mode,printerFieldYResolution)
 return printerResolution{x,y},xok&&yok&&x>0&&y>0
}
func printResolutionChoices(mode []byte,c printerCapabilities)([]printerResolution,int){
 if _,ok:=printerModeValue(mode,printerFieldQuality);!ok{return nil,-1}
 if _,ok:=printerModeValue(mode,printerFieldYResolution);!ok{return nil,-1}
 if c.fields&(printerFieldQuality|printerFieldYResolution)!=(printerFieldQuality|printerFieldYResolution){return nil,-1}
 actual,known:=confirmedPrintResolution(mode)
 options:=make([]printerResolution,0,len(c.resolutions))
 selected:=-1
 for _,r:=range c.resolutions{
  if r.x<=0||r.y<=0||r.x>32767||r.y>32767{continue}
  if known&&r==actual{selected=len(options)}
  options=append(options,r)
 }
 return options,selected
}
// Approximate grayscale simulation of the preview's private BGRA buffer.
// This is neither ICC conversion, K separation nor a printer proof.
func simulatePrintMonochrome(pixels []byte){
 for i:=0;i+3<len(pixels);i+=4{
  v:=byte((uint32(pixels[i])*114+uint32(pixels[i+1])*587+uint32(pixels[i+2])*299+500)/1000)
  pixels[i],pixels[i+1],pixels[i+2]=v,v,v
 }
}
