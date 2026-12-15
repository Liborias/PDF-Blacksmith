package main

import "testing"

func TestExportPanelVisibility(t *testing.T){
 for _,p:=range []string{"","print","press","digital-small","digital-high","export","flatten","pdfx-1a","pdfx-3","pdfx-4"}{
  for _,k:=range []string{"","k","rich_black","k_cmyk","fogra51","custom"}{
   for i:=0;i<8;i++{
    c:=exportContext(p,k,i&1!=0,i&2!=0,i&4!=0)
    if !c.valid{continue}
    for _,g:=range []string{"automatic","custom"}{
     v:=exportPanelVisible(c,k,g)
     if v.color!=(c.manual||c.press)||v.custom!=(k=="custom")||v.gray!=c.gray||v.grayCustom!=(c.gray&&g=="custom")||v.explicitK!=c.explicitK{t.Fatal(p,k,i,g,v)}
     if v.outline!=c.outlineAllowed||v.raster!=c.rasterAllowed||v.parameters!=c.parameters{t.Fatal("ineffective settings",p,k,i,g)}
     if p!=""&&(v.manual||v.gray||v.outline||v.raster||v.parameters!=[6]bool{}){t.Fatal("preset leak",p,k,i)}
    }
   }
  }
 }
}
func TestExportParameterRows(t *testing.T){
 end:=0
 for i:=0;i<4;i++{
  x,y,w:=exportParameterRow(24,i)
  if x!=16||w!=298||y<end||y+22+28>24+56*4{t.Fatal(i,x,y,w)}
  end=y+50
 }
}
