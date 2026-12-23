package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestUIIconAtlasUsesVisibleApprovedSymbols(t *testing.T) {
	data, err := os.ReadFile("docs/pracovni/mapa_ikon_FINAL_v6.0.json")
	if err != nil {
		t.Fatal(err)
	}
	var registry struct {
		Icons []struct {
			Symbol string `json:"symbol"`
		} `json:"icons"`
	}
	if err := json.Unmarshal(data, &registry); err != nil {
		t.Fatal(err)
	}
	approved := make(map[string]bool)
	for _, item := range registry.Icons {
		approved[item.Symbol] = true
	}
	approved[themeToggleIcon] = true // Exact inline SVG of the reference toolbar switch.
	for name := range uiIcons.slots {
		if !approved[name] || !strings.HasPrefix(name, "i-") {
			t.Errorf("unapproved UI icon %q", name)
		}
		for _, size := range []int{18, 27, 36} {
			mask := uiIcons.mask(name, size)
			var transparent, visible int
			for _, alpha := range mask {
				if alpha == 0 {
					transparent++
				}
				if alpha >= 128 {
					visible++
				}
			}
			if len(mask) != size*size || transparent == 0 || visible == 0 {
				t.Errorf("%s at %d px: invalid icon coverage", name, size)
			}
		}
	}
	if len(uiIcons.slots) == 0 || uiIcons.mask("i-does-not-exist", 18) != nil {
		t.Fatal("unexpected handling of the icon registry")
	}
}

func TestUIActualSizeIconIsAvailable(t *testing.T) {
	if _, ok := uiIcons.slots["i-zoom_1_1"]; !ok {
		t.Fatal("missing original 1:1 toolbar icon")
	}
	if len(uiIcons.mask("i-zoom_1_1", 18)) != 18*18 {
		t.Fatal("invalid 1:1 icon mask")
	}
}

func TestUIGridIconIsAvailable(t *testing.T) {
	if _, ok := uiIcons.slots["i-toggle_grid"]; !ok {
		t.Fatal("missing original grid toolbar icon")
	}
	if len(uiIcons.mask("i-toggle_grid", 18)) != 18*18 {
		t.Fatal("invalid grid icon mask")
	}
}

func TestUIAuxiliaryEarIconsAvailable(t *testing.T) {
	for _, name := range []string{"i-nav_thumbnails", "i-nav_search_pdf", "i-nav_bookmarks", "i-nav_objects"} {
		if len(uiIcons.mask(name, 16)) != 16*16 {
			t.Fatalf("missing auxiliary panel icon %s", name)
		}
	}
}

func TestFileMenuIconsAvailable(t *testing.T) {
	for _,name:=range []string{"i-open_document","i-history","i-save","i-save_copy","i-export","i-nav_signature","i-print"} {
		mask:=uiIcons.mask(name,14)
		if len(mask)!=14*14 { t.Fatalf("missing file menu icon %s",name) }
		visible:=false
		for _,alpha:=range mask { if alpha>=128 { visible=true;break } }
		if !visible { t.Fatalf("empty file menu icon %s",name) }
	}
}

func TestEditAndLayoutMenuIconsAvailable(t *testing.T) {
	for _, name := range []string{"i-undo", "i-redo", "i-cut", "i-copy", "i-paste", "i-delete", "i-select_all", "i-toggle_guides"} {
		mask := uiIcons.mask(name, 14)
		if len(mask) != 14*14 {
			t.Fatalf("missing menu icon %s", name)
		}
		visible, transparent := false, false
		for _, alpha := range mask {
			visible = visible || alpha >= 128
			transparent = transparent || alpha == 0
		}
		if !visible || !transparent {
			t.Fatalf("invalid menu icon coverage %s", name)
		}
	}
}

func TestDocumentContextIconsAvailable(t *testing.T) {
	for _, name := range []string{"i-undo", "i-redo", "i-cut", "i-copy", "i-paste", "i-delete", "i-select_all", "i-bold", "i-italic", "i-underline", "i-align_left", "i-align_center", "i-align_right", "i-align_justify", "i-nav_search_pdf", "i-zoom_in", "i-zoom_out", "i-fit_page", "i-save", "i-print", "i-duplicate"} {
		mask := uiIcons.mask(name, 14)
		if len(mask) != 14*14 { t.Fatalf("missing context menu icon %s", name) }
		visible, transparent := false, false
		for _, alpha := range mask { visible = visible || alpha >= 128; transparent = transparent || alpha == 0 }
		if !visible || !transparent { t.Fatalf("invalid context menu icon %s", name) }
	}
}

func TestPageNavigationMenuIconsAvailable(t *testing.T) {
	for _, name := range []string{"i-page_previous", "i-page_next", "i-fullscreen"} {
		mask := uiIcons.mask(name, 14)
		if len(mask) != 14*14 { t.Fatalf("missing navigation icon %s", name) }
		visible, transparent := false, false
		for _, alpha := range mask { visible = visible || alpha >= 128; transparent = transparent || alpha == 0 }
		if !visible || !transparent { t.Fatalf("invalid navigation icon %s", name) }
	}
}

func TestFolderAndHelpIconsAvailable(t *testing.T) {
	for _, name := range []string{"i-open_folder", "i-nav_help"} {
		mask := uiIcons.mask(name, 14)
		if len(mask) != 14*14 { t.Fatalf("missing menu icon %s", name) }
		visible, transparent := false, false
		for _, alpha := range mask { visible = visible || alpha >= 128; transparent = transparent || alpha == 0 }
		if !visible || !transparent { t.Fatalf("invalid menu icon %s", name) }
	}
}

func TestPageActionIconsAvailable(t *testing.T) {
	for _, name := range []string{"i-nav_page_order", "i-move_up", "i-move_down", "i-rotate_left", "i-rotate_right", "i-delete", "i-undo", "i-save_copy"} {
		mask := uiIcons.mask(name, 14)
		if len(mask) != 14*14 { t.Fatalf("missing page action icon %s", name) }
		visible, transparent := false, false
		for _, alpha := range mask { visible = visible || alpha >= 128; transparent = transparent || alpha == 0 }
		if !visible || !transparent { t.Fatalf("invalid page action icon %s", name) }
	}
}

func TestLayerStateIconsAvailable(t *testing.T) {
	for _,name:=range []string{"i-guide_eye","i-guide_eye_off","i-guide_lock","i-nav_objects","i-nav_text","i-image_edit","i-group_objects","i-nav_forms"} {
		mask:=uiIcons.mask(name,14)
		if len(mask)!=14*14 { t.Fatalf("missing layer icon %s",name) }
		visible,transparent:=false,false
		for _,alpha:=range mask { visible=visible||alpha>=128; transparent=transparent||alpha==0 }
		if !visible||!transparent { t.Fatalf("invalid layer icon %s",name) }
	}
}

func TestDockToggleIcons(t *testing.T) {
	for _, size := range []int{14,18,27,36} {
		a,b,compare := uiIcons.mask(dockToggleIcon(false),size),uiIcons.mask(dockToggleIcon(true),size),uiIcons.mask("i-side_by_side",size)
		if len(a)!=size*size || len(b)!=size*size || len(compare)!=size*size || string(a)==string(b) || string(a)==string(compare) || string(b)==string(compare) {
			t.Fatalf("dock toggle icons missing or duplicated at %d px",size)
		}
	}
}

func TestStep82ApprovedIconMasks(t *testing.T) {
	for _,size:=range []int{14,18,27,36} {
		seen:=map[string]string{}
		for _,name:=range uiStep82IconNames {
			mask:=uiIcons.mask(name,size)
			if len(mask)!=size*size { t.Fatalf("missing %s at %d px",name,size) }
			visible,transparent:=false,false
			for _,alpha:=range mask { visible=visible||alpha>=128; transparent=transparent||alpha==0 }
			if !visible||!transparent { t.Fatalf("invalid coverage %s at %d px",name,size) }
			if previous,ok:=seen[string(mask)];ok { t.Fatalf("duplicated masks: %s and %s",previous,name) }
			seen[string(mask)]=name
		}
	}
}

func TestStep97MetricIcons(t *testing.T) {
 for _,size:=range []int{14,18,27,36} {
  seen:=map[string]bool{}
  for _,name:=range uiStep97IconNames {
   mask:=uiIcons.mask(name,size)
   visible,transparent:=false,false
   for _,alpha:=range mask {visible=visible||alpha>=128;transparent=transparent||alpha==0}
   if len(mask)!=size*size || !visible || !transparent || seen[string(mask)] {t.Fatalf("invalid metric icon %s at %d",name,size)}
   seen[string(mask)]=true
  }
 }
}

func TestPDFDocumentIcon(t *testing.T) {
 for _,size:=range []int{18,28,36} {m:=uiIcons.mask("i-pdf_document",size);if len(m)!=size*size || string(m)==string(uiIcons.mask("i-nav_file",size)) {t.Fatal("missing or duplicate PDF icon")}}
}

func TestUISnapMagnetIconAvailable(t *testing.T){
 for _,size:=range []int{14,18,27,36}{
  mask:=uiIcons.mask("i-snap_magnet",size)
  visible,transparent:=false,false
  for _,alpha:=range mask{visible=visible||alpha>=128;transparent=transparent||alpha==0}
  if len(mask)!=size*size||!visible||!transparent{t.Fatal("invalid snap magnet",size)}
 }
}

func TestUIIconAtlasRulerSymbol(t *testing.T){
 m:=uiIcons.mask("i-toggle_rulers",18);if len(m)!=324{t.Fatal("missing ruler")};visible,clear:=false,false;for _,a:=range m{visible=visible||a>=128;clear=clear||a==0};if !visible||!clear{t.Fatal("invalid mask")}
}

func TestUIIconAtlasGuideRowSymbols(t *testing.T){
 for _,name:=range []string{"i-guide_eye","i-guide_eye_off","i-guide_lock","i-guide_unlock","i-guide_trash"}{
  for _,size:=range []int{16,24,32}{
   mask:=uiIcons.mask(name,size)
   if len(mask)!=size*size{t.Fatal(name,size,len(mask))}
   ink,clear:=false,false
   for _,v:=range mask{ink=ink||v>0;clear=clear||v==0}
   if !ink||!clear{t.Fatal("empty or solid",name,size)}
  }
 }
}

func TestUIIconAtlasHand(t *testing.T) {
	const symbol = "i-hand"
	slot, ok := uiIcons.slots[symbol]
	if !ok || slot <= uiIcons.slots["i-indent_decrease"] {
		t.Fatal("hand must have a separate, appended atlas slot")
	}
	read := func(path string) string {
		b, err := os.ReadFile("docs/pracovni/rozhrani/" + path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	const start = "<symbol id=\"i-hand\""
	_, tail, ok := strings.Cut(read("ikony/hand_review.svg"), start)
	body, _, closed := strings.Cut(tail, "</symbol>")
	source := read("cely_vizual_v3.26.html")
	if !ok || !closed || strings.Count(source, start) != 1 || !strings.Contains(source, start+body+"</symbol>") {
		t.Fatal("toolbar symbol must exactly match the approved hand")
	}
}

func TestUIIconAtlasPDFConversion(t *testing.T) {
	seen := map[int]bool{}
	for _, name := range []string{"i-convert_gray", "i-convert_k", "i-color_profile"} {
		slot, ok := uiIcons.slots[name]
		if !ok || seen[slot] || slot <= uiIcons.slots["i-hand"] {
			t.Fatalf("missing or reused conversion icon %q", name)
		}
		seen[slot] = true
		for _, size := range []int{14, 16, 21, 24, 28, 32} {
			mask := uiIcons.mask(name, size)
			if len(mask) != size*size || bytes.IndexByte(mask, 0) < 0 || bytes.Count(mask, []byte{0}) == len(mask) {
				t.Fatalf("invalid mask %s at %d px", name, size)
			}
		}
	}
}
