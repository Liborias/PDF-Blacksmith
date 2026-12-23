package main

import (
	"path/filepath"
	"slices"
	"strings"
)

// Derived from export_presets.json and engine.transform. Only the UI
// selects effective flags; stored manual settings remain untouched.
type exportUIContext struct {
 valid,manual,press,pdfwrite,flatten,rich,gray,explicitK bool
 outlineAllowed,outline,decrypt,rasterAllowed,raster bool
 parameters [6]bool // intent, black point, images, compression, plate check, repair
}

func exportContext(preset,key string,outline,decrypt,raster bool)exportUIContext{
 c:=exportUIContext{valid:true}
 switch preset{
 case "":
  c.manual=true
  switch key{
  case "":
  case "k":c.gray=true
  case "rich_black":c.rich=true
  case "k_cmyk":c.gray,c.explicitK=true,true
  default:if !exportCMYKKey(key){c.valid=false;return c}
  }
  c.outlineAllowed=!c.rich
  c.outline=outline&&c.outlineAllowed
  c.decrypt=decrypt&&key==""&&!c.outline
  c.rasterAllowed=key=="k"&&!c.outline
  c.raster=raster&&c.rasterAllowed
  c.pdfwrite=!c.rich&&(c.gray||c.outline||exportCMYKKey(key))
  for i:=0;i<4;i++{c.parameters[i]=c.pdfwrite}
  c.parameters[4]=c.gray
  c.parameters[5]=c.raster
 case "press","pdfx-1a","pdfx-3","pdfx-4":
  c.press,c.pdfwrite=true,true
  c.valid=key==""||exportCMYKKey(key)
 case "print","digital-small","digital-high":
  c.pdfwrite=true
  c.valid=key==""
 case "export":c.valid=key==""
 case "flatten":c.flatten=true;c.valid=key==""
 default:c.valid=false
 }
 return c
}

func exportCMYKKey(key string)bool{
 switch key{case "fogra39-300","fogra39","fogra47","fogra51","fogra52","fogra54","custom":return true}
 return false
}
func (c exportUIContext) actionable(key string,hasPages bool)bool{
 return c.valid&&(!c.manual||key!=""||c.outline||c.decrypt||hasPages)
}

// Full and selected-page copies use the same explicit note option.
// The engine independently validates the selected document graph.
func exportNotesAvailable(preset string,changed,draft,rotationOnly,allPages bool)bool {
 return preset=="export"&&!draft&&(!changed||rotationOnly&&allPages)
}

// Rotations are relative to the source PDF, so accept only a zero saved baseline.
func exportRotationOnly(order,savedOrder,rotations,savedRotations []int,bookmarksEqual,draft bool)bool {
 if draft||!bookmarksEqual||len(order)==0||len(order)!=len(rotations)||len(rotations)!=len(savedRotations)||!slices.Equal(order,savedOrder)||slices.Equal(rotations,savedRotations){return false}
 for i,n:=range order {if n!=i+1||savedRotations[i]!=0{return false};switch rotations[i]{case 0,90,180,270:default:return false}}
 return true
}

func exportNoteWarning(available,allPages bool) string {
 if !available{return "win32.ExportUI.NoteCopyUnavailable"}
 if !allPages{return "win32.ExportUI.NoteSubsetHelp"}
 return "win32.ExportUI.NoteCopyHelp"
}

// The same explicit no-notes control is shared by guarded rewrite presets.
func exportRewriteNotesPreset(preset string)bool {
 switch preset{case "print","digital-small","digital-high":return true}
 return false
}

func exportPrintNotesAvailable(preset string,changed,draft,allPages bool) bool {
 return exportRewriteNotesPreset(preset)&&!changed&&!draft&&allPages
}

// A nil option deliberately selects the legacy route, not note preservation.
// A checked but unavailable rewrite filter must be rejected, never silently dropped.
func exportNoteChoice(preset string,copyAvailable,copyInclude,printAvailable,printRemove bool)(*bool,bool){
 if exportRewriteNotesPreset(preset)&&printRemove {
  if !printAvailable{return nil,false}
  include:=false
  return &include,true
 }
 if preset=="export"&&copyAvailable{return &copyInclude,true}
 return nil,true
}

func exportPrintNotesUI(active,ready,busy,available,selected bool)(enabled bool,warning string){
 enabled=active&&ready&&!busy&&(available||selected)
 warning="win32.ExportUI.PrintNotesLegacy"
 if !ready||!available{warning="win32.ExportUI.PrintNotesUnavailable"}else if selected{warning="win32.ExportUI.PrintNotesHelp"}
 return
}

// The menu uses stable mode IDs, never the position of a Win32 combo item.
// Each host gets its own slice so it can add its local choices without
// changing another panel. The empty mode is the no-conversion default.
type pdfConversionChoice struct {
	mode, exportKey string
}

func pdfConversionMenu(includeUnchanged bool) []pdfConversionChoice {
	items := []pdfConversionChoice{
		{"", ""},
		{"gray", "k"},
		{"rich_black", "rich_black"},
		{"k_cmyk", "k_cmyk"},
	}
	if !includeUnchanged {
		return items[1:]
	}
	return items
}

func pdfConversionForKey(key string) (pdfConversionChoice, bool) {
	for _, item := range pdfConversionMenu(true) {
		if key == item.mode || key == item.exportKey {
			return item, true
		}
	}
	return pdfConversionChoice{}, false
}

// Only the conversion part of one output operation. A zero DPI in the
// result means "not applicable", not a value to write to export_settings.
type pdfConversion struct {
	mode, grayProfile, grayCustomICC, kProfile string
	proofDPI, repairDPI                        int
	allowRaster                                bool
}

// Resolve a fresh selection, not the last mode in the saved preferences.
// Ignore inactive profile fields, but never silently accept an incompatible
// conversion or raster request. ICC file access and byte checks remain with
// the caller and the engine respectively.
func resolvePDFConversion(preset string, outline bool, in pdfConversion) (pdfConversion, bool) {
	if in.mode == "unchanged" {
		in.mode = ""
	}
	item, ok := pdfConversionForKey(in.mode)
	if !ok {
		return pdfConversion{}, false
	}
	c := exportContext(preset, item.exportKey, outline, false, in.allowRaster)
	if !c.valid || c.outline != outline || c.raster != in.allowRaster {
		return pdfConversion{}, false
	}
	out := pdfConversion{mode: item.mode}
	if !c.gray {
		return out, true
	}
	switch in.grayProfile {
	case "automatic", "gamma22", "gamma18":
	case "custom":
		path := strings.TrimSpace(strings.Trim(strings.TrimSpace(in.grayCustomICC), "\""))
		ext := filepath.Ext(path)
		if strings.ContainsRune(path, 0) || !(strings.EqualFold(ext, ".icc") || strings.EqualFold(ext, ".icm")) {
			return pdfConversion{}, false
		}
		out.grayCustomICC = path
	default:
		return pdfConversion{}, false
	}
	out.grayProfile = in.grayProfile
	if in.proofDPI != 75 && in.proofDPI != 150 && in.proofDPI != 300 {
		return pdfConversion{}, false
	}
	out.proofDPI = in.proofDPI
	if c.explicitK {
		// The separate custom CMYK path belongs to the press controls.
		if !exportCMYKKey(in.kProfile) || in.kProfile == "custom" {
			return pdfConversion{}, false
		}
		out.kProfile = in.kProfile
	}
	if c.raster {
		if in.repairDPI != 300 && in.repairDPI != 600 {
			return pdfConversion{}, false
		}
		out.allowRaster, out.repairDPI = true, in.repairDPI
	}
	return out, true
}
