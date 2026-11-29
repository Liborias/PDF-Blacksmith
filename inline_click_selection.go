package main

import (
 "unicode"
 "unicode/utf16"
)

// Track consecutive presses independently of Win32's alternating down/double
// messages. Unsigned subtraction tolerates the message timer wrapping.
type inlineClickSeries struct { count int; tick uint32; x,y int }
func (s *inlineClickSeries) advance(now,delay uint32,x,y,tolerance int,double bool) int {
 dx,dy:=x-s.x,y-s.y
 if dx<0 {dx=-dx};if dy<0 {dy=-dy}
 if s.count>0 && now-s.tick<=delay && dx<=tolerance && dy<=tolerance {s.count=min(4,s.count+1)} else if double {s.count=2} else {s.count=1}
 s.tick,s.x,s.y=now,x,y
 return s.count
}
func inlineWordRune(r rune) bool {return unicode.IsLetter(r)||unicode.IsNumber(r)||unicode.IsMark(r)||r=='_'}
// RichEdit offsets are UTF-16, with one unit per paragraph separator.
// Sentence boundaries are deliberately heuristic; do not mutate PDF content.
func inlineClickRange(value string,offset,phase int)(int,int) {
 rs:=[]rune(value)
 pos:=make([]int,len(rs)+1)
 for i,r:=range rs {pos[i+1]=pos[i]+utf16.RuneLen(r)}
 offset=max(0,min(offset,pos[len(rs)]))
 if phase<=1 || len(rs)==0 {return offset,offset}
 n:=0
 for n<len(rs) && pos[n+1]<=offset {n++}
 if n==len(rs) {n--}
 if phase==2 {
  if !inlineWordRune(rs[n]) && n>0 && inlineWordRune(rs[n-1]) {n--}
  l,r:=n,n+1
  if inlineWordRune(rs[n]) {
   for l>0 && inlineWordRune(rs[l-1]) {l--}
   for r<len(rs) && inlineWordRune(rs[r]) {r++}
  }
  return pos[l],pos[r]
 }
 paraBreak:=func(r rune)bool{return r=='\n'||r=='\r'||r=='\u2029'}
 terminal:=func(r rune)bool{return r=='.'||r=='!'||r=='?'||r=='…'||r=='。'||r=='！'||r=='？'}
 l,r:=n,n+1
 for l>0 && !paraBreak(rs[l-1]) {if phase==3 && terminal(rs[l-1]) {break};l--}
 for r<len(rs) && !paraBreak(rs[r]) {if phase==3 && terminal(rs[r-1]) {break};r++}
 if phase==3 {for l<r && unicode.IsSpace(rs[l]) {l++}}
 return pos[l],pos[r]
}
