package main

import "testing"

func TestPrintDialogActionPalette(t *testing.T){
 for name:=range uiPalettes.Palettes{for _,mode:=range []string{"dark","light"}{
  c:=uiPalettes.colors(uiTheme{name,mode})
  for i:=0;i<16;i++{
   primary,disabled,hover,focus:=i&1!=0,i&2!=0,i&4!=0,i&8!=0
   s:=printDialogActionStyle(c,primary,disabled,hover,focus)
   f,b:=paletteLuminance(s.ink),paletteLuminance(s.fill)
   ratio:=(max(f,b)+0.05)/(min(f,b)+0.05)
   if ratio<4.5{t.Errorf("%s/%s state %d contrast %.2f",name,mode,i,ratio)}
   if disabled&&(s.fill!=c["panel"]||s.ink!=c["muted"]){t.Fatal("disabled",name,mode)}
   if primary&&!disabled&&!hover&&s.fill!=c["accentStrong"]{t.Fatal("primary",name,mode)}
   if focus&&!disabled&&s.edge!=c["focus"]{t.Fatal("focus",name,mode)}
  }
 }}
}

func TestPrintDialogFieldPalette(t *testing.T){
 for name:=range uiPalettes.Palettes{for _,mode:=range []string{"dark","light"}{
  c:=uiPalettes.colors(uiTheme{name,mode})
  for i:=0;i<8;i++{
   input,disabled,selected:=i&1!=0,i&2!=0,i&4!=0
   s:=printDialogFieldStyle(c,input,disabled,selected)
   f,b:=paletteLuminance(s.ink),paletteLuminance(s.fill)
   ratio:=(max(f,b)+0.05)/(min(f,b)+0.05)
   if ratio<4.5{t.Errorf("%s/%s field state %d contrast %.2f",name,mode,i,ratio)}
   if disabled&&s.ink!=c["muted"]{t.Fatal("disabled",name,mode)}
   if selected&&!disabled&&s.fill!=c["selected"]{t.Fatal("selected",name,mode)}
  }
 }}
}

func TestPrintChoiceDisabledPalette(t *testing.T){
 for name:=range uiPalettes.Palettes{for _,mode:=range []string{"dark","light"}{
  c:=uiPalettes.colors(uiTheme{name,mode})
  for _,selected:=range []bool{false,true}{
   s:=printChoiceStyle(c,selected,true,true)
   if s!=printChoiceStyle(c,selected,true,false)||s.fill!=c["panel"]||s.ink!=c["muted"]{t.Fatal(name,mode,selected)}
   if s==printChoiceStyle(c,selected,false,false){t.Fatal("no disabled distinction")}
  }
 }}
}
