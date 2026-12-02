package main

type printActionStyle struct{fill,edge,ink paletteColor}

// Use approved palette roles. Primary stays recognizable on hover;
// its focus outline never changes the safe default dialog command.
func printDialogActionStyle(colors uiPalette,primary,disabled,hovered,focused bool)printActionStyle{
 s:=printActionStyle{colors["control"],colors["border"],colors["text"]}
 if disabled{return printActionStyle{colors["panel"],colors["border"],colors["muted"]}}
 if primary{
  s=printActionStyle{colors["accentStrong"],colors["accentStrong"],colors["onAccent"]}
  if hovered{s=printActionStyle{colors["toolbarActiveHover"],colors["accentStrong"],colors["text"]}}
 }else if hovered{
  s.fill,s.edge=colors["hover"],colors["accent"]
 }
 if focused{s.edge=colors["focus"]}
 return s
}

// Text and fill must come from the same palette, including disabled
// controls. The native system gray is not suitable for a dark surface.
func printDialogFieldStyle(colors uiPalette,input,disabled,selected bool)printActionStyle{
 s:=printActionStyle{colors["panel"],colors["border"],colors["text"]}
 if input{s.fill=colors["input"]}
 if disabled{s.ink=colors["muted"]}else if selected{s.fill=colors["selected"];s.edge=colors["accent"]}
 return s
}

// Disabled choices remain readable but lose the active accent and hover.
// A selected fixed value is distinguishable by a neutral border.
func printChoiceStyle(c uiPalette,selected,disabled,hovered bool) printActionStyle {
 if disabled {
  edge:=mixPrintPalette(c["panel"],c["border"],0.45)
  if selected{edge=c["border"]}
  return printActionStyle{c["panel"],edge,c["muted"]}
 }
 s:=printActionStyle{c["control"],c["border"],c["text"]}
 if selected{s.fill,s.edge=c["selected"],c["accent"]}else if hovered{s.fill=c["hover"]}
 return s
}
func mixPrintPalette(a,b paletteColor,weight float64)paletteColor{
 mix:=func(x,y uint8)uint8{return uint8(float64(x)*(1-weight)+float64(y)*weight+0.5)}
 return paletteColor{mix(a.red,b.red),mix(a.green,b.green),mix(a.blue,b.blue)}
}
