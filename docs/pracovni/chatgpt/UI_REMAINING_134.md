# Inventura zbývajícího UI — krok 134
Datum 29. 11. 2026. Zdrojový snapshot 82c57cbbb24f2ff10de0baf05902299dc0df96ea. Tato inventura doplňuje HANDOFF, nenahrazuje MASTER ani plán v6.0 a neautorizuje další kroky.

| Oblast | Doložený stav | Další práce |
|---|---|---|
| Fáze 1–3: shell, navigace, docky, palety, miniatury, dvojzobrazení | Rozsáhlá implementace, EXE 132 prošlo buildem a Go testy | Praktické Windows ověření, korektury podle reprodukce |
| Náhled před tiskem | print_windows.go: PrintDlgW, poté spoolPDF/StartDocW; print_preview_geometry.go a testy jsou přítomny, spool má vlastní fit výpočet | Priorita dle dříve schváleného plánu: společný plán tisku a náhledu, pak dialog s náhledem a explicitním potvrzením |
| 4C Pomůcky rozvržení | layout_aids_windows.go: funkční mřížka; nativní pravítka a vodítka nedoložena | Pravítka, per-document/per-page vodítka, výběr, přesun, barva, skupiny, zámky; postupně |
| 4D Přichytávání | Samostatný SnapEngine nedoložen | Až po přesné geometrii a pravítkách/vodítkách |
| Nastavení | interface_settings_windows.go: vzhled a jazyk | Editor zkratek a konfliktů, další požadované volby podle skutečné dostupnosti |
| Vrstvy a objekty | layers_windows.go; dle kroku 79 inventář OCG a objektů, oči/zámky indikátory | Skutečná editace viditelnosti a zámků samostatně, rozlišit pracovní stav/export |
| Text/Objekty | Existující editační nástroje, ořez a typografie | Zbývající transformace, masky a převody podle 4B; ověřovat jednotlivé schopnosti, neoznačovat HTML jako funkční |
| Poznámky | Funkční panel není doložen, šipkové nálepky v plánu | Samostatný modul po schválení |
| Formuláře | F1 pozastaveno dle MASTER | Bez výslovného souhlasu nerozšiřovat |

## Jediný navržený další krok 135
Připojit planPrintFit k reálnému tisku v print_windows.go. Získat skutečné fyzické rozměry, offsety, tisknutelnou oblast a DPI z printer DC. Ověřit plán všech vybraných stránek před StartDocW, zachovat dosavadní fit, rotace, CropBox, rozsah, bezpečné vlastnictví DC a žádné změny PDF dat. Rozšířit čisté testy dle potřeby. Samostatný dialog náhledu až po schválení dalšího kroku. Neprovádět tisk bez explicitního potvrzení.

## Kvalita
EXE 132 sestaveno, GUI neověřeno. Uživatel nemůže momentálně kontrolovat; pokračování není akceptace dvojzobrazení. Další sestavení 140.