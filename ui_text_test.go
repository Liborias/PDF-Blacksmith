package main

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestUICatalogMessages(t *testing.T) {
	if len(uiTranslations) != 1354 {
		t.Fatalf("got %d canonical entries, want 1354", len(uiTranslations))
	}
	for _, sample := range []struct {
		key            uiMessage
		czech, english string
	}{
		{uiFile, "Soubor", "File"},
		{uiHandTool, "Dlaň – posouvat dokument tažením", "Hand – drag to pan the document"},
		{uiHandToolOff, "Vypnout dlaň (Esc)", "Turn off the hand tool (Esc)"},
		{"win32.Measurement.Units", "Jednotky", "Units"},
		{"win32.Measurement.Description", "Jednotka je společná pro všechny dokumenty. Použít uloží volbu, Zrušit ji vrátí. Pixely odpovídají 96 DPI.", "Units are shared by all documents. Apply saves the choice; Cancel restores it. Pixels use 96 DPI."},
		{"win32.Measurement.Millimetres", "mm – milimetry", "mm – millimetres"},
		{"win32.Measurement.Centimetres", "cm – centimetry", "cm – centimetres"},
		{"win32.Measurement.Inches", "in – palce", "in – inches"},
		{"win32.Measurement.Points", "pt – body", "pt – points"},
		{"win32.Measurement.Picas", "pc – pica", "pc – picas"},
		{"win32.Measurement.Pixels", "px – pixely (96 DPI)", "px – pixels (96 DPI)"},
		{"win32.GuideGlobal.VisibilityHelp", "Zobrazí nebo skryje vodítka na všech stránkách tohoto dokumentu. Nastavení jednotlivých vodítek a skupin zůstane zachováno.", "Shows or hides guides on every page of this document. Individual guide and group settings are preserved."},
		{"win32.GuideGlobal.LockHelp", "Uzamkne vodítka v celém dokumentu proti vytvoření, posunu, kopírování a odstranění. Individuální zámky se zachovají.", "Locks guides throughout this document against creation, movement, duplication and deletion. Individual locks are preserved."},
		{"win32.GuideGroup.Name", "Název skupiny vodítek", "Guide group name"},
		{"win32.GuideGroup.Rename", "Přejmenovat skupinu", "Rename group"},
		{"win32.GuideGroup.AddSelected", "Přidat označená do skupiny", "Add selected to group"},
		{"win32.GuideGroup.NameHelp", "Zadejte název a potvrďte vytvoření nebo přejmenování skupiny.", "Enter a name and confirm creation or renaming of the group."},
		{"win32.GuideGroup.AddHelp", "Označte vodítka jedné skupiny a volná vodítka. Poté přidejte volná vodítka do skupiny.", "Select members of one group and ungrouped guides. Then add the ungrouped guides to the group."},
		{uiProofMaximumTAC, "Max. pokrytí CMYK (TAC) · %.1f %%", "Max. CMYK coverage (TAC) · %.1f %%"},
		{uiProofTACLimit, "Limit TAC (%)", "TAC limit (%)"},
		{uiProofTACExceeded, "Limit TAC překročen", "TAC limit exceeded"},
		{uiProofCursorPage, "Pod kurzorem · str. %d", "Under the pointer · page %d"},
		{uiProofCursorLast, "Poslední vzorek · str. %d", "Last sample · page %d"},
		{uiFitWidth, "Přizpůsobit šířce", "Fit width"},
		{uiInterfaceLanguage, "Jazyk rozhraní", "Interface language"},
		{uiOpenFile, "Otevřít soubor", "Open file"},
		{uiExpandRight, "Rozbalit pravou skupinu panelů", "Expand right panel group"},
		{uiLayersAndObjects, "Vrstvy a objekty", "Layers and objects"},
		{uiLayerObjectGroup, "Skupina", "Group"},
		{uiGroupObjects, "Seskupit objekty", "Group objects"},
		{uiObjectToBack, "Přesunout do pozadí", "Send to back"},
		{uiObjectToFront, "Přesunout do popředí", "Bring to front"},
		{uiObjectOrderBack, "O úroveň níž", "Send down one level"},
		{uiObjectOrderFront, "O úroveň výš", "Bring up one level"},
		{uiRenameObjectGroup, "Přejmenovat skupinu", "Rename group"},
		{uiInsertIntoGroupAbove, "Vložit do skupiny nad objektem", "Add to group above"},
		{uiInsertIntoGroupBelow, "Vložit do skupiny pod objektem", "Add to group below"},
		{uiExtractGroupMember, "Vyjmout ze skupiny", "Extract from group"},
		{uiDeleteObjectGroup, "Smazat skupinu", "Delete group"},
		{uiRenameObjectGroupHint, "Prázdné pole obnoví výchozí název.", "Leave blank to restore the default name."},
		{uiUngroupObjects, "Rozdělit skupinu", "Ungroup objects"},
		{uiSplitNames, "Názvy výstupů (volitelné)", "Output names (optional)"},
		{uiSplitImport, "Načíst seznam…", "Import list…"},
		{uiSplitFolderTitle, "Vyberte složku pro rozdělené PDF", "Choose a folder for the split PDFs"},
		{uiSplitFolderUnavailable, "Výběr složky se nepodařilo otevřít.", "The folder picker could not be opened."},
		{uiTextStrike, "Přeškrtnutí", "Strikethrough"},
		{uiTextSuperscript, "Horní index", "Superscript"},
		{uiTextSubscript, "Dolní index", "Subscript"},
		{uiTextSmallCaps, "Kapitálky", "Small caps"},
		{uiTextBaselineShift, "Posun účaří (pt)", "Baseline shift (pt)"},
		{uiTextCharScale, "Šířka znaků (%)", "Character width (%)"},
		{uiTextWordSpace, "Mezery mezi slovy (pt)", "Word spacing (pt)"},
		{uiTextParagraphBefore, "Mezera před odstavcem (pt)", "Space before paragraph (pt)"},
		{uiTextParagraphAfter, "Mezera za odstavcem (pt)", "Space after paragraph (pt)"},
		{uiTextParagraphLeft, "Odsazení zleva (mm)", "Left indent (mm)"},
		{uiTextParagraphRight, "Odsazení zprava (mm)", "Right indent (mm)"},
		{uiTextParagraphFirst, "První řádek (mm)", "First-line indent (mm)"},
		{uiRecognitionLanguage, "Jazyk rozpoznávání", "Recognition language"},
		{uiWarnFlattenedText, "Pozor: text ve zploštěném PDF nepůjde označit.", "Text in the flattened PDF cannot be selected."},
	} {
		if cs, en := uiCzech.text(sample.key), uiEnglish.text(sample.key); cs != sample.czech || en != sample.english {
			t.Errorf("%s = (%q, %q), want (%q, %q)", sample.key, cs, en, sample.czech, sample.english)
		}
	}
}

func TestChoiceLocalizationPreservesProfileNamesAndOrder(t *testing.T) {
	labels := []string{"", "FOGRA39 · ISO Coated v2", ""}
	keys := []uiMessage{uiKeepColors, "", uiCustomOutputICC}
	uiEnglish.applyChoiceMessages(labels, keys)
	if want := []string{"Preserve colors", "FOGRA39 · ISO Coated v2", "Custom output ICC profile"}; !slices.Equal(labels, want) {
		t.Fatalf("English labels = %v, want %v", labels, want)
	}
	uiCzech.applyChoiceMessages(labels, keys)
	if want := []string{"Zachovat barvy", "FOGRA39 · ISO Coated v2", "Vlastní výstupní profil ICC"}; !slices.Equal(labels, want) {
		t.Errorf("Czech labels = %v, want %v", labels, want)
	}
}

func TestExportPresetTranslationKeys(t *testing.T) {
	data, err := os.ReadFile("export_presets.json")
	if err != nil {
		t.Fatal(err)
	}
	var presets []struct {
		Key               string `json:"key"`
		Name, Description string
	}
	if err := json.Unmarshal(data, &presets); err != nil {
		t.Fatal(err)
	}
	for _, preset := range presets {
		labels := exportPresetMessages[preset.Key]
		if uiCzech.text(labels.name) != preset.Name || uiCzech.text(labels.description) != preset.Description {
			t.Errorf("preset %q has different Czech captions from its export definition", preset.Key)
		}
		if uiEnglish.text(labels.name) == "" || uiEnglish.text(labels.description) == "" {
			t.Errorf("preset %q lacks English help", preset.Key)
		}
	}
}

func TestLocalizedMessagePreservesDocumentOutputIntent(t *testing.T) {
	const intent = "Ofsetový tisk Žluťoučký kůň"
	message := localizedMessage{key: uiDocumentInfo, args: []any{5, intent, 2, 5}}
	if got := uiEnglish.formatMessage(message); !strings.Contains(got, intent) || !strings.Contains(got, "2 of 5 pages in memory") {
		t.Errorf("unexpected English document information: %q", got)
	}
}

func TestDecodeUILanguage(t *testing.T) {
	for _, example := range []struct {
		file string
		want uiLocale
	}{
		{"", uiCzech},
		{"{", uiCzech},
		{`{"locale":"de-DE"}`, uiCzech},
		{`{"locale":"cs-CZ"}`, uiCzech},
		{`{"locale":"en-US"}`, uiEnglish},
	} {
		if got := decodeUILanguage([]byte(example.file)); got != example.want {
			t.Errorf("%q selected %s, want %s", example.file, got, example.want)
		}
	}
}


func TestRecentAndThumbnailLocalization(t *testing.T) {
	for _, sample := range []struct {
		key uiMessage
		cs,en string
	}{
		{uiRecentOpen,"Otevřít","Open"},
		{uiRecentOpenLocation,"Otevřít umístění souboru","Open file location"},
		{uiRecentCopyPath,"Kopírovat cestu","Copy path"},
		{uiRecentLocationFailed,"Umístění souboru se nepodařilo otevřít.","Could not open the file location."},
		{uiPageThumbnails,"Náhledy stránek","Page thumbnails"},
		{uiThumbnails,"Náhledy","Thumbnails"},
		{uiThumbnailWheelHint,"Ctrl + kolečko","Ctrl + mouse wheel"},
	} {
		if cs,en:=uiCzech.text(sample.key),uiEnglish.text(sample.key); cs!=sample.cs || en!=sample.en {
			t.Errorf("%s = (%q,%q), want (%q,%q)",sample.key,cs,en,sample.cs,sample.en)
		}
	}
}

func TestFileCommandsHeadingLocalization(t *testing.T) {
	if uiCzech.text(uiFileCommands)!="Příkazy souboru" || uiEnglish.text(uiFileCommands)!="File commands" { t.Fatal("missing file menu heading translation") }
}

func TestThumbnailSelectionLocalization(t *testing.T) {
	msg:=localizedMessage{uiThumbnailSelection,[]any{3,12}}
	if uiCzech.formatMessage(msg)!="Vybráno 3/12" || uiEnglish.formatMessage(msg)!="3/12 selected" {
		t.Fatal("thumbnail selection count not localized")
	}
}

func TestBookmarkLocalization(t *testing.T) {
	for _,sample:=range []struct{key uiMessage;cs,en string}{
		{uiBookmarks,"Záložky","Bookmarks"},
		{uiBookmarkCurrentPage,"Aktuální strana","Current page"},
		{uiBookmarkNew,"Nová záložka…","New bookmark…"},
		{uiBookmarkAdd,"Přidat záložku","Add bookmark"},
		{uiBookmarkTree,"Strom záložek","Bookmark tree"},
		{uiBookmarkEmpty,"Dokument zatím nemá záložky.","The document has no bookmarks yet."},
		{uiBookmarkCollapse,"Sbalit větev","Collapse branch"},
		{uiBookmarkExpand,"Rozbalit větev","Expand branch"},
		{uiBookmarkName,"Název záložky","Bookmark name"},
		{uiBookmarkTarget,"Cílová strana","Destination page"},
		{uiBookmarkApply,"Použít úpravu","Apply edit"},
		{uiBookmarkUndo,"Vrátit změnu","Undo change"},
		{uiBookmarkUntitled,"Bez názvu","Untitled"},
		{uiBookmarkDefaultTitle,"Strana %d","Page %d"},
		{uiBookmarkNameRequired,"Zadejte název záložky.","Enter a bookmark name."},
		{uiBookmarkTargetError,"Zadejte cílovou stranu od 1 do %d.","Enter a destination page from 1 to %d."},
	} {
		if uiCzech.text(sample.key)!=sample.cs || uiEnglish.text(sample.key)!=sample.en {
			t.Errorf("missing or incorrect translation: %s",sample.key)
		}
	}
	for _,sample:=range []struct{locale uiLocale;title,errorText string}{
		{uiCzech,"Strana 7","Zadejte cílovou stranu od 1 do 20."},
		{uiEnglish,"Page 7","Enter a destination page from 1 to 20."},
	} {
		if sample.locale.formatMessage(localizedMessage{uiBookmarkDefaultTitle,[]any{7}})!=sample.title ||
			sample.locale.formatMessage(localizedMessage{uiBookmarkTargetError,[]any{20}})!=sample.errorText { t.Fatal("wrong bookmark format") }
	}
	for _,title:=range []string{"  Úvod  ","Page 7","Žluťoučký kůň","Záložky","Bez názvu"} {
		if bookmarkDisplayTitle(uiCzech,title)!=title || bookmarkDisplayTitle(uiEnglish,title)!=title { t.Fatal("PDF title was translated") }
	}
	if bookmarkDisplayTitle(uiCzech,"  ")!="Bez názvu" || bookmarkDisplayTitle(uiEnglish,"  ")!="Untitled" { t.Fatal("wrong empty title placeholder") }
}

func TestPropertyIconHelpTranslations(t *testing.T) {
	count := 0
	for key, canonical := range uiTranslations {
		if !strings.HasPrefix(string(key), "win32.properties.icon") { continue }
		count++
		native, ok := propertyTranslations[key]
		if !ok || canonical.Czech == "" || canonical.English == "" || native != canonical {
			t.Errorf("missing or divergent property icon translation %s", key)
		}
	}
	if count != 132 { t.Fatalf("got %d property icon entries, want 132", count) }
}

func TestProofSeparationLocalization(t *testing.T) {
	for _, key := range []uiMessage{
		"win32.properties.ProofDisplayGray", "win32.properties.ProofDisplayColor",
		"win32.properties.ProofCompositeHelp", "win32.properties.ProofGrayHelp",
		"win32.properties.ProofColorHelp", "win32.properties.ProofCoverageHelp",
		"win32.properties.ProofAllPlates", "win32.properties.ProofRestorePlates",
		"win32.properties.ProofRowHelp",
	} {
		entry, ok := uiTranslations[key]
		if !ok || entry.Czech == "" || entry.English == "" {
			t.Errorf("missing separation translation: %s", key)
		}
	}
}

func TestPrintDialogLocalization(t *testing.T){
 for _,s:=range []struct{key uiMessage;cs,en string}{
  {"win32.PrintDialog.PreviousPreviewPage","Předchozí strana náhledu","Previous preview page"},
  {"win32.PrintDialog.NextPreviewPage","Následující strana náhledu","Next preview page"},
  {"win32.PrintDialog.ZoomPreviewOut","Oddálit náhled","Zoom preview out"},
  {"win32.PrintDialog.ZoomPreviewIn","Přiblížit náhled","Zoom preview in"},
  {"win32.PrintDialog.FitSheet","Celý list","Fit sheet"},
  {"win32.PrintDialog.SavePDF","Uložit PDF","Save PDF"},
  {"win32.PrintDialog.PrinterValueValueDPI","Tiskárna: %d × %d DPI.","Printer: %d × %d DPI."},
  {"win32.PrintDialog.PageRasterTargetValuePxLongEdgeMax4096Px","Cíl rastru strany: %d px (delší strana, max. 4096 px).","Page raster target: %d px (long edge, max. 4096 px)."},
  {"win32.PrintDialog.RendererMax300DPIRelativeToThePDFPrintedDPI","Renderer: max. 300 DPI vůči PDF. DPI výtisku závisí na měřítku.","Renderer: max. 300 DPI relative to the PDF. Printed DPI depends on scale."},
  {"win32.PrintDialog.FitSheetChangesPreviewZoomNotPrintScale","Celý list – změna náhledu, nikoli měřítka tisku","Fit sheet – changes preview zoom, not print scale"},
 }{if uiCzech.text(s.key)!=s.cs||uiEnglish.text(s.key)!=s.en{t.Fatal(s.key)}}
}


// Both canonical representations must stay synchronized when adding UI text.
func TestUICatalogCSVParity(t *testing.T) {
 data,err:=os.ReadFile("docs/pracovni/i18n/ui_catalog_FINAL_v6.0.csv")
 if err!=nil{t.Fatal(err)}
 rows,err:=csv.NewReader(strings.NewReader(strings.TrimPrefix(string(data),"\uFEFF"))).ReadAll()
 if err!=nil{t.Fatal(err)}
 if len(rows)==0||!slices.Equal(rows[0],[]string{"id","cs-CZ","en-US","context","status"}){t.Fatal("unexpected CSV header")}
 if len(rows)-1!=len(uiTranslations){t.Fatalf("CSV contains %d entries; JSON contains %d",len(rows)-1,len(uiTranslations))}
 seen:=make(map[uiMessage]bool,len(uiTranslations))
 for _,r:=range rows[1:]{
  key:=uiMessage(r[0])
  if seen[key]{t.Errorf("duplicate CSV key %s",key)}
  seen[key]=true
  entry,ok:=uiTranslations[key]
  // encoding/csv normalizes CRLF even in quoted multiline fields.
  normalize:=func(s string)string{return strings.ReplaceAll(s,"\r\n","\n")}
  if !ok||normalize(entry.Czech)!=r[1]||normalize(entry.English)!=r[2]{t.Errorf("missing or divergent CSV entry %s",key)}
 }
 for key:=range uiTranslations{if !seen[key]{t.Errorf("missing CSV key %s",key)}}
}

func TestExportNoteLocalization(t *testing.T){
 for _,key:=range []uiMessage{
  "win32.ExportUI.IncludeNotes","win32.ExportUI.NoteCopyHelp","win32.ExportUI.NoteCopyUnavailable",
  "win32.ExportUI.NoteSubsetHelp","win32.ExportUI.RemovePrintNotes","win32.ExportUI.PrintNotesHelp",
  "win32.ExportUI.PrintNotesLegacy","win32.ExportUI.PrintNotesUnavailable",
 }{
  entry,ok:=uiTranslations[key]
  if !ok||strings.TrimSpace(entry.Czech)==""||strings.TrimSpace(entry.English)==""{t.Errorf("missing export note translation %s",key)}
 }
}

func TestExportContextHelpLocalization(t *testing.T){
 for _,name:=range []string{"Help","Working","Copy","Converted","Confirm","Target","Protected","Encrypted","Unverified"}{
  key:=uiMessage("win32.SaveAs."+name)
  if uiCzech.text(key)==uiEnglish.text(key)||uiEnglish.text(key)==""{ t.Errorf("missing Save As text %s",key) }
 }
 for _,name:=range []string{"Title","ModeHelp","GrayFiles","ColorFiles"}{
  key:=uiMessage("win32.PDFOutput."+name)
  if uiCzech.text(key)==uiEnglish.text(key)||uiEnglish.text(key)==""{ t.Errorf("missing PDF output text %s",key) }
 }
 for _,name:=range []string{"Preset","Pages","Range","Color","PressICC","ICCPath","GrayICC","KICC","Outline","Decrypt","Raster","Intent","BlackPoint","Images","Compression","Proof","Repair","PresetDetail","PagesDetail","ColorDetail","ProcessingDetail","ParametersDetail"}{
  k:=uiMessage("win32.ExportHelp."+name)
  e,ok:=uiTranslations[k]
  if !ok||strings.TrimSpace(e.Czech)==""||strings.TrimSpace(e.English)==""{t.Errorf("missing help %s",k)}
 }
}

func TestPrintContextHelpLocalization(t *testing.T){
 for _,name:=range []string{"Printer","Properties","All","Current","Selected","Custom","Range","Parity","Paper","Source","Portrait","Landscape","Fit","Actual","CustomScale","Percent","Copies","ApplyCopies","RevertCopies","Collate","Simplex","LongEdge","ShortEdge","Color","Mono","Resolution","Forms","Notes","Prev","Next","ZoomOut","ZoomIn","Retry"}{
  k:=uiMessage("win32.PrintHelp."+name)
  e,ok:=uiTranslations[k]
  if !ok||strings.TrimSpace(e.Czech)==""||strings.TrimSpace(e.English)==""{t.Errorf("missing help %s",k)}
 }
}

func TestLayoutContextHelpLocalization(t *testing.T){
 for _,name:=range []string{"ShowGrid","HideGrid","GridDetail","Planned","Rulers","HideRulers","RulerDetail"}{
  k:=uiMessage("win32.LayoutHelp."+name)
  e,ok:=uiTranslations[k]
  if !ok||strings.TrimSpace(e.Czech)==""||strings.TrimSpace(e.English)==""{t.Errorf("missing help %s",k)}
 }
}

func TestPrintDuplexLabelLocalization(t *testing.T){
 for _,name:=range []string{"DuplexLongLabel","DuplexShortLabel","DriverChoiceLockedByNUp"}{
  k:=uiMessage("win32.PrintDialog."+name)
  e,ok:=uiTranslations[k]
  if !ok||strings.TrimSpace(e.Czech)==""||strings.TrimSpace(e.English)==""{t.Error(k)}
 }
}
