# Tisk do PDF · referenční případ v1

Vstup source.pdf se předává odděleně od request.json. Zachovat přesné bajty včetně LF kvůli SHA-256. Test v kořeni projektu spustit v připraveném prostředí Go příkazem `go test -run '^TestPrintNUpPDFReferenceV1$' .`. Test sestaví plán a porovná JSON ze skutečného kodéru s referencí po odstranění formátovacích mezer.

## Očekávaný výsledek pro C5

Dva listy A3 na šířku, 420 × 297 mm, počátek vlevo dole, bez okrajů a mezer. Každá buňka má 210 × 148,5 mm. Přizpůsobit na střed bez deformace. V PDF použít body podle paper_pt. Pro kontrolu hranic a středů po zápisu tolerovat 0,01 bodu.

| List | Buňka | Číslo | Otočení po směru hodin | Roh se značkou po převodu |
|---|---|---|---|---|
| 1 | vlevo nahoře | 1 | 0° | levý horní |
| 1 | vpravo nahoře | 2 | 90° | pravý horní |
| 1 | vlevo dole | 3 | 180° | pravý dolní |
| 1 | vpravo dole | 4 | 270° | levý dolní |
| 2 | vlevo nahoře | 5 | 90° | pravý horní |

Zbývající tři buňky druhého listu jsou prázdné. Rohy se vztahují k umístěnému výřezu. CropBox [10, 20, 410, 620] má 400 × 600 bodů. Úzký pruh vlevo mimo CropBox musí zmizet. První čtyři otočení jsou v PDF, páté existuje jen v pracovní verzi. Oříznout v clip_pt a použít matrix jednou na původní souřadnice.

Na stránce 1 zachovat vytištěný vzhled zaškrtnutého pole (černý trojúhelník), potlačit poznámku (černý čtverec vlevo od něj). Červené rohové značky převést do šedi Gamma 2.2. Při kontrole 150 dpi mají být C, M, Y a případné přímé desky prázdné. Rastrová oprava není povolena. Zdroj musí zůstat beze změny. Tato očekávání pro výsledné PDF se ověří až po zapojení C5.

## Nezávislá kontrola výstupu pro C5

Spouštět z kořene repozitáře s Pythonem, PyMuPDF (ověřeno s 1.26.6) a Pillow s podporou Image.Resampling. Jde o vývojové nástroje mimo běhové prostředí aplikace.

```sh
python testdata/print_pdf_v1/test_output.py -v
python testdata/print_pdf_v1/check_output.py cesta/k/vysledku.pdf
```

První příkaz vytváří v paměti správný vzorek a deset chybných variant. Druhý přijímá hotový výstup pouze pro tento případ. Při chybě končí nenulovým kódem. Kontrola počtu a geometrie předpokládá normalizované listy s počátkem (0, 0), bez dodatečného Rotate, s tolerancí 0,01 bodu pro hranice. Vizuální shoda se posuzuje samostatně při 144 dpi. Očekávaná poloha vychází z původních výřezů, umístění na střed a otočení páté stránky, nezávisle na maticích JSON.

V šedém rastru se hodnoty pod 235 z 255 počítají jako kresba. U každé číslice, značky a trojúhelníku smí rozdíl masek zabrat nejvýše 16 % plochy očekávané kresby daného prvku kvůli zaokrouhlení a vykreslení písma. Jinde včetně místa poznámky a prázdných buněk nesmí zbýt kresba. Vizuální test nedokládá přesnost středů na setiny bodu, zachování vektorů, stav interaktivních polí ani čistotu separací. Ty vyžadují samostatnou kontrolu.

## Kontrola separací při 150 dpi

Z kořene repozitáře s pikepdf, Pillow a Ghostscriptem v PATH. Pro kontrolu výstupu lze zadat také --gs s absolutní cestou ke konzolové verzi Ghostscriptu.

```sh
python testdata/print_pdf_v1/test_plates.py -v
python testdata/print_pdf_v1/check_plates.py cesta/k/vysledku.pdf
```

Spustit vedle kontroly vzhledu na stejném souboru. Nástroj používá proof.render a tiffsep. Na každém ze dvou listů musí být úplná sada CMYK a alespoň jeden potištěný pixel K. Jakýkoli pixel pod 255 na jiné šedotónové desce znamená chybu. Prázdná přímá deska je přípustná. Kontrola vypovídá o vykreslení při 150 dpi. Neověřuje nepoužité definice barev, profil Gamma ani zachování vektorů. Dočasné soubory se po kontrole odstraní.

Test přímé barvy používá syntetickou Separation s názvem PANTONE 185 C a náhradou pouze v K kvůli izolaci pojmenované desky. Náhrada neslouží k ověření skutečného odstínu.
