package main

import "testing"

func TestChoiceMenuDismissClick(t *testing.T){
 for _,c:=range []struct{name string;message uint32;anchor,hit uintptr;x,y int32;want bool}{
  {"same anchor left button",0x0201,7,7,-90,20,true},
  {"same anchor double click",0x0203,7,7,-90,20,true},
  {"other choice",0x0201,7,8,-90,20,false},
  {"overlapping menu",0x0201,7,9,-90,20,false},
  {"right button",0x0204,7,7,-90,20,false},
  {"release",0x0202,7,7,-90,20,false},
  {"move",0x0200,7,7,-90,20,false},
  {"keyboard",0x0100,7,7,-90,20,false},
  {"no anchor",0x0201,0,0,-90,20,false},
  {"left top inclusive",0x0201,7,7,-100,10,true},
  {"right exclusive",0x0201,7,7,0,20,false},
  {"bottom exclusive",0x0201,7,7,-90,40,false},
  {"outside",0x0201,7,7,-101,20,false},
 }{
  got:=choiceMenuDismissClick(c.message,c.anchor,c.hit,c.x,c.y,-100,10,0,40)
  if got!=c.want{t.Errorf("%s: got %v want %v",c.name,got,c.want)}
 }
}
func TestChoiceMenuPointWord(t *testing.T){
 for _,p:=range [][2]int32{{0,0},{120,400},{-1920,20},{100,-120},{-100,-100},{-2147483648,2147483647}}{
  packed:=choiceMenuPointWord(p[0],p[1])
  if int32(packed)!=p[0]||int32(packed>>32)!=p[1]{t.Fatal(p,packed)}
 }
}
