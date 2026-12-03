# Návrh společného pracovního EXE – vodítka + C1/C2.1 (3. 12. 2026)

**Návrh, nikoli schválené sloučení či vydání.** Platí [BUILD_COORDINATION.md](BUILD_COORDINATION.md). Po úspěchu CI testovací aktivace vodítek a výslovném schválení autora připravit obnovitelný integrační stav. Před integrací znovu načíst oba HEAD, START/HANDOFF, merge-base a potvrdit nepublikované lokální změny s Codexem. Z tohoto konektoru nejsou lokální worktree ani necommitované změny přístupné.

## Zdroje při přípravě
- ChatGPT před aktivací: `eee1f4c71628b00e12121ad0ab9f08e1fc255592`, ověřený implementační commit 289b `8bdad2b4cee9f79988471f3b6c0277b5811219ee`, CI [47133090731](https://github.com/Liborias/PDF-Blacksmith/actions/runs/47133090731) success. Aktivační commit obsahuje tento návrh; jeho přesné SHA a CI doplnit do HANDOFF po zápisu.
- Codex: `c69a5e2448681ff5d35dea12636e0ab086ce199a`, společný předek `d01753be63e0bed719245b559d0376f8b62731d8`. Ve srovnání před aktivací 75 unikátních commitů ChatGPT a 15 Codexu, 55 a 58 změněných souborů proti společnému předku. Codex HANDOFF na větvi Codexu: [aktuální předání](https://github.com/Liborias/PDF-Blacksmith/blob/c69a5e2448681ff5d35dea12636e0ab086ce199a/docs/pracovni/codex/HANDOFF.md).
- Poslední EXE Codexu z C1: [CI 47112451132](https://github.com/Liborias/PDF-Blacksmith/actions/runs/47112451132), success, zdroj d2465b6 / build 7a4531e; **není společné EXE s novým UI**. C2.1 na HEAD je podle předání dokončené a lokálně testované (Linux, Windows/Wine, PDF kontroly); pro tento HEAD není nalezen běh GitHub Actions. C2.2 je pouze navržený, nezahrnout nepublikované/rozpracované změny.

## Rozsah
- ChatGPT: všechny ověřené kroky od posledního EXE 275 a závislosti v aktuální větvi: dokumentové pravítko, pevná vodítka, skupiny, barvy, kontextový panel, globální stavy a související dokončené opravy. Čítač 13/8 po PASS 289b. Aktivace je korektura milníku, nezvyšuje čítač; nový milník vzniká až ověřením společného EXE.
- Codex: pracovní viditelnost/zámky, typografie C1.1–C1.9 (přeškrtnutí, indexy, kapitálky, posun účaří, šířka znaků, mezery slov, zarovnání do bloku, mezery odstavců, odsazení), dokončená oprava C2.1 (pořadí vykreslení při tažení). Zahrnout závislosti a všechny již dokončené změny z obou HEAD, ne pouze uvedené příklady.
- F1 zůstává pozastaveno; C2.2 není schválená součást tohoto návrhu. Vodítka jsou aktivována jen pro pracovní test, nikoliv produkční přijetí.

## Soubory změněné v obou větvích (potenciální kolize, ne potvrzené konflikty)
- `docs/pracovni/i18n/ui_catalog_FINAL_v6.0.csv`
- `docs/pracovni/i18n/ui_catalog_FINAL_v6.0.json`
- `engine.py`
- `ocr_windows.go`
- `reader_damage_windows.go`
- `runtime_windows.go`
- `ui_icon_atlas.go`
- `ui_text_test.go`
- `viewer_windows.go`
- `workspace_windows.go`
Zachovat obě funkce; neslučovat katalogy přepsáním jedné strany, ověřit sjednocenou množinu klíčů, paritu JSON/CSV a přesný počet testu. Zachovat atlas, bezpečný export, změny pracovního zobrazení, dispatcher, snímky revizí a náhledy tažení. Starý integrační patch Codexu byl připraven pro d01753b, není náhradou nové integrace.

## Navrhovaný postup po schválení
1. Ověřit aktuální SHA a lokální stav Codexu; pokud existuje novější rozpracovaná práce, připravit oddělený testovaný prefix a předložit změněný rozsah. Zaznamenat obnovitelný bod a vytvořit samostatnou větev `integration/exe-guides-c1-c2-1` z ověřeného HEAD ChatGPT; neprovádět reset/rebase/force push ani změny main či pracovních větví.
2. Integrovat ověřený HEAD Codexu se zachováním historie a vyřešit skutečné konflikty po funkcích. Zkontrolovat změny obou stran a zachování obou gate hodnot; zkontrolovat workflow spouštěcí podmínky, aby nevzniklo EXE před schválením a testy.
3. Na společném commitu provést Go Windows/Linux testy, regresní PDF kontroly (text, objekty, vrstvy, záložky, export), dostupné smoke testy UI, ověřit PDF export/tiskový rastr bez vodítek i pracovního skrytí. Praktické ověření nativního GUI ve Windows zatím není k dispozici; manuální kontrola 100/150/200 % DPI, duálního zobrazení, skupin, zámků, kontextu, Ctrl+tažení a PDF integrity zůstává podmínkou akceptace.
4. Po PASS sestavit Windows x64 EXE existujícím build.sh / review-build workflow výhradně z integračního SHA. Ověřit artefakt, SHA-256, BUILD_INFO, zdrojová SHA, zaznamenat do obou HANDOFF po koordinaci. Nezaměnit testovací sestavení s produkčním vydáním.

Žádné slučování ani sestavení se tímto dokumentem neprovádí. Před samotným zápisem integrace vyžádat schválení autora a ověřit dostupnost lokálního Git prostředí nebo bezpečného ekvivalentu pro zachování historie.
