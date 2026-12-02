# Závěrečný předbuild audit tiskového rozhraní — krok 175 (30. 11. 2026)

## Rozhodnutí
**Podmíněné GO pro pracovní testovací EXE, nikoli potvrzení produkční připravenosti.** Nejprve cíleně opravit návrat z WM_INITDIALOG po explicitním SetFocus na Zrušit, pak spustit stávající review-build.yml změnou BUILD_REQUEST.txt v dalším schváleném kroku. Build může odhalit integrační chyby; neobcházet testy. Audit sám nemění produkční zdroje, nevytváří EXE a nespouští workflow.

- Auditovaný snapshot: fa66198a57a4e648150aa9922d8035c1ed3421b0, větev chatgpt/ui-review.
- Codex: 89a7c4c24d6e531368ed79936e8df22005362b65.
- Poslední dostupný build run: 46476654098, completed/success, EXE 148, zdroj runu 442691bfd6b760e62e23bdd555094e2a4961f695. V posledních třech runech žádný aktivní. Není to build současné verze.
- Audit navazuje na PRINT_UI_AUDIT_170.md a PRINT_DRIVER_CONTENT_172.md a etapy 171–174; neprohlašuje neověřené kroky za hotové runtime testy.

## Ověření provedená nyní
- Linux/amd64, Go 1.23.2. Sloučeny izolované kopie modelů z 171–173; **15/15 Go souborů** ověřeno git hash-object proti blob SHA stromu auditovaného HEAD (mimo pomocnou fixture palety, která není produkční soubor).
- GO111MODULE=off go test -count=1 -v: 12/12 PASS (CapabilityQueueLatestOnly, CapabilityQueueFailure, CapabilityGlobalSlots, CopyLimitAndInput, CopyDraftAgainstConfirmedMode, DialogActionPalette, SetupLayout, SettingsScroll, SetupDrawablePreview, WheelTarget, SpoolBitmapBounds, SpoolPNGHeader). Stejný balík go test -race -count=1 PASS; race test těchto modelů neověřuje Win32 driver.
- Paletový test používá fixture skutečných 11 rolí × 12 motivů a 16 stavů; není to celý produkční loader ani screenshot.
- Ghostscript 10.05.1: přesná fixture tests/check_print_pixels.py blob fa465b6e15e84338bd0836a604968aa7cbf86e28; znovu 2/2 základní PNG render 720×480 při 216 DPI, -dPrinted=true, pixelové assertions PASS. Jde pouze o výchozí explicitní AP a netisknutelnou anotaci; NE o test filtrování formulářů/poznámek, šifrování ani celé screen_page. pikepdf chybí v obou dostupných Python interpretech.
- Statická kontrola 14 tiskových Go souborů: 36 ID previewPrint bez duplicit, žádný zastaralý přístup k running/activeGeneration staré capability fronty v kontrolovaných souborech, 98 explicitně odkazovaných katalogových klíčů bez chybějících položek.
- Předchozí doložené výsledky 174: HTML JS syntax PASS, 52 modelových kontrol, 18 ikon/18 barevných proměnných. Nejde o nový browser E2E.
- Úplný checkout přes git není v tomto runtime dostupný (DNS github.com); projekt go.mod 1.26.0 oproti lokálnímu Go 1.23.2. Neproveden celý go test ./... ani typecheck Windows. Neověřen běh aplikace nebo skutečný spool.

## Integrační závěr podle 170
| Oblast | Stav po 171–174 a audit 175 |
|---|---|
| A1 | Opravené minimální vykreslitelné okno a kontrola fyzických pixelů; izolované testy PASS. |
| A2 | Explicitní Použít/Vrátit; dirty blokuje potvrzení, aniž by byl návrat závislý na capability úspěchu. Model PASS; otestovat reálný DEVMODE. |
| A3 | Jednotný routing wheel podle souřadnic, otevřené combo nativní; model PASS; child subclass/focus/scroll ověřit na Windows. |
| A4 | Kontrola identity zdroje po renderu a před StartPage, hranice PNG 4096×4096, kontrola decoded BGRA, AbortDoc a výstupní ochrana. Model PASS; nelze garantovat odvolání již vytištěných stran ani atomickou ochranu externích změn souboru. |
| A5 | Dva globální capability workery, jeden na stejný název fronty, latest-only, stale rejection, timer retry, izolované testy PASS. DocumentProperties/CreateDC stále synchronní; nelze garantovat odezvu nebo timeout při offline driveru. Native DeviceCapabilities array bez byte-length parametru nadále předpokládá korektní driver. |
| A6 | Společná cesta print_page → screen_page → stage_print_content → -dPrinted=true, stejný snapshot voleb; originál se nepřepisuje. Pouze tištěný vzhled podpisu/odkazu. 2/2 baseline pixelové testy PASS, filtr/šifrování neověřeno. |
| B1 | Jediný HTML v3.26 aktualizován, výslovně demo; browser layout a interakce neověřeny. |
| B2 | Atlas a tematické akce, dočasný tooltip, 12 palet; model kontrastu PASS, Windows default focus a reálné vykreslení vyžadují korekturu. |
| B3 | DPI tiskárny, cílový raster a max 300 DPI rendereru odlišeny; efektivní DPI závisí na měřítku. |
| B4 | Strana/Page a 1088 kanonických položek JSON/CSV z 173, všechny kontrolované klíče dostupné. Backendové chyby/spool statusy mohou zůstat české. |

## Zjištěná cílená korekce před buildem
F1-AUDIT (nejde o modul formulářů F1): printPreviewProc, WM_INITDIALOG: buildPrintPreview explicitně volá SetFocus(d.cancel) a nastavuje DM_SETDEFID na Zrušit, ale dialogová procedura vrací 1. Podle Win32 kontraktu při vlastním nastavení fokusu vrací FALSE; TRUE nechává systém určit focus. Opravit na 0 po buildPrintPreview, zachovat DM_SETDEFID a skutečné ochranné podmínky WM_COMMAND. Neslibovat správné chování Enter před Windows ověřením. Ostatní známá rizika A5/A6 neměnit neodsouhlasenou rozsáhlou přestavbou před prvním testovacím EXE.

## Povinná ověřovací matice pracovního EXE
| Priorita | Test | Očekávání |
|---|---|---|
| P0 | Workflow go test ./... a kompilace Windows x64 | Úspěch obou; skutečný artefakt, SHA256SUMS, BUILD_INFO a přesný zdrojový commit. |
| P0 | Otevření/Zrušit/Escape/Enter, změna rozsahu při běžícím renderu, selhání náhledu | Žádná nechtěná úloha; stale raster nezpřístupní Tisk. Klávesový focus a explicitní potvrzení. |
| P0 | Microsoft Print to PDF: nový soubor, storno, přepis jiného potvrzeného souboru, kolize se zdrojem/draftem/otevřeným PDF | Správná cílová cesta, původní soubor nepřepsán, žádný zdvojený PrintDlg. Hash originálu beze změny. |
| P0 | tests/check_print_content.py a tests/check_print_pixels.py v prostředí s pikepdf, Pillow, GS | Filtrování všech 16 kombinací, SHA256, kontrola flags/podpisového vzhledu; při selhání vyšetřit před vydáním. |
| P1 | Fyzická tiskárna, virtual PDF, bez tiskárny, offline síťová, neznámý default, rychlá změna fronty, capabilities failure | Bez neplatného submitu, potvrzené hodnoty, srozumitelný stav; měřit blokování synchronních volání. |
| P1 | Formát/zásobník/orientace, kopie/řazení, simplex/dlouhá/krátká hrana, CMY/mono, dostupné DPI, nativní Vlastnosti | Ovladač skutečně přijímá zvolený DEVMODE, při odmítnutí zachovat potvrzené nastavení. |
| P1 | Vše/aktuální/vybrané, rozsah s parity, smíšené formáty/rotace, crop, fit/100 %/vlastní, ořez | Správné logické pořadí a geometrie, výsledek odpovídá náhledu, bez aplikací násobených kopií. |
| P1 | 12 palet, CZ/EN, různá DPI/velikosti plochy, tooltip, wheel v nastavení a v náhledu, zoom/drag, Tab | Čitelné ikony a statusy, žádná kolize, zoom nemění tiskové měřítko. |
| P2 | HTML v3.26 v reálném prohlížeči | Odpovídá členění, žádný skutečný tisk, ostatní nástroje nedotčeny. |

## Další schvalovaný krok 176
Cílená oprava WM_INITDIALOG, kontrola očekávaného HEAD/Codexu, požadavek na souhrnné **pracovní testovací EXE** v BUILD_REQUEST.txt. Změnu publikovat atomicky na chatgpt/ui-review; neměnit review-build.yml, Codex/main, žádný merge ani release. Nehlásit úspěch, dokud workflow nevrátí skutečný výsledek a ověřený artefakt. Po úspěšném milestone 176 obnovit osm kroků (další 184); odkaz předat v 177 dle pravidel. Při chybě nejdřív řešit konkrétní log. F1 formuláře dále pozastaveny.
