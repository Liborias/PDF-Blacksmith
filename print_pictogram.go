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
 if symbol=="i-print_color"||symbol=="i-print_mono"||symbol=="i-print_eco"||symbol=="i-print_standard" {return 64,64,true}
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
 if symbol=="i-print_eco"||symbol=="i-print_standard" {
  return printLeafSample(symbol=="i-print_standard",x,y,ink,bg)
 }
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


// Single-ink leaf silhouettes; the solid version uses cutout veins.
// Geometry follows the approved SVG symbols (cubic curves flattened).
var printLeafOutline=[][2]float64{{16,48},{14.69003,44.81764},{13.74942,41.77025},{13.16211,38.85742},{12.91204,36.0787},{12.98315,33.43367},{13.35938,30.92188},{14.02467,28.5429},{14.96296,26.2963},{16.1582,24.18164},{17.59433,22.1985},{19.25528,20.34643},{21.125,18.625},{23.18743,17.03378},{25.4265,15.57234},{27.82617,14.24023},{30.37037,13.03704},{33.04304,11.96231},{35.82813,11.01563},{38.70956,10.19654},{41.6713,9.50463},{44.69727,8.93945},{47.77141,8.50058},{50.87768,8.18757},{54,8},{54.04716,10.86292},{53.93981,13.69502},{53.67969,16.48633},{53.26852,19.22685},{52.70804,21.90661},{52,24.51563},{51.14612,27.04391},{50.14815,29.48148},{49.00781,31.81836},{47.72685,34.04456},{46.307,36.1501},{44.75,38.125},{43.05758,39.95927},{41.23148,41.64294},{39.27344,43.16602},{37.18519,44.51852},{34.96846,45.69047},{32.625,46.67188},{30.15654,47.45276},{27.56481,48.02315},{24.85156,48.37305},{22.01852,48.49248},{19.06742,48.37146}}

func printLeafSample(solid bool,x,y float64,ink,bg color.RGBA)color.RGBA {
 inside,edge:=false,false
 for i,a:=range printLeafOutline{
  b:=printLeafOutline[(i+1)%len(printLeafOutline)]
  if (a[1]>y)!=(b[1]>y)&&x<(b[0]-a[0])*(y-a[1])/(b[1]-a[1])+a[0]{inside=!inside}
  if pictogramLineDistance(x,y,printPictogramLine{x1:a[0],y1:a[1],x2:b[0],y2:b[1]})<=1{edge=true}
 }
 stroke:=func(x1,y1,x2,y2,width float64)bool{
  return pictogramLineDistance(x,y,printPictogramLine{x1:x1,y1:y1,x2:x2,y2:y2})<=width/2
 }
 if solid{
  if stroke(9,56,16,48,3){return ink}
  if (inside||edge)&&!(stroke(16,48,40,23,2)||stroke(22,42,20,28,2)||stroke(32,32,44,32,2)){return ink}
 }else if edge||stroke(9,56,40,23,1.8)||stroke(22,42,20,28,1.8)||stroke(32,32,44,32,1.8){return ink}
 return bg
}

// Desaturate even the fixed CMY and black/white pictograms. Blend the
// luminance toward the actual button background for a clearly disabled
// appearance; leave background pixels exactly unchanged.
func mutePrintPictogram(pixels []byte,bg color.RGBA){
 for i:=0;i+3<len(pixels);i+=4{
  if pixels[i]==bg.B&&pixels[i+1]==bg.G&&pixels[i+2]==bg.R{continue}
  gray:=uint8((uint32(pixels[i])*114+uint32(pixels[i+1])*587+uint32(pixels[i+2])*299+500)/1000)
  c:=pictogramMix(color.RGBA{gray,gray,gray,255},bg,.65)
  pixels[i],pixels[i+1],pixels[i+2]=c.B,c.G,c.R
 }
}
