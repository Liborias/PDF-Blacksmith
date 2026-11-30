package main

const (
 previewPrintContentForms=47
 previewPrintContentNotes=48
)
type printContentControls struct {
 forms,notes uintptr
 ready bool
}
func (a *app) buildPrintContentControls(d *printPreviewDialog,top,width int)(int,bool){
 c:=&d.contentControls
 a.label(a.previewCaption("Zahrnout do tisku","Print content"),12,top,width,true)
 top+=26
 c.forms=a.add("BUTTON",a.previewCaption("Formulářová pole včetně hodnot","Form fields and values"),previewPrintContentForms,12,top,width,36,wsTabstop|bsAutoCheck|0x2000,0,a.normalFont)
 c.notes=a.add("BUTTON",a.previewCaption("Tisknutelné komentáře a poznámky","Printable comments and annotations"),previewPrintContentNotes,12,top+40,width,36,wsTabstop|bsAutoCheck|0x2000,0,a.normalFont)
 if c.forms==0||c.notes==0{return top,false}
 a.add("STATIC",a.previewCaption("Tisk obsahuje pouze viditelný vzhled podpisů a odkazů, ne jejich funkce. Platí tisková viditelnost anotací. Již zploštěný obsah nelze skrýt.","Printing preserves only the printable appearance of signatures and links, not their functionality. Annotation print flags apply. Flattened content cannot be hidden."),0,12,top+80,width,104,0,0,a.normalFont)
 c.ready=true
 a.refreshPrintContentControls(d)
 return top+192,true
}
func (a *app) refreshPrintContentControls(d *printPreviewDialog){
 c:=&d.contentControls
 if !c.ready{return}
 opts:=d.printContent
 forms,notes:=uintptr(0),uintptr(0)
 if opts.Forms{forms=1}
 if opts.Notes{notes=1}
 sendMessage.Call(c.forms,0x00f1,forms,0)
 sendMessage.Call(c.notes,0x00f1,notes,0)
 setEnabled(c.forms,!d.opening)
 setEnabled(c.notes,!d.opening)
}
func (a *app) handlePrintContentCommand(d *printPreviewDialog,id int,code uintptr)bool{
 c:=&d.contentControls
 if !c.ready||code!=0{return false}
 switch id{
 case previewPrintContentForms:d.printContent.Forms=!d.printContent.Forms
 case previewPrintContentNotes:d.printContent.Notes=!d.printContent.Notes
 default:return false
 }
 // Clone the request snapshots. Already queued workers retain their
 // old immutable options and generation; both future preview and spool
 // consume the same new view request.
 view:=*d.req.View
 opts:=d.printContent
 view.PrintContent=&opts
 d.req.View=&view
 if d.session!=nil{
  sessionView:=*d.session.req.View
  sessionView.PrintContent=&opts
  d.session.req.View=&sessionView
 }
 a.applyPrintRange(d)
 return true
}
