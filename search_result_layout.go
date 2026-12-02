package main

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

type searchResultLayout struct {
	iconLeft, textLeft, textRight, pageLeft, pageRight int
}

// Keep the snippet legible before optional columns in very narrow panels.
func layoutSearchResult(width,pad,gap,icon,iconGap,minText,pageWidth int) searchResultLayout {
	width=max(0,width)
	left:=min(width,max(0,pad))
	right:=max(left,width-max(0,pad))
	r:=searchResultLayout{iconLeft:-1,textLeft:left,textRight:right,pageLeft:-1}
	if pageWidth>0 && right-left>=minText+gap+pageWidth {
		r.pageLeft,r.pageRight=right-pageWidth,right
		r.textRight=r.pageLeft-gap
	}
	if icon>0 && r.textRight-r.textLeft>=minText+icon+iconGap {
		r.iconLeft=r.textLeft
		r.textLeft+=icon+iconGap
	}
	return r
}

type searchSnippetRun struct {
	text string
	match bool
}

// This is presentation only: match all literal, case-insensitive visible
// occurrences of the normalized query in the worker's existing snippet.
// It does not infer a PDF hit position or modify the search result.
func searchSnippetRuns(text,query string) []searchSnippetRun {
	query=strings.Join(strings.Fields(query)," ")
	if query=="" { return []searchSnippetRun{{text,false}} }
	re,err:=regexp.Compile("(?i)"+regexp.QuoteMeta(query))
	if err!=nil { return []searchSnippetRun{{text,false}} }
	indices:=re.FindAllStringIndex(text,-1)
	if len(indices)==0 { return []searchSnippetRun{{text,false}} }
	var runs []searchSnippetRun
	start:=0
	for _,index:=range indices {
		if index[0]>start { runs=append(runs,searchSnippetRun{text[start:index[0]],false}) }
		runs=append(runs,searchSnippetRun{text[index[0]:index[1]],true})
		start=index[1]
	}
	if start<len(text) { runs=append(runs,searchSnippetRun{text[start:],false}) }
	return runs
}

// Fit on rune boundaries, keeping the first visible occurrence in view
// when preceding context would otherwise consume the available width.
func fitSearchSnippet(text,query string,width int,measure func(string,bool)int) []searchSnippetRun {
	if width<=0 { return nil }
	runs:=searchSnippetRuns(text,query)
	if len(runs)>1 && !runs[0].match && runs[1].match {
		matchWidth:=measure(runs[1].text,true)
		if measure(runs[0].text,false)+matchWidth>width {
			prefix:=runs[0].text
			// Reserve space for the match and leave only fitting preceding context.
			for prefix!="" && measure("… "+prefix,false)+matchWidth>width {
				_,n:=utf8.DecodeRuneInString(prefix)
				prefix=prefix[n:]
			}
			if prefix!="" { runs[0].text="… "+prefix
			} else if measure("… ",false)+matchWidth<=width { runs[0].text="… "
			} else { runs=runs[1:] }
		}
	}
	var out []searchSnippetRun
	for _,run:=range runs {
		if run.text=="" { continue }
		if measure(run.text,run.match)<=width {
			out=append(out,run)
			width-=measure(run.text,run.match)
			continue
		}
		if measure("…",run.match)>width { break }
		tail:=run.text
		for tail!="" && measure(tail+"…",run.match)>width {
			_,n:=utf8.DecodeLastRuneInString(tail)
			tail=tail[:len(tail)-n]
		}
		out=append(out,searchSnippetRun{tail+"…",run.match})
		break
	}
	return out
}
