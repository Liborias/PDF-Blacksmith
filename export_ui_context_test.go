package main

import "testing"

func TestExportContextPresets(t *testing.T){
 for _,p:=range []string{"","print","press","digital-small","digital-high","export","flatten","pdfx-1a","pdfx-3","pdfx-4"}{
  for _,key:=range []string{"","k","rich_black","k_cmyk","fogra51","custom","bad"}{
   for i:=0;i<8;i++{
    o,d,r:=i&1!=0,i&2!=0,i&4!=0
    c:=exportContext(p,key,o,d,r)
    want:=p==""&&key!="bad"||p!=""&&(key==""||(p=="press"||p=="pdfx-1a"||p=="pdfx-3"||p=="pdfx-4")&&exportCMYKKey(key))
    if c.valid!=want{t.Fatalf("%s/%s/%d valid %v want %v",p,key,i,c.valid,want)}
    if !want{continue}
    if p!=""&&(c.outline||c.decrypt||c.raster||c.parameters!=[6]bool{}){t.Fatal("preset leaked manual flags",p,key,i)}
    if p==""{
     if c.outline!=(o&&key!="rich_black")||c.decrypt!=(d&&key==""&&!o)||c.raster!=(r&&key=="k"&&!o){t.Fatal("effective flags",key,i,c)}
     if c.parameters[4]!=(key=="k"||key=="k_cmyk")||c.parameters[5]!=c.raster{t.Fatal("plate/repair",key,i,c)}
     for j:=0;j<4;j++{if c.parameters[j]!=c.pdfwrite{t.Fatal("pdfwrite",key,i,c)}}
    }
   }
  }
 }
}
func TestExportContextNoOp(t *testing.T){
 for _,c:=range []struct{p,k string;o,d,pages,want bool}{
  {"","",false,false,false,false},{"","",false,false,true,true},
  {"","",true,false,false,true},{"","",false,true,false,true},
  {"","rich_black",true,false,false,true},{"","k_cmyk",false,false,false,true},
  {"export","",false,false,false,true},{"bad","",true,true,true,false},
 }{if exportContext(c.p,c.k,c.o,c.d,false).actionable(c.k,c.pages)!=c.want{t.Fatal(c)}}
}

func TestExportNotesAvailable(t *testing.T){
 for _,v:=range []struct{preset string;all,changed,draft,want bool}{
 {"export",true,false,false,true},{"export",false,false,false,true},{"export",true,true,false,false},{"export",true,false,true,false},{"print",true,false,false,false},{"",true,false,false,false},
 }{if exportNotesAvailable(v.preset,v.changed,v.draft,false,v.all)!=v.want{t.Fatalf("note availability: %+v",v)}}
}

func TestExportNoteWarning(t *testing.T){
 for _,v:=range []struct{available,all bool;want string}{
 {true,true,"win32.ExportUI.NoteCopyHelp"},{true,false,"win32.ExportUI.NoteSubsetHelp"},{false,true,"win32.ExportUI.NoteCopyUnavailable"},{false,false,"win32.ExportUI.NoteCopyUnavailable"},
 }{if exportNoteWarning(v.available,v.all)!=v.want{t.Fatal(v)}}
}

func TestExportRotationOnly(t *testing.T){
 order,zero,rot:=[]int{1,2},[]int{0,0},[]int{90,0}
 if !exportRotationOnly(order,order,rot,zero,true,false){t.Fatal("valid rotation")}
 for _,v:=range []struct{o,so,r,sr []int; bookmarks,draft bool}{
 {order,order,rot,zero,false,false},{order,order,rot,zero,true,true},
 {[]int{2,1},order,rot,zero,true,false},{order,order,rot,[]int{180,0},true,false},
 {order,order,zero,zero,true,false},{order,order,[]int{45,0},zero,true,false},
 }{if exportRotationOnly(v.o,v.so,v.r,v.sr,v.bookmarks,v.draft){t.Fatal(v)}}
 if !exportNotesAvailable("export",true,false,true,true)||exportNotesAvailable("export",true,false,true,false)||exportNotesAvailable("export",true,true,true,true){t.Fatal("rotation scope")}
}

func TestExportPrintNotesChoice(t *testing.T){
 for _,v:=range []struct{preset string;changed,draft,all,want bool}{
 {"print",false,false,true,true},{"print",true,false,true,false},{"print",false,true,true,false},{"print",false,false,false,false},{"export",false,false,true,false},
 }{if exportPrintNotesAvailable(v.preset,v.changed,v.draft,v.all)!=v.want{t.Fatal(v)}}
 for _,v:=range []struct{preset string;copyAvailable,copyInclude,printAvailable,printRemove,ok,has,include bool}{
 {"print",false,true,true,true,true,true,false},{"print",false,false,true,false,true,false,false},{"print",false,false,false,true,false,false,false},
 {"export",true,true,false,true,true,true,true},{"export",true,false,false,true,true,true,false},{"press",false,false,false,true,true,false,false},
 }{opt,ok:=exportNoteChoice(v.preset,v.copyAvailable,v.copyInclude,v.printAvailable,v.printRemove);if ok!=v.ok||(opt!=nil)!=v.has||opt!=nil&&*opt!=v.include{t.Fatal(v)}}
}

func TestExportPrintNotesUI(t *testing.T){
 for _,v:=range []struct{active,ready,busy,available,selected,enabled bool;warning string}{
 {true,true,false,true,false,true,"PrintNotesLegacy"},
 {true,true,false,true,true,true,"PrintNotesHelp"},
 {true,true,false,false,true,true,"PrintNotesUnavailable"},
 {true,true,false,false,false,false,"PrintNotesUnavailable"},
 {true,true,true,true,true,false,"PrintNotesHelp"},
 {false,true,false,true,true,false,"PrintNotesHelp"},
 {true,false,false,false,true,false,"PrintNotesUnavailable"},
 }{enabled,warning:=exportPrintNotesUI(v.active,v.ready,v.busy,v.available,v.selected);if enabled!=v.enabled||warning!="win32.ExportUI."+v.warning{t.Fatal(v,enabled,warning)}}
}


func TestExportDigitalNotesChoice(t *testing.T){
 for _,p:=range []string{"digital-small","digital-high"}{
  for i:=0;i<8;i++{
   changed,draft,all:=i&1!=0,i&2!=0,i&4!=0
   available:=exportPrintNotesAvailable(p,changed,draft,all)
   if available!=(!changed&&!draft&&all){t.Fatal(p,i,available)}
   for _,selected:=range []bool{false,true}{
    opt,ok:=exportNoteChoice(p,true,true,available,selected)
    if !selected{if !ok||opt!=nil{t.Fatal("legacy route",p,i)};continue}
    if ok!=available||(opt!=nil)!=available||opt!=nil&&*opt{t.Fatal("guarded route",p,i)}
   }
  }
 }
 for _,p:=range []string{"","export","press","flatten","pdfx-1a","pdfx-3","pdfx-4","bad"}{
  if exportRewriteNotesPreset(p)||exportPrintNotesAvailable(p,false,false,true){t.Fatal("unsupported preset",p)}
  if p!="export"{opt,ok:=exportNoteChoice(p,false,true,false,true);if !ok||opt!=nil{t.Fatal("hidden checkbox leaked",p)}}
 }
}

func TestPDFConversionMenu(t *testing.T) {
	withDefault, modes := pdfConversionMenu(true), pdfConversionMenu(false)
	want := []pdfConversionChoice{{"gray", "k"}, {"rich_black", "rich_black"}, {"k_cmyk", "k_cmyk"}}
	if len(withDefault) != 4 || withDefault[0] != (pdfConversionChoice{}) || len(modes) != 3 {
		t.Fatalf("unexpected menus %v, %v", withDefault, modes)
	}
	for i, item := range want {
		if modes[i] != item || withDefault[i+1] != item {
			t.Fatalf("choice %d differs across menus", i)
		}
	}
	modes[0].mode = "changed"
	if withDefault[1] != want[0] || pdfConversionMenu(false)[0] != want[0] {
		t.Fatal("one panel mutated another panel's choices")
	}
}

func TestPDFConversionSettings(t *testing.T) {
	for _, tc := range []struct {
		name     string
		in, want pdfConversion
	}{
		{"default", pdfConversion{grayProfile: "gamma22", proofDPI: 150, kProfile: "fogra51"}, pdfConversion{}},
		{"unchanged", pdfConversion{mode: "unchanged", repairDPI: 300}, pdfConversion{}},
		{"rich", pdfConversion{mode: "rich_black", grayProfile: "custom", kProfile: "fogra39", proofDPI: 75}, pdfConversion{mode: "rich_black"}},
		{"gray", pdfConversion{mode: "gray", grayProfile: "gamma22", grayCustomICC: "stale.icc", kProfile: "fogra39", proofDPI: 75, repairDPI: 600}, pdfConversion{mode: "gray", grayProfile: "gamma22", proofDPI: 75}},
		{"custom", pdfConversion{mode: "k", grayProfile: "custom", grayCustomICC: "  \"My gray.ICM\" ", proofDPI: 150}, pdfConversion{mode: "gray", grayProfile: "custom", grayCustomICC: "My gray.ICM", proofDPI: 150}},
		{"explicit", pdfConversion{mode: "k_cmyk", grayProfile: "gamma18", kProfile: "fogra51", proofDPI: 300, repairDPI: 600}, pdfConversion{mode: "k_cmyk", grayProfile: "gamma18", kProfile: "fogra51", proofDPI: 300}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := resolvePDFConversion("", false, tc.in)
			if !ok || got != tc.want {
				t.Fatalf("got %+v, %v, want %+v", got, ok, tc.want)
			}
		})
	}
	for _, dpi := range []int{75, 150, 300} {
		for _, repair := range []int{300, 600} {
			in := pdfConversion{mode: "gray", grayProfile: "automatic", proofDPI: dpi, repairDPI: repair, allowRaster: true}
			got, ok := resolvePDFConversion("", false, in)
			in.mode = "k"
			alias, valid := resolvePDFConversion("", false, in)
			if !ok || !valid || got != alias || !got.allowRaster || got.repairDPI != repair || got.proofDPI != dpi {
				t.Fatalf("inconsistent gray settings %+v / %+v", got, alias)
			}
		}
	}
}

func TestPDFConversionRejectsInvalidRequests(t *testing.T) {
	gray := pdfConversion{mode: "gray", grayProfile: "automatic", proofDPI: 150}
	k := pdfConversion{mode: "k_cmyk", grayProfile: "automatic", kProfile: "fogra51", proofDPI: 150}
	raster := gray
	raster.allowRaster, raster.repairDPI = true, 600
	explicitRaster := k
	explicitRaster.allowRaster, explicitRaster.repairDPI = true, 600
	for _, tc := range []struct {
		name, preset string
		outline      bool
		in           pdfConversion
	}{
		{"bad mode", "", false, pdfConversion{mode: "bad"}},
		{"unknown preset", "bad", false, pdfConversion{}},
		{"PDF/X with gray", "pdfx-4", false, gray},
		{"press with K", "press", false, k},
		{"copy with rich", "export", false, pdfConversion{mode: "rich_black"}},
		{"rich with outlines", "", true, pdfConversion{mode: "rich_black"}},
		{"raster and outlines", "", true, raster},
		{"raster without conversion", "", false, pdfConversion{allowRaster: true, repairDPI: 300}},
		{"raster in explicit K", "", false, explicitRaster},
		{"invalid repair DPI", "", false, pdfConversion{mode: "gray", grayProfile: "automatic", proofDPI: 150, allowRaster: true, repairDPI: 150}},
		{"invalid proof DPI", "", false, pdfConversion{mode: "k", grayProfile: "gamma18", proofDPI: 600}},
		{"unknown gray profile", "", false, pdfConversion{mode: "gray", grayProfile: "bogus", proofDPI: 150}},
		{"missing path", "", false, pdfConversion{mode: "gray", grayProfile: "custom", proofDPI: 150}},
		{"bad extension", "", false, pdfConversion{mode: "gray", grayProfile: "custom", grayCustomICC: "profile.pdf", proofDPI: 150}},
		{"missing target", "", false, pdfConversion{mode: "k_cmyk", grayProfile: "gamma22", proofDPI: 150}},
		{"custom press target", "", false, pdfConversion{mode: "k_cmyk", grayProfile: "automatic", proofDPI: 150, kProfile: "custom"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, ok := resolvePDFConversion(tc.preset, tc.outline, tc.in); ok || got != (pdfConversion{}) {
				t.Fatalf("unsafe partial result %+v, %v", got, ok)
			}
		})
	}
}
