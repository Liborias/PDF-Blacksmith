package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"image"
	"image/draw"
 "image/color"
 "math"
	"image/png"
)

const groupSymbol = "i-group_objects"
const ungroupSymbol = "i-ungroup_objects"

const themeToggleIcon = "i-theme_quick_inline"

// These masks are generated from the v3.26 SVG symbols by tools/generate_ui_icons.py.
//
//go:embed assets/ui_icons.png
var uiIconImage []byte

//go:embed assets/ui_icons.json
var uiIconIndex []byte

// Original v3.26 1:1 symbol, generated separately to preserve the existing atlas.
//go:embed assets/ui_zoom_1_1.png
var uiActualSizeIcon []byte

// Original v3.26 grid symbol.
//go:embed assets/ui_toggle_grid.png
var uiGridIcon []byte

// Original v3.26 bookmarks symbol.
//go:embed assets/ui_nav_bookmarks.png
var uiBookmarksIcon []byte

// File menu icons from the approved original symbols.
//go:embed assets/ui_open_document.png
var uiFileOpenDocumentIcon []byte

//go:embed assets/ui_history.png
var uiFileHistoryIcon []byte

//go:embed assets/ui_save_copy.png
var uiFileSaveCopyIcon []byte

//go:embed assets/ui_export.png
var uiFileExportIcon []byte

//go:embed assets/ui_print.png
var uiFilePrintIcon []byte

// Approved Edit menu and layout-aid symbols.
//go:embed assets/ui_copy.png
var uiEditCopyIcon []byte

//go:embed assets/ui_paste.png
var uiEditPasteIcon []byte

//go:embed assets/ui_delete.png
var uiEditDeleteIcon []byte

//go:embed assets/ui_toggle_guides.png
var uiGuidesIcon []byte

//go:embed assets/ui_cut.png
var uiEditCutIcon []byte

//go:embed assets/ui_select_all.png
var uiEditSelectAllIcon []byte

// Original approved document context-menu symbols.
//go:embed assets/ui_align_left.png
var uiAlignLeftIcon []byte

//go:embed assets/ui_align_center.png
var uiAlignCenterIcon []byte

//go:embed assets/ui_align_right.png
var uiAlignRightIcon []byte

//go:embed assets/ui_align_justify.png
var uiAlignJustifyIcon []byte

//go:embed assets/ui_bold.png
var uiBoldIcon []byte

//go:embed assets/ui_italic.png
var uiItalicIcon []byte

//go:embed assets/ui_underline.png
var uiUnderlineIcon []byte

//go:embed assets/ui_strikethrough.png
var uiStrikethroughIcon []byte

//go:embed assets/ui_small_caps.png
var uiSmallCapsIcon []byte

//go:embed assets/ui_baseline_up.png
var uiBaselineUpIcon []byte

//go:embed assets/ui_superscript.png
var uiSuperscriptIcon []byte

//go:embed assets/ui_subscript.png
var uiSubscriptIcon []byte

//go:embed assets/ui_duplicate.png
var uiDuplicateIcon []byte

// Approved navigation symbols.
//go:embed assets/ui_page_previous.png
var uiPagePreviousIcon []byte

//go:embed assets/ui_page_next.png
var uiPageNextIcon []byte

//go:embed assets/ui_fullscreen.png
var uiFullscreenIcon []byte

// Approved folder and help symbols.
//go:embed assets/ui_open_folder.png
var uiOpenFolderIcon []byte

//go:embed assets/ui_nav_help.png
var uiNavHelpIcon []byte

// Original approved page-operation icons.
//go:embed assets/ui_rotate_left.png
var uiPageRotateLeftIcon []byte

//go:embed assets/ui_rotate_right.png
var uiPageRotateRightIcon []byte

//go:embed assets/ui_move_up.png
var uiPageMoveUpIcon []byte

//go:embed assets/ui_move_down.png
var uiPageMoveDownIcon []byte

// Original approved visibility and lock symbols.
//go:embed assets/ui_guide_eye.png
var uiGuideEyeIcon []byte

//go:embed assets/ui_guide_eye_off.png
var uiGuideEyeOffIcon []byte

//go:embed assets/ui_guide_lock.png
var uiGuideLockIcon []byte

// Approved object inventory symbols.
//go:embed assets/ui_image_edit.png
var uiLayerImageIcon []byte

//go:embed assets/ui_group_objects.png
var uiLayerGroupIcon []byte

// Rasterized from the matching i-ungroup_objects symbol in HTML v3.26.
//go:embed assets/ui_ungroup_objects.png
var uiUngroupIcon []byte

//go:embed assets/ui_nav_forms.png
var uiLayerFormsIcon []byte


//go:embed assets/ui_collapse_both_docks.png
var uiCollapseDocksIcon []byte

//go:embed assets/ui_restore_both_docks.png
var uiRestoreDocksIcon []byte

// Original approved SVG shapes, appended as a strip after the existing masks.
//go:embed assets/ui_step82.png
var uiStep82IconStrip []byte

var uiStep82IconNames = []string{"i-font_size_down", "i-font_size_up", "i-regular", "i-ocr_region", "i-signature_verify"}

// Original SVG metric symbols, appended without changing existing slots.
//go:embed assets/ui_step97.png
var uiStep97IconStrip []byte

var uiStep97IconNames = []string{"i-font_width", "i-line_spacing", "i-letter_spacing"}

//go:embed assets/ui_word_spacing.png
var uiWordSpaceIcon []byte

//go:embed assets/ui_paragraph_spacing.png
var uiParagraphSpacingIcon []byte

//go:embed assets/ui_indent_increase.png
var uiIndentIncreaseIcon []byte

//go:embed assets/ui_indent_decrease.png
var uiIndentDecreaseIcon []byte

//go:embed assets/ui_hand.png
var uiHandIcon []byte

//go:embed assets/ui_convert_gray.png
var uiConvertGrayIcon []byte

//go:embed assets/ui_convert_k.png
var uiConvertKIcon []byte

//go:embed assets/ui_color_profile.png
var uiColorProfileIcon []byte

// Approved Lucide magnet v0.456.0. ISC license in docs/pracovni/rozhrani/ikony/lucide/LICENSE.
//go:embed assets/ui_snap_magnet.png
var uiSnapMagnetIcon []byte

func dockToggleIcon(collapsed bool) string {
	if collapsed { return "i-restore_both_docks" }
	return "i-collapse_both_docks"
}

type uiIconAtlas struct {
	pixels image.Image
	tile   int
	slots  map[string]int
}

func loadUIIconAtlas() uiIconAtlas {
	var index struct {
		Tile    int      `json:"tile_size"`
		Symbols []string `json:"symbols"`
	}
	if err := json.Unmarshal(uiIconIndex, &index); err != nil {
		panic(err)
	}
	pixels, err := png.Decode(bytes.NewReader(uiIconImage))
	if err != nil {
		panic(err)
	}
	if index.Tile <= 0 || pixels.Bounds().Dy() != index.Tile || pixels.Bounds().Dx() != index.Tile*len(index.Symbols) {
		panic("invalid UI icon atlas dimensions")
	}
	atlas := uiIconAtlas{pixels: pixels, tile: index.Tile, slots: make(map[string]int, len(index.Symbols))}
	for i, name := range index.Symbols {
		if _, ok := atlas.slots[name]; ok {
			panic("duplicate UI icon: " + name)
		}
		atlas.slots[name] = i
	}
	// Append separately generated icons without changing the existing slot order.
	for _, extra := range []struct {
		name string
		data []byte
	}{
		{"i-zoom_1_1", uiActualSizeIcon},
		{"i-collapse_both_docks", uiCollapseDocksIcon},
		{"i-restore_both_docks", uiRestoreDocksIcon},
		{"i-toggle_grid", uiGridIcon},
		{"i-nav_bookmarks", uiBookmarksIcon},
		{"i-open_document", uiFileOpenDocumentIcon},
		{"i-history", uiFileHistoryIcon},
		{"i-save_copy", uiFileSaveCopyIcon},
		{"i-export", uiFileExportIcon},
		{"i-print", uiFilePrintIcon},
		{"i-copy", uiEditCopyIcon},
		{"i-paste", uiEditPasteIcon},
		{"i-delete", uiEditDeleteIcon},
		{"i-toggle_guides", uiGuidesIcon},
		{"i-cut", uiEditCutIcon},
		{"i-select_all", uiEditSelectAllIcon},
		{"i-align_left", uiAlignLeftIcon},
		{"i-align_center", uiAlignCenterIcon},
		{"i-align_right", uiAlignRightIcon},
		{"i-align_justify", uiAlignJustifyIcon},
		{"i-bold", uiBoldIcon},
		{"i-italic", uiItalicIcon},
		{"i-underline", uiUnderlineIcon},
		{"i-strikethrough", uiStrikethroughIcon},
		{"i-small_caps", uiSmallCapsIcon},
		{"i-baseline_up", uiBaselineUpIcon},
		{"i-superscript", uiSuperscriptIcon},
		{"i-subscript", uiSubscriptIcon},
		{"i-duplicate", uiDuplicateIcon},
		{"i-page_previous", uiPagePreviousIcon},
		{"i-page_next", uiPageNextIcon},
		{"i-fullscreen", uiFullscreenIcon},
		{"i-open_folder", uiOpenFolderIcon},
		{"i-nav_help", uiNavHelpIcon},
		{"i-rotate_left", uiPageRotateLeftIcon},
		{"i-rotate_right", uiPageRotateRightIcon},
		{"i-move_up", uiPageMoveUpIcon},
		{"i-move_down", uiPageMoveDownIcon},
		{"i-guide_eye", uiGuideEyeIcon},
		{"i-guide_eye_off", uiGuideEyeOffIcon},
		{"i-guide_lock", uiGuideLockIcon},
		{"i-image_edit", uiLayerImageIcon},
		{groupSymbol, uiLayerGroupIcon},
		{"i-nav_forms", uiLayerFormsIcon},
	} {
		icon, err := png.Decode(bytes.NewReader(extra.data))
		if err != nil {
			panic(err)
		}
		if icon.Bounds().Dx() != atlas.tile || icon.Bounds().Dy() != atlas.tile {
			panic("invalid UI icon dimensions: " + extra.name)
		}
		if _, ok := atlas.slots[extra.name]; ok {
			panic("duplicate UI icon: " + extra.name)
		}
		width := atlas.pixels.Bounds().Dx()
		combined := image.NewRGBA(image.Rect(0, 0, width+atlas.tile, atlas.tile))
		draw.Draw(combined, image.Rect(0, 0, width, atlas.tile), atlas.pixels, atlas.pixels.Bounds().Min, draw.Src)
		draw.Draw(combined, image.Rect(width, 0, width+atlas.tile, atlas.tile), icon, icon.Bounds().Min, draw.Src)
		atlas.slots[extra.name] = len(atlas.slots)
		atlas.pixels = combined
	}
	atlas.appendStrip(uiStep82IconStrip,uiStep82IconNames)
	atlas.appendStrip(uiStep97IconStrip,uiStep97IconNames)
 atlas.appendPDFDocument()
 atlas.appendRulerSymbol()
 atlas.appendGuideTrash()
 atlas.appendFavoritePins()
 atlas.appendLineSymbol("i-home", [][4]float64{
  {2,11,12,2},{12,2,22,11},{5,9,5,21},{5,21,10,21},{10,21,10,14},
  {10,14,14,14},{14,14,14,21},{14,21,19,21},{19,21,19,9},
 })
 atlas.appendStrip(uiSnapMagnetIcon,[]string{"i-snap_magnet"})
	atlas.appendStrip(uiWordSpaceIcon, []string{"i-word_spacing"})
	atlas.appendStrip(uiParagraphSpacingIcon, []string{"i-paragraph_spacing"})
	atlas.appendStrip(uiIndentIncreaseIcon, []string{"i-indent_increase"})
	atlas.appendStrip(uiIndentDecreaseIcon, []string{"i-indent_decrease"})
	atlas.appendStrip(uiHandIcon, []string{"i-hand"})
	atlas.appendStrip(uiConvertGrayIcon, []string{"i-convert_gray"})
	atlas.appendStrip(uiConvertKIcon, []string{"i-convert_k"})
	atlas.appendStrip(uiColorProfileIcon, []string{"i-color_profile"})
	atlas.appendStrip(uiUngroupIcon, []string{ungroupSymbol})
	return atlas
}

// Append a generated multi-icon strip without renumbering existing slots.
func (atlas *uiIconAtlas) appendStrip(data []byte,names []string) {
	icon,err:=png.Decode(bytes.NewReader(data))
	if err!=nil { panic(err) }
	if len(names)==0 || icon.Bounds().Dx()!=atlas.tile*len(names) || icon.Bounds().Dy()!=atlas.tile {
		panic("invalid UI icon strip dimensions")
	}
	for _,name:=range names {
		if _,ok:=atlas.slots[name];ok { panic("duplicate UI icon: "+name) }
		atlas.slots[name]=len(atlas.slots)
	}
	width:=atlas.pixels.Bounds().Dx()
	combined:=image.NewRGBA(image.Rect(0,0,width+icon.Bounds().Dx(),atlas.tile))
	draw.Draw(combined,image.Rect(0,0,width,atlas.tile),atlas.pixels,atlas.pixels.Bounds().Min,draw.Src)
	draw.Draw(combined,image.Rect(width,0,combined.Bounds().Dx(),atlas.tile),icon,icon.Bounds().Min,draw.Src)
	atlas.pixels=combined
}

func (atlas uiIconAtlas) mask(name string, size int) []byte {
	slot, ok := atlas.slots[name]
	if !ok || size <= 0 {
		return nil
	}
	mask := make([]byte, size*size)
	tile, left := atlas.tile, slot*atlas.tile
	// Average coverage of the larger source sprite at the actual device size.
	for y := range size {
		top, bottom := y*tile/size, (y+1)*tile/size
		bottom = max(top+1, bottom)
		for x := range size {
			first, last := x*tile/size, (x+1)*tile/size
			last = max(first+1, last)
			sum := 0
			for row := top; row < bottom; row++ {
				for col := first; col < last; col++ {
					_, _, _, alpha := atlas.pixels.At(left+col, row).RGBA()
					sum += int(alpha >> 8)
				}
			}
			mask[y*size+x] = byte(sum / ((last - first) * (bottom - top)))
		}
	}
	return mask
}

var uiIcons = loadUIIconAtlas()

// Rasterize the approved 24-unit monoline PDF symbol at atlas resolution.
// Keep the original atlas and every existing slot unchanged.
func (atlas *uiIconAtlas) appendPDFDocument() {
 const name="i-pdf_document"
 if _,ok:=atlas.slots[name];ok {panic("duplicate UI icon: "+name)}
 type segment struct{x1,y1,x2,y2 float64}
 lines:=[]segment{
 {4,10,4,1.5},{4,1.5,14,1.5},{14,1.5,20,7.5},{20,7.5,20,10},{14,1.5,14,7.5},{14,7.5,20,7.5},
 {4,19,4,22.5},{4,22.5,20,22.5},{20,22.5,20,19},
 {2.5,10,21.5,10},{21.5,10,22.5,11},{22.5,11,22.5,18},{22.5,18,21.5,19},{21.5,19,2.5,19},{2.5,19,1.5,18},{1.5,18,1.5,11},{1.5,11,2.5,10},
 {5,17,5,12},{5,12,7.5,12},{7.5,12,7.5,14.5},{7.5,14.5,5,14.5},
 {10,12,12,12},{12,12,13,13},{13,13,13,16},{13,16,12,17},{12,17,10,17},{10,17,10,12},
 {16,17,16,12},{16,12,19,12},{16,14.5,18.5,14.5},
 }
 n:=atlas.tile
 width:=atlas.pixels.Bounds().Dx()
 combined:=image.NewRGBA(image.Rect(0,0,width+n,n))
 draw.Draw(combined,image.Rect(0,0,width,n),atlas.pixels,atlas.pixels.Bounds().Min,draw.Src)
 for y:=0;y<n;y++ {for x:=0;x<n;x++ {
  px,py:=(float64(x)+0.5)*24/float64(n),(float64(y)+0.5)*24/float64(n)
  distance:=math.Inf(1)
  for _,l:=range lines {
   dx,dy:=l.x2-l.x1,l.y2-l.y1
   t:=max(0.,min(1.,((px-l.x1)*dx+(py-l.y1)*dy)/(dx*dx+dy*dy)))
   distance=min(distance,math.Hypot(px-l.x1-t*dx,py-l.y1-t*dy))
  }
  alpha:=uint8(math.Round(255*max(0.,min(1.,(0.675-distance)*float64(n)/24+0.5))))
  combined.SetRGBA(width+x,y,color.RGBA{alpha,alpha,alpha,alpha})
 }}
 atlas.slots[name]=len(atlas.slots)
 atlas.pixels=combined
}

// Original approved i-toggle_rulers SVG: 24x24, stroke 1.7.
// Rasterized into an additional atlas tile; existing slots stay stable.
func (atlas *uiIconAtlas) appendRulerSymbol(){
 const name="i-toggle_rulers"
 if _,ok:=atlas.slots[name];ok{panic("duplicate UI icon: "+name)}
 lines:=[][4]float64{{4,3,21,3},{21,3,21,8},{21,8,9,8},{9,8,9,21},{9,21,4,21},{4,21,4,3},{8,3,8,6},{12,3,12,6},{16,3,16,6},{4,12,7,12},{4,16,7,16}}
 n:=atlas.tile
 width:=atlas.pixels.Bounds().Dx()
 combined:=image.NewRGBA(image.Rect(0,0,width+n,n))
 draw.Draw(combined,image.Rect(0,0,width,n),atlas.pixels,atlas.pixels.Bounds().Min,draw.Src)
 for y:=0;y<n;y++{for x:=0;x<n;x++{
  px,py:=(float64(x)+.5)*24/float64(n),(float64(y)+.5)*24/float64(n)
  distance:=math.Inf(1)
  for _,l:=range lines{
   dx,dy:=l[2]-l[0],l[3]-l[1]
   t:=max(0.,min(1.,((px-l[0])*dx+(py-l[1])*dy)/(dx*dx+dy*dy)))
   distance=min(distance,math.Hypot(px-l[0]-t*dx,py-l[1]-t*dy))
  }
  alpha:=uint8(math.Round(255*max(0.,min(1.,(.85-distance)*float64(n)/24+.5))))
  combined.SetRGBA(width+x,y,color.RGBA{alpha,alpha,alpha,alpha})
 }}
 atlas.slots[name]=len(atlas.slots)
 atlas.pixels=combined
}

// The shared unlock symbol is already in the embedded atlas.
func (atlas *uiIconAtlas) appendGuideTrash() {
 const name="i-guide_trash"
 lines:=[][4]float64{{4,7,20,7},{9,4,15,4},{15,4,16,7},{16,7,8,7},{8,7,9,4},{7,7,8,20},{8,20,16,20},{16,20,17,7},{10,10,10,17},{14,10,14,17}}
 atlas.appendLineSymbol(name, lines)
}

func (atlas *uiIconAtlas) appendFavoritePins() {
	lines := [][4]float64{
		{7, 3, 17, 3}, {8, 3, 8, 10}, {16, 3, 16, 10},
		{8, 10, 5, 14}, {16, 10, 19, 14}, {5, 14, 19, 14}, {12, 14, 12, 22},
	}
	atlas.appendLineSymbol("i-favorite_pin", lines)
	for y := 4.; y < 14; y++ {
		extra := max(0., y-10)*.75
		lines = append(lines, [4]float64{8-extra, y, 16+extra, y})
	}
	atlas.appendLineSymbol("i-favorite_pinned", lines)
}

func (atlas *uiIconAtlas) appendLineSymbol(name string, lines [][4]float64) {
 if _,ok:=atlas.slots[name];ok{panic("duplicate UI icon: "+name)}
 n,width:=atlas.tile,atlas.pixels.Bounds().Dx()
 combined:=image.NewRGBA(image.Rect(0,0,width+n,n))
 draw.Draw(combined,image.Rect(0,0,width,n),atlas.pixels,atlas.pixels.Bounds().Min,draw.Src)
 for y:=0;y<n;y++{for x:=0;x<n;x++{
  px,py:=(float64(x)+0.5)*24/float64(n),(float64(y)+0.5)*24/float64(n)
  distance:=math.Inf(1)
  for _,l:=range lines{
   dx,dy:=l[2]-l[0],l[3]-l[1]
   t:=max(0.,min(1.,((px-l[0])*dx+(py-l[1])*dy)/(dx*dx+dy*dy)))
   distance=min(distance,math.Hypot(px-l[0]-t*dx,py-l[1]-t*dy))
  }
  alpha:=uint8(math.Round(255*max(0.,min(1.,(.85-distance)*float64(n)/24+0.5))))
  combined.SetRGBA(width+x,y,color.RGBA{alpha,alpha,alpha,alpha})
 }}
 atlas.slots[name]=len(atlas.slots)
 atlas.pixels=combined
}
