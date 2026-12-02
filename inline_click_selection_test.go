package main
import "testing"
func TestInlineClickRange(t *testing.T) {
 for _,c:=range []struct{s string; offset,phase,left,right int}{
 {"Ahoj světe. Další věta.",6,2,5,10},
 {"Ahoj světe. Další věta.",6,3,0,11},
 {"Ahoj světe. Další věta.",6,4,0,23},
 {"😀 slovo",4,2,3,8},
 {"První. Druhá.",9,3,7,13},
 {"Jedna\nDva",7,4,6,9},
 } {l,r:=inlineClickRange(c.s,c.offset,c.phase);if l!=c.left||r!=c.right {t.Errorf("%+v => %d,%d",c,l,r)}}
}
func TestInlineClickSeries(t *testing.T){
 var s inlineClickSeries
 for i:=1;i<=4;i++ {if v:=s.advance(uint32(i*100),500,10,10,5,i==2);v!=i {t.Fatal(v)}}
 if s.advance(2000,500,10,10,5,false)!=1 {t.Fatal("timeout")}
 if s.advance(2100,500,30,10,5,false)!=1 {t.Fatal("movement")}
}
