package main

import (
 "bytes"
 "encoding/json"
 "image/color"
 "os"
 "strings"
 "testing"
)
func TestPrintPictogramRegistry(t *testing.T) {
 data,err:=os.ReadFile("docs/pracovni/mapa_ikon_FINAL_v6.0.json");if err!=nil{t.Fatal(err)}
 var j struct{Icons []struct{Symbol string; Renderer string}}
 if err=json.Unmarshal(data,&j);err!=nil{t.Fatal(err)}
 html,err:=os.ReadFile("docs/pracovni/rozhrani/cely_vizual_v3.26.html");if err!=nil{t.Fatal(err)}
 count:=0
 for _,i:=range j.Icons {
  if i.Renderer!="print_pictogram"{continue}
  count++
  if _,_,ok:=printPictogramDimensions(i.Symbol);!ok || !strings.Contains(string(html),`id="`+i.Symbol+`"`){t.Fatal(i.Symbol)}
 }
 if count!=12 {t.Fatal(count)}
}
func TestPrintPictogramDuplexAndColor(t *testing.T) {
 if printPictogramDuplexSymbol(false,2)!="i-print_duplex_long_portrait" || printPictogramDuplexSymbol(true,2)!="i-print_duplex_long_landscape" || printPictogramDuplexSymbol(false,3)!="i-print_duplex_short_portrait" || printPictogramDuplexSymbol(true,3)!="i-print_duplex_short_landscape"{t.Fatal("incorrect binding")}
 ink:=color.RGBA{20,30,40,255};accent:=color.RGBA{110,20,60,255};bg:=color.RGBA{230,230,230,255}
 alt:=color.RGBA{180,200,220,255}
 for _,symbol:=range []string{"i-print_color","i-print_mono","i-print_duplex_long_portrait","i-print_duplex_short_portrait","i-print_duplex_long_landscape","i-print_duplex_short_landscape","i-print_portrait","i-print_landscape","i-print_simplex","i-print_scale_custom"} {
  a:=rasterPrintPictogram(symbol,96,60,ink,accent,bg)
  if len(a)!=96*60*4 {t.Fatal(symbol)}
  visible:=false
  for i:=0;i<len(a);i+=4{if a[i]!=bg.B||a[i+1]!=bg.G||a[i+2]!=bg.R {visible=true;break}}
  if !visible{t.Fatal("empty",symbol)}
  b:=rasterPrintPictogram(symbol,96,60,alt,alt,bg)
  if bytes.Equal(a,b)!=(symbol=="i-print_color"){t.Fatal("wrong theme behavior",symbol)}
 }
 if rasterPrintPictogram("missing",30,30,ink,accent,bg)!=nil{t.Fatal("unknown symbol")}
}


func TestPrintLeafPictogramsSingleInk(t *testing.T){
 for _,size:=range []int{24,42,64}{
  for _,colors:=range [][2]color.RGBA{{{255,255,255,255},{30,30,30,255}},{{20,20,20,255},{240,240,240,255}}}{
   ink,bg:=colors[0],colors[1]
   a:=color.RGBA{173,91,128,255};b:=color.RGBA{0,180,90,255}
   coverage:=[]int{}
   for _,symbol:=range []string{"i-print_eco","i-print_standard"}{
    pixels:=rasterPrintPictogram(symbol,size,size,ink,a,bg)
    if len(pixels)!=size*size*4||!bytes.Equal(pixels,rasterPrintPictogram(symbol,size,size,ink,b,bg)){t.Fatal("accent leakage",symbol)}
    sum:=0
    for i:=0;i<len(pixels);i+=4{
     if pixels[i]!=pixels[i+1]||pixels[i]!=pixels[i+2]||pixels[i+3]!=255{t.Fatal("not monochrome",symbol)}
     d:=int(pixels[i])-int(bg.B);if d<0{d=-d};sum+=d
    }
    if sum==0{t.Fatal("empty leaf",symbol)}
    coverage=append(coverage,sum)
   }
   if coverage[1]<=coverage[0]*2{t.Fatal("solid leaf not distinguishable",size,coverage)}
  }
 }
}

func TestPrintPictogramDisabled(t *testing.T){
 for _,bg:=range []color.RGBA{{32,32,32,255},{244,244,244,255}}{
  for _,symbol:=range []string{"i-print_color","i-print_mono","i-print_portrait","i-print_duplex_long_portrait"}{
   pixels:=rasterPrintPictogram(symbol,48,48,color.RGBA{180,180,180,255},color.RGBA{173,91,128,255},bg)
   original:=append([]byte(nil),pixels...)
   mutePrintPictogram(pixels,bg)
   if bytes.Equal(original,pixels){t.Fatal("not muted",symbol)}
   for i:=0;i<len(pixels);i+=4{
    if pixels[i]!=pixels[i+1]||pixels[i]!=pixels[i+2]||pixels[i+3]!=255{t.Fatal("not gray",symbol)}
    if original[i]==bg.B&&original[i+1]==bg.G&&original[i+2]==bg.R&&pixels[i]!=bg.B{t.Fatal("changed background")}
   }
  }
 }
}
