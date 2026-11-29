# PDF Blacksmith — JEDINÝ IMPLEMENTAČNÍ PLÁN v6.0

**Autorita:** [CODEX_MASTER_v6.0.md](CODEX_MASTER_v6.0.md). Novější výslovné přání autora: **nejprve stabilizovat a sjednotit rozhraní aplikace**, nikoliv rozpracovávat F1. Tento plán nahrazuje staré implementační pořadí v „specifikace_Codex_v5.0.md“, „plan_rozsireni_v2.0.md“, „F1_plan_implementace.md“ a iniciačních dodatcích. Je to plán, nikoli automatická autorizace změn.

## Řízení etap
- Každý krok má **vstupní audit → jeden malý diff → testy → výstupní kontrola → schválení dalšího kroku**. Bez výslovného souhlasu žádný commit ani push.
- Zachovat současné produkční Go/Win32 UI a PDFium, nepřepisovat funkční části podle HTML od nuly.
- Všechny nalezené změny Codexu v rozpracovaném F1 nejprve vypsat; bez resetu a automatického mazání **pozastavit další práci na formulářích**.
- Přehled hotového vs naplánovaného dokládat konkrétním zdrojovým souborem a testem. HTML v3.26 není důkaz Go implementace.

## Fáze 0 – převzetí a inventura (nyní, bez změny kódu)
| Krok | Výstup | Akceptace |
|---|---|---|
| 0.1 | Stav větve, pracovní strom, lokální změny a poslední commity | Žádná změna cizího souboru, bezpečný diff |
| 0.2 | Matice existujících UI modulů/handlerů a procesů PDF | U každého A/B/D/P, odkaz na soubor, riziko |
| 0.3 | Srovnání produkčního rozhraní s HTML v3.26 | Seznam konkrétních neshod a požadovaných ovládání |
| 0.4 | Důsledky rozpracovaných F1 kroků | Co bylo změněno, co funguje a co je nutno ponechat rozpracované |
| 0.5 | Doporučení nejmenší bezpečné UI úpravy | Jeden konkrétní další úkol, přesné soubory, testy, rollback |

**Výstup teď:** jediná zpráva uživateli bez práce v kódu. Codex se nesmí odvolávat na staré „F1 je první priorita“ pro změnu tohoto pořadí.

## Fáze 1 – design systém a nejzákladnější rozhraní
**1A. Tokeny a palety:** 6×light/dark, žádné pevné vínové relikty, tmavé inputy ve světlých profilech, sémantika swatch vs UI. Ověřit v native Win32 způsob barvení; uvést screenshoty, pokud běží na Windows. **Nevylepšovat automaticky render PDF**.

První díl 1A načítá finální mapu JSON přímo do aplikace. Záhlaví, panely, jejich ouška, základní ovládací prvky a okolí PDF používají tokeny výchozího tmavého šedo-vínového motivu. Testy kontrolují všech 12 kombinací a kontrast zapojených rolí. Přepínání motivu v aplikaci patří do kroku 2C.

**1B. Ikonový systém:** Součástí je ověření chybějících SVG symbolů `i-panel_left`, `i-arrow_line`, `i-transform_object`, `i-plate_all` a `i-plate_single` (v aktuálním HTML jsou některé volány, ale nejsou definované); prověřit původní atlas, nekreslit náhrady bez souhlasu.  normativní mapování symbolů a statusů; první horní lišta a druhá menu/ikony, logo a magnet z původních autorských kreseb, bez změny command ID. Zkontrolovat 150/200 % DPI a přístupnost.

Druhá horní lišta, levá navigace a ovladač celé obrazovky používají 23 schválených symbolů z HTML v3.26. Atlas lze obnovit příkazem `python3 tools/generate_ui_icons.py`. Lišta volá stávající příkazy aplikace. Nabídka Formuláře je neaktivní do schválení práce na F1. Pět chybějících symbolů čeká na autorské podklady.

**1C. Základní docky:** Nástroje vlevo, Vlastnosti vpravo, miniatury a jeden pomocný panel; korektně se skládat, změna šířky a vracení stavu, práce v malém okně. Neodpojovat stávající OCR/separace.

Krátká horní ouška ovládají celé skupiny a rozbalení obnoví stav jednotlivých panelů. Výpočet šířek počítá s místem na ouška i dokument a podle zbývajícího prostoru rozšiřuje panely podle obsahu. Testy geometrie pokrývají čtyři šířky a tři měřítka. Kontrola ve Windows proběhne při společném sestavení po dalších pracovních blocích.

**Vstup:** schválení 1A nebo 1B nebo 1C. **Done:** 12 motivů, 3 DPI, 4 šířky, nepoškozené PDF a všechna původní menu.

## Fáze 2 – konzistentní chování aplikace
**2A. Menu, textové vs ikonové:** horní Soubor/Zobrazení/Nástroje/Úpravy/Formuláře/Pomoc bez rámečků; levá navigace a dropdown bez obdélníkových rámů s levým akcentním pruhem; aktivní ikona druhé lišty s výrazným stavem. Žádné změny funkčnosti příkazů.

Levá navigace a otevřené nabídky sdílejí paletové stavy najetí a výběru s levým akcentem. Horní textové nabídky mají jemný podklad při najetí a otevření. Ikony aktivních režimů mají výraznější podklad a spodní linku. Testy kontrolují kontrast těchto stavů ve všech dvanácti motivech.

**2B. Vlastnosti aktivního nástroje:** související podskupiny s oddělovačem a sbalením/rozbalením, bez dlouhých prázdných hint slotů. Otazník vedle sekce ukazuje metodický popis; **varování/validace se nikdy neschovávají**. Vlastnosti zachovat při sbalení.

Vlastnosti mají sbalitelné sekce a kruhové otazníky s metodikou. Šipka je vpravo u konce linky pod názvem. Otazník otevírá rolovací nápovědu se zkratkami příslušné sekce. Další kliknutí na něj, kliknutí mimo nápovědu nebo Esc okno zavře. Po opětovném otevření zůstávají hodnoty polí i volby zachované. Výsledky a varování zůstávají v rozložení i při sbalení a prázdné výpisy se zobrazí až po naplnění.

**2C. Nápověda + lokalizace:** nativní tooltipy odpovídají CZ/EN, pole popisů podle fokusu, čtení pro klávesnici; volba jazyka v Nastavení/Jazyk, téma v Nastavení/Rozhraní i přes horní půlený přepínač. Lokalizační katalog 809 CZ/EN klíčů, nezasahovat do PDF.

První díl 2C napojuje katalog na hlavní lišty, hlavní a souborovou nabídku a navigaci. Nastavení jazyka umožňuje okamžitý náhled, potvrzení a návrat původní volby. Popisky tlačítek mají nativní tooltip a zobrazují se i při fokusu ve stavové liště.

Druhý díl překládá sekce, nápovědu a ovládání Vlastností, předvolby exportu a vybraná stavová a validační hlášení Win32. Při přepnutí jazyka se přepíšou popisky a již zobrazená hlášení s lokalizačním klíčem. Formáty PDF, ICC názvy, hodnoty polí, dokument a text technických výpisů z backendu zůstávají ve své původní podobě.

Třetí díl přidává Nastavení → Rozhraní se šesti paletami a světlým a tmavým režimem. Vzhled má okamžitý náhled, uložení volby a návrat při zrušení. Půlený přepínač v horní liště uloží změnu režimu stejné palety. Oba ovladače sdílejí nastavení a používají původní ikony z v3.26.

**2D. Kontextové pomocné panely:** automatické Výsledky při hledání a korektní návrat, dočasné Pomůcky rozvržení při interakci s vodítkem. Uživatelova manuální volba má přednost. Nereplikovat další pravý dock.

První díl 2D přidává Výsledky do společného prostoru se Záložkami. Při aktivaci hledání se Výsledky otevřou. Změna nástroje nebo Esc obnoví předchozí stav panelů a zohlední ruční volby provedené během hledání. Přepnutí karty vyprázdní výsledky předchozího PDF.

Druhý díl 2D přidává do Vlastností Pomůcky rozvržení. Přepnutí mřížky v nabídce Zobrazení je otevře dočasně. Kliknutí mimo panel nebo Esc obnoví Vlastnosti dosavadního nástroje a předchozí sbalení panelů. Přímá volba Pomůcek rozvržení v nabídce Zobrazení je otevře trvale pro zvolený nástroj. Mřížka s hlavními čarami po 5 mm a dělením po 1 mm patří náhledu. Napojení na výběr vodítka navazuje v 4C.

**Done:** zachování všech stávajících ikon i kláves; návrat z vyhledávání; žádné zbytkové tmavé plochy; přístupný focus.

## Fáze 3 – zobrazení stránek a interaktivní plátno
**3A. Žádné dekorativní rámy stránky:** zcela odstranit externí vínový outline v hlavní ploše ve stránkovém, souvislém i šířkovém režimu; skutečný obsah PDF nerušit.

Společné vykreslení hlavního náhledu ve Win32 má holou hranu stránky. List od okolí odděluje barevný kontrast aktuálního motivu. Čáry v PDF i zvýraznění při práci s objekty a hledáním se nadále vykreslují.

**3B. Normální navigace:** po stránkách scroll uvnitř listu → při dosažení kraje další/předchozí, ochrana před několikanásobným přeskokem, souvislý režim bez přerušení.

Ve stránkovém režimu běžné kolečko nejprve posouvá obsah aktuálního listu. Na hraně jedno souvislé gesto přejde nejvýš o jednu stránku. Jemné události kolečka se na hraně sčítají do jednoho kroku. Pauza nejméně 300 ms nebo změna směru zahájí nové gesto. V souvislém režimu posuv pokračuje přes hranice listů. Během editace textového pole běžné kolečko náhled neposouvá.

**3C. Zoom:** přizpůsobit stránce, šířce, 100 %; Ctrl+kolečko v PDF mění dokument, v miniaturách pouze jejich velikost, mimo obě zóny bez zachycení. V HTML Chromium/Edge ověřit wheel capture/passive false/preventDefault; produkční Win32 mít lokální obsluhu bez globálních zásahů.

Volba 100 % je v nabídce Zobrazení a v dolním přepínači měřítka. Přepočet velikosti PDF vychází ze systémového DPI. Ruční zoom má rozsah 30–900 % a automatické přizpůsobení se dál řídí rozměry stránky a plochy. Ctrl+kolečko v náhledu zachovává bod pod kurzorem a v miniaturách mění jejich velikost v rozsahu 10–60 % šířky panelu. Mimo tyto dvě oblasti přenechává aplikace událost běžnému zpracování Win32.

**3D. Adaptivní Přehled stran:** až po dokončení 3A–3C a schválení. Samostatný třetí režim (dvoustavové tlačítko pages/continuous zůstává jen dvoustavové), flex-wrap, výběr klik/Ctrl/Shift, Enter fit vybrané na výšku, sdílený výběr s miniaturami. **Skutečné přetahování a hromadné transformace** řešit zvlášť po zajištění Undo/Redo/page modelu. Současné HTML v3.26 mění jen ukázkové pořadí.

Přehled stran má samostatnou ikonu a volbu v nabídce Zobrazení. Při změně šířky a zoomu se karty přeskupují. Kliknutí, Ctrl, Shift a Vybrat vše používají jeden výběr s miniaturami a navazujícími volbami rozsahu. Enter v plátně nebo tlačítko Na výšku otevře vybranou stránku v režimu Po stránkách. Náhledy viditelných karet se načítají postupně ze společné mezipaměti.

**Korektura spolehlivosti miniatur (29. 11. 2026, ChatGPT krok 60):** zachovat platný rozsah požadavků enginu 128–640 px, nejprve načítat chybějící viditelné náhledy, teprve poté zvyšovat jejich rozlišení. Sdílený plánovač bočního panelu a Přehledu nesmí uvíznout kvůli jedinému kandidátovi ani opakovaně vytlačovat platné náhledy při nedostatku paměti. Při korektuře EXE 61 ověřit zejména velký dokument, rychlý scroll, změnu zoomu, dva dokumenty a případné trvale prázdné stránky. Pokud zůstanou i při platném požadavku, Codex má po reprodukci s konkrétním PDF a logy samostatně diagnostikovat PDFium/Ghostscript/dekódování bitmap, nikoli naslepo měnit PDF data či neomezeně opakovat chybný render.

**Schválené upřesnění 29. 11. 2026 (mezikrok po 56):** dvojklik bez modifikátorů na miniaturu v bočním panelu nebo v Přehledu otevře právě tuto stránku na výšku pracovní plochy v posledním režimu Po stránkách/Souvisle. Ctrl+kolečko v Přehledu při jednom vybraném listu kotví jeho střed; při dosažení 60 % výšky viewportu přejde na čtení na výšku. Při oddalování z čtečky na 60 % nebo méně (nejvýše jeden výběr) se obnoví Přehled s aktuální stránkou vybranou a měřítkem těsně pod hranicí. Pokud šířka pracovní plochy nedovolí dosáhnout 60 %, přejít při maximální dostupné šířce. Široký list může vyžadovat vodorovný posun. Běžné kolečko stále posouvá, Ctrl+kolečko v bočním panelu mění pouze jeho miniatury. Vícenásobný výběr, aktivní editační/tažná gesta a laso mají přednost; Enter v Přehledu nadále explicitně otevře stránku v režimu Po stránkách. Nejde o změnu PDF dat.

**Done:** testy 3 stránek + velký soubor, zoom 30–900 % podle návrhu, DPI, focus, scroll anchoring, otáčení stran a dual view; dvojklik obou miniatur, přechod na 60 % oběma směry, poslední režim čtení, úzká plocha a více vybraných stran.

## Fáze 4 – výběr a editační pomůcky
**4A. Dispatcher:** sjednotit šipku/I-kurzor, univerzální obdélník/laso, Text/Objekty/OCR bez paralelních handlerů; nejdříve provést audit všech aktuálních kláves T/V/M/L.

Audit Win32 potvrdil T pro bodový výběr textu, V pro odstavec, M pro obdélník a L pro laso. V nástroji Objekty mají V, M a L přednost pro bodový, obdélníkový a polygonální výběr objektů. Rozpracovaný obdélník (včetně tažení kolečkem) a laso mají společnou obsluhu pro každé plátno. Tažení kolečkem v OCR předá oblast nástroji Text, kde je možné vybrat nativní text nebo potvrdit OCR oblasti. Obdélník, laso i tažení kolečkem umějí označit znaky a grafické objekty v jedné sadě. Obdélník i laso mohou začít na pracovní ploše kolem stránky. Při zahájení mimo stránku se vybere jedna z viditelných stránek zasažených vyznačenou oblastí. Shift přidává, Ctrl přepíná označení a Shift+Ctrl odebírá. Kliknutí s modifikátorem může doplnit text k objektu nebo objekt k textu na téže stránce. Pro práci s jedním typem obsahu jsou k dispozici dosavadní operace nástrojů Text a Objekty. V horní liště je přepínač šipky a I-kurzoru s ikonou aktuálního režimu a nápovědou pro následující akci. Vedle stojí samostatný obdélník a laso napojené na stávající režimy. Označený nativní text lze přesunout šipkou v rámci stránky. Smíšená sada se přesouvá jako jedna úprava pracovní karty s možností vrácení. Společné kopírování, mazání a přenos mezi dokumenty vyžadují samostatný krok. Bodové vkládání textu a kreslení nového odstavcového rámce vyžadují samostatné editační kroky.

**4B. Ovládací prvky:** Text Výběr čtyři ikony na jediné řadě + nápověda ?, Typography mixed, Objekty raster editor, OCR s vlastní nápovědou, zachování převodu text ↔ křivky jen jako operace nad výběrem.

V panelu Text jsou ve společné řadě kurzor (T), obdélník (M), laso (L) a odstavcový textový rámec. Klávesou V lze dál zapnout výběr existujícího odstavce. Otazník otevře českou nebo anglickou rolovací nápovědu ke zkratkám a modifikátorům. OCR výběru zůstává dostupné pod Typografií i při jejím sbalení.

Typografie ukazuje smíšené písmo, velikost, proklad a řezy aktivního výběru. Když je v rámci pouze kurzor, panel zobrazuje hodnoty celého aktivního rámce. Nastavení mění jen zvolenou vlastnost a A+/A− posouvá každý úsek vzhledem k jeho velikosti. Šířka, řádkování a zarovnání se nastavují pro aktivní rámec.

Tažení nástrojem odstavcového rámce na jedné stránce určuje jeho umístění a šířku zalamování. Nový rámec roste do výšky podle textu nejvýš po okraj stránky. Psaní se potvrdí kliknutím mimo rámec nebo Ctrl+Enter a zapíše do pracovní karty jako jedna vratná úprava. Esc ukončí rozpracované tažení. Po otevření editoru rámce Esc ponechá rozepsaný text k další editaci. Pouhý klik a prázdný rámec změnu nevytváří. Při opětovné editaci má vložený odstavec vlastní šířku a zachovává ruční odřádkování. Textový kurzor (T) umožňuje na volném místě stránky kliknutím otevřít bodový text. Řádek se při psaní rozšiřuje od tohoto místa a standardně se zalamuje jen ručním odřádkováním. Kliknutí na existující text otevře jeho editaci a kliknutí na grafický objekt jej vybere. Bodový text má stejné potvrzení a historii jako odstavcový rámec.

V nástroji Objekty umožňuje ikona Oříznout obrázek vyznačit obdélník na jednom vybraném rastrovém obrázku. Použít nebo Enter zapíše ořez do pracovní karty. Zrušit nebo Esc zavře náhled. Ořez je jedna vratná úprava a ukládá se jako maska při vykreslení. Původní obrazový stream, rozlišení, barevný prostor a případná průhlednost se používají dál. Maska se přesouvá a duplikuje spolu s obrázkem.

Nabídka Poměr stran začíná u každého ořezu volným poměrem a nabízí čtverec 1 : 1 i ostatní pevné poměry podle specifikace. Poměr odpovídá zobrazené orientaci stránky. Při tažení k hraně obrázku se výřez přizpůsobí dostupné ploše při zachování poměru. Změna poměru přepočítá náhled podle posledního tažení.

V náhledu ořezu jsou čtyři tvary. Čtverec a kruh uzamknou poměr 1 : 1. Obdélník i ovál používají zvolený poměr včetně volného. Oválná a kruhová maska se do PDF ukládá jako Bézierovy křivky. Dříve uložené průniky masek se při otevření zobrazují v původní podobě.

**4B.1. Opravy výběru a ořezu před pravítky**

Při změně režimu nebo zahájení nového gesta se zruší čekající výběr a odpověď staršího požadavku už do dokumentu nezasáhne. Obdélník i laso zpracují text a grafiku v nástrojích Text a Objekty. Podržením Alt při tažení výběr přesunete. Zkoušky pokryjí rychlé přepnutí, výběr z okraje pracovní plochy, prázdný záběr pro OCR a přesun smíšeného výběru. Vybraný obrázek ihned zpřístupní nastavení ořezu. Horní ikony šipky a zobrazení vyjadřují aktuální režim, nápověda popisuje akci po kliknutí. Celý blok ikon je vpravo.

Z obdélníku a lasa se horním přepínačem přejde na šipku se zachováním výběru. Šipka přesune vybraný obsah běžným tažením. V režimu obdélníku nebo lasa běžné gesto vybere nový obsah i uvnitř dosavadního výběru. Alt při tažení vyhrazuje pohyb existujícího výběru.

Uzavřené laso vybírá jen prvky celé uvnitř vyznačené oblasti. Opakovaná volba lasa přepíná na **Křížový výběr** s čárkovanou otevřenou čárou. Enter nebo dvojklik výběr dokončí. Levé tlačítko kreslí aktivní režim. Kliknutí kolečkem kreslí druhý režim. Tažení kolečkem stále vyznačuje výběrový obdélník. Shift přidává k výběru a Ctrl zachovává dosavadní chování. Zpět a Znovu v otevřené kartě obnovují i obsahový výběr, bez změny dat PDF. Po úpravě PDF mají přednost kroky historie dokumentu.

**4B.2. Editovatelný ořez obrázků a oddělené transformace**

Názvosloví rozhraní a nápovědy používá **Ořez** nebo **Nástroj ořezu**. **Ořezová maska** určuje viditelnou oblast. **Maska objektu** vymezuje rozpoznaný objekt a **Maska pozadí** jeho pozadí. **Obsah masky** nebo **Obrázek v masce** označuje vrstvu uvnitř výřezu. **Poměr stran** je volný, přednastavený nebo vlastní a **Zámek poměru stran** jej drží při změně velikosti. **Zjemnění okraje** určuje přechod na hraně. **Inverze masky** převrací viditelnou a skrytou část. Akce **Obnovit ořez** vrátí plný rozsah obrázku. **Potvrdit ořez** a **Zrušit ořez** dokončí nebo ukončí rozpracovanou úpravu.

1. **Datový model a zpětná kompatibilita.** Zachovat obrazový stream, rozlišení, ICC a alfa kanál. Evidovat geometrii masky (poloha, rozměry, úhel a zaoblení) a transformaci obsahu (posun, měřítko a úhel) odděleně. Načítat dosavadní PDF s ořezy a umožnit znovu otevřít, upravit a obnovit výřez. Stav uložit spolu se standardní PDF maskou. Každé potvrzení je jedna vratná úprava.

   V nástroji **Ořez** lze u jednoho vybraného obrázku vyznačit nový výřez přes celý rozsah zdroje. Při otevření ořezu je vidět obrys uloženého výřezu a rám plného obrázku. Potvrzení nahradí ořezovou masku a může odkrýt dříve skrytá místa. **Obnovit ořez** odstraní masku vytvořenou aplikací a zachová aktuální polohu obrázku i další masky z původního PDF. Úprava a obnova mají samostatný krok zpět. V PDF je geometrie vlastní masky před samostatným umístěním obsahu. Lze přečíst i dříve uložené masky, které sdílely s obrázkem transformaci z okolního obsahu.
2. **Manipulace na plátně.** Vnější rám s rohovými a hranovými úchyty mění masku a dodržuje zámek poměru. Tažení za tělo přesouvá masku s obrázkem, samostatný režim hýbe jen maskou. Dvojklik nebo Posun obsahu v masce aktivuje vnitřní režim. Tažení a změna měřítka kolečkem či posuvníkem působí uvnitř pevné masky. Prázdné okraje lze povolit výslovnou volbou. Oříznuté části zobrazit při práci přibližně s 30% krytím. Při tažení ukazovat rozměry v pixelech, poměr stran a zvolenou kompoziční mřížku (třetiny, středové osy nebo zlatý řez).
   Osm úchytů upravuje rozměry nové i přístupné uložené ořezové masky při zachování zvoleného poměru. Při aktivním ořezu je skrytá část zdroje vidět přibližně s 30% krytím. Původní rastrová data vstupují do náhledu s vlastní průhledností. Potvrzení používá stávající nedestruktivní zápis masky.

   V potvrzeném ořezu tažení uvnitř masky přesune masku i obrázek. Volba **Přesunout jen ořezovou masku** mění polohu výřezu nad pevným obrázkem. **Posun obsahu v masce**, dostupný také dvojklikem, posouvá obrázek uvnitř pevné masky. Posuny se skládají do jednoho náhledu a zapisují až po potvrzení. Při tažení se pohybuje příslušný obrys. Po uvolnění se vykreslí výsledek v kontextu stránky. Pohyb respektuje skutečné hrany rastru včetně zkosení a neodkrývá nové mezery.

   V režimu **Posun obsahu v masce** kolečko mění měřítko kolem místa pod kurzorem. Tlačítka − a + v nastavení mění měřítko kolem středu výřezu. Pevná maska i původní obrazová data zůstávají zachované. Oddálení se zastaví u skutečných hran obrázku. Ctrl+kolečko dál mění přiblížení stránky. Měřítko, posun a změna rozměrů masky se mohou potvrdit a vrátit společně.

3. **Vstupy a společná obsluha.** Vlevo nástroj Ořez a masky. Plovoucí lišta u výběru poskytne ořez, masku objektu, obnovu výřezu, převrácení, poměr stran, potvrzení a zrušení. Pravý panel poskytne číselné rozměry, polohu, úhel, zaoblení, vlastní poměr a nastavení masky. Ovládací prvky používají zdokumentované stálé identifikátory a sémantické akce i stavy `active`, `selected` a `masked`. Plátno a ostatní vstupy sdílejí stejné akce. Symboly se berou z finální mapy ikon a atlasu Win32.
4. **Druhy masek.** Nejprve čtyři základní tvary a zaoblený obdélník, potom polygon a křivka s editovatelnými uzly. Poté náhled segmentace objektu nebo pozadí s doladěním hran, zjemněním, inverzí a správou vrstev. Odsouhlasit model segmentace, licenci a způsob zpracování dokumentů před jeho integrací.

**4B.3. Transformace výběru**

Přidat viditelný přesun a úchyty objektů. Samostatně ověřit změnu velikosti, rotaci a deformaci objektů i volného textu. Volný text se přesouvá po stránce, odstavcový text se upravuje uvnitř svého rámce. Pro vybraný text doplnit přesun šipkami mimo režim psaní a nabídnout jeho ovládání na plátně. Měřítko, rotace ani deformace nesmějí likvidovat editovatelný text. Ověřit práci se smíšeným výběrem, historie změn a zachování původního PDF.

**4B.4. Vykreslování velkých PDF a práce s výběrem na plátně**

- **Čtení a zoom.** Proces náhledu opakovaně používá otevřenou verzi PDF a právě vykreslovanou stránku PDFia. Přednost mají viditelné výřezy. Během zoomu nebo posunu se přepočítá poloha již dostupných pixelů a po ustálení se doplní ostrý výřez. Miniatury používají virtuální seznam. Cache ponechává rezervu pro systém a při zavření dokumentu se uvolní. Principy vycházejí z priorit viditelných stránek v PDF.js, regionálního vykreslování v Chromiu a aktualizace změněných oblastí plátna v Inkscape. [PDF.js](https://github.com/mozilla/pdf.js/wiki/Frequently-Asked-Questions) · [Chromium PDFium](https://chromium.googlesource.com/chromium/src/+/main/pdf/pdfium/pdfium_engine.cc) · [Inkscape](https://gitlab.com/inkscape/inkscape/-/blob/0bd5040e6318353429be884d3520dbdfd2e2f532/src/display/drawing-item.cpp)
- **Lokální úpravy.** Při úpravě obsahu stránky zůstávají ostatní stránky, stav náhledu a miniatury v paměti. Přesun opraví výřez pokrývající původní a cílovou polohu. U odstranění, duplikace a ořezu se obdobně použije rozsah dané akce. U operací bez bezpečně známého rozsahu se obnoví dotčená stránka. Neviditelná vrstva OCR mění data pro hledání. Při změně struktury dokumentu, například při vložení nebo přeuspořádání stránek v zapisované kopii, se popis načte z nového PDF. Zápis pracovní kopie zůstává atomický.
- **Tažení.** Z původních operátorů PDF se při práci s výběrem vykreslí průhledná vrstva vybraného obsahu a samostatný podklad v místě jeho původu. Posouvá se celý výběr. Při potvrzení se do PDF zapisuje původní typ obsahu včetně vektorů, textu a existujících odemčených polí AcroForm. Kopírování grafiky dál používá vektorové PDF. Specifické režimy prolnutí, složité sdílené ořezové kontexty a přenos výběru s více druhy obsahu mezi dokumenty vyžadují další ověřovací krok. [Qt Graphics View](https://doc.qt.io/qt-6/graphicsview.html)
- **Správa vrstev a objektů.** Přidat samostatný nástroj s rozbalovacím stromem v pořadí vykreslení a odsazenými členy skupin. Objekty, jejich typ a příslušnost ke skupině se zjišťují pro otevřenou stránku podle potřeby. Existující PDF vrstvy číst z Optional Content Groups. Form XObject a skupiny ponechat rozpoznatelné jako samostatné uzly. Propojovat výběr s plátnem, zachovat Shift a Ctrl podle aktuálního ovládání. Převzít pravidla vodítek pro pojmenování, seskupení, rozbalení, uzamčení a viditelnost. Ovládání viditelnosti a zámků navrhnout s ohledem na rozdíl mezi pracovním zobrazením a viditelností při exportu. Ověřit zanořené skupiny, pořadí překryvů, poloprůhlednost, formuláře a historii před přidáním zápisu vrstev. [Krita](https://docs.krita.org/en/reference_manual/dockers/layers.html) · [Inkscape](https://inkscape-manuals.readthedocs.io/en/latest/grouping.html)

  1. **Přehled a výběr.** Nástroje → Vrstvy a objekty a ouško Vrstvy otevírají společný pravý prostor vedle Vlastností. Přehled načítá aktuální stránku na pozadí. Obsah uvádí v pořadí kresby včetně vnořených Form XObjects, skupin průhlednosti a polí AcroForm. Ze skutečných OCG čte název, výchozí nastavení, zámek a vazby na obsah. Výběr dostupných položek hlavní úrovně používá stejnou historii a model jako plátno. Vnořené položky jsou informativní. Form XObject lze vybrat jako celek na hlavní úrovni. Sbalení větve mění rozložení seznamu.
  2. **Pracovní viditelnost a zámky.** Doplnit ovládání okem a zámkem. Upravovat náhled a hit-test dotčené stránky podle pracovního stavu se samostatným rozhodnutím o zápisu do PDF.
  3. **Úprava skupin.** Přidat pojmenování, seskupení, rozdělení a úpravy pořadí s historií. Ověřit izolaci průhlednosti, podmíněné vrstvy, formuláře a výstupní PDF v nezávislé čtečce.

**4C. Pravítka a vodítka:** osa X/Y správně, pouze drag z pravítka, Ctrl+klik vs Ctrl+drag, per-page stav, skupiny a zámky, barvy „Použít“, kontext pravým klikem bez „Vybrat“, dočasná aktivace Pomůcek rozvržení. Nahradit pouze dekorativní paralelní prvky, ne PDF data.

**4D. SnapEngine:** zvlášť po prokázané přesné geometrii a výkonu. Nikdy nepřepisovat aktuální výběr, neukládat vodítka do tiskového PDF.

**Done:** pro každé gesto alespoň pozitivní/negativní test, overlap, PDF s rotací, rozložení CZ/EN, historií Undo/Redo a dokumentem bez rizika.

## Fáze 5 – F1 vyplňování formulářů (až na další souhlas)
**5A. F1-0:** inventura skutečné PDFium/API, anotací, podpisů a UI.
**5B. F1-1:** detekce AcroForm/Fields/Kids/Widget, Tab pořadí, XFA, návrh přechodu do Formulářů bez automatického přepnutí.
**5C. F1-2/F1-3:** vyplňování standardních polí a jejich pravý panel; zvýraznění polí pouze UI; Text/Objekty/OCR nepoškozeny.
**5D. F1-4/F1-5:** kontrola a bezpečné ukládání /V /AS /AP, Uložit přesto, diakritika, AutoRecover, podpisy a nezávislé PDF čtečky.

**Poznámka:** Dřívější dokument F1 plánoval UI uvnitř F1 až později. Nově má **základní shell přednost**, ale vytváření samotné funkcionality F1 není tímto autorizováno.

## Fáze 6 – návrhy F2, data a F3
**F2:** tvorba polí a vlastností ve Win32. HTML v3.26 je pouze ukázka, nikoli libovolný povolený write do AcroForm.
**Importy:** CSV UTF-8 vč. BOM/quoted, XLSX list/range, Google Sheets read-only OAuth, bezpečná vazba sloupců na /T a správné /AS a /Opt, 1 row → 1 result PDF, náhled a kontrola před exportem. Až po schválení parseru, autorizace a batch exportu.
**F3:** explicitní flatten do nové kopie; neslučovat s „bez poznámek“.

## Fáze 7 – volitelné další moduly
OCR rekonstrukce fontu, náročnější SnapEngine, Preflight, vizuální diff, měření, batch, převody/importy cizích souborů, šipkové nálepky, rozšířená měření pokrytí, externí drag/drop mezi aplikacemi. Schvalovat individuálně a neplést rezervní ikonu s dostupnou funkcí.

## Řízení kvality a forma reportu
Za každý dokončený krok Codex předá:
1. Přesný rozsah změny a důvod.
2. Seznam změněných souborů a regresních rizik.
3. Čím testoval (kompilace, jednotkové, integrační, UI Windows, screenshot, PDF round-trip), co **neotestoval** a proč.
4. Ověření funkce v přímém porovnání s v3.26 a s finálními mapami.
5. Potřebný další dílčí krok a otázky, které vyžadují rozhodnutí.
**Neoznačovat jako implementované** něco, co bylo pouze nakresleno v HTML nebo přidáno do specifikace.


### Korektura 29. 11. 2026 — ikonové řádky a historie
Zavést společný nativní princip (viz MASTER): ikony z mapy místo dlouhých akčních tlačítek, tooltip vzhůru, pevný kompaktní detail pod řádkem, hover → aktivní režim → výchozí text, klávesnicová dostupnost. Nejprve opravit předěly a pilot Objekt, poté systematicky Soubor/Zobrazení, Text/OCR, Separace, ostatní nástroje a pomocné panely; audit všech mapovaných akcí včetně Uložit/Uložit jako/Smazat. Zachovat datová pole a nejednoznačné volby s textem. Panel Historie podle HTML (nabídka Úpravy, sdílený pravý slot); nejprve audit skutečných Undo/Redo stavů a rozsahu evidence, poté implementace napojená na skutečná data, žádná simulace. Kontrola Windows všech 12 palet, DPI, malé šířky, pohybu myši a přechodu aktivní/disabled, ovládání klávesnicí, bez změny PDF dat. Změny rozdělit na malé schválené etapy, F1 stále pozastaveno.


### Samostatná funkční etapa — Náhled před tiskem (29. 11. 2026)
Uživatel potvrdil potřebu náhledu před tiskem. Aktuální print_windows.go volá PrintDlgW a po potvrzení přímo spouští spoolPDF/StartDocW; vlastní náhled listu neexistuje. Zařadit po dokončení aktuální korektury rozhraní včetně Historie a jejím souhrnném EXE, přednostně před dalšími většími funkčními moduly; přesný krok a vzhled schválit samostatně. Neprodlužuje nynější zákaz mezilehlých buildů ani neposouvá dokončení Historie.
1. Audit tisku: PrintDlgW/DEVMODE, printer DC, GetDeviceCaps (fyzický list, offsety a tisknutelná oblast), pageSelection/selectedSourcePages, rotace, CropBox, aktuální draft, print_page, poznámky a formuláře. Zjistit skutečné možnosti ovladačů; nerozšiřovat chybějící schopnosti bez ověření.
2. Sdílený čistý výpočet tiskové geometrie (paper/imageable area, rozměry stránky, fit, měřítko, centrování, pořadí). Stejný plán použít pro náhled a spool; výchozí fit zachovat. Ošetřit neplatné rozměry, různé velikosti stránek, neizotropní DPI, výběr nesouvislých stran.
3. Vlastní dialog Tisk s náhledem listu, zobrazením okrajů/tisknutelné plochy, tiskárnou a dostupnými volbami ovladače, rozsahem, orientací, navigací a zoomem náhledu, explicitním Tisk/Zrušit. Předvolby měřítka 100 %/vlastní a automatická orientace jsou návrh k odsouhlasení; neplést náhled s úpravou PDF. Použít schválené ikony a dynamickou nápovědu, přístupnost, CZ/EN. Renderovat omezeně a rušit zastaralé požadavky při změně nastavení; neukládat všechna tisková rastra do paměti.
4. Žádné StartDocW/odeslání před potvrzením; korektní vlastnictví/free printer DC a DEVMODE, reakce na zrušení, chybějící tiskárnu, změnu ovladače/zdroje a chyby. Skutečný tisk zachová stejné stránky, umístění a nastavení jako náhled; žádný zásah do obsahu PDF. Nezaručovat přesnou simulaci barev tiskárny.
5. Testy: deterministická geometrie, A4/A3 na výšku/šířku, smíšené velikosti, rotace, neúplný a nesouvislý rozsah, změna tiskárny, storno bez spoolu, pracovní poznámky dle MASTER. Praktický test Windows s Microsoft Print to PDF a fyzickou tiskárnou, porovnat náhled s výstupem. Zaznamenat omezení ovladače.


### Korektura 29. 11. 2026 – miniatury, rozbalování docků, aktivní ouška
Samostatný krok po dokončení Objekt/ořez, před pomocnými panely. Platí novější pravidlo MASTER: (1) boční miniatury bez obvodového rámu a trvalé akcentní čáry, vybraný/aktuální stav pouze paletovým pozadím, rozlišit vícenásobný výběr a aktuální stránku; zachovat focus, drag/drop, obsah PDF a samostatný přehled stran. Audit page_selection_visual_windows.go, thumbnails_windows.go, thumbnailCardRoles a příslušných testů; nepřebarvovat vykreslené PDF. (2) explicitní volba jiného nástroje otevře pravé Vlastnosti; přímá volba nástroje v horním rolovacím menu otevře obě skupiny a hlavní panely plus odpovídající existující pomocný panel (např. Výsledky/Náhledy). Audit activate, dispatch horního menu a dock_layout; rozlišit zdroj volby, nepoužít plošně při hoveru, interním přepnutí, otevření PDF, nefunkčním příkazu či běžném command-only úkonu. Respektovat dočasné snapshoty vyhledávání a výslovné následné zavření, původní režim po opuštění nástroje; úprava není univerzální automatické otevírání všech pomocných panelů. (3) neaktivní a skupinová ouška oddělit kořenovou paletovou linkou od panelu, pouze skutečně otevřené aktivní pomocné ouško bez linky u kořene, zachovat vnější napojený obrys; audit sidebarRails, drawPanelToggle, drawAttachedPanelEar a testů panelEarShape, parent/child seam, levé/pravé zrcadlení a sbalení. Testy kombinací docků, přímých menu a automatických stavů, palet/DPI, klávesnicového focus a drag/drop; praktická Windows kontrola až při souhrnném EXE po Historii. Nové pravidlo zanes také do HTML v jeho sjednocovací etapě.

**Upřesnění společného tlačítka panelů (29. 11. 2026, schváleno uživatelem):** pokud jsou skupiny ručně zcela či částečně sbalené, společné tlačítko nejprve rozbalí obě skupiny, Nástroje, Vlastnosti a dostupné pomocné panely. Pravý pomocný slot obsahuje vždy nejvýše jeden panel: aktuální nebo naposledy používaný dostupný; pokud nebyl vybrán žádný, výchozí volbu určit podle kontextu (Výsledky v hledání, jinak Záložky). Bez dokumentu a při porovnání neotvírat nedostupné panely. Jsou-li všechny dostupné panely otevřeny, další klik dočasně skryje obě skupiny; následný je obnoví. Ruční zásah nebo explicitní výběr nástroje má přednost před dočasným překrytím, zachovat search snapshot a ochranu rozpracované editace. Ikona a tooltip mají vyjadřovat příští akci i při ručně sbaleném stavu; neodvozovat ji jen z dočasného příznaku ani ze šířkového omezení okna. Pravidlo platí i pro menu Zobrazení; při sjednocení promítnout do HTML.

Krok 74 realizuje nejprve vizuální část (miniatury a kořenové linky oušek). Explicitní aktivaci a společný přepínač řešit jako následující malý krok se samostatnými testy stavů; žádné mezilehlé EXE.

### Korektura duálního zobrazení – po kroku 75

**Korektura duálního zobrazení (29. 11. 2026, uživatelský požadavek):** v režimu porovnání dvou dokumentů musí mít každé okno vlastní ouško Náhledy, se stejnou vizuální a interakční politikou jako pomocná ouška v jednoduchém zobrazení (připojený tvar, popisek Náhledy, hover, kořenová linka jen u neaktivního/skrytého panelu, bez překrývání obsahu nebo horního menu). Zobrazení/skrytí náhledů každého dokumentu nezávisle, včetně aktivního a neaktivního dokumentu, nesmí měnit geometrii ani překreslování hlavního levého panelu Nástroje či pravých Vlastností. Oddělit geometrii vnějších docků od vnitřních ploch obou dokumentů a od stavu náhledů; zachovat oba dokumenty, jejich navigaci, výběr, scroll/zoom, čtecí pozici a přetahování stránek mezi dokumenty. Při korektuře ověřit čtyři kombinace viditelnosti náhledů, změnu aktivního dokumentu, návrat do jednoduchého režimu, ruční a společné sbalení panelů, různé šířky/DPI a světlé/tmavé palety. Přesnou polohu vnitřních oušek a chování společného tlačítka v porovnání ověřit v návrhu a nepřepisovat neúmyslně uložený stav jednotlivých náhledů.

Statická inventura: `layoutDocumentPanels` nastaví `a.thumbnailArea` jako vnější levý dock, ale `layoutComparison` ji následně přepíše obdélníkem náhledů aktivního dokumentu (nebo nulovým rect při skrytí); `sidebarRails` a `paintSidebars` pak tuto změněnou hodnotu používají k odvození levé hranice/šířky. Jde o konkrétní pravděpodobnou příčinu chybného překreslení panelu Nástroje. `comparisonPane.thumbs` je nyní běžné textové tlačítko v záhlaví. Nejprve opravit oddělené obdélníky a přidat čisté geometrické testy; poté zavést nativní připojená ouška v obou vnitřních panelech v samostatné malé etapě, je-li to bezpečnější. Přednostně před pokračováním korektury pomocných panelů; bez mezilehlého sestavení.

### Doplňující požadavky uživatele 29. 11. 2026 — dokumenty a náhledy

- **Upřesnění uživatele 29. 11. 2026 (má přednost před chybným návrhem přesunu globálních záložek):** globální záložky všech otevřených PDF v první horní liště ZACHOVAT v jednoduchém i duálním režimu, včetně aktivního stavu, křížku pro zavření, seznamu při přetečení, tooltipů, klávesnicové navigace a ochrany neuložených změn. Odstranit pouze duplicitní tlačítka s názvy PDF v horní části jednotlivých pracovních ploch duálního zobrazení (pod druhou horní lištou). Jejich názvy zobrazit jako pasivní informaci v příslušných spodních lokálních lištách vedle čísla strany a zoomu; aktivace neaktivního dokumentu kliknutím do jeho pracovní plochy, první klik pouze aktivuje, respektuje saveInlineBefore. Svislá ouška Náhledy dle kroku 77 zachovat. Globální spodní informační lištu ani jednoduchý režim kvůli této korektuře neměnit. Při sjednocování HTML zachovat právě toto rozlišení. Krok 84 původně překročil rozsah zadání a je vrácen; krok 83 zůstává.
- Odstranit nepříjemné bliknutí při přepínání otevřených dokumentů, způsobené opakovaným načítáním miniatur. Předběžná příčina doložena: selectDocumentTab volá resetDocument, setComparisonTab volá resetRendering a ten maže v.thumbnails.clear(); documentTab zatím ukládá obsah, čtecí pozici a thumbnailTop, nikoli bitmapovou cache. Navrhnout omezenou cache miniatur přiřazenou k identitě dokumentu a revizi vykreslování; přenos/obnova při výměně aktivního a sekundárního čteče, nikoli sdílení chybných bitmap mezi PDF. Respektovat paměťový rozpočet, evikci neaktivních položek, uvolnění při zavření, neplatnost při změně zdroje, rotaci, editaci, výměně stránky a dalších změnách ovlivňujících raster. Zachovat generační ochranu asynchronních výsledků. Zobrazit platné stávající bitmapy ihned, kvalitnější verzi dopočítat pouze dle potřeby; žádné úmyslné překrytí cizími miniaturami. Ověřit návrat A/B/A v jednoduchém i duálním režimu, změněné PDF, různý zoom, tlak na paměť a zavření. Nejde zatím o implementaci; příčina blikání nebyla reprodukována ve Windows.

Zařadit samostatné kroky po ikonové korektuře 82 a před finálním sjednocením HTML, Historií a společným sestavením.

### Novější korektura uživatele 29. 11. 2026 — místní lišty dokumentů a navigace
- Přehled stran: údaj „Vybráno“ přesunout z pracovní plochy do spodní informační lišty příslušného dokumentu; zachovat výběr, kotvu, drag/drop, Enter a skutečný počet.
- Jednoduché i duální zobrazení: místo pasivního aktuálního čísla v údaji strana/celkem (např. 25/756) editovatelné číselné pole aktuální strany a pasivní celkový počet. Potvrzení Enter, validace rozsahu 1..N, Esc návrat, neztratit rozepsanou hodnotu při refreshi, bezpečné přepnutí a focus. Využít existující pageInput/gotoPage kde vhodné, nebudovat druhý navigační engine.
- Duální zobrazení: každá pracovní plocha vlastní horní ikonovou lištu dokumentových příkazů (zoom, fit, výběr, další stávající dokumentové akce). Ve společné horní příkazové liště v duálním režimu ponechat textové menu a pouze globální ikony Nápověda, Nastavení, světlý/tmavý režim, skrytí panelů, duální zobrazení. Přesné zařazení existujících Undo/Redo v první liště ověřit při návrhu; nesmí vzniknout nejasný cílový dokument. Globální záložky všech PDF ZACHOVAT, nevkládat zpět duplicitní horní titulky čteček. Jednoduchý režim zachovává společnou ikonovou lištu kromě výslovně požadované změny navigace.
- Vyhledávací pole a ikonu v duálním režimu přesunout z globální horní lišty na místní spodní řádek každého dokumentu, vedle názvu, čísla strany/celkem a zoomu. Každý dotaz/výsledky a asynchronní generace patří konkrétnímu dokumentu; při nedostatku šířky navrhnout kompaktní dostupnou alternativu bez záměny cíle. Zachovat Ctrl+F a existující příkazy, nativní přístupnost, lokalizaci a DPI.
- Aktivní dokument také při scrollování a zoomování nad jeho pracovní plochou; zachovat první klik pouze aktivace, bezpečné saveInlineBefore, busy/gesto ochranu a cache. Původní kolečko/zoom provést právě jednou na správném dokumentu až po úspěšné aktivaci; při odloženém uložení nepoužít zastaralou pozici nebo omylem jiný dokument, neaktivovat pouhým hoverem. Sdílené Nástroje/Vlastnosti a historie odpovídají aktivnímu dokumentu, neztratit stav druhého. Žádné automatické provedení nepodporované sekundární editace; před návrhem audit dispatch/reader role swap a stavů.
- Novější požadavky mají přednost před dřívějším zákazem změn globálního footeru v rozsahu editovatelného čísla a údaje Vybráno; jinak pravidla kroku 83/84 zůstávají. Zachovat svislá ouška Náhledy, miniatury/cache a ochranu PDF. Sjednotit HTML až podle schváleného nativního řešení.

Samostatné schvalované dílčí etapy po korekturách Separace/Text/Soubor/Zobrazení/Nedávné, před návratem k tiskovému dialogu: (1) inventura pageInput, footerů, command dispatch a porovnání; editovatelné číslo strany v single a dual, Vybráno ve footeru; (2) bezpečná aktivace scroll/zoom; (3) lokální horní lišty, směrování příkazů a redukce globální lišty; (4) nezávislé hledání v místních footerech, generační ochrana; (5) responsivita, HTML a regresní audit. Testy dva dokumenty s odlišným rozsahem/zoomem/dotazem, změna rolí A/B/A, Enter/Esc/neplatný vstup, scroll/zoom při inline dirty a busy, skrytí docků, různé DPI/šířky, klávesy, návrat single, žádné ztracené příkazy nebo změny PDF. Pořadí a dělení dle skutečné implementace, sestavení v pravidelném cyklu 96/100/104/108… F1 pozastaveno.

### Nastavení a lokalizace — požadavek 29. 11. 2026
- Samostatná etapa sjednocení skutečného nativního plovoucího Nastavení s HTML a schválenou paletou/ikonami; zachovat původní uložené preference a bezpečné Použít/OK/Zrušit, návrat původní hodnoty při stornu, reset výchozích. Inventura interface_settings_windows.go, interface_preferences.go, theme_windows.go, language_windows.go, ui_palette.go, ui_text.go. Rozlišit UI barevnou paletu a tiskové ICC profily, nepromíchat jejich konfiguraci.
- Vzhled: světlý/tmavý a stávající palety, neutrální šedá, vlastní barvy dle MASTER; režim podle systému jako návrh k ověření. Nezávislá velikost ikon a UI textu nad systémové DPI, bezpečné rozsahy a živý náhled (konkrétní rozsahy schválit), přepočítat všechny ovladače, tooltipy, scroll, docky a duální lišty; neměnit velikost PDF textu ani zoom PDF. Testy 100–200% DPI, úzké okno, delší překlady, všechny palety.
- Jazyk: přehledná nabídka vlastních názvů jazyků, výběr/aktivní stav, zachovat CZ/EN. Prioritně doplnit SK, DE, ES, FR (FR návrh); druhá navržená vlna PL, IT, pt-BR, UK, RU, zh-Hans, JA. Další dle schválení, RTL samostatně. Jeden kanonický katalog stabilních klíčů, kontrola úplnosti, placeholderů a plurálů, fallback EN/CZ dle rozhodnutí, žádné neověřené deklarace hotové lokalizace. Oddělit UI jazyk od OCR, PDF obsahu a tiskových profilů. Překlady a změna rozhraní samostatně schvalované, aktualizovat JSON/CSV a HTML dle skutečnosti.
- Zařadit po korekturách Text/Soubor/Zobrazení/Nedávné a duálních lištách, před návratem k plnému tiskovému dialogu; přesné číslování dle aktuálního průběhu, build každé 4 kroky (100/104/108…). F1 pozastaveno.

### Korektura výběru textu — 29. 11. 2026
Uživatel požaduje nahradit pouhé podtržení vybraného textu standardním zvýrazněním pozadí jednotlivých znaků, slov a víceřádkového výběru. Audit paintTextSelection, paintMixedSelection a nativního inline editoru, sjednotit vizuální výběr podle schválené palety s dostatečným kontrastem vůči skutečnému PDF; text ponechat čitelný, respektovat glyph/řádkovou geometrii, rotaci, zoom, clipping a oddělené nesouvislé výběry. Neměnit samotný PDF obsah, formátování, podtržení jako typografickou vlastnost, anotace ani vyhledávací zvýraznění; zachovat logiku výběru, Undo, focus, inline editaci a generační ochranu. Zařadit v bloku Text po dokončení 97, před Soubor/Zobrazení; přesné dělení schválit podle rozsahu. Test výběr slova/řádku/odstavce, Ctrl kombinace, rotované strany, světlé/tmavé pozadí, duální režim a uložení bez změny PDF.

### Prioritní uživatelská korektura Text 29. 11. 2026 (EXE 100)
- Uživatel stále pozoruje pouze podtržení vybraného textu, navzdory kroku 98; nepovažovat highlight za ověřený. Audit aktivního RichEdit, paintInlineFrames, compositing key, původního backdrop, mixed selection a všech dalších paint cest. Viditelné výrazné barevné pozadí přímo za vybranými znaky už během drag, čitelné na světlém/tmavém PDF; žádná anotace ani změna PDF. Ověřit skutečnou cestu v GUI; pouhé zesílení 75/255 nestačí.
- První klik do textu v single režimu musí ihned umístit textový caret mezi znaky; žádný prázdný první aktivační klik. Automaticky přepnout kurzor na textový i stav horní ikony. LButtonDown+drag okamžitě označuje text v dokumentu, bez nutnosti předchozího kliknutí, živý výběr až do LButtonUp. V dual režimu bezpečně aktivovat cílový dokument a provést požadovanou textovou akci právě jednou, s respektováním saveInlineBefore/busy/generační ochrany; neporušit skutečné explicitní obdélník/laso a objektové režimy. Audit canvasTextCursor, mouse dispatch, async hit-test, RichEdit focus/caret, capture, role swap. Nevytvářet druhý editační engine. Pokud je nutná async detekce, zachytit a bezpečně přehrát aktuální gesto, zrušit zastaralé výsledky.
- Běžný odstavcový text: výběr podle Wordu (click caret, drag, double click slovo, Shift+click a Shift+šipky, Ctrl+Shift+šipky po slovech, Ctrl+A v aktivním rámci, obvyklé Home/End a klávesové rozšíření). Vícenásobné kliky a speciální Ctrl/Shift kombinace respektují dřívější schválenou specifikaci, rozlišit běžný text od výběrových nástrojů a speciálních zkratek; neměnit logiku globálního Ctrl+A mimo text. Ověřit víceřádkový a nesouvislý výběr, Unicode/UTF-16, rotaci, zoom, přechod A/B/A, bezpečné uložení/Undo. Neaktivovat dokument pouhým hoverem. Samostatné dílčí schvalované kroky před dalším rozšiřováním typografie.
- Typografické metriky: schválené ikony oddělit od šipky předvoleb, ikona u popisku, běžné editovatelné číselné pole a malá samostatná šipka. Nápověda pro hodnotu/předvolbu i ikonu, dostupná i když editace zakázaná (pasivní help cíl nesmí spustit úpravu). Šířka je stávající šířka rámce v pt, NIKOLI procentuální šířka znaků, nezaměňovat s budoucím Tz. 
