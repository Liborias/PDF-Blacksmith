# Přesná geometrie pravítek – audit 263

Zdroj 4e2ab460e3cebd85c5ca48f50cce62354321361e, Codex HEAD 8ffdcf02bca2e4f0a0fcef0e0f3e1e2cc26e36b2. Navazuje na 248/249, nikoli nová implementace.

## Ověřeno staticky
- proof.py:123–156: page_box normalizuje pořadí hran a omezuje crop/trim/bleed na media; box_options používá stávající fallback pro trim/bleed. page_units používá /UserUnit a paritu /Rotate; box_size násobí jednotkou a pro čtvrtotáčky prohodí rozměry, minimum 1. describe vrací pouze sizes a output_intent, ne absolutní box ani plný úhel.
- engine.py:764–790: describe používá tento kontrakt i při reusable readeru; describe_edit může vrátit plný popis po změnách nebo jen changed_pages pro page-local operaci. Nová metadata nesmějí změnit starý sizes ani zneplatnit nezměněné stránky při partial odpovědi.
- viewer_windows.go:295–318,756–798,1447+: documentContent.sizes je zdrojový index; order mapuje zobrazované pořadí na zdrojové číslo (1-based), rotations jsou dodatečné úhly. pageDimensions prohodí již intrinsicky otočené rozměry jen podle draft rotace, fallback 595x842 není měřitelný důkaz. buildLayout a zoom používají lokální viewport, skutečné pageBounds při vykreslování.
- reader_render.py:112–159: stejný page_box/page_size, explicitní PDFium cropbox, ověření nativního bbox a původní rotace, dodatečná rotace do FPDF_RenderPageBitmap. Při neshodě fallback Ghostscript (engine.py). Nepředpokládat identitu rendererů bez fixture testu.
- text_document_windows.go:105+: textový model již kombinuje Rotation s draft rotací. text_geometry.go poskytuje normalizovaný převod v obou směrech. Nezasahovat do textové editace; Codex pracuje C1.
- comparison_windows.go:174–193: secondary reader má vlastní documentContent, box, scroll a viewport; přepíná tab a obnovuje stav. Nová metadata mají patřit obsahu dokumentu, nikoli globálnímu app poli.
- layout_ruler.go: existující model 249 má správné převody pro běžné jednotkové boxy, ale size předpokládá UserUnit=1. Je potřeba oddělit raw PDF souřadnice od fyzických bodů (72/in), plný úhel zdroje a draft úhel. Např. raw šířka 100 při UserUnit=2 znamená 200 fyzických bodů; screenToPDF má stále vracet raw souřadnice. Nepřepisovat textové převody.

## Navržené pořadí
264: pouze backend, additivní read-only metadata page_geometry v describe: pro každý zdrojový list skutečné boxy media/crop/trim/bleed, explicitní platný UserUnit, normalizovaná plná inherentní rotace. Využít existující page_box a stejný resolved basis jako render; prověřit inherited Rotate a boxy v reálných PDF fixtures, malformed/missing fields, finite a kladnost, bez vymyšlené geometrie. Pokud metadata nelze doložit, explicitně neznámé; legacy sizes a render beze změny. Test pikepdf fixtures s posunutými/negativními boxy, clipping/fallback, 0/90/180/270, UserUnit, děděním; porovnat před/po zdrojové bytes. Nevstupovat do textových modulů.
265+: Go přenos a lifecycle plných/partial odpovědí, immutable metadata v documentContent, validace proti sizes, reopen/save/order/rotation/undo/dual; samostatný raw/physical model a fixture testy, potom nativní strip layout, jednotky/labely a render. Teprve poté vodítka. Pravítka při neověřené geometrii skrýt nebo explicitně nedostupná, nikoli použít A4 fallback. Overview bez pravítek; nezávislé dual, kontinuální Y po stránkách, horizontální X aktivní strany. Bez změny PDF a bez SnapEngine.

## Stav ověření
Read-only statický audit; žádné nové runtime testy, změny kódu ani EXE. Některé původně odhadnuté názvy zdrojových souborů neexistují; skutečné moduly ověřeny výpisem Git tree. Děděná rotace, UserUnit a přesný soulad Ghostscript/PDFium potřebují fixture ověření, nelze tvrdit produkční přesnost. Codex/main nedotčeny.
