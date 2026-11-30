package main

import (
 "image/color"
 "math"
)

func printPictogramDuplexSymbol(landscape bool,duplex int) string {
 switch duplex {
 case 1:return "i-print_simplex"
 case 2:if landscape{return "i-print_duplex_long_landscape"};return "i-print_duplex_long_portrait"
 case 3:if landscape{return "i-print_duplex_short_landscape"};return "i-print_duplex_short_portrait"
 }
 return ""
}

func printPictogramDimensions(symbol string)(float64,float64,bool) {
 if symbol=="i-print_color"||symbol=="i-print_mono" {return 64,64,true}
 shape,ok:=printPictogramShapes[symbol]
 return shape.width,shape.height,ok
}

func pictogramMix(a,b color.RGBA,alpha float64) color.RGBA {
 mix:=func(x,y uint8)uint8{return uint8(math.Round(float64(x)*(1-alpha)+float64(y)*alpha))}
 return color.RGBA{mix(a.R,b.R),mix(a.G,b.G),mix(a.B,b.B),255}
}
func pictogramLineDistance(x,y float64,l printPictogramLine)float64 {
 dx,dy:=l.x2-l.x1,l.y2-l.y1
 t:=0.
 if dx!=0||dy!=0 {t=max(0.,min(1.,((x-l.x1)*dx+(y-l.y1)*dy)/(dx*dx+dy*dy)))}
 return math.Hypot(x-l.x1-t*dx,y-l.y1-t*dy)
}
func printPictogramSample(symbol string,x,y float64,ink,accent,bg color.RGBA)color.RGBA {
 white:=color.RGBA{255,255,255,255}
 black:=color.RGBA{34,34,34,255}
 if symbol=="i-print_mono" {
  d:=math.Hypot(x-32,y-32)
  if math.Abs(d-24)<=2.4 {return ink}
  if d<24 {if x<32{return black};return white}
  return bg
 }
 if symbol=="i-print_color" {
  dc,dm,dy:=math.Hypot(x-23,y-24),math.Hypot(x-41,y-24),math.Hypot(x-32,y-39.588)
  if math.Abs(dc-17)<=1.6||math.Abs(dm-17)<=1.6||math.Abs(dy-17)<=1.6 {return white}
  c,m,yellow:=dc<17,dm<17,dy<17
  switch {
  case c&&m&&yellow:return color.RGBA{37,37,37,255}
  case c&&m:return color.RGBA{48,69,174,255}
  case c&&yellow:return color.RGBA{0,143,75,255}
  case m&&yellow:return color.RGBA{232,59,36,255}
  case c:return color.RGBA{0,182,227,255}
  case m:return color.RGBA{237,0,140,255}
  case yellow:return color.RGBA{243,217,0,255}
  }
  return bg
 }
 // Combine same-style segment coverage instead of repeatedly darkening
 // joins. Accent arrow is drawn over the body.
 shape:=printPictogramShapes[symbol]
 opacity,accentOpacity:=0.,0.
 for _,line:=range shape.lines {
  if x<min(line.x1,line.x2)-line.width/2 || x>max(line.x1,line.x2)+line.width/2 || y<min(line.y1,line.y2)-line.width/2 || y>max(line.y1,line.y2)+line.width/2 {continue}
  if pictogramLineDistance(x,y,line)<=line.width/2 {
   if line.accent {accentOpacity=max(accentOpacity,line.opacity)} else {opacity=max(opacity,line.opacity)}
  }
 }
 return pictogramMix(pictogramMix(bg,ink,opacity),accent,accentOpacity)
}

// Fit the approved SVG proportions into the requested rectangle without
// distortion. Supersample onto an opaque background for the Win32 DIB.
func rasterPrintPictogram(symbol string,width,height int,ink,accent,bg color.RGBA) []byte {
 sw,sh,ok:=printPictogramDimensions(symbol)
 if !ok||width<=0||height<=0||width>512||height>512 {return nil}
 scale:=min(float64(width)/sw,float64(height)/sh)
 ox,oy:=(float64(width)-sw*scale)/2,(float64(height)-sh*scale)/2
 pixels:=make([]byte,width*height*4)
 const samples=4
 for y:=0;y<height;y++ {for x:=0;x<width;x++ {
  r,g,b:=0,0,0
  for sy:=0;sy<samples;sy++ {for sx:=0;sx<samples;sx++ {
   px:=(float64(x)+(float64(sx)+.5)/samples-ox)/scale
   py:=(float64(y)+(float64(sy)+.5)/samples-oy)/scale
   c:=bg
   if px>=0&&py>=0&&px<sw&&py<sh {c=printPictogramSample(symbol,px,py,ink,accent,bg)}
   r+=int(c.R);g+=int(c.G);b+=int(c.B)
  }}
  i:=(y*width+x)*4
  pixels[i],pixels[i+1],pixels[i+2],pixels[i+3]=byte(b/16),byte(g/16),byte(r/16),255
 }}
 return pixels
}
