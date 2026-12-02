package main

// Build choices using real driver IDs rather than assuming a paper name,
// tray or combo index has a universal meaning.
func printMediaChoices(mode []byte,c printerCapabilities,field uint32)([]printerMediaOption,int) {
 value,ok:=printerModeValue(mode,field)
 if !ok||c.fields&field==0{return nil,-1}
 var source []printerMediaOption
 switch field {
 case printerFieldPaper:source=c.papers
 case printerFieldSource:source=c.bins
 default:return nil,-1
 }
 options:=make([]printerMediaOption,0,len(source))
 selected:=-1
 for _,option:=range source {
  if option.id==0||option.name==""||!c.accepts(field,int(option.id)){continue}
  if int(option.id)==value{selected=len(options)}
  options=append(options,option)
 }
 return options,selected
}
func printerModeMatches(mode []byte,field uint32,value int)bool {
 actual,ok:=printerModeValue(mode,field)
 return ok&&actual==value
}
