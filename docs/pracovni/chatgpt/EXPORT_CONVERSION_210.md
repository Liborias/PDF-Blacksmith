# 210 — Audit exportních konverzí, 2026-12-01

## Stav a zdroje
HEAD e17f931d3a79badd46d130cc68664e4a92acdb30; CI 209 (46696190089) completed/success.
Zdroje: engine.py transform/guarded_export, export_presets.json, export_preflight.py.
Tento krok je audit a návrh ověřitelného kontraktu, nikoli povolení nových převodů.

| Cesta | Mechanismus | Explicitní include_notes |
|---|---|---|
| export | copy, subset, samostatná rotace | již omezeně podporováno |
| print | pdfwrite LeaveColorUnchanged | nepodporováno |
| press | pdfwrite CMYK/ICC | nepodporováno |
| digital-small/high | pdfwrite RGB | nepodporováno |
| PDF/X-1a,3,4 | CMYK, PDFX prefix, finish_pdfx | nepodporováno |
| flatten | pdfimage24, 300 dpi | nepodporováno |
| vlastní gray/k_cmyk/ICC/outline | pdfwrite + specifické kontroly | nepodporováno |
| vlastní rich_black | pikepdf convert_rich_black | nepodporováno; samostatný kandidát |
| decrypt/strukturální změny | pikepdf | nepodporováno mimo existující úzké cesty |

## Nálezy
- pdfwrite používá -dPreserveAnnots=false a -dPrinted=true mimo RGB. Nelze vydávat ztrátu editovatelné anotace nebo její zapečení do grafiky za zachování ani odstranění poznámky.
- transform ověřuje počet stran; pro K ověřuje separace a pro PDF/X volá finish_pdfx. Není zde obecný postflight formulářů, anotací, odkazů, záložek nebo příloh.
- guarded_export chrání zdroj a cíl a publikuje až po zpracování; nezaručuje atomický compare-and-replace existujícího cíle.
- export_preflight.decide_export je izolované rozhodování; výsledek validation_required není autorizace. Kontrolu je nutno provést nad skutečným privátním snapshotem a skutečnou cestou, nikoli názvem UI předvolby.
- Stávající legacy volající bez include_notes nejsou touto kontrolou nově omezeni. UI na rizika konverze upozorňuje; nelze slibovat, že chráněné struktury konverze vždy zachovají.

## Priorita následné implementace
211: explicitní preflight pro nejmenší cestu print/rewrite (celý nezměněný dokument, include_notes=false); blokovat podpisy i mimo AcroForm, šifrování, formuláře, odkazy, akce, přílohy, neznámé/ambivalentní anotace a složité katalogové struktury. Nezapínat UI ani produkční routu, dokud není skutečný postflight.
212: privátní filtrace před převodem, spouštění existující transform pouze z ověřeného vstupu; skutečný Ghostscript CI s fixture (poznámka s AP, více stran, různé rozměry); kontrola syntaxe, geometrie, pořadí, nulového počtu anotací, žádné zapečení poznámky (srovnání s referenčním převodem očištěného vstupu), zdroje/cíle. Negativní testy nesmí publikovat.
Další: teprve po ověření UI, CMYK/ICC, gray/K, PDF/X; include_notes=true pro pdfwrite až po samostatné validaci editovatelné anotace a vzhledu. Rich black zkoumat samostatně jako jiný typ převodu. Flatten je záměrně destruktivní a vyžaduje samostatný kontrakt. Žádné automatické rušení podpisů, žádný tichý fallback.

Omezení: tento audit nebyl vizuálním ani reálným Ghostscript testem. Formulářové F1 zůstává pozastaveno; zde jde jen o ochranu existujících polí. Korektury horní lišty a tisku zůstávají v plánu. Žádné EXE.
