package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSearchResultColumns(t *testing.T) {
	for width:=0;width<=500;width++ {
		for _,pageWidth:=range []int{0,7,21,42,100} {
			r:=layoutSearchResult(width,7,8,14,5,24,pageWidth)
			if r.textLeft<0 || r.textLeft>r.textRight || r.textRight>width { t.Fatalf("invalid geometry: %+v",r) }
			if r.iconLeft>=0 && r.iconLeft+14>r.textLeft { t.Fatal("icon overlap") }
			if r.pageLeft>=0 && (r.pageLeft<r.textRight || r.pageRight>width || r.pageRight-r.pageLeft!=pageWidth) { t.Fatal("page overlap") }
		}
	}
}

func TestSearchSnippetRuns(t *testing.T) {
	for _,sample:=range []struct{text,query string;matches []string}{
		{"… Žluťoučký kůň žluťoučký …","ŽLUŤOUČKÝ",[]string{"Žluťoučký","žluťoučký"}},
		{"a+b and aab","a+b",[]string{"a+b"}},
		{"foo bar FOO BAR","foo  bar",[]string{"foo bar","FOO BAR"}},
		{"nepřeložený text","not found",nil},
		{"original","",nil},
	} {
		var joined strings.Builder
		var matched []string
		for _,run:=range searchSnippetRuns(sample.text,sample.query) {
			joined.WriteString(run.text)
			if run.match { matched=append(matched,run.text) }
		}
		if joined.String()!=sample.text || strings.Join(matched,"|")!=strings.Join(sample.matches,"|") { t.Fatalf("bad runs: %q %v",joined.String(),matched) }
	}
}

func TestFitSearchSnippet(t *testing.T) {
	measure:=func(s string,bold bool)int { return utf8.RuneCountInString(s) }
	text:="… velmi dlouhý kontext Žluťoučký kůň a další výrazy"
	for width:=0;width<=100;width++ {
		total,matched:=0,false
		for _,run:=range fitSearchSnippet(text,"Žluťoučký",width,measure) {
			if !utf8.ValidString(run.text) { t.Fatal("invalid utf8") }
			total+=measure(run.text,run.match)
			matched=matched || run.match&&strings.Contains(run.text,"Žluťoučký")
		}
		if total>width { t.Fatal("overflow") }
		if width>=utf8.RuneCountInString("Žluťoučký") && !matched { t.Fatalf("match hidden at width %d",width) }
	}
}
