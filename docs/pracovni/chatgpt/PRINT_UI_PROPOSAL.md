# Návrh tiskového rozhraní — krok 156
Datum 30. 11. 2026. **Pracovní návrh ke schválení, nikoli nová závazná specifikace.** Po schválení přenést do autoritativního HTML/map/atlasu; do té doby žádná nová produkční ikona.

## Inventura
| Symbol | HTML | Win32 atlas (manifest + doplňky) |
|---|---|---|
| i-print | ano | ano |
| i-pdf_document | ano | ano |
| i-nav_settings | ano | ano |
| i-page_previous | ano | ano |
| i-page_next | ano | ano |
| i-zoom_1_1 | ano | ano |
| i-fit_page | ano | ano |
| i-copy | ano | ano |
| i-print_preview | ano | ne |
| i-page_range | ano | ne |
| i-color_profile | ano | ne |

Stávající vlastní dialog: seznam tiskáren, radio rozsahy, vlastní rozsah a parita, náhled, ovladačové vlastnosti, ochrana cílového PDF; dočasný systémový fallback. Jen fit geometrie, žádné vlastní capability ovladače. Tisk přes raster (max 4096 px, cílový limit 300 DPI), náhled max 1200 px, proto vizuální nastavení kvality neznamená neomezené skutečné rozlišení. Otevírání DC a DocumentProperties je synchronní. Tiskový výstup a grafické chování dosud neověřeny. HTML case print má demo kopie/měřítko a volby obsahu formuláře/poznámek; ty nelze označit za hotovou funkci bez auditu backendu.

## Rozložení
- Široké okno: pracovní návrh cca 900–1000 × 690 logických px, nikoli vynucená minimální velikost; levý scrollovatelný sloupec cca 310–340 px, pravý náhled zabírá zbytek. Titulek Tisk; dole pevné Zrušit a dominantní Tisk / Uložit PDF. Navigace náhledu pod listem v pravém sloupci.
- Levá hierarchie: Tiskárna (skutečný seznam, pokročilé vlastnosti); Rozsah (4 radio volby pod sebou, text a parita); Papír (formát a zdroj, orientace ve dvojici ikonových tlačítek); Rozložení (100 %, přizpůsobit tiskové oblasti, vlastní %); Kopie (číselné pole), oboustranný tisk (3 vizuální volby); Barvy (2 ikony), kvalita (skutečné dostupné hodnoty); Tisk obsahu jen po ověření backendu. Souhrn pod náhledem: velikost papíru, měřítko, list/počet. Náhled geometrie a obsahu, ne certifikovaný barevný proof.
- Při úzkém okně sloupce pod sebe s posuvem oblasti, ne celého modalu; sticky footer, nezkracovat podstatné texty, bez horizontálního scrollu, nepřekrývat náhled a ovladače. Při malém work area nezvyšovat výšku nad obrazovku (stávající minimum 610 je riziko). Klávesnice Tab, šipky, focus, Escape = zrušit; žádný automatický spool.
- Použít stávající 6 palet × light/dark (12 kombinací) a sémantické tokeny; currentColor 24×24, stroke 1.8 round, navržené větší vizuální tlačítko cca 56×54 s popiskem, v úzkém režimu kompaktní. Aktivní stav selected/accent/focus, hover a disabled pomocí tokenů, ne hard-coded vínová. Kontrast dle mapy. Bílé papírové pozadí a skutečný obsah PDF nepřebarvovat.
- Formát, zdroj, DPI a tiskárna jsou seznamy; orientace, duplex, barvy a měřítko vizuální skupiny; nepodporované volby disabled/skryté s nápovědou. Dlouhá/krátká hrana znamená fyzickou hranu papíru, při landscape odpovídajícím způsobem otočit ilustrační motiv.
- Nepřidávat vlastní tiskové nastavení bez podpory driveru; DeviceCapabilities + DEVMODE.dmFields, bezpečná změna kopie public části a normalizace DocumentProperties, zpětně číst potvrzené hodnoty, vytvořit nový DC a přepočítat náhled; cancel ponechá stav. Nezapisovat systémové defaulty. Po dokončení odstranit dočasný hlavní PrintDlgW, zachovat pokročilé vlastnosti driveru. Tisk do PDF zůstává odlišný od exportu. Prověřit přejmenované virtuální fronty, ochranu výstupu, UI blokování, barevnost/duplex/kopie, zdroj a rozsah.

## Chybějící ikony – přesný návrh pro schválení
Všechny cesty níže: viewBox 0 0 24 24; fill none; stroke currentColor; stroke-width 1.8; stroke-linecap round; stroke-linejoin round. Před schválením nejsou v závazném atlasu. Při schválení zachovat přesné tvary; i-zoom_1_1 a i-fit_page použít s explicitním tiskovým popisem, ne jako zoom čtečky.
| ID | Význam | SVG path d |
|---|---|---|
| `i-print_portrait` | Na výšku | `M5 2h14v20H5z M8 7h8 M8 10h8 M8 13h8 M8 16h6` |
| `i-print_landscape` | Na šířku | `M2 5h20v14H2z M5 9h14 M5 12h14 M5 15h10` |
| `i-print_simplex` | Jednostranně | `M5 2h10l4 4v16H5z M15 2v4h4 M8 10h8 M8 13h8 M8 16h5` |
| `i-print_duplex_long` | Oboustranně – dlouhá hrana | `M4 3h7v18H4z M13 3h7v18h-7z M7 7h2 M7 10h2 M15 7h2 M15 10h2 M9 17h6 M13 15l2 2-2 2` |
| `i-print_duplex_short` | Oboustranně – krátká hrana | `M4 2h16v9H4z M4 13h16v9H4z M7 5h10 M7 8h7 M7 16h10 M7 19h7 M18 9v6 M16 13l2 2 2-2` |
| `i-print_color` | Barevně | `M12 2a5 5 0 1 0 0 10 5 5 0 1 0 0-10z M7 11a5 5 0 1 0 0 10 5 5 0 1 0 0-10z M17 11a5 5 0 1 0 0 10 5 5 0 1 0 0-10z` |
| `i-print_mono` | Černobíle | `M3 4h18v16H3z M9 4v16 M15 4v16 M4 7l4-3 M4 11l4-4 M4 15l4-4 M4 19l4-4 M10 8l4-4 M10 16l4-4` |
| `i-print_scale_custom` | Vlastní měřítko | `M3 3h18v18H3z M7 16l10-8 M8 6a2 2 0 1 0 0 4 2 2 0 1 0 0-4z M16 14a2 2 0 1 0 0 4 2 2 0 1 0 0-4z` |

## Další etapa
157: bezpečná inventura schopností a normalizace DEVMODE (bez UI, zachovat celý driver extra); případně rozdělit na více kroků. Po schválení vizuálního návrhu přenos ikon, layout a jednotlivé ovladače, sjednocení HTML. Měřítko 100 %/vlastní vyžaduje samostatnou fyzikální geometrii a shodný clip náhledu a tisku. Před souhrnným sestavením audit/testy; Windows praktické testy až po sestavení. Build je pozastaven, poslední EXE 148.

## Korektura ikon 30. 11. 2026 – přednost před původní tabulkou
Uživatel schválil rozložení a ostatní ikony OK; následně požaduje standardnější černobílý a duplex motiv, obdélníkové piktogramy tam, kde prostor dovolí, a skutečné CMY v barevné ikoně. Nové návrhy ke schválení: Černobíle = půlený kruh (cx12 cy12 r9, levá polovina M12 3 A9 9 0 0 0 12 21 Z), neutrální černá/bílá s kontrastním obrysem; barevně = tři překrývající se kruhy CMY (fixní cyan #00B6E3, magenta #ED008C, yellow #F3D900; překryvy modrá, zelená, červená, tmavý střed), nepřebarvovat paletou. Duplex dlouhá hrana = otevřená kniha s převrácením vodorovně, krátká = kalendář s překlopením přes horní hranu, ilustrace cca 100×76, nikoli povinný 24×24. Pro landscape otočit motiv dle skutečné fyzické hrany. Reference https://support.hp.com/gb-en/document/ish_2486497-2193233-16 (konvence book/tablet); vlastní kresby, ne převzetí cizího atlasu. Obdélníkové a barevné piktogramy řešit samostatným SVG/rendererem či vícebarevnou vrstvou, ne zploštěním do monochromatické masky; role barev pro šipky a UI dle aktivní palety. Původní návrhy těchto čtyř symbolů jsou překonány; finální tvary po vizuálním schválení. Zatím žádná produkční změna ikon.
