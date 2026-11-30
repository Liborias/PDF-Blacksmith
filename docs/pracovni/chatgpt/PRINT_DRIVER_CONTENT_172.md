# Krok 172 — A5/A6, 30. 11. 2026

## A5: odezva a životnost ovladače
- Původní jeden capability worker na modal mohl zadržet dotaz na jinou tiskárnu, po zavření modalů mohly zůstat blokující workery.
- Nyní nejvýše dva capability workery v celém procesu, nejvýše jeden pro shodný název fronty (case-insensitive). Novější jiná fronta může využít druhý slot. Po zaplnění se koalescuje jen poslední požadavek; UI timer zkusí vrácený slot bez dalšího vlákna. Staré generace se nezveřejní. Buffer pro dva výsledky i po zavření; worker nedrží HWND/DC/modal. Nejde o garantovaný timeout.
- Pokud se zablokují oba workery, nové dotazy čekají. Aliasy různých názvů mohou odkazovat na tentýž ovladač; nejde o garanci izolace driveru. Native API bez délky výstupní array nadále předpokládá korektní driver. Driver operace OpenPrinter/DocumentProperties/CreateDC, výměna DC i nativní property sheet stále mohou blokovat UI thread; přesun DC/session na worker by vyžadoval samostatný návrh životnosti, potvrzení/cancel a kontrolu ownership. Bez Windows ověření nelze označit tiskový dialog jako plně neblokující.
- Modelové testy 3 PASS na Linux Go 1.23.2, čtyři soubory shodné Git blob SHA. Testovat na Windows s offline frontou A, jinou dostupnou B, rychlým přepínáním, zavřením a znovuotevřením, chybou dotazu a pokročilými vlastnostmi. Žádné EXE.

## A6: tiskový obsah
- Staticky ověřena trasa print_page -> engine.inspect_document -> proof.screen_page -> stage_print_content -> Ghostscript -dPrinted=true. Obě cesty preview/spool používají view.PrintContent; žádná změna filtrovací logiky. Nepoužívá se původ anotace, ale její subtype. Upraven popisek na tisknutelné komentáře a poznámky a vysvětlení, že jde o vzhled, nikoli interaktivitu/platnost digitálního podpisu; zploštěný obsah nelze skrýt.
- Přidán tests/check_print_pixels.py: dvě syntetické stránky s explicitními AP červeného zděděného /Tx, zeleného /Square, modrého /Sig widgetu (pouze vzhled, nikoli reálný digitální podpis) a purpurové netisknutelné anotace, neviditelný /Link. Dvě stránky × čtyři kombinace × běžný/šifrovaný soubor (16 renderů), porovnání pixelů a SHA256 zdroje, skutečná screen_page funkce.
- Lokálně prokázán jen základní fixture/render: Ghostscript 10.05.1, dvě strany 720×480, 216 DPI, -dPrinted=true; vzorky na první straně (255,0,0), (0,255,0), (0,0,255), (255,255,255), na druhé (255,255,255), (0,255,0), (255,255,255), (255,255,255). PASS. Není to test filtrování ani šifrovaného PDF.
- Plný test nelze spustit: pikepdf není v obou lokálních interpretech, přímý git checkout blokuje DNS. Před finálním potvrzením spusť tests/check_print_content.py i tests/check_print_pixels.py v prostředí s projektovými závislostmi. Dále rozšířit skutečné testy XFA, neznámých FT, bez AP, rotace a podpisových dokumentů; stávající ochrana source bytes a rozpoznání XFA/unknown zatím jen staticky. Nezaměňovat rasterový výstup za podepsané/interaktivní PDF.
- Windows GUI, fyzický tisk a celý projektový typecheck neověřeny.

## Další etapa
173: B2/B3/B4 — vizuální sjednocení navigace a zoomu podle atlasu, tooltipy, výrazná hlavní akce, přesné DPI/strana statusy, CZ/EN katalog; nepřidávat nové funkční ovladače. Poté B1 synchronizace HTML a závěrečný audit/souhrnný build až po schválení. A5/A6 zůstávají v závěrečné testovací matici, neoznačovat za plně ověřené.
