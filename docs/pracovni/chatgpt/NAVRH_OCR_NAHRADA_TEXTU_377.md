# Návrh k diskusi · OCR v panelu Náhrada textu

1. 1. 2027 · PDF Blacksmith · příloha ke kroku 377. Autor zatím nerozhodl o realizaci. Tento návrh nemění závazné specifikace v6.0.

## Ovládání

V Text → Náhrada textu přidat přepínač **Zahrnout OCR**. Na začátku vypnutý. Při zapnutí nabídnout převzatý jazyk z panelu OCR a rozsah celý dokument, stránka nebo výběr. Hledání v textové vrstvě začne ihned podle stávajících pravidel. Rozpoznávání poběží jednou na pozadí pro vybraný rozsah, od otevřené strany. Panel ukáže průběh, umožní přerušení a jasně označí neúplné výsledky. Změna dotazu pouze filtruje již rozpoznaná slova. Platí i ruční spuštění hledání pro jeden až dva znaky.

V režimu Všechny výskyty lze přejít na nález v dokumentu. U každého uvést **Text**, **Křivky**, **Obrázek** nebo **K ověření**. Unikátní výrazy seskupí shodný zápis a ukážou kolik nálezů potřebuje kontrolu. Zachovat Jen vybrané, procházení výskytů a stav dávky. Umožnit vyloučit jednotlivý výskyt, např. značku v logu. Nezaměnit původ rozpoznaného textu se způsobem, jakým je vykreslený.

Vedle náhrady a začernění přidat **Vymazat**. U nejistých nálezů nabídnout detail výřezu s obrysem masky, přepnutím před/po, úpravou masky a možností vynechat nález. Běžné úpravy původního textu mají zachovat současný jednoduchý postup. Před hromadnou změnou uvést počty připravených, neověřených a vynechaných výskytů. Neprovést neúplnou dávku bez výslovného rozhodnutí uživatele.

## 1. Společné vyhledávání bez změny PDF

- Navázat na ocr.py a ocr_windows.go. Stávající pdfocr8 vytváří neviditelnou vrstvu. Oddělit rozpoznání a mapování slov od append_text. Vyhledání nic nezapisuje do dokumentu, historie ani uloženého souboru. Využít sdílenou geometrii s Textem a OCR. Teď jsou v aplikaci čeština, angličtina a jejich kombinace.
- V paměti karty uložit verzi zdroje, jazyk, stránku, transformaci, souřadnice, původní zápis, normalizovanou podobu pro vyhledávání a odkazy na kandidátní objekty. Po změně dotčené strany přepočítat její položky a odmítat opožděné odpovědi. Zavřením karty zahodit index. Bez externího odesílání dokumentu.
- Porovnat výstup s viditelným textem i starou neviditelnou OCR vrstvou podle polohy a obsahu. Nezapočítat případ dvakrát. Jestliže se skrytá a viditelná podoba neshodují, nabídnout kontrolu. U PDF kombinujícího text s obrazem nepřeskočit celou stránku jen proto, že má textové záhlaví. Stávající převod OCR neposkytuje spolehlivost po slovech. Neuvádět smyšlená procenta.
- Ověřit stránku s kombinovaným obsahem, otočení a ořez, překryvy, více sloupců, diakritiku, dělení řádků a změny pořadí stran. Vyhledání musí nechat obsah PDF beze změny.

## 2. Přiřazení a úprava křivek

Využít inventář objektů a geometrii z object_edit.py. Rámeček OCR slouží jen k nalezení kandidátů. Rozlišit obrysy písmen, díry v písmenech, tečky a diakritiku od podtržení, tabulky, rámečku a sousední grafiky. Prověřit výsledek zkušebním vykreslením s vybranými cestami a bez nich. Při sdíleném XObjectu nejprve oddělit konkrétní použití. Pokud by například společná cesta s logem nebo maskou vyžadovala odstranění cizí kresby, úpravu zastavit a ukázat důvod. V první verzi povolit jen jednoznačné samostatné cesty.

Vymazání odstraní příslušné obrysy a odkryje podklad. Náhrada přidá živý text se zvoleným písmem, barvou, účařím a natočením. Shoda písma je odhad vyžadující kontrolu. Začernění navíc odstraní zdrojové informace a až poté přidá černou plochu.

## 3. Bitmapy

Převést hranice slova do souřadnic zdrojového obrázku s ohledem na otočení, ořez a případnou masku. Při opakovaném použití vytvořit soukromou kopii pro jediný výskyt. Vytvořit masku tahů včetně vyhlazených okrajů. Při běžném retušování chránit sousední linky a kresby.

1. Jednobarevný papír nebo barevná plocha – odhad barvy ze vzorků kolem nápisu, s vyloučením písmen a linek.
2. Přechod, stín nebo struktura papíru – pokračování okolního průběhu barvy a lokální textury. Ukázat výsledek před potvrzením.
3. Fotografie, razítko, vzor či technický výkres – ručně upravitelná maska a volba zdrojového vzorku, případně nález přeskočit. Zakryté detaily fotografie nelze z jediného skenu určit s jistotou.

Měnit zdrojové pixely ve vybrané oblasti bez převodu celé stránky na bitmapu. Kontrolovat rozlišení, profil barev, průhlednost a nezměněné okolí. Dokud konkrétní formát či masku neumíme bezpečně přepsat, takový zásah nepovolit.

## 4. Uložení a ochrana obsahu

Běžná retuš a bezpečné znečitelnění mají odlišné požadavky. U začernění vyžadovat úplné pokrytí citlivých znaků, odstranit původní obrazová data v daném místě, textové protějšky a případné skryté kopie. Prověřit staré revize, alternativní texty, metadata a sdílené zdroje. Překrytí plochou ani negativní výsledek OCR samy o sobě neprokazují odstranění. Pokud zůstává pochybnost, bezpečný výstup zablokovat s konkrétním důvodem.

Před operací provést kontrolu na dočasné kopii. Použít stávající historii a jednu vratnou dávku. Zbytek dokumentu zachovat strojově čitelný a editovatelný v původním rozsahu. U skenů nabídnout zachování či doplnění prohledávatelnosti okolního textu bez zdvojení nového textu. Při ukládání se znečitelněním zachovat volby Přesto uložit a Místo toho uložit jako kopii. Výstup znovu otevřít, ověřit viditelnou podobu, strukturu a textovou extrakci. Otestovat i výběr jednoho ze dvou stejných nápisů.

## Doporučený první krok a spolupráce

Nejprve samostatná zkouška nad jednou smíšenou stránkou bez zápisu do PDF. Zobrazit nálezy a polohu, ověřit duplicity. Potom rozšířit na více stran, přidat identifikaci křivek a následně úpravy. Bitmapy řešit od nejjednodušších pozadí. Bezpečné znečitelnění povolit až po nezávislé kontrole pro daný druh zdroje.

Pokud se zapojí druhý vývojář v Codexu, předem sjednotit rozhraní nálezu a rozdělit soubory. UI a testy ovládání v Go/Win32 mohou postupovat proti malému vzorku dat. Analýzu objektů, práci s bitmapami a ověřování výstupu v Pythonu lze připravovat zvlášť. Společně otestovat na stejných PDF před integrací. Nikomu zatím nebyla práce předána.
