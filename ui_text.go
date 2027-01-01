package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

type uiLocale string
type uiMessage string

type localizedMessage struct {
	key  uiMessage
	args []any
}

func (locale uiLocale) formatMessage(message localizedMessage) string {
	pattern := locale.text(message.key)
	if len(message.args) == 0 {
		return pattern
	}
	args := make([]any, len(message.args))
	for i, arg := range message.args {
		args[i] = arg
		if key, ok := arg.(uiMessage); ok {
			args[i] = locale.text(key)
		}
	}
	return fmt.Sprintf(pattern, args...)
}

func (locale uiLocale) applyChoiceMessages(names []string, messages []uiMessage) {
	for index, key := range messages {
		if key != "" {
			names[index] = locale.text(key)
		}
	}
}

const (
	uiCzech   uiLocale = "cs-CZ"
	uiEnglish uiLocale = "en-US"
)

const (
	uiFile                 uiMessage = "ui.soubor.5ee136c77a"
	uiFileCommands         uiMessage = "ui.prikazy.souboru.34fc0f4784"
	uiView                 uiMessage = "ui.zobrazeni.77f1559aa4"
	uiTools                uiMessage = "ui.nastroje.a096f53723"
	uiEdit                 uiMessage = "ui.upravy.07ca5172db"
	uiForms                uiMessage = "ui.formulare.a578cb13d5"
	uiHelpMenu             uiMessage = "ui.pomoc.fc144bacfd"
	uiSettings             uiMessage = "ui.nastaveni.e01356eccc"
	uiSettingsTitle        uiMessage = "ui.nastaveni.pdf.blacksmith.4868b702d1"
	uiInterfaceLanguage    uiMessage = "ui.jazyk.rozhrani.edcf28a483"
	uiLanguage             uiMessage = "ui.jazyk.011a5d575a"
	uiInterface            uiMessage = "ui.rozhrani.d282a02b00"
	uiDarkMode             uiMessage = "ui.tmavy.38d04407f4"
	uiLightMode            uiMessage = "ui.svetly.e0d08090fa"
	uiInterfaceColors      uiMessage = "ui.barvy.rozhrani.733a07be19"
	uiApply                uiMessage = "ui.pouzit.190439bbc3"
	uiCancel               uiMessage = "ui.zrusit.6c77d8a4b0"
	uiHelp                 uiMessage = "ui.napoveda.249ae863e9"
	uiShortcuts            uiMessage = "ui.klavesove.zkratky.40cd311f0e"
	uiFind                 uiMessage = "ui.najit.v.pdf.8069740ad4"
	uiObjects              uiMessage = "ui.objekty.0c404098a0"
	uiText                 uiMessage = "ui.text.71988c4d8e"
	uiSeparations          uiMessage = "ui.separace.7468b3564b"
	uiSignature            uiMessage = "ui.digitalni.podpis.5e66a36014"
	uiSplitPDF             uiMessage = "ui.rozdelit.pdf.5dc7e235f5"
	uiMergePDF             uiMessage = "ui.sloucit.pdf.1dc5ce3c61"
	uiPageOrder            uiMessage = "ui.poradi.stranek.98753ea603"
	uiOpenPDF              uiMessage = "ui.otevrit.pdf.e53096d743"
	uiSave                 uiMessage = "ui.ulozit.78a5fe4f6b"
	uiSaveAs               uiMessage = "ui.ulozit.jako.540ff00830"
	uiProperties           uiMessage = "ui.vlastnosti.43d8ff25d4"
	uiThumbnails           uiMessage = "ui.nahledy.36a951f2d3"
	uiPageThumbnails       uiMessage = "ui.nahledy.stranek.b556f7214a"
	uiRecentOpen           uiMessage = "ui.otevrit.a651bed120"
	uiRecentOpenLocation   uiMessage = "win32.RecentOpenLocation"
	uiModeRead uiMessage = "win32.ModeRead"
	uiModeEdit uiMessage = "win32.ModeEdit"
	uiModeReadHint uiMessage = "win32.ModeReadHint"
	uiModeEditHint uiMessage = "win32.ModeEditHint"
	uiReadPageNotes uiMessage = "win32.ReadPageNotes"
	uiReadNoNotes uiMessage = "win32.ReadNoNotes"
	uiReadNotesFailed uiMessage = "win32.ReadNotesFailed"
	uiHomeStart uiMessage = "win32.HomeStart"
	uiHomeOpen uiMessage = "win32.HomeOpen"
	uiHomeRecent uiMessage = "win32.HomeRecent"
	uiHomeImport uiMessage = "win32.HomeImport"
	uiHomeFavorites uiMessage = "win32.HomeFavorites"
	uiHomeEmpty uiMessage = "win32.HomeEmpty"
	uiHomeMissing uiMessage = "win32.HomeMissing"
	uiHomeFailed uiMessage = "win32.HomeFailed"
	uiHomePrevious uiMessage = "win32.HomePrevious"
	uiHomeNext uiMessage = "win32.HomeNext"
	uiFavoritePin          uiMessage = "win32.FavoritePin"
	uiFavoriteUnpin        uiMessage = "win32.FavoriteUnpin"
	uiFavoriteFailed       uiMessage = "win32.FavoriteFailed"
	uiRecentClear          uiMessage = "win32.RecentClear"
	uiRecentClearQuestion  uiMessage = "win32.RecentClearQuestion"
	uiRecentClearFailed    uiMessage = "win32.RecentClearFailed"
	uiRecentRemove         uiMessage = "win32.RecentRemove"
	uiRecentRemoveFailed   uiMessage = "win32.RecentRemoveFailed"
	uiRecentCopyPath       uiMessage = "win32.RecentCopyPath"
	uiRecentLocationFailed uiMessage = "win32.RecentLocationFailed"
	uiThumbnailWheelHint   uiMessage = "win32.ThumbnailWheelHint"
	uiBookmarks            uiMessage = "ui.zalozky.d5988f16cb"
	uiPreview              uiMessage = "ui.nahled.68c447bc27"
	uiPages                uiMessage = "ui.stranky.abf779a41b"
	uiPageByPage           uiMessage = "ui.po.strankach.ae9475b722"
	uiFooterNoChanges      uiMessage = "ui.bez.zmen.249bf45ea6"
	uiFooterUnsaved        uiMessage = "win32.FooterUnsaved"
	uiFullscreen           uiMessage = "ui.cela.obrazovka.c44c09e551"
	uiFitPage              uiMessage = "ui.prizpusobit.strance.1656c87fd6"
	uiFitWidth             uiMessage = "ui.prizpusobit.sirce.8bca0aacbe"
	uiActualSize           uiMessage = "ui.skutecna.velikost.100.498ea622bc"
	uiZoom100              uiMessage = "win32.Zoom100"
	uiPageOverview         uiMessage = "win32.PageOverview"
	uiOverviewFit          uiMessage = "win32.OverviewFit"
	uiOverviewSelection    uiMessage = "win32.OverviewSelection"
	uiThumbnailSelection   uiMessage = "win32.ThumbnailSelection"
	uiBookmarkCurrentPage uiMessage = "ui.aktualni.strana.e5bc8052eb"
	uiBookmarkNew uiMessage = "win32.BookmarkNew"
	uiBookmarkAdd uiMessage = "win32.BookmarkAdd"
	uiBookmarkTree uiMessage = "win32.BookmarkTree"
	uiBookmarkEmpty uiMessage = "win32.BookmarkEmpty"
	uiBookmarkCollapse uiMessage = "win32.BookmarkCollapse"
	uiBookmarkExpand uiMessage = "win32.BookmarkExpand"
	uiBookmarkName uiMessage = "win32.BookmarkName"
	uiBookmarkTarget uiMessage = "win32.BookmarkTarget"
	uiBookmarkApply uiMessage = "win32.BookmarkApply"
	uiBookmarkUndo uiMessage = "win32.BookmarkUndo"
	uiBookmarkUntitled uiMessage = "win32.BookmarkUntitled"
	uiBookmarkDefaultTitle uiMessage = "win32.BookmarkDefaultTitle"
	uiBookmarkNameRequired uiMessage = "win32.BookmarkNameRequired"
	uiBookmarkTargetError uiMessage = "win32.BookmarkTargetError"
	uiOverviewEmpty        uiMessage = "win32.OverviewEmpty"
	uiZoomIn               uiMessage = "ui.priblizit.d5195d8843"
	uiZoomOut              uiMessage = "ui.oddalit.2ca97714a5"
	uiContinuous           uiMessage = "ui.souvisle.zobrazeni.00efb2eec0"
	uiSwitchToContinuous   uiMessage = "ui.prepnout.na.souvisle.zobrazeni.59582bbe8d"
	uiSideBySide           uiMessage = "ui.vedle.sebe.727b60c855"
	uiUndo                 uiMessage = "ui.zpet.3e220c7830"
	uiRedo                 uiMessage = "ui.znovu.ef86d3752e"
	uiCut                  uiMessage = "ui.vyjmout.19e5fbdb1c"
	uiCopy                 uiMessage = "ui.kopirovat.89c0199fee"
	uiPaste                uiMessage = "ui.vlozit.d24832d822"
	uiDelete               uiMessage = "ui.odstranit.7904e49271"
	uiPreviousPage         uiMessage = "ui.predchozi.strana.597f2deff1"
	uiNextPage             uiMessage = "ui.nasledujici.strana.2765ab8c6f"
	uiOCR                  uiMessage = "win32.OCR"
	uiOpenFile             uiMessage = "win32.OpenFile"
	uiRecent               uiMessage = "win32.Recent"
	uiOpenOutput           uiMessage = "win32.OpenOutput"
	uiExport               uiMessage = "win32.Export"
	uiSignedCopy           uiMessage = "win32.SignedCopy"
	uiPrint                uiMessage = "win32.Print"
	uiMovingSelection      uiMessage = "win32.MovingSelection"
	uiScalingSelection     uiMessage = "win32.ScalingSelection"
	uiRotatingSelection    uiMessage = "win32.RotatingSelection"
	uiSkewingSelection     uiMessage = "win32.SkewingSelection"
	uiHandTool             uiMessage = "win32.HandTool"
	uiHandToolOff          uiMessage = "win32.HandToolOff"
	uiSwitchToCanvasText   uiMessage = "win32.SwitchToCanvasText"
	uiSwitchToCanvasArrow  uiMessage = "win32.SwitchToCanvasArrow"
	uiCanvasRectangle      uiMessage = "win32.CanvasRectangle"
	uiCrossingSelection    uiMessage = "win32.CrossingSelection"
	uiCanvasLasso          uiMessage = "win32.CanvasLasso"
	uiSwitchToPages        uiMessage = "win32.SwitchToPages"
	uiStopSideBySide       uiMessage = "win32.StopSideBySide"
	uiStartSideBySide      uiMessage = "win32.StartSideBySide"
	uiSelectAll            uiMessage = "win32.SelectAll"
	uiGoToPage             uiMessage = "win32.GoToPage"
	uiWholePage            uiMessage = "win32.WholePage"
	uiPageWidth            uiMessage = "win32.PageWidth"
	uiCustomZoom           uiMessage = "win32.CustomZoom"
	uiMinimize             uiMessage = "win32.Minimize"
	uiMaximize             uiMessage = "win32.Maximize"
	uiClose                uiMessage = "win32.Close"
	uiDocumentList         uiMessage = "win32.DocumentList"
	uiCollapseBothDocks    uiMessage = "win32.CollapseBothDocks"
	uiRestoreBothDocks     uiMessage = "win32.RestoreBothDocks"
	uiCollapseLeft         uiMessage = "win32.CollapseLeft"
	uiExpandLeft           uiMessage = "win32.ExpandLeft"
	uiCollapseRight        uiMessage = "win32.CollapseRight"
	uiExpandRight          uiMessage = "win32.ExpandRight"
	uiLanguageChoice       uiMessage = "win32.LanguageChoice"
	uiLanguageSaveFailed   uiMessage = "win32.LanguageSaveFailed"
	uiLanguageDialogFailed uiMessage = "win32.LanguageDialogFailed"
	uiThemeDescription     uiMessage = "win32.ThemeDescription"
	uiSwitchToLight        uiMessage = "win32.SwitchToLight"
	uiSwitchToDark         uiMessage = "win32.SwitchToDark"
	uiWheelZoom            uiMessage = "win32.WheelZoom"
)

type uiTranslation struct {
	Czech   string `json:"cs"`
	English string `json:"en"`
}

// Strings specific to the Win32 shell that have no corresponding prototype key.
const (
	uiGroupSelection uiMessage = "win32.selection.Group"
	uiSplitSelection uiMessage = "win32.selection.Ungroup"
)

var win32Translations = map[uiMessage]uiTranslation{
	"win32.Variant.Title": {Czech:"Podoba PDF",English:"PDF type"},
	"win32.Variant.Fonts": {Czech:"Písma",English:"Fonts"},
	"win32.Variant.Standard": {Czech:"Standardní PDF",English:"Standard PDF"},
	"win32.Variant.Extended": {Czech:"Rozšířené PDF",English:"Extended PDF"},
	"win32.Variant.StandardHelp": {Czech:"Pro běžnou distribuci. Nepřidá nová vodítka. Již uložená data zůstanou v PDF. Text ani vrstvy se nesloučí.",English:"For distribution. Adds no new guides. Existing data stays in the PDF. Text and layers are not flattened."},
	"win32.Variant.ExtendedHelp": {Czech:"Pro další úpravy v Blacksmithu. Uloží vodítka i skupiny včetně názvů. Soubor může být větší a ostatní ho mohou snáze upravit.",English:"For further editing in Blacksmith. Saves guides and named groups. The file may be larger and easier for others to edit."},
	"win32.Variant.Conversion": {Czech:"Převod barev nepodporuje rozšířené PDF. Pro uložení vodítek vypněte převod.",English:"Extended PDF is unavailable during color conversion. Disable conversion to save guides."},
	"win32.Options.Open": {Czech: "Možnosti uložení", English: "Save options"},
	"win32.Options.Help": {Czech: "Vyberte podobu PDF a rozsah vložení písem.", English: "Choose the PDF type and font embedding scope."},
	"win32.Font.All": {Czech: "Všechna písma", English: "All fonts"},
	"win32.Font.Available": {Czech: "Jen dostupná písma", English: "Available fonts only"},
	"win32.Font.Selected": {Czech: "Vybrané rodiny písem", English: "Selected families"},
	"win32.Font.Pick": {Czech: "Kliknutím vyberte jednu či více rodin", English: "Click one or more families"},
	"win32.Font.Choose": {Czech: "Vyčkejte na kontrolu a vyberte alespoň jednu dostupnou rodinu.", English: "Wait for the check and select at least one available family."},
	"win32.Font.Yes": {Czech: "ano, shoda ověřena", English: "yes, match verified"},
	"win32.Font.No": {Czech: "ne", English: "no"},
	"win32.Font.Confirm": {Czech: "ano, po potvrzení", English: "yes, with confirmation"},
	"win32.Font.Install": {Czech: "chybí místní řez. Doinstalujte odpovídající verzi písma.", English: "local face missing. Install the matching font version."},
	"win32.Font.Skipped": {Czech: "nevloží se, původní obsah zůstane", English: "skipped, original content retained"},
	"win32.Font.Advice": {Czech: "Pro částečné vložení zvolte v Možnostech uložení Jen dostupná písma nebo Vybrané rodiny písem. Ostatní řezy v PDF zůstanou beze změny.", English: "Choose Available fonts only or Selected families in Save options. Other faces in the PDF will remain unchanged."},
	"win32.Options.Title": {Czech: "Možnosti uložení PDF", English: "PDF save options"},
	"win32.Options.Fonts": {Czech: "Vkládání písem", English: "Font embedding"},
	"win32.Options.Keep": {Czech: "Zachovat stávající vložení", English: "Keep existing embedding"},
	"win32.Options.Family": {Czech: "Celé rodiny písem", English: "Entire font families"},
	"win32.Options.FamilyHelp": {Czech: "Po výběru cíle potvrďte seznam nalezených řezů včetně nepoužitých. Kopie může být výrazně větší. Licenční omezení potvrdíte zvlášť.", English: "After choosing a destination, review all detected faces, including unused ones. The copy may be much larger. License restrictions require separate confirmation."},
	"win32.Family.Unused": {Czech: "nepoužitý řez", English: "unused face"},
	"win32.Family.Title": {Czech: "Přehled řezů k vložení", English: "Review font faces"},
	"win32.Family.Notice": {Czech: "Zkontrolujte vkládané a vynechané řezy. Nepoužité řezy se ukládají pro PDF Blacksmith. Seznam závisí na místních písmech.", English: "Review included and skipped faces. Unused faces are stored for PDF Blacksmith. The list depends on locally available fonts."},
	"win32.Family.Consent": {Czech: "Potvrzuji seznam řezů k vložení do této kopie.", English: "I confirm the list of faces to embed in this copy."},
	"win32.Family.Proceed": {Czech: "Pokračovat", English: "Continue"},
	"win32.Options.Full": {Czech: "Celé použité řezy", English: "Full used font faces"},
	"win32.Options.Auto": {Czech: "Vložení písem řídí převod barev.", English: "Color conversion controls font embedding."},
	"win32.Options.KeepHelp": {Czech: "Ponechá písma tak, jak jsou v pracovním PDF. Pro běžné uložení není potřeba vyhledávat místní řezy.", English: "Keep fonts as they are in the working PDF. No local font lookup is needed for an ordinary save."},
	"win32.Options.SubsetHelp": {Czech: "Do nové kopie vloží jen použité znaky podporovaných písem TrueType. Soubor může být menší, při dopisování ale mohou chybět znaky.", English: "Save a new copy with only the used characters of supported TrueType fonts. This can reduce file size but may limit later edits."},
	"win32.Options.FullHelp": {Czech: "Do nové kopie vloží všechny znaky použitých řezů TrueType. Vyžaduje odpovídající místní písma. Kopie může být větší a snáze upravitelná.", English: "Embed all characters of the TrueType faces in use. Matching local fonts are required. The new copy may be larger and easier to edit."},
	"win32.Options.Conversion": {Czech: "Při převodu barev řídí vkládání písem převodník. Pro vlastní výběr vypněte převod barev v panelu Uložit jako.", English: "Color conversion controls font embedding. Turn off color conversion in Save As to choose how to embed fonts."},
	"win32.Options.Encrypted": {Czech: "Nové vložení písem není dostupné pro dokumenty chráněné heslem.", English: "New embedding is unavailable for password-protected documents."},
	"win32.Options.NoFace": {Czech: "chybí jednoznačně určený místní řez", English: "no unique matching local face"},
	"win32.Options.Mismatch": {Czech: "neshoduje se verze, tvar nebo metrika písma", English: "font version, outlines or metrics do not match"},
	"win32.Subset.Running": {Czech: "Připravuji kopii a ověřuji písma…", English: "Preparing a copy and verifying fonts…"},
	"win32.Subset.Blocked": {Czech: "Písma nelze vložit podle zvoleného nastavení. Změňte možnosti uložení.", English: "Cannot embed fonts with the selected settings. Change the save options."},
	"win32.Subset.Format": {Czech: "nepodporovaný formát nebo kódování", English: "unsupported format or encoding"},
	"win32.Subset.Missing": {Czech: "chybí vložený zdroj nebo znak", English: "missing embedded source or glyph"},
	"win32.Subset.Mapping": {Czech: "nelze ověřit znaky nebo jejich šířky", English: "character mapping or widths could not be verified"},
	"win32.Subset.Error": {Czech: "Kopii nelze ověřit nebo uložit. Zkontrolujte zdroj a cíl.", English: "Could not verify or save the copy. Check the source and destination."},
	"win32.Subset.Target": {Czech: "Zvolte nový název PDF mimo pracovní složku aplikace. Existující soubor nelze přepsat.", English: "Choose a new PDF name outside the application workspace. Existing files cannot be overwritten."},
	"win32.Subset.Done": {Czech: "Ověřená kopie byla uložena.", English: "Verified copy saved."},
	"win32.Subset.Cancelled": {Czech: "Ukládání kopie bylo zrušeno.", English: "Saving the copy was cancelled."},
	"win32.FilePick.Please": {Czech:"Vyberte systémový soubor…",English:"Choose a system file…"},
	"win32.FilePick.Name": {Czech:"Více souborů pro řez",English:"Multiple files for face"},
	"win32.FontCheck.Panel": {Czech:"Vložená písma",English:"Embedded fonts"},
	"win32.FontCheck.Face": {Czech:"Celý řez",English:"Full face"},
	"win32.FontCheck.Family": {Czech:"Celá rodina",English:"Entire family"},
	"win32.FontCheck.Reset": {Czech:"Zpět ke společnému nastavení",English:"Use document-wide settings"},
	"win32.FontCheck.Check": {Czech: "Vyhledat písma", English: "Find fonts"},
	"win32.swap.width": {Czech:"Podobnost podle šířky znaků",English:"Match character widths"},
	"win32.swap.height": {Czech:"Podobnost podle výšky znaků",English:"Match character heights"},
	"win32.swap.exact": {Czech:"Zachovat výšky znaků",English:"Preserve character heights"},
	"win32.swap.az": {Czech:"Abecedně",English:"Alphabetical"},
	"win32.swap.heightMismatch": {Czech:"Výšky použitých znaků se liší nebo je nelze ověřit. Zvolte jiný řez nebo změňte podmínku náhrady.",English:"The glyph heights differ or cannot be verified. Select a different face or change the replacement criterion."},
	"win32.swap.unmeasured": {Czech:"Původní řez nelze změřit. Písma jsou seřazena abecedně.",English:"Cannot measure the original face. Showing alphabetical order."},
	"win32.swap.panel": {Czech: "Náhrada písem v dokumentu", English: "Replace document fonts"},
	"win32.swap.help": {Czech: "Po výběru řezu uvidíte průměrné rozdíly šířek ↔ a výšek ↕ použitých znaků. Menší je lepší. Délku řádku můžete doladit v okně náhrady. Volba Zachovat výšky znaků vyžaduje stejnou výšku každého použitého znaku.", English: "Average differences for used glyphs show width ↔ and height ↕. Lower is better. Adjust line length in the comparison dialog. Preserve heights requires every glyph height to match."},
	"win32.FontCheck.Running": {Czech: "Kontroluji písma v PDF a hledám dostupné řezy…", English: "Checking PDF fonts and looking for local faces…"},
	"win32.FontCheck.Error": {Czech: "Kontrola se nezdařila. Ověřte soubor a zkuste to znovu.", English: "Font check failed. Check the file and try again."},
	"win32.FontCheck.Scope": {Czech: "Vyberte v seznamu písmo a rozsah vložení. Celý řez nebo rodinu načteme ze systému při ukládání kopie. Výchozí volbou jsou použité znaky.", English: "Select a font and its embedding mode. Full faces and families use system fonts when saving a copy. The default is used characters."},
	"win32.FontCheck.Partial": {Czech: "Kontrola je neúplná. Některé zdroje nelze ověřit.", English: "Incomplete check. Some resources could not be verified."},
	"win32.FontCheck.Empty": {Czech: "Nenašla se žádná písma.", English: "No fonts found."},
	"win32.FontCheck.Declared": {Czech: "Ve zdrojích PDF", English: "Declared in PDF"},
	"win32.FontCheck.Used": {Czech: "Použito", English: "Used"},
	"win32.FontCheck.External": {Czech: "Bez vložených dat", English: "No embedded data"},
	"win32.FontCheck.Embedded": {Czech: "Vloženo", English: "Embedded"},
	"win32.FontCheck.SubsetHint": {Czech: "Pravděpodobná podmnožina", English: "Likely subset"},
	"win32.FontCheck.Ambiguous": {Czech: "Více možných shod řezu", English: "Multiple possible face matches"},
	"win32.FontCheck.Subset": {Czech: "Použité znaky", English: "Used characters"},
	"win32.FontCheck.Full": {Czech: "Celý řez", English: "Full face"},
	"win32.FontCheck.Local": {Czech: "Místní řezy", English: "Local faces"},
	"win32.FontCheck.Candidate": {Czech: "nalezen zdroj, shodu je třeba ověřit", English: "source found, match needs verification"},
	"win32.FontCheck.Missing": {Czech: "zdroj chybí nebo není podporován", English: "source missing or unsupported"},
	"win32.FontCheck.unknown": {Czech: "oprávnění nelze ověřit", English: "permissions unknown"},
	"win32.FontCheck.restricted": {Czech: "vložení vyžaduje svolení", English: "permission required to embed"},
	"win32.FontCheck.no_subsetting": {Czech: "podmnožiny zakázány", English: "subsetting prohibited"},
	"win32.FontCheck.bitmap_only": {Czech: "jen bitmapy", English: "bitmaps only"},
	"win32.FontCheck.preview_print_only": {Czech: "jen náhled a tisk", English: "preview and print only"},
	"win32.FontCheck.Title": {Czech: "Omezení vkládání písem", English: "Font embedding restrictions"},
	"win32.FontCheck.Edit": {Czech: "Upravit volby", English: "Edit options"},
	"win32.FontCheck.Cancel": {Czech: "Zrušit", English: "Cancel"},
	"win32.FontCheck.Proceed": {Czech: "Uložit přesto", English: "Save anyway"},
	"win32.FontCheck.Consent": {Czech: "Rozumím uvedeným omezením a chci přesto pokračovat v tomto uložení.", English: "I understand these restrictions and want to proceed with this save."},
	"win32.FontCheck.Notice": {Czech: "Vybrané vložení může porušit licenci. Osobní potřeba, studium ani vědecký výzkum samy o sobě nepotvrzují oprávnění k vložení.", English: "Embedding these fonts may violate their licenses. Personal use, study or research alone does not establish permission to embed."},
	"win32.snap.gridHelp": {Czech: "Viditelnost mřížky a přichytávání k ní se nastavují nezávisle.", English: "Grid visibility and snapping to the grid are independent."},
	"win32.snap.guides": {Czech: "Přichytit k vodítkům", English: "Snap to guides"},
 "win32.guide.color": {Czech:"Změnit barvu tohoto vodítka",English:"Change this guide’s colour"},
 "win32.guide.position": {Czech:"Upravit polohu vodítka v jednotkách pravítka (Enter potvrdí, Esc zruší)",English:"Edit guide position in ruler units (Enter to apply, Esc to cancel)"},
 "win32.guide.invalid": {Czech:"Zadejte platnou polohu v rozsahu stránky v jednotkách pravítka.",English:"Enter a position within the page in ruler units."},
 "win32.guides.hide": {Czech:"Skrýt vodítka",English:"Hide guides"},
 "win32.snap.expand": {Czech:"Přichytávat",English:"Snap to"},
 "win32.snap.menu": {Czech:"Přichytávání",English:"Snapping"},
	"win32.snap.grid": {Czech: "Přichytit k mřížce", English: "Snap to grid"},
 "win32.snap.help": {Czech:"Vybrané cíle platí i při vytahování, kopírování a přesunu vodítek. Přerušovaná čára označuje stránku, tečkovaná hranu objektu, čtvereček střed strany a křížek střed objektu. Plný bod označuje uzel. Kóty ukazují stejné mezery mezi zvýrazněnými objekty. Předěly jsou dostupné u polí rozdělených na znakové buňky. První volba zapne magnet, odebrání poslední ho vypne. Kliknutím na aktivní magnet přichytávání vypnete. Dalším kliknutím obnovíte výběr a otevřete nabídku cílů. Mřížka a vodítka se při přesunu dočasně zobrazí podle výběru.", English:"Targets also apply when creating, copying or moving guides. Dashes mark the page, dots an object edge, a square a side midpoint and a cross an object centre. Solid dots mark nodes. Dimensions show equal gaps between highlighted objects. Dividers are available in comb fields. Choosing a target enables snapping. Clearing the last target disables it. Click the active magnet to pause snapping. Click again to restore your selection and open the targets menu. Selected grid and guides appear temporarily while moving."},
 "win32.snap.pageEdges": {Czech:"Okraje stránky",English:"Page edges"},
 "win32.snap.pageCentre": {Czech:"Střed stránky",English:"Page centre"},
 "win32.snap.objectEdges": {Czech:"Hrany objektů",English:"Object edges"},
 "win32.snap.sideCentres": {Czech:"Středy stran objektů",English:"Side midpoints"},
 "win32.snap.baselines": {Czech:"Účaří textu",English:"Text baselines"},
 "win32.snap.nodes": {Czech:"Uzly vektorových cest",English:"Vector path nodes"},
 "win32.snap.frames": {Czech:"Textové rámy",English:"Text frames"},
 "win32.snap.widgets": {Czech:"Formulářová pole",English:"Form fields"},
 "win32.snap.dividers": {Czech:"Předěly buněk polí",English:"Field cell dividers"},
 "win32.snap.gaps": {Czech:"Rovnoměrné rozestupy",English:"Equal spacing"},
 "win32.snap.objectCentres": {Czech:"Středy objektů",English:"Object centres"},
	"win32.font.page": {Czech: "z PDF", English: "from PDF"},
	"win32.font.document": {Czech: "PDF · celý řez", English: "PDF · full face"},
	"win32.font.restricted": {Czech: "PDF · omezené vložení", English: "PDF · restricted embedding"},
	"win32.font.unavailable": {Czech: "PDF · náhled nedostupný", English: "PDF · preview unavailable"},
	"win32.font.invalid": {Czech: "Katalog písem dokumentu nelze ověřit.", English: "The document font catalog could not be verified."},
	"win32.redact.title": {Czech:"Znečitelnění textu",English:"Text redaction"},
	"win32.redact.preview": {Czech:"Zobrazit náhled výběru",English:"Preview selected text"},
	"win32.redact.help": {Czech:"Vyberte původní text na jedné stránce. Náhled nic neuloží ani neodstraní.",English:"Select original text on one page. Preview does not save or remove anything."},
	"win32.redact.invalid": {Czech:"Náhled nelze připravit. Dokončete úpravy a znovu vyberte původní text na jedné stránce.",English:"Preview unavailable. Finish editing and reselect original text on one page."},
	"win32.redact.info": {Czech:"Pouze náhled · Znaků ve výběru %d · Pásů %d. Text v PDF zůstává.",English:"Preview only · %d selected glyphs · %d bands. Text remains in the PDF."},
	"win32.redact.pass": {Czech:"V paměti se podařilo odebrat výběr a zachovat polohu ostatních znaků na stránce.",English:"In memory, the selection was removed and other characters on the page retained their positions."},
	"win32.redact.fail": {Czech:"Odstranění bez změny okolního textu se nepodařilo ověřit.",English:"Could not verify removal without changing surrounding text."},
	"win32.redact.protected": {Czech:"Zkouška přeskočena kvůli podpisu nebo ochraně PDF.",English:"Trial skipped because the PDF is signed or protected."},
	"win32.redact.complex": {Czech:"Zkouška přeskočena kvůli natočení textu.",English:"Trial skipped due to angled text."},
	"win32.redact.extra": {Czech:"Struktura PDF, vrstvy, přílohy či poznámky mohou obsahovat další kopie textu.",English:"Document structure, layers, attachments or annotations may contain additional copies."},
	"win32.redact.warn": {Czech:"Text v obrázcích se nevyhledává. Před sdílením zkontrolujte i obrázky.",English:"Text in images is not searched. Check the images before sharing."},
	"win32.redact.save": {Czech:"Uložit znečitelněnou kopii…",English:"Save redacted copy…"},
	"win32.redact.again": {Czech:"Na straně %d zůstane další výskyt textu nebo jeho části. Odstraní se jen výběr.",English:"Another occurrence of the text or part of it remains on page %d. Only the selection will be removed."},
	    "tx.type": {Czech:"Typografie",English:"Typography"},
    "tx.embedded": {Czech:"Vložená písma",English:"Embedded fonts"},
    "tx.markFont": {Czech:"Zvýraznit nebo skrýt text s tímto písmem",English:"Highlight or hide text using this font"},
    "tx.compare.busy": {Czech:"Náhradu potvrďte v režimu Editovat po dokončení probíhající operace.",English:"Confirm the replacement in Edit mode once the current operation finishes."},
    "tx.compare.return": {Czech:"Před potvrzením se vraťte do panelu Text → Náhrada fontu.",English:"Return to Text → Replace font before confirming."},
    "tx.font": {Czech:"Náhrada fontu",English:"Replace font"},
    "tx.words": {Czech:"Náhrada textu",English:"Replace text"},
    "tx.onlySelection": {Czech:"Znečitelnit pouze výběr",English:"Redact selection only"},
    "tx.wholeSelection": {Czech:"Znečitelnit celé slovo",English:"Redact whole word"},
    "tx.part": {Czech:"Hledaný výraz",English:"Matched text"},
    "tx.word": {Czech:"Celé slovo",English:"Whole word"},
    "tx.mark": {Czech:"Vybrat pro hromadné znečitelnění",English:"Select for batch redaction"},
    "tx.sourceText": {Czech:"Text",English:"Text"},
    "tx.sourceOCR": {Czech:"OCR",English:"OCR"},
    "tx.both": {Czech:"Text + OCR",English:"Text + OCR"},
    "tx.page": {Czech:"Aktuální strana",English:"Current page"},
    "tx.doc": {Czech:"Celý dokument",English:"Entire document"},
    "tx.partialOCR": {Czech:"Ve výřezu vyznačte část slova, kterou chcete znečitelnit.",English:"Mark the matched part of the word in the detail view."},
    "tx.zoomHelp": {Czech:"Kolečkem přibližte nebo oddalte nález a upravte výběr.",English:"Zoom with the wheel and refine the selection."},
    "tx.erase": {Czech:"Znečitelnit výběr",English:"Redact selection"},
    "tx.oneBlack": {Czech:"Znečitelnit tento výskyt",English:"Redact this occurrence"},
    "tx.oneReplace": {Czech:"Nahradit tento výskyt",English:"Replace this occurrence"},
    "tx.black": {Czech:"Znečitelnit všechny výskyty výrazu",English:"Redact every occurrence"},
    "tx.replace": {Czech:"Nahradit všechny výskyty výrazu",English:"Replace every occurrence"},
    "tx.search": {Czech:"Vyhledat",English:"Search"},
    "tx.all": {Czech:"Všechny výskyty",English:"All occurrences"},
    "tx.ocr": {Czech:"OCR str.",English:"Page OCR"},
    "tx.ocrAll": {Czech:"OCR vše",English:"OCR all"},
    "tx.ocrAllHelp": {Czech:"Prohledat obrazy a křivky v celém dokumentu. Dalším kliknutím hledání zastavíte a odstraníte nálezy OCR. Obsah PDF se nezmění.",English:"Search images and outlines throughout the document. Click again to stop and clear OCR hits. PDF content stays unchanged."},
    "tx.ocrStop": {Czech:"Zastavit",English:"Stop"},
    "tx.ocrZoom": {Czech:"Upřesnit výběr ve zvětšeném výřezu",English:"Refine selection in enlarged detail"},
    "tx.ocrDrag": {Czech:"Tažením vyznačte obdélník pro znečitelnění. Jde pouze o náhled. Původní data zůstávají v PDF.",English:"Drag a rectangle to mark the redaction area. Preview only. Original data remains in the PDF."},
    "tx.ocrDraft": {Czech:"Oblast vybrána · pro zápis zvolte akci a použijte změny",English:"Redaction preview · PDF unchanged"},
    "tx.ocrChoose": {Czech:"Kliknutím nebo tažením zvolte křivky. Shift přidá, Ctrl přepne, Ctrl+Shift odebere. Po potvrzení se výběr ověří.",English:"Click or drag to select paths. Shift adds, Ctrl toggles, Ctrl+Shift removes. Confirm to check the selection."},
    "tx.ocrUse": {Czech:"Použít výběr",English:"Use selection"},
    "tx.ocrCancel": {Czech:"Zrušit",English:"Cancel"},
    "tx.ocrReset": {Czech:"Obnovit",English:"Reset"},
    "tx.ocrRefine": {Czech:"Upřesnit křivky kliknutím, obdélníkem nebo lasem. Shift přidá, Ctrl přepne, Ctrl+Shift odebere. Dalším kliknutím na tužku ukončíte výběr.",English:"Refine paths by click, rectangle or lasso. Shift adds, Ctrl toggles, Ctrl+Shift subtracts. Click the pencil again to finish."},
    "tx.ocrShared": {Czech:"Stejná cesta zasahuje do dalšího slova. Odeberte ji z výběru.",English:"A path also belongs to another word. Remove it from the selection."},
    "tx.ocrNone": {Czech:"Vyberte křivky označeného slova.",English:"Select paths of the highlighted word."},
    "tx.ocrFailed": {Czech:"Rozdíl nelze ověřit.",English:"Could not verify the difference."},
    "tx.ocrPaths": {Czech:"Křivky",English:"Paths"},
    "tx.ocrReview": {Czech:"Ověřit",English:"Review"},
    "tx.ocrPathsHelp": {Czech:"Zelené rámečky ukazují pravděpodobné křivky písmen. Jde o odhad podle polohy a tvaru.",English:"Green frames show possible letter paths based on position and shape."},
    "tx.ocrReviewHelp": {Czech:"Přiřazení křivek je nejisté. Zkontrolujte oranžové rámečky a okolní grafiku.",English:"Path association is uncertain. Check the orange frames and nearby graphics."},
    "tx.ocrWordHelp": {Czech:"Zobrazit rozpoznané slovo v dokumentu. Nález je pouze ke čtení.",English:"Show the recognized word in the document. This result is read-only."},
    "tx.ocrHelp": {Czech:"Vyhledat také slova v obrazech a křivkách na aktuální stránce. Dalším kliknutím OCR vypnete. Nálezy jsou jen ke čtení.",English:"Also search words in images and outlines on the current page. Click again to disable OCR. Results are read-only."},
    "tx.unique": {Czech:"Unikátní výrazy",English:"Unique terms"},
    "tx.collision": {Czech:"Ukázat kolizi · str. %d · %s",English:"Show overlap · p. %d · %s"},
    "tx.nextTerm": {Czech:"Přejít na další výskyt výrazu",English:"Go to next occurrence of this term"},
    "tx.selectedOnly": {Czech:"Jen vybrané",English:"Selected only"},
    "tx.batch.missing": {Czech:"Nevyplněné náhrady (%d)",English:"Missing replacements (%d)"},
    "tx.batch.terms": {Czech:"Výrazů",English:"Terms"},
    "tx.batch.hits": {Czech:"Výskytů",English:"Hits"},
    "tx.batch.replace": {Czech:"Náhrada textu",English:"Replace text"},
    "tx.batch.redact": {Czech:"Znečitelnění",English:"Redact"},
    "tx.apply": {Czech:"Použít změny",English:"Apply changes"},
    "tx.running": {Czech:"Zpracovávám…",English:"Working…"},
    "tx.empty": {Czech:"Žádné výsledky",English:"No results"},
    "tx.save": {Czech:"Přesto uložit",English:"Save anyway"},
    "tx.copy": {Czech:"Místo toho uložit jako kopii",English:"Save a copy instead"},
    "tx.warn": {Czech:"Uložením trvale odstraníte znečitelněný text. PDF se uloží bez metadat, příloh, značek přístupnosti a původních záložek. Chcete přepsat původní soubor?",English:"Saving permanently removes redacted text, metadata, attachments, accessibility tags and original bookmarks. Overwrite the original file?"},
    "tx.restore": {Czech:"Vrátit původní font",English:"Restore original font"},
    "tx.hint": {Czech:"Zadejte výraz. Od tří znaků hledáme automaticky.",English:"Type a term. Search starts at three characters."},
    "win32.redact.confirm": {Czech:"Odstranit jen vybraný text a uložit novou kopii? Ostatní text zůstane prohledávatelný a upravitelný. Kopie nebude obsahovat značky pro čtečky obrazovky, metadata, přílohy ani záložky. Originál se nezmění.",English:"Remove only the selected text and save a new copy? Other text stays searchable and editable. Screen reader tags, metadata, attachments and bookmarks will be omitted. The original stays unchanged."},
	"win32.redact.failed": {Czech:"Kopii se nepodařilo uložit.",English:"Could not save the copy."},
	"win32.redact.done": {Czech:"Kopie je uložena. Před sdílením zkontrolujte výběr a další výskyty citlivých údajů.",English:"Copy saved. Check the selection and other occurrences of sensitive data before sharing."},
	"win32.redact.close": {Czech:"Zavřít",English:"Close"},
	"win32.preview.title": {Czech:"Náhled náhrady písma",English:"Font replacement preview"},
	"win32.preview.before": {Czech:"Původní řádek",English:"Original line"},
	"win32.preview.after": {Czech:"Po náhradě",English:"After replacement"},
	"win32.preview.next": {Czech:"Další ukázka",English:"Next sample"},
	"win32.preview.back": {Czech:"Předchozí",English:"Previous"},
	"win32.preview.apply": {Czech:"Nahradit v dokumentu",English:"Replace in document"},
	"win32.preview.line": {Czech:"Strana %d   ·   Ukázka %d z %d",English:"Page %d   ·   Sample %d of %d"},
	"win32.preview.warn": {Czech:"Možné nové nebo větší překryvy znaků na této straně %d, v řádku %d. Značky vycházejí z obdélníků znaků. Zkontrolujte tvar písmen.",English:"Possible new or increased overlaps on this page %d, on this line %d. Marks use glyph bounds. Check the letter shapes."},
	"win32.preview.clean": {Czech:"Na této straně nebyly zjištěny nové překryvy sousedních znaků. Porovnejte tvary a mezery.",English:"No new overlaps between adjacent characters detected on this page. Compare shapes and spacing."},
	"win32.preview.none": {Czech:"Náhled a kontrola překryvů nejsou pro tento řez dostupné.",English:"Preview and overlap detection are unavailable for this face."},
	"win32.swap.confirm": {Czech: "Nahradit tento řez v textu všech uvedených stran? Změnu lze vrátit pomocí Ctrl+Z.", English: "Replace this face in the text of all listed pages? Press Ctrl+Z to undo."},
	"win32.swap.running": {Czech: "Nahrazuji písmo v pracovní kopii…", English: "Replacing the font in the working copy…"},
	"win32.swap.start": {Czech: "Náhrada v dokumentu…   Ctrl+R", English: "Replace in document…   Ctrl+R"},
	"win32.swap.back": {Czech: "‹ Zpět   Ctrl+R", English: "‹ Back   Ctrl+R"},
	"win32.swap.source": {Czech: "1. Vyberte původní řez", English: "1. Select the original face"},
	"win32.swap.target": {Czech: "2. Náhrada za %s", English: "2. Replace %s with"},
	"win32.swap.wait": {Czech: "Kontroluji písma…", English: "Checking fonts…"},
	"win32.swap.invalid": {Czech: "Kontrola se nezdařila nebo se dokument změnil.", English: "Check failed or the document changed."},
	"win32.swap.dirty": {Czech: "Nejdřív dokončete úpravu textu.", English: "Finish the current text edit first."},
	"win32.swap.count": {Czech: "%d úseků · str. %s", English: "%d spans · pp. %s"},
	"win32.swap.required": {Czech: "Počet různých znaků: %d", English: "Distinct characters: %d"},
	"win32.swap.missing": {Czech: "Chybějící znaky", English: "Missing characters"},
	"win32.swap.unknown": {Czech: "Část kódování nelze ověřit.", English: "Some character codes could not be verified."},
	"win32.swap.incomplete": {Czech: "Část obsahu nelze ověřit.", English: "Some page content could not be verified."},
	"win32.swap.partial": {Czech: "Některá místní písma nelze načíst.", English: "Some local fonts could not be read."},
	"win32.swap.ready": {Czech: "Všechny potřebné znaky jsou dostupné.", English: "All required characters are available."},
	"win32.swap.failed": {Czech: "Náhrada není ověřena.", English: "Replacement could not be verified."},
	"win32.swap.note": {Czech: "Kontrola textu na stránkách. Dokument zůstal beze změn.", English: "Page text check. The document is unchanged."},
	"win32.font.filter": {Czech: "Hledat písmo…", English: "Search fonts…"},
	"win32.font.recent": {Czech: "Naposledy použitá písma", English: "Recently used fonts"},
	"win32.font.empty": {Czech: "Žádné odpovídající písmo", English: "No matching fonts"},
	uiGroupSelection: {Czech: "Seskupit objekty", English: "Group objects"},
	uiSplitSelection: {Czech: "Rozdělit skupinu", English: "Ungroup objects"},
	uiBookmarkNew: {Czech: "Nová záložka…", English: "New bookmark…"},
	uiBookmarkAdd: {Czech: "Přidat záložku", English: "Add bookmark"},
	uiBookmarkTree: {Czech: "Strom záložek", English: "Bookmark tree"},
	uiBookmarkEmpty: {Czech: "Dokument zatím nemá záložky.", English: "The document has no bookmarks yet."},
	uiBookmarkCollapse: {Czech: "Sbalit větev", English: "Collapse branch"},
	uiBookmarkExpand: {Czech: "Rozbalit větev", English: "Expand branch"},
	uiBookmarkName: {Czech: "Název záložky", English: "Bookmark name"},
	uiBookmarkTarget: {Czech: "Cílová strana", English: "Destination page"},
	uiBookmarkApply: {Czech: "Použít úpravu", English: "Apply edit"},
	uiBookmarkUndo: {Czech: "Vrátit změnu", English: "Undo change"},
	uiBookmarkUntitled: {Czech: "Bez názvu", English: "Untitled"},
	uiBookmarkDefaultTitle: {Czech: "Strana %d", English: "Page %d"},
	uiBookmarkNameRequired: {Czech: "Zadejte název záložky.", English: "Enter a bookmark name."},
	uiBookmarkTargetError: {Czech: "Zadejte cílovou stranu od 1 do %d.", English: "Enter a destination page from 1 to %d."},
	uiRecentOpenLocation:   {Czech: "Otevřít umístění souboru", English: "Open file location"},
	uiModeRead: {Czech: "Prohlížet", English: "View"},
	uiModeEdit: {Czech: "Editovat", English: "Edit"},
	uiModeReadHint: {Czech: "Přepnout na prohlížení ve všech kartách", English: "Switch all tabs to reading mode"},
	uiModeEditHint: {Czech: "Přepnout na plnou editaci ve všech kartách", English: "Switch all tabs to editing mode"},
	uiReadPageNotes: {Czech: "Poznámky na této stránce", English: "Notes on this page"},
	uiReadNoNotes: {Czech: "Na této stránce nejsou žádné textové poznámky.", English: "There are no text notes on this page."},
	uiReadNotesFailed: {Czech: "Poznámky se nepodařilo načíst.", English: "Could not load notes."},
	uiHomeStart: {Czech: "Úvodní obrazovka", English: "Home"},
	uiHomeOpen: {Czech: "Otevřít soubor", English: "Open file"},
	uiHomeRecent: {Czech: "Nedávné soubory", English: "Recent files"},
	uiHomeImport: {Czech: "Importovat", English: "Import"},
	uiHomeFavorites: {Czech: "Oblíbené", English: "Favorites"},
	uiHomeEmpty: {Czech: "Připni PDF špendlíkem na kartě dokumentu nebo v Nedávných.", English: "Pin a PDF from its document tab or from Recent files."},
	uiHomeMissing: {Czech: "Soubor není dostupný", English: "File unavailable"},
	uiHomeFailed: {Czech: "Náhled není dostupný", English: "Preview unavailable"},
	uiHomePrevious: {Czech: "Předchozí oblíbené", English: "Previous favorites"},
	uiHomeNext: {Czech: "Další oblíbené", English: "More favorites"},
	uiFavoritePin:          {Czech: "Připnout do oblíbených", English: "Pin to favorites"},
	uiFavoriteUnpin:        {Czech: "Odepnout z oblíbených", English: "Unpin from favorites"},
	uiFavoriteFailed:       {Czech: "Změnu oblíbených souborů se nepodařilo uložit.", English: "Could not save changes to favorites."},
	uiRecentClear:          {Czech: "Vyčistit celý seznam", English: "Clear entire list"},
	uiRecentClearQuestion:  {Czech: "Vyčistit celý seznam nedávných souborů včetně skrytých položek? Soubory na disku a otevřené karty zůstanou beze změny.", English: "Clear all recent files, including hidden entries? Files on disk and open tabs will remain unchanged."},
	uiRecentClearFailed:    {Czech: "Seznam nedávných souborů se nepodařilo vyčistit.", English: "Could not clear the recent files list."},
	uiRecentRemove:         {Czech: "Odebrat z nedávných", English: "Remove from recent files"},
	uiRecentRemoveFailed:   {Czech: "Položku se nepodařilo odebrat z nedávných souborů.", English: "Could not remove the item from recent files."},
	uiRecentCopyPath:       {Czech: "Kopírovat cestu", English: "Copy path"},
	uiRecentLocationFailed: {Czech: "Umístění souboru se nepodařilo otevřít.", English: "Could not open the file location."},
	uiThumbnailWheelHint:   {Czech: "Ctrl + kolečko", English: "Ctrl + mouse wheel"},
	uiFooterUnsaved:        {Czech: "Neuložené změny", English: "Unsaved changes"},
	uiCollapseBothDocks:    {Czech: "Dočasně sbalit obě skupiny panelů", English: "Temporarily collapse both panel groups"},
	uiRestoreBothDocks:     {Czech: "Obnovit původní rozložení panelů", English: "Restore previous panel layout"},
	uiOCR:                  {Czech: "OCR", English: "OCR"},
	uiOpenFile:             {Czech: "Otevřít soubor", English: "Open file"},
	uiRecent:               {Czech: "Nedávné", English: "Recent"},
	uiOpenOutput:           {Czech: "Otevřít výstup", English: "Open output"},
	uiExport:               {Czech: "Export", English: "Export"},
	uiSignedCopy:           {Czech: "Podepsaná kopie", English: "Signed copy"},
	uiPrint:                {Czech: "Tisk", English: "Print"},
	uiMovingSelection:      {Czech: "Přesouvám výběr…", English: "Moving selection…"},
	uiScalingSelection:     {Czech: "Měním velikost výběru…", English: "Resizing selection…"},
	uiRotatingSelection:    {Czech: "Otáčím výběr…", English: "Rotating selection…"},
	uiSkewingSelection:     {Czech: "Skosuji výběr…", English: "Skewing selection…"},
	uiSwitchToCanvasText:   {Czech: "Přepnout na textový kurzor", English: "Switch to text cursor"},
	uiSwitchToCanvasArrow:  {Czech: "Přepnout na šipku", English: "Switch to arrow"},
	uiCanvasRectangle:      {Czech: "Výběr obdélníkem", English: "Select with rectangle"},
	uiCrossingSelection:    {Czech: "Křížový výběr", English: "Crossing Selection"},
	uiCanvasLasso:          {Czech: "Výběr lasem", English: "Select with lasso"},
	uiSwitchToPages:        {Czech: "Přepnout na zobrazení po stránkách", English: "Switch to page-by-page view"},
	uiStopSideBySide:       {Czech: "Ukončit zobrazení vedle sebe", English: "Close side-by-side view"},
	uiStartSideBySide:      {Czech: "Zobrazit vedle sebe…", English: "Show side by side…"},
	uiSelectAll:            {Czech: "Vybrat vše", English: "Select all"},
	uiGoToPage:             {Czech: "Přejít", English: "Go"},
	uiWholePage:            {Czech: "Celá stránka", English: "Whole page"},
	uiPageWidth:            {Czech: "Šířka stránky", English: "Page width"},
	uiCustomZoom:           {Czech: "Vlastní zoom", English: "Custom zoom"},
	uiZoom100:              {Czech: "100 %", English: "100%"},
	uiPageOverview:         {Czech: "Přehled stran", English: "Page overview"},
	uiOverviewFit:          {Czech: "Na výšku (Enter)", English: "Fit page (Enter)"},
	uiOverviewSelection:    {Czech: "Přehled stran · Vybráno %d", English: "Page overview · %d selected"},
	uiThumbnailSelection:   {Czech: "Vybráno %d/%d", English: "%d/%d selected"},
	uiOverviewEmpty:        {Czech: "Vyberte alespoň jednu stránku.", English: "Select at least one page."},
	uiMinimize:             {Czech: "Minimalizovat", English: "Minimize"},
	uiMaximize:             {Czech: "Maximalizovat nebo obnovit", English: "Maximize or restore"},
	uiClose:                {Czech: "Zavřít", English: "Close"},
	uiDocumentList:         {Czech: "Seznam otevřených PDF", English: "List of open PDFs"},
	uiCollapseLeft:         {Czech: "Sbalit levou skupinu panelů", English: "Collapse left panel group"},
	uiExpandLeft:           {Czech: "Rozbalit levou skupinu panelů", English: "Expand left panel group"},
	uiCollapseRight:        {Czech: "Sbalit pravou skupinu panelů", English: "Collapse right panel group"},
	uiExpandRight:          {Czech: "Rozbalit pravou skupinu panelů", English: "Expand right panel group"},
	uiLanguageChoice:       {Czech: "Zvolte jazyk. Rozhraní se přepne ihned. Použít volbu uloží, Zrušit vrátí původní jazyk.", English: "Choose a language to preview it. Apply saves your choice, and Cancel restores the previous language."},
	uiLanguageSaveFailed:   {Czech: "Nastavení rozhraní se nepodařilo uložit.", English: "Could not save the interface settings."},
	uiLanguageDialogFailed: {Czech: "Nastavení rozhraní se nepodařilo otevřít.", English: "Could not open the interface settings."},
	uiThemeDescription:     {Czech: "Vyberte paletu a režim. Změnu uvidíte hned. Použít ji uloží, Zrušit vrátí původní vzhled.", English: "Choose a palette and mode to preview them. Apply saves the changes. Cancel restores the previous appearance."},
	uiSwitchToLight:        {Czech: "Přepnout na světlý režim", English: "Switch to light mode"},
	uiSwitchToDark:         {Czech: "Přepnout na tmavý režim", English: "Switch to dark mode"},
	uiWheelZoom:            {Czech: "Ctrl+kolečko   Přiblížení dokumentu nebo miniatur", English: "Ctrl+mouse wheel   Zoom the document or thumbnails"},
}

//go:embed docs/pracovni/i18n/ui_catalog_FINAL_v6.0.json
var uiCatalogData []byte

var uiTranslations = loadUITranslations()

func loadUITranslations() map[uiMessage]uiTranslation {
	var catalog struct {
		Entries map[uiMessage]uiTranslation `json:"entries"`
	}
	if err := json.Unmarshal(uiCatalogData, &catalog); err != nil {
		panic(err)
	}
	return catalog.Entries
}

func (locale uiLocale) text(key uiMessage) string {
	translation, found := uiTranslations[key]
	if !found {
		translation, found = win32Translations[key]
	}
	if !found {
		translation = propertyTranslations[key]
	}
	if locale == uiEnglish && translation.English != "" {
		return translation.English
	}
	return translation.Czech
}

type uiLanguageSettings struct {
	Locale uiLocale `json:"locale"`
}

func decodeUILanguage(data []byte) uiLocale {
	var settings uiLanguageSettings
	if json.Unmarshal(data, &settings) == nil && settings.Locale == uiEnglish {
		return uiEnglish
	}
	return uiCzech
}

func bookmarkDisplayTitle(locale uiLocale,title string) string {
	if strings.TrimSpace(title)=="" { return locale.text(uiBookmarkUntitled) }
	return title
}
