package main

import "testing"

func TestSelectionHighlightKeepsDisjointGlyphs(t *testing.T) {
 flow:=textFlow{paragraphs:[][]textLine{{{glyphs:[]layoutGlyph{
 {bounds:searchRect{0,1,5,10}},
 {bounds:searchRect{5.1,1,9,10}},
 {bounds:searchRect{17,1,21,10}},
 }},{glyphs:[]layoutGlyph{{bounds:searchRect{2,12,8,21}}}}}}}
 got:=flow.selectionHighlightBounds()
 want:=[]searchRect{{0,1,9,10},{17,1,21,10},{2,12,8,21}}
 if len(got)!=len(want){t.Fatalf("got %v want %v",got,want)}
 for i:=range want {if got[i]!=want[i]{t.Fatalf("got %v want %v",got,want)}}
 if len((textFlow{}).selectionHighlightBounds())!=0 {t.Fatal("empty selection")}
}
