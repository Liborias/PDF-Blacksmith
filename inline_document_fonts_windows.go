package main

import (
	"context"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"
	"unsafe"
)

const wmInlineCatalog = 0x835b

type catalogFace struct {
	Alias, Name, Family, Face string
	Reasons []string
	Preview []byte
}

type inlineCatalog struct {
	tab *documentTab
	model *textPage
	path string
	source os.FileInfo
	generation int
	serial uintptr
	cancel context.CancelFunc
	done chan response
	keys []string
	faces map[string]catalogFace
}

func (c *inlineCatalog) stop() {
	if c.cancel!=nil { c.cancel() }
	*c=inlineCatalog{serial:c.serial+1}
}

func (c *inlineCatalog) current(a *app) bool {
	if c.tab==nil || a.activeTab!=c.tab || a.view==nil || c.generation!=a.view.generation ||
		c.model==nil || a.textTool.model!=c.model { return false }
	path,_:=a.view.readSource()
	return path==c.path && unchanged(path,c.source)
}

func (c *inlineCatalog) pdfName(key string) string {
	if face,ok:=c.faces[key];ok { return face.Alias }
	return key
}

func (a *app) requestInlineCatalog(choice *choiceControl) {
	p:=&a.textTool
	c:=&p.catalog
	if choice.handle!=p.font || p.model==nil || a.activeTab==nil || a.view==nil || a.busy || c.tab!=nil { return }
	path,info:=a.view.readSource()
	if path=="" || info==nil { return }
	ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second)
	c.serial++
	c.tab,c.model,c.path,c.source,c.generation=a.activeTab,p.model,path,info,a.view.generation
	c.done,c.cancel=make(chan response,1),cancel
	req:=request{Action:"document_font_faces",Input:path,PDFPassword:a.view.password,FontPreviews:true}
	done,serial,hwnd:=c.done,c.serial,a.window
	go func(){
		defer cancel()
		done<-runOperationContext(ctx,req)
		postMessage.Call(hwnd,wmInlineCatalog,serial,0)
	}()
}

func (a *app) receiveInlineCatalog(serial uintptr) {
	p:=&a.textTool
	c:=&p.catalog
	if c.serial!=serial || c.done==nil {return}
	var result response
	select {
	case result=<-c.done:
	default: return
	}
	c.done,c.cancel=nil,nil
	if !c.current(a) { c.stop(); return }
	if result.Status!="ok" || result.View==nil {
		c.stop()
		if a.fontPicker!=nil {a.reportStatus(a.uiText("win32.font.invalid"))}
		return
	}
	c.faces=make(map[string]catalogFace)
	for _,f:=range result.View.DocumentFonts {
		if len(f.Alias)!=47 || !strings.HasPrefix(f.Alias,"PBFace-") {continue}
		key:=f.Alias[:31]
		if _,duplicate:=c.faces[key]; duplicate || slices.Contains(p.fontKeys,key) {
			c.stop()
			a.reportStatus(a.uiText("win32.font.invalid"))
			return
		}
		c.keys=append(c.keys,key)
		c.faces[key]=f
	}
	if len(c.keys)==0 { return }
	choice:=a.choices[p.font]
	a.appendCatalogChoices(choice)
	if picker:=a.fontPicker;picker!=nil && picker.swap==nil && picker.choice==choice {
		picker.faces=a.pickerFaces(choice)
		picker.filter(a,getText(picker.edit))
	}
}

func (a *app) appendCatalogChoices(choice *choiceControl) {
	p:=&a.textTool
	if len(p.catalog.keys)==0 {return}
	// The initial combo labels and keys share the installed-font slice.
	// Detach before appending different values into its spare capacity.
	p.fontKeys=slices.Clip(p.fontKeys)
	choice.names=slices.Clip(choice.names)
	for _,key:= range p.catalog.keys {
		f:=p.catalog.faces[key]
		label:=fontLabel(strings.TrimSpace(f.Family+" "+f.Face))
		if label=="" {label=fontLabel(f.Name)}
		source:=a.uiText("win32.font.document")
		if len(f.Reasons)>0 {source=a.uiText("win32.font.restricted")
		} else if len(f.Preview)==0 {source=a.uiText("win32.font.unavailable")}
		p.fontKeys=append(p.fontKeys,key)
		choice.names=append(choice.names,source+" · "+label)
	}
}

// Load only the chosen face. clearInlineFonts releases this private GDI
// registration on frame teardown, including a document switch.
func (a *app) activateCatalogFace(key string) bool {
	p:=&a.textTool
	c:=&p.catalog
	f,ok:=c.faces[key]
	if !ok {return true}
	if !c.current(a) {a.reportStatus(a.uiText("win32.font.invalid"));return false}
	if len(f.Reasons)>0 {
		a.reportStatus(fontLabel(f.Name)+" – "+a.uiText("win32.font.restricted")+" – "+
			(saveFontStatus{Status:"confirm",Reasons:f.Reasons}).label(a.uiLocale))
		return false
	}
	if p.inline.fontHandles[key]!=0 {return true}
	if len(f.Preview)>0 {
		var n uint32
		h,_,_:=gdi32.NewProc("AddFontMemResourceEx").Call(uintptr(unsafe.Pointer(&f.Preview[0])),
			uintptr(len(f.Preview)),0,uintptr(unsafe.Pointer(&n)))
		runtime.KeepAlive(f.Preview)
		if h!=0 {
			if p.inline.fontHandles==nil {p.inline.fontHandles=map[string]uintptr{}}
			p.inline.fontHandles[key]=h
			return true
		}
	}
	a.reportStatus(fontLabel(f.Name)+" – "+a.uiText("win32.font.unavailable"))
	return false
}
