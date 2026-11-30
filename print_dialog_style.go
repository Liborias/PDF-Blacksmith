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
