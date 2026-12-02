# Předání Codexu · PDF Blacksmith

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
