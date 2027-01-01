# Předání Codexu · PDF Blacksmith

## 28. 12. 2026 · 320 · Ovládání dokumentu a sjednocení větví

**Od kroku 320 (28. 12. 2026)** pokračuj z aktuálního HEAD `chatgpt/ui-review`. Je to jediná výchozí větev pro oba agenty. Změny textu i vrstev z kroků 318 jsou již zahrnuté. Větve `chatgpt/layers-318`, `codex/ui-palette-v6` a `integration/exe-magnet` po sjednocení slouží jako referenční body. Starší pokyny o oddělených větvích použij pouze při novém souběžném vývoji. Před zápisem ověř HEAD a případné novější změny druhého agenta. Bez nového souhlasu autora nesestavuj EXE ani neměň BUILD_REQUEST.

- Společný základ 319, poslední ověřené EXE `73f3db102324`. [Změny kroku 320](https://github.com/Liborias/PDF-Blacksmith/commit/3831b5e134fb8d87cfce71b7c282d8a486f68fe3). Původní špičky před sjednocením pro dohledání historie — chatgpt/ui-review `608efac80f54`, chatgpt/layers-318 `7f228a0bbc52`, integration/exe-magnet `68c2fbc072ce`, codex/ui-palette-v6 `d14982a9d6f2`. Bez zásahu do main, záloh nebo historie.
- Panel Text používá pro kurzor šipky, kreslení a kliknutí stejnou oblast krokování podle DPI. Nad editovatelnou částí pole zůstává textový kurzor. Panel Vrstvy při změně výběru a otevření ukáže vybraný objekt, skupinu nebo text, u vícenásobného výběru upřednostní nově přidaný řádek. Viditelný řádek svisle neposouvá.
- Mezerník a tažení levým tlačítkem posouvají dokument napříč nástroji i při zaměření podřízeného ovládacího prvku. Nad dokumentem při psaní se obyčejná mezera předá po uvolnění nebo před další klávesou, při tažení se nevloží.
- Ověření — lokálně go test ./... a kompilace testů Windows amd64. Na Windows uspělo [80 testů včetně všech tří nových kontrol](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52353701416) i [integrace exportu a tisku PDF](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52353701417).
- Čítač 1/8, F1 pozastaveno. Krok uzavřen bez nového EXE. V novém chatu vyčkej na zadání autora. Při příštím povoleném sestavení ručně zkontroluj kurzor šipek při různém DPI, výběr skupiny mimo výřez dlouhého seznamu, posun nad editovaným textem i ve dvojím zobrazení a běžné psaní mezer. Zachovej dříve popsané omezení prokládané zadní výplně (318).


## 28. 12. 2026 · 319 · Společné kontrolní EXE Windows x64

Autor výslovně schválil společné sestavení po krocích 317 a dvou nezávislých krocích 318. Obnovitelný bod backup/before-joint-319-f00383d2. Integrační commit [73f3db102324](https://github.com/Liborias/PDF-Blacksmith/commit/73f3db1023249705080b1c29f9f45a9362266ee3) na integration/exe-magnet má rodiče chatgpt/ui-review 7be44ece3fce655d1ea0527f693f94ec0a6a0129 (317, 318 text), chatgpt/layers-318 7f228a0bbc5220387a92446f0f65a77e189f3ef1 (318 vrstvy) a předchozí integraci f00383d25ad6dcae3e7ecee914fd01b5efa7cacd. Společný základ vývojových větví 501dd9b41883c8abf866080ac66763162f2b7362. Od něj na straně textu 8 souborů kódu a testů, na straně vrstev 12. Společný byl pouze HANDOFF, zachovány oba zápisy. Codex d14982a9d6f27b772bde5df316a90334acab8a72 je předkem UI a současně merge-base s Codexem. Main 7ae12e11fc671ab9ffc14639d8effefb2eaab695 rovněž zahrnutý. Zahrnuty zveřejněné změny z repozitáře, případná neodeslaná práce na počítači autora není dostupná. Bez veřejného vydání. Pracovní větve zůstávají samostatné, při pokračování zachovat obě části společného milníku.
- [Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52275120568) 77 testů včetně TestGroupShortcutCaptionChildren, TestInlineCatalogColumnGap a TestInlineCatalogQuestionMark. [PDF](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52275120485) 172 testů. Lokálně prošly test_inline_subset, check_text_groups, check_objects a check_reader_layers. Na kopii ceníku SCHELL dvě varianty XERIS a Závod 2. Ověřen přesun v pořadí a shoda rastru 2× před seskupením, s podskupinou a po jejím rozpuštění, všech 16 stran a syntaxe PDF.
- [Sestavení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52275120509) a [artefakt](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52275120509/artifacts/18041636865). PDFBlacksmith-review-73f3db102324.exe, 77 941 248 B, SHA-256 46283134d88b3938dca7a8f44edb26623aef7755d10e82f85a2900633c514171. Kontrola archivu, zdrojového commitu, PE x64 a shody 13 modulů včetně oprav obou větví.
- Úspěšně ověřen zabalený runtime na Windows včetně 172 testů PDF, skupin, rozdělení přes systémový dialog a všech tří převodů separací v EXE. Ručně ověřit na PC autora otazník v Myriad Web Pro Bold a jeho výběr po uložení, odsazení a plynulost editace, Ctrl+výběr v panelu Vrstvy, Ctrl+G/U, pořadí a Undo/Redo. Omezení prokládané zadní výplně viz 318 vrstvy. Čítač 0/8, F1 pozastaveno.

## 27. 12. 2026 · 316 · Prokládané výplně a kontrolní EXE

Autor schválil dořešení překryvů a následné sestavení. UI [6f2d5e19829f](https://github.com/Liborias/PDF-Blacksmith/commit/6f2d5e19829f76f24ee6307548c886ad1725c887) zahrnuje Codex d14982a9d6f27b772bde5df316a90334acab8a72. Sestavení z integration/exe-magnet [f75bdc3c52cf](https://github.com/Liborias/PDF-Blacksmith/commit/f75bdc3c52cfa14eadbc62cda873d79533958312) se zachováním obou historií, bez vydání a bez zásahu do main či větve Codexu.

- U smíšené skupiny s titulkem, kde výběr začíná cestami a mezi nimi a další grafikou je samostatná kresba, zůstává spodní část na původní straně této kresby. Dvojice PDF Form je propojena přes PBBackingForm. Čtení objektů a panel Vrstvy ukazují jednu skupinu. Přesun, skrytí, duplikace, smazání a rozeskupení respektují obě části. Není to obecné řešení libovolného počtu střídajících se vrstev. Další transformace, schránku a přesuny v pořadí vrstev u těchto propojených částí ještě samostatně prověřit.
- SCHELL 16 stran, kopie zpracované místně. Strana 1 XERIS (26 nebo 29 nebo obě výplně + 35, 42 a 583) a strana 2 Závod 2 (95 + 214 a 225). Ve všech 4 případech rastrová shoda při 1×, 2×, 3× před seskupením, po něm i po rozeskupení. Přesun (+5, −8) pt, uložení, otevření a rozeskupení s vizuální shodou přesunuté verze 2×. Prošly check_text_groups.py s Liberation, check_objects.py a check_reader_layers.py. Nový test ověřuje i polohu samostatné prostřední výplně, skrytí, smazání a výběr po rozeskupení. Ceník není v repozitáři.
- [Kontrola Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52155216896) 70 úspěšných testů včetně podtestu MultipartCaption. [Sestavení a kontrola EXE](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52155216898) úspěšné, 172 testů PDF, skupiny, rozdělení i všechny tři separace v balíčku. [Artefakt](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52155216898/artifacts/17994581572) PDFBlacksmith-review-f75bdc3c52cf.exe, 77 910 016 B, SHA-256 4bf0f7026fd24fc1899739fbfa5029ea2850ad1511264f52fbf48653542f90e3. Ověřen ZIP, EXE, zdrojový commit a 13 modulů. Čítač 0/8. Další krok je ruční kontrola obou výběrů a Undo/Redo autorem ve Windows.


## 27. 12. 2026 · 313 · Stabilní úpravy odstavce a společné pracovní EXE

Autor po předání c5643f5e20f6 výslovně schválil opravu i následné sestavení všech vývojových větví. UI [35f23f69daeb](https://github.com/Liborias/PDF-Blacksmith/commit/35f23f69daeb49a818670857f8d0a8e0eb50d9d1) včetně 95de7aa67777, 919e949f13d0 a 49bc9e3389d7. Codex d14982a9d6f27b772bde5df316a90334acab8a72 je předek UI. Main i feature/icc-gray-k-separations rovněž zahrnuty. Staré sestavovací, záložní a distribuční větve nejsou samostatné produktové zdroje. Funkční změny historické integration/exe-adaptive-grid jsou již v základu podle předání k separacím a kontrole zdrojů, starší varianty tiskového dialogu ani workflow nepřenášet přes nové verze. Nezapsané změny na počítači autora nejsou přístupné.
- Po umístění kurzoru do existujícího textu připravit aktuální atributy písma. Pro odsazení, řádkování, šířku rámce a procentní šířku znaků zachovat PDF běhy včetně řezů a souřadnic UTF-16. Změnu šířky znaků číst z příslušných rozsahů bez přebírání náhradního písma. Při čekání na nový náhled držet předchozí obraz ve stejném výřezu, odmítat zastaralé výsledky. Platné desetinné odsazení lze vidět před opuštěním pole, k zápisu slouží původní mechanismus. Doplněno rozložení natočených řádků a dokončení čekající změny před potvrzením.
- Lokálně prošly go test, kompilace testů Windows x64, tests/check_text.py včetně 12 pixelových porovnání náhledu s otevřením uloženého PDF (více řádků, vložené Liberation Sans, 0° a 90°). [Windows UI](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52119062716) 69 úspěšných testů včetně kontroly přechodných snímků a výběru. První běh odhalil chybějící kontext okna ve dvou testech skupin z 311 a 312, opraveno. Myriad Web Pro nebyl k dispozici. Ruční plynulost, kliknutí po úpravách, navazující psaní, výběr, Undo/Redo, vysoké DPI, ovládání vrstev a vodítek zbývají na PC autora.
- Záloha backup/before-metrics-313-0e5b9515. Pro zachování automatické kontroly balíčku na Windows znovu použita podporovaná integration/exe-magnet se zachováním obou historií, předchozí HEAD 0e5b95158b8f22d9c5affe5f2e11fb0d5c04ef94. [Integrační commit](https://github.com/Liborias/PDF-Blacksmith/commit/0a2bde7bfb6824805c8564f5e34095b68ea3f4c7) 0a2bde7bfb6824805c8564f5e34095b68ea3f4c7 se proti zdrojům UI liší jen v BUILD_REQUEST.txt. Obsahuje 304–313. Bez veřejného vydání a bez přepisu main či pracovní větve Codexu. F1 pozastaveno.

- První sestavení 9023591155ab nepoužívat. Kontrola odhalila zastaralé očekávání v check_text_groups.py z doby před krokem 307. V 35f23f69daeb test požaduje seskupení nesousedících textů, zachování samostatné kresby i shodného obrazu po rozpuštění a odmítnutí přesunu přes uzamčenou kresbu. Místně prošly check_text_groups.py i check_objects.py.
- [Windows x64, běh 52119573810](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52119573810), [artefakt](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52119573810/artifacts/17979623273). PDFBlacksmith-review-0a2bde7bfb68.exe, 77 907 456 B, SHA-256 370b5209c2f07d734e9e03b5ae1209c32167204ebd196bc3e3a49bfe99c27b0d. Ověřen archiv, kontrolní součet EXE, zdrojový commit a shoda 11 zabalených modulů včetně layer_move.py.
- Úspěšná kontrola finálního balíčku na Windows včetně 172 testů PDF v přibaleném prostředí, rozdělení přes systémový dialog a všech tří separací přímo v EXE (gray, rich_black, k_cmyk). Čítač 0/8. Další krok je ruční kontrola autorem na vlastním dokumentu, bez dalšího sestavení do dohody.

## 27. 12. 2026 · 303 · Mimořádné kontrolní EXE Windows x64

Autor výslovně schválil kontrolní sestavení po jednom kroku kvůli vizuální kontrole přesunu a Magnetu. Záloha backup/before-drag-303-d14982a9. UI e523f0068703546b8386b1a296c0c5306eddd333 je o dva commity před Codexem d14982a9d6f27b772bde5df316a90334acab8a72, který je společným předkem. Žádné konflikty ani otevřený PR. Všech 14 souborů Go kroku 303 se shodovalo s místní kopií. Nezapsané změny na PC autora nelze ověřit. Sestavovací commit a367c18ca105d2bc0c219198ffc6be5a065c73f6 na integration/exe-magnet se proti UI liší pouze požadavkem na sestavení.
[Balíček](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52079517718/artifacts/17963737069) obsahuje PDFBlacksmith-review-a367c18ca105.exe, 77 811 712 B, SHA-256 fb800f929dce8f29fa0881cf540fe34ae554928dc9178f8cdbd9da47688eb1eb. Stažený ZIP i EXE ověřeny včetně zdrojového SHA a architektury. [Windows 54/54](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52079517783), [PDF 172/172](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52079517759), [kontrola balíčku na Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52079517718) úspěšná včetně vložených modulů, 172 testů PDF, integrity originálů, skupin, tisku, rozdělení a tří režimů separací. Bez veřejného vydání. Čítač 0/8, F1 pozastaveno.

### Další krok
Ruční zkouška v tomto EXE na původním dokumentu se snímkem budovy. Při pohybu sleduje kurzor obrys, po 65 ms klidu se vyžádá plný náhled. Ověřit plynulost a případné zbytky náhledu s Magnetem i bez něj, dočasnou mřížku při různém zoomu a barevná vodítka po puštění nebo Esc. Zkontrolovat rozbalení v nabídce Zobrazení a zavření nabídky ikony bez výběru. Skutečná plynulost na PC autora zatím neověřena.

## 26. 12. 2026 · 302.1 · Ověřené společné EXE a sjednocení větví

Na žádost autora sjednotit chatgpt/ui-review a codex/ui-palette-v6 po úspěšných kontrolách na tomto společném stavu. Zálohy backup/pre-sync-33b4138f8624, backup/pre-sync-40a1b3e77c30 a backup/before-magnet-aff4d633. Main zůstává samostatný. Při dalším převzetí porovnat aktuální HEAD, místní nezapsané změny nejsou ze vzdáleného GitHubu vidět. Starší integrační větve nejsou výchozím bodem další práce. Předchozí pokyny pro oddělení rolí a schvalování dalších integrací platí.
- UI 33b4138f86242844d7093407a92cdfa19711390d, Codex 40a1b3e77c30d9a11f0000268492f342dee4b4eb, společná základna EXE aff4d633c4805be445bcd96eb22e7da9b2a8373b, integrační commit 01306f1e6d1239a56622e08098dc1f96b02098d6, sestavení 4f878d2ddd97922c297fb127652508a6f8fa2909 na integration/exe-magnet. Oproti sestavení se při sjednocení mění pouze dokumentace.
- 299.1 hledání a historie písma, 300.1–2 zoom 30–3200 % a posun, 301.1–4 včetně 301.3a Magnet, C5 zachováno. V canvas_move_windows.go zachována kresba přichycení a transformace včetně zkosení, reader_snap_windows.go vynechává zkosení, inline_snap_windows_test.go ověřuje handle i skew. main_windows.go obslouží ukončení kurzoru náhledu, výběru písma i posunu. Zachována oprava 297.14. Lokální Go a překlad testů Windows po opravě názvu úchytu v testu a doplnění aktuálního katalogu do místní kopie prošly, stejně tak check_objects.py a check_reader_layers.py.
- [Windows 51/51](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51987118136), [172 testů PDF a C5](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51987118188), [sestavení a kontrola EXE](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51987429589) úspěšné. Ve Windows ověřeny vložené moduly, 172 testů PDF, objekty, skupiny, vrstvy, tisk a integrita originálů, rozdělení a tři režimy separací.
- [Pracovní ZIP](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51987429589/artifacts/17926993639), PDFBlacksmith-review-4f878d2ddd97.exe, 77 799 424 B, SHA-256 bcb9c9dc5bb52abecd8bb73235cce11333c3b682f6cd6d4d04a70f3411353d15. Ověřen i stažený ZIP a EXE. Bez veřejného vydání. Čítače 0/8, F1 pozastaveno.

### Další krok
Ruční ověření v novém EXE. Vyhledat písmo, napsat nový text mimo původní objekt a přepnout nástroj. Při vysokém zoomu vyzkoušet posun, přichycení a Ctrl+Z včetně duálu. Dřívější jednorázové zablokování editace se po restartu neopakovalo, příčina nepotvrzena.

## 23. prosince 2026 · Společné pracovní EXE Windows x64 · Výstup do PDF 295 a dlaň 296

Schválená integrace je dokončena. Úkoly 295 a 296 jsou uzavřené. [Stáhnout ZIP](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51364727761/artifacts/17675464869) s `PDFBlacksmith-review-0140fcbea6b2.exe` do 22. 1. 2027 v 16:10 SEČ. [Sestavení a kontrola ve Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51364727761). Jde o pracovní verzi pro autora. Veřejné vydání neproběhlo.

| Soubor | SHA-256 |
| --- | --- |
| EXE | `3c490d52690bc55cb39694fe50f3d5bfe6293f84cebbc23ae5b9c08422e98bc4` |
| ZIP podle GitHubu | `69c2b5737a4e34091faa1ee539102c81681bc2d8f6a089ff49f3a73782c168a0` |

| Zdroj | Commit |
| --- | --- |
| ChatGPT · chatgpt/ui-review | [`1e78e5e0b4769f648aab219fded7ea21f12c0316`](https://github.com/Liborias/PDF-Blacksmith/commit/1e78e5e0b4769f648aab219fded7ea21f12c0316) |
| Codex · codex/ui-palette-v6 | [`40a1b3e77c30d9a11f0000268492f342dee4b4eb`](https://github.com/Liborias/PDF-Blacksmith/commit/40a1b3e77c30d9a11f0000268492f342dee4b4eb) |
| Předchozí společný stav · backup/pdf-output-2026-12-23 | [`937ace9cd685071cf62b420839690ed4e96c082b`](https://github.com/Liborias/PDF-Blacksmith/commit/937ace9cd685071cf62b420839690ed4e96c082b) |
| Převzetí Codexu do předchozího společného stavu | [`d090315533af3ca79d9c562d8bddd633a975fb63`](https://github.com/Liborias/PDF-Blacksmith/commit/d090315533af3ca79d9c562d8bddd633a975fb63) |
| Společná integrace · integration/exe-pdf-output | [`d8828d3570722335677c7a7cfe1d2ca87b9f529b`](https://github.com/Liborias/PDF-Blacksmith/commit/d8828d3570722335677c7a7cfe1d2ca87b9f529b) |
| Zdroj sestavení Windows x64 | [`0140fcbea6b203bcbe633fd0632eb0454d017b60`](https://github.com/Liborias/PDF-Blacksmith/commit/0140fcbea6b203bcbe633fd0632eb0454d017b60) |

UI od `28bf10f` po `4af9e37` zahrnuje společný panel **Výstup a konverze** pro Export, Uložit jako, Separace a Tisk do PDF, ochranu zdroje a cíle, ukládání tiskových listů včetně průběhu a storna i schválenou dlaň v atlasu a na horní liště. Codex od `3467800` po `f4f4511` přidal převody DeviceN pro vektory a maskované obrázky a sestavení tiskových listů C5 podle plánu v1. Obě zdrojové revize v tabulce zahrnují i předání.

Společný předek pracovních větví je `5bfa563a42ec6340253be85bccd13ce04aa69464`. Od posledních převzatých revizí se u UI změnilo 90 souborů a u Codexu 16. Výsledná revize se od předchozí společné verze liší ve 102 souborech. Obě historie jsou součástí společné větve. Při spojení zůstaly zachovány geometrie stránek, kontrola TAC, import názvů při dělení, hlášení průběhu a kontrola převáděné kopie. Katalogy JSON a CSV se shodují ve všech 1 354 klíčích a jejich českých a anglických překladech. Ověřená pracovní kopie a společný commit mají shodný strom `a3247df597ed77954647d3d3433b55ae5b19e93d`.

### Ověření společné verze

- [Testy Win32 a PDF](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51364091371/job/158691633221) prošly včetně dlaně, panelů, náhledu a zápisu přes společné jádro C5 a 172/172 testů PDF bez přeskočení. Uložení dvou listů A3 v rozložení 4 + 1 prošlo v odstínech šedi i bez převodu barev při zachování originálu a pracovní kopie. Výběr cíle a potvrzení v této zkoušce byly simulované.
- Lokálně prošlo 538 testů a podtestů Go, `go vet`, vybrané testy s `-race`, kompilace testů Windows x64, 172/172 zkoušek PDF a šest zkoušek kontrolních skriptů. U patnácti výstupů se pro stejný převod shodovaly profily ICC a desky při 150 dpi. Bez převodu se porovnávaly tři cesty, v každém ze tří převodů všechny čtyři. U referenčního výstupu prošly kontroly polohy, ořezu a tisku pouze na desce K na obou listech. Ghostscript ohlásil náhradu nevložené Helvetiky vzorku. SHA-256 původního PDF zůstal `28bc1766bc7aa4b6d01d2851cdbcf4f16f736caf54e4ab9678bf7de6d9ebc281`.
- [Ověření dodaného EXE](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51364727761/job/158695014383) zahrnulo kontrolu SHA-256, původu souboru, licence, rozbalení a shody vestavěných modulů včetně `print_pdf_plan.py` a `print_pdf_stage.py`, 172/172 testů s přibaleným prostředím, objekty, stránky, záložky, vrstvy a tisk. Přímo ve spuštěném EXE prošel výběr složky, rozdělení PDF a všechny tři převody ze Separací na syntetickém PDF o 16 stranách včetně otevření výsledku a ochrany originálu.

Po ověření společného EXE je čítač u obou týmů **0/8** (před sestavením ChatGPT 22/8 a Codex 3/8). Další sestavení až po nejméně osmi dokončených funkčních krocích a na konci uceleného úkolu. Integrace se nepromítla do kódu pracovních větví ani do `main`. Pro další společné EXE vycházet z tohoto milníku. Samotné UI na `chatgpt/ui-review` nadále postrádá jádro C5. F1 zůstává pozastaveno.

### Návrh dalšího kroku · uživatelské ověření

V dodaném EXE ověřit na původním katalogu převod do K a shodu uložených listů s náhledem. Ve Windows zkusit dlaň při zvětšení. Ruční průchod dialogy a tisk na fyzické tiskárně zůstávají neověřené. K úkolu 295 nejsou plánovány další funkční kroky. Případnou konkrétní závadu řešit samostatně podle výsledku.

## 22. prosince 2026 · C5 · Tiskové listy PDF podle plánu v1

[Implementace f4f45110c9c7aaed3b4c98f537c923efaeda57e9](https://github.com/Liborias/PDF-Blacksmith/commit/f4f45110c9c7aaed3b4c98f537c923efaeda57e9) ve větvi `codex/ui-palette-v6` navazuje na `bd3b9ec0ce6073aed9828b35c72b06c71f9e1421`. Rozhraní odpovídá [zadání C5 a větvi UI 197b77d](https://github.com/Liborias/PDF-Blacksmith/blob/197b77d735d1854ce308dde0ccd359686fd51c81/docs/pracovni/chatgpt/C5_PRINT_PDF_V1.md). Čítač Codexu je **3/8** od [společného sestavení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49360264286). Testy, opravy a předání patří k jedinému kroku.

### Volání z Win32

1. Úspěšné `print_page` vrací vedle původního obrazu celé číslo `view.print_plan_version = 1`. Zachovat kontrolu všech obsazených buněk v UI.
2. Pro `export_target_probe` poslat `input` s pracovní verzí, `replace_document` s originálem (případně stejnou cestu jako `input`) a `output` s cílovou cestou PDF. Při `status = "ok"` uchovat celé objekty `view.export_sources` a `view.export_target` jako nezměněný JSON. Souhlas s přepsáním existujícího cíle zajišťuje volající.
3. `finishPrintPDFProbe` už připravuje správný požadavek. Do standardního vstupu `python engine.py --export-progress` poslat jeden JSON objekt s `action = "print_pdf"`, týmiž cestami, `export_sources`, `export_target` a s `print_plan` jako objektem [podle vzoru](../../../testdata/print_pdf_v1/request.json). Jen u schváleného přepsání přidat `overwrite = true`. Případné `pdf_password` patří výhradně do vnější obálky. Aplikace používá přibalený Ghostscript. Testy předávají cestu v `ghostscript`. Volby převodu, formulářů i poznámek jsou jen v plánu.
4. Výstup na stdout má tvar `{"status":"ok","message":"…"}` nebo `{"status":"error","message":"…"}`. Verze odlišná od 1, neplatná geometrie, změněné vstupy, nesouhlas cíle, nepovolený převod, chyba desek i storno končí chybou bez náhradního exportu. Průběh na stderr má původní formát `export-progress {"stage":"verify","done":2,"total":2}`. Pro bezpečné zrušení za běhu lze do vnější obálky přidat `cancel_file` s dosud neexistující cestou a při zrušení tam vytvořit soubor. Engine jeho existenci ověřuje při hlášení průběhu a před zveřejněním. Volající značku po odpovědi uklidí. Při přímém volání `engine.dispatch` lze vrátit `False` z obsluhy průběhu. Násilné ukončení procesu nezaručuje úklid.

### Provedení a omezení

- `print_pdf_plan.py` hlídá strukturu, typy, SHA-256 zdroje spolu s `print_pdf_stage.py`, použitelné volby převodu, čísla stran, rozložení 1/2/4/6/9/16, CropBox, UserUnit, obdélníky, rotace a rohy po transformaci. Dodržuje pořadí uživatele i neúplný poslední list. Jeden plán může mít až 20 000 obsazených buněk bez opakovaných zdrojových čísel. Rozměr papíru je 3 až 14 400 bodů na osu, limit kontroly separací je 80 milionů pixelů na list.
- `proof.py` sdílí pravidla pro pole a poznámky. `print_pdf_stage.py` v každé obsazené buňce izoluje kresbu jako Form XObject, ořezává na listu a jednou aplikuje matici na původní souřadnice. Vkládá tisknutelný vzhled anotací podle příznaku Print. Tisková kopie je statická, bez živých polí, odkazových akcí a podpisů. Zdroj zůstává interaktivní. Dokumenty s podpisem, XFA, nedostatečným oprávněním k tisku ve vysoké kvalitě nebo kopírování a nespolehlivé či chybějící tiskové vzhledy se odmítají. Engine nespouští PDF JavaScript. U textových polí přebírá připravený vzhled z PDF. Shodu nakresleného textu s uloženou hodnotou pole neumí prokázat.
- `engine.py` a `export_target_protocol.py` zapojují novou akci do `guarded_export` s kontrolou originálu, pracovní kopie, cíle a soukromého výsledku. Pro nový soubor zůstává ochrana proti přepsání. Pro existující cíl zůstává po poslední kontrole malé časové okno před `os.replace`, protože kontrola shody a nahrazení souboru jsou dvě samostatné operace.
- `unchanged` skládá nové listy bez převodu. `rich_black`, `gray` a `k_cmyk` volají nad sestavenými listy společný `transform`. Oba režimy K procházejí `verify_k_output`. Vlastní Gray ICC se ověřuje na načtených bajtech před předáním Ghostscriptu. Před zveřejněním se kontroluje syntaxe, geometrie, počet listů a profily. Rastrová oprava pouze dotčených listů je možná jen při `gray` s `allow_raster = true` a platným `repair_dpi`.
- `package_runtime.py` přibaluje oba nové moduly. `.github/workflows/export-pdf-tests.yml` spouští `tests/check_print_pdf.py`. Vstupy `testdata/print_pdf_v1/{.gitattributes,source.pdf,request.json}` jsou přesnými kopiemi z UI. Změny nezasahují do Go, F1, jiné pracovní větve, společné integrace ani sestavení pracovního EXE.

### Důkazy a reprodukce

[Windows CI](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51157713172) potvrdilo kompilaci Windows x64, kontroly Go a [162/162 PDF testů bez přeskočení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51157713172/job/157994517158) s Ghostscriptem 10.08.0 a pikepdf 10.18.2. Na Linuxu prošly testy Go 1.26.12, kontrolní kompilace testů Windows x64, 162/162 PDF testů bez přeskočení (144 dosavadních a 18 nových), oba dřívější testy tiskového obsahu včetně šifrovaného PDF. Kontrolní balení v dočasné kopii ověřilo CRC a shodu modulů v `runtime.zip` i jejich import. Pro místní běh sloužily Python 3.12.14, pikepdf 10.18.2, Pillow 13.0.0, pypdfium2 5.13.0 a Ghostscript 10.05.1.

Příkazy z kořene větve Codexu předpokládají Python s knihovnami projektu, Ghostscript v PATH, proměnnou `BLACKSMITH_TEST_GS` s absolutní cestou ke konzolovému Ghostscriptu a vedlejší kopii `../ui-295` na výše uvedeném SHA. Pro kontroly vzhledu se navíc používá PyMuPDF 1.26.6. Složka pro výsledek má být nová.

```sh
go test ./...
python tests/check_print_content.py
python tests/check_print_pixels.py "$BLACKSMITH_TEST_GS"
python -c "import sys,unittest; sys.path.insert(0,'tests'); unittest.main(module=None)" check_export_inventory check_export_note_filter check_export_preflight check_export_copy_stage check_export_target_guard check_export_target_protocol check_export_target_probe check_export_probe_engine check_export_transaction check_export_print_stage check_export_rgb_stage test_color_conversion check_export_k_quality check_proof_tac check_print_pdf
python tests/check_print_pdf.py --reference ../ui-295/testdata/print_pdf_v1 --output-dir ../c5-tmp/verified
python ../ui-295/testdata/print_pdf_v1/check_output.py ../c5-tmp/verified/print.pdf
python ../ui-295/testdata/print_pdf_v1/check_plates.py ../c5-tmp/verified/print.pdf --gs "$BLACKSMITH_TEST_GS"
sha256sum ../ui-295/testdata/print_pdf_v1/source.pdf ../c5-tmp/verified/print.pdf
```

**Skutečný průchod enginem.** Samostatné procesy pro sondu a `print_pdf`, schválení ze sondy a původní JSON daly dva listy A3 na šířku, rozložení 4 + 1, pouze K při 150 dpi na obou listech. Oba externí skripty uspěly nad stejným výsledkem. Pikepdf ověřil vložený profil Gray Gamma 2.2 včetně křivky a vektory bez rastrových obrázků. PDFium přečetlo číslice 1 až 5. Náhledy z Poppleru potvrdily pozice, otočení, trojúhelník pole, skrytou poznámku i prázdné koncové buňky. Ghostscript hlásil náhradu nevloženého písma Helvetica.

- SHA-256 vstupu před a po běhu je `28bc1766bc7aa4b6d01d2851cdbcf4f16f736caf54e4ab9678bf7de6d9ebc281`. JSON má `b517760759ff54cbd86765e7a3f2c4d13fe74c651ac6d9fa5b59a16226160ac6`. Výsledek `print.pdf` má `1d023fb34e975a07ac7fbfe019f3f2ab08cca4404b35e529b96a866e7fabe719`. Otisk se při opakování může lišit kvůli časovým údajům v PDF a profilu.
- Další skutečný běh se stejnou geometrií a změnou `conversion.mode = "k_cmyk"`, `conversion.k_profile = "fogra51"` vložil skutečný profil PSO Coated v3 z ověřené mezipaměti a prošel oběma kontrolami. Jeho výstup má `6c341b8d320f5fe5590d2d3f325ef5438555113ab4d51d16ed76004d8708ba53`. V automatickém testu bez přístupu k ECI slouží jako náhrada stahování skutečný místní CMYK profil Ghostscriptu.

**Syntetické zkoušky kontrolních skriptů.** `python ../ui-295/testdata/print_pdf_v1/test_output.py -v` prošel 2/2 a `python ../ui-295/testdata/print_pdf_v1/test_plates.py -v` 4/4. Samostatná regrese rastrové opravy simuluje první nález nepovolené desky a provádí skutečnou opravu a novou kontrolu.

**Převzetí UI.** Po samostatném schválení kroku 295.25 zachovat obě implementace v `engine.py` a `proof.py` včetně geometrie, převodů, DeviceN, průběhu i protokolu. Sjednotit seznamy modulů a testů v balení a workflow. V `runtime_windows.go` zachovat typy UI pro plán a verzi, doplnit oba moduly do kontroly `runtimeReady`. Zapojení tlačítka, ruční průchod dialogem a zkouška systémové tiskárny patří do navazující práce UI. Společná integrace a pracovní EXE vyžadují zvláštní schválení.

## 14. prosince 2026 · Předání pro ChatGPT ke společnému výstupu do PDF

Autor požaduje společné volby a převodní engine Separací také v Exportu a Uložit jako při výstupu do PDF. Do Tisku přibude aplikační cíl **Tisk do PDF (PDF Blacksmith)**. Doporučený první krok na `chatgpt/ui-review` je inventura nastavení a návrh společného napojení podle aktualizovaného plánu. Rozvoj společného jádra spadá pod Codex C5. [Rozsah a zkoušky](../CODEX_IMPLEMENTACNI_PLAN_v6.0.md#společný-převod-při-výstupu-do-pdf-14-12-2026)

## 15. prosince 2026 · Obrázky DeviceN s maskou průhlednosti při převodu na K

Oba režimy K převádějí obrazové vzorky DeviceN s lineární vzorkovanou alternativou DeviceGray, kterou vytváří Ghostscript. Převod pracuje s hloubkou 1, 2, 4 nebo 8 bitů na složku a s převodem vzorků podle pole Decode. Výsledný obrázek má původní rozměry a samostatná maska si ponechá data i odkaz. Z vícesložkového barevného klíče vzniká jednobitová maska podle původních vzorků. Předmíchaná maska Matte a vložená alfa vyžadují zvláštní zpracování. [Implementace](https://github.com/Liborias/PDF-Blacksmith/commit/34abc4beaaa9e8dfbecedd7b628b0419c1f595c5)

Regresní zkoušky ověřily hodnoty šedých vzorků, zarovnání řádků na celé bajty a polaritu masky u barevného klíče. U snímku se samostatnou maskou prošly oba režimy K se shodnými tóny, stejnými hodnotami průhlednosti a jedinou deskou K. Na Windows prošla kompilace a všech 144 PDF testů s Ghostscriptem 10.08.0. Na Linuxu prošly Go testy, ověřovací kompilace Windows x64, 144 PDF testů ve větvi Codexu a 151 v ověřovací kopii společného stavu. Ve Wine s baleným Ghostscriptem prošlo 29 testů převodů, separací a TAC. [Testy na Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49369112341)

V obou režimech prošlo také sestavené šestnáctistránkové PDF s dodanými stranami a jednou zkušební stranou s maskovaným obrázkem DeviceN. Ověřena je syntaxe, jediná deska K na všech stranách, shodné vzorky masky a kontrolní součet zdroje. Explicitní režim měl vložený FOGRA51. Celý původní katalog zbývá ověřit.

Čítač dalšího společného sestavení je **2/8** od [posledního ověřeného EXE](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49360264286).

## 14. prosince 2026 · Vektorové přímé barvy DeviceN při převodu na K

Ghostscript 10.08.0 po převodu na šedou v ověřeném případě ponechal vektorům dvě přímé barvy v prostoru DeviceN. PDF Blacksmith nyní vyhodnotí lineární vzorkovanou transformační funkci s alternativním DeviceGray, kterou vytvořil Ghostscript. Použije její šedou hodnotu pro vektorovou výplň či tah a zachová grafické příkazy a stav. Oba režimy K procházejí dosavadní kontrolou separací před zveřejněním souboru. [Implementace](https://github.com/Liborias/PDF-Blacksmith/commit/62f5f961a50c6f6dac589c7daea6557d48cacee9) · [Barevné převody pdfwrite](https://ghostscript.readthedocs.io/en/gs10.08.0/VectorDevices.html#color-conversion-and-management)

Regresní PDF se dvěma přímými barvami prokázalo rozdílné tóny výplní a zachování vektorové kresby. Zkouška ověřila prázdné desky mimo K, shodné tóny DeviceGray a explicitního CMYK pouze s K, syntaxi a shodu zdrojového souboru po bajtech. Na Linuxu prošly Go testy, ověřovací kompilace Windows x64, 142 PDF testů ve větvi Codexu a 149 v ověřovací kopii společného stavu `937ace9cd685071cf62b420839690ed4e96c082b`. Pod Wine s baleným Ghostscriptem 10.08.0 prošlo 27 testů barevných převodů, separací a TAC. Na Windows prošla kompilace i všech 142 PDF testů s Ghostscriptem 10.08.0. [Testy na Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49364043041)

Oběma režimy K prošel také šestnáctistránkový vzorek sestavený opakováním čtyř dodaných stran. Celý původní katalog zůstává k ověření. Další reprodukovaný případ tvoří obrázek DeviceN se samostatnou maskou průhlednosti. Při něm výstupní kontrola zablokovala uložení. Navazující krok pro C5 je převod obrazových vzorků DeviceN při zachování masky.

Čítač dalšího společného sestavení je **1/8** od [posledního ověřeného EXE](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49360264286).
## 14. prosince 2026 · Společné pracovní EXE s předtiskovou kontrolou

Větev `integration/exe-prepress-tac` navazuje na společný stav `c7fbdde2bbca5a50ce9c4e257064d9c58c5cf0e3`. Obnovitelným bodem je značka `backup/prepress-tac-2026-12-14`. Schválený rozsah obsahuje oba zdroje uvedené níže. Čítač pro další společné sestavení začíná na 0/8. [Obnovitelný bod](https://github.com/Liborias/PDF-Blacksmith/tree/backup/prepress-tac-2026-12-14)

| Zdroj | Commit |
| --- | --- |
| Codex | `34678004108f27253ab13a93295da2509bc5a84c` |
| ChatGPT | `28bf10f7e830fef2efa304315de4975972f03be4` |
| Společná integrace | `13d275873f7d9a5ee52544a6174e44321f83eeed` |
| Sestavení Windows x64 | `d6086740f3713680ab7e1b5b9fefd6103974abfe` |

Společná verze zahrnuje převod smíšených PDF na K včetně ověřených případů průhlednosti a přechodů, hodnoty desek pod kurzorem a kontrolu limitu TAC na stránce, v dokumentu i ve výběru. Z větve ChatGPT přebírá jednotky rozměrů papíru a mezer N-up, adaptivní mřížku a pravítka, kontrolu obsahu při schvalování výstupní cesty a diagnostiku konverze a aktivace výsledku. Z výchozí integrace přebírá správu skupin. Plošnou zkušební normalizaci barevných skupin nahradila cílená oprava podle změřených desek včetně zkoušek sdílených skupin a měkkých masek. Katalogy JSON a CSV mají shodných 1324 klíčů. Formuláře F1 jsou podle koordinace pozastavené. [Společná integrace](https://github.com/Liborias/PDF-Blacksmith/commit/13d275873f7d9a5ee52544a6174e44321f83eeed)

Přesný archiv prošel na Windows ověřením SHA-256 EXE a vestavěných modulů, 147 PDF testy a kontrolami objektů, vrstev, záložek a tisku. Nativní zkoušky EXE ověřily výběr složky a rozdělení PDF i všechny tři režimy převodu včetně otevření výsledku a integrity zdrojových souborů. Přímý Windows test potvrdil ochranu výstupní cesty při tisku, u níž Wine hlásilo odlišný stav cesty. První běh sestavení odhalil rozdíl při přesném porovnání souřadnic následujícího znaku uvnitř Form XObject. Test nadále ověřuje stejný znak a polohu s přesností pod 0,001 pt. [Společné testy Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49357839700) · [První ověření](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49358598131) · [Ověření dodaného EXE](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49360264286)

Ve Win32 pod Wine prošel na společném zdroji tah vodítka z pravítka a kontrola TAC celého dokumentu i výběru. Čtyři samostatně dodané strany prošly oběma režimy K včetně výstupu s FOGRA51. Nativní automatizace konverze použila syntetický 16stránkový soubor. K ověření zbývá celý původní katalog.

Archiv s pracovním EXE `PDFBlacksmith-review-d6086740f371.exe` je dostupný do 13. 1. 2027 v 19:28 SEČ. SHA-256 ZIP je `a304a18c220c8da539254bc17f5eb5c88775f0222ac0b325678c3e965881d867` podle metadat GitHubu. SHA-256 EXE je `869a2f14f1a7e2cd2f4053ad369c69fd73622c104cf537a6870a122c2e3b0c5a`. [Stáhnout ZIP](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49360264286/artifacts/16795896079)

## 14. prosince 2026 · Hromadná kontrola limitu TAC

V panelu **Separace** lze zkontrolovat proti zadanému limitu TAC celý dokument i výběr miniatur. Výpis uvádí počet zkontrolovaných stran, použitou tiskovou oblast a simulační profil. U stránek nad limitem uvádí maximum krytí CMYK a číslo podle aktuálního pořadí v dokumentu. Souhrn rozlišuje stránky nad limitem od výsledku, ve kterém jsou všechny kontrolované strany v limitu. S prázdným polem zůstává k dispozici výpis použitých desek.

Kontrola používá stejné desky Ghostscriptu jako soupis barev. Maximum se počítá pro každou stranu v jednom průchodu, před zaokrouhlením. Započítává C, M, Y a K, včetně procesních desek skrytých v náhledu. Přímé barvy mají vlastní řádky v soupisu.

Šestistránková předloha při limitu 300 % potvrdila dvě překročení v celém dokumentu a jedno při kontrole výběru. Testy pokryly rovnost limitu, desku přímé barvy, nulový limit, číslování podle změněného pořadí a shodu zdrojového PDF po bajtech. Ve Win32 pod Wine s Ghostscriptem 10.08.0 prošel celý dokument i výběr více miniatur, čistý formát, změna na profil FOGRA39, vypnutí limitu a kontrola syntaxe PDF. Na Linuxu i Windows prošly Go kontroly a všech 140 PDF testů. [Implementace](https://github.com/Liborias/PDF-Blacksmith/commit/01c4c12efa13cfc52df0475a74060170991caa0c) · [Testy na Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49354157389)

Tím je blok kontroly TAC ucelený a čítač dosáhl **8/8** od [posledního společného sestavení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49253173017).

### Rozsah společné integrace ke schválení

- Obnovitelným výchozím bodem je ověřené sestavení `d3fc9abf8a0f4a61a0698144c99f986d1280398f`. Navazující stav `c7fbdde2bbca5a50ce9c4e257064d9c58c5cf0e3` doplňuje oba předávací dokumenty. Navržená samostatná větev je `integration/exe-prepress-tac`. [Ověřené sestavení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49253173017) · [Výchozí stav integrace](https://github.com/Liborias/PDF-Blacksmith/commit/c7fbdde2bbca5a50ce9c4e257064d9c58c5cf0e3)
- Codex `01c4c12efa13cfc52df0475a74060170991caa0c` přináší opravy převodu smíšených PDF na desku K, odečet desek pod kurzorem a kontrolu TAC na stránce i ve výběru. ChatGPT `28bf10f7e830fef2efa304315de4975972f03be4` má od dříve zahrnutého `eebdbb4371d891a125d9cf6c290c4bb3997fa2ba` 70 commitů. K převzetí patří dokončené ověřené jednotky rozměrů papíru a mezer N-up, adaptivní mřížka a dělení pravítek, diagnostika převodu a nativní regrese. Společný předek pracovních větví je `5bfa563a42ec6340253be85bccd13ce04aa69464`. [Předání ChatGPT](https://github.com/Liborias/PDF-Blacksmith/blob/28bf10f7e830fef2efa304315de4975972f03be4/docs/pracovni/chatgpt/HANDOFF.md) · [Jednotky a tisk](https://github.com/Liborias/PDF-Blacksmith/actions/runs/48093688578) · [Nativní převody](https://github.com/Liborias/PDF-Blacksmith/actions/runs/48169115893)
- Zkušební výpočet sloučení s výchozím stavem našel překryvy v `viewer_windows.go`, `main_windows.go`, `comparison_windows.go`, katalogu JSON/CSV a jeho testu, výstupním workflow, nativním testu EXE a předávacích dokumentech. Při spojení je potřeba zachovat obě funkční cesty a ověřit i překryv v převodu a obsluze uložení. Ve starší místní kopii na `5bfa563` je 24 rozpracovaných souborů. Kandidáty společného sestavení jsou ověřené commity na GitHubu.
- Společné zkoušky mají zahrnout skládání a přesun skupin, tažení vodítek, jednotky tisku a N-up, všechny tři režimy převodu, integritu PDF a hromadnou kontrolu TAC. ChatGPT eviduje otevřenou regresi tažení vodítek a neúspěšný převod původního 16stránkového katalogu na starším testovacím EXE. U Codexu jsou doložené syntetické regrese a čtyři samostatné strany od uživatele. Rozsah integrace a následného sestavení podléhá samostatnému schválení podle [koordinace sestavení](https://github.com/Liborias/PDF-Blacksmith/blob/28bf10f7e830fef2efa304315de4975972f03be4/docs/pracovni/chatgpt/BUILD_COORDINATION.md).

## 14. prosince 2026 · Nastavitelný limit TAC v separačním náhledu

Panel **Separace** porovnává skutečné maximum celkového krytí CMYK na zobrazené straně se zadaným **Limitem TAC (%)**. Bere v úvahu zvolenou tiskovou oblast a simulační profil. Změna limitu pracuje s hotovým měřením a přepočítá pouze stav kontroly. Přímé barvy se vykazují na vlastních deskách a nesčítají se do procesního TAC.

Výchozí hranice je 300 %. Pole v aktuální relaci přijímá hodnoty od 0 do 400 % s desetinnou čárkou nebo tečkou. Prázdné pole vypne kontrolu. Aplikace porovnává hodnotu měření před zaokrouhlením a samostatně hlásí neplatný limit nebo chybějící odečet.

Ve Win32 pod Wine s Ghostscriptem 10.08.0 prošel při limitu 150,5 % čistý formát s TAC 100 % a celý arch s TAC 400 % vyvolal upozornění. Na další straně změnila simulace FOGRA39 (ISO Coated v2 300 %) naměřené TAC z 291,0 % na 279,2 %. Návrat k profilu PDF změnil výsledek kontroly při stejné zadané hranici. Prošlo zadání limitu, skrytí desek, přechod na jinou stranu, kontrola syntaxe a porovnání zdrojového PDF po bajtech. Na Linuxu prošly Go testy a 139 PDF testů. Na Windows prošla kompilace, Go regrese limitu a všech 139 PDF testů. [Implementace](https://github.com/Liborias/PDF-Blacksmith/commit/2ab53ffcbacc0559988219a67a42b8dedcf34dbf) · [Testy na Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49327278458)

Jde o sedmý dokončený implementační krok od [posledního společného sestavení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49253173017). Další krok k odsouhlasení je vypsat strany nad limitem TAC v kontrole celého dokumentu nebo vybraných stran.

## 14. prosince 2026 · Hodnoty tiskových desek pod kurzorem

Panel **Separace** při pohybu kurzoru přes stránku ukazuje procentní krytí C, M, Y, K a pojmenovaných přímých barev ve zvoleném bodě tiskového náhledu. Používá osmibitové vzorky jednotlivých desek Ghostscriptu pro aktuální tiskovou oblast a simulační profil. Zahrnuje i hodnoty desek skrytých v náhledu. Po odjetí ze stránky se údaj označí jako poslední vzorek, aby se dal přečíst nebo posunout posuvníkem.

Vzorky jsou v mezipaměti náhledu uloženy bezztrátově po pásech. Při pohybu kurzoru se čte jen potřebný pás a obnovuje text odečtu. Velikost dat se započítává do mezipaměti čtečky. Zobrazení nemění PDF a funguje při změně měřítka i otočení náhledu.

Kontrolní PDF ověřilo očekávané procesní hodnoty 25, 50, 75 a 100 % a přímou desku Varnish s 60 %. Ve Win32 rozhraní pod Wine s Ghostscriptem 10.08.0 prošel živý odečet, Ctrl+kolečko, skrytí všech desek, otočení, přechod na jinou stranu a návrat do nástroje. Kontrola ověřila shodu zdrojového PDF po bajtech i jeho syntaxi. Na Linuxu prošly Go testy a všech 139 PDF testů. Na Windows prošla kompilace rozhraní, Go testy odečtu a všech 139 PDF testů. [Implementace](https://github.com/Liborias/PDF-Blacksmith/commit/e80dc04014f4cfbabe6102a674065b657fcd0a5a) · [Obnovení stavu při přepnutí nástroje](https://github.com/Liborias/PDF-Blacksmith/commit/97cbf633e7aaecd5b7a23f1f1930bd6a4f4223a3) · [Testy na Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49324902838)

Odečet pod kurzorem je šestý dokončený implementační krok od [posledního společného sestavení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49253173017). Další krok k odsouhlasení je nastavitelná kontrola limitu TAC v aktivní tiskové oblasti.

## 14. prosince 2026 · Maximální pokrytí CMYK v separačním náhledu

Panel **Separace** ukazuje položku **Max. pokrytí CMYK (TAC)** pro otevřenou stranu v nastavené tiskové oblasti a simulaci. Aplikace sečte pokrytí C, M, Y a K v každém bodě rastrových dat tiskových desek a zobrazí nejvyšší součet. Přímé barvy se vykazují ve vlastních deskách. Údaj se ukládá do mezipaměti náhledu, takže pouhé skrytí desky nebo otočení zobrazení výsledek nemění.

V testu s Ghostscriptem vyšel TAC 200 % pro celý arch a 100 % pro čistý formát (`TrimBox`). Další regrese pokrývají čtyři plně kryté desky ve stejném bodě (400 %), oddělené maximum různých desek (100 %) a přímé barvy. Na Linuxu prošly Go testy. Na Windows prošla kompilace rozhraní a všech 138 testů s Ghostscriptem 10.08.0. [Zdrojová změna](https://github.com/Liborias/PDF-Blacksmith/commit/752b0bfb95440866fc5b9c95b57db9ef3fd8beef) · [Testy na Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49319416221)

Měření TAC je pátý dokončený implementační krok od [posledního společného sestavení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49253173017). V plánu C5 navazují hodnoty jednotlivých desek pod kurzorem.

## 14. prosince 2026 · Masky fotografií v CMYK pouze s K

Explicitní export C0 M0 Y0 Kx zachovává samostatnou jednobitovou masku fotografie. Pokud průhlednost určuje barevný klíč, převod přepočítá hranice klíče pro přesně převoditelné vzorky. U jiného mapování, například při konstantním `Decode`, vytvoří masku podle původních vzorků. Test s interpolací na hraně pokrývá také obrácený rozsah `Decode`.

Na 12stránkové předloze prošla kontrola syntaxe PDF, čitelnosti editovatelného textu a průhlednosti fotografií. Desky C, M a Y zůstaly prázdné. Rozdíl pokrytí desky K proti DeviceGray byl nejvýše jeden krok osmibitové stupnice. Na čtyřech dříve dodaných stranách na Linuxu prošly oba režimy K včetně explicitního výstupu s FOGRA51. [Zachování masek](https://github.com/Liborias/PDF-Blacksmith/commit/89a4cbc822d746f9b0138f1a051cb49239c3c507) · [Převod barevného klíče](https://github.com/Liborias/PDF-Blacksmith/commit/0c3eeb72026efaad7d652137f17a7467de0ac532) · [Společné testy na Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49319416221)

Masky fotografií jsou čtvrtý dokončený implementační krok od [posledního společného sestavení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49253173017).

## 14. prosince 2026 · Vektorové přechody v CMYK pouze s K

Explicitní export C0 M0 Y0 Kx převádí lineární a radiální přechody z DeviceGray. Podporuje přímou kresbu `sh` i vektorový přechod ve vzoru `/PatternType 2`, který zapisuje Ghostscript. Odstín K je doplněk šedi. Převod zachová souřadnice, ořez, rozsah přechodu i vzorky původní funkce. Převod pracuje se vzorkovanými, exponenciálními a složenými funkcemi PDF.

Upravené zdroje kresby se zapisují samostatně, aby původní přechod mohl dál sloužit v masce průhlednosti. Pokud je stejný vložený objekt současně kresbou i maskou, explicitní režim zobrazí důvod a odkáže na DeviceGray. Výsledný soubor nadále podléhá kontrole desek před zveřejněním.

Na 12stránkové předloze prošel export i zobrazení přechodů v PDFiu. Desky C, M a Y byly prázdné a porovnání desky K s DeviceGray dalo rozdíl nejvýše jeden stupeň z 256. Na Windows prošla kompilace a všech 132 testů s Ghostscriptem 10.08.0. Na Linuxu prošly také oba režimy K na čtyřech dříve dodaných stranách. Explicitní výstup měl vložený FOGRA51. [Zdrojová změna](https://github.com/Liborias/PDF-Blacksmith/commit/b89f3363e94a35d8c2cbac5b718a0ccfb4a4f905) · [Testy na Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49299908283)

Při regresním ověření lze samostatně zopakovat odmítnutí fotografie se samostatnou jednobitovou maskou `/Mask` v explicitním režimu. Při případném doplnění je třeba zachovat stávající masku obrazu a rozlišit ji od barevného klíče, jehož hodnoty závisejí na vzorcích obrazu. Vektorové přechody jsou třetí dokončený implementační krok od [posledního společného sestavení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49253173017).

## 14. prosince 2026 · Průhlednost uvnitř vložené grafiky při převodu na K

Zbytkové CMY se podařilo zopakovat na stránce, kde průhlednost patří do vloženého objektu PDF. Po kontrole a případné opravě prolínání celé strany aplikace projde na dosud nevyhovujících stranách také skutečně vykreslované objekty Form XObject. Podporuje vnořené výskyty a změněnou větev kopíruje včetně jejího slovníku zdrojů. Tím chrání další výskyty stejné kresby i její použití v maskách průhlednosti. Zachovává instrukce kresby, transformace a obrazová data.

Upravené strany se znovu zkontrolují před zveřejněním PDF. Kontrola zahrnuje procesní i přímé desky a rastrová oprava zůstává pod dosavadní výslovnou volbou.

Na Linuxu prošly DeviceGray i explicitní CMYK pouze s K s profilem FOGRA51 na zkušebním dokumentu s vloženou průhledností. Na Windows prošla kompilace a všech 128 PDF testů s Ghostscriptem 10.08.0. Nové regrese ověřují editovatelný text a fotografie v 12stránkovém PDF, prázdné desky mimo K, sdílenou masku, ostatní výskyty objektu a integritu PDF. Stávající ověření exportu v GitHub Actions se nyní spouští i na větvi Codexu. [Zdrojová změna](https://github.com/Liborias/PDF-Blacksmith/commit/a4f3c3321f87e788f639308ce56780c6987f6ea0) · [Testy na Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49268569485)

Při ověřování se podařilo samostatně zopakovat odmítnutí explicitního CMYK u přímého axiálního a radiálního stínování, které Ghostscript ponechá v PDF. Tato reprodukce je podkladem pro další dílčí krok v převodu na K. Tato oprava je druhý dokončený implementační krok od [posledního společného sestavení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49253173017).

## 14. prosince 2026 · Převod smíšených PDF na desku K

Při výchozím převodu DeviceGray i při explicitním zápisu CMYK C0 M0 Y0 Kx může Ghostscript na stranách s průhledností vytvořit procesní desky CMY. Pokud to prokáže kontrola separací, aplikace upraví barevný prostor prolínání ve vnější skupině dotčených stran a znovu zkontroluje jejich desky. Vlastní skupiny, text, grafické příkazy a masky zůstanou v PDF. Kontrola zahrnuje i případné přímé barvy. Volitelná rastrová oprava se provede jen s předem povolenou volbou. Selhání kontroly zabrání zveřejnění výstupu.

Explicitní režim převádí vzorky fotografií do kanálu K při zachování samostatných masek průhlednosti a podporuje barevné dlaždicové vzory s takto převedeným obsahem. Zachovává i výstupní profil CMYK. Nepodporované kombinace, například stínování, které Ghostscript ponechá v explicitním režimu jako samostatnou malbu, dostanou konkrétní chybovou hlášku.

Zápatí ukazuje ověření cíle, převod a kontrolu desek s počtem zpracovaných stran a ukládání výsledku. Chybový dialog při selhání uvádí důvod a cílovou cestu. Výstup se zveřejňuje po kontrole prostřednictvím dosavadní výstupní transakce.

Na 12stránkové testovací předloze a třech dodaných stranách katalogu prošly DeviceGray i explicitní CMYK s profilem FOGRA51. Balený Ghostscript 10.08.0 ve Wine ověřil prázdné desky mimo K, pikepdf syntaxi výsledku a PDFium čitelnost textu na testovací předloze. Prošlo 126 testů převodu, separací, profilů a výstupních transakcí i Go testy pro Linux a Windows x64 ve Wine. Ve Win32 rozhraní jsme ověřili průběh převodu a kontroly 60stránkového PDF, otevření výsledku i chybový dialog při zápisu do zamčeného cíle. Původní cílový soubor byl po chybě shodný po bajtech a nástroje zdrojové karty zůstaly dostupné. Předlohy od uživatele byly použity pouze v izolované kopii.

Změny patří do větve `codex/ui-palette-v6`. Jde o první dokončený implementační krok od [posledního společného sestavení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49253173017).

## 14. prosince 2026 · Ověřené společné EXE se správou skupin

Větev `integration/exe-object-groups` vychází z předchozího společného stavu `9d99e31a134ad79b129d397bd49202909b615efc` a spojuje Codex `5e65a27fc76ca70479429c20c3f7150275b4578d` a ChatGPT `eebdbb4371d891a125d9cf6c290c4bb3997fa2ba`. Společný integrační commit je `edfe4e079817d53bc665279ecbcb32b111714728` a konkrétní sestavovací commit `d3fc9abf8a0f4a61a0698144c99f986d1280398f`. Při integraci byly spojeny oba předávací dokumenty a test společného katalogu s 1 295 shodnými překlady v JSON a CSV. Novější commity ChatGPT přidaly dokumentaci plánu. Kontrolní součet starších místních úprav odpovídá původnímu bodu obnovení.

EXE pokrývá C2.10 až C2.17, správu a řazení skupin i přetažení souvislého výběru. Obsahuje opravu ořezu přesunuté kresby, výchozí rozsah všech stran, nativní výběr složky a opravu dostupnosti nástrojů po rozdělení. Obsahuje všechny ověřené kroky ChatGPT do 291.4 včetně pravítek, vodítek a globálních jednotek. Krok 291.5, navazující úpravy tisku a nové návrhy barevných nástrojů zůstávají v plánu. F1 je pozastaveno.

Archiv s EXE pro Windows x64, licencí Lucide, kontrolním součtem a údaji o zdroji je dostupný do 13. 1. 2027 v 10:22 SEČ. SHA-256 ZIP je `d8832459a9b7c026cb917331061d2982cbbbde7058ca183fdcd725c888ac59b3`. SHA-256 EXE je `cfb7260c87a5f41cbfae865c149a2df66c4fa3d5882d8ed0703d739b019604c7`. [Stažení ZIP](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49253173017/artifacts/16735305838) · [Sestavení a ověření](https://github.com/Liborias/PDF-Blacksmith/actions/runs/49253173017)

Linux prošel Go testy, 121 PDF testy a kontrolou textu, objektů, vrstev, vykreslení a záložek. PDFium a Poppler potvrdily shodné vykreslení dvou testovacích stran po vložení a vyjmutí skupin včetně vnořených. Prošla kompilace Windows x64. Go testy a zkoušky okna ve Wine pokryly tažení více členů, Zpět a Znovu, uložení a nové otevření, funkční pravítko a vodítko nepřenášené do tisku a náhledu. Proběhlo nativní rozdělení do zadané složky i přechod k dalšímu nástroji.

GitHub Windows runner ověřil přesný EXE, shodu modulů s commitem a 121 PDF testů bez přeskočení. Prošly také nativní volba složky, zápis tří dokumentů a dostupnost editace po dokončení. Skutečný fyzický výtisk a ovladače tiskáren nebyly součástí tohoto ověření.

Tímto ověřeným sestavením začíná čítač společného sestavení znovu od nuly.

## 8. prosince 2026 · C2.17 Přetažení výběru více objektů

V panelu **Vrstvy a objekty** lze pomocí Shift přidat grafické objekty na stejné úrovni stromu. Souvislý výběr se tažením za kterýkoli označený řádek vloží na střed záhlaví sousední skupiny vytvořené v PDF Blacksmithu. Tažením na horní nebo dolní okraj záhlaví vlastní skupiny se výběr vyjme o jednu úroveň výše. Náhled u kurzoru ukazuje počet dalších objektů. Ctrl přepíná položku a Shift+Ctrl ji odebírá. Označení lze upravit také ve vnořené skupině.

Vložení a vyjmutí zachovávají polohu, pořadí kresby, transformace a ořez. Při vyjmutí vzniknou samostatné objekty s vlastním grafickým stavem. Nesouvislý výběr, nepodporované mezery v kresbě a pracovní skrytí nebo zámek brání přesunu. Celý blok se zapíše jednou změnou. Zpět a Znovu obnovují odpovídající výběr.

Ve Wine prošly oba směry přetažení, výběr pomocí Shift uvnitř skupiny, ochrana nesouvislého výběru a zamčeného cíle, Zpět a Znovu, potvrzené uložení a nové otevření. PDFium a Poppler vykreslily obě strany pixelově shodně po vložení a vyjmutí včetně vnořeného případu. Prošly Go testy pro Linux, kompilace a Go testy Windows x64, regrese objektů, čtečky a inventáře i 37 výstupních transakcí.

Čítač společného sestavení je **8/8**. Funkční blok přesunu mezi skupinami je dokončený. Před pracovním EXE následuje obnovení informací o obou větvích a předložení rozsahu samostatné integrace ke schválení.

## 8. prosince 2026 · C2.16 Vložení a vyjmutí objektu tažením

V panelu **Vrstvy a objekty** vloží tažení na střed záhlaví sousední skupiny objekt mezi její přímé členy. Přetažením člena na horní nebo dolní okraj záhlaví jeho skupiny se člen vyjme o jednu úroveň výš. U kurzoru se zobrazuje náhled řádku, platný cíl zvýrazní rámeček nebo linka. V nabídce pravého tlačítka se nabízí vložení do sousední skupiny nad nebo pod objektem.

Vložit lze do skupiny vytvořené v Blacksmithu na stejné úrovni stromu v sousedním pořadí kresby. Obě akce zachovávají polohu, pořadí vykreslení a ořez. U vložení zůstává původní jméno cílové skupiny, její dosavadní členové i samostatné sdílené výskyty. Pracovní zámky a skrytí chrání zdroj i cíl. Po změně a při použití historie se zvýrazní příslušný řádek.

Ve Wine prošlo tažení dovnitř a ven, odmítnutí nesousedního a zamčeného cíle, Ctrl+Z a Ctrl+Y, potvrzené uložení a opětovné otevření. PDFium a Poppler ověřily pixelovou shodu obou stran před a po vložení z obou stran i ve vnořené skupině. Prošly Go testy pro Linux, kompilace a Go testy Windows x64, regrese objektů, čtečky a inventáře vrstev i 37 výstupních transakcí.

Čítač společného sestavení je **7/8**. Další krok k odsouhlasení je přetažení souvislého výběru více objektů při zachování jejich pořadí.

## 7. prosince 2026 · C2.15 Vyjmutí člena ze skupiny

V panelu **Vrstvy a objekty** je v kontextové nabídce grafického člena volba **Vyjmout ze skupiny**. Člen se přemístí o jednu úroveň výš při zachování polohy a pořadí vykreslení. Jestliže leží uprostřed, vznikne skupina před ním a skupina za ním. První zachová původní název a druhá dostane výchozí číslo.

Vyjmutý člen je samostatný objekt PDF typu Form XObject se zdroji, transformací a ořezem původní kresby. Ořez se nese spolu s ním i při dalším přesunu. Vnořené seskupení vytvořené v Blacksmithu si uchová skupinové vlastnosti. Zamčený či skrytý vnější objekt chrání i vnořené členy. Příkaz je dostupný tam, kde lze bezpečně přehrát stav grafiky.

PDFium a Poppler vykreslily obě strany shodně po vyjmutí prvního, prostředního, posledního i vnořeného člena. Prošla kontrola sdílených výskytů a zámků i přesun vyjmutého člena za původní hranici skupiny. Prošly Go testy pro Linux, kompilace a Go testy Windows x64, regrese objektů, čtečky a inventáře vrstev i 37 výstupních transakcí. Ve Wine prošla kontextová nabídka, ochrana zámkem a skrytím, výběr po vyjmutí, Ctrl+Z a Ctrl+Y, potvrzené uložení a opětovné otevření PDF. Samostatná kontrola ve Wine ověřila také vyjmutí ze třetí úrovně vnoření a návrat výběru v obou směrech historie.

Čítač společného sestavení je **6/8**. Další krok k odsouhlasení je vložení existujícího grafického objektu do skupiny při zachování umístění a pořadí vykreslení.

## 7. prosince 2026 · C2.14 Pořadí členů ve vnořených skupinách

Ve stromu **Vrstvy a objekty** fungují všechny čtyři příkazy pro změnu pořadí také uvnitř vnořených skupin vytvořených v Blacksmithu. Příkaz se drží pořadí ve vybrané skupině. Pracovní zámek nebo skrytí vnější skupiny chrání i její vnořené členy. Vložené cizí skupiny zůstávají pro řazení uvnitř uzavřené.

Zápis sleduje jednotlivé výskyty skupin od stránky k upravovanému členu. Zkopíruje pouze příkazy a tabulky zdrojů v dotčené větvi. Regrese používá stejnou referenci a stejné jméno zdroje u více výskytů na třech úrovních a na dvou stránkách. PDFium i Poppler po vykreslení obou stran odpovídají referenci. Prošel zpětný přesun, zámek, odmítnutí neplatné cesty i pokusu o zásah do cizí skupiny.

Ve Wine prošla kontextová nabídka uvnitř vnořené skupiny, ochrana zámkem a skrytím vnější skupiny, zachování rozbalené větve a zvýraznění člena, Ctrl+Z a Ctrl+Y, potvrzené uložení a nové otevření. Prošly Go testy pro Linux, kompilace a Go testy Windows x64 i regrese inventáře vrstev, čtečky a 37 výstupních transakcí.

Čítač společného sestavení je **5/8**. Další krok k odsouhlasení je vyjmout jednotlivého člena ze skupiny se zachováním jeho umístění a pořadí kresby.

## 7. prosince 2026 · C2.13 Pořadí přímých členů skupiny

V panelu **Vrstvy a objekty** nabízí kontextová nabídka přímého člena skupiny vytvořené v Blacksmithu volby **O úroveň výš**, **O úroveň níž**, **Přesunout do popředí** a **Přesunout do pozadí**. Příkazy se řídí dosažitelným pořadím kresby uvnitř skupiny. Pracovní zámek nebo skrytí nadřazené skupiny příkazy znepřístupní. Vnořená skupina se v této etapě posouvá jako jeden člen.

Ověřeno na commitu `adda1dbf5c2f6ecfe9074110c6ecc32e714dd70b`. Ve Wine prošly všechny čtyři příkazy kontextové nabídky, zamčení a skrytí nadřazené skupiny, ponechání otevřené skupiny a přesun zvýraznění na upravený řádek, Ctrl+Z a Ctrl+Y, potvrzené uložení a nové otevření PDF. Další nezávislé kontroly zahrnuly Go testy pro Linux, kompilaci a Go testy Windows x64, PDFium a Poppler pro všechny čtyři příkazy, obrácený přesun, shodu pixelů s referencí, ořez, průhlednost, sdílený obsah a zámek. Prošly také regrese čtečky, inventáře vrstev a 37 výstupních transakcí.

Čítač společného sestavení je **4/8**. Další krok k odsouhlasení je zpřístupnit stejnou změnu pořadí přímo ve vnořených skupinách vytvořených v Blacksmithu.

## 7. prosince 2026 · C2.12 Smazání celé skupiny ze stromu

Kontextová nabídka skupiny vytvořené v Blacksmithu má volbu **Smazat skupinu** se stávající ikonou koše. Odebere zvolený výskyt skupiny i jeho členy. Stejná nabídka obsahuje **Rozdělit skupinu**, které členy ponechá jako samostatné objekty. Smazání se zapíše do pracovní karty a lze je vrátit pomocí Ctrl+Z a obnovit pomocí Ctrl+Y.

Zamčenou nebo skrytou skupinu chrání stav v rozhraní i kontrola při zápisu. Ostatní výskyty sdílené kresby zůstanou v dokumentu. Zámky, viditelnost a textové cíle okolních položek se mapují podle přeživších příkazů PDF i u shodných objektů. Testy pokrývají zámek, odmítnutí smíšeného požadavku se zamčenou položkou, přesnou identitu zbývající kresby, sdílený obsah a integritu PDF.

Prošly Go testy pro Linux, kompilace a Go testy Windows x64 ve Wine i kontroly objektů, vrstev, vykreslení a 37 výstupních transakcí. Ve Wine s baleným runtime prošly kontextová nabídka, ochrana zámkem a skrytím, Ctrl+Z a Ctrl+Y, potvrzené uložení a nové otevření. PDFium po uložení a Poppler v nezávislé kontrole porovnaly obě strany s referencí pixelově.

Čítač společného sestavení je **3/8**. Navazující krok k odsouhlasení je změna pořadí jednotlivých členů uvnitř skupiny.

## 7. prosince 2026 · C2.11 Pojmenování skupin objektů

Ve stromu **Vrstvy a objekty** nabízí pravé tlačítko na skupině vytvořené v Blacksmithu volbu **Přejmenovat skupinu**. Vlastní název se uloží do PDF a po jeho otevření se znovu zobrazí ve stromu. Prázdné pole vrátí výchozí číslovaný název. Zámek a skrytí chrání skupinu i při přejmenování. Úprava se ukládá běžnou cestou aplikace a má vlastní krok historie. Kresba a její pořadí zůstávají shodné, takže náhled stránky může použít stávající obraz.

Sdílený Form XObject se při zápisu názvu osamostatní pouze pro zvolený výskyt. Další výskyty na stejné či jiné straně si ponechají své názvy, zdroje, obsah a pořadí. Regrese ověřuje český název, návrat k výchozímu názvu, ochranu zámkem, nedotčené sdílené výskyty, strukturu PDF a pixelově shodné vykreslení.

Prošly Go testy na Linuxu, kompilace a Go testy Windows x64 ve Wine a kontroly objektů, inventáře vrstev, vykreslení, záložek a výstupních transakcí. V aplikaci se zabaleným Windows runtime prošla kontextová nabídka, zrušení dialogu, přejmenování, návrat k výchozímu názvu, Ctrl+Z a Ctrl+Y, potvrzené uložení a nové otevření. Ověřen je také dialog přechodu na stranu, který používá stejné ovládací prvky.

Čítač společného sestavení je **2/8**.

## 7. prosince 2026 · Přesun za hranici vloženého PDF z InDesignu

Na dodané stránce obdélníkový ořez v bloku `/PlacedPDF` skryl vektor přesunutý za hranici vložené ilustrace. Při přesunu teď ořez z původního umístění přechází s vybranou kresbou. Ostatní kresba používá původní ořez a původní pořadí vykreslení. Samostatný přechod ve vnořeném ořezu a kompatibilní sekci `BX`/`EX` se přesouvá spolu se svým obrysem. Náhled a zápis používají stejný postup.

Na dodaném PDF se podařilo zopakovat zmizení části obrysu po posunu o 80 bodů doprava a ověřit, že je po opravě v cíli viditelná a stále vybraná. Živý náhled a uložená kopie se v dotčené oblasti pixelově shodují. Ověřen je také přesun přechodu o 65 bodů. Prošly Go testy, regresní testy čtečky, objektů, inventáře vrstev a 37 testů výstupních transakcí. Test čtečky a obě reprodukce na dodané stránce prošly i se zabaleným Windows runtime ve Wine. Změna řeší opravu stejného bloku C2.10. Čítač je **1/8**.

## 7. prosince 2026 · C2.10 Rozdělení skupiny a pořadí vykreslení ve stromu

Panel Objekty má viditelné volby **Seskupit objekty** a **Rozdělit skupinu**. Stejné akce jsou v nabídce pravého tlačítka ve stromu **Vrstvy a objekty**, kde je kresba v popředí zobrazena nahoře. Seskupení nadále vyžaduje souvislý výběr grafických objektů. Rozdělení skupiny vytvořené v Blacksmithu obnoví samostatné původní příkazy členů, včetně jejich vnořených zdrojů, umístění a výběru. Členy lze po rozdělení posouvat i mimo původní oblast skupiny.

**O úroveň výš** a **O úroveň níž** mění pořadí vykreslení o jednoho souseda. **Přesunout do popředí** a **Přesunout do pozadí** posunou jeden objekt nebo celou skupinu na dostupný konec stejného úseku kresby. Ve stromu lze akci vyvolat přímo na řádku, včetně dříve nevybrané položky. Hranice textu a značeného obsahu a skrytí nebo zamčení oddělují úseky. PDF souřadnice se při změně pořadí nemění.

Přechodové malby PDF (`sh`) a inline obrázky používají stejné tokeny ve stromu i ve výběru. Úchyt otáčení dostal otočnou šipku a kurzor z existujícího symbolu. Střed hrany mění rozměr a sousední oblast podél hrany přímo spouští zkosení. Zachována je i zkratka Alt s tažením prostředního úchytu.

Prošly Go testy pro Linux, kompilace a Go testy Windows x64 ve Wine a PDF kontroly objektů, inventáře vrstev, vykreslení a textu. Nové regresní případy ověřují ořez přechodu, inline obrázek, všechny směry pořadí skupiny, zámek a hranici u textu, shodu pixelů po seskupení a rozdělení a samostatný pohyb člena po rozdělení. V aplikaci ve Wine prošel výběr více řádků, seskupení, posun celé skupiny do pozadí a rozdělení z kontextové nabídky, zkosení tahem vedle úchytu bez Altu a otočení smíšeného výběru s náhledem a historií. Konkrétní neviditelný boční tvar v uživatelově dokumentu nebylo možné ověřit bez jeho PDF.

Čítač společného sestavení je **1/8**.

## 7. prosince 2026 · Výchozí rozsah, cílová složka a návrat k nástrojům po rozdělení PDF

**Všechny strany** jsou výchozí rozsah nástroje Rozdělit PDF. Výběr miniatur z jiného nástroje výchozí rozsah nepřepisuje. Ruční výběr v otevřeném nástroji se dál promítá do rozsahu. Cílovou složku vybírá nativní dialog `IFileOpenDialog` v režimu výběru složky s výchozím umístěním u zdrojového PDF. Zrušení dialogu ukončí přípravu výstupu.

Rozdělení čeká na aktivní čtení stránek a po dobu zápisu nechává již vykreslený dokument na plátně. Po dokončení se obnoví plánování náhledů a nástroje zdrojové karty jsou k dispozici. Kontrola identity zdroje probíhá také těsně před spuštěním rozdělení.

Prošly Go testy na Linuxu, kompilace a Go testy pro Windows x64 ve Wine a 37 testů PDF transakcí. Ve Wine prošel výchozí rozsah s dříve vybranou miniaturou, nativní výběr složky včetně cesty s diakritikou, zrušení bez zápisu, vznik všech tří pojmenovaných a syntakticky validních PDF, neporušený zdroj, dostupnost nástrojů, otočení stránky a vrácení úpravy tlačítkem po dokončení. Vzhled systémového dialogu přímo ve Windows zbývá ověřit.

Jde o opravu stejného funkčního kroku po posledním [společném sestavení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/47784958821). Čítač nových implementačních kroků je 0/8. Další krok je C2.10 **Rozdělit skupinu**.
## 7. prosince 2026 · Ověřené společné EXE s názvy rozdělených PDF

Pracovní větev `integration/exe-split-names` spojuje zdroj Codexu `0b04f947cf0858d987f0354d15e27969a78f8c13` a zdroj ChatGPT `6dff5cb1f0ba88e26609f6af5451c19fc9f3da4d`. Integrační commit je `d8d03933f79f6814f7445390fefa46cca390c7f9` a sestavovací commit `8fff662f8a7e19d8fb0012a60348dc6eded01d65`. Body obnovení mají značky `restore/exe-split-names-codex`, `restore/exe-split-names-chatgpt` a `restore/exe-split-names-chatgpt-291.4`. [CI větve ChatGPT](https://github.com/Liborias/PDF-Blacksmith/actions/runs/47784297319)

Součástí jsou změny objektů do C2.9, přiřazení ručně vložených názvů při rozdělení PDF a import TXT, CSV a XLSX. Z větve ChatGPT jsou zahrnuty dokončené kroky 290.1 až 290.4 a 291.1 až 291.4 včetně změn pravítek, vodítek a jednotek. F1 je nadále pozastaveno. Rozsah sestavení tvoří uvedené commity na GitHubu.

Archiv obsahuje `PDFBlacksmith-review-8fff662f8a7e.exe` pro Windows x64, údaje o sestavení, kontrolní součet a licenci ikon Lucide. SHA-256 archivu je `3050834e0e6f4932e55937aa4157142372317744e2894e04d12e688004af8a1f`. SHA-256 EXE je `d6857d3d94995b455f919edf9dba1dc03c01aa5564e413ca5b3c57f87c0b4123`. Archiv je dostupný do 6. ledna 2027 v 09:57 SEČ. [Sestavení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/47784958821) · [Stažení ZIP](https://github.com/Liborias/PDF-Blacksmith/actions/runs/47784958821/artifacts/16044761315)

Prošly Go testy včetně Windows testovací binárky ve Wine a kontroly objektů, vrstev a textu v PDF. Ruční pojmenování jednotlivých PDF prošlo ve Wine včetně vlastního oddělovače, kontroly počtu názvů a ověření pořadí a syntaxe výstupů. GitHub Windows runner stáhl a ověřil totožné EXE, zkontroloval zabalený runtime a provedl 121 PDF testů bez přeskočení. Ve spuštěném pracovním EXE ověřil také načtení TXT, CSV a XLSX přes nativní dialog do upravitelného seznamu včetně českých znaků. [Výsledky ověření na Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/47786434936)

Po tomto společném sestavení začíná čítač kroků Codexu opět od nuly. Dalším úkolem je C2.10 **Rozdělit skupinu**.

## 7. prosince 2026 · Import názvů výstupů

Volba **Rozdělit PDF → Načíst seznam…** načte TXT jako upravitelný text a zachová zadaný oddělovač. CSV načte první sloupec se zohledněním uvozovek a oddělovače. XLSX načte uložené hodnoty prvního sloupce prvního listu v pořadí sešitu. CSV a XLSX vloží každý název na vlastní řádek a vyprázdní pole oddělovače. Import vytvoří pouze upravitelný seznam. Rozdělení se provádí samostatným příkazem a použije dosavadní kontrolu počtu názvů, kolizí a ochranu původních souborů.

Prošly Go testy a 37 testů transakcí včetně importu UTF-8, UTF-16 a CP1250, českých znaků, CSV s uvozovkami, XLSX se sdílenými řetězci a odmítnutí poškozených vstupů a externího listu. Import je **osmý dokončený implementační krok od společného sestavení**. Autor ho doplnil do schváleného integrovaného EXE.

## 7. prosince 2026 · Názvy výstupů při rozdělení PDF

V nástroji **Rozdělit PDF** lze vložit jeden název na řádek nebo zadat vlastní oddělovač, například znak svislé čáry. Názvy se přiřadí vybraným stránkám v jejich aktuálním pořadí v dokumentu. Aplikace před výběrem složky zkontroluje počet a prázdné položky mezi oddělovači. Přípona PDF se doplní, pokud chybí. Prázdný seznam zachová číslované názvy. Seznam a oddělovač se při přepnutí dokumentu resetují společně s rozsahem.

Před vytvořením výstupů backend ověří názvy pro Windows, duplicity a kolize ve složce. Dále používá existující zápis přes dočasné soubory a ochranu před přepsáním. Prošlo 33 testů transakcí včetně mapování přeuspořádaných stran, zachování šifrování, přípony, režimu s číslováním, ochrany existujících souborů a vrácení dávky při kolizi během zápisu. Prošly Go testy na Linuxu, kompilace testovacího programu Windows x64 a nativní kontrola ve Wine včetně Ctrl+A, Ctrl+V s diakritikou, kontroly počtu před dialogem, vložení po řádcích i vlastního víceznakového oddělovače. Přímá kontrola ve Windows zbývá.

Čítač Codexu je **7 dokončených implementačních kroků od společného sestavení**. Autor si po této samostatné změně výslovně vyžádal pracovní EXE. Návrh ke schválení je nová větev `integration/exe-split-names` s tímto commitem Codexu (včetně opravy výběru samotného textu a dokončených kroků C2.4–C2.9) a `chatgpt/ui-review` na `71c8e32fd3077203615b59dcbe60070781513ba1` (ověřené kroky 290.1–290.4 a 291.1–291.3). Společný předek je `5bfa563a42ec6340253be85bccd13ce04aa69464`. Zkušební výpočet sloučení ukazuje konflikty v tomto předání a v `ui_text_test.go`, kde je nutné zachovat kontroly obou větví a ověřit společný počet katalogových položek. Starší lokálně rozpracovaný strom u předka není zdrojem sestavení. Po schválení vytvořit obnovitelný bod, ověřit společné regrese a vydat ověřený artefakt Windows x64 přes GitHub Actions. [Poslední ověřená CI větev ChatGPT](https://github.com/Liborias/PDF-Blacksmith/actions/runs/47777402190)

Po společném sestavení se podle požadavku autora vrátit k C2.10 **Rozdělit skupinu**.

## 7. prosince 2026 · C2.9 Seskupení grafických objektů na místě

V panelu **Objekty → Akce s objekty** je schválená ikona **Seskupit objekty**. Příkaz vytvoří z nejméně dvou sousedících grafických objektů v pořadí kresby jednu skupinu a ponechá ji vybranou. Zapisuje původní příkazy do běžného Form XObjectu ve stejném místě kresby. Zachová souřadnice, pořadí, stav grafiky, původní zdroje, ořez a průhlednost. Text mezi objekty, hranice strukturovaného obsahu a skrytý či zamčený objekt ukončují souvislý výběr.

Podle vzoru vodítek mají skupiny ve **Vrstvách** výchozí názvy **Skupina 1**, **Skupina 2** a další. Číslo ukládá PDF. Členové jsou odsazení a sbalení mění pouze seznam. Záhlaví vybírá celý objekt skupiny a oko i zámek platí pro celou skupinu. Skupina má vlastní typ v inventáři vedle běžných Form XObjects a skupin průhlednosti. Příkaz Rozdělit skupinu bude samostatná nedestruktivní akce odlišná od smazání skupiny s jejími členy.

Prošly Go testy na Linuxu, kompilace testovacího programu Windows x64, Go testy pro Windows ve Wine a kontroly PDF pro objekty, vrstvy a text. PDFium a Poppler vykreslily testovací PDF před a po seskupení shodně po pixelech. Ghostscript porovnal všechny čtyři desky CMYK se shodným výsledkem. Testy zahrnuly původní JPEG, ICC, masku alfa, ořez, volitelnou vrstvu, transformaci, režim Násobit, sdílený vnořený Form XObject a nedotčenou druhou stránku. Win32 ověření ve Wine pokrylo název a členy ve stromu, sbalení bez změny kresby, oko, zámek, výběr celé skupiny, přesun a historii. Přímá kontrola ve Windows zbývá.

Čítač je **6 dokončených implementačních kroků od společného sestavení**. Další navržený krok C2.10 je **Rozdělit skupinu** u skupin vytvořených tímto příkazem se zachováním všech členů a vzhledu.

## 6. prosince 2026 · C2.8 Jeden krok v pořadí vykreslení

V panelu **Objekty → Akce s objekty** jsou volby **O krok vpřed** a **O krok vzad**. Jediný vybraný grafický objekt se prohodí s bezprostředním sousedem. Volba je aktivní pro dvojici, u které lze zachovat obsah a stav grafiky. Text, hranice značeného obsahu a skrytí nebo zamčení souseda oddělují pořadí. Příkazy jsou během rozpracovaného ořezu neaktivní.

Zápis zachová původní příkazy a reprodukuje příslušný stav transformace, barev, průhlednosti a ořezu. Při místním zápisu se obnoví výřez obou grafik. Pozice původních operátorů udržují výběr i pracovní zámky a viditelnost po přečíslování včetně geometricky shodných objektů. Prošly Go testy na Linuxu, kompilace testovacího programu Windows x64, Go testy pro Windows ve Wine a kontroly PDF pro objekty, vrstvy a text. PDFium i Poppler po pixelech shodně vykreslily ručně přeuspořádanou referenci i původní stav po obráceném posunu. Test PDF zachoval volitelnou vrstvu, nativní CMYK, Form XObject se skupinou průhlednosti, ořezovou masku a druhou stránku. Win32 ověření ve Wine pokrylo dvě postupná překrytí, zachování výběru, hranici u textu, krok vzad a Zpět a Znovu. Přímá kontrola ve Windows zbývá.

Čítač je **5 dokončených implementačních kroků od společného sestavení**. Další navržený krok C2.9 je samostatný příkaz pro seskupení sousedících grafických objektů se zachováním jejich polohy a pořadí vykreslení.

## 6. prosince 2026 · C2.7 Vodorovné a svislé zrcadlení objektů

V panelu **Objekty → Akce s objekty** jsou textové volby **Zrcadlit vodorovně** a **Zrcadlit svisle**. Vodorovná volba zamění levou a pravou stranu v zobrazení, svislá horní a dolní. Více objektů se zrcadlí kolem společného středu výběru a po zápisu zůstávají vybrané podle přemapovaných tokenů. Výběr je grafický a příkazy jsou během rozpracovaného ořezu neaktivní.

Zápis používá transformační matici původních příkazů PDF a zneplatní pouze dotčený výřez. Prošly Go testy na Linuxu, kompilace testovacího programu Windows x64, Go testy pro Windows ve Wine a kontroly PDF pro objekty, vrstvy a text. Testy PDF ověřily vektorové příkazy a barvy, sdílený Form XObject, neporušenou druhou stránku, ořezovou masku i následné obnovení ořezu. Původní JPEG, ICC a maska průhlednosti zůstaly zachované. Neplatný příkaz ani smíšený výběr s textem nebo formulářovým polem nevytvoří pracovní verzi. V okně aplikace ve Wine prošel společný střed dvou objektů, opakování příkazu se stejným výběrem, Zpět a Znovu a svislé zrcadlení na otočené stránce. Přímá kontrola ve Windows zbývá.

Čítač je **4 dokončené implementační kroky od společného sestavení**. Další navržený krok C2.8 je posun vybraného grafického objektu o jednu pozici vpřed nebo vzad v pořadí vykreslení.

## 6. prosince 2026 · C2.6 Vodorovné a svislé zkosení výběru

Alt + tažení prostředního úchytu podél hrany zkosí vybraný text, vektor, obrázek nebo smíšený výběr. Horní a dolní úchyt vedou vodorovné zkosení, levý a pravý úchyt svislé. Protější hrana stojí a pohyb kolmo na hranu se ignoruje. Výpočet respektuje zobrazené otočení strany a omezuje nové přesahy přes její hranice. Tažení bez Alt dále mění rozměr a Alt uvnitř výběru jej přesouvá. Výběry s formulářovými poli používají dosavadní přesun a změnu velikosti. Gesto je v nápovědě Text a Objekty i ve finální mapě zkratek.

Prošly Go testy na Linuxu, kompilace testovacího programu Windows x64, Go testy pro Windows ve Wine a kontroly PDF pro text, vrstvy, objekty a záložky. Kontrola PDF porovnala náhled s uloženým výřezem po pixelech v obou osách a ověřila nezměněné okolní znaky i druhou stránku, vektorovou kresbu a hodnotu neupravovaného formulářového pole. V okně aplikace ve Wine prošel smíšený výběr, Zpět a Znovu, opětovná editace zkoseného textu se zachováním geometrie, svislé zkosení vektoru na otočené stránce i zkosení samostatně vybraného slova v textovém editoru. Přímá kontrola ve Windows zbývá.

Čítač je **3 dokončené implementační kroky od společného sestavení**. Další navržený krok C2.7 je vodorovné a svislé zrcadlení vybraných grafických objektů se zachováním nativní vektorové kresby.

## 6. prosince 2026 · C2.5 Samostatná změna šířky a výšky

Čtyři boční úchyty mění šířku nebo výšku výběru samostatně a drží protější hranu. Rohové úchyty nadále zachovávají poměr stran. Úprava funguje pro samotný text, grafiku a smíšený výběr včetně podporovaných formulářových polí. Náhled překresluje dotčený výřez. PDF zachová nativní znaky a vektorovou kresbu. Při další úpravě textového rámečku se zachová jeho účaří, natočení a zešikmení vzniklé změnou rozměru.

Prošly Go testy na Linuxu, kompilace testovacího programu Windows x64, Go testy pro Windows ve Wine a kontroly PDF pro text a vrstvy. V okně aplikace ve Wine prošel živý vodorovný tah smíšeného výběru, pevná protější hrana, Zpět a Znovu, přepsání roztaženého textu se zachováním geometrie a svislý tah vektorového tvaru na otočené stránce. Přímá kontrola ve Windows zbývá.

Čítač je **2 dokončené implementační kroky od společného sestavení**. Další navržený krok C2.6 je zkosení výběru po vodorovné nebo svislé ose.

## 5. prosince 2026 · C2.4 Posun obsahu šipkami

Běžné šipky při fokusu plátna v režimu šipky pohybují vybraným textem, grafikou nebo smíšeným výběrem o jeden fyzický bod PDF ve směru zobrazení stránky. Výpočet zahrnuje otočení stránky a `UserUnit`. Při psaní šipky pohybují kurzorem. Bez výběru vlevo a vpravo listují, nahoru a dolů posouvají zobrazení. Stisky čekající během úpravy se sečtou a zapíší po obnovení výběru jako další krok historie.

Přesun používá shodnou úpravu nativního PDF jako tažení na plátně. Identifikátory vybraných znaků a kresby se v nové revizi odvozují z pozic příkazů v obsahových streamech. Další stisk proto pokračuje se stejnou kresbou i při přesném překrytí. Zápis mění pracovní kopii a obnovuje rastr dotčeného výřezu. Při potvrzení předchozích změn pořadí stránek se převezme odpovídající pozice cílové strany.

Prošly Go testy na Linuxu a pro Windows x64 ve Wine. Test okna ve Wine ověřil pohyb kurzoru při psaní, pět stisků se zachováním výběru jediného slova, dva posuny vektorového tvaru, Zpět a Znovu, listování bez výběru a jeden bod ve správném směru na otočené stránce s `UserUnit = 2`. Kontroly PDF ověřily přesné opakované přesunutí překrývajících se vektorů, vybraných znaků ve sdíleném Form XObjectu, zachování hodnot formulářového pole, neporušenou další stranu a syntaxi PDF. Přímá kontrola ve Windows zbývá.

Čítač je **1 dokončený implementační krok od společného sestavení**. Další navržený krok C2.5 jsou boční úchyty pro samostatnou změnu šířky a výšky. Ověřit následnou editaci textu, nezměněný protější okraj, otočené stránky a Zpět a Znovu.

## 5. prosince 2026 · Oprava výběru samotného textu po společném sestavení

Ve společném EXE `51f4b48` byly rohové a otočný úchyt omezeny na současný výběr textu a grafiky. Výběr znaků v nativním textovém poli teď používá stejnou transformaci PDF. Rohy mění velikost proporcionálně a kruhový úchyt otáčí výběr. Pouhý textový kurzor úchyty nezobrazuje. Přepnutí nástroje zachová hotový výběr. Při potvrzení rozepsané úpravy se rozsah obnoví podle identifikátoru zapsaného textového rámečku a shodného znovu načteného obsahu. Náhled separací úchyty skryje a po návratu je výběr k dispozici.

Go testy prošly na Linuxu a pro Windows x64 ve Wine. Ve zkušebním běhu kódu společného sestavení s touto opravou prošel výběr slova uvnitř jednoho textového příkazu při přepnutí mezi Textem, Zobrazením, Separacemi a Objekty. Po tažení úchytů prošly kontroly nativního textu, sousedního obsahu, druhé strany a syntaxe PDF. Výběr se zachoval i při potvrzení tučného řezu změnou nástroje. Prošly také kontroly textových rámečků, smíšených transformací a vodítek včetně Zpět, Znovu, tisku a náhledu separací.

Jde o opravu C2.3 po ověřeném společném sestavení. Do čítače dalších implementačních kroků se nezapočítává. Pracovní EXE pro stažení zůstává revize `51f4b48`. [Společné sestavení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/47395686805)

## 4. prosince 2026 · Společné pracovní EXE Windows x64

Sestavovací revize `51f4b48da92b535bcb4b57ee7d8fb55fc6afb8f2` obsahuje ověřené sloučení vodítek ChatGPT, typografie C1 a transformací smíšeného výběru C2.1–C2.3. GitHub Actions dokončil sestavení a ze staženého souboru prošly ve Wine kontroly okna, 107 exportních testů a OCR. Oba kontrolní součty souhlasí. Tato revize je výchozím bodem dalšího počítání kroků pro společné sestavení. [Záznam integrace a ověření](INTEGRACE_VODITKA_C2_3.md)

Soubor `PDFBlacksmith-review-51f4b48da92b.exe` je v archivu GitHub Actions dostupném do 3. ledna 2027 v 19:16 SEČ. [Stažení ZIP](https://github.com/Liborias/PDF-Blacksmith/actions/runs/47395686805/artifacts/15872673837)

## 3. prosince 2026 · Společný stav vodítek a C2.3

Ověřené sloučení `0399b7af854d0af87251a913c2cbe9fb199f772c` spojuje ChatGPT `9f0602f` a Codex `5bfa563`. Ve Wine je ověřené zachování vodítka po otočení, po Zpět i po Znovu. Prošlo všech 107 exportních testů i pixelové kontroly tisku a separací. Zveřejňuje se zdrojový stav na integrační větvi. Pracovní EXE bude samostatný krok podle koordinačního postupu. Čítače zůstávají 3 za Codex a 13 za ChatGPT. [Záznam integrace](INTEGRACE_VODITKA_C2_3.md)

## 3. prosince 2026 · C2.3 Otáčení smíšeného výběru

Kruhový úchyt u rámečku otáčí text a objekty kolem společného středu. Čtečka používá stejnou transformaci pro živý výřez i výsledné PDF. Zápis zachová nativní text, vektorovou kresbu a vzhled podtržení a přeškrtnutí. Otočený text lze dál upravovat ve vodorovném textovém poli, po potvrzení se zapíše pod původním úhlem. Výběr s formulářovým polem má dostupný přesun a změnu velikosti, kruhový úchyt se u něj nezobrazuje.

Kontroly PDF ověřují otočení o 37,25°, otočené zobrazení stránky, shodu náhledu s uloženým výřezem, zachování sousedních znaků a druhé stránky, dekorace a přepsání otočeného odstavce. Poppler nezávisle přečetl celý text s otočeným prostředním znakem. Go testy prošly na Linuxu a pro Windows x64 ve Wine. Testy okna ve Wine ověřily otáčení, Zpět a Znovu, přepsání otočeného textu se zachováním úhlu a účaří a regresi přesunu a změny velikosti.

Čítač Codexu je **3 od posledního ověřeného EXE**. Návrh pro příští integrační krok je aktualizovat schválený rozsah z `c69a5e2` na tento dokončený stav včetně změny velikosti C2.2 a rotace C2.3. Základ ChatGPT zůstává `9f0602f`, novější záznamy ChatGPT mění pouze dokumentaci. Společný předek je `d01753b` a draft PR #3 hlásí konflikty. Po schválení rozsahu použít existující integrační větev `integration/exe-guides-c1-c2-1` a ověřit společný stav před případným sestavením. [Integrační zadání](https://github.com/Liborias/PDF-Blacksmith/blob/chatgpt/ui-review/docs/pracovni/chatgpt/CODEX_INTEGRATION_TASK.md)

## 3. prosince 2026 · C2.2 Proporcionální změna velikosti smíšeného výběru

Společný rámeček textu a objektů má čtyři rohové úchyty s diagonálním kurzorem. Tažení drží protější roh a poměr stran, bez převrácení a v hranicích stránky. Tažení za obsah dál přesouvá výběr. Pouhé kliknutí na úchyt nezapisuje změnu. Živý náhled zpracovává stejnou geometrii jako zápis a překresluje dotčený výřez. PDF zachová písmo, vektorové příkazy, pořadí kresby a hodnoty podporovaných polí. Úplně vybraný textový rámeček zachová odstavce a přepočte jejich rozměry a odsazení. U podtržených a přeškrtnutých úseků je třeba vybrat celý úsek, stejně jako při přesunu.

Go testy a okno Windows x64 ve Wine ověřují čtyři rohy, otočené zobrazení, živé tažení, zápis, Zpět a Znovu. Kontroly PDF zahrnují částečný výběr znaků, nezměněný sousední text a stránku, vektorovou geometrii, průhlednost, formulářové pole, podtržení a přeškrtnutí i opětovnou úpravu uloženého odstavce. Poppler nezávisle potvrdil 150% měřítko a původní polohu sousedního řádku.

Čítač Codexu je **2 od posledního ověřeného EXE**. Další navržený krok C2.3 je rotace smíšeného výběru kolem středu rámečku s živým náhledem a ověřením nativního zápisu. Podmínky společného sestavení platí podle [koordinačního postupu](https://github.com/Liborias/PDF-Blacksmith/blob/chatgpt/ui-review/docs/pracovni/chatgpt/BUILD_COORDINATION.md).

## 3. prosince 2026 · C2.1 Pořadí vykreslení při tažení

Schválená oprava používá pro náhled stejný přesun PDF jako zápis. PDFium vykreslí výřez kolem původní a nové polohy oříznutý na viditelnou část stránky. Náhled respektuje překrytí, ořez a průhlednost. Čtečka má jeden požadavek popředí a po jeho dokončení zpracuje aktuální polohu kurzoru. První snímek dočasně zastupuje obrys. Po puštění zůstane poslední hotový snímek viditelný do aktualizace příslušných dlaždic. Výslovná volba seskupit samostatné objekty při puštění používá dosavadní pořadí kresby skupiny.

Go testy prošly na Linuxu a pro Windows x64 ve Wine. Test okna ve Wine ověřil několik poloh v rámci jediného tažení smíšeného výběru, překrytí v cíli před puštěním i po něm, nezměněnou druhou stránku, integritu PDF, editovatelný text a Zpět a Znovu. Regrese porovnává výřez s uloženým PDF po pixelech při otočení a zahrnuje neprůhledné překrytí, průhlednost, Násobit, ořez, částečný výběr znaků a formulářové pole. Prošly také kontroly textu, objektů a záložek. Na šesti stránkách 72stránkového katalogu o velikosti 50 MB vyšel medián pěti výřezů o velikosti 437 × 354 px na 20–26 ms podle stránky v testu Python/PDFium na Linuxu.

Čítač Codexu je **1 od posledního ověřeného EXE**. Další pracovní EXE až na konci uceleného bloku a nejdříve po osmi dokončených implementačních krocích. Před sestavením ověřit aktuální větve a jejich CI, načíst START/HANDOFF z větve ChatGPT, předložit rozsah integrace ke schválení, vytvořit obnovitelný bod a sestavit ze společného ověřeného commitu. V předání zaznamenat zdrojová SHA, integrační SHA, testy a výjimky. [Závazný koordinační postup](https://github.com/Liborias/PDF-Blacksmith/blob/chatgpt/ui-review/docs/pracovni/chatgpt/BUILD_COORDINATION.md)

Další navržený krok C2.2 je společný transformační rámeček s rohovými úchyty pro proporcionální změnu velikosti smíšeného výběru na jedné stránce. Ověřit editovatelný text, vektorovou kresbu a Zpět a Znovu. Rotace a další transformace navážou samostatně.

## 3. prosince 2026 · Pracovní sestavení Windows x64 po typografii C1

Schválené sestavení zahrnuje devět dokončených kroků C1 na větvi `codex/ui-palette-v6`. Zdroj funkcí je commit `d2465b6d4d10ff6efa34757bd6d7f14edd2fe64e`. Sestavovací commit `7a4531e64ebc39345f379025cd585ab7203a30ff` přidal spouštěcí soubor Codexu do existujícího workflow `review-build.yml`. Go testy a sestavení Windows x64 přes `build.sh` prošly. [Běh GitHub Actions 47112451132](https://github.com/Liborias/PDF-Blacksmith/actions/runs/47112451132)

ZIP obsahuje `PDFBlacksmith-review-7a4531e64ebc.exe`, `SHA256SUMS.txt`, `BUILD_INFO.txt` a licenci ikon Lucide. GitHub uvádí 76 748 371 bajtů a dostupnost do 2. ledna 2027 ve 14:08 SEČ. [Stažení ZIP](https://github.com/Liborias/PDF-Blacksmith/actions/runs/47112451132/artifacts/15722646920)

- SHA-256 souboru EXE je `3805653291af7b0297d6e2397a668113a53136f72fd1354fd53edf4861cde5d5`.
- SHA-256 archivu ZIP je `9c7bda8010ffe4f96961b7f321f0d086fa5764c790d3303927571bbb0ada6b60`.

Stažený archiv prošel ověřením obou součtů, souboru `BUILD_INFO.txt` i formátu EXE pro Windows x64 s grafickým rozhraním. Ze staženého EXE se ve Wine podařilo otevřít PDF, změnit odsazení, vrátit i zopakovat úpravu a po novém otevření přečíst uložené hodnoty. Zabalené moduly Pythonu a JSON soubory odpovídají zdrojovému stromu sestavení. S přibaleným Pythonem a Ghostscriptem 10.08.0 prošlo všech 107 exportních testů. Ověřením sestavení se čítač implementačních kroků Codexu vrací na nulu.

Další navržený krok je audit přesunu a transformací smíšeného výběru textu a objektů v bloku C2.

## 3. prosince 2026 · C1.9 Odsazení odstavce

Schválená dávka navazuje na mezery před a za odstavcem v commitu `eed38e1`. **Text → Pokročilé nastavení odstavce** nabízí odsazení zleva a zprava od 0 do 80 mm a relativní odsazení prvního řádku od −40 do 40 mm. Šipky podle HTML v3.26 mění levé odsazení po 5 mm. Bez výběru se upraví odstavec pod kurzorem. Smíšená hodnota se značí pomlčkou.

RichEdit používá vlastní metriky prvního a dalších řádků. Změna jedné hodnoty zachová ostatní metriky vybraných odstavců. Při ukládání se zalomení a zarovnání počítají z dostupné šířky každého řádku. `PBParagraphIndents` uchovává odsazení i u prázdných odstavců. Předchozí značka `PBParagraphSpacing` uchovává svislé odstupy. Zápis odmítne odsazení, které vyčerpá šířku textového rámečku.

Kontrola PDF ověřuje smíšené formátování, otočenou stránku, předsazení, zarovnání do bloku, opakovaný zápis a odmítnutí hodnot mimo rozsah. Poppler potvrdil polohu prvního řádku a společný pravý okraj zalomených řádků. V aplikaci ve Wine prošel smíšený výběr, šipky po 5 mm, Zpět a Znovu, znovuotevření a vynulování po kliknutí mimo pole u pevného rámečku i volného textu. Prošly Go testy pro Linux a Windows ve Wine, PDF kontroly textu, objektů, vrstev, vykreslení a záložek a všech 107 exportních testů.

Další navržený krok je sestavení pracovního Windows EXE pro dokončený blok profesionální typografie a ověření artefaktu na GitHubu.

## 3. prosince 2026 · C1.8 Mezery před a za odstavcem

Schválená dávka navazuje na zarovnání do bloku v commitu `f111a31`. **Text → Pokročilé nastavení odstavce** nabízí mezery před a za odstavcem v rozsahu 0 až 120 bodů se schválenou ikonou `i-paragraph_spacing`. Hodnota platí pro odstavce ve výběru nebo pro odstavec pod kurzorem. Smíšený výběr se značí pomlčkou. Enter nebo odchod z pole zapíše jeden krok historie.

RichEdit používá vlastní formátování odstavců. V PDF tvoří mezeru mezi dvěma odstavci součet hodnoty za prvním a před druhým. Běžné řádkování uvnitř odstavce určuje samostatná volba. Zapisovač uloží rozestupy a výchozí polohu účaří do značek textového rámečku. Znovuotevření dohledá také prázdné odstavce a použije uložené rozestupy jednou.

Test PDF ověřuje samostatné hodnoty, prázdné a automaticky zalomené řádky, otočenou stránku, opakovaný zápis a odmítnutí hodnot mimo rozsah či sazby mimo stránku. Poppler potvrdil přesné posuny a shodnou polohu po novém zápisu. V aplikaci ve Wine prošel smíšený výběr, Zpět a Znovu v editoru i nad dokumentem, znovuotevření s koncovým prázdným odstavcem a vynulování po kliknutí mimo pole u pevného rámečku i volného textu. Prošly Go testy pro Linux a Windows ve Wine, PDF kontroly textu, objektů, vrstev, vykreslení a záložek a všech 107 exportních testů.

Další navržená dávka C1 je odsazení odstavce zleva, zprava a na prvním řádku. Pracovní EXE se řídí pravidlem dokončeného úkolu a nejméně osmi dokončených implementačních kroků.

## 3. prosince 2026 · C1.7 Zarovnání do bloku

Schválená dávka navazuje na mezery mezi slovy v commitu `8ffdcf0`. Stávající tlačítko **Zarovnat do bloku** a zkratka **Ctrl+J** používají celý prostor pevného rámečku pro řádky vzniklé automatickým zalomením. Každá vnitřní mezera mezi slovy dostane stejný přírůstek. Poslední řádky odstavců a řádky s jediným slovem mají přirozený rozestup. Koncové mezery se uchovají v uloženém textu.

Doplněná šířka se zapíše jako posun `TJ` v příslušném úseku a zohlední `Tz`. Ruční rozestup `PBWordSpacing` se při opětovné editaci načte samostatně. Pevný rámeček se v editoru skládá podle uložených řádků a odstavců. Při čtení vlastních bloků se z kódů CID obnoví explicitní mezery, které PDFium vynechalo v textové vrstvě.

Kontrola PDF ověřuje oba vnitřní rozestupy, opakovanou mezeru, smíšené formátování, otočenou stránku, konec odstavce, prázdný řádek a uložení po opětovném otevření. Poppler nezávisle potvrdil stejné přírůstky uvnitř řádku. V aplikaci ve Wine prošlo Ctrl+J, Zpět a Znovu, znovuotevření a další úprava se shodnou polohou slov na zarovnaném řádku. Prošly Go testy pro Linux a Windows ve Wine, PDF kontroly textu, objektů, vrstev, vykreslení a záložek a všech 107 exportních testů.

Další navržená dávka C1 jsou mezery před a za odstavcem. Pracovní EXE se řídí pravidlem dokončeného úkolu a nejméně osmi dokončených implementačních kroků.

## 2. prosince 2026 · C1.6 Mezery mezi slovy

Schválená dávka navazuje na šířku znaků v commitu `41bd10f`. **Text → Pokročilá typografie → Mezery mezi slovy (pt)** používá původní ikonu `i-word_spacing` z HTML v3.26. Rozsah je −5 až 40 bodů, nula obnoví běžný rozestup. Bez výběru se mění celý aktivní rámeček. Smíšený výběr se značí pomlčkou. Přesná kresba a zalomení se projeví po potvrzení úpravy.

Do PDF se mezery pro vložené fonty CID zapisují jako posun `TJ` u skutečného kódu mezery a normalizují se podle `Tz`. Značka `PBWordSpacing` uchovává ruční rozestup pro další editaci. U externích jednoduchých fontů se v podporovaném rozsahu čte `Tw`. PDFium může samostatný znak mezery z textové vrstvy vynechat, proto se v uložených blocích obnoví jeho geometrie z kódu fontu. Šířka znaků a proklad písmen mají vlastní nastavení.

Test PDF ověřuje desetinné a záporné hodnoty, zalomení v pevném rámečku, samostatně formátovanou mezeru, otočenou stránku, podtržení, návrat na nulu a odmítnutí hodnoty mimo rozsah. Poppler nezávisle potvrdil očekávaný posun při 150% šířce znaků. V okně aplikace ve Wine prošel smíšený výběr, Zpět a Znovu pro celou desetinnou hodnotu, opětovné otevření v samostatné instanci a vynulování jediné mezery kliknutím mimo pole. Prošly Go testy pro Linux a Windows ve Wine, PDF kontroly textu, objektů, vrstev, vykreslení a záložek a všech 107 exportních testů.

Další navržená dávka C1 je zarovnání do bloku s rozdělením mezer mezi slova na zalomených řádcích. Pracovní EXE se řídí pravidlem dokončeného úkolu a nejméně osmi dokončených implementačních kroků.

## 2. prosince 2026 · C1.5 Šířka znaků

Schválená dávka navazuje na posun účaří v commitu `5496396`. **Text → Pokročilá typografie → Šířka znaků (%)** přijímá hodnoty od 50 do 200 %. Šipka nabízí předvolby. Hodnota 100 % obnoví základní šířku. Prázdný výběr znamená celý aktivní rámeček a u smíšeného výběru se zobrazuje pomlčka. V přímé editaci nese hodnotu nativní styl znaků. Přesná kresba se zobrazí po potvrzení úpravy.

Zapisovač PDF používá `Tz`. Zalamování, podtržení a přeškrtnutí vycházejí ze skutečných šířek. Geometrie pevného rámečku a proklad zůstávají samostatné hodnoty. Při dalším otevření se podporované měřítko čte ze skutečného stavu PDF včetně form XObjectů. Při obnově vloženého písma se stejný faktor nepropisuje do křivek fontu podruhé.

Kontrola PDF zahrnuje zúžení na 75 %, rozšíření na 150 %, návrat vybraného úseku na 100 %, proklad při otočeném rámečku, zalamování ve stejném pevném rámečku a odmítnutí hodnoty mimo rozsah. Poppler nezávisle potvrdil poměr vykreslených šířek. V okně aplikace ve Wine prošlo zadání vlastní hodnoty, výběr předvolby klávesnicí, smíšený výběr, Zpět a Znovu, znovuotevření v samostatné instanci a obnovení 100 % u jednoho znaku. Prošly Go testy pro Linux a Windows ve Wine, PDF kontroly textu, objektů, vrstev, vykreslení a záložek a všech 107 exportních testů.

Další navržená dávka C1 jsou mezery mezi slovy. Pracovní EXE se řídí pravidlem dokončeného úkolu a nejméně osmi dokončených implementačních kroků.

## 2. prosince 2026 · C1.4 Posun účaří

Schválená dávka navazuje na kapitálky v commitu `8dd0f98`. **Text → Pokročilá typografie → Posun účaří (pt)** používá původní symbol `i-baseline_up` z HTML v3.26. Rozsah je −20 až +20 pt. Kladná hodnota znaky zvedá, záporná je snižuje a nula ruší ruční posun. Smíšená hodnota se ukazuje jako pomlčka. Stejně jako u dalších voleb prázdný výběr znamená celý aktivní rámeček.

Ruční posun je vlastnost znaků. Uložené PDF používá `Ts` pro součet ručního posunu a posunu indexu. Značka `PBBaselineShift` uchovává ruční hodnotu odděleně, aby se při opětovné úpravě nepřičetla podruhé. Popis řádku vychází ze společného účaří a viditelný výběr vychází z polohy posunutých znaků. Nastavení se znovu načte u posunů vytvořených Blacksmith.

Kontrola PDF zahrnuje kladné i záporné desetinné hodnoty, index společně s kapitálkami, otočenou stránku, vynulování vybraného znaku, nedotčenou sousední stránku a odmítnutí hodnoty mimo rozsah. Poppler potvrzuje vykreslení ve stejných souřadnicích. V okně aplikace ve Wine prošel smíšený výběr, Zpět a Znovu, znovuotevření v samostatné instanci a vynulování posunu u jediného znaku. RichEdit ve Wine při psaní vykresluje automatický posun indexu přednostně. Přesný součet je vidět na stránce po potvrzení úpravy. Prošly Go testy pro Linux a Windows ve Wine, PDF kontroly textu, objektů, vrstev, vykreslení a záložek a všech 107 exportních testů.

Další navržená dávka C1 je vodorovné měřítko znaků. Pracovní EXE se řídí pravidlem dokončeného úkolu a nejméně osmi dokončených implementačních kroků.

## 2. prosince 2026 · C1.3 Kapitálky

Schválená dávka navazuje na indexy v commitu `b58f18a`. **Text → Pokročilá typografie → Kapitálky** používá původní symbol `i-small_caps` z HTML v3.26. Volba působí na označené znaky nebo na celý aktivní rámeček při prázdném výběru. Smíšený výběr používá stávající značku palety.

Zapisovač PDF vybírá jednoduchou záměnu OpenType `smcp` v písmu a výchozím jazyce příslušného skriptu. Kde tvar chybí, použije dostupné velké písmeno v 80 % velikosti. U znaků bez odpovídajícího samostatného velkého písmene zachová původní tvar. Šířka se odvozuje z použitého glyfu. Mapování ToUnicode zajišťuje původní znaky. Při dalším otevření aplikace obnoví základní mapování vloženého písma i přepínač pro jednotlivé úseky. V editoru RichEdit se tvar projeví v kresbě stránky po potvrzení úpravy. [Dokumentace RichEdit](https://learn.microsoft.com/windows/win32/api/richedit/ns-richedit-charformat2w)

Test PDF ověřuje nativní záměnu OpenType přes rozšiřující lookup, syntetický tvar, různé varianty téhož znaku ve stejném písmu, českou diakritiku, zachování dostupného párového písmene u staršího PDF a návrat ke skutečným malým písmenům po otevření zapsaného PDF. Noto Serif poskytl vlastní tvary a Poppler extrahoval původní český text. V okně aplikace ve Wine prošel smíšený výběr, Zpět a Znovu, znovuotevření v samostatné instanci a vypnutí kapitálek pro část slova. Prošly Go testy pro Linux a Windows ve Wine, PDF kontroly textu, objektů, vrstev, vykreslení a záložek a všech 107 exportních testů.

Další navržená dávka C1 je samostatný posun účaří. Pracovní EXE se řídí pravidlem dokončeného úkolu a nejméně osmi dokončených implementačních kroků.

## 2. prosince 2026 · C1.2 Horní a dolní index

Schválená dávka navazuje na přeškrtnutí v commitu `9bde43d`. **Text → Pokročilá typografie** používá původní symboly `i-superscript` a `i-subscript` z HTML v3.26. Volba působí na označené znaky nebo na celý aktivní rámeček při prázdném výběru. Horní a dolní index se navzájem vylučují. Opakované stisknutí aktivní volby vrací znaky na účaří. Smíšený výběr používá stávající značku palety.

RichEdit nese index jako vlastnost úseku. PDF používá `Tf` a `Ts` a uchovává logický druh indexu ve značce úseku. Výchozí velikost je 75 % a posun je +32 % pro horní nebo −20 % pro dolní index. Při dalším otevření se pro sestavení řádků použije společné účaří, pro výběr zůstává směrodatná viditelná geometrie znaků. Podtržení a přeškrtnutí sledují posunuté znaky. Editor rozpoznává indexy vytvořené aplikací podle její značky v PDF.

Test PDF ověřuje oba indexy na otočené stránce, zalomení, zachování přeškrtnutí, další editaci a kontrolu ostatních stran. Poppler potvrdil vykreslení a čtení obou znaků. Test skutečného okna ve Wine ověřil různé indexy v jednom řádku, smíšený stav, Zpět a Znovu, obnovení při otevření PDF v nové instanci a uložení po návratu vybraného znaku na účaří. Prošly Go testy pro Linux a Windows ve Wine, PDF kontroly textu, objektů, vrstev a vykreslení a všech 107 exportních testů.

Další navržená dávka C1 jsou kapitálky přes OpenType a ověření zachování znaků a fontu po uložení. Pracovní EXE se řídí pravidlem dokončeného úkolu a nejméně osmi dokončených implementačních kroků.

## 2. prosince 2026 · C1.1 Přeškrtnutí

Schválená dávka vychází ze sloučení `961218c`. **Text → Typografie → Přeškrtnutí** používá původní symbol `i-strikethrough` z HTML v3.26, paletu aplikace a české a anglické popisky. Volba pracuje s vybranými znaky nebo s celým aktivním rámečkem při prázdném výběru. U smíšeného výběru se používá stejná značka jako u ostatních stylů.

RichEdit ukládá přeškrtnutí jako samostatnou vlastnost úseku. PDF obsahuje vektorovou čáru stejné barvy jako text. Při dalším otevření se načte příznak z vlastní značky PDF. Úprava části slova ponechá odpovídající části původní čáry i polohu zbylých znaků. Přehled objektů nevyděluje čáru z textu. Přesun vyžaduje celý přeškrtnutý úsek. Čáry z jiných PDF se načítají jako původní grafika.

Rozšířený test textu ověřuje české znaky, podtržení současně s přeškrtnutím, částečnou úpravu po opětovném otevření, přesun celého úseku a neporušenou sousední stránku. Prošly Go testy pro Linux a Windows ve Wine, PDF kontroly textu, objektů, vrstev a vykreslení a všech 107 exportních testů. Poppler nezávisle potvrdil kresbu v očekávaném rozsahu. Test skutečného okna ve Wine ověřil tlačítko, smíšený stav, Zpět a Znovu v editoru i po zápisu úpravy, otevření zapsaného PDF v nové instanci a vypnutí přeškrtnutí uvnitř dříve označeného úseku.

Pracovní EXE se řídí pravidlem dokončeného úkolu a nejméně osmi dokončených implementačních kroků. Pro další dávku C1 navrhnout společný návratový zápis a čtení horního a dolního indexu. Samostatnou volbu posunu účaří posoudit podle podpory původních textových operátorů PDF.

## 2. prosince 2026 · Pracovní viditelnost a zámky

Funkční blok je v commitu [`fc230cb`](https://github.com/Liborias/PDF-Blacksmith/commit/fc230cb) na větvi `codex/ui-palette-v6`. Navazuje na přehled PDF vrstev a objektů z commitu `89a7c4c`.

- Oko skryje dostupnou grafiku, skupinu nebo existující formulářové pole na hlavní úrovni. Pracovní zámek vyřadí tyto položky a dostupné textové objekty z výběru. Stav je oddělený podle dokumentu a stránky.
- Změna viditelnosti obnovuje dotčenou stránku a její miniaturu. Běžné úpravy objektů a textu přenášejí stav na jednoznačně identifikované položky. Po změně struktury nebo při nejednoznačné identitě je nutné pracovní volbu nastavit znovu. U vnořeného textu se skrytou sousední skupinou se při tažení používá obrys.
- Oddělením pracovního náhledu od zapisovaného PDF zůstává stav vrstev uložený v PDF směrodatný pro separace, tisk a export. Samostatné přepínání původních OCG, oko pro jednotlivý text a návrh formulářů F1 mají vlastní rozsah.

### Ověření

- Na obou kódech prošly Go testy a PDF kontroly inventury, vykreslení, objektů, textu a záložek. Integrační kopie prošla i Go testy pro Windows ve Wine.
- GUI testy ve Wine ověřily skrytí, obnovení, ochranu výběru zámkem a stav po návratu na stránku. Prošel skutečný přesun sousedního vektoru do pracovní kopie včetně Zpět a Znovu. Integrační kopie prošla také sekvencí A/B/A pro stav skupiny a pixely miniatur. Původní PDF zůstalo bajtově shodné.
- Na integrační kopii prošlo všech 107 testů bezpečného exportu s pikepdf 10.18.2 a Ghostscriptem 10.08.0 ve Wine. Samostatná kontrola porovnala shodný separační a tiskový rastr s aktivním pracovním skrytím a bez něj. Schválená prostá kopie byla bajtově shodná s originálem. Fyzický tisk a konkrétní ovladače čekají na ověření.

### Zkušební integrace

Samostatný lokální commit `540b9b6667902728adc46a8f05bef563e269d33b` vychází z `chatgpt/ui-review` na `d01753be63e0bed719245b559d0376f8b62731d8`. Používá její rozložení, popisky a stavové ikony a přidává ovládání oka a zámku k dostupným objektům. V balení zůstávají všechny moduly bezpečného exportu.

Při zkoušce přesunu se objevil přechod do panelu Výsledky při programové obnově vyhledávacího pole. V integrační kopii používá obnova dotazu v cestách změny PDF existující `setSearchInputs`. Starší test záložek na výchozím commitu selhal na chybějícím schválení zdroje. Integrační test volá export se schválením zdroje i cíle stejně jako aplikace a ověřuje zachování záložek.

[Integrační patch](pracovni-viditelnost-integrace.patch.gz) má SHA-256 `8b454be60e5f0e8fc7172d292156f3031baef3e1001e4ded4701de8021eda2d6`. Kontrolní aplikace v odděleném Git indexu na commit `d01753b` vytvořila přesně stejný strom jako lokální integrační commit. Před případným použitím ověřit aktuální HEAD větve ChatGPT a znovu prověřit novější změny.

Po schválení bylo [PR #2](https://github.com/Liborias/PDF-Blacksmith/pull/2) sloučeno do `codex/ui-palette-v6`. Výsledný zdrojový strom se shoduje s ověřeným integračním commitem. V nové pracovní kopii znovu prošly Go testy pro Linux a Windows, PDF kontroly inventury, vrstev, objektů, textu a záložek a všech 107 exportních testů. Ověření používalo testovací binárku a dostupný runtime. V této dávce vznikl druhý funkční blok Codexu od posledního vydání 4B6. Pracovní EXE se řídí pravidlem dokončeného úkolu a nejméně osmi dokončených implementačních kroků. Čítač větve ChatGPT se vede zvlášť.

## 24. 12. 2026 · Společný milník 297–298 ověřen
[ZIP pro Windows x64](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51533695417/artifacts/17745968374) do 23. 1. 2027 08:14 SEČ. PDFBlacksmith-review-a9849f9d8eec.exe, SHA-256 f431c4d1cbef5477cf7e7e8ea2a65083d084d2facaa4ed47a4c2cec62192c604.
UI da2eac980333bda40497afc170d99d198c64c386, Codex 40a1b3e77c30d9a11f0000268492f342dee4b4eb, společný základ 3bb65160e2a420ab8a6b6be42933a7e2ca56e1ea. Integrace 019de9c4b2bf604807b114d133150fabb63e7c32, oprava 3af372f5c163d9b81ba6e9d54eae4136e12be996, sestavení a9849f9d8eec93b75fc4e4a764ed015432eba453 na integration/exe-text-groups. Pro další společné EXE vycházet z této větve. Pracovní větve zůstávají oddělené.
297 živá editace a 298 skupiny v rozsahu 298.2. Společná historie výběru mohla při chybějící stránce objektů převzít starý text. Ochrana a rozšířený test jsou pouze na integraci, zachovat při dalším vývoji. Go, lokální testy textu, objektů a vrstev, export 51425329704 a po opravě RichEdit a skupiny 51425798214 prošly. [Kontrola sestavení](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51533695417) ověřila stažený balíček, moduly, 172/172 testů PDF, skupiny, rozdělení a tři režimy separací. Oba čítače 0/8. Bez veřejného vydání.
Další krok je ruční ověření živého přepisu, Ctrl+G, přesunu, historie, uložení a Ctrl+U po otevření na vlastním PDF. Tento ruční průchod není ověřen.

## 24. 12. 2026 · Společné ověřovací EXE 297.5–7 a 298.5

Autor schválil výjimku z intervalu i konkrétní integraci. Oba čítače 0/8. [ZIP pro Windows x64](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51551625829/artifacts/17753092701) do 23. 1. 2027 10:05 SEČ. PDFBlacksmith-review-5220bd6bb396.exe, SHA-256 558fd254ce727dd6dc9a401e8a6661000e72a6f34617bcb12d87a228b244f342.
UI b7625b5210ba98a06eab35f2b0c0e87426d1f01e, Codex 40a1b3e77c30d9a11f0000268492f342dee4b4eb obsažen v základu 1922920578e0136123492ac4ac8ba81e88de6e71 se zálohou backup/before-text-fixes-19229205. Integrace e648112106d30913cc5a0689045557736b2bdb3d, sestavení 5220bd6bb396dea3e9a94e07dd7235103fd91d0e. Příště vycházet z integration/exe-text-fixes. Kód obou pracovních větví a main zůstal oddělený.
Zachovány transformace výběru a ochrana neúplné stránky. Opravy dědění stylu, překreslování a polohy kurzoru při přechodu mezi bloky, seskupování celého titulku ve Form s obrázkem a nesousedících objektů. Vybrané objekty se mohou přesunout dopředu, rozdělení původní pořadí neobnoví. Platí omezení 298.5. Soukromá stránka XERIS ověřena jen lokálně přes engine včetně posunu, uložení, otevření a rozdělení.
Ověřena shoda 29 souborů s lokální kopií. Windows 51551188266 a export 51551188280 prošly. [Kontrola staženého balíčku](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51551625829) ověřila SHA-256, moduly, 172/172 regresí PDF, skupiny, rozdělení a tři režimy separací. Bez veřejného vydání. F1 pozastaveno.

### Další krok
Ruční průchod v tomto EXE zatím neověřen. Opakovaně střídat různě velké texty, kliknout dovnitř a psát, sledovat font, velikost, účaří kurzoru a blikání. Ověřit XERIS a obrázek přes Ctrl+G, nástroj Objekt i Vrstvy, přesun, historii, uložení, otevření a Ctrl+U.

## 24. 12. 2026 · Ověřené společné EXE 297.8–9 a 298.6–7

[ZIP pro Windows x64](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51595366178/artifacts/17770633926) do 23. 1. 2027 14:33 SEČ. PDFBlacksmith-review-60ff82f72960.exe, SHA-256 5ed87f6044f77be498c9247a5bda21ccc62c3d384fe65831ee23f8527ae20eae.
Autor schválil výjimku a integraci. Oba čítače 0/8. UI bb654674d54e1473d749b78e4953e3a2583c0151, Codex 40a1b3e77c30d9a11f0000268492f342dee4b4eb obsažen v základu 2d8eb46735c7327dc03893cd55b17868a2b75aa9 se zálohou backup/before-viewport-2d8eb467. Integrace 1b38f11b3ef8e9278a625d094c7f2186041f30bd, sestavení 60ff82f72960a0983eb5bf8a195d12fa9d26f68e. Příště vycházet z integration/exe-text-viewport. Bez změny kódu pracovních větví nebo main, bez veřejného vydání. F1 zůstává pozastaveno.
Zahrnuto dědění písma ze slova, dvojklik, ořez editoru, směrování výběru vnořeného textu na skupinu a testy 221 %. Zachovány ovládací úchyty, transformace výběru a pořadí členů skupiny. Ověřena shoda 22 změněných souborů s místním stromem, Go a překlad testů Windows x64. Lokální vzorek XERIS po přesunu, uložení a otevření, rozdělení a osm střídavých úprav textů prošly. Windows 51594938996 prošlo 26/26, export 51594939013 prošlo 172/172. [Kontrola staženého balíčku](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51595366178) ověřila kontrolní součet, přibalené moduly, 172/172 regresí PDF, textové a smíšené skupiny, rozdělení souboru a tři režimy separací.

### Další krok
Ruční zkouška v této verzi na uživatelském PDF při 221 % a běžném DPI. Střídat Ceník a sousední řádky, prověřit řez, polohu kurzoru, dvojklik a přechod přes okraj horní lišty. U XERIS prověřit výběr přes titulek, obrázek a Vrstvy, přesun a znovuotevření. Nativní test používá skrytý editor a syntetické řádky, ruční průchod není potvrzen.

## 24. 12. 2026 · Společné ověřovací EXE 297.10

[ZIP pro Windows x64](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51610458541/artifacts/17777933912) do 23. 1. 2027 16:03 SEČ. PDFBlacksmith-review-6287bd3a2686.exe, SHA-256 84055f322e5925a23297b3e9a5b54108bc667a83a24e52f1036db3872c089bc1.
Na výslovnou žádost o mimořádné EXE pro 297.10 při 0/8 použita samostatná sestavovací větev integration/exe-text-baseline ze společné e126561cc01e7fd78e1d4f436bf494044b61dbcc včetně Codexu 40a1b3e77c30d9a11f0000268492f342dee4b4eb. Záloha backup/before-baseline-e126561c. Z UI 786900c547a71220b7eb5df96922a21b7fbd684b přenesena jediná změna kódu 29ce4faece8fef85ad6e40e42726092cdcc32016 beze změny jako patch. Žádné sloučení historií pracovních větví. UI a Codex mají předka 5bfa563a42ec6340253be85bccd13ce04aa69464, samostatně 278 a 44 commitů. UI a společná větev předek bb654674d54e1473d749b78e4953e3a2583c0151, samostatně 3 a 84. Bez otevřeného PR a probíhajícího push na zdrojích při porovnání. Překryvy inline_format_windows.go, inline_text_windows.go a text_document_windows.go prošly kontrolou přenosu oběma směry. Při další integraci neduplikovat 297.10. Společný commit e5104deb7e86e3a9f8e1b243c49c8dfa1e009d90, sestavení 6287bd3a2686bb22b12b8151e0d8f8c29d441194. Výchozí větev pro příští EXE integration/exe-text-baseline. Bez veřejného vydání, F1 pozastaveno, čítače 0/8.

Běžné kliknutí do původního textu zachová samostatný řádek, opakované vkládání převezme písmo i při přesunu kurzoru. Dříve uložené bloky zůstávají celé. Lokální Go, kompilace testů Windows x64 a 8 střídavých zápisů do kopie vzorku se zachováním účaří a písem prošly. Windows 51610009324 prošlo 28/28, export 51610009374 prošlo 172/172. [Kontrola staženého balíčku](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51610458541) potvrdila SHA-256 a moduly, 172/172 regresí PDF, skupiny, rozdělení a všechny tři režimy separací.

### Další krok
Ruční ověření při 221 % nejdříve na původní stránce a poté na dříve upravené kopii. Střídat Ceník a Armatury, měnit pozici kurzoru, ověřit písmo při psaní i po uložení a otevření. Ruční průchod v tomto sestavení na uživatelově počítači zbývá.

## 24. 12. 2026 · Společné pracovní EXE 297.11

Schválená výjimka pro dvojitý kurzor a velikost písma při vkládání do řádku tabulky. UI 05528b60e7f6cf6a2b508ab348d6335ebdc52b94, Codex 40a1b3e77c30d9a11f0000268492f342dee4b4eb, merge-base 5bfa563a42ec6340253be85bccd13ce04aa69464, rozdíl UI +281 / Codex +44. Navázáno na edb1c072efcdeb5d9ddbe582c6de50aca802bebc se stejným Codexem. Přeneseno šest souborů změny 0788ad5ccaf1406556c6233bf9be252c8cee3716. Překryv inline_original_windows.go řešen zachováním vykreslení výběru i mimo fokus a potlačením systémového kurzoru pouze v aktivním editoru. Znovu nepřenášet 297.11. Žádné sloučení celých větví, žádná aktivace rozpracovaných funkcí.

Integrace a11ecfa66b452aecd09bddd9c247b57061fa622a, build 21739a049c0fd922b56c2b49bd0df23d10d8c51e, větev integration/exe-text-baseline. [Kontrola ve Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51635218611) úspěšná. PDFBlacksmith-review-21739a049c0f.exe, 77 598 208 B, SHA-256 1be405b1d0ae124f9fb916117a1113542aa4412ca1a0812a34f51c7bcfe54b21. Go a kompilace testů Windows x64 prošly, zdrojová UI sada 30/30, stažený balíček a moduly ověřeny, 172/172 regresí PDF, skupiny, nativní rozdělení a tři režimy separací prošly. F1 pozastaveno, čítače 0/8, bez veřejného vydání.

### Další krok
Ruční zkouška v uživatelově PDF při 221 %. Střídat tučné a běžné řádky, vrátit kurzor kliknutím, vložit znaky, smazat a přepsat výběr. Ověřit jediný kurzor a velikost textu při psaní i po znovuotevření. Přesná kresba z vloženého písma se uplatní při jednoduchém vložení, pro složitější úpravy zůstává standardní cesta.

## 25. 12. 2026 · Společné pracovní EXE 297.12

Výslovná žádost o mimořádné sestavení po opravách výběru a formátování. UI 7f722f2e392bd21509cf68399271ec3218772534, Codex 40a1b3e77c30d9a11f0000268492f342dee4b4eb, merge-base 5bfa563a42ec6340253be85bccd13ce04aa69464, rozdíl UI +285 / Codex +44. Základ 881a8b4d0846d8aad716ddb36776ad84140abcdc. Přeneseno 19 souborů z a74b5c55f39e202091104df9df94c7b05c34ef7e a 5d7e6b805fdda5452a438c75e124cedf1caa9e72. V command_bar_windows.go ponechán saveInlineBeforeToolChange a samostatná volba šipky a textového kurzoru. Znovu nepřenášet 297.12. Bez sloučení celých větví a aktivace nedokončených funkcí.

Integrace f3d2e83786fb7755ad50ce22535c95951e1e5b36, build e25263300a68681ac91847f6e0c78824240f2697, větev integration/exe-text-baseline. [Kontrola ve Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51843205694) úspěšná. PDFBlacksmith-review-e25263300a68.exe, 77 609 472 B, SHA-256 6abe46485e507ffb4c76f700ddcc7a90c13540b323cc1012b2dcfae6438a0ecc. Go a kompilace testů Windows x64 prošly, zdrojová UI sada 34/34, stažený balíček a moduly ověřeny, 172/172 regresí PDF, skupiny, nativní rozdělení a tři režimy separací prošly. F1 pozastaveno, čítače 0/8, bez veřejného vydání.

### Další krok
Ruční ověření uživatelem při 221 %. Volit šipku a textový kurzor, dvojklikem přejít na text, zkontrolovat první znak, přepsání, smazání a změnu řádku. Po několika editacích přejít přes miniaturu na první stránku, zkontrolovat běžný výběr, Shift, Ctrl a Escape z plochy, vrstev i textu. Chování na konkrétním PDF ve Windows zbývá ověřit.

## 25. 12. 2026 · Společné pracovní EXE 297.13 a 297.14

Na výslovnou žádost uživatele mimořádné sestavení. UI 89ed762441072abfb5bf24843d1523f5a602d335, Codex 40a1b3e77c30d9a11f0000268492f342dee4b4eb, merge-base 5bfa563a42ec6340253be85bccd13ce04aa69464, rozdíl UI +289 / Codex +44. Základ ead5a2015bc7f56fd38410e1016159af68becf8a. Přeneseno 12 souborů z 4f8b52b21f4506ada0f001d2c033e81929d1ccb8 a 35fbd72c7a63e9af03952b2e73d4919cb471d67c. V inline_format_windows.go zachován úplný záznam glyfu a nová poloha, v inline_text_windows.go zachováno preserveInlineGeometry včetně měřítka a zkosení. Znovu nepřenášet 297.13 ani 297.14. Bez sloučení celých větví a aktivace nedokončených funkcí.

Integrace f4bbc34c72be3d641559f20727071da139134c3d, build 66aec87bb415fbc259156901f7d58942a36e2370, větev integration/exe-text-baseline. [Kontrola ve Windows](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51845562652) úspěšná. PDFBlacksmith-review-66aec87bb415.exe, 77 641 216 B, SHA-256 8c0c4290fbcb72cee4225e2f9a92e7a0399fdd23f48d7ab5c6a6e050fbfb401a. Go a kompilace testů Windows x64 prošly, zdrojová UI sada 35/35, balíček a moduly ověřeny, 172/172 regresí PDF, skupiny, nativní rozdělení a tři režimy separací prošly. Na místní společné kopii ověřeny tři svislé popisky, dva šikmé úhly a řádek 002610699 při 221 % a 525 %. F1 pozastaveno, čítače 0/8, bez veřejného vydání.

### Další krok
Ruční ověření uživatelem ve Windows. Zkontrolovat vzhled řádku 002610699 během psaní a při výběru, dále kliknutí, polohu kurzoru, označení a přepis svislých popisků a šikmého textu. Porovnat po zavření a otevření kopie. Vizuální shoda přechodných snímků na počítači uživatele zbývá ověřit.

## 25. 12. 2026 · společné kontrolní EXE po opravě 297.14

Na výslovnou žádost autora po ruční zkoušce 66aec87bb415. UI 7a67b4abd6811da020b209779dff04d51aaef421 (oprava 6fc027c5bb31), Codex 40a1b3e77c30d9a11f0000268492f342dee4b4eb, společný základ 5bfa563a42ec6340253be85bccd13ce04aa69464, rozdíl UI/Codex 292/44. Z obnovitelného edb5549161d8 přeneseno sedm souborů do f48da3e96fb5b19878438f0e16959cbde9328173 se zachováním geometrie, výběru a skupin v inline_text, inline_original a inline_paint. [Windows RichEdit a skupiny 36/36](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51847531853), včetně blikání před vložením znaku a orientace při překreslení.

[Společné sestavení a kontrola](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51847670457) 21505dafd120b4f97ae84d52e176563b6ff5977f, integration/exe-text-baseline. PDFBlacksmith-review-21505dafd120.exe, 77 642 752 B, SHA-256 3ad4fddc7b67bd268eda7111fac21140da3b818961627b4ec8e756d35fc25ebf. Kontrola x64, ZIP, součtu, vložených modulů, 172 regresí PDF, skupin, rozdělení a tří režimů separací prošla. Bez sloučení pracovních větví a bez veřejného vydání. Čítače 0/8, oprava stejného kroku. F1 pozastaveno.

### Další krok
Ruční ověření ve Windows v tomto EXE. Kliknout před E ve svislém popisku, ověřit blikání vodorovné čáry, přidat e, označit část, porovnat během psaní a po znovuotevření. Přesná příčina původního jevu na zařízení uživatele zatím nepotvrzena.

## 26. 12. 2026 · společné kontrolní EXE po opravě pádu při vkládání textu

Výslovná žádost o EXE po opravě 297.14. UI 1e853b42b5bdbc7c9c78fc67dbc39d7cc0b661a4 zahrnuje 2c6f9a9b86b2, Codex 40a1b3e77c30d9a11f0000268492f342dee4b4eb, základ 5bfa563a42ec6340253be85bccd13ce04aa69464, rozdíl 295/44. Integrace a607618251df4d552c3e88d900cf8183ba18ab06 z fe2596a390246cea17571871e89f4080a53a10d6 s podmínkou frame.newBounds == nil pro preserveInlineGeometry a inlineGlyphSelection, nový test inline_insert_windows_test.go. [Windows 37/37](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51951216882) včetně psaní na prázdnou stránku. Místní PDF test na společné kopii ověřil první znak Č a Čaj, editovatelnost po otevření, shodu náhledu s uloženou kopií při 0/90/180/270° a odstavec na otočené stránce.

[Kontrola balíčku](https://github.com/Liborias/PDF-Blacksmith/actions/runs/51951400118) z adbd7bdbc16c254eaa870d136505cd2e8e07fd9b, integration/exe-text-baseline. PDFBlacksmith-review-adbd7bdbc16c.exe, 77 642 752 B, SHA-256 36f9e32b6a3281ff53749ee478261eaaf2e6a45a2d6f53c949c5c35ea42f4c69. Ověřeno Windows x64, kontrolní součet, vložené moduly, 172 regresí PDF, skupiny, rozdělení a tři režimy separací. Bez veřejného vydání a bez sloučení pracovních větví. Čítače 0/8, oprava stejného kroku. F1 pozastaveno.

### Další krok
Ruční zkouška v EXE. Kliknout textovým kurzorem do prázdné plochy stránky, napsat první znak, chvíli počkat na náhled, dopsat text a kliknout jinam. Po uložení kopie ověřit další editaci. Stejně vyzkoušet tažený rámeček.

## 30. 12. 2026 · 351 – ověřené pracovní EXE po krocích 343–350 (0/8)

- Schválené sestavení z chatgpt/ui-review 9d869d8400b05bfa22907e1b584a4a57ab6e765b. codex/ui-palette-v6, chatgpt/layers-318 a integration/exe-magnet mají shodný HEAD a merge-base 519d7b2247005f08f701398ce6d3928a14ace3b1. Společná větev napřed o 81 commitů, 0 chybí, 94 změněných souborů. Main a feature/icc-gray-k-separations předky. Bez otevřených PR. Historické sestavovací, distribuční a záložní větve nepřenášet. V pracovním adresáři není další checkout, nezveřejněné změny z jiných počítačů nelze ověřit.
- integration/exe-guides-351 adb2e55e3dcb25f1e1699472cb458e10c418c2ee, oproti společnému zdroji změněn jen review-build.yml a BUILD_REQUEST.txt. Zahrnuje opravy UI a ukládání, výběr a náhradu řezů a rozšířené PDF s vodítky. Bez vydání. Windows PDF 52723924197 a RichEdit 52708158589 úspěšné.
- [Sestavení a kontrola](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52730145166) – Go, kontrola modulů a 212 testů PDF bez vynechání v zabaleném prostředí Windows, nativní rozdělení a převody gray, rich_black i k_cmyk prošly. [ZIP](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52730145166/artifacts/18231987386) do 29. 1. 2027, lokálně ověřen SHA-256 ZIP i EXE, metadata a PE x64. PDFBlacksmith-review-adb2e55e3dcb.exe (78257664 B), SHA-256 e007eb7e6e64ea2dfa128f0dc9aad798c30795b271a0a4eb6a64d537bd98d49a.
- Vyčkat na ruční zkoušku autora, zejména Myriad Web Pro na třetí straně SCHELL, náhrada řezu a opětovné otevření rozšířeného PDF se skupinami vodítek. Přednost mají opravy ze zkoušky. Bez dalšího EXE do nového schválení. F1 pozastaveno.

## 30. 12. 2026 · 364 – Společné pracovní EXE po krocích 352–363 (0/8)

- Autor schválil sestavení po 12 krocích. Obnovitelný společný zdroj chatgpt/ui-review d3dd6f0ed93c2b7c0dc963d50309584bb717be6a. codex/ui-palette-v6, chatgpt/layers-318 a integration/exe-magnet mají shodný HEAD i merge-base 519d7b2247005f08f701398ce6d3928a14ace3b1. Společný zdroj napřed o 110 commitů, 0 chybí, 100 změněných souborů. Main a feature/icc-gray-k-separations předky. Bez otevřených PR, bez konfliktů. Předchozí EXE 351 má navíc pouze sestavovací commit adb2e55e3dcb25f1e1699472cb458e10c418c2ee. Místní pracovní prostor bez dalšího checkoutu, nezveřejněné změny z jiných počítačů nelze ověřit.
- [integration/exe-redaction-364](https://github.com/Liborias/PDF-Blacksmith/commit/d1a5bbe3ae89f545e22b704f5731f0fb06c941eb) d1a5bbe3ae89f545e22b704f5731f0fb06c941eb. Proti zdroji změněn jen review-build.yml a BUILD_REQUEST.txt. Zahrnuje výběr a vkládání řezů, metriky a porovnání náhrad i znečitelnění výběru se zachováním živého textu a podporovaných objektů. Bez veřejného vydání. Windows PDF 52811636039 prošlo, po něm před sestavením jen dokumentace. Poslední samostatné RichEdit 52786992992, na tomto sestavovacím commitu se samostatně neopakovalo.
- [Sestavení a kontrola](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52833488119) úspěšné. Go, shoda přibalených textových a písmových modulů, 228 testů PDF bez vynechání v zabaleném prostředí Windows, doplňkové kontroly integrity a objektů, nativní rozdělení a převody gray, rich_black i k_cmyk. [ZIP](https://github.com/Liborias/PDF-Blacksmith/actions/runs/52833488119/artifacts/18275815438) do 29. 1. 2027, lokálně ověřen SHA-256 ZIP i EXE, zdroj, běh a PE x64. PDFBlacksmith-review-d1a5bbe3ae89.exe (78359040 B), SHA-256 804855af8135a758c30babcdbe30d50225318e2fc4ce638e10a9ad1b4261d6c0. Předávat s licencí Lucide.
- Vyčkat na ruční zkoušku autora zejména na str. 3 SCHELL, náhradu písem, znečitelnění jednoho výskytu a další editaci po otevření kopie. Známá možná blokace kvůli hraničnímu pixelu (360). Přednost mají opravy ze zkoušky. F1 pozastaveno. Bez dalšího EXE do nového schválení.

## 1. 1. 2027 · 382 – Společné pracovní EXE po sérii 374–381 (0/8)

- Schválený zdroj chatgpt/ui-review 80922ac4f5ba076c7f16ec752b658bba5de79036. Codex ui-palette-v6, chatgpt/layers-318 a integration/exe-magnet mají shodný HEAD i merge-base 519d7b2247005f08f701398ce6d3928a14ace3b1, 148 napřed a 0 chybí. Main a feature/icc-gray-k-separations jsou předky. [Integrační commit](https://github.com/Liborias/PDF-Blacksmith/commit/6a05c015fd7596323ca029956c4c1c771a209aab) integration/exe-ocr-382 mění jen review-build.yml a BUILD_REQUEST.txt. První běh přeskočil nativní kontrolu kvůli odkazu na předchozí větev. Předávat pouze druhý ověřený běh.
- [Windows x64, sestavení a ověření](https://github.com/Liborias/PDF-Blacksmith/actions/runs/53161500982) prošlo. Testy Go, shoda přibalených modulů, 243 testů PDF bez vynechání v zabaleném prostředí včetně OCR, kontrola pixelů, nativní rozdělení a převody gray, rich_black a k_cmyk. [ZIP](https://github.com/Liborias/PDF-Blacksmith/actions/runs/53161500982/artifacts/18409559381) do 31. 1. 2027. Ověřen SHA-256 archivu i EXE, zdroj, běh, PE x64 a modely ces+eng. PDFBlacksmith-review-6a05c015fd75.exe (78 574 592 B), SHA-256 e7d59a5df6a00b67c8869dd5ef169323fe57cbb51ad5b5c2ef1f782296b41bd0. Předávat s licencí Lucide.
- Vyčkat na ruční zkoušku autora. Ověřit OCR celé předlohy, ruční upřesnění křivek, zvětšený výřez a obdélník. Návrh OCR neodstraňuje data ani se neukládá. Přednost mají opravy ze zkoušky. Návrh 383 – přiřazení oblasti konkrétnímu obrazu v dočasné kopii. F1 pozastaveno, bez dalšího EXE do nového schválení.
