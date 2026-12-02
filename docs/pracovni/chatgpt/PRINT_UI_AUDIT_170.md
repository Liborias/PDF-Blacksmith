# Audit tiskového rozhraní — krok 170 (30. 11. 2026)

## Rozsah a závěr
Zdrojový snapshot abab56b40a3b326a3929b576c23cf891c2873649, pracovní větev chatgpt/ui-review; Codex base 89a7c4c24d6e531368ed79936e8df22005362b65, PR 2 mergeable. START/HANDOFF a MASTER §9 mají přednost. Poslední EXE 148, run 46476654098 success; výjimka odkladu sestavení platí. Audit je statická kontrola integračních cest a izolované testy konkrétních modelů, NIKOLIV potvrzení kompilovatelnosti celé aplikace nebo Windows GUI. Žádné produkční změny v této auditní etapě; zjištěné korekce schvalovat postupně. Sestavení zatím nespouštět.

## Ověřené výsledky
Linux amd64, Go 1.23.2 (projekt vyžaduje 1.26.0). Přesné lokální kopie ze snapshotu, zkontrolovány délka a FNV-1a32:
| soubor | délka znaků | FNV |
|---|---:|---:|
| print_preview_geometry.go | 4451 | 1130216620 |
| print_scale_test.go | 2261 | 2160728505 |
| print_preview_viewport.go | 2640 | 153889085 |
| print_preview_viewport_test.go | 1289 | 763680277 |
| print_setup_layout.go | 2306 | 798315314 |
| print_setup_layout_test.go | 1131 | 638127128 |
| print_output.go | 3087 | 1119077314 |
| print_output_test.go | 1702 | 3934729038 |

Izolované `go test -v` s prvními šesti soubory: 7 PASS (ViewportFitAndPan, ZoomAnchor, PhysicalScale, ScaleRejectsInvalid, FitCompatibility, SetupLayout, SettingsScroll). Druhý izolovaný test se dvěma output soubory: 2 PASS (OutputProtection, MicrosoftPDFPrinterName). Celkem 9 PASS, viz níže 1 nový diagnostický FAIL. Testy vytvořily pouze dočasné testovací binárky, žádné EXE aplikace. Ostatní připravené Go testy nespouštěny, úplný checkout ani projektový Go toolchain nejsou v lokálním runtime; dostupný Ghostscript, ale pikepdf chybí v obou Python interpretech. Backend test check_print_content.py nespouštěn. Nelze potvrdit Windows sestavení a GUI, výsledný spool ani PDF výstup.

### A1 – reprodukovaná chyba layoutu
`planPrintSetupLayout(260,300)` vrací ok=true, preview {x:12 y:158 w:236 h:24}; `printPreviewViewport.transform(..., l.preview,12)` vrací false, protože výška po odečtení dvou okrajů je nula. Původní TestPrintSetupLayout ověřuje nekolize, ne vykreslitelnost. Lokální diagnostický test FAIL:
```go
l,ok:=planPrintSetupLayout(260,300)
var v printPreviewViewport
_,renderable:=v.transform(printPaperMetrics{2400,1800,100,60,2200,1680,300,150},l.preview,12)
if ok && !renderable {t.Fatal("accepted layout has no drawable paper after padding")}
```
Opravit minimální využitelný prostor, případně adaptivní padding/kompaktnější layout a explicitní odmítnutí opravdu nepoužitelné plochy. Hlavní Tisk nikdy nepovolit, pokud náhled není skutečně vykreslitelný. Doplnit regresní test. Nezavádět nový libovolný velký minimální rozměr bez zohlednění work area.

## Integrační zjištění – před sestavením
| Priorita | Oblast / soubor | Zjištění / navržené řešení |
|---|---|---|
| A1 | print_setup_layout.go, print_preview_viewport.go, print_preview_windows.go | Výše prokázaný hraniční bug; ověřovat i kladnou plochu po paddingu. |
| A2 | print_copy_controls_windows.go, print_paper_controls_windows.go, print_capability_queue_windows.go | Rozpracovaný počet kopií může blokovat tisk, zatímco změna papíru/orientace vyvolá nový capability dotaz a deaktivuje edit. Při chybě dotazu může dirty zůstat bez možnosti potvrzení nebo odvolání. Přidat explicitní návrat k potvrzené hodnotě; koordinovat ostatní změny, po změně ovladače nezobrazit nepotvrzenou hodnotu jako platnou. |
| A3 | print_setup_layout_windows.go, print_preview_zoom_windows.go | Kolečko ve viewportu nastavení je přijímáno bez zjištění skutečné polohy kurzoru; WM_MOUSEWHEEL může být směrován podle fokusu. Riziko konfliktu zoom/scroll. Sjednotit směrování podle oblasti pod kurzorem a zachovat native combo chování při otevřeném seznamu. |
| A4 | print_windows.go, print_output.go | Vstup ověřen před StartDoc a před rendererem každé stránky, nikoli bezprostředně po renderingu a před StartPage. Doplnit post-render kontrolu a před dekódováním spool PNG ověřit bezpečné rozměry (preview už používá DecodeConfig). Pro pozdní selhání dalších stran AbortDoc nelze slibovat fyzické odvolání již vytisknutých stran. Recheck výstupu není atomická garance vůči externím závodům; zachovat ochrany. |
| A5 | printer_capabilities_windows.go, printer_mode_windows.go, print_preview_windows.go | Dotazy capabilities mimo UI, ale jeden blokovaný starý síťový dotaz může zdržet novější. DocumentPropertiesW/CreateDCW a výměna DC na UI threadu stále synchronní; uživatelská odezva a chybové stavy vyžadují kontrolu, ne tvrdit plně neblokující dialog. DeviceCapabilitiesW nemá délku output bufferu; omezený headroom předpokládá korektní driver, počet po návratu nestačí jako ochrana proti vadnému ovladači. |
| A6 | proof.py, engine.py, print_content_controls_windows.go | JSON print_content předáván přes view do proof.screen_page, stejná render cesta preview/spool. Filtr /Annots v temp kopii zachovává pole a podpisy v originálu. Je třeba ověřit skutečné pixely Ghostscriptu (včetně zděděného FT, chybějících AP, flags, XFA, více stran, šifrovaného PDF) a SHA256 originálu; výběr poznámek klasifikuje typ anotace, nikoli původ v Blacksmithu. Rasterový PDF výstup NENÍ interaktivní dokument: podpis se týká vzhledu, nikoli zachování digitálního podpisu nebo klikatelného odkazu ve výtisku. Zpřesnit popisek. |
| B1 | referenční HTML cely_vizual_v3.26.html, case 'print' | Registr 166, deset tiskových piktogramů v HTML jsou skutečně přítomny, ale case print stále staré dropdowny Stránky/Měřítko, bez schváleného členění a živého ilustračního náhledu. Přepsat jediný autoritativní prototyp podle nativního modalu, žádný druhý konkurenční prototyp. |
| B2 | print_preview_windows.go, print_preview_zoom_windows.go, theme_windows.go | Navigace a zoom dosud textové znaky, ostatní checkbox/radio/button částečně nativní; sjednotit existující ikony i-page_previous/next, i-zoom_in/out, i-fit_page, i-print a tooltip/focus, dominantní potvrzovací akci, tematický styl a kontrast. Kontrolovat WM_CTLCOLORBTN a dialogový brush; statická paleta control/hover/selected existuje. 12 palet screenshoty nejsou ověřeny. |
| B3 | print_color_controls_windows.go, proof.py | Zpřesnit rozdíl mezi DPI tiskárny, plánovaným počtem pixelů, limit 4096 px a rendererovým 300 DPI vzhledem k PDF zdroji. 400 px je minimum požadovaného target, nikoli zaručený výsledek; efektivní DPI na výtisku závisí i na měřítku. Neprezentovat jako proof. |
| B4 | print_preview_windows.go | Stav „List/Sheet“ označuje logickou tiskovou stranu, ne fyzický duplexní list nebo kopii; upravit na Strana/Page. Texty zatím inline CZ/EN, zkontrolovat proti finálnímu jazykovému katalogu a doplnit klíče, nepředstírat hotové ostatní jazyky. |

## Kontrola zachovaných cest (staticky)
- Jediná hlavní tisková cesta printDocument -> showPrintSetup -> submitPrintSession -> spoolPDF; systémové PrintDlgW odstraněno, DocumentPropertiesW zachováno; explicitní potvrzení před StartDocW, save picker Microsoft Print to PDF se standardním názvem.
- Rozsah odvozen z logického pořadí a výběru miniatur, nikoliv zdrojového indexu. Měřítko a preview zoom jsou samostatné. Náhled/spool používají printPlacement a printVisibleBounds; raster preview mono je orientační, spool barvy řeší driver. Kopie nejsou ručně násobeny aplikací.
- Kontrolované existující symboly a signatury: a.add, place, colorControl, buttonDraw, paletteColor, drawUIIcon, addPanelScrollbar/update, readerEngine.run/close, openFileName, wmDrawItem/WM_CTL...; odpovídají staticky kontrolovaným voláním. To není typecheck všech souborů.
- Snapshot vstupu/draftu, opakované kontroly identity cíle, obrana proti přepsání otevřených souborů. Formulářový modul F1 nezměněn, žádné nové operace editace PDF. Pozor na fyzický výstup a časovou mezeru mezi kontrolou a spoolerem.

## Další schvalované etapy
171: opravy A1–A4 (reprodukovatelná geometrie, návrat kopií, směrování kolečka, validace rasteru a zdroje); samostatné testy. 172: řešit zbývající driver/backend audit A5–A6 (rozsah po zjištění), vizuální a HTML synchronizace B1–B4 může být další samostatný krok. Poté lehký úplný test/kompilační audit, je-li přístupný přesný checkout/Go 1.26, a teprve následně schválený souhrnný EXE build. Po buildu ověřit run a artefakt, předat odkaz, provést Windows testovací matici 12 motivů, DPI, vybrané/smíšené stránky, rotace, bez tiskárny, offline síťovou, běžnou fyzickou a Microsoft Print to PDF, storno, výstupní PDF, zdrojový SHA256. Neoznačovat za hotové dříve. Codex/main nedotčeny.
