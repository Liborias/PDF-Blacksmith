# Uložit jako PDF · krok 332 · 29. 12. 2026

Návrh pro společnou větev chatgpt/ui-review. Autor požaduje možnost dokončit technicky proveditelné uložení i při vědomém porušení licenčních omezení. V tomto kroku se chování programu nemění.

## Co aplikace dělá dnes

- [Panel Uložit jako](../../../save_as_panel_windows.go) v submitSaveAs bez převodu volá saveDocument(true). Při převodu vyžádá transform a SaveAsCopy. Souhlas s opravou barev je samostatný.
- [engine.py](../../../engine.py) v save_document kopíruje pracovní soubor nebo pro rotations či bookmarks volá save_page_edits. Samostatná cesta převodu přes pdfwrite při nastaveném mode žádá EmbedAllFonts a SubsetFonts. To nezajišťuje vložení celých řezů ani celé rodiny. Rastrový výstup sám o sobě nezachová editovatelný text.
- [text_edit.py](../../../text_edit.py) v encoded_runs načítá data řezu do PDFium pro editaci textu. [system_fonts.py](../../../system_fonts.py) v load_system_font umí načíst konkrétní TrueType řez i ze sbírky TTC. Pouhý úspěch GDI nezaručuje přesnou shodu řezu ani dostupnost rodiny. [embedded_fonts.py](../../../embedded_fonts.py) v embedded_truetype a complete_subset používá dílčí masky fsType a sestavuje i odvozená data pro zobrazení. Oprávnění vyhodnocovat z původních zdrojů před úpravou, nikdy z nově vytvořeného fsType=0.
- V prověřených cestách chybí společný plán pro výběr rozsahu a ověření výsledku. Konkrétní řezy lze ověřit až pro zvolený dokument a jeho dostupné zdroje na daném počítači.

## Co uvidí uživatel

V Soubor → Uložit jako (Ctrl+Shift+S) zachovat nastavení barev. Přidat dvě nezávislé volby. Disketa, Ctrl+S i automatická obnova nadále zachovají dosavadní způsob ukládání a nikdy samy nepovolí nové vložení s výjimkou.

**Podoba PDF**

- Standardní – běžné PDF bez přidávání pomocných dat Blacksmithu. Zachovat stávající obsah a struktury. Žádné automatické sloučení vrstev, převod textu na křivky či zploštění.
- Rozšířené – zachovat navíc podklady pro další úpravy. „Soubor může být větší a jeho obsah mohou snáze upravovat i další osoby.“ Před zpřístupněním musí být určeno, která data se skutečně uloží a jak se načtou zpět. Neukládat historii, původní odstraněný obsah ani místní cesty.

**Písma**

Výchozí volba „Zachovat stávající vložení“ pro uložení bez převodu. Vedle ní nabídnout tři výslovné rozsahy.

1. Použité znaky – podmnožiny používaných řezů včetně závislých glyfů a potřebného mapování.
2. Celé použité řezy – při použití pouze Bold vložit celý Bold.
3. Celé rodiny – ukázat přesný seznam včetně nepoužitých řezů. Rozlišit nalezené a chybějící řezy. Pokud není znám úplný seznam rodiny, nabídnout výslovně jen nalezené řezy a neslibovat úplnost.

U každého řezu uvést rodinu, řez, původ, dostupný rozsah, zvolenou operaci a konkrétní omezení. Při změně voleb aktualizovat souhrn. Nenahrazovat chybějící řez podobným písmem a nezmenšovat rozsah bez souhlasu. U nepodporované kombinace převodu a písem nabídnout návrat k výběru. Uložení původního vložení bez změn nesmí samo spouštět výzvu k novému vložení.

## Jednorázové rozhodnutí

Před zápisem zobrazit jediný přehled všech dotčených řezů s důvodem u každého. Odlišit zjištěný rozpor od neznámých údajů. Příklad při výslovném omezení:

> **Omezení vkládání písem**
>
> Vybrané vložení je v rozporu s omezením uvedeným u těchto písem. Uložením můžete porušit licenci. Osobní potřeba, studium ani vědecký výzkum samy o sobě nepotvrzují oprávnění k vložení.
>
> ☐ Rozumím uvedeným omezením a chci přesto pokračovat v tomto uložení.
>
> **Upravit volby** · **Zrušit** · **Uložit přesto**

Při neznámém oprávnění použít „Oprávnění k vložení se nepodařilo ověřit.“ Nevyžadovat prohlášení, že uživatel oprávnění má. Účel se nezadává ani nezaznamenává. Výchozí fokus na Upravit volby, Esc zruší, Uložit přesto aktivní až po zaškrtnutí. Potvrzení dovolí dokončit zvolenou operaci i při explicitním omezení. Neměnit licenční údaje v písmu. Výjimka platí pro jediný pokus se stejnou verzí dokumentu, cílem, nastavením, zdroji a seznamem výhrad. Po změně, zrušení, chybě či dokončení zaniká. Neukládat do předvoleb, PDF ani obnovy. Bez souhlasu nezapisovat sporné vložení.

## Rozhraní a zpracování PDF

ChatGPT / Win32 zajistí ovládání, lokalizaci, přístup z klávesnice, seznam a jednorázovou výzvu. Codex / PDF připraví kontrolu bez zápisu a opakované ověření těsně před zápisem. Zahrnout sdílené zdroje, vnořené formulářové objekty a vzhledy anotací. Rozlišit deklarovaný zdroj a skutečné užití. Porovnat identitu a verzi řezu, variantu, pokrytí znaků i metriky. Název s předponou podmnožiny je pouze vodítko. Neúplný zdroj bez odpovídajícího celého řezu nestačí pro plné vložení.

Podle [OpenType OS/2 fsType](https://learn.microsoft.com/en-us/typography/opentype/spec/os2#fstype) vyhodnotit verzi tabulky, práva a doplňkové bity společně. Rozlišit instalovatelné vložení (0), omezené (2), náhled a tisk (4) a editovatelné (8). Kontrolovat i zákaz podmnožin (0x0100) a pouze bitmapy (0x0200). Chybějící, rozporná či nečitelná metadata nejsou potvrzením oprávnění. Posoudit konkrétní užití, včetně úprav a zpřístupnění nepoužitých řezů. Příznaky samy nepokrývají celou smlouvu.

Kontrola vrátí pro každý řez zdroj, identitu, rozsah, důvody a stav. Technická nemožnost má přednost před licenční výzvou. Uložit přesto nemůže nahradit chybějící data, oprávnění k zápisu do cíle, heslo ani stávající kontroly podpisů a integrity. Ověřit dočasný výstup před publikováním, rozsah skutečně přítomných dat, mapování Unicode, vykreslení, formuláře, odkazy a ICC. Při chybě zachovat původní soubor i stav karty.

## Ověřovací scénáře pro implementaci

| Zdroj a operace | Očekávané chování |
|---|---|
| Původní omezený řez beze změny, bez převodu | Zachovat bez nové výzvy |
| Úplný Bold, fsType 8, pouze Bold použit, celé použité řezy | Vložit jen Bold, pokud nejsou další výhrady |
| Dostupný řez, fsType 2, nové vložení | Výzva, po potvrzení Uložit přesto |
| fsType 4, nové vložení pro editaci | Výzva, po potvrzení Uložit přesto |
| fsType 0x0108, požadována podmnožina | Nabídnout celý řez nebo Uložit přesto po potvrzení |
| fsType 0x0200, dostupné obrysy, požadovány obrysy | Výzva, po potvrzení Uložit přesto |
| Chybí OS/2, data jsou technicky použitelná | Výzva s neznámým oprávněním |
| Jen podmnožina, požadován celý řez, zdroj chybí | Změnit rozsah nebo dodat zdroj |
| Rodina s omezeným Bold a chybějícím Italic | Nejprve vyřešit Italic, poté potvrdit výhradu k Bold |
| Změna zdroje po potvrzení nebo opakování po chybě | Vyžádat nové posouzení a případné potvrzení |
| Zrušení, chyba kontroly výsledku nebo neplatný cíl | Žádná změna cíle ani pracovního dokumentu |

## Navržené pořadí dalších prací

Čtyři funkční etapy k samostatnému schválení. Nejprve inventář a vyhodnocení bez zápisu, poté panel s jednorázovým potvrzením, dále zpracování rozsahů a rozšířených dat a nakonec propojení s kontrolou výstupu a testy Windows. Aktivovat jen ověřené kombinace. Dokončení vyžaduje otevření uloženého výsledku, ověření vzhledu, další editace a všech scénářů výše.
