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
